//! clash-rs adapter for the YumeBox Shell ABI v3.

use std::ffi::{c_char, CStr};
use std::path::Path;
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::{Arc, OnceLock};
use std::thread::JoinHandle;
use std::time::Duration;

use clash_lib::{ClashConfigDef, ClashTunConfig, DnsHijack, SafePaths};
use kernel_abi::{
    allow_imported_profile_paths, close_fd, config_passthrough_requested, descriptor,
    dns_hijack_targets, install_stop_signals, reset_stop, run_entrypoint, split_gateway,
    stop_requested, Host, KernelHost, CAP_CONFIG_PASSTHROUGH, CAP_CONFIG_TEST, CAP_HTTP_CONTROLLER,
    CAP_PREVIEW, CAP_PROFILE_POLICY, CAP_UNIX_CONTROLLER,
};

const RUNTIME: &CStr = unsafe { CStr::from_bytes_with_nul_unchecked(b"clash-rs\0") };
const VERSION: &CStr = unsafe {
    CStr::from_bytes_with_nul_unchecked(concat!(env!("CARGO_PKG_VERSION"), "\0").as_bytes())
};

const TUN_MTU: u16 = 1500;

static DESCRIPTOR: kernel_abi::KernelDescriptor = descriptor(
    RUNTIME,
    VERSION,
    CAP_PREVIEW
        | CAP_CONFIG_TEST
        | CAP_UNIX_CONTROLLER
        | CAP_HTTP_CONTROLLER
        | CAP_CONFIG_PASSTHROUGH
        | CAP_PROFILE_POLICY,
);

#[no_mangle]
pub extern "C" fn kernel_descriptor() -> *const kernel_abi::KernelDescriptor {
    &DESCRIPTOR
}

#[derive(Clone, Copy)]
struct HostPtr(*const KernelHost);

// SAFETY: the pointee is the host struct passed to kernel_run, alive for
// every callback the kernel makes during that call.
unsafe impl Send for HostPtr {}
unsafe impl Sync for HostPtr {}

impl HostPtr {
    fn get(&self) -> &KernelHost {
        // SAFETY: the pointee is the host struct passed to kernel_run and
        // hooks installed for this run are cleared before kernel_run returns.
        unsafe { &*self.0 }
    }
}

struct TunFdGuard {
    fd: i32,
}

impl TunFdGuard {
    fn disarm(&mut self) {
        self.fd = -1;
    }
}

impl Drop for TunFdGuard {
    fn drop(&mut self) {
        if self.fd >= 0 {
            close_fd(self.fd);
            self.fd = -1;
        }
    }
}

struct RunCleanup {
    active: Arc<AtomicBool>,
    exited: Arc<AtomicBool>,
    watcher: Option<JoinHandle<()>>,
}

impl Drop for RunCleanup {
    fn drop(&mut self) {
        self.exited.store(true, Ordering::SeqCst);
        self.active.store(false, Ordering::SeqCst);
        clash_lib::set_socket_protector(None);
        if let Some(watcher) = self.watcher.take() {
            let _ = watcher.join();
        }
    }
}

fn attach_local_geo(config: &mut ClashConfigDef, home: &Path) {
    fn attach(path: &mut Option<String>, home: &Path, candidates: &[&str]) {
        if path.is_none() {
            *path = candidates
                .iter()
                .find(|candidate| home.join(candidate).is_file())
                .map(|candidate| (*candidate).to_owned());
        }
    }
    attach(&mut config.mmdb, home, &["geoip.metadb", "Country.mmdb"]);
    attach(&mut config.geosite, home, &["geosite.dat"]);
    attach(&mut config.asn_mmdb, home, &["ASN.mmdb"]);
}

fn attach_vpn(
    config: &mut ClashConfigDef,
    fd: i32,
    gateway: &str,
    dns: &str,
) -> Result<(), String> {
    if fd < 0 {
        return Err("vpn mode requires a TUN descriptor".into());
    }
    let (ipv4, ipv6) = split_gateway(gateway)?;
    let tun = config.tun.get_or_insert_with(ClashTunConfig::default);
    tun.enable = true;
    tun.device_id = format!("fd://{fd}");
    tun.gateway = Some(
        ipv4.into_iter()
            .next()
            .ok_or("vpn mode requires an IPv4 gateway prefix")?,
    );
    tun.gateway_v6 = ipv6.into_iter().next();
    tun.mtu = Some(TUN_MTU);
    // Avoid the shared-profile desugarer's implicit any:53 while preserving
    // an explicitly supplied profile target list.
    if config.dns.enable && !dns.trim().is_empty() {
        tun.dns_hijack = Some(DnsHijack::List(dns_hijack_targets(dns)?));
    } else {
        tun.dns_hijack.get_or_insert_with(DnsHijack::default);
    }
    Ok(())
}

fn isolate_preview(config: &mut ClashConfigDef) {
    config.external_ui = None;
    config.external_ui_url = None;
    if let Some(tun) = config.tun.as_mut() {
        tun.enable = false;
    }
    config.port = None;
    config.socks_port = None;
    config.mixed_port = None;
    config.redir_port = None;
    config.tproxy_port = None;
    config.listeners = None;
    config.tunnels = None;
    config.inbound_provider = None;
    config.dns.listen = None;
}

fn ensure_safe_paths(home: &Path) -> Result<(), String> {
    static INSTALLED: OnceLock<Result<(), String>> = OnceLock::new();
    INSTALLED
        .get_or_init(|| {
            SafePaths::install(home, false)
                .map(|_| ())
                .map_err(|error| format!("install path policy: {error}"))
        })
        .clone()
}

fn install_callbacks(host: &Host<'_>, active: &Arc<AtomicBool>) {
    let ptr = HostPtr(host.0 as *const KernelHost);
    if host.0.protect.is_some() {
        let protect_active = active.clone();
        clash_lib::set_socket_protector(Some(Arc::new(move |fd: i32| {
            if !protect_active.load(Ordering::Acquire) {
                return true;
            }
            let host = Host(ptr.get());
            host.protect(fd)
        })));
    }
}

fn run(host: &Host<'_>, passthrough: bool) -> Result<(), String> {
    let mut fd_guard = TunFdGuard { fd: host.tun_fd() };

    let home = host.home();
    if home.is_empty() {
        return Err("missing home directory".into());
    }
    std::fs::create_dir_all(&home).map_err(|error| format!("create home: {error}"))?;
    allow_imported_profile_paths(Path::new(&home))?;
    ensure_safe_paths(Path::new(&home))?;

    let mode = host.mode();
    let raw = host.config();
    if raw.is_empty() {
        return Err("empty config".into());
    }
    let text = String::from_utf8(raw).map_err(|_| "config is not UTF-8".to_string())?;

    let mut profile: ClashConfigDef = text
        .parse()
        .map_err(|_| "invalid Clash profile YAML".to_string())?;
    if mode == "test" {
        clash_lib::Config::Def(profile)
            .try_parse()
            .map_err(|_| "Clash profile validation failed".to_string())?;
        return Ok(());
    }
    if mode != "vpn" && mode != "preview" {
        return Err(format!(
            "clash-rs only supports inherited TUN descriptors (vpn mode), preview and test (requested {mode})"
        ));
    }

    reset_stop();
    install_stop_signals();

    let preview = mode == "preview";
    let mut controller_sock = host.controller_sock();
    if !passthrough || preview {
        profile.external_controller = host.controller_http();
        profile.external_controller_ipc = None;
        if let Some(secret) = host.controller_secret() {
            profile.secret = Some(secret);
        }
        attach_local_geo(&mut profile, Path::new(&home));
    } else if profile
        .external_controller_ipc
        .as_ref()
        .is_some_and(|path| !path.is_empty())
    {
        controller_sock = None;
    }

    if preview {
        isolate_preview(&mut profile);
    } else {
        attach_vpn(&mut profile, host.tun_fd(), &host.gateway(), &host.dns())?;
    }
    let mut config = clash_lib::Config::Def(profile)
        .try_parse()
        .map_err(|_| "Clash profile validation failed".to_string())?;
    if !preview {
        config.tun.auto_route = false;
        config.tun.auto_detect_interface = Some(false);
    }
    let config = clash_lib::Config::Internal(config);
    let active = Arc::new(AtomicBool::new(true));
    let exited = Arc::new(AtomicBool::new(false));
    let mut cleanup = RunCleanup {
        active: active.clone(),
        exited: exited.clone(),
        watcher: None,
    };
    install_callbacks(host, &active);

    let options = clash_lib::Options {
        config,
        cwd: Some(home),
        rt: Some(clash_lib::TokioRuntime::MultiThread),
        log_file: None,
        config_path: None,
    };
    let overrides = clash_lib::StartupOverrides {
        controller_ipc: controller_sock,
        ..Default::default()
    };

    let watched_exit = exited.clone();
    cleanup.watcher = Some(std::thread::spawn(move || {
        while !watched_exit.load(Ordering::SeqCst) {
            if stop_requested() && clash_lib::shutdown() {
                break;
            }
            std::thread::sleep(Duration::from_millis(50));
        }
    }));

    if mode == "vpn" {
        fd_guard.disarm();
    }
    clash_lib::start_scaffold_with_overrides(options, overrides)
        .map_err(|error| format!("kernel exited with error: {error}"))
}

#[no_mangle]
pub extern "C" fn kernel_run(host: *const KernelHost, argc: i32, argv: *mut *mut c_char) -> i32 {
    let passthrough = unsafe { config_passthrough_requested(argc, argv) };
    run_entrypoint("clash-rs", host, |host| run(host, passthrough))
}

#[cfg(test)]
mod tests {
    use super::{attach_vpn, ClashConfigDef, DnsHijack};
    use clash_lib::TunStack;

    #[test]
    fn inherited_tun_preserves_profile_dns_and_stack_without_host_override() {
        let mut profile: ClashConfigDef = "
dns:
  enable: true
  nameserver: [https://dns.google/dns-query]
tun:
  stack: mixed
  dns-hijack: ['1.1.1.1:53']
"
        .parse()
        .unwrap();
        attach_vpn(&mut profile, 7, "172.19.0.1/30", "").unwrap();
        let tun = profile.tun.unwrap();
        assert!(matches!(tun.stack, Some(TunStack::Mixed)));
        assert!(matches!(&tun.dns_hijack, Some(DnsHijack::List(targets))
            if targets == &["1.1.1.1:53"]));
        assert_eq!(profile.dns.nameserver, ["https://dns.google/dns-query"]);
    }

    #[test]
    fn inherited_tun_does_not_intercept_dns_when_omitted_or_disabled() {
        for (profile, dns) in [
            ("dns: {enable: true}\ntun: {stack: mixed}", ""),
            ("dns: {enable: false}\ntun: {stack: mixed}", "0.0.0.0"),
        ] {
            let mut profile = profile.parse().unwrap();
            attach_vpn(&mut profile, 7, "172.19.0.1/30", dns).unwrap();
            assert!(matches!(
                profile.tun.unwrap().dns_hijack,
                Some(DnsHijack::Switch(false))
            ));
        }
    }

    #[test]
    fn explicit_host_dns_hijack_overrides_profile_targets() {
        let mut profile = "dns: {enable: true}\ntun: {dns-hijack: []}"
            .parse()
            .unwrap();
        attach_vpn(&mut profile, 7, "172.19.0.1/30", "0.0.0.0").unwrap();
        assert!(matches!(
            profile.tun.unwrap().dns_hijack,
            Some(DnsHijack::List(targets)) if targets == ["0.0.0.0:53"]
        ));
    }
}

//! clash-rs adapter for the YumeBox Shell ABI v3.

use std::ffi::{c_char, CStr};
use std::net::IpAddr;
use std::path::Path;
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::{Arc, OnceLock};
use std::thread::JoinHandle;
use std::time::Duration;

use clash_lib::SafePaths;
use kernel_abi::{
    allow_imported_profile_paths, close_fd, config_passthrough_requested, descriptor,
    dns_hijack_targets, install_stop_signals, is_privileged_listen_addr, reset_stop,
    run_entrypoint, split_gateway, stop_requested, Host, KernelHost, CAP_CONFIG_PASSTHROUGH,
    CAP_CONFIG_TEST, CAP_HTTP_CONTROLLER, CAP_PREVIEW, CAP_UNIX_CONTROLLER,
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
        | CAP_CONFIG_PASSTHROUGH,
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

fn yaml_string(value: &str) -> serde_yaml::Value {
    serde_yaml::Value::String(value.to_owned())
}

fn tun_stack(host: &Host<'_>) -> &'static str {
    match host.stack().trim() {
        "mips" => "mips",
        "system" => "system",
        "mixed" => "mixed",
        _ => "gvisor",
    }
}

fn default_nameservers_yaml() -> serde_yaml::Value {
    serde_yaml::Value::Sequence(vec![yaml_string("223.5.5.5"), yaml_string("8.8.8.8")])
}

fn has_non_empty_yaml_string(mapping: &serde_yaml::Mapping, key: &str) -> bool {
    mapping
        .get(&yaml_string(key))
        .and_then(|value| value.as_str())
        .is_some_and(|value| !value.trim().is_empty())
}

fn attach_local_geo(mapping: &mut serde_yaml::Mapping, home: &Path) {
    if !has_non_empty_yaml_string(mapping, "mmdb") {
        for candidate in ["geoip.metadb", "Country.mmdb"] {
            if home.join(candidate).is_file() {
                mapping.insert(yaml_string("mmdb"), yaml_string(candidate));
                break;
            }
        }
    }
    if !has_non_empty_yaml_string(mapping, "geosite") && home.join("geosite.dat").is_file() {
        mapping.insert(yaml_string("geosite"), yaml_string("geosite.dat"));
    }
    if !has_non_empty_yaml_string(mapping, "asn-mmdb") && home.join("ASN.mmdb").is_file() {
        mapping.insert(yaml_string("asn-mmdb"), yaml_string("ASN.mmdb"));
    }
}

fn is_uri_scheme(scheme: &str) -> bool {
    !scheme.is_empty()
        && scheme
            .bytes()
            .all(|byte| byte.is_ascii_alphanumeric() || matches!(byte, b'+' | b'-' | b'.'))
}

fn dns_entry_is_ip(entry: &str) -> bool {
    let without_fragment = entry.split('#').next().unwrap_or("").trim();
    if without_fragment.is_empty() {
        return false;
    }
    let authority = if let Some((scheme, rest)) = without_fragment.split_once("://") {
        if is_uri_scheme(scheme) {
            rest.split(['/', '?']).next().unwrap_or("")
        } else {
            without_fragment
        }
    } else {
        without_fragment
    };
    let host = if let Some(after_bracket) = authority.strip_prefix('[') {
        match after_bracket.split_once(']') {
            Some((host, _)) => host,
            None => return false,
        }
    } else if authority.parse::<IpAddr>().is_ok() {
        return true;
    } else if let Some((host, port)) = authority.rsplit_once(':') {
        if port.parse::<u16>().is_ok() {
            host
        } else {
            return false;
        }
    } else {
        authority
    };
    host.parse::<IpAddr>().is_ok()
}

fn sanitize_dns_entry(raw: &str, ip_only: bool) -> Option<String> {
    let trimmed = raw.trim();
    if trimmed.is_empty() || trimmed.eq_ignore_ascii_case("system") {
        return None;
    }
    let normalized = if let Some((scheme, rest)) = trimmed.split_once("://") {
        if is_uri_scheme(scheme) {
            if scheme.eq_ignore_ascii_case("h3") {
                format!("https://{rest}")
            } else if matches!(
                scheme.to_ascii_lowercase().as_str(),
                "udp" | "tcp" | "tls" | "https"
            ) {
                trimmed.to_owned()
            } else {
                return None;
            }
        } else {
            trimmed.to_owned()
        }
    } else {
        trimmed.to_owned()
    };
    if ip_only && !dns_entry_is_ip(&normalized) {
        return None;
    }
    Some(normalized)
}

fn sanitize_dns_sequence(value: &serde_yaml::Value, ip_only: bool) -> Vec<serde_yaml::Value> {
    let Some(items) = value.as_sequence() else {
        return Vec::new();
    };
    items
        .iter()
        .filter_map(|item| item.as_str())
        .filter_map(|raw| sanitize_dns_entry(raw, ip_only))
        .map(|entry| yaml_string(&entry))
        .collect()
}

fn sanitize_dns_mapping(dns: &mut serde_yaml::Mapping, vpn_mode: bool) {
    let nameserver_key = yaml_string("nameserver");
    let dns_enabled = dns
        .get(&yaml_string("enable"))
        .and_then(|value| value.as_bool())
        .unwrap_or(false);
    if let Some(existing) = dns.get(&nameserver_key) {
        let filtered = sanitize_dns_sequence(existing, false);
        if filtered.is_empty() && (vpn_mode || dns_enabled) {
            dns.insert(nameserver_key, default_nameservers_yaml());
        } else {
            dns.insert(nameserver_key, serde_yaml::Value::Sequence(filtered));
        }
    } else if vpn_mode || dns_enabled {
        dns.insert(nameserver_key, default_nameservers_yaml());
    }

    let default_key = yaml_string("default-nameserver");
    if let Some(existing) = dns.get(&default_key) {
        let filtered = sanitize_dns_sequence(existing, true);
        if filtered.is_empty() {
            dns.insert(default_key, default_nameservers_yaml());
        } else {
            dns.insert(default_key, serde_yaml::Value::Sequence(filtered));
        }
    }

    let fallback_key = yaml_string("fallback");
    if let Some(existing) = dns.get(&fallback_key) {
        let filtered = sanitize_dns_sequence(existing, false);
        dns.insert(fallback_key, serde_yaml::Value::Sequence(filtered));
    }

    let proxy_ns_key = yaml_string("proxy-server-nameserver");
    if let Some(existing) = dns.get(&proxy_ns_key) {
        let filtered = sanitize_dns_sequence(existing, false);
        if filtered.is_empty() {
            dns.remove(&proxy_ns_key);
        } else {
            dns.insert(proxy_ns_key, serde_yaml::Value::Sequence(filtered));
        }
    }

    let policy_key = yaml_string("nameserver-policy");
    if let Some(serde_yaml::Value::Mapping(policy)) = dns.get_mut(&policy_key) {
        let keys: Vec<serde_yaml::Value> = policy.keys().cloned().collect();
        for key in keys {
            let Some(value) = policy.get(&key) else {
                continue;
            };
            match value {
                serde_yaml::Value::String(single) => {
                    if let Some(clean) = sanitize_dns_entry(single, false) {
                        policy.insert(key, yaml_string(&clean));
                    } else {
                        policy.remove(&key);
                    }
                }
                serde_yaml::Value::Sequence(_) => {
                    let filtered = sanitize_dns_sequence(value, false);
                    if filtered.is_empty() {
                        policy.remove(&key);
                    } else {
                        policy.insert(key, serde_yaml::Value::Sequence(filtered));
                    }
                }
                _ => {}
            }
        }
    }
}

fn strip_privileged_dns_listen(dns: &mut serde_yaml::Mapping) {
    let listen_key = yaml_string("listen");
    match dns.get_mut(&listen_key) {
        Some(serde_yaml::Value::String(value)) if is_privileged_listen_addr(value) => {
            dns.remove(&listen_key);
        }
        Some(serde_yaml::Value::Mapping(listen_map)) => {
            for proto in ["udp", "tcp", "dot", "doh", "doh3"] {
                let proto_key = yaml_string(proto);
                let privileged = match listen_map.get(&proto_key) {
                    Some(serde_yaml::Value::String(addr)) => is_privileged_listen_addr(addr),
                    Some(serde_yaml::Value::Mapping(inner)) => inner
                        .get(&yaml_string("listen"))
                        .and_then(|value| value.as_str())
                        .is_some_and(is_privileged_listen_addr),
                    _ => false,
                };
                if privileged {
                    listen_map.remove(&proto_key);
                }
            }
            if listen_map.is_empty() {
                dns.remove(&listen_key);
            }
        }
        _ => {}
    }
}

fn ensure_dns_mapping(mapping: &mut serde_yaml::Mapping) -> &mut serde_yaml::Mapping {
    let key = yaml_string("dns");
    if !matches!(mapping.get(&key), Some(serde_yaml::Value::Mapping(_))) {
        mapping.insert(key.clone(), serde_yaml::Value::Mapping(serde_yaml::Mapping::new()));
    }
    match mapping.get_mut(&key) {
        Some(serde_yaml::Value::Mapping(dns)) => dns,
        _ => unreachable!(),
    }
}

fn prepare_yaml(
    host: &Host<'_>,
    home: &Path,
    mode: &str,
    controller_http: Option<&str>,
    controller_secret: Option<&str>,
    text: &str,
) -> Result<String, String> {
    let mut document: serde_yaml::Value =
        serde_yaml::from_str(text).map_err(|error| format!("parse config: {error}"))?;
    let Some(mapping) = document.as_mapping_mut() else {
        return Err("config root must be a mapping".into());
    };

    for key in [
        "interface-name",
        "interface",
        "external-controller",
        "external-controller-tls",
        "external-controller-unix",
        "external-controller-ipc",
        "external-ui",
        "external-ui-url",
    ] {
        mapping.remove(&yaml_string(key));
    }
    if let Some(addr) = controller_http.filter(|value| !value.is_empty()) {
        mapping.insert(yaml_string("external-controller"), yaml_string(addr));
        if let Some(secret) = controller_secret.filter(|value| !value.is_empty()) {
            mapping.insert(yaml_string("secret"), yaml_string(secret));
        }
    }
    mapping.insert(yaml_string("log-level"), yaml_string("error"));
    attach_local_geo(mapping, home);

    if mode == "vpn" {
        let fd = host.tun_fd();
        if fd < 0 {
            return Err("vpn mode requires a TUN descriptor".into());
        }
        let (v4, v6) = split_gateway(&host.gateway())?;
        let gateway = v4
            .first()
            .ok_or_else(|| "vpn mode requires an IPv4 gateway prefix".to_string())?;
        let gateway_v6 = v6.first();
        let dns_targets = dns_hijack_targets(&host.dns())?;
        if dns_targets.is_empty() {
            return Err("vpn mode requires at least one DNS hijack target".into());
        }

        let dns = ensure_dns_mapping(mapping);
        strip_privileged_dns_listen(dns);
        if !dns
            .get(&yaml_string("enable"))
            .and_then(|value| value.as_bool())
            .unwrap_or(false)
        {
            dns.insert(yaml_string("enable"), serde_yaml::Value::Bool(true));
        }
        sanitize_dns_mapping(dns, true);

        let mut tun = serde_yaml::Mapping::new();
        tun.insert(yaml_string("enable"), serde_yaml::Value::Bool(true));
        tun.insert(yaml_string("device-id"), yaml_string(&format!("fd://{fd}")));
        tun.insert(yaml_string("auto-route"), serde_yaml::Value::Bool(false));
        tun.insert(
            yaml_string("auto-detect-interface"),
            serde_yaml::Value::Bool(false),
        );
        tun.insert(yaml_string("mtu"), serde_yaml::Value::from(TUN_MTU));
        tun.insert(yaml_string("gateway"), yaml_string(gateway));
        if let Some(gateway_v6) = gateway_v6 {
            tun.insert(yaml_string("gateway-v6"), yaml_string(gateway_v6));
        }
        tun.insert(yaml_string("stack"), yaml_string(tun_stack(host)));
        tun.insert(
            yaml_string("dns-hijack"),
            serde_yaml::Value::Sequence(
                dns_targets
                    .iter()
                    .map(|target| yaml_string(target))
                    .collect(),
            ),
        );
        mapping.insert(yaml_string("tun"), serde_yaml::Value::Mapping(tun));
    } else {
        if let Some(serde_yaml::Value::Mapping(dns)) = mapping.get_mut(&yaml_string("dns")) {
            dns.remove(&yaml_string("listen"));
            sanitize_dns_mapping(dns, false);
        }
        let mut tun = serde_yaml::Mapping::new();
        tun.insert(yaml_string("enable"), serde_yaml::Value::Bool(false));
        mapping.insert(yaml_string("tun"), serde_yaml::Value::Mapping(tun));
    }

    serde_yaml::to_string(&document).map_err(|error| format!("serialize config: {error}"))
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

    if mode == "test" {
        clash_lib::Config::Str(text)
            .try_parse()
            .map_err(|error| format!("config validation failed: {error}"))?;
        return Ok(());
    }
    if mode != "vpn" && mode != "preview" {
        return Err(format!(
            "clash-rs only supports inherited TUN descriptors (vpn mode), preview and test (requested {mode})"
        ));
    }

    reset_stop();
    install_stop_signals();

    let mut controller_sock = host.controller_sock();
    let config = if passthrough {
        let mut config = clash_lib::Config::Str(text)
            .try_parse()
            .map_err(|error| error.to_string())?;
        if config
            .general
            .controller
            .external_controller_ipc
            .as_ref()
            .is_some_and(|path| !path.is_empty())
        {
            controller_sock = None;
        }
        if mode == "vpn" {
            let fd = host.tun_fd();
            if fd < 0 {
                return Err("vpn mode requires a TUN descriptor".into());
            }
            let (ipv4, ipv6) = split_gateway(&host.gateway())?;
            config.tun.enable = true;
            config.tun.device_id = format!("fd://{fd}");
            config.tun.gateway = ipv4
                .first()
                .ok_or("vpn mode requires an IPv4 gateway prefix")?
                .parse()
                .map_err(|error| format!("invalid IPv4 gateway: {error}"))?;
            config.tun.gateway_v6 = ipv6
                .first()
                .map(|value| value.parse())
                .transpose()
                .map_err(|error| format!("invalid IPv6 gateway: {error}"))?;
            config.tun.auto_route = false;
            config.tun.auto_detect_interface = Some(false);
            config.tun.mtu = Some(TUN_MTU);
        }
        clash_lib::Config::Internal(config)
    } else {
        let yaml = prepare_yaml(
            host,
            Path::new(&home),
            &mode,
            host.controller_http().as_deref(),
            host.controller_secret().as_deref(),
            &text,
        )?;
        clash_lib::Config::Str(yaml)
    };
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
    use super::{dns_entry_is_ip, sanitize_dns_entry, sanitize_dns_mapping};

    #[test]
    fn sanitize_dns_entry_rewrites_h3_and_filters_unsupported_schemes() {
        assert_eq!(sanitize_dns_entry("system", false), None);
        assert_eq!(sanitize_dns_entry("system://", false), None);
        assert_eq!(sanitize_dns_entry("quic://dns.adguard.com", false), None);
        assert_eq!(sanitize_dns_entry("dhcp://en0", false), None);
        assert_eq!(
            sanitize_dns_entry("h3://1.1.1.1/dns-query", false),
            Some("https://1.1.1.1/dns-query".into())
        );
        assert_eq!(
            sanitize_dns_entry("https://dns.google/dns-query", false),
            Some("https://dns.google/dns-query".into())
        );
        assert_eq!(sanitize_dns_entry("https://dns.google/dns-query", true), None);
        assert_eq!(
            sanitize_dns_entry("https://1.1.1.1/dns-query#DIRECT", true),
            Some("https://1.1.1.1/dns-query#DIRECT".into())
        );
    }

    #[test]
    fn dns_entry_is_ip_recognizes_v4_v6_and_ports() {
        assert!(dns_entry_is_ip("223.5.5.5"));
        assert!(dns_entry_is_ip("223.5.5.5:53#DIRECT"));
        assert!(dns_entry_is_ip("2001:4860:4860::8888"));
        assert!(dns_entry_is_ip("[2001:4860:4860::8888]:53"));
        assert!(dns_entry_is_ip("tls://[2606:4700::1111]:853"));
        assert!(!dns_entry_is_ip("dns.alidns.com"));
        assert!(!dns_entry_is_ip("tls://dns.google:853"));
    }

    #[test]
    fn sanitize_dns_mapping_backfills_empty_lists() {
        let mut dns: serde_yaml::Mapping = serde_yaml::from_str(
            r#"
            enable: true
            default-nameserver: ["https://dns.google/dns-query"]
            nameserver: ["quic://dns.adguard.com", "h3://1.1.1.1/dns-query"]
            proxy-server-nameserver: ["quic://dns.example"]
            "#,
        )
        .unwrap();
        sanitize_dns_mapping(&mut dns, true);
        let default_ns = dns["default-nameserver"].as_sequence().unwrap();
        assert_eq!(default_ns.len(), 2);
        let ns = dns["nameserver"].as_sequence().unwrap();
        assert_eq!(ns[0].as_str(), Some("https://1.1.1.1/dns-query"));
        assert!(!dns.contains_key(&serde_yaml::Value::String("proxy-server-nameserver".into())));
    }
}

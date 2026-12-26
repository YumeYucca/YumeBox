//! meow-rs adapter for the YumeBox Shell ABI v3.

use std::ffi::{c_char, CStr};
use std::sync::Arc;

use kernel_abi::{
    allow_imported_profile_paths, close_fd, config_passthrough_requested, descriptor,
    run_entrypoint, split_gateway, Host, KernelHost, CAP_CONFIG_PASSTHROUGH, CAP_CONFIG_TEST,
    CAP_HTTP_CONTROLLER, CAP_PREVIEW, CAP_PROFILE_POLICY, CAP_UID_RULES, CAP_UNIX_CONTROLLER,
};

const RUNTIME: &CStr = unsafe { CStr::from_bytes_with_nul_unchecked(b"meow-rs\0") };
const VERSION: &CStr = unsafe {
    CStr::from_bytes_with_nul_unchecked(concat!(env!("CARGO_PKG_VERSION"), "\0").as_bytes())
};

static DESCRIPTOR: kernel_abi::KernelDescriptor = descriptor(
    RUNTIME,
    VERSION,
    CAP_PREVIEW
        | CAP_CONFIG_TEST
        | CAP_UID_RULES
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

struct EmbeddedCleanup {
    clear_protector: bool,
}

impl Drop for EmbeddedCleanup {
    fn drop(&mut self) {
        if let Some(fd) = meow_common::take_inherited_tun_fd() {
            close_fd(fd);
        }
        meow_common::clear_host_resolver();
        #[cfg(any(target_os = "android", target_env = "ohos"))]
        if self.clear_protector {
            meow_common::clear_socket_protector();
        }
        let _ = self.clear_protector;
    }
}

fn yaml_string(value: &str) -> serde_yaml::Value {
    serde_yaml::Value::String(value.to_owned())
}

fn prepare_yaml(
    mode: &str,
    controller_sock: Option<&str>,
    controller_http: Option<&str>,
    controller_secret: Option<&str>,
    config: &[u8],
) -> Result<String, String> {
    let mut document: serde_yaml::Value =
        serde_yaml::from_slice(config).map_err(|_| "invalid Meow profile YAML".to_string())?;
    let Some(mapping) = document.as_mapping_mut() else {
        return Err("config root must be a mapping".into());
    };

    for key in [
        "external-controller",
        "external-controller-tls",
        "external-controller-unix",
        "external-controller-pipe",
    ] {
        mapping.remove(&yaml_string(key));
    }
    if let Some(socket) = controller_sock.filter(|value| !value.is_empty()) {
        mapping.insert(yaml_string("external-controller-unix"), yaml_string(socket));
    }
    if let Some(addr) = controller_http.filter(|value| !value.is_empty()) {
        mapping.insert(yaml_string("external-controller"), yaml_string(addr));
        if let Some(secret) = controller_secret.filter(|value| !value.is_empty()) {
            mapping.insert(yaml_string("secret"), yaml_string(secret));
        }
    }
    if mode == "preview" {
        for key in [
            "port",
            "http-port",
            "http_port",
            "socks-port",
            "mixed-port",
            "redir-port",
            "tproxy-port",
            "listeners",
            "tunnels",
            "inbound-providers",
            "tun",
            "ntp",
            "geo-auto-update",
        ] {
            mapping.remove(&yaml_string(key));
        }
        if let Some(serde_yaml::Value::Mapping(dns)) = mapping.get_mut(&yaml_string("dns")) {
            dns.remove(&yaml_string("listen"));
        }
    }

    serde_yaml::to_string(&document).map_err(|error| format!("serialize config: {error}"))
}

#[cfg(any(target_os = "android", target_env = "ohos"))]
fn install_socket_protector(host: &Host<'_>) -> bool {
    if host.0.protect.is_none() {
        return false;
    }
    struct HostProtector(HostPtr);
    impl meow_common::SocketProtector for HostProtector {
        fn protect(&self, fd: i32) -> std::io::Result<()> {
            if Host(self.0.get()).protect(fd) {
                Ok(())
            } else {
                Err(std::io::Error::new(
                    std::io::ErrorKind::PermissionDenied,
                    "VpnService rejected socket",
                ))
            }
        }
    }
    meow_common::set_socket_protector(Arc::new(HostProtector(HostPtr(
        host.0 as *const KernelHost,
    ))));
    true
}

#[cfg(not(any(target_os = "android", target_env = "ohos")))]
fn install_socket_protector(_host: &Host<'_>) -> bool {
    false
}

fn run(host: &Host<'_>, passthrough: bool) -> Result<(), String> {
    let mut fd_guard = TunFdGuard { fd: host.tun_fd() };

    let mode = host.mode();
    if mode != "vpn" && mode != "preview" && mode != "test" {
        return Err(format!(
            "mode {mode} is not supported: meow-rs only supports inherited TUN descriptors (vpn mode), preview and test"
        ));
    }
    let home = host.home();
    if home.is_empty() {
        return Err("missing home directory".into());
    }
    allow_imported_profile_paths(std::path::Path::new(&home))?;
    let config = host.config();
    if config.is_empty() {
        return Err("empty config".into());
    }
    let controller_sock = host.controller_sock();
    let controller_http = host.controller_http();
    let controller_secret = host.controller_secret();
    if mode != "test" && controller_sock.is_none() && controller_http.is_none() {
        return Err(format!(
            "{mode} mode requires a controller socket or HTTP address"
        ));
    }

    let has_protect = install_socket_protector(host);
    let _cleanup = EmbeddedCleanup {
        clear_protector: has_protect,
    };

    let owned_config = if mode == "test" || (passthrough && mode == "vpn") {
        None
    } else {
        Some(prepare_yaml(
            &mode,
            controller_sock.as_deref(),
            controller_http.as_deref(),
            controller_secret.as_deref(),
            &config,
        )?)
    };
    let payload = owned_config
        .as_deref()
        .map(str::as_bytes)
        .unwrap_or(&config);

    let embedded_host = if mode == "vpn" {
        let fd = host.tun_fd();
        if fd < 0 {
            return Err("vpn mode requires a TUN descriptor".into());
        }
        let (ipv4, ipv6) = split_gateway(&host.gateway())?;
        let gateway = ipv4
            .into_iter()
            .next()
            .ok_or("vpn mode requires an IPv4 gateway prefix")?;
        let dns = host.dns();
        if !dns.is_empty() && dns != "0.0.0.0" {
            return Err("Meow VPN supports only a wildcard DNS hijack target".into());
        }
        meow_common::set_inherited_tun_fd(fd);
        fd_guard.disarm();
        Some(meow_embed::EmbeddedHost {
            gateway,
            gateway_v6: ipv6.into_iter().next(),
            controller_unix: controller_sock,
            hijack_dns: !dns.is_empty(),
        })
    } else {
        None
    };
    meow_embed::embed_run(&home, &mode, payload, embedded_host)
}

#[no_mangle]
pub extern "C" fn kernel_run(host: *const KernelHost, argc: i32, argv: *mut *mut c_char) -> i32 {
    let passthrough = unsafe { config_passthrough_requested(argc, argv) };
    run_entrypoint("meow-rs", host, |host| run(host, passthrough))
}

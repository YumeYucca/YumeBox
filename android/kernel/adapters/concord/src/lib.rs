//! Concord adapter for the YumeBox Shell ABI v3.

use std::collections::{HashMap, VecDeque};
use std::ffi::{c_char, CStr, OsStr};
use std::net::SocketAddr;
use std::os::fd::{FromRawFd, OwnedFd};
use std::path::{Component, Path, PathBuf};
use std::sync::atomic::{AtomicBool, AtomicU64, Ordering};
use std::sync::{Arc, Condvar, Mutex};
use std::time::{Duration, Instant};

use concord::core::Core;
use concord::platform::PlatformHost;
use concord_proto::types::{ApplySetup, HostSettings};
use kernel_abi::{
    close_fd, config_passthrough_requested, descriptor, install_stop_signals, reset_stop,
    run_entrypoint, split_addresses, split_gateway, wait_for_stop, Host, KernelHost,
    CAP_CONFIG_PASSTHROUGH, CAP_CONFIG_TEST, CAP_HTTP_CONTROLLER, CAP_PREVIEW, CAP_PROFILE_POLICY,
    CAP_UID_RULES, CAP_UNIX_CONTROLLER,
};

const RUNTIME: &CStr = unsafe { CStr::from_bytes_with_nul_unchecked(b"concord\0") };
const VERSION: &CStr = unsafe {
    CStr::from_bytes_with_nul_unchecked(concat!(env!("CARGO_PKG_VERSION"), "\0").as_bytes())
};
const RPC_TIMEOUT: Duration = Duration::from_secs(120);

static NEXT_ID: AtomicU64 = AtomicU64::new(1);

static DESCRIPTOR: kernel_abi::KernelDescriptor = descriptor(
    RUNTIME,
    VERSION,
    CAP_PREVIEW
        | CAP_CONFIG_TEST
        | CAP_UID_RULES
        | CAP_HTTP_CONTROLLER
        | CAP_UNIX_CONTROLLER
        | CAP_CONFIG_PASSTHROUGH
        | CAP_PROFILE_POLICY,
);

#[no_mangle]
pub extern "C" fn kernel_descriptor() -> *const kernel_abi::KernelDescriptor {
    &DESCRIPTOR
}

#[derive(Clone, Copy)]
struct HostPtr(*const KernelHost);

// SAFETY: `AndroidHost::active` is cleared and `Core` (with its Tokio runtime) is dropped before
// `kernel_run` returns, so no callback accesses `KernelHost` after it leaves scope.
unsafe impl Send for HostPtr {}
unsafe impl Sync for HostPtr {}

struct AndroidHost {
    host: HostPtr,
    active: AtomicBool,
    owners: Mutex<HashMap<i32, String>>,
}

impl PlatformHost for AndroidHost {
    fn protect(&self, fd: i32) -> bool {
        if !self.active.load(Ordering::Acquire) {
            return false;
        }
        let host = Host(unsafe { &*self.host.0 });
        host.protect(fd)
    }

    fn resolve_uid(&self, protocol: i32, source: &str, target: &str) -> i32 {
        if !self.active.load(Ordering::Acquire) {
            return -1;
        }
        let (Ok(source), Ok(target)) = (source.parse::<SocketAddr>(), target.parse::<SocketAddr>())
        else {
            return -1;
        };
        let host = Host(unsafe { &*self.host.0 });
        match host.resolve_owner(protocol, source, target) {
            Some((uid, package)) => {
                if uid >= 0 {
                    if let Ok(mut owners) = self.owners.lock() {
                        if package.is_empty() {
                            owners.remove(&uid);
                        } else {
                            owners.insert(uid, package);
                        }
                    }
                }
                uid
            }
            None => -1,
        }
    }

    fn resolve_package(&self, uid: i32) -> String {
        if !self.active.load(Ordering::Acquire) {
            return String::new();
        }
        self.owners
            .lock()
            .ok()
            .and_then(|owners| owners.get(&uid).cloned())
            .unwrap_or_default()
    }
}

struct RpcInner {
    queue: VecDeque<Vec<u8>>,
    closed: bool,
}

struct Rpc {
    inner: Mutex<RpcInner>,
    ready: Condvar,
}

struct RpcReceiver {
    rpc: Arc<Rpc>,
}

impl concord_ffi::Receiver for RpcReceiver {
    fn deliver(&mut self, message: Vec<u8>) -> bool {
        let Ok(mut inner) = self.rpc.inner.lock() else {
            return false;
        };
        if inner.closed {
            return false;
        }
        inner.queue.push_back(message);
        self.rpc.ready.notify_all();
        true
    }
}

impl Drop for RpcReceiver {
    fn drop(&mut self) {
        if let Ok(mut inner) = self.rpc.inner.lock() {
            inner.closed = true;
        }
        self.rpc.ready.notify_all();
    }
}

struct Session {
    id: u64,
    hub: Arc<concord_ffi::Hub>,
    rpc: Arc<Rpc>,
}

impl Session {
    fn open(hub: &Arc<concord_ffi::Hub>) -> Result<Self, String> {
        let rpc = Arc::new(Rpc {
            inner: Mutex::new(RpcInner {
                queue: VecDeque::new(),
                closed: false,
            }),
            ready: Condvar::new(),
        });
        let id = hub.open(Box::new(RpcReceiver { rpc: rpc.clone() }));
        if id == 0 {
            return Err("failed to open concord RPC session".into());
        }
        Ok(Self {
            id,
            hub: hub.clone(),
            rpc,
        })
    }

    fn call(&self, method: &str, params: serde_json::Value) -> Result<serde_json::Value, String> {
        let id = NEXT_ID.fetch_add(1, Ordering::Relaxed);
        let request = serde_json::json!({"id": id, "method": method, "params": params});
        let bytes = request.to_string().into_bytes();
        if !self.hub.send(self.id, &bytes) {
            return Err(format!("failed to send {method}"));
        }
        let rpc = &self.rpc;
        let deadline = Instant::now() + RPC_TIMEOUT;
        loop {
            let mut inner = rpc
                .inner
                .lock()
                .map_err(|_| "RPC state poisoned".to_string())?;
            while inner.queue.is_empty() && !inner.closed {
                let remaining = deadline
                    .checked_duration_since(Instant::now())
                    .ok_or_else(|| format!("{method} timed out"))?;
                let (guard, timeout) = rpc
                    .ready
                    .wait_timeout(inner, remaining)
                    .map_err(|_| "RPC state poisoned".to_string())?;
                inner = guard;
                if timeout.timed_out() && inner.queue.is_empty() && !inner.closed {
                    return Err(format!("{method} timed out"));
                }
            }
            let raw = match inner.queue.pop_front() {
                Some(raw) => raw,
                None => return Err(format!("{method} failed: session closed")),
            };
            drop(inner);
            let Ok(message) = serde_json::from_slice::<serde_json::Value>(&raw) else {
                continue;
            };
            if message.get("id").and_then(|value| value.as_u64()) != Some(id) {
                continue;
            }
            if let Some(error) = message.get("error") {
                let text = error
                    .get("message")
                    .and_then(|value| value.as_str())
                    .map(str::to_owned)
                    .unwrap_or_else(|| error.to_string());
                return Err(format!("{method} failed: {text}"));
            }
            return Ok(message
                .get("result")
                .cloned()
                .unwrap_or(serde_json::Value::Null));
        }
    }
}

impl Drop for Session {
    fn drop(&mut self) {
        self.hub.close(self.id);
    }
}

/// Honors the ABI's `tun_fd` ownership: closes the descriptor unless handed to `Hub::adopt_fd`.
struct TunFdGuard {
    fd: i32,
}

impl TunFdGuard {
    fn new(fd: i32) -> Self {
        Self { fd }
    }

    fn adopt(&mut self, hub: &concord_ffi::Hub) -> u64 {
        let fd = self.fd;
        if fd < 0 {
            return 0;
        }
        self.fd = -1;
        // SAFETY: the ABI transferred sole ownership of `fd` to this adapter.
        let owned = unsafe { OwnedFd::from_raw_fd(fd) };
        hub.adopt_fd(owned)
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

fn extract_secret_value(root: &serde_json::Map<String, serde_json::Value>) -> Option<String> {
    match root.get("secret")? {
        serde_json::Value::String(value) => {
            if value.trim().is_empty() {
                None
            } else {
                Some(value.clone())
            }
        }
        serde_json::Value::Number(value) => Some(value.to_string()),
        _ => None,
    }
}

// Concord confines provider reads and cache writes to its home. Only the
// app's pre-isolated import paths need mapping; keep the profile UUID and
// full filename so concurrent profiles cannot reuse each other's cache.
fn isolated_provider_path<'a>(raw: &'a str, kind: &str) -> Option<&'a Path> {
    let relative = Path::new(raw).strip_prefix("../imported").ok()?;
    let mut parts = relative.components();
    let Some(Component::Normal(profile)) = parts.next() else {
        return None;
    };
    let profile = profile.to_str()?;
    if profile.len() != 36 || !profile.bytes().all(|c| c.is_ascii_hexdigit() || c == b'-') {
        return None;
    }
    if parts.next()? != Component::Normal(OsStr::new("providers"))
        || parts.next()? != Component::Normal(OsStr::new(kind))
        || parts.as_path().as_os_str().is_empty()
        || !parts.all(|part| matches!(part, Component::Normal(_)))
    {
        return None;
    }
    Some(relative)
}

fn rehome_providers(
    home: &Path,
    root: &mut concord_config::Map,
    section: &str,
    kind: &str,
) -> Result<bool, String> {
    let Some(serde_json::Value::Object(providers)) = root.get_mut(section) else {
        return Ok(false);
    };
    let mut modified = false;
    for provider in providers
        .values_mut()
        .filter_map(serde_json::Value::as_object_mut)
    {
        let Some(path) = provider
            .get("path")
            .and_then(serde_json::Value::as_str)
            .and_then(|path| isolated_provider_path(path, kind))
        else {
            continue;
        };
        let file_provider =
            provider.get("type").and_then(serde_json::Value::as_str) == Some("file");
        let import_root = home.join("../imported");
        let src = import_root.join(path);
        let relative = Path::new("providers/isolated").join(path);
        let dest = home.join(&relative);
        match src.canonicalize() {
            Ok(actual) => {
                let expected = import_root
                    .canonicalize()
                    .map_err(|error| format!("resolve imported providers: {error}"))?
                    .join(path);
                if actual != expected || !actual.is_file() {
                    return Err("imported provider path does not identify a scoped file".into());
                }
                let parent = dest.parent().expect("provider has a parent");
                std::fs::create_dir_all(parent)
                    .map_err(|error| format!("create provider cache directory: {error}"))?;
                let expected_parent = home
                    .canonicalize()
                    .map_err(|error| format!("resolve provider cache root: {error}"))?
                    .join(relative.parent().expect("provider has a relative parent"));
                if parent.canonicalize().ok().as_ref() != Some(&expected_parent)
                    || dest
                        .symlink_metadata()
                        .is_ok_and(|metadata| !metadata.is_file())
                {
                    return Err("provider cache path is not a scoped regular file".into());
                }
                let source_time = actual.metadata().and_then(|metadata| metadata.modified());
                let dest_time = dest.metadata().and_then(|metadata| metadata.modified());
                if file_provider
                    || !matches!((source_time, dest_time), (Ok(src), Ok(dst)) if src <= dst)
                {
                    std::fs::copy(actual, dest)
                        .map_err(|error| format!("copy imported provider: {error}"))?;
                }
            }
            Err(error) if error.kind() == std::io::ErrorKind::NotFound => {
                if file_provider {
                    return Err("imported provider file is missing".into());
                }
            }
            Err(error) => return Err(format!("read imported provider: {error}")),
        }
        provider.insert(
            "path".into(),
            serde_json::Value::String(relative.to_string_lossy().into_owned()),
        );
        modified = true;
    }
    Ok(modified)
}

struct PreparedProfile {
    bytes: Vec<u8>,
    secret: Option<String>,
    dns_enabled: bool,
}

fn prepare_config(
    home: &Path,
    bytes: Vec<u8>,
    preview: bool,
    passthrough: bool,
) -> Result<PreparedProfile, String> {
    let text = std::str::from_utf8(&bytes).map_err(|_| "config is not UTF-8".to_string())?;
    let mut doc = concord_config::yaml::parse_document(text)
        .map_err(|_| "invalid Concord profile YAML".to_string())?;
    let secret = if passthrough {
        None
    } else {
        extract_secret_value(&doc.root)
    };
    let dns_enabled = doc
        .root
        .get("dns")
        .and_then(|dns| dns.get("enable"))
        .and_then(serde_json::Value::as_bool)
        .unwrap_or(false);
    let mut modified = false;
    if preview {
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
            modified |= doc.root.remove(key).is_some();
        }
        if let Some(serde_json::Value::Object(dns)) = doc.root.get_mut("dns") {
            modified |= dns.remove("listen").is_some();
        }
    } else if doc
        .root
        .get("listeners")
        .and_then(serde_json::Value::as_array)
        .is_some_and(|listeners| {
            listeners.iter().any(|listener| {
                listener
                    .get("type")
                    .and_then(serde_json::Value::as_str)
                    .is_some_and(|kind| kind.eq_ignore_ascii_case("tun"))
            })
        })
    {
        return Err(
            "listeners: type tun cannot be combined with the inherited TUN descriptor".into(),
        );
    }
    if !passthrough {
        modified |= rehome_providers(home, &mut doc.root, "proxy-providers", "proxies")?;
        modified |= rehome_providers(home, &mut doc.root, "rule-providers", "rules")?;
    }
    Ok(PreparedProfile {
        bytes: if modified {
            doc.to_text().into_bytes()
        } else {
            bytes
        },
        secret,
        dns_enabled,
    })
}

fn tun_addresses(host: &Host<'_>) -> Result<Vec<String>, String> {
    if host.tun_fd() < 0 {
        return Err("vpn mode requires a TUN descriptor".into());
    }
    let (mut addresses, ipv6) = split_gateway(&host.gateway())?;
    if addresses.is_empty() {
        return Err("gateway must contain an IPv4 prefix".into());
    }
    addresses.extend(ipv6);
    Ok(addresses)
}

fn run(host: &Host<'_>, passthrough: bool) -> Result<(), String> {
    let mut tun_fd = TunFdGuard::new(host.tun_fd());
    let home = host.home();
    if home.is_empty() {
        return Err("missing home directory".into());
    }
    let home_path = PathBuf::from(&home);
    std::fs::create_dir_all(&home_path).map_err(|error| format!("create home: {error}"))?;

    let config = host.config();
    if config.is_empty() {
        return Err("empty config".into());
    }
    let mode = host.mode();
    if mode != "vpn" && mode != "preview" && mode != "test" {
        return Err(format!(
            "unsupported mode {mode}: concord only runs as a VPN/preview/test core"
        ));
    }
    let controller_sock = host.controller_sock();
    let controller_http = host.controller_http();
    if mode != "test" && controller_sock.is_none() && controller_http.is_none() {
        return Err(format!(
            "{mode} mode requires a controller socket or HTTP address"
        ));
    }
    let preview = mode == "preview";
    let passthrough = passthrough && !preview;
    let addresses = (mode == "vpn").then(|| tun_addresses(host)).transpose()?;

    let core = Core::<AndroidHost>::new(None)
        .map_err(|error| format!("failed to start concord core: {error}"))?;
    let android_host = Arc::new(AndroidHost {
        host: HostPtr(host.0 as *const KernelHost),
        active: AtomicBool::new(true),
        owners: Mutex::new(HashMap::new()),
    });
    core.set_platform_host(Some(android_host.clone()));

    let outcome = (|| -> Result<(), String> {
        let session = Session::open(core.as_ref().hub())?;
        session.call(
            "core.hello",
            serde_json::json!({
                "protocol": {"min": 1, "max": 1},
                "client": {"name": "YumeBox", "version": env!("CARGO_PKG_VERSION")}
            }),
        )?;
        session.call(
            "core.init",
            serde_json::json!({"home": home, "sdkInt": host.sdk()}),
        )?;

        if mode == "test" {
            core.as_ref()
                .validate_embedded_profile(config)
                .map_err(|_| "Concord profile validation failed".to_string())?;
            println!("configuration file test is successful");
            return Ok(());
        }

        let profile = prepare_config(&home_path, config, preview, passthrough)?;

        reset_stop();
        install_stop_signals();

        let mut engine_started = false;
        let mut tun_adopted = false;
        let mut tun_started = false;
        let run_result = (|| -> Result<(), String> {
            let setup = if passthrough {
                ApplySetup::default()
            } else {
                ApplySetup {
                    host: Some(HostSettings {
                        // Absent fields keep the previous apply. IPC-only launches must close TCP.
                        external_controller: Some(controller_http.unwrap_or_default()),
                        secret: Some(
                            host.controller_secret()
                                .or(profile.secret)
                                .unwrap_or_default(),
                        ),
                        ..Default::default()
                    }),
                    ..Default::default()
                }
            };
            core.as_ref()
                .apply_embedded_profile(profile.bytes, setup)
                .map_err(|_| "Concord did not accept the profile".to_string())?;
            session.call("engine.start", serde_json::json!({}))?;
            engine_started = true;

            if let Some(address) = addresses {
                let dns: Vec<_> = if profile.dns_enabled {
                    split_addresses(&host.dns())?
                        .into_iter()
                        .map(|ip| ip.to_string())
                        .collect()
                } else {
                    Vec::new()
                };
                let handle = tun_fd.adopt(core.as_ref().hub());
                if handle == 0 {
                    return Err("failed to hand TUN descriptor to concord".into());
                }
                tun_adopted = true;
                session.call(
                    "tun.start",
                    serde_json::json!({
                        "source": {"kind": "inherited", "handle": handle},
                        "mtu": 1500,
                        "address": address,
                        "dns": dns,
                        "use_profile_tun_options": true
                    }),
                )?;
                tun_started = true;
            }

            if let Some(path) = controller_sock {
                core.as_ref()
                    .listen_unix(&path)
                    .map_err(|error| format!("bind controller socket: {error}"))?;
            }
            wait_for_stop();
            Ok(())
        })();

        if tun_adopted {
            let _ = session.call("tun.stop", serde_json::json!({}));
        }
        if engine_started && !tun_started {
            let _ = session.call("engine.stop", serde_json::json!({}));
        }
        run_result
    })();

    android_host.active.store(false, Ordering::SeqCst);
    core.set_platform_host(None);
    drop(core);
    outcome
}

#[no_mangle]
pub extern "C" fn kernel_run(host: *const KernelHost, argc: i32, argv: *mut *mut c_char) -> i32 {
    let passthrough = unsafe { config_passthrough_requested(argc, argv) };
    run_entrypoint("concord", host, |host| run(host, passthrough))
}

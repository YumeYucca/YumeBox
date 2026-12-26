//! Concord adapter for the YumeBox Shell ABI v3.

use std::collections::{HashMap, VecDeque};
use std::ffi::{c_char, CStr};
use std::net::SocketAddr;
use std::os::fd::{FromRawFd, OwnedFd};
use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicBool, AtomicU64, Ordering};
use std::sync::{Arc, Condvar, Mutex};
use std::time::{Duration, Instant};

use concord::core::Core;
use concord::platform::PlatformHost;
use concord_proto::types::{ApplySetup, ApplySource, ConfigApplyParams, HostSettings};
use kernel_abi::{
    close_fd, config_passthrough_requested, descriptor, install_stop_signals,
    is_privileged_listen_addr, normalize_lexical, provider_path_escapes, reset_stop,
    run_entrypoint, safe_provider_relative, split_addresses, split_gateway, wait_for_stop, Host,
    KernelHost, CAP_CONFIG_PASSTHROUGH, CAP_CONFIG_TEST, CAP_HTTP_CONTROLLER, CAP_PREVIEW,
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
        | CAP_CONFIG_PASSTHROUGH,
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
            return Ok(message.get("result").cloned().unwrap_or(serde_json::Value::Null));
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

fn should_copy_provider(src: &Path, dest: &Path) -> bool {
    if !src.is_file() || normalize_lexical(src) == normalize_lexical(dest) {
        return false;
    }
    let Ok(src_meta) = src.metadata() else {
        return false;
    };
    let Ok(dest_meta) = dest.metadata() else {
        return true;
    };
    match (src_meta.modified(), dest_meta.modified()) {
        (Ok(src_time), Ok(dest_time)) => src_time > dest_time,
        _ => false,
    }
}

fn rehome_providers(
    host: &Host<'_>,
    home_path: &Path,
    root: &mut serde_json::Map<String, serde_json::Value>,
    section: &str,
    kind: &str,
) -> bool {
    let Some(serde_json::Value::Object(providers)) = root.get_mut(section) else {
        return false;
    };
    let mut modified = false;
    for (name, entry) in providers.iter_mut() {
        let Some(provider) = entry.as_object_mut() else {
            continue;
        };
        let Some(raw_path) = provider
            .get("path")
            .and_then(|v| v.as_str())
            .map(str::to_owned)
        else {
            continue;
        };
        let trimmed = raw_path.trim();
        if trimmed.is_empty() || !provider_path_escapes(home_path, trimmed) {
            continue;
        }
        let raw_p = Path::new(trimmed);
        let src = if raw_p.is_absolute() {
            PathBuf::from(raw_p)
        } else {
            home_path.join(raw_p)
        };
        let new_rel = safe_provider_relative(kind, name, trimmed);
        let dest = home_path.join(&new_rel);
        if should_copy_provider(&src, &dest) {
            if let Some(parent) = dest.parent() {
                if let Err(error) = std::fs::create_dir_all(parent) {
                    host.log(
                        2,
                        &format!("kernel: concord: create provider dir {}: {error}", parent.display()),
                    );
                }
            }
            if let Err(error) = std::fs::copy(&src, &dest) {
                host.log(
                    2,
                    &format!(
                        "kernel: concord: copy provider {} -> {}: {error}",
                        src.display(),
                        dest.display()
                    ),
                );
            }
        }
        provider.insert("path".into(), serde_json::Value::String(new_rel));
        modified = true;
    }
    modified
}

fn prepare_config(
    host: &Host<'_>,
    home_path: &Path,
    raw: &[u8],
    mode: &str,
) -> (Vec<u8>, Option<String>) {
    let Ok(text) = std::str::from_utf8(raw) else {
        return (raw.to_vec(), None);
    };
    let Ok(mut doc) = concord_config::yaml::parse_document(text) else {
        return (raw.to_vec(), None);
    };
    let secret = extract_secret_value(&doc.root);
    let mut modified = false;
    modified |= rehome_providers(host, home_path, &mut doc.root, "proxy-providers", "proxy");
    modified |= rehome_providers(host, home_path, &mut doc.root, "rule-providers", "rule");
    for key in [
        "external-controller",
        "external-controller-unix",
        "external-controller-tls",
        "external-controller-pipe",
    ] {
        modified |= doc.root.remove(key).is_some();
    }
    if doc.root.remove("tun").is_some() {
        // VPN supplies the inherited descriptor through tun.start; preview must
        // never open a device or route manager from the profile's tun block.
        modified = true;
    }
    if mode == "preview" {
        if let Some(serde_json::Value::Object(dns)) = doc.root.get_mut("dns") {
            if dns.remove("listen").is_some() {
                modified = true;
            }
        }
        for key in ["ntp", "geo-auto-update"] {
            if doc.root.remove(key).is_some() {
                modified = true;
            }
        }
    } else if mode == "vpn" {
        if let Some(serde_json::Value::Object(dns)) = doc.root.get_mut("dns") {
            if dns
                .get("listen")
                .and_then(|value| value.as_str())
                .is_some_and(is_privileged_listen_addr)
                && dns.remove("listen").is_some()
            {
                modified = true;
            }
        }
    }
    if !modified {
        return (raw.to_vec(), secret);
    }
    let mut out = String::new();
    concord_config::yaml::write_map(&mut out, &doc.root);
    if let Some(rules) = &doc.rules {
        concord_config::yaml::write_rules(&mut out, "rules", rules);
    }
    (out.into_bytes(), secret)
}

fn validate_tun_args(host: &Host<'_>, passthrough: bool) -> Result<(Vec<String>, Vec<String>), String> {
    let (v4, v6) = split_gateway(&host.gateway())?;
    if v4.is_empty() {
        return Err("gateway must contain an IPv4 prefix".into());
    }
    let mut address = v4;
    address.extend(v6);
    if passthrough {
        return Ok((address, Vec::new()));
    }
    let dns_strings: Vec<String> = split_addresses(&host.dns())?
        .into_iter()
        .map(|ip| ip.to_string())
        .collect();
    if dns_strings.is_empty() {
        return Err("dns must name at least one resolver address".into());
    }
    Ok((address, dns_strings))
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
        return Err(format!("{mode} mode requires a controller socket or HTTP address"));
    }
    let (config_path, config_secret) = if mode == "test" {
        // Validate the caller's file directly so a config test never overwrites the
        // live home's config.yaml or rehomes providers into it.
        let path = host
            .config_path()
            .ok_or_else(|| "test mode requires a config path".to_string())?;
        (PathBuf::from(path), None)
    } else {
        let (prepared_config, config_secret) = if passthrough {
            (config, None)
        } else {
            prepare_config(host, &home_path, &config, &mode)
        };
        let config_path = home_path.join("config.yaml");
        std::fs::write(&config_path, &prepared_config)
            .map_err(|error| format!("write config: {error}"))?;
        (config_path, config_secret)
    };
    let config_path_text = config_path.to_string_lossy().into_owned();

    let tun_args = if mode == "vpn" {
        if host.tun_fd() < 0 {
            return Err("vpn mode requires a TUN descriptor".into());
        }
        Some(validate_tun_args(host, passthrough)?)
    } else {
        None
    };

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

        let validate = session.call(
            "config.validate",
            serde_json::json!({"profile": {"path": config_path_text}}),
        )?;
        if let Some(issues) = validate.get("issues").and_then(|value| value.as_array()) {
            if !issues.is_empty() {
                let messages: Vec<String> = issues
                    .iter()
                    .map(|issue| {
                        issue
                            .get("message")
                            .and_then(|value| value.as_str())
                            .map(str::to_owned)
                            .unwrap_or_else(|| issue.to_string())
                    })
                    .collect();
                return Err(format!("config validation failed: {}", messages.join("; ")));
            }
        }
        if mode == "test" {
            println!("configuration file {config_path_text} test is successful");
            return Ok(());
        }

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
                                .or(config_secret)
                                .unwrap_or_default(),
                        ),
                        ..Default::default()
                    }),
                    ..Default::default()
                }
            };
            let apply = ConfigApplyParams {
                source: ApplySource::Whole {
                    path: config_path_text,
                    sha256: None,
                    setup,
                },
            };
            let applied = session.call("config.apply", serde_json::json!(apply))?;
            if passthrough
                && applied
                    .get("digest")
                    .and_then(serde_json::Value::as_str)
                    .is_none()
            {
                return Err("the core did not accept the original profile".into());
            }
            session.call("engine.start", serde_json::json!({}))?;
            engine_started = true;

            if let Some((address, dns)) = tun_args {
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
                        "use_profile_tun_options": passthrough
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

//! Process-local bindings. The shell receives the same document as the editor; only its private
//! copy gets filesystem bindings or the isolated node preview's traffic restrictions.

mod paths;

use std::ffi::{CStr, CString, c_char};
use std::path::Path;

use serde_json::{Map as JsonMap, Value as JsonValue};
use sha2::{Digest, Sha256};

use crate::compiler::fingerprint::hex_lower;
use crate::compiler::normalize::normalize_root;
use crate::engine::yaml::yaml_to_json;
use paths::{normalize_path, normalize_provider_path, profile_provider_path, runtime_home_dir};

const PROVIDER_FIELDS: [(&str, &str); 2] =
    [("proxy-providers", "proxies"), ("rule-providers", "rules")];

pub fn prepare(yaml: &str, profile_dir: &Path, preview: bool) -> Result<String, String> {
    // Passthrough preview receives the original YAML, including unexpanded merge keys.
    let mut root = yaml_to_json(yaml).map_err(|err| err.to_string())?;
    let object = root.as_object_mut().ok_or("expected a profile mapping")?;
    bind_providers(object, profile_dir);
    validate_provider_paths(object, profile_dir)?;
    if preview {
        isolate_preview(object);
    }
    serde_yaml::to_string(&normalize_root(root)).map_err(|err| err.to_string())
}

/// # Safety
/// The shell supplies `len` readable config bytes and a NUL-terminated profile directory.
/// A null result rejects the launch. Release a successful result with `override_free_string`.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn override_prepare_host(
    config: *const u8,
    len: usize,
    profile_dir: *const c_char,
    preview: bool,
) -> *mut c_char {
    if config.is_null() || profile_dir.is_null() {
        return std::ptr::null_mut();
    }
    std::panic::catch_unwind(|| {
        let yaml = std::str::from_utf8(unsafe { std::slice::from_raw_parts(config, len) }).ok()?;
        let dir = unsafe { CStr::from_ptr(profile_dir) }.to_str().ok()?;
        let prepared = prepare(yaml, Path::new(dir), preview).ok()?;
        Some(CString::new(prepared).ok()?.into_raw())
    })
    .ok()
    .flatten()
    .unwrap_or(std::ptr::null_mut())
}

/// Strip every traffic-facing entry point from the inspect-only core. The launcher adds its own
/// Unix controller after parsing, so no profile-supplied TCP controller or listener can survive.
fn isolate_preview(object: &mut JsonMap<String, JsonValue>) {
    for port in [
        "port",
        "socks-port",
        "mixed-port",
        "redir-port",
        "tproxy-port",
    ] {
        object.insert(port.to_string(), JsonValue::from(0));
    }
    object.insert(
        "external-controller".to_string(),
        JsonValue::String(String::new()),
    );
    object.insert(
        "external-controller-tls".to_string(),
        JsonValue::String(String::new()),
    );
    object.insert("external-ui".to_string(), JsonValue::String(String::new()));
    object.insert("listeners".to_string(), JsonValue::Array(Vec::new()));

    object.remove("external-controller-unix");
    object.remove("external-controller-ipc");
    object.remove("external-controller-pipe");
    object.remove("external-ui-url");
    object.remove("ntp");
    object.remove("geo-auto-update");
    if let Some(dns) = object.get_mut("dns").and_then(JsonValue::as_object_mut) {
        dns.remove("listen");
    }
    object.insert("tun".to_string(), serde_json::json!({"enable": false}));
}

fn bind_providers(object: &mut JsonMap<String, JsonValue>, profile_dir: &Path) {
    for (field, prefix) in PROVIDER_FIELDS {
        let Some(providers) = object.get_mut(field).and_then(JsonValue::as_object_mut) else {
            continue;
        };
        for provider in providers.values_mut() {
            let Some(provider_object) = provider.as_object_mut() else {
                continue;
            };
            let extension = provider_extension(provider_object, prefix);
            if let Some(path) = provider_object.get("path").and_then(JsonValue::as_str)
                && !path.trim().is_empty()
            {
                let normalized_path = normalize_provider_path(path, profile_dir, prefix, extension);
                provider_object.insert("path".to_string(), JsonValue::String(normalized_path));
                continue;
            }
            if is_inline_provider(provider_object) {
                continue;
            }
            let Some(url) = provider_object.get("url").and_then(JsonValue::as_str) else {
                continue;
            };
            let mut hasher = Sha256::new();
            hasher.update(url.trim().as_bytes());
            let hash = hex_lower(&hasher.finalize());
            provider_object.insert(
                "path".to_string(),
                JsonValue::String(profile_provider_path(
                    profile_dir,
                    prefix,
                    Path::new(&format!("{hash}.{extension}")),
                )),
            );
        }
    }
}

/// Rejects any provider whose normalized path would leave `<profile_dir>/providers/<prefix>/`.
fn validate_provider_paths(
    object: &JsonMap<String, JsonValue>,
    profile_dir: &Path,
) -> Result<(), String> {
    let runtime_home = runtime_home_dir(profile_dir);
    for (field, prefix) in PROVIDER_FIELDS {
        let Some(providers) = object.get(field).and_then(JsonValue::as_object) else {
            continue;
        };
        let expected_base = normalize_path(profile_dir.join("providers").join(prefix));
        for (name, provider) in providers {
            let provider_object = provider
                .as_object()
                .ok_or_else(|| format!("{field}.{name} must be an object"))?;
            let path = provider_object
                .get("path")
                .and_then(JsonValue::as_str)
                .map(str::trim)
                .filter(|value| !value.is_empty());
            if path.is_none() && is_inline_provider(provider_object) {
                continue;
            }
            let path = path.ok_or_else(|| format!("{field}.{name} missing normalized path"))?;
            let candidate = Path::new(path);
            let resolved_candidate = if candidate.is_absolute() {
                candidate.to_path_buf()
            } else {
                normalize_path(runtime_home.join(candidate))
            };
            if candidate.is_absolute() || !resolved_candidate.starts_with(&expected_base) {
                return Err(format!(
                    "{field}.{name} path escaped profile scope: {path} (expected under {})",
                    expected_base.to_string_lossy()
                ));
            }
        }
    }
    Ok(())
}

fn is_inline_provider(provider: &JsonMap<String, JsonValue>) -> bool {
    provider
        .get("type")
        .and_then(JsonValue::as_str)
        .map(|value| value.eq_ignore_ascii_case("inline"))
        .unwrap_or(false)
}

fn provider_extension(provider: &JsonMap<String, JsonValue>, prefix: &str) -> &'static str {
    if prefix == "rules"
        && provider
            .get("format")
            .and_then(JsonValue::as_str)
            .map(|value| value.eq_ignore_ascii_case("mrs"))
            .unwrap_or(false)
    {
        return "mrs";
    }
    "yaml"
}

#[cfg(test)]
mod tests {
    use std::path::Path;

    use serde_json::json;

    use super::prepare;

    #[test]
    fn preview_patch_removes_all_traffic_entry_points() {
        let root = json!({
            "port": 7890,
            "socks-port": 7891,
            "mixed-port": 7892,
            "redir-port": 7893,
            "tproxy-port": 7894,
            "external-controller": "127.0.0.1:9090",
            "dns": { "listen": "0.0.0.0:5353" },
            "external-controller-unix": "/tmp/controller",
            "listeners": [{ "type": "tun" }, { "type": "mixed" }],
            "tun": { "enable": true, "auto-route": true, "auto-redirect": true }
        });

        let prepared = prepare(&root.to_string(), Path::new("/tmp/profile"), true).unwrap();
        let root: serde_json::Value = serde_yaml::from_str(&prepared).unwrap();

        let object = root.as_object().expect("preview config is an object");
        for port in [
            "port",
            "socks-port",
            "mixed-port",
            "redir-port",
            "tproxy-port",
        ] {
            assert_eq!(object[port], 0, "{port} must be disabled");
        }
        assert_eq!(object["external-controller"], "");
        assert_eq!(object["listeners"], json!([]));
        assert_eq!(object["tun"]["enable"], false);
        assert!(object["tun"].get("auto-route").is_none());
        assert!(object["dns"].get("listen").is_none());
        assert!(!object.contains_key("external-controller-unix"));
    }
}

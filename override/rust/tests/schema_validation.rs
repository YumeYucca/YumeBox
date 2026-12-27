//! Kernel-specific configuration strings survive compilation.

mod common;

use serde_json::Value as JsonValue;

use r#override::model::CompileResult;

use common::{override_spec, temp_dir, test_request};

fn compile_root_with_geosite_matcher(value: &str) -> Result<CompileResult, String> {
    let temp_dir = temp_dir("compiler-test");

    let profile_path = temp_dir.join("profile.yaml");
    std::fs::write(&profile_path, "mode: rule\n").expect("write profile yaml");
    let patch_path = temp_dir.join("patch.yaml");
    std::fs::write(&patch_path, format!("geosite-matcher: {value}\n")).expect("write patch");

    let mut request = test_request(&temp_dir, &profile_path);
    request.overrides = vec![override_spec(&patch_path, "yaml")];
    let result = r#override::compile_request(request, false);
    let _ = std::fs::remove_dir_all(&temp_dir);
    result
}

#[test]
fn compile_request_accepts_explicit_geosite_matcher() {
    let result = compile_root_with_geosite_matcher("mph").expect("compile request should succeed");
    assert!(result.success);
    let root: JsonValue = serde_yaml::from_str(&result.final_yaml).expect("parse final yaml");
    assert_eq!(
        root.get("geosite-matcher").and_then(JsonValue::as_str),
        Some("mph")
    );
}

#[test]
fn compile_request_leaves_geosite_matcher_validation_to_mihomo() {
    let result = compile_root_with_geosite_matcher("custom").unwrap();
    let root: JsonValue = serde_yaml::from_str(&result.final_yaml).unwrap();
    assert_eq!(root["geosite-matcher"], "custom");
}

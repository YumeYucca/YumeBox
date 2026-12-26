//! A compile expands YAML and explicit overrides, independently of the launch environment.

mod common;

use serde_json::Value as JsonValue;

use common::{override_spec, temp_dir, test_request};

#[test]
fn passthrough_preserves_the_source_and_skips_all_overrides() {
    let temp_dir = temp_dir("compiler-test-passthrough");
    let profile_path = temp_dir.join("config.yaml");
    let source = "\u{feff}# 原始配置\r\ndns: { enable: false }\r\ntun: { enable: true }\r\nsniffer: &sniff { enable: false }\r\n";
    std::fs::write(&profile_path, source).unwrap();
    let mut request = test_request(&temp_dir, &profile_path);
    request.passthrough = true;
    request.overrides = vec![override_spec(&temp_dir.join("missing.yaml"), "yaml")];
    let result = r#override::compile_request(request, false).unwrap();
    assert_eq!(result.final_yaml.as_bytes(), source.as_bytes());
    std::fs::remove_dir_all(temp_dir).unwrap();
}

#[test]
fn compile_request_emits_warning_for_empty_override_file() {
    let temp_dir = temp_dir("empty-override-test");

    let profile_path = temp_dir.join("profile.yaml");
    std::fs::write(&profile_path, "mode: rule\n").expect("write profile yaml");
    let empty_override_path = temp_dir.join("empty.js");
    std::fs::write(&empty_override_path, "  \n").expect("write empty override");

    let mut request = test_request(&temp_dir, &profile_path);
    request.overrides = vec![override_spec(&empty_override_path, "js")];

    let result =
        r#override::compile_request(request, false).expect("compile request should succeed");
    assert_eq!(result.warnings.len(), 1);
    assert!(result.warnings[0].contains("skip empty override file"));

    let _ = std::fs::remove_dir_all(&temp_dir);
}

#[test]
fn no_override_preserves_the_entire_document_in_yaml_and_raw_modes() {
    let dir = temp_dir("policy");
    let path = dir.join("config.yaml");
    for source in [
        "mode: rule\n",
        "sniffer: {enable: false}\ndns: {enable: false}\ntun: {enable: false}\n",
        "sniffer: {enable: true, sniff: {TLS: {ports: [443]}}}\ndns: {enable: true, nameserver: [1.1.1.1]}\n",
        "dns: {enable: true}\nprofile: {store-selected: false, store-fake-ip: false}\n",
        "dns: {enable: false, nameserver: [system://]}\nglobal-ua: user\nrouting-mark: 17\ninterface-name: wlan0\n",
        "tun: {enable: true, stack: mixed, auto-route: true}\nlisteners: [{type: tun}, {type: redir}]\n",
        "external-controller: '127.0.0.1:9090'\nexternal-ui: custom\nunknown-key: {a: b}\n",
        "proxy-providers: {remote: {type: http, url: 'https://example.com/config'}}\n",
    ] {
        std::fs::write(&path, source).unwrap();
        let expected: JsonValue = serde_yaml::from_str(source).unwrap();
        let yaml = r#override::compile_request(test_request(&dir, &path), false).unwrap();
        let raw = r#override::compile_raw_request(test_request(&dir, &path)).unwrap();
        assert_eq!(
            serde_yaml::from_str::<JsonValue>(&yaml.final_yaml).unwrap(),
            expected
        );
        assert_eq!(
            serde_json::from_str::<JsonValue>(&raw.config_raw).unwrap(),
            expected
        );
    }
    std::fs::remove_dir_all(dir).unwrap();
}

#[test]
fn only_explicit_yaml_and_js_changes_are_applied() {
    let dir = temp_dir("explicit");
    let path = dir.join("config.yaml");
    let yaml = dir.join("routing.yaml");
    let js = dir.join("sniff.js");
    std::fs::write(
        &path,
        "dns: {enable: false, nameserver: [1.1.1.1]}\nmode: rule\n",
    )
    .unwrap();
    std::fs::write(&yaml, "dns: {enable: true}\n").unwrap();
    std::fs::write(
        &js,
        "function main(p) { p.sniffer = {enable: p.dns.enable}; return p; }",
    )
    .unwrap();
    let mut request = test_request(&dir, &path);
    request.overrides = vec![override_spec(&yaml, "yaml"), override_spec(&js, "js")];
    let result = r#override::compile_request(request, false).unwrap();
    assert_eq!(
        serde_yaml::from_str::<JsonValue>(&result.final_yaml).unwrap(),
        serde_json::json!({
            "mode": "rule", "dns": {"enable": true, "nameserver": ["1.1.1.1"]},
            "sniffer": {"enable": true}
        })
    );
    std::fs::remove_dir_all(dir).unwrap();
}

#[test]
fn ebpf_cn_override_preserves_profile_providers_and_listeners() {
    let temp_dir = temp_dir("compiler-test-ebpf-cn-merge");
    let profile_path = temp_dir.join("config.yaml");
    std::fs::write(
        &profile_path,
        r#"
mode: rule
listeners:
  - name: existing-in
    type: mixed
    port: 7890
rules:
  - RULE-SET,hijacking,REJECT,no-resolve
rule-providers:
  hijacking:
    type: inline
    behavior: domain
    payload:
      - +.example.com
"#,
    )
    .expect("write profile yaml");

    let override_path = temp_dir.join("cn-bypass.yaml");
    std::fs::write(
        &override_path,
        include_str!("../../../../data/assets/overrides/builtin/ebpf_cn_bypass.yaml"),
    )
    .expect("write eBPF override");

    let mut request = test_request(&temp_dir, &profile_path);
    request.overrides = vec![override_spec(&override_path, "yaml")];
    let result = r#override::compile_request(request, false).expect("compile should succeed");
    assert!(result.success, "compile failed: {:?}", result.error);
    let root: JsonValue = serde_yaml::from_str(&result.final_yaml).expect("parse final yaml");

    let providers = root["rule-providers"]
        .as_object()
        .expect("rule providers object");
    assert!(providers.contains_key("hijacking"));
    assert!(providers.contains_key("CN-IP"));

    let listeners = root["listeners"].as_array().expect("listeners array");
    assert!(
        listeners
            .iter()
            .any(|listener| listener["name"] == "existing-in")
    );
    assert!(
        listeners
            .iter()
            .any(|listener| listener["name"] == "ebpf-in" && listener["dns-mode"] == "off")
    );
    assert!(root.get("dns").is_none());
    assert!(root.get("sniffer").is_none());
    assert_eq!(
        root["rules"][0],
        JsonValue::String("RULE-SET,hijacking,REJECT,no-resolve".to_string())
    );

    let _ = std::fs::remove_dir_all(&temp_dir);
}

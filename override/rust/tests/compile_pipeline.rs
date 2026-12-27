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
fn passthrough_preview_expands_groups_without_activating_profile_listeners() {
    let dir = temp_dir("passthrough-preview");
    let path = dir.join("config.yaml");
    let source = "\
group: &group {type: select, proxies: [DIRECT]}
proxy-groups: [{<<: *group, name: '\u{1f1ef}\u{1f1f5}'}]
tun: {enable: true, auto-route: true}
mixed-port: 7890
listeners: [{type: ebpf}]
dns: {listen: '0.0.0.0:5353'}
";
    std::fs::write(&path, source).unwrap();
    let mut request = test_request(&dir, &path);
    request.passthrough = true;
    request.overrides = vec![override_spec(&dir.join("missing.yaml"), "yaml")];

    let compiled = r#override::compile_request(request, false).unwrap();
    let preview = r#override::host::prepare(&compiled.final_yaml, &dir, true).unwrap();
    let root: JsonValue = serde_yaml::from_str(&preview).unwrap();
    assert_eq!(root["proxy-groups"][0]["name"], "\u{1f1ef}\u{1f1f5}");
    assert_eq!(root["proxy-groups"][0]["proxies"][0], "DIRECT");
    assert_eq!(root["tun"]["enable"], false);
    assert_eq!(root["mixed-port"], 0);
    assert_eq!(root["listeners"], serde_json::json!([]));
    assert!(root["dns"].get("listen").is_none());
    assert_eq!(compiled.final_yaml, source);
    std::fs::remove_dir_all(dir).unwrap();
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
        "dns: {enable: true}\nprofile: {store-selected: false, store-fake-ip: false}\n",
        "dns: {enable: false, nameserver: [system://]}\nglobal-ua: user\nrouting-mark: 17\ninterface-name: wlan0\n",
        "tun: {enable: true, stack: mixed, auto-route: true}\nlisteners: [{type: tun}, {type: redir}]\n",
        "listeners: [{name: custom, type: ebpf, dns-mode: 'off'}]\n",
        "external-controller: '127.0.0.1:9090'\nexternal-ui: custom\nunknown-key: {a: b}\n",
        "proxy-providers: {remote: {type: http, url: 'https://example.com/config'}}\n",
    ] {
        std::fs::write(&path, source).unwrap();
        let expected: JsonValue = serde_yaml::from_str(source).unwrap();
        let yaml = r#override::compile_request(test_request(&dir, &path), false).unwrap();
        let raw = r#override::compile_raw_request(test_request(&dir, &path)).unwrap();
        assert_eq!(yaml.final_yaml.as_bytes(), source.as_bytes());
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
fn yaml_and_raw_modes_preserve_mihomo_string_lists_without_injecting_defaults() {
    let dir = temp_dir("typed-fields");
    let path = dir.join("config.yaml");
    std::fs::write(
        &path,
        "sniffer: {enable: true, sniff: {TLS: {ports: [443]}}}\ndns: {enable: true, nameserver: [1.1.1.1]}\ntuic-server: {token: [00123]}\ntun: {route-address-set: [00123]}\n",
    )
    .unwrap();
    // RawSniffingConfig.Ports, RawTuicServer.Token and RawTun.RouteAddressSet
    // are []string even when a generic YAML reader would infer numbers.
    let expected = serde_json::json!({
        "sniffer": {"enable": true, "sniff": {"TLS": {"ports": ["443"]}}},
        "dns": {"enable": true, "nameserver": ["1.1.1.1"]},
        "tuic-server": {"token": ["00123"]},
        "tun": {"route-address-set": ["00123"]}
    });
    let yaml = r#override::compile_request(test_request(&dir, &path), false).unwrap();
    let raw = r#override::compile_raw_request(test_request(&dir, &path)).unwrap();
    assert_eq!(
        r#override::engine::yaml::yaml_to_json(&yaml.final_yaml).unwrap(),
        expected
    );
    assert_eq!(
        serde_json::from_str::<JsonValue>(&raw.config_raw).unwrap(),
        expected
    );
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

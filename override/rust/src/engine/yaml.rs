//! YAML ⇄ JSON conversion for override documents and CLI helpers.

pub(crate) mod bridge;

use serde_json::Value as JsonValue;

pub(crate) fn decode(content: &str, mode: &std::ffi::CStr) -> Result<JsonValue, String> {
    let json = bridge::convert(content, mode)?;
    serde_json::from_str(&json).map_err(|err| format!("decode YAML result: {err}"))
}

pub fn yaml_to_json(content: &str) -> Result<JsonValue, String> {
    decode(content, c"profile")
}

pub fn parse_yaml_override(content: &str) -> Result<JsonValue, String> {
    decode(content, c"override")
}

pub fn parse_yaml_to_json_string(content: &str) -> Result<String, String> {
    bridge::convert(content, c"parse")
}

pub fn stringify_json_to_yaml_string(content: &str) -> Result<String, String> {
    bridge::convert(content, c"marshal")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn mihomo_scalar_types_survive_the_bridge() {
        let parsed = yaml_to_json(
            "tun: {enable: on}\nsecret: 00123\nproxy-groups: [{name: '\u{1f1ef}\u{1f1f5}'}]\n",
        )
        .unwrap();
        assert_eq!(parsed["tun"]["enable"], true);
        assert_eq!(parsed["secret"], "00123");
        assert_eq!(parsed["proxy-groups"][0]["name"], "\u{1f1ef}\u{1f1f5}");
        assert!(yaml_to_json("mode: rule\nmode: direct\n").is_err());
    }

    #[test]
    fn integer_keys_become_json_strings() {
        let parsed = yaml_to_json("1: one\n2: two\n").expect("integer keys are supported");
        assert_eq!(parsed["1"], JsonValue::String("one".to_string()));
    }

    #[test]
    fn parse_errors_are_reported() {
        let error = parse_yaml_override("proxy-groups:\n  -\n  name: Proxy\n")
            .expect_err("broken yaml must fail");
        assert!(!error.is_empty());
    }

    #[test]
    fn merge_keys_are_expanded() {
        let parsed = yaml_to_json("base: &base {type: select}\ngroup:\n  <<: *base\n  name: G\n")
            .expect("merge");
        assert_eq!(
            parsed["group"]["type"],
            JsonValue::String("select".to_string())
        );
        assert!(parsed["group"].get("<<").is_none());
    }
}

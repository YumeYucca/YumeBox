//! Order documented fields for display while preserving order inside open mappings.

use serde_json::{Map as JsonMap, Value as JsonValue};

use crate::compiler::schema::ordered_keys;
use crate::model::SchemaId;

pub(crate) fn encode_root(root: JsonValue) -> Result<String, String> {
    let ordered = serde_json::to_string(&normalize_root(root)).map_err(|err| err.to_string())?;
    crate::engine::yaml::stringify_json_to_yaml_string(&ordered)
}

pub fn normalize_root(value: JsonValue) -> JsonValue {
    normalize_object_with_schema(value, SchemaId::Root)
}

fn normalize_object_with_schema(value: JsonValue, schema: SchemaId) -> JsonValue {
    let mut object = match value {
        JsonValue::Object(object) => object,
        other => return other,
    };

    let mut mapping = JsonMap::with_capacity(object.len());
    for key in ordered_keys(schema) {
        if let Some((name, field_value)) = object.shift_remove_entry(*key) {
            mapping.insert(name, normalize_field_value(schema, key, field_value));
        }
    }
    mapping.extend(object);
    JsonValue::Object(mapping)
}

fn normalize_field_value(schema: SchemaId, key: &str, value: JsonValue) -> JsonValue {
    match (schema, key) {
        (SchemaId::Root, "dns") => normalize_object_with_schema(value, SchemaId::Dns),
        (SchemaId::Root, "external-controller-cors") => {
            normalize_object_with_schema(value, SchemaId::ExternalControllerCors)
        }
        (SchemaId::Root, "profile") => normalize_object_with_schema(value, SchemaId::Profile),
        (SchemaId::Root, "tun") => normalize_object_with_schema(value, SchemaId::Tun),
        (SchemaId::Root, "sniffer") => normalize_object_with_schema(value, SchemaId::Sniffer),
        (SchemaId::Root, "geox-url") => normalize_object_with_schema(value, SchemaId::GeoxUrl),
        (SchemaId::Root, "clash-for-android") => normalize_object_with_schema(value, SchemaId::App),
        (SchemaId::Dns, "fallback-filter") => {
            normalize_object_with_schema(value, SchemaId::DnsFallbackFilter)
        }
        (SchemaId::Sniffer, "sniff") => normalize_object_with_schema(value, SchemaId::Sniff),
        (SchemaId::Sniff, "HTTP") | (SchemaId::Sniff, "TLS") | (SchemaId::Sniff, "QUIC") => {
            normalize_object_with_schema(value, SchemaId::Protocol)
        }
        (SchemaId::Root, "proxies") => normalize_object_list(value, SchemaId::ProxyItem),
        (SchemaId::Root, "proxy-groups") => normalize_object_list(value, SchemaId::ProxyGroupItem),
        (SchemaId::Root, "rule-providers" | "proxy-providers") => match value {
            JsonValue::Object(object) => JsonValue::Object(
                object
                    .into_iter()
                    .map(|(name, provider)| {
                        (
                            name,
                            normalize_object_with_schema(provider, SchemaId::ProviderItem),
                        )
                    })
                    .collect(),
            ),
            other => other,
        },
        _ => value,
    }
}

fn normalize_object_list(value: JsonValue, item_schema: SchemaId) -> JsonValue {
    let items = match value {
        JsonValue::Array(items) => items,
        other => return other,
    };
    JsonValue::Array(
        items
            .into_iter()
            .map(|item| normalize_object_with_schema(item, item_schema))
            .collect(),
    )
}

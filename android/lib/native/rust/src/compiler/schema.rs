//! Per-field merge behavior and key ordering for the emitted YAML.

pub mod behavior;
pub mod order;

pub use behavior::field_behavior;
pub use order::ordered_keys;

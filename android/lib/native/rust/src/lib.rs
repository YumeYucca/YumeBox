//! `liboverride` — the mihomo profile override/compile layer.
//!
//! A compile takes a profile source (plain or age-encrypted YAML) plus an ordered chain of
//! YAML/JS override documents, applies them and emits the final YAML or raw JSON.
//!
//! Entry points, all consumed from outside this crate:
//! * JNI — [`jni`], bound to the Kotlin `Compiler` object;
//! * C ABI — [`compiler::override_compile_raw`], [`host::override_prepare_host`] and
//!   [`compiler::override_free_string`];
//! * CLI — [`run_cli`].

pub mod cli;
pub mod compiler;
pub mod engine;
pub mod host;
pub mod io;
pub mod jni;
pub mod model;

pub use cli::run_cli;
pub use compiler::{
    compile_raw_request, compile_request, override_compile_raw, override_free_string,
};

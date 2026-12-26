//! JNI surface for the Kotlin compiler and YAML codec.
//!
//! The exported symbol names are part of the app's contract — see
//! `core/src/core/bridge/Compiler.kt`. Do not rename them.

use jni::errors::ThrowRuntimeExAndDefault;
use jni::objects::{JObject, JString};
use jni::sys::{jbyteArray, jstring};
use jni::{Env, EnvUnowned};
use std::any::Any;
use std::panic::{AssertUnwindSafe, catch_unwind};
use std::path::Path;

use crate::compiler::result::{
    compile_error_json, compile_raw_error_json, encode_compile_raw_result, encode_compile_result,
};
use crate::compiler::{compile_raw_request, compile_request};
use crate::model::CompileRequest;

#[unsafe(no_mangle)]
pub extern "system" fn Java_com_github_yumeyucca_yumebox_core_util_YamlCodec_nativeConvert<
    'local,
>(
    mut env: EnvUnowned<'local>,
    _codec: JObject<'local>,
    input: JString<'local>,
    marshal: jni::sys::jboolean,
    profile: jni::sys::jboolean,
) -> jstring {
    env.with_env(|env| {
        let input = input.try_to_string(env)?;
        let mode = if marshal != jni::sys::JNI_FALSE {
            c"marshal"
        } else if profile != jni::sys::JNI_FALSE {
            c"profile"
        } else {
            c"parse"
        };
        match crate::engine::yaml::bridge::convert(&input, mode) {
            Ok(output) => Ok::<_, jni::errors::Error>(env.new_string(output)?.into_raw()),
            Err(message) => {
                env.throw_new(
                    jni::jni_str!("java/lang/IllegalArgumentException"),
                    jni::strings::JNIString::from(message),
                )?;
                Ok(std::ptr::null_mut())
            }
        }
    })
    .resolve::<ThrowRuntimeExAndDefault>()
}

#[unsafe(no_mangle)]
pub extern "system" fn Java_com_github_yumeyucca_yumebox_core_bridge_Compiler_nativePrepareHost<
    'local,
>(
    mut env: EnvUnowned<'local>,
    _compiler: JObject<'local>,
    yaml: JString<'local>,
    profile_dir: JString<'local>,
    preview: jni::sys::jboolean,
) -> jbyteArray {
    env.with_env(|env| {
        let yaml = yaml.try_to_string(env)?;
        let dir = profile_dir.try_to_string(env)?;
        let prepared = catch_compiler_panic(|| {
            crate::host::prepare(&yaml, Path::new(&dir), preview != jni::sys::JNI_FALSE)
        });
        match prepared {
            Ok(output) => {
                Ok::<_, jni::errors::Error>(env.byte_array_from_slice(output.as_bytes())?.into_raw())
            }
            Err(message) => {
                env.throw_new(
                    jni::jni_str!("java/lang/IllegalArgumentException"),
                    jni::strings::JNIString::from(message),
                )?;
                Ok(std::ptr::null_mut())
            }
        }
    })
    .resolve::<ThrowRuntimeExAndDefault>()
}

// Full compile (write_output = false): returns CompileResult{finalYaml,...}. This is the compiler
// seam for the out-of-process core — the app compiles here and streams finalYaml to the core; there
// is no in-process load path. Bound to the Kotlin `Compiler` object.
#[unsafe(no_mangle)]
pub extern "system" fn Java_com_github_yumeyucca_yumebox_core_bridge_Compiler_nativeCompile<
    'local,
>(
    mut env: EnvUnowned<'local>,
    _compiler: JObject<'local>,
    request_json: JString<'local>,
) -> jstring {
    env.with_env(|env| Ok::<_, jni::errors::Error>(handle_compile_request(env, request_json)))
        .resolve::<ThrowRuntimeExAndDefault>()
}

fn handle_compile_request(env: &mut Env, request_json: JString) -> jstring {
    handle_request(
        env,
        request_json,
        |request| compile_request(request, false),
        encode_compile_result,
        compile_error_json,
    )
}

// Compile an encrypted profile with overrides. The memory-only passthrough path instead returns
// its original plaintext via nativeCompile, without a JSON conversion.
#[unsafe(no_mangle)]
pub extern "system" fn Java_com_github_yumeyucca_yumebox_core_bridge_Compiler_nativeCompileRaw<
    'local,
>(
    mut env: EnvUnowned<'local>,
    _compiler: JObject<'local>,
    request_json: JString<'local>,
) -> jstring {
    env.with_env(|env| {
        Ok::<_, jni::errors::Error>(handle_request(
            env,
            request_json,
            compile_raw_request,
            encode_compile_raw_result,
            compile_raw_error_json,
        ))
    })
    .resolve::<ThrowRuntimeExAndDefault>()
}

fn handle_request<T>(
    env: &mut Env,
    request_json: JString,
    compile: impl FnOnce(CompileRequest) -> Result<T, String>,
    encode: impl FnOnce(T) -> String,
    error_json: impl FnOnce(String) -> String,
) -> jstring {
    let payload = match request_json.try_to_string(env) {
        Ok(value) => value,
        Err(err) => {
            env.exception_clear();
            return new_java_string(env, error_json(format!("read JNI request: {err}")));
        }
    };

    let result = catch_compiler_panic(|| match serde_json::from_str::<CompileRequest>(&payload) {
        Ok(request) => compile(request),
        Err(err) => Err(format!("decode override request: {err}")),
    });

    let response_json = match result {
        Ok(result) => encode(result),
        Err(err) => error_json(err),
    };
    new_java_string(env, response_json)
}

/// Keep an engine panic from unwinding across JNI and killing the hosting Android process.
fn catch_compiler_panic<T>(compile: impl FnOnce() -> Result<T, String>) -> Result<T, String> {
    catch_unwind(AssertUnwindSafe(compile)).unwrap_or_else(|panic| {
        Err(format!(
            "native override compiler panicked: {}",
            panic_message(panic)
        ))
    })
}

fn panic_message(panic: Box<dyn Any + Send>) -> String {
    panic
        .downcast_ref::<&str>()
        .map(|message| (*message).to_string())
        .or_else(|| panic.downcast_ref::<String>().cloned())
        .unwrap_or_else(|| "unknown panic".to_string())
}

fn new_java_string(env: &mut Env, content: String) -> jstring {
    env.new_string(content)
        .expect("create JNI response string")
        .into_raw()
}

#[cfg(test)]
mod tests {
    use super::catch_compiler_panic;

    #[test]
    fn compiler_panic_becomes_a_compile_error() {
        let result = catch_compiler_panic::<()>(|| panic!("Boa collector failure"));
        assert_eq!(
            result,
            Err("native override compiler panicked: Boa collector failure".to_string())
        );
    }
}

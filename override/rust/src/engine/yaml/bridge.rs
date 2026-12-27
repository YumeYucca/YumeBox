//! Android uses go-yaml in the app process. Host tools use stdin/stdout instead of linking
//! a second host-specific C ABI (notably MSVC vs MinGW).

use std::ffi::CStr;

#[cfg(target_os = "android")]
pub fn convert(input: &str, mode: &CStr) -> Result<String, String> {
    use std::ffi::{c_char, c_int, c_void};

    unsafe extern "C" {
        fn profile_yaml_convert(
            data: *const u8,
            len: usize,
            mode: *const c_char,
            failed: *mut c_int,
        ) -> *mut c_char;
        fn free(ptr: *mut c_void);
    }

    let mut failed = 0;
    // SAFETY: input and failed stay live through the synchronous call. C.CString returns a
    // NUL-terminated malloc allocation; it must be released with libc, not Rust's allocator.
    let text = unsafe {
        let ptr = profile_yaml_convert(input.as_ptr(), input.len(), mode.as_ptr(), &mut failed);
        let result = CStr::from_ptr(ptr).to_string_lossy().into_owned();
        free(ptr.cast());
        result
    };
    if failed == 0 { Ok(text) } else { Err(text) }
}

#[cfg(target_os = "wasi")]
pub fn convert(input: &str, mode: &CStr) -> Result<String, String> {
    let operation = match mode.to_bytes() {
        b"profile" => 0,
        b"override" => 1,
        b"parse" => 2,
        b"marshal" => 3,
        b"host" => 5,
        _ => return Err("unknown YAML operation".to_string()),
    };
    let result = crate::engine::wasi::call(operation, input.as_bytes())?;
    String::from_utf8(result).map_err(|err| err.to_string())
}

#[cfg(not(any(target_os = "android", target_os = "wasi")))]
pub fn convert(input: &str, mode: &CStr) -> Result<String, String> {
    use std::io::Write;
    use std::process::{Command, Stdio};

    let executable = std::env::current_exe().map_err(|err| format!("locate YAML parser: {err}"))?;
    let directory = executable
        .parent()
        .ok_or("override executable has no directory")?;
    let binary = format!("profile-yaml{}", std::env::consts::EXE_SUFFIX);
    let parser = directory.join(&binary);
    #[cfg(debug_assertions)]
    let parser = if !parser.is_file()
        && let Some(profile) = directory
            .ancestors()
            .find(|path| path.ends_with("deps") || path.ends_with("build"))
            .and_then(|path| path.parent())
    {
        // Cargo runs tests from beneath the profile's deps or build directory.
        profile.join(binary)
    } else {
        parser
    };
    let mut command = Command::new(parser);
    #[cfg(windows)]
    {
        use std::os::windows::process::CommandExt;
        command.creation_flags(0x08000000); // CREATE_NO_WINDOW
    }
    let mut child = command
        .arg(mode.to_str().expect("YAML operations are ASCII"))
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(Stdio::piped())
        .spawn()
        .map_err(|err| format!("start YAML parser: {err}"))?;
    let written = child.stdin.take().unwrap().write_all(input.as_bytes());
    let output = child.wait_with_output().map_err(|err| err.to_string())?;
    if !output.status.success() {
        return Err(String::from_utf8_lossy(&output.stderr).trim().to_string());
    }
    written.map_err(|err| err.to_string())?;
    String::from_utf8(output.stdout).map_err(|err| err.to_string())
}

#[link(wasm_import_module = "yumebox_override_v1")]
unsafe extern "C" {
    fn host_io(operation: u32, input: *const u8, length: usize) -> u64;
    fn host_take(output: *mut u8, length: usize) -> u32;
}

pub fn call(operation: u32, input: &[u8]) -> Result<Vec<u8>, String> {
    // The host copies the response into the next buffer before guest code resumes.
    let status = unsafe { host_io(operation, input.as_ptr(), input.len()) };
    let length = status as u32 as usize;
    if length > 32 << 20 {
        return Err("override host response exceeds 32 MiB".to_string());
    }
    let mut result = vec![0; length];
    if unsafe { host_take(result.as_mut_ptr(), result.len()) } != 0 {
        return Err("override host did not return a response".to_string());
    }
    if status >> 32 == 0 {
        Ok(result)
    } else {
        Err(String::from_utf8_lossy(&result).into_owned())
    }
}

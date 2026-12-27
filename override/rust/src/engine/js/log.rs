//! The `<override>.log` file written next to each JS override.
//!
//! The app reads this file to show the script's console output, so it is truncated at the start of
//! every run and appended to as the script executes.

use std::fs::{self, OpenOptions};
use std::io::Write;
use std::path::{Path, PathBuf};

use boa_engine::Context;

pub(crate) struct LogTarget {
    pub path: Option<PathBuf>,
    pub sensitive: bool,
}

pub fn override_log_path(override_path: &str) -> PathBuf {
    Path::new(override_path).with_extension("log")
}

pub fn reset_override_log(log_path: &Path) -> Result<(), String> {
    if let Some(parent) = log_path.parent() {
        fs::create_dir_all(parent).map_err(|err| err.to_string())?;
    }
    fs::write(log_path, "").map_err(|err| err.to_string())
}

pub fn append_override_log(log_path: &Path, level: &str, message: &str) -> Result<(), String> {
    let mut file = OpenOptions::new()
        .create(true)
        .append(true)
        .open(log_path)
        .map_err(|err| err.to_string())?;
    writeln!(file, "[{level}] {message}").map_err(|err| err.to_string())
}

/// The host owns the log destination and redaction policy for each override.
pub fn append_override_log_from_context(
    context: &mut Context,
    level: &str,
    message: &str,
) -> Result<(), String> {
    if let Some(target) = context.get_data::<LogTarget>() {
        let message = if target.sensitive {
            "[redacted]"
        } else {
            message
        };
        if let Some(path) = &target.path {
            return append_override_log(path, level, message);
        }
        return writeln!(std::io::stderr(), "[{level}] {message}").map_err(|err| err.to_string());
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn log_path_replaces_the_override_extension() {
        assert_eq!(
            override_log_path("/tmp/a/example.js"),
            Path::new("/tmp/a/example.log")
        );
        assert_eq!(override_log_path("example"), Path::new("example.log"));
    }
}

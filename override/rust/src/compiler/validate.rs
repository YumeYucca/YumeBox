//! Request protocol validation. Mihomo owns validation of runtime configuration values.

use crate::model::{CompileRequest, REQUEST_SCHEMA_VERSION};

pub fn validate_request_schema(request: &CompileRequest) -> Result<(), String> {
    if request.schema_version != REQUEST_SCHEMA_VERSION {
        return Err(format!(
            "unsupported schema version: {}",
            request.schema_version
        ));
    }
    Ok(())
}

//! `override <preview|compile>` reads a compile request on stdin and writes a result document on
//! stdout. `raw` uses the same request with JSON output, while `apply` takes the source and
//! override contents directly. The `helper` commands convert generic YAML and JSON.
//!
//! Exit codes: 0 success, 1 usage/helper failure, 2 preview failure, 3 compile failure.

use std::io::{self, Read, Write};

use crate::compiler::result::{
    compile_error_json, compile_raw_error_json, encode_compile_raw_result, encode_compile_result,
};
use crate::compiler::{compile_content, compile_raw_request, compile_request};
use crate::engine::yaml::{parse_yaml_to_json_string, stringify_json_to_yaml_string};
use crate::model::{CliMode, CompileRequest, LoadedOverride};
use serde::Deserialize;

pub fn run_cli() -> i32 {
    let mut args = std::env::args().skip(1);
    let mode = match args.next().as_deref() {
        Some("preview") => CliMode::Preview,
        Some("compile") => CliMode::Compile,
        Some("apply") => return run_apply(),
        Some("check") => return run_inline(run_check),
        Some("raw") => return run_raw(),
        Some("helper") => return run_helper(args.next().as_deref()),
        Some(other) => {
            let _ = writeln!(io::stderr(), "unknown command: {other}");
            let _ = writeln!(
                io::stderr(),
                "usage: YumeOverride <preview|compile|raw|apply|check>"
            );
            return 1;
        }
        None => {
            let _ = writeln!(
                io::stderr(),
                "usage: YumeOverride <preview|compile|raw|apply|check>"
            );
            return 1;
        }
    };

    let mut stdin = String::new();
    if let Err(err) = io::stdin().read_to_string(&mut stdin) {
        let payload = compile_error_json(format!("read stdin: {err}"));
        let _ = writeln!(io::stdout(), "{payload}");
        return 2;
    }

    let result = match serde_json::from_str::<CompileRequest>(&stdin) {
        Ok(request) => compile_request(request, mode == CliMode::Compile),
        Err(err) => Err(format!("decode override request: {err}")),
    };

    let success = result.is_ok();
    let payload = match result {
        Ok(result) => encode_compile_result(result),
        Err(err) => compile_error_json(err),
    };
    let _ = writeln!(io::stdout(), "{payload}");

    if !success && matches!(mode, CliMode::Compile) {
        3
    } else if !success {
        2
    } else {
        0
    }
}

fn run_raw() -> i32 {
    let result = serde_json::from_reader::<_, CompileRequest>(io::stdin().lock())
        .map_err(|err| format!("decode raw override request: {err}"))
        .and_then(compile_raw_request);
    match result {
        Ok(result) => {
            let _ = writeln!(io::stdout(), "{}", encode_compile_raw_result(result));
            0
        }
        Err(err) => {
            let _ = writeln!(io::stdout(), "{}", compile_raw_error_json(err));
            2
        }
    }
}

#[derive(Deserialize)]
struct InlineOverride {
    ext: String,
    content: String,
}

#[derive(Deserialize)]
struct InlineRequest {
    #[serde(default)]
    source: String,
    overrides: Vec<InlineOverride>,
    #[serde(default)]
    sensitive: bool,
}

fn read_inline() -> Result<InlineRequest, String> {
    let mut input = String::new();
    io::stdin()
        .read_to_string(&mut input)
        .map_err(|err| format!("read inline override request: {err}"))?;
    serde_json::from_str(&input).map_err(|err| format!("decode inline override request: {err}"))
}

fn apply_inline() -> Result<(), String> {
    let request = read_inline()?;
    let overrides: Vec<_> = request
        .overrides
        .into_iter()
        .map(|item| LoadedOverride {
            content: item.content,
            ext: item.ext.trim().to_ascii_lowercase(),
            path: String::new(),
        })
        .collect();
    let (yaml, warnings) = compile_content(request.source, &overrides, request.sensitive)?;
    for warning in warnings {
        let _ = writeln!(io::stderr(), "{warning}");
    }
    io::stdout()
        .write_all(yaml.as_bytes())
        .map_err(|err| err.to_string())
}

pub fn run_apply() -> i32 {
    run_inline(apply_inline)
}

fn run_check() -> Result<(), String> {
    for item in read_inline()?.overrides {
        match item.ext.as_str() {
            "yaml" => {
                let value = crate::engine::yaml::parse_yaml_override(&item.content)?;
                if !value.is_object() {
                    return Err("YAML override must be a mapping".to_string());
                }
            }
            "js" => crate::engine::js::runtime::validate_script(&item.content)?,
            ext => return Err(format!("unknown override type: {ext}")),
        }
    }
    Ok(())
}

fn run_inline(action: fn() -> Result<(), String>) -> i32 {
    match action() {
        Ok(()) => 0,
        Err(err) => {
            let _ = writeln!(io::stderr(), "{err}");
            2
        }
    }
}

fn run_helper(helper_name: Option<&str>) -> i32 {
    let mut stdin = String::new();
    if let Err(err) = io::stdin().read_to_string(&mut stdin) {
        let _ = writeln!(io::stderr(), "read helper stdin failed: {err}");
        return 1;
    }

    let result = match helper_name {
        Some("yaml-parse") => parse_yaml_to_json_string(&stdin),
        Some("yaml-stringify") => stringify_json_to_yaml_string(&stdin),
        Some(other) => {
            let _ = writeln!(io::stderr(), "unknown helper command: {other}");
            return 1;
        }
        None => {
            let _ = writeln!(
                io::stderr(),
                "usage: YumeOverride helper <yaml-parse|yaml-stringify>"
            );
            return 1;
        }
    };

    match result {
        Ok(payload) => {
            let _ = write!(io::stdout(), "{payload}");
            0
        }
        Err(err) => {
            let _ = writeln!(io::stderr(), "{err}");
            1
        }
    }
}

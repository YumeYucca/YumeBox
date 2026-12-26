use std::{env, path::PathBuf, process::Command};

fn main() {
    // Android links this crate into the Go c-shared output in native-build.py.
    if env::var("CARGO_CFG_TARGET_OS").unwrap() == "android" {
        return;
    }
    println!("cargo:rerun-if-changed=../yaml");

    let tool = PathBuf::from(env::var_os("OUT_DIR").unwrap())
        .join(format!("profile-yaml{}", env::consts::EXE_SUFFIX));
    let status = Command::new("go")
        .current_dir("../yaml")
        .args(["build", "-mod=readonly", "-trimpath", "-o"])
        .arg(&tool)
        .arg("./cmd/yaml")
        .status()
        .expect("Go is required to build the Mihomo YAML parser");
    assert!(status.success(), "failed to build the Mihomo YAML parser");
    println!("cargo:rustc-env=PROFILE_YAML_TOOL={}", tool.display());
}

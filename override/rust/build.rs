use std::{env, path::PathBuf, process::Command};

fn main() {
    // Android links this crate into the Go c-shared output in native-build.py.
    let os = env::var("CARGO_CFG_TARGET_OS").unwrap();
    if matches!(os.as_str(), "android" | "wasi") {
        return;
    }
    println!("cargo:rerun-if-changed=../yaml");

    let target_os = match os.as_str() {
        "linux" => "linux",
        "macos" => "darwin",
        "windows" => "windows",
        other => panic!("unsupported native YAML helper target OS: {other}"),
    };
    let target_arch = match env::var("CARGO_CFG_TARGET_ARCH").unwrap().as_str() {
        "x86_64" => "amd64",
        "aarch64" => "arm64",
        other => panic!("unsupported native YAML helper architecture: {other}"),
    };
    let output = PathBuf::from(env::var_os("OUT_DIR").unwrap());
    // Cargo puts OUT_DIR below <profile>/build. Keep the
    // helper beside the compiled CLI so the pair can be moved together.
    let profile = output
        .ancestors()
        .find(|path| path.file_name().is_some_and(|name| name == "build"))
        .and_then(|path| path.parent())
        .expect("Cargo profile directory");
    let binary = if target_os == "windows" {
        "profile-yaml.exe"
    } else {
        "profile-yaml"
    };
    let tool = profile.join(binary);
    let status = Command::new("go")
        .current_dir("../yaml")
        .env("GOOS", target_os)
        .env("GOARCH", target_arch)
        .env("CGO_ENABLED", "0")
        .args(["build", "-mod=readonly", "-trimpath", "-o"])
        .arg(&tool)
        .arg("./cmd/yaml")
        .status()
        .expect("Go is required to build the Mihomo YAML parser");
    assert!(status.success(), "failed to build the Mihomo YAML parser");
}

use std::{env, path::PathBuf, process::Command};

fn main() {
    println!("cargo:rerun-if-changed=../yaml");
    if env::var("CARGO_CFG_TARGET_OS").unwrap() == "android" {
        println!("cargo:rerun-if-env-changed=PROFILE_YAML_LIB_DIR");
        let dir = env::var("PROFILE_YAML_LIB_DIR")
            .expect("build with scripts/android/native-build.py --rust");
        println!("cargo:rustc-link-search=native={dir}");
        println!("cargo:rustc-link-lib=dylib=profileyaml");
        // The standalone kernel shell dlopens liboverride by path, outside the app class loader.
        println!("cargo:rustc-link-arg-cdylib=-Wl,-rpath,$ORIGIN");
        // Bionic unloads the entire dlopen group on dlclose. Keep its root mapped:
        // Go's runtime threads outlive the last call into libprofileyaml.
        println!("cargo:rustc-link-arg-cdylib=-Wl,-z,nodelete");
        return;
    }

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

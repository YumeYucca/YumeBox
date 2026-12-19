//! Desktop IPC reads the same request Android uses, without persisting the decrypted document.
mod common;

use age::secrecy::ExposeSecret;
use common::{encrypt_age, temp_dir, test_request};
use std::process::{Command, Stdio};

#[test]
fn raw_cli_round_trips_encrypted_profile_through_pipes() {
    let dir = temp_dir("desktop-raw");
    let identity = age::x25519::Identity::generate();
    let path = dir.join("config.yaml");
    let data = encrypt_age(b"mode: direct\nmixed-port: 7012\n", &identity);
    std::fs::write(&path, &data).unwrap();
    let mut request = test_request(&dir, &path);
    request.age_secret_key = Some(identity.to_string().expose_secret().to_string());
    request.skip_runtime_patches = true;
    let mut child = Command::new(env!("CARGO_BIN_EXE_override"))
        .arg("raw")
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(Stdio::piped())
        .spawn()
        .unwrap();
    serde_json::to_writer(child.stdin.take().unwrap(), &request).unwrap();
    let result = child.wait_with_output().unwrap();
    assert!(result.status.success());
    assert!(result.stderr.is_empty());
    let json: serde_json::Value = serde_json::from_slice(&result.stdout).unwrap();
    let config: serde_json::Value = serde_json::from_str(json["configRaw"].as_str().unwrap()).unwrap();
    assert_eq!(config["mode"], "direct");
    assert_eq!(config["mixed-port"], 7012);
    assert_eq!(std::fs::read(&path).unwrap(), data);
    assert_eq!(std::fs::read_dir(&dir).unwrap().count(), 1);
    std::fs::remove_dir_all(dir).unwrap();
}

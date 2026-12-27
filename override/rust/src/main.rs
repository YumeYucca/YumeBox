fn main() {
    #[cfg(target_os = "wasi")]
    std::process::exit(r#override::cli::run_apply());

    #[cfg(not(target_os = "wasi"))]
    std::process::exit(r#override::run_cli());
}

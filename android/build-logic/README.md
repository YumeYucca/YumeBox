# Gradle packaging

The entry point is the Gradle wrapper. The build uses Gradle 9.9.3, Kotlin 2.4.21,
JDK 25 and Android SDK 37 / build-tools 37.0.0. Kotlin sources stay in shallow
`src/` directories.

## Build

From the repository root (quote dotted `-P` arguments in PowerShell):

```powershell
.\gradlew.bat packageDebug
.\gradlew.bat packageRelease '-Pgeo.bundle=false'
.\gradlew.bat packageRelease '-Pgeo.bundle=true'
.\gradlew.bat :app:assembleRelease
```

On Linux/macOS use `./gradlew`. Set `ANDROID_HOME` to an SDK with accepted
licenses. Native inputs remain in `jniLibs/arm64-v8a`; build them with
`scripts/native-build.py`, which requires an explicit kernel selection
(`--channel <id>` or `--runtime <name>`) for any build that includes the core,
e.g. `python scripts/native-build.py --all --channel alpha`. Each built channel's
core is also archived under `build/native/kernels/<channel id>/` so multiple
kernels can be built without overwriting each other; to pick a
kernel for the APK pass `-Pkernel.channel=<id>` to `packageDebug` / `packageRelease`
(e.g. `./gradlew.bat packageRelease -Pkernel.channel=ebpf`). The packager reads
`build/native/kernels/<id>/arm64-v8a/libmihomocore.so` and
`build/native/kernels/<id>/core-version.properties` instead of the bundled core;
without the property it uses `jniLibs/arm64-v8a`. An unknown channel fails with
the list from `kernel/channels.json`; the APK JSON sidecar records `kernelChannel`.
Builtin APKs additionally require the three XZ geo files in
`build/generated/assets/geo`.

Product and version inputs live in `product.properties`. Native configuration
lives in `kernel.properties`. `-Pbuild.*`, `-Pcore.*`, `-Papk.output.*`,
`-Pgeo.bundle` and the update-channel properties are Gradle properties. Unknown
packaging options are ignored by Gradle itself; the packaging task only reads
the keys it knows.

Release signing requires ignored `signing.properties` with `keystore.path`,
`keystore.password`, `key.alias` and `key.password`. No secrets enter build
requests or generated sources. Debug builds can use the standard debug keystore.
An unsigned artifact requires `-Pallow.unsigned=true`. CI does not pass it.

## Pipeline

`packageDebug` / `packageRelease` assemble the app, then rewrite the compiled
manifest, inject native, geo and license inputs, build the loader DEX, pack
payloads, align, sign and validate the APK into `output_apk/<variant>`. A JSON
sidecar records identity, version and SHA-256. License collection fails rather
than emit empty metadata. The component list comes from the resolved runtime
graph.

No test directories or fixtures are maintained. Production artifact checks
include payload sizes and SHA-256, bootstrap libraries, manifest identity and
version, 16 KB alignment, APK signatures and signer certificate identity.

## API publishing

```powershell
.\gradlew.bat :api:publishToMavenLocal '-Papi.version=0.1.0'
.\gradlew.bat :api:publish '-Papi.version=0.1.0'
```

The first command publishes into the local Maven repository. The second uses
`GITHUB_ACTOR` and `GITHUB_TOKEN` for GitHub Packages. The published bytecode
target stays Java 8, with a sources jar.

/*
 * This file is part of YumeBox.
 *
 * YumeBox is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program. If not, see <https://www.gnu.org/licenses/>.
 *
 * Copyright (c)  YumeYucca 2025 - Present
 *
 */

package dev.yume.build

import dev.yume.packer.*
import java.io.File
import java.io.StringWriter
import java.nio.channels.FileChannel
import java.nio.file.Files
import java.nio.file.StandardCopyOption
import java.nio.file.StandardOpenOption
import java.security.MessageDigest
import java.util.Properties
import java.util.UUID
import kotlinx.serialization.json.*

data class CompiledAndroidOutput(val apk: File, val loaderAar: File?, val runtimeCoordinates: List<Coordinate>)

val PackagingPropertyKeys =
    listOf(
        "kernel.channel",
        "geo.bundle",
        "build.number",
        "build.hash",
        "build.suffix",
        "build.branch",
        "apk.output.prefix",
        "apk.output.tail",
        "apk.output.channel",
        "core.branch",
        "core.commit",
        "update.channel",
        "update.tag",
        "update.metaAssetName",
        "update.baseUrl",
    )

fun packageApplication(arguments: Array<String>) {
    if (arguments.any { it == "--help" }) {
        println("./gradlew packageRelease [-Pkey=value] [-Pallow.unsigned=true]")
        println("Select a built kernel: ./gradlew packageRelease -Pkernel.channel=<id> (from kernel/channels.json)")
        println(
            "Compile only: ./gradlew :app:assembleRelease  |  API: ./gradlew :api:publishToMavenLocal -Papi.version=0.1.0"
        )
        return
    }
    val options = linkedMapOf<String, String>()
    val flags = mutableSetOf<String>()
    arguments.forEach { argument ->
        when {
            argument.startsWith("-P") && '=' in argument ->
                options[argument.substring(2).substringBefore('=')] = argument.substringAfter('=')
            argument.startsWith("--") && '=' in argument ->
                options[argument.substring(2).substringBefore('=')] = argument.substringAfter('=')
            argument in setOf("--compile-only", "--allow-unsigned", "--prepare-api", "--publish-api") ->
                flags += argument
            else -> error("Unknown packaging argument: $argument")
        }
    }
    val accepted =
        setOf(
            "module",
            "build-type",
            "kernel.channel",
            "geo.bundle",
            "build.number",
            "build.hash",
            "build.suffix",
            "build.branch",
            "apk.output.prefix",
            "apk.output.tail",
            "apk.output.channel",
            "core.branch",
            "core.commit",
            "update.channel",
            "update.tag",
            "update.metaAssetName",
            "update.baseUrl",
            "api.version",
            "api.group",
            "api.githubRepository",
        )
    require(options.keys.all { it in accepted }) { "Unsupported packaging options: ${options.keys - accepted}" }
    val root =
        generateSequence(File(System.getProperty("user.dir")).canonicalFile) { it.parentFile }
            .firstOrNull { it.parentFile?.resolve("product.properties")?.isFile == true && it.resolve("settings.gradle.kts").isFile }
            ?: error("Run packaging from the YumeBox checkout")
    if ("--prepare-api" in flags || "--publish-api" in flags) {
        require(!flags.containsAll(setOf("--prepare-api", "--publish-api")))
        publishApi(root, options, "--publish-api" in flags)
        return
    }
    val module = options["module"] ?: "app"
    val variant = options["build-type"] ?: "debug"
    require(module == "app" && variant in setOf("debug", "release")) { "Unsupported module or build type" }
    val task =
        if ("--compile-only" in flags) ":app:assemble${variant.replaceFirstChar(Char::uppercaseChar)}"
        else "package${variant.replaceFirstChar(Char::uppercaseChar)}"
    val command =
        (if (System.getProperty("os.name").startsWith("Windows"))
            listOf("cmd.exe", "/d", "/c", root.resolve("gradlew.bat").path)
        else listOf("sh", root.resolve("gradlew").path)) +
            listOf(task, "--no-daemon") +
            options.filterKeys { it != "module" && it != "build-type" }.map { (key, value) -> "-P$key=$value" } +
            if ("--allow-unsigned" in flags) listOf("-Pallow.unsigned=true") else emptyList()
    val process = ProcessBuilder(command).directory(root).inheritIO().start()
    check(process.waitFor() == 0) { "Gradle $task failed" }
}

fun packageCompiledApk(root: File, variant: String, allowUnsigned: Boolean, compiled: CompiledAndroidOutput) {
    val state = root.resolve(".kotlin/yumebox").apply { mkdirs() }
    FileChannel.open(state.resolve("packaging.lock").toPath(), StandardOpenOption.CREATE, StandardOpenOption.WRITE)
        .use { channel ->
            channel.lock().use { packageLocked(root, state, variant, allowUnsigned, compiled) }
        }
}

fun writePackagingRequest(root: File, variant: String, options: Map<String, String>): String {
    val request =
        loadProperties(root.parentFile.resolve("product.properties")).apply {
            options
                .filterKeys { it != "module" && it != "build-type" }
                .forEach { (key, value) -> setProperty(key, value) }
            setProperty("build.type", variant)
        }
    resolveCoreIdentity(root, request).forEach { (key, value) -> request.setProperty(key, value) }
    return StringWriter()
        .also { request.store(it, null) }
        .toString()
        .lineSequence()
        .filter { it.isNotEmpty() && !it.startsWith('#') }
        .sorted()
        .joinToString(System.lineSeparator(), postfix = System.lineSeparator())
}

private fun packageLocked(
    root: File,
    state: File,
    variant: String,
    allowUnsigned: Boolean,
    compiled: CompiledAndroidOutput,
) {
    require(variant in setOf("debug", "release")) { "Unsupported build type" }
    val request = loadProperties(state.resolve("request-$variant.properties"))
    require(request.getProperty("build.type") == variant) { "Build request variant does not match $variant" }
    val plan = requestPlan(request)
    val maven = MavenFiles(root)
    println(
        "Packaging app $variant: ${plan.versionName} (${plan.versionCode}), geo=${plan.geoSegment}" +
            request.getProperty("kernel.channel").orEmpty().trim().let { if (it.isEmpty()) "" else ", kernel=$it" }
    )
    enforceSecurityFloors(compiled.runtimeCoordinates)
    val tools = AndroidTools(androidSdk(root))
    val loader = variant == "release"
    val workspace = state.resolve("runs/${UUID.randomUUID()}").apply { mkdirs() }
    val manifest = ApkManifest(tools, workspace)
    val rewritten = manifest.rewrite(compiled.apk, plan, loader, true, request.getProperty("project.name"))
    val additions = linkedMapOf<String, ByteArray>()
    additions["aboutlibraries.json"] = collectLicenses(root, compiled.runtimeCoordinates, maven)
    val nativeRoot = root.resolve("jniLibs/arm64-v8a")
    val shippedNative =
        listOf(
            "libmihomo.so", "libpreview.so", "libmihomocore.so", "liboverride.so",
            "libcompat.so", "libloader.so",
        )
    val kernelChannel = request.getProperty("kernel.channel").orEmpty().trim()
    val kernelArchive = if (kernelChannel.isNotEmpty()) root.resolve("build/native/kernels/$kernelChannel") else null
    if (kernelArchive != null) {
        require(kernelChannel in availableKernelChannels(root)) {
            "Unknown kernel channel '$kernelChannel'; available: ${
                availableKernelChannels(root).joinToString(", ").ifEmpty { "(none)" }
            }"
        }
        require(kernelArchive.resolve("arm64-v8a/libmihomocore.so").isFile) {
            "Kernel archive missing for channel '$kernelChannel': ${kernelArchive.resolve("arm64-v8a/libmihomocore.so")}; " +
                "run ../scripts/android/native-build.py --core --channel $kernelChannel first"
        }
    }
    shippedNative.forEach { name ->
        val input =
            if (name == "libmihomocore.so" && kernelArchive != null) {
                kernelArchive.resolve("arm64-v8a/$name")
            } else {
                nativeRoot.resolve(name)
            }
        require(input.isFile) {
            "Required native input missing: $name; run ../scripts/android/native-build.py first"
        }
        additions["lib/arm64-v8a/$name"] = input.readBytes()
    }
    if (request.getProperty("geo.bundle", "false").toBooleanStrict()) {
        listOf("geoip.metadb.xz", "geosite.dat.xz", "ASN.mmdb.xz").forEach { name ->
            val file = root.resolve("build/generated/assets/geo/$name")
            require(file.isFile) { "Required builtin geo input missing: $file" }
            additions["assets/$name"] = file.readBytes()
        }
    }
    val prepared = workspace.resolve("prepared.apk")
    rewriteApk(rewritten, prepared, additions) { name ->
        (name.startsWith("META-INF/") && !name.startsWith("META-INF/services/")) ||
            name.endsWith(".kotlin_module") ||
            name.endsWith(".kotlin_builtins") ||
            (name.startsWith("lib/") && name.substringAfterLast('/').startsWith("libjavet") ||
                name.endsWith("BundleMRS.7z"))
    }
    val signing = signingIdentity(root, tools, variant, allowUnsigned)
    val ready = workspace.resolve("ready.apk")
    if (loader) {
        val loaderArtifact = requireNotNull(compiled.loaderAar) { "Release packaging requires the pack AAR" }
        val runtime = maven.artifact("org.lsposed.hiddenapibypass", "hiddenapibypass", "6.2", "aar")
        val dex = workspace.resolve("loader-dex")
        LoaderDexBuilder(tools.sdk, workspace.resolve("loader-work")).build(loaderArtifact, listOf(runtime), 26, dex)
        ApkPacker(
                tools.sdk,
                workspace.resolve("packer"),
                dex.resolve("classes.dex"),
                "com.github.yumeyucca.yumebox.App",
                "androidx.core.app.CoreComponentFactory",
                signing,
            )
            .pack(prepared, ready)
        verifyPackedPayload(ready)
    } else {
        tools.finish(prepared, ready, signing)
    }
    tools.verify(ready, signing)
    val applicationId = "com.github.yumeyucca.yumebox"
    manifest.verify(ready, plan, applicationId, loader)
    val name = plan.apkFileName("arm64-v8a")
    val output = root.resolve("output_apk/$variant/$name").apply { parentFile.mkdirs() }
    val temporary = File.createTempFile("verified-", ".apk", output.parentFile)
    ready.copyTo(temporary, overwrite = true)
    Files.move(temporary.toPath(), output.toPath(), StandardCopyOption.REPLACE_EXISTING, StandardCopyOption.ATOMIC_MOVE)
    output
        .resolveSibling(output.name + ".json")
        .writeText(
            buildJsonObject {
                put("module", "app")
                put("variant", variant)
                put("geo", plan.geoSegment)
                if (kernelChannel.isNotEmpty()) put("kernelChannel", kernelChannel)
                put("applicationId", applicationId)
                put("versionCode", plan.versionCode)
                put("versionName", plan.versionName)
                put("signed", signing != null)
                put("sha256", sha256(output))
                put("toolchain", "gradle")
            }
                .toString()
        )
    println("Verified APK: ${output.path}")
}

private fun signingIdentity(root: File, tools: AndroidTools, variant: String, allowUnsigned: Boolean): ApkSigning? {
    val file = root.resolve("signing.properties")
    if (file.isFile) {
        val properties = loadProperties(file)
        fun required(key: String) = requireNotNull(properties.getProperty(key)) { "Missing signing property $key" }
        val store = root.resolve(properties.getProperty("keystore.path", "release.keystore"))
        require(store.isFile) { "Signing keystore not found: $store" }
        return ApkSigning(store, required("key.alias"), required("keystore.password"), required("key.password"))
    }
    if (allowUnsigned) return null
    require(variant == "debug") {
        "Release signing is required; provide signing.properties or explicitly pass --allow-unsigned"
    }
    val debug = File(System.getProperty("user.home"), ".android/debug.keystore")
    if (!debug.isFile) {
        debug.parentFile.mkdirs()
        tools.run(
            listOf(
                File(System.getProperty("java.home"), "bin/keytool").path,
                "-genkeypair",
                "-noprompt",
                "-keystore",
                debug.path,
                "-storepass",
                "android",
                "-keypass",
                "android",
                "-alias",
                "androiddebugkey",
                "-keyalg",
                "RSA",
                "-keysize",
                "2048",
                "-validity",
                "10000",
                "-dname",
                "CN=Android Debug,O=Android,C=US",
            )
        )
    }
    return ApkSigning(debug, "androiddebugkey", "android", "android")
}

private fun sha256(file: File): String {
    val digest = MessageDigest.getInstance("SHA-256")
    file.inputStream().buffered().use { input ->
        val buffer = ByteArray(64 * 1024)
        while (true) {
            val count = input.read(buffer)
            if (count < 0) break
            digest.update(buffer, 0, count)
        }
    }
    return digest.digest().joinToString("") { "%02x".format(it) }
}

/** Channel ids declared in kernel/channels.json (empty when the file is absent or malformed). */
fun availableKernelChannels(root: File): List<String> {
    val file = root.resolve("kernel/channels.json")
    if (!file.isFile) return emptyList()
    return runCatching {
            val parsed = Json.parseToJsonElement(file.readText(Charsets.UTF_8)).jsonObject
            parsed["channels"]?.jsonArray?.mapNotNull { it.jsonObject["id"]?.jsonPrimitive?.content?.trim() }
                ?.filter { it.isNotEmpty() }.orEmpty()
        }
        .getOrDefault(emptyList())
}

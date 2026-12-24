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

import com.android.build.api.artifact.SingleArtifact
import com.android.build.api.dsl.ApplicationExtension
import com.android.build.api.dsl.CommonExtension
import com.android.build.api.variant.ApplicationAndroidComponentsExtension
import com.android.build.api.variant.LibraryAndroidComponentsExtension
import com.android.build.api.variant.Variant
import groovy.json.JsonOutput
import groovy.json.JsonSlurper
import java.io.File
import java.util.zip.CRC32
import java.util.zip.ZipEntry
import java.util.zip.ZipOutputStream
import javax.inject.Inject
import org.gradle.api.DefaultTask
import org.gradle.api.JavaVersion
import org.gradle.api.Plugin
import org.gradle.api.Project
import org.gradle.api.artifacts.VersionCatalogsExtension
import org.gradle.api.artifacts.component.ModuleComponentIdentifier
import org.gradle.api.file.ConfigurableFileCollection
import org.gradle.api.file.DirectoryProperty
import org.gradle.api.file.FileSystemOperations
import org.gradle.api.file.RegularFileProperty
import org.gradle.api.provider.ListProperty
import org.gradle.api.provider.MapProperty
import org.gradle.api.provider.Property
import org.gradle.api.provider.Provider
import org.gradle.api.tasks.CacheableTask
import org.gradle.api.tasks.Input
import org.gradle.api.tasks.InputDirectory
import org.gradle.api.tasks.InputFile
import org.gradle.api.tasks.InputFiles
import org.gradle.api.tasks.Optional
import org.gradle.api.tasks.OutputDirectory
import org.gradle.api.tasks.OutputFile
import org.gradle.api.tasks.PathSensitive
import org.gradle.api.tasks.PathSensitivity
import org.gradle.api.tasks.TaskAction
import org.gradle.api.tasks.UntrackedTask
import org.gradle.process.ExecOperations
import org.tukaani.xz.LZMA2Options
import org.tukaani.xz.XZOutputStream

/** 从 languages.json 生成查找表，避免首次着色时读取和解析 JSON。 */
@CacheableTask
abstract class GenerateLanguageTables : DefaultTask() {
    @get:InputFile @get:PathSensitive(PathSensitivity.NONE) abstract val grammars: RegularFileProperty
    @get:OutputDirectory abstract val output: DirectoryProperty

    private fun literal(value: String): String = JsonOutput.toJson(value).replace("$", "\\$")

    @TaskAction
    fun generate() {
        val dir = output.get().asFile.apply { mkdirs() }
        val index = JsonSlurper().parse(grammars.get().asFile, "UTF-8") as Map<*, *>
        dir.resolve("GithubGrammarTable.kt").bufferedWriter().use { out ->
            out.appendLine("package com.github.yumeyucca.yumebox.feature.editor.engine")
            out.appendLine("internal fun loadGrammarTable(")
            for (map in listOf("byScope", "byAlias", "bySuffix", "byFilename")) {
                out.appendLine("    $map: MutableMap<String, GithubGrammar>,")
            }
            out.appendLine(") {")
            for ((i, entry) in (index["languages"] as List<*>).withIndex()) {
                val row = entry as Map<*, *>
                val name = row["name"] as String?
                val scope = literal(row["scopeName"] as String)
                val path = literal(row["grammar"] as String)
                out.appendLine("    val g$i = GithubGrammar(${name?.let(::literal)}, $scope, $path)")
                out.appendLine("    byScope[$scope] = g$i")
                if (name == null) continue
                out.appendLine("    byAlias[${literal(name)}] = g$i")
                for ((key, map) in
                    listOf(
                        "aliases" to "byAlias",
                        "extensions" to "bySuffix",
                        "filenames" to "byFilename",
                    )) {
                    for (value in (row[key] as List<*>?).orEmpty()) {
                        out.appendLine("    $map.putIfAbsent(${literal((value as String).lowercase())}, g$i)")
                    }
                }
            }
            out.appendLine("}")
        }
    }
}

/** 把互相引用的语法和主题先收进一个 zip，再整体用 XZ 压缩，运行时按条目名读取。 */
@CacheableTask
abstract class PackTextAssets : DefaultTask() {
    @get:InputDirectory @get:PathSensitive(PathSensitivity.RELATIVE) abstract val source: DirectoryProperty

    @get:Input abstract val archiveIncludes: ListProperty<String>
    @get:Input abstract val archiveName: Property<String>
    @get:OutputDirectory abstract val output: DirectoryProperty
    @get:Inject abstract val fs: FileSystemOperations

    @TaskAction
    fun pack() {
        val root = source.get().asFile
        val files = source.asFileTree.matching { it.include(archiveIncludes.get()) }
        require(!files.isEmpty) { "No assets found for ${archiveName.get()}" }
        val destination = temporaryDir.resolve(archiveName.get())
        XZOutputStream(destination.outputStream().buffered(), LZMA2Options(3)).use { xz ->
            ZipOutputStream(xz).use { zip ->
                for (file in files.sortedBy { it.relativeTo(root).invariantSeparatorsPath }) {
                    val path = file.relativeTo(root).invariantSeparatorsPath
                    val bytes = file.readBytes()
                    val entry =
                        ZipEntry(path).apply {
                            time = 0L
                            method = ZipEntry.STORED
                            size = bytes.size.toLong()
                            crc = CRC32().apply { update(bytes) }.value
                        }
                    zip.putNextEntry(entry)
                    zip.write(bytes)
                    zip.closeEntry()
                }
            }
        }
        fs.sync { spec ->
            spec.from(destination)
            spec.into(output)
            spec.includeEmptyDirs = false
        }
    }
}

class YumeAndroidLibraryPlugin : Plugin<Project> {
    override fun apply(project: Project) {
        project.pluginManager.apply("com.android.library")
        project.configureYumeAndroid(application = false)
    }
}

class YumeAndroidApplicationPlugin : Plugin<Project> {
    override fun apply(project: Project) {
        project.pluginManager.apply("com.android.application")
        project.configureYumeAndroid(application = true)
    }
}

private fun Project.configureYumeAndroid(application: Boolean) {
    extensions.configure(CommonExtension::class.java) { android ->
        android.compileSdk {
            version = release(37) { minorApiLevel = 2 }
        }
        android.buildToolsVersion = "37.0.0"
        android.ndkVersion = "30.0.16248370"
        android.compileOptions.sourceCompatibility = JavaVersion.toVersion(25)
        android.compileOptions.targetCompatibility = JavaVersion.toVersion(25)
        android.defaultConfig.minSdk = 33
        android.sourceSets.named("main") { sourceSet ->
            val manifestFile = file("src/AndroidManifest.xml")
            if (manifestFile.isFile) sourceSet.manifest.srcFile(manifestFile)
            sourceSet.kotlin.directories.add("src")
            sourceSet.java.directories.add("src")
            if (file("res").isDirectory) sourceSet.res.directories.add("res")
            if (file("assets").isDirectory) sourceSet.assets.directories.add("assets")
        }
        val lintFile = file("lint.xml")
        if (lintFile.isFile) android.lint.lintConfig = lintFile
        if (application) {
            android.compileOptions.isCoreLibraryDesugaringEnabled = true
            val applicationExtension = android as ApplicationExtension
            applicationExtension.defaultConfig.targetSdk = 37
            applicationExtension.defaultConfig.ndk.abiFilters += "arm64-v8a"
            applicationExtension.packaging.resources.merges += "META-INF/services/**"
            applicationExtension.packaging.resources.excludes +=
                listOf(
                    "okhttp3/**",
                    "schema/**",
                    "assets/dexopt/**",
                    "tables/**",
                    "DebugProbesKt.bin",
                    "kotlin-tooling-metadata.json",
                    "**/*.kotlin_builtins",
                    "**/*.kotlin_module",
                    "**/*.properties",
                    "**/*.txt",
                )
        }
    }
    pluginManager.withPlugin("org.jetbrains.kotlin.plugin.compose") { addComposeDependencies() }
    if (application) {
        val desugar =
            extensions
                .getByType(VersionCatalogsExtension::class.java)
                .named("libs")
                .findLibrary("desugar-jdk-libs")
                .get()
        dependencies.add("coreLibraryDesugaring", desugar)
    }
}

private fun Project.addComposeDependencies() {
    val libs = extensions.getByType(VersionCatalogsExtension::class.java).named("libs")
    dependencies.add("implementation", dependencies.platform(libs.findLibrary("androidx-compose-bom").get()))
    listOf("androidx-compose-runtime", "androidx-compose-foundation", "androidx-compose-ui").forEach { alias ->
        dependencies.add("implementation", libs.findLibrary(alias).get())
    }
}

class YumeBuildPlugin : Plugin<Project> {
    override fun apply(project: Project) {
        project.pluginManager.withPlugin("com.android.application") {
            val components = project.extensions.getByType(ApplicationAndroidComponentsExtension::class.java)
            val libs = project.extensions.getByType(VersionCatalogsExtension::class.java).named("libs")
            val sources =
                project.configurations.create("glasmioSymbolSources") { configuration ->
                    configuration.isCanBeConsumed = false
                    configuration.isTransitive = false
                }
            for (alias in libs.libraryAliases.filter { it.startsWith("glasmio.") }) {
                val library = libs.findLibrary(alias).get().get()
                project.dependencies.add(sources.name, "${library.module}:${library.version}:sources@jar")
            }
            components.onVariants { variant ->
                project.wireBuildInfo(variant.name, variant.namespace, variant)
                val subset =
                    project.tasks.register("${variant.name}SubsetGlasmioSymbols", SubsetGlasmioSymbols::class.java) {
                        task ->
                        task.script.set(project.rootProject.layout.projectDirectory.file("../scripts/android/subset_glasmio.py"))
                        task.sources.from(sources)
                        for (dir in listOf("app/src", "ui/src", "feature")) {
                            task.sources.from(
                                project.fileTree(project.rootProject.file(dir)) { tree ->
                                    tree.include("**/*.kt", "**/*.java")
                                    tree.exclude("**/build/**")
                                }
                            )
                        }
                    }
                variant.artifacts
                    .use(subset)
                    .wiredWithDirectories(SubsetGlasmioSymbols::input, SubsetGlasmioSymbols::output)
                    .toTransform(SingleArtifact.ASSETS)
            }
        }
        project.pluginManager.withPlugin("com.android.library") {
            val components = project.extensions.getByType(LibraryAndroidComponentsExtension::class.java)
            components.onVariants { variant -> project.wireBuildInfo(variant.name, variant.namespace, variant) }
        }
    }
}

@CacheableTask
abstract class SubsetGlasmioSymbols : DefaultTask() {
    @get:InputDirectory @get:PathSensitive(PathSensitivity.RELATIVE) abstract val input: DirectoryProperty
    @get:InputFiles @get:PathSensitive(PathSensitivity.RELATIVE) abstract val sources: ConfigurableFileCollection
    @get:InputFile @get:PathSensitive(PathSensitivity.NONE) abstract val script: RegularFileProperty
    @get:OutputDirectory abstract val output: DirectoryProperty
    @get:Inject abstract val fs: FileSystemOperations
    @get:Inject abstract val processes: ExecOperations

    @TaskAction
    fun subset() {
        val symbols = "glasmio/sfcompose"
        fs.sync { spec ->
            spec.from(input)
            spec.exclude("$symbols/**")
            spec.into(output)
        }
        val manifest = temporaryDir.resolve("sources.txt")
        manifest.bufferedWriter().use { writer -> sources.forEach { writer.appendLine(it.absolutePath) } }
        processes.exec { command ->
            command.commandLine(
                if (File.separatorChar == '\\') "python" else "python3",
                script.get().asFile,
                input.dir(symbols).get().asFile,
                output.dir(symbols).get().asFile,
                manifest,
            )
        }
    }
}

private fun Project.wireBuildInfo(variantName: String, namespace: Provider<String>, variant: Variant) {
    if (variantName != "debug" && variantName != "release") return
    val write = rootProject.tasks.named("writeBuildRequest", WriteBuildRequestTask::class.java)
    val catalog = rootProject.layout.projectDirectory.file("gradle/libs.versions.toml")
    val generate =
        tasks.register(variantName + "BuildInfo", GenerateBuildInfoTask::class.java) { task ->
            task.dependsOn(write)
            task.requestFile.set(
                if (variantName == "debug") write.flatMap { it.debugRequest } else write.flatMap { it.releaseRequest }
            )
            task.catalogFile.set(catalog)
            task.namespace.set(namespace)
            task.sourceDir.set(layout.buildDirectory.dir("generated/buildinfo/$variantName"))
        }
    variant.sources.kotlin?.addGeneratedSourceDirectory(generate, GenerateBuildInfoTask::sourceDir)
}

abstract class GenerateBuildInfoTask : DefaultTask() {
    @get:InputFile @get:PathSensitive(PathSensitivity.NONE) abstract val requestFile: RegularFileProperty

    @get:InputFile @get:PathSensitive(PathSensitivity.NONE) abstract val catalogFile: RegularFileProperty

    @get:Input abstract val namespace: Property<String>

    @get:OutputDirectory abstract val sourceDir: DirectoryProperty

    @TaskAction
    fun generate() {
        val request = requestFile.get().asFile.toPath()
        generateBuildInfo(
            request,
            catalogFile.get().asFile.toPath(),
            request,
            namespace.get(),
            sourceDir.get().asFile.toPath(),
        )
    }
}

@UntrackedTask(because = "core identity reads git and kernel.properties outside the task output")
abstract class WriteBuildRequestTask : DefaultTask() {
    @get:Input abstract val rootPath: Property<String>

    @get:Input abstract val options: MapProperty<String, String>

    @get:OutputFile abstract val debugRequest: RegularFileProperty

    @get:OutputFile abstract val releaseRequest: RegularFileProperty

    @TaskAction
    fun write() {
        val root = File(rootPath.get())
        val selected = options.get()
        debugRequest.get().asFile.writeText(writePackagingRequest(root, "debug", selected))
        releaseRequest.get().asFile.writeText(writePackagingRequest(root, "release", selected))
    }
}

class YumePackagingPlugin : Plugin<Project> {
    override fun apply(project: Project) {
        val write =
            project.tasks.register("writeBuildRequest", WriteBuildRequestTask::class.java) { task ->
                task.rootPath.set(project.rootDir.absolutePath)
                PackagingPropertyKeys.forEach { key ->
                    project.providers.gradleProperty(key).orNull?.let { task.options.put(key, it) }
                }
                task.debugRequest.set(project.rootDir.resolve(".kotlin/yumebox/request-debug.properties"))
                task.releaseRequest.set(project.rootDir.resolve(".kotlin/yumebox/request-release.properties"))
            }
        val app = project.project(":app")
        app.pluginManager.withPlugin("com.android.application") {
            val allowUnsigned = project.providers.gradleProperty("allow.unsigned").map(String::toBoolean).orElse(false)
            listOf("debug", "release").forEach { variant ->
                val suffix = variant.replaceFirstChar(Char::uppercaseChar)
                val runtimeCoordinates =
                    app.tasks.register("write${suffix}RuntimeCoordinates", WriteRuntimeCoordinatesTask::class.java) {
                        task ->
                        task.coordinates.set(
                            app.configurations.named("${variant}RuntimeClasspath").map { configuration ->
                                configuration.incoming.resolutionResult.allComponents
                                    .mapNotNull { component ->
                                        val identifier = component.id
                                        if (identifier is ModuleComponentIdentifier)
                                            "${identifier.group}:${identifier.module}:${identifier.version}"
                                        else null
                                    }
                                    .distinct()
                                    .sorted()
                            }
                        )
                        task.outputFile.set(
                            app.layout.buildDirectory.file("intermediates/yumebox/$variant-runtime-coordinates.txt")
                        )
                    }
                val packageTask =
                    project.tasks.register("package$suffix", PackageApkTask::class.java) { task ->
                        task.dependsOn(write)
                        task.dependsOn(app.tasks.named("assemble$suffix"))
                        task.variant.set(variant)
                        task.allowUnsigned.set(allowUnsigned)
                        task.rootPath.set(project.rootDir.absolutePath)
                        task.kernelChannel.set(project.providers.gradleProperty("kernel.channel").orElse(""))
                        val signedApk = app.layout.buildDirectory.file("outputs/apk/$variant/app-$variant.apk")
                        val unsignedApk =
                            app.layout.buildDirectory.file("outputs/apk/$variant/app-$variant-unsigned.apk")
                        task.apk.set(
                            project.providers.provider {
                                if (signedApk.get().asFile.isFile) signedApk.get() else unsignedApk.get()
                            }
                        )
                        task.coordinatesFile.set(runtimeCoordinates.flatMap { it.outputFile })
                        if (variant == "release") {
                            val pack = project.project(":pack")
                            task.dependsOn(pack.tasks.named("assembleRelease"))
                            task.loaderAar.set(pack.layout.buildDirectory.file("outputs/aar/pack-release.aar"))
                        }
                    }
                packageTask.configure { it.group = "distribution" }
            }
        }
    }
}

@CacheableTask
abstract class WriteRuntimeCoordinatesTask : DefaultTask() {
    @get:Input abstract val coordinates: ListProperty<String>

    @get:OutputFile abstract val outputFile: RegularFileProperty

    @TaskAction
    fun write() {
        val destination = outputFile.get().asFile
        destination.parentFile?.mkdirs()
        destination.writeText(coordinates.get().joinToString(System.lineSeparator()))
    }
}

@UntrackedTask(because = "repacks, aligns and signs into output_apk, outside the module build directory")
abstract class PackageApkTask : DefaultTask() {
    @get:Input abstract val variant: Property<String>

    @get:Input abstract val allowUnsigned: Property<Boolean>

    @get:Input abstract val rootPath: Property<String>

    @get:Input abstract val kernelChannel: Property<String>

    @get:InputFile @get:PathSensitive(PathSensitivity.NONE) abstract val apk: RegularFileProperty

    @get:Optional @get:InputFile @get:PathSensitive(PathSensitivity.NONE) abstract val loaderAar: RegularFileProperty

    @get:InputFile @get:PathSensitive(PathSensitivity.NONE) abstract val coordinatesFile: RegularFileProperty

    @TaskAction
    fun pack() {
        val channel = kernelChannel.get().trim()
        if (channel.isNotEmpty()) {
            val archive = File(rootPath.get()).resolve("build/native/kernels/$channel")
            require(archive.resolve("arm64-v8a/libmihomocore.so").isFile) {
                "Kernel archive missing for channel '$channel': ${archive.resolve("arm64-v8a/libmihomocore.so")}; " +
                    "run ../scripts/android/native-build.py --core --channel $channel first"
            }
        }
        val coordinates =
            coordinatesFile
                .get()
                .asFile
                .readLines()
                .filter { it.isNotBlank() }
                .map { value ->
                    val parts = value.split(':')
                    Coordinate(parts[0], parts[1], parts[2])
                }
        packageCompiledApk(
            File(rootPath.get()),
            variant.get(),
            allowUnsigned.get(),
            CompiledAndroidOutput(apk.get().asFile, loaderAar.orNull?.asFile, coordinates),
        )
    }
}

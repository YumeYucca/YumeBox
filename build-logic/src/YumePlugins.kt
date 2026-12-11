package dev.yume.build

import com.android.build.api.dsl.ApplicationExtension
import com.android.build.api.dsl.CommonExtension
import com.android.build.api.variant.ApplicationAndroidComponentsExtension
import com.android.build.api.variant.LibraryAndroidComponentsExtension
import com.android.build.api.variant.Variant
import java.io.File
import org.gradle.api.DefaultTask
import org.gradle.api.JavaVersion
import org.gradle.api.Plugin
import org.gradle.api.Project
import org.gradle.api.artifacts.VersionCatalogsExtension
import org.gradle.api.artifacts.component.ModuleComponentIdentifier
import org.gradle.api.file.DirectoryProperty
import org.gradle.api.file.RegularFileProperty
import org.gradle.api.provider.ListProperty
import org.gradle.api.provider.MapProperty
import org.gradle.api.provider.Property
import org.gradle.api.provider.Provider
import org.gradle.api.tasks.Input
import org.gradle.api.tasks.InputFile
import org.gradle.api.tasks.Optional
import org.gradle.api.tasks.OutputDirectory
import org.gradle.api.tasks.OutputFile
import org.gradle.api.tasks.PathSensitive
import org.gradle.api.tasks.PathSensitivity
import org.gradle.api.tasks.TaskAction
import org.gradle.api.tasks.UntrackedTask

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
        android.compileSdk { version = release(37) { minorApiLevel = 2 } }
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
            components.onVariants { variant -> project.wireBuildInfo(variant.name, variant.namespace, variant) }
        }
        project.pluginManager.withPlugin("com.android.library") {
            val components = project.extensions.getByType(LibraryAndroidComponentsExtension::class.java)
            components.onVariants { variant -> project.wireBuildInfo(variant.name, variant.namespace, variant) }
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
                val packageTask =
                    project.tasks.register("package$suffix", PackageApkTask::class.java) { task ->
                        task.dependsOn(write)
                        task.dependsOn(app.tasks.named("assemble$suffix"))
                        task.variant.set(variant)
                        task.allowUnsigned.set(allowUnsigned)
                        task.rootPath.set(project.rootDir.absolutePath)
                        val signedApk = app.layout.buildDirectory.file("outputs/apk/$variant/app-$variant.apk")
                        val unsignedApk =
                            app.layout.buildDirectory.file("outputs/apk/$variant/app-$variant-unsigned.apk")
                        task.apk.set(
                            project.providers.provider {
                                if (signedApk.get().asFile.isFile) signedApk.get() else unsignedApk.get()
                            }
                        )
                        task.coordinates.set(
                            app.configurations.named("${variant}RuntimeClasspath").map { configuration ->
                                configuration.incoming.resolutionResult.allComponents.mapNotNull { component ->
                                    val identifier = component.id
                                    if (identifier is ModuleComponentIdentifier)
                                        "${identifier.group}:${identifier.module}:${identifier.version}"
                                    else null
                                }
                            }
                        )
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

@UntrackedTask(because = "repacks, aligns and signs into output_apk, outside the module build directory")
abstract class PackageApkTask : DefaultTask() {
    @get:Input abstract val variant: Property<String>

    @get:Input abstract val allowUnsigned: Property<Boolean>

    @get:Input abstract val rootPath: Property<String>

    @get:InputFile @get:PathSensitive(PathSensitivity.NONE) abstract val apk: RegularFileProperty

    @get:Optional @get:InputFile @get:PathSensitive(PathSensitivity.NONE) abstract val loaderAar: RegularFileProperty

    @get:Input abstract val coordinates: ListProperty<String>

    @TaskAction
    fun pack() {
        packageCompiledApk(
            File(rootPath.get()),
            variant.get(),
            allowUnsigned.get(),
            CompiledAndroidOutput(
                apk.get().asFile,
                loaderAar.orNull?.asFile,
                coordinates.get().map { value ->
                    val parts = value.split(':')
                    Coordinate(parts[0], parts[1], parts[2])
                },
            ),
        )
    }
}

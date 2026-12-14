plugins {
    id("dev.yume.android-application")
    id("dev.yume.build")
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.kotlin.serialization)
}

android {
    namespace = "com.github.yumeyucca.yumebox"
    defaultConfig {
        applicationId = "com.github.yumeyucca.yumebox"
        // Package tasks rewrite the manifest with the full version (epoch + build number). A plain
        // assembleRelease must still carry the product version instead of the 1/build-input default,
        // otherwise an installed compile-only APK reports itself as a newer build.
        val product = providers.fileContents(rootProject.layout.projectDirectory.file("product.properties")).asText
        versionCode =
            product.map { text ->
                text.lineSequence()
                    .single { it.startsWith("project.version.code=") }
                    .substringAfter('=')
                    .trim()
                    .toInt()
            }.get()
        versionName =
            product.map { text ->
                text.lineSequence()
                    .single { it.startsWith("project.version.name=") }
                    .substringAfter('=')
                    .trim()
            }.get()
    }
    buildTypes {
        release {
            optimization.enable = true
            vcsInfo.include = false
        }
    }
}

dependencies {
    implementation(project(":core"))
    implementation(project(":locale"))
    implementation(project(":ui"))
    implementation(project(":data"))
    implementation(project(":runtime:contracts"))
    implementation(project(":runtime:seams"))
    implementation(project(":runtime:client"))
    implementation(project(":runtime:service"))
    implementation(project(":runtime:transport"))
    implementation(project(":feature:substore"))
    implementation(project(":feature:proxy"))
    implementation(project(":feature:override"))
    implementation(project(":feature:editor"))
    implementation(project(":feature:meta"))
    implementation(libs.androidx.animation)
    implementation(libs.androidx.compose.animation)
    implementation(libs.androidx.compose.ui.tooling.preview)
    implementation(libs.androidx.activity.compose)
    implementation(libs.miuix.icons.symbol)
    implementation(libs.miuix.blur)
    implementation(libs.miuix.material)
    implementation(libs.lucide.compose)
    implementation(libs.decompose)
    implementation(libs.decompose.extensions.compose)
    implementation(libs.mmkv)
    implementation(libs.koin.core)
    implementation(libs.koin.android)
    implementation(libs.koin.androidx.compose)
    implementation(libs.kotlinx.coroutines.android)
    implementation(libs.kotlinx.serialization.json)
    implementation(libs.timber)
    implementation(libs.xz)
    implementation(libs.smali.dexlib2) { exclude(group = "com.google.guava", module = "guava") }
    implementation(libs.mlkit.barcode.scanning)
    implementation(libs.androidx.camera.camera2)
    implementation(libs.androidx.camera.lifecycle)
    implementation(libs.androidx.camera.view)
    implementation(libs.androidx.camera.core)
    implementation(libs.androidx.camera.video)
    implementation(libs.sketch.compose)
    implementation(libs.sketch.http)
    implementation(libs.sketch.animated.gif)
    implementation(libs.sketch.animated.heif)
    implementation(libs.sketch.animated.webp)
    implementation(libs.sketch.animated.gif.koral)
    implementation(libs.reorderable)
    implementation(libs.aboutlibraries.core)
    implementation(libs.aboutlibraries.compose)
    implementation(libs.androidx.lifecycle.viewmodel.compose)
    implementation(libs.androidx.lifecycle.runtime.compose)
    implementation(libs.hiddenapibypass)
    implementation(libs.androidx.biometric)
    implementation(libs.androidx.appcompat)
    implementation(libs.androidx.core.ktx)
    implementation(libs.androidx.core.splashscreen)
    implementation(libs.commons.lang3)
}

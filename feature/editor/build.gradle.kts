import com.android.build.api.variant.LibraryAndroidComponentsExtension
import dev.yume.build.GenerateLanguageTables
import dev.yume.build.PackTextAssets

plugins {
    id("dev.yume.android-library")
    id("dev.yume.build")
    alias(libs.plugins.kotlin.compose)
}

extensions.getByType(LibraryAndroidComponentsExtension::class.java).onVariants { variant ->
    val suffix = variant.name.replaceFirstChar(Char::uppercaseChar)
    val tables =
        tasks.register<GenerateLanguageTables>("generate${suffix}LanguageTables") {
            grammars.set(layout.projectDirectory.file("resources/textmate/languages.json"))
        }
    variant.sources.kotlin?.addGeneratedSourceDirectory(tables, GenerateLanguageTables::output)
    val pack =
        tasks.register<PackTextAssets>("pack${suffix}TextAssets") {
            source.set(layout.projectDirectory.dir("grammar"))
            archiveIncludes.set(listOf("textmate/*/syntaxes/*", "textmate/cursor-*.json"))
            archiveName.set("textmate.xz")
        }
    variant.sources.assets?.addGeneratedSourceDirectory(pack, PackTextAssets::output)
}

android { namespace = "com.github.yumeyucca.yumebox.feature.editor" }

dependencies {
    implementation(project(":core"))
    implementation(project(":common"))
    implementation(project(":locale"))
    implementation(project(":ui"))
    implementation(libs.rosemoe.language.textmate)
    implementation(libs.rosemoe.oniguruma)
    implementation(libs.xz)
    implementation(libs.androidx.compose.material3)
    implementation(libs.glasmio.icons)
    implementation(libs.androidx.annotation.jvm)
    implementation(libs.androidx.activity.compose)
    implementation(libs.androidx.navigationevent.compose)
    implementation(libs.androidx.lifecycle.viewmodel.ktx)
    implementation(libs.kotlinx.coroutines.android)
    implementation(libs.koin.core)
    implementation(libs.koin.android)
    implementation(libs.koin.androidx.compose)
    implementation(libs.timber)
    implementation(libs.lucide.compose)
    implementation(libs.miuix.icons.symbol)
}

plugins {
    id("dev.yume.android-library")
    id("dev.yume.build")
    alias(libs.plugins.kotlin.compose)
}

android { namespace = "com.github.yumeyucca.yumebox.feature.editor" }

dependencies {
    api(project(":core"))
    api(project(":common"))
    api(project(":locale"))
    api(project(":ui"))
    implementation(platform(libs.editor.bom))
    implementation(libs.rosemoe.editor)
    implementation(libs.rosemoe.language.textmate)
    implementation(libs.rosemoe.oniguruma)
    implementation(libs.androidx.activity.compose)
    implementation(libs.androidx.lifecycle.viewmodel.ktx)
    implementation(libs.kotlinx.coroutines.android)
    implementation(libs.koin.core)
    implementation(libs.koin.android)
    implementation(libs.koin.androidx.compose)
    implementation(libs.timber)
    implementation(libs.lucide.compose)
    implementation(libs.miuix.icons.symbol)
}

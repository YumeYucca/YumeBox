plugins {
    id("dev.yume.android-library")
    id("dev.yume.build")
    alias(libs.plugins.kotlin.compose)
}

android { namespace = "com.github.yumeyucca.yumebox.feature.proxy" }

dependencies {
    api(project(":core"))
    api(project(":common"))
    api(project(":locale"))
    api(project(":ui"))
    api(project(":data"))
    api(project(":runtime:client"))
    implementation(libs.androidx.activity.compose)
    implementation(libs.androidx.lifecycle.viewmodel.ktx)
    implementation(libs.kotlinx.coroutines.android)
    implementation(libs.koin.core)
    implementation(libs.koin.android)
    implementation(libs.koin.androidx.compose)
    implementation(libs.timber)
    implementation(libs.sketch.compose)
    implementation(libs.sketch.http)
    implementation(libs.miuix.icons.symbol)
    implementation(libs.lucide.compose)
}

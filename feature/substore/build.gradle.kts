plugins {
    id("dev.yume.android-library")
    id("dev.yume.build")
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.kotlin.serialization)
}

android { namespace = "com.github.yumeyucca.yumebox.feature.substore" }

dependencies {
    api(project(":core"))
    api(project(":common"))
    api(project(":locale"))
    api(project(":ui"))
    api(project(":data"))
    implementation(libs.kotlinx.coroutines.android)
    implementation(libs.koin.core)
    implementation(libs.koin.android)
    implementation(libs.koin.androidx.compose)
    implementation(libs.androidx.lifecycle.viewmodel.ktx)
    implementation(libs.ktor.client.core)
    implementation(libs.ktor.client.android)
    implementation(libs.commons.compress)
    implementation(libs.xz)
    implementation(libs.javet.node.android)
    implementation(libs.timber)
}

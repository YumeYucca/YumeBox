plugins {
    id("dev.yume.android-library")
    id("dev.yume.build")
    alias(libs.plugins.kotlin.serialization)
}

android { namespace = "com.github.yumeyucca.yumebox.runtime.service" }

dependencies {
    api(project(":runtime:contracts"))
    implementation(project(":runtime:transport"))
    implementation(project(":core"))
    implementation(project(":locale"))
    implementation(project(":data"))
    implementation(project(":runtime:seams"))
    implementation(libs.androidx.core.ktx)
    implementation(libs.kotlinx.coroutines.android)
    implementation(libs.kotlinx.serialization.json)
    implementation(libs.xz)
    implementation(libs.ktor.client.core)
    implementation(libs.ktor.client.okhttp)
    implementation(libs.ktor.client.content.negotiation)
    implementation(libs.ktor.serialization.kotlinx.json)
    implementation(libs.mmkv)
    implementation(libs.timber)
    implementation(libs.koin.core)
    implementation(libs.libsu.core)
    implementation(libs.libsu.service)
    implementation(libs.shizuku.api)
    implementation(libs.shizuku.provider)
}

plugins {
    id("dev.yume.android-library")
    alias(libs.plugins.kotlin.serialization)
}

android { namespace = "com.github.yumeyucca.yumebox.runtime.transport" }

dependencies {
    api(project(":runtime:contracts"))
    implementation(libs.ktor.client.core)
    implementation(libs.ktor.client.okhttp)
    implementation(libs.ktor.client.content.negotiation)
    implementation(libs.ktor.serialization.kotlinx.json)
    implementation(libs.kotlinx.coroutines.core)
    implementation(libs.kotlinx.serialization.json)
    implementation(libs.timber)
}

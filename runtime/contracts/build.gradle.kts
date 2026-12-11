plugins {
    id("dev.yume.android-library")
    id("dev.yume.build")
    alias(libs.plugins.kotlin.serialization)
}

android { namespace = "com.github.yumeyucca.yumebox.runtime.api" }

dependencies {
    api(project(":core"))
    implementation(libs.kotlinx.coroutines.android)
    implementation(libs.kotlinx.serialization.json)
}

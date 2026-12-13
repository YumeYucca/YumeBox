plugins {
    id("dev.yume.android-library")
    id("dev.yume.build")
    alias(libs.plugins.kotlin.serialization)
}

android { namespace = "com.github.yumeyucca.yumebox.core" }

dependencies {
    api(project(":core-model"))
    implementation(libs.kotlinx.coroutines.android)
    implementation(libs.kotlinx.serialization.json)
    implementation(libs.snake.yaml)
    implementation(libs.androidx.annotation.jvm)
    implementation(libs.timber)
}

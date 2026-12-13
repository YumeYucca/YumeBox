plugins {
    id("dev.yume.android-library")
    id("dev.yume.build")
    alias(libs.plugins.ksp)
    alias(libs.plugins.kotlin.serialization)
}

android { namespace = "com.github.yumeyucca.yumebox.data" }

ksp { arg("room.schemaLocation", layout.projectDirectory.dir("schemas").asFile.path) }

dependencies {
    api(project(":core-model"))
    api(project(":runtime:contracts"))
    implementation(project(":core"))
    implementation(project(":locale"))
    implementation(project(":runtime:seams"))
    implementation(project(":common"))
    api(libs.kotlinx.coroutines.core)
    implementation(libs.kotlinx.coroutines.android)
    implementation(libs.kotlinx.serialization.json)
    implementation(libs.snake.yaml)
    implementation(libs.ktor.client.core)
    implementation(libs.ktor.client.okhttp)
    implementation(libs.ktor.client.content.negotiation)
    implementation(libs.ktor.serialization.kotlinx.json)
    implementation(libs.timber)
    implementation(libs.koin.core)
    implementation(libs.androidx.room.runtime)
    implementation(libs.androidx.room.ktx)
    implementation(libs.mmkv)
    ksp(libs.androidx.room.compiler)
}

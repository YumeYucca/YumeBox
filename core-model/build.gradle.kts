plugins {
    alias(libs.plugins.kotlin.jvm)
    alias(libs.plugins.kotlin.serialization)
}

/**
 * Pure-JVM data models shared by the Android modules and the runtime seam.
 *
 * No Android type may enter this module: models here are the serialized wire format across the JNI channel, the
 * on-disk cache and the REST controller, and `domain.model` is the coroutine-based projection over them. Keeping the
 * package names (`core.model`, `core.util`, `domain.model`) unchanged means the split costs no import churn.
 */
kotlin {
    jvmToolchain(25)
    compilerOptions.jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_1_8)
    sourceSets.named("main") { kotlin.setSrcDirs(listOf("src")) }
}

java {
    sourceCompatibility = JavaVersion.VERSION_1_8
    targetCompatibility = JavaVersion.VERSION_1_8
}

dependencies {
    api(libs.kotlinx.serialization.json)
    // The pure proxy/traffic projections expose StateFlow/SharedFlow; they must not pull in Android to do it.
    api(libs.kotlinx.coroutines.core)
    implementation(libs.snake.yaml)
}

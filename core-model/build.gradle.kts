plugins {
    alias(libs.plugins.kotlin.jvm)
    alias(libs.plugins.kotlin.serialization)
}

/**
 * Pure-JVM data models shared by the Android modules and the runtime seam.
 *
 * No Android type may enter this module: every model here is `@Serializable`, which is the single wire format across
 * the JNI channel, the on-disk cache and the REST controller. Keeping the package (`core.model`) unchanged means the
 * split costs no import churn.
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

dependencies { api(libs.kotlinx.serialization.json) }

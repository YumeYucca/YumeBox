plugins {
    alias(libs.plugins.kotlin.jvm)
    alias(libs.plugins.kotlin.serialization)
}

/**
 * The runtime seam: every type the UI, the client facade and the service share.
 *
 * This module is deliberately a plain JVM library — no Android plugin — so `ui` and `feature` compile against the
 * contract without inheriting the Android SDK or any service implementation. Android-only declarations (`Context`,
 * `Intent`, `ComponentName`) live in `runtime:seams` under the same package.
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
    api(project(":core-model"))
    api(libs.kotlinx.coroutines.core)
    api(libs.kotlinx.serialization.json)
}

plugins {
    id("dev.yume.android-library")
}

/**
 * The Android half of `runtime:contracts`.
 *
 * `runtime:contracts` is a plain JVM module so UI code can compile against the runtime seam without an Android SDK
 * dependency. The handful of declarations that genuinely need Android (`Context`, `ComponentName`, `Intent`) live here
 * instead, under the same package, so relocating them cost no import churn.
 */
android { namespace = "com.github.yumeyucca.yumebox.runtime.seams" }

dependencies {
    implementation(project(":core"))
    implementation(libs.androidx.core.ktx)
    implementation(libs.timber)
}

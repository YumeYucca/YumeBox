plugins {
    id("dev.yume.android-library")
    id("dev.yume.build")
}

android { namespace = "com.github.yumeyucca.yumebox.common" }

dependencies {
    api(libs.kotlinx.coroutines.core)
    implementation(libs.androidx.core.ktx)
    implementation(libs.timber)
}

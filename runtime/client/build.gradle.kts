plugins {
    id("dev.yume.android-library")
    id("dev.yume.build")
}

android { namespace = "com.github.yumeyucca.yumebox.runtime.client" }

dependencies {
    api(project(":runtime:contracts"))
    implementation(project(":runtime:seams"))
    implementation(libs.androidx.core.ktx)
    implementation(libs.timber)
}

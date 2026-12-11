plugins {
    id("dev.yume.android-library")
    id("dev.yume.build")
}

android { namespace = "com.github.yumeyucca.yumebox.loader" }

dependencies {
    implementation(libs.androidx.annotation.jvm)
    implementation(libs.hiddenapibypass)
}

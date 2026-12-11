plugins {
    id("dev.yume.android-library")
    id("dev.yume.build")
    alias(libs.plugins.kotlin.compose)
}

android { namespace = "com.github.yumeyucca.yumebox.locale" }

dependencies { api(libs.lyricist) }

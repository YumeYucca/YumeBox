plugins {
    id("dev.yume.android-library")
    id("dev.yume.build")
}

android { namespace = "com.github.yumeyucca.yumebox.locale" }

dependencies { api(libs.lyricist) }

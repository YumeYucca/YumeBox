buildscript {
    configurations.all {
        resolutionStrategy {
            force("com.google.guava:guava:33.7.2-android")
        }
    }
}

plugins {
    alias(libs.plugins.android.application) apply false
    alias(libs.plugins.android.library) apply false
    alias(libs.plugins.kotlin.jvm) apply false
    alias(libs.plugins.kotlin.serialization) apply false
    alias(libs.plugins.kotlin.compose) apply false
    alias(libs.plugins.ksp) apply false
    id("dev.yume.packaging")
    id("dev.yume.ktfmt")
}

subprojects {
    configurations.configureEach {
        resolutionStrategy.eachDependency {
            when {
                requested.group == "com.google.protobuf" -> useVersion("3.25.9")
                requested.group == "org.bouncycastle" -> useVersion("1.86")
                requested.group == "io.netty" -> useVersion("4.1.136.Final")
                requested.group.startsWith("tools.jackson") -> useVersion("3.1.8")
                requested.group == "org.apache.httpcomponents" && requested.name == "httpclient" ->
                    useVersion("4.5.14")
                requested.group == "org.apache.commons" && requested.name == "commons-lang3" ->
                    useVersion("3.20.0")
                requested.group == "com.google.guava" && requested.name == "guava" ->
                    useVersion("33.7.2-android")
            }
        }
    }
}

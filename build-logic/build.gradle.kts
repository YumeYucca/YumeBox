plugins {
    `java-gradle-plugin`
    alias(libs.plugins.kotlin.jvm)
}
java {
    sourceCompatibility = JavaVersion.VERSION_24
    targetCompatibility = JavaVersion.VERSION_24
}

kotlin {
    compilerOptions.jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.fromTarget("24"))
    sourceSets.named("main") { kotlin.setSrcDirs(listOf("src")) }
}

configurations.configureEach {
    resolutionStrategy.eachDependency {
        if (requested.group == "com.google.guava" && requested.name == "guava") useVersion("33.7.2-android")
    }
}

dependencies {
    implementation("com.android.tools.build:gradle:9.6.0-alpha09") {
        exclude(group = "org.jetbrains.kotlin", module = "kotlin-gradle-plugin")
        exclude(group = "org.jetbrains.kotlin", module = "kotlin-compiler-embeddable")
    }
    compileOnly("org.jetbrains.kotlin:kotlin-gradle-plugin:2.4.21")
    implementation("org.tukaani:xz:1.12")
    implementation("com.android.tools.build:aapt2-proto:9.5.3-16666295")
    implementation("com.google.protobuf:protobuf-java:3.25.9")
    implementation("org.jetbrains.kotlinx:kotlinx-serialization-json:1.13.0")
}

gradlePlugin {
    plugins {
        register("androidLibrary") {
            id = "dev.yume.android-library"
            implementationClass = "dev.yume.build.YumeAndroidLibraryPlugin"
        }
        register("androidApplication") {
            id = "dev.yume.android-application"
            implementationClass = "dev.yume.build.YumeAndroidApplicationPlugin"
        }
        register("build") {
            id = "dev.yume.build"
            implementationClass = "dev.yume.build.YumeBuildPlugin"
        }
        register("packaging") {
            id = "dev.yume.packaging"
            implementationClass = "dev.yume.build.YumePackagingPlugin"
        }
    }
}

pluginManagement {
    repositories {
        google()
        if (System.getenv("GITHUB_ACTIONS") == "true") {
            maven("https://maven-central.storage-download.googleapis.com/maven2/")
        }
        mavenCentral()
        gradlePluginPortal()
    }
    includeBuild("build-logic")
    plugins { id("com.android.settings") version "9.6.0-alpha09" }
}

buildscript {
    configurations.all {
        resolutionStrategy {
            force("com.google.guava:guava:33.7.2-android")
        }
    }
}

plugins { id("com.android.settings") }

android { kotlinGradlePluginVersion = "2.4.21" }

dependencyResolutionManagement {
    repositoriesMode.set(RepositoriesMode.FAIL_ON_PROJECT_REPOS)
    repositories {
        google()
        if (System.getenv("GITHUB_ACTIONS") == "true") {
            maven("https://maven-central.storage-download.googleapis.com/maven2/")
        }
        mavenCentral {
            content {
                excludeGroup("com.github.topjohnwu.libsu")
                excludeGroup("com.github.bmoliveira")
                excludeGroup("io.github.YumeYucca")
            }
        }
        maven("https://jitpack.io") { content { includeGroupByRegex("com[.]github[.].*") } }
        maven("https://raw.githubusercontent.com/MetaCubeX/maven-backup/main/releases")
        maven {
            name = "lucide-compose"
            content { includeGroup("io.github.YumeYucca") }
            url = uri("https://maven.pkg.github.com/YumeYucca/lucide-compose")
            credentials {
                val properties = java.util.Properties()
                val local = rootDir.resolve("local.properties")
                if (local.isFile) local.inputStream().use(properties::load)
                username = properties.getProperty("gpr.user") ?: System.getenv("GITHUB_ACTOR")
                password = properties.getProperty("gpr.key") ?: System.getenv("GITHUB_TOKEN")
            }
        }
    }
}

rootProject.name = "YumeBox"

include(
    "api",
    "app",
    "core",
    "core-model",
    "data",
    "feature:editor",
    "feature:meta",
    "feature:override",
    "feature:proxy",
    "feature:substore",
    "locale",
    "pack",
    "runtime:client",
    "runtime:contracts",
    "runtime:seams",
    "runtime:service",
    "runtime:transport",
    "ui",
)

pluginManagement {
    repositories {
        google()
        mavenCentral()
        gradlePluginPortal()
    }
    includeBuild("build-logic")
    plugins { id("com.android.settings") version "9.6.0-alpha09" }
}

plugins { id("com.android.settings") }

android { kotlinGradlePluginVersion = "2.4.21" }

dependencyResolutionManagement {
    repositoriesMode.set(RepositoriesMode.FAIL_ON_PROJECT_REPOS)
    repositories {
        google()
        mavenCentral()
        maven("https://jitpack.io")
        maven("https://raw.githubusercontent.com/MetaCubeX/maven-backup/main/releases")
        maven {
            name = "lucide-compose"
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

// The Glasmio fork is consumed as source: its icons module no longer packs the SF Symbols catalog, and the
// host substitutes the published coordinates with these projects. Everything else here stays on Maven Central.
includeBuild("third_party/Glasmio")

include(
    "api",
    "app",
    "common",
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
    "ui",
)

plugins {
    alias(libs.plugins.kotlin.jvm)
    alias(libs.plugins.kotlin.serialization)
    `maven-publish`
}

group = "io.github.yumeyucca.yumebox"
version = providers.gradleProperty("api.version").getOrElse("0.1.0-SNAPSHOT")

kotlin {
    jvmToolchain(25)
    compilerOptions.jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_1_8)
    sourceSets.named("main") { kotlin.setSrcDirs(listOf("src")) }
}

java {
    sourceCompatibility = JavaVersion.VERSION_1_8
    targetCompatibility = JavaVersion.VERSION_1_8
    withSourcesJar()
}

dependencies {
    api(libs.ktor.client.core)
    api(libs.ktor.client.okhttp)
    implementation(libs.kotlinx.serialization.json)
    implementation(libs.kotlinx.coroutines.core)
}

publishing {
    publications {
        create<MavenPublication>("api") {
            from(components["java"])
            artifactId = "api"
            pom {
                name.set("YumeBox API")
                description.set("Kotlin client for the YumeBox controller REST API.")
                url.set("https://github.com/YumeYucca/YumeBox")
                licenses {
                    license {
                        name.set("GNU Affero General Public License v3.0")
                        url.set("https://www.gnu.org/licenses/agpl-3.0.html")
                    }
                }
                scm {
                    url.set("https://github.com/YumeYucca/YumeBox.git")
                    connection.set("scm:git:https://github.com/YumeYucca/YumeBox.git")
                    developerConnection.set("scm:git:ssh://git@github.com/YumeYucca/YumeBox.git")
                }
            }
        }
    }
    repositories {
        maven {
            name = "GitHubPackages"
            url = uri("https://maven.pkg.github.com/YumeYucca/YumeBox")
            credentials {
                username = providers.environmentVariable("GITHUB_ACTOR").orNull
                password = providers.environmentVariable("GITHUB_TOKEN").orNull
            }
        }
    }
}

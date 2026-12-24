plugins {
    `java-gradle-plugin`
    alias(libs.plugins.kotlin.jvm)
}

java {
    sourceCompatibility = JavaVersion.VERSION_21
    targetCompatibility = JavaVersion.VERSION_21
}

kotlin {
    compilerOptions.jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.fromTarget("21"))
    sourceSets.named("main") { kotlin.setSrcDirs(listOf("src")) }
}


gradlePlugin {
    plugins {
        register("ktfmt") {
            id = "dev.yume.ktfmt"
            implementationClass = "dev.yume.ktfmt.KtfmtPlugin"
        }
    }
}

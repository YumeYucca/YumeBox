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

dependencies {
    implementation("com.facebook:ktfmt:0.64") {
        exclude(group = "org.jetbrains.kotlin", module = "kotlin-compiler-embeddable")
    }
}

gradlePlugin {
    plugins {
        register("ktfmt") {
            id = "dev.yume.ktfmt"
            implementationClass = "dev.yume.ktfmt.KtfmtPlugin"
        }
    }
}

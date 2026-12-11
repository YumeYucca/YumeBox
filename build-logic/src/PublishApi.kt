package dev.yume.build

import java.io.File

/** Gradle Maven publishing. Version and repository overrides stay in the publication, not in build files. */
fun publishApi(root: File, options: Map<String, String>, remote: Boolean) {
    val version = requireNotNull(options["api.version"]) { "Pass -Papi.version=<Maven version>" }
    require(Regex("[A-Za-z0-9_.+-]+").matches(version) && !version.contains("..")) { "Invalid Maven version" }
    val group = options["api.group"] ?: "io.github.yumeyucca.yumebox"
    require(Regex("[A-Za-z0-9_.-]+").matches(group) && !group.contains(".."))
    val repository = options["api.githubRepository"] ?: "YumeYucca/YumeBox"
    require(Regex("[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+").matches(repository) && !repository.contains(".."))
    if (remote) {
        requireNotNull(System.getenv("GITHUB_ACTOR")) { "GITHUB_ACTOR is required" }
        requireNotNull(System.getenv("GITHUB_TOKEN")) { "GITHUB_TOKEN is required" }
    }
    val staging = root.resolve("build/api-publication").apply { mkdirs() }
    val launcher =
        if (System.getProperty("os.name").startsWith("Windows"))
            listOf("cmd.exe", "/d", "/c", root.resolve("gradlew.bat").path)
        else listOf("sh", root.resolve("gradlew").path)
    val command =
        launcher +
            listOf(
                if (remote) ":api:publishMavenPublicationToGitHubPackagesRepository"
                else ":api:publishToMavenLocal",
                "--no-daemon",
            ) + if (remote) emptyList() else listOf("-Dmaven.repo.local=${staging.absolutePath}")
    val process =
        ProcessBuilder(command)
            .directory(root)
            .redirectErrorStream(true)
            .also { builder ->
                builder.environment()["YUME_API_VERSION"] = version
                builder.environment()["YUME_API_GROUP"] = group
                builder.environment()["YUME_API_REPOSITORY"] = repository
            }
            .start()
    process.inputStream.bufferedReader(Charsets.UTF_8).forEachLine(::println)
    check(process.waitFor() == 0) { "Gradle API publication failed" }
    if (!remote && !version.endsWith("-SNAPSHOT")) {
        val directory = staging.resolve("${group.replace('.', '/')}/api/$version")
        listOf(".jar", "-sources.jar", "-javadoc.jar", ".pom").forEach { suffix ->
            check(directory.resolve("api-$version$suffix").isFile) { "API publication missing $suffix" }
        }
    }
}

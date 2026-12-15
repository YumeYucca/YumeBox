/*
 * This file is part of YumeBox.
 *
 * YumeBox is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program. If not, see <https://www.gnu.org/licenses/>.
 *
 * Copyright (c)  YumeYucca 2025 - Present
 *
 */

package dev.yume.packer

import java.io.File
import java.util.zip.ZipFile

class LoaderDexBuilder(
    private val sdkDirectory: File,
    private val workingDirectory: File,
) {
    fun build(loaderAar: File, runtimeArtifacts: Collection<File>, minSdk: Int, output: File) {
        output.deleteRecursively()
        output.mkdirs()

        val inputs = mutableListOf<File>()
        workingDirectory.mkdirs()
        inputs += if (loaderAar.extension == "aar") extractClassesJar(loaderAar, "loader") else loaderAar
        runtimeArtifacts.sortedBy(File::getName).forEachIndexed { index, artifact ->
            inputs +=
                if (artifact.extension == "aar") {
                    extractClassesJar(artifact, "dependency-$index")
                } else {
                    artifact
                }
        }

        val sdk = sdkDirectory
        val buildTools =
            sdk.resolve("build-tools/${AndroidTools.BUILD_TOOLS_VERSION}").also {
                check(it.isDirectory) { "Android build-tools ${AndroidTools.BUILD_TOOLS_VERSION} missing under $sdk" }
            }
        val platform =
            sdk.resolve("platforms")
                .listFiles()
                ?.filter { it.isDirectory && it.resolve("android.jar").isFile }
                ?.maxWithOrNull { left, right ->
                    compareVersions(
                        left.name.removePrefix("android-"),
                        right.name.removePrefix("android-"),
                    )
                } ?: error("No Android platform installation found under $sdk")
        val d8Jar = buildTools.resolve("lib/d8.jar")
        check(d8Jar.isFile) { "D8 not found: $d8Jar" }

        val command =
            mutableListOf(
                javaExecutable(),
                "-cp",
                d8Jar.absolutePath,
                "com.android.tools.r8.D8",
                "--release",
                "--min-api",
                minSdk.toString(),
                "--lib",
                platform.resolve("android.jar").absolutePath,
                "--output",
                output.absolutePath,
            )
        command += inputs.map(File::getAbsolutePath)
        runCommand(command, "D8 failed while building the loader DEX")
        check(output.resolve("classes.dex").isFile) { "D8 did not produce classes.dex" }
    }

    private fun extractClassesJar(aar: File, stem: String): File {
        val destination = workingDirectory.resolve("$stem-classes.jar")
        ZipFile(aar).use { zip ->
            val entry =
                zip.getEntry("classes.jar")
                    ?: zip.entries()
                        .toList()
                        .filter { !it.isDirectory && it.name.startsWith("libs/") && it.name.endsWith(".jar") }
                        .singleOrNull()
                    ?: error("No classes jar found in $aar")
            zip.getInputStream(entry).use { input -> destination.outputStream().use(input::copyTo) }
        }
        return destination
    }

    private fun compareVersions(left: String, right: String): Int {
        val a = left.split('.', '-', '_').map { it.toIntOrNull() ?: 0 }
        val b = right.split('.', '-', '_').map { it.toIntOrNull() ?: 0 }
        for (index in 0 until maxOf(a.size, b.size)) {
            val comparison = (a.getOrElse(index) { 0 }).compareTo(b.getOrElse(index) { 0 })
            if (comparison != 0) return comparison
        }
        return 0
    }

    private fun javaExecutable(): String = File(System.getProperty("java.home"), "bin/java").absolutePath

    private fun runCommand(command: List<String>, failure: String) {
        val process = ProcessBuilder(command).inheritIO().start()
        check(process.waitFor() == 0) { failure }
    }
}

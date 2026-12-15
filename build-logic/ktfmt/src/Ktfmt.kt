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

package dev.yume.ktfmt

import java.io.File
import java.lang.reflect.InvocationTargetException
import java.lang.reflect.Method
import java.net.URLClassLoader
import java.nio.file.Files
import java.nio.file.Path
import kotlin.io.path.Path
import kotlin.io.path.exists
import kotlin.io.path.extension
import kotlin.io.path.invariantSeparatorsPathString
import kotlin.io.path.isRegularFile
import kotlin.io.path.name
import kotlin.io.path.readText
import kotlin.io.path.writeText

private const val MaxWidth = 120
private const val BlockIndent = 4
private const val ContinuationIndent = 4

private val SkippedDirectories =
    setOf(
        "build",
        ".gradle",
        ".kotlin",
        "node_modules",
        "output_apk",
        "third_party",
    )

private fun isSourceRoot(directory: Path): Boolean = directory.name == "src" || directory.name.startsWith("src@")

/** Collects every Kotlin source under the project's `src` and `src@<platform>` directories. */
private fun kotlinSources(projectRootDir: Path): List<Path> {
    val kotlinOnly = Regex(".*\\.kts?")
    val sources = mutableListOf<Path>()
    fun visit(directory: Path) {
        Files.newDirectoryStream(directory).use { entries ->
            for (entry in entries) {
                if (!Files.isDirectory(entry)) continue
                if (isSourceRoot(entry)) {
                    Files.walk(entry).use { paths ->
                        paths
                            .filter { it.isRegularFile() && kotlinOnly.matches(it.fileName.toString()) }
                            .filter { path -> entry.relativize(path).none { it.toString() in SkippedDirectories } }
                            .forEach(sources::add)
                    }
                } else if (entry.name !in SkippedDirectories && !entry.name.startsWith(".")) {
                    visit(entry)
                }
            }
        }
    }
    visit(projectRootDir)
    return sources.sortedBy(Path::toString)
}

/**
 * ktfmt on its own class path: the formatter is loaded from [classpath] with the platform class loader as parent so its
 * Kotlin compiler cannot clash with the Gradle Kotlin plugin's copy. The plugin itself stays dependency-free.
 */
private class KtfmtFormatter(classpath: List<File>) : AutoCloseable {
    private val loader =
        URLClassLoader(classpath.map { it.toURI().toURL() }.toTypedArray(), ClassLoader.getPlatformClassLoader())
    private val formatMethod: Method
    private val options: Any

    init {
        try {
            val formatterClass = loader.loadClass("com.facebook.ktfmt.format.Formatter")
            val optionsClass = loader.loadClass("com.facebook.ktfmt.format.FormattingOptions")
            val builderClass = loader.loadClass("com.facebook.ktfmt.format.FormattingOptions\$Builder")
            var builder: Any = builderClass.getConstructor().newInstance()
            builder = builderClass.getMethod("maxWidth", Int::class.java).invoke(builder, MaxWidth)
            builder = builderClass.getMethod("blockIndent", Int::class.java).invoke(builder, BlockIndent)
            builder = builderClass.getMethod("continuationIndent", Int::class.java).invoke(builder, ContinuationIndent)
            builder = builderClass.getMethod("removeUnusedImports", Boolean::class.java).invoke(builder, false)
            options = builderClass.getMethod("build").invoke(builder)
            formatMethod = formatterClass.getMethod("format", optionsClass, String::class.java)
        } catch (error: ReflectiveOperationException) {
            throw IllegalStateException("ktfmt runtime is unavailable: ${error.message}", error)
        }
    }

    fun format(source: String): String =
        try {
            formatMethod.invoke(null, options, source) as String
        } catch (error: InvocationTargetException) {
            throw error.targetException
        }

    override fun close() = loader.close()
}

/**
 * Formats every Kotlin source of the project with ktfmt. With [write] disabled it only reports the files that differ
 * and fails when there are any.
 */
fun formatKtfmt(
    projectRootDir: String,
    classpath: List<File>,
    write: Boolean = false,
) {
    val root = Path(projectRootDir)
    if (!root.exists()) return
    var changed = 0
    var unparsable = 0
    val sources = kotlinSources(root)
    KtfmtFormatter(classpath).use { formatter ->
        for (source in sources) {
            val original = source.readText()
            val formatted =
                try {
                    formatter.format(original)
                } catch (exception: Exception) {
                    println(
                        "ktfmt: cannot format ${root.relativize(source).invariantSeparatorsPathString}: ${exception.message}"
                    )
                    unparsable++
                    continue
                }
            if (formatted == original) continue
            changed++
            if (write) {
                source.writeText(formatted)
            } else {
                println("ktfmt: ${root.relativize(source).invariantSeparatorsPathString} needs formatting")
            }
        }
    }
    val outcome = if (write) "reformatted" else "need formatting"
    println("ktfmt: ${sources.size} files scanned, $changed $outcome, $unparsable unparsable")
    if (!write && changed > 0) error("ktfmt: $changed file(s) are not formatted; run ./gradlew formatKtfmt")
}

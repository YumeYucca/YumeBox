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

import org.gradle.api.DefaultTask
import org.gradle.api.Plugin
import org.gradle.api.Project
import org.gradle.api.artifacts.VersionCatalogsExtension
import org.gradle.api.attributes.Attribute
import org.gradle.api.attributes.Bundling
import org.gradle.api.file.ConfigurableFileCollection
import org.gradle.api.provider.Property
import org.gradle.api.tasks.Input
import org.gradle.api.tasks.Internal
import org.gradle.api.tasks.TaskAction
import org.gradle.api.tasks.UntrackedTask

class KtfmtPlugin : Plugin<Project> {
    override fun apply(project: Project) {
        val ktfmtVersion =
            project.extensions
                .getByType(VersionCatalogsExtension::class.java)
                .named("libs")
                .findVersion("ktfmt")
                .get()
                .requiredVersion
        val ktfmtRuntime =
            project.configurations.create("ktfmtRuntime") { configuration ->
                configuration.isCanBeConsumed = false
                configuration.isCanBeResolved = true
                configuration.isVisible = false
                configuration.attributes.attribute(
                    Attribute.of("org.gradle.dependency.bundling", String::class.java),
                    Bundling.SHADOWED,
                )
            }
        project.dependencies.add(ktfmtRuntime.name, "com.facebook:ktfmt:$ktfmtVersion")

        val root = project.rootProject.layout.projectDirectory.asFile.absolutePath
        project.tasks.register("formatKtfmt", KtfmtTask::class.java) { task ->
            task.group = "formatting"
            task.rootPath.set(root)
            task.write.set(true)
            task.ktfmtClasspath.from(ktfmtRuntime)
        }
        project.tasks.register("checkKtfmt", KtfmtTask::class.java) { task ->
            task.group = "verification"
            task.rootPath.set(root)
            task.write.set(false)
            task.ktfmtClasspath.from(ktfmtRuntime)
        }
    }
}

@UntrackedTask(because = "scans and rewrites the whole checkout, including sources outside this project")
abstract class KtfmtTask : DefaultTask() {
    @get:Input abstract val rootPath: Property<String>

    @get:Input abstract val write: Property<Boolean>

    @get:Internal abstract val ktfmtClasspath: ConfigurableFileCollection

    @TaskAction
    fun run() {
        formatKtfmt(rootPath.get(), ktfmtClasspath.files.toList(), write.get())
    }
}

package dev.yume.ktfmt

import org.gradle.api.DefaultTask
import org.gradle.api.Plugin
import org.gradle.api.Project
import org.gradle.api.provider.Property
import org.gradle.api.tasks.Input
import org.gradle.api.tasks.TaskAction
import org.gradle.api.tasks.UntrackedTask

class KtfmtPlugin : Plugin<Project> {
    override fun apply(project: Project) {
        val root = project.rootProject.layout.projectDirectory.asFile.absolutePath
        project.tasks.register("formatKtfmt", KtfmtTask::class.java) { task ->
            task.group = "formatting"
            task.rootPath.set(root)
            task.write.set(true)
        }
        project.tasks.register("checkKtfmt", KtfmtTask::class.java) { task ->
            task.group = "verification"
            task.rootPath.set(root)
            task.write.set(false)
        }
    }
}

@UntrackedTask(because = "scans and rewrites the whole checkout, including sources outside this project")
abstract class KtfmtTask : DefaultTask() {
    @get:Input abstract val rootPath: Property<String>

    @get:Input abstract val write: Property<Boolean>

    @TaskAction
    fun run() {
        formatKtfmt(rootPath.get(), write.get())
    }
}

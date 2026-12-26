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

package com.github.yumeyucca.yumebox.runtime.service.core

import android.content.Context
import java.io.File

/** Resolves the APK shell and the selected downloaded core, falling back to bundled Alpha. */
class CoreArtifacts(private val kernelManager: KernelManager) {
    companion object {
        const val SHELL_NAME = "libmihomo.so"
        const val PREVIEW_SHELL_NAME = "libpreview.so"
        const val LIBRARY_NAME = "libmihomocore.so"
        const val LIBRARY_OPTION = "--core-library"
    }

    fun shell(context: Context): File = File(context.applicationInfo.nativeLibraryDir, SHELL_NAME)

    fun previewShell(context: Context): File = File(context.applicationInfo.nativeLibraryDir, PREVIEW_SHELL_NAME)

    fun library(context: Context): File {
        kernelManager.installed(context)?.let {
            return it
        }
        return bundledLibrary(context, LIBRARY_NAME)
    }

    /** Preview uses the active kernel so its controller and config semantics match the real runtime. */
    fun previewLibrary(context: Context): File = library(context)

    fun activeKernelShellAbi(context: Context): Int = kernelManager.activeKernelShellAbi(context)

    fun activeKernelRuntime(context: Context): String = kernelManager.activeKernelRuntime(context)

    /** The shell binds providers and isolates node preview after receiving the launch document. */
    fun hostArguments(context: Context, profileDir: String, config: String, preview: Boolean = false): Array<String> {
        if (!preview && !config.contains("-providers")) return emptyArray()
        return arrayOf(
            "--host-library",
            bundledLibrary(context, "liboverride.so").absolutePath,
            "--profile-dir",
            profileDir,
        )
    }

    private fun bundledLibrary(context: Context, name: String): File {
        File(context.applicationInfo.nativeLibraryDir, name).takeIf(File::isFile)?.let {
            return it
        }

        return runCatching {
                val bridge =
                    Class.forName("com.github.yumeyucca.yumebox.loader.PayloadRuntime", false, context.classLoader)
                bridge.getMethod("findNativeLibrary", String::class.java).invoke(null, name) as? String
            }
            .getOrNull()
            ?.let(::File)
            ?.takeIf(File::isFile) ?: error("Bundled $name is unavailable")
    }

    fun arguments(context: Context, coreArgs: Array<String>): Array<String> =
        arrayOf(LIBRARY_OPTION, library(context).absolutePath, *coreArgs)

    fun previewArguments(context: Context, coreArgs: Array<String>): Array<String> =
        arrayOf(LIBRARY_OPTION, previewLibrary(context).absolutePath, *coreArgs)
}

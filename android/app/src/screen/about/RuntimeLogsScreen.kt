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

@file:Suppress("FunctionName")

package com.github.yumeyucca.yumebox.screen.about

import android.content.Context
import android.net.Uri
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.produceState
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import com.github.yumeyucca.yumebox.BuildInfo
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.LanguageScope
import com.github.yumeyucca.yumebox.feature.editor.screen.ConfigPreviewScreen
import com.github.yumeyucca.yumebox.presentation.component.AppBarIconButton
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.component.AppProgress
import com.github.yumeyucca.yumebox.presentation.navigation.Navigator
import com.github.yumeyucca.yumebox.presentation.util.toast
import com.github.yumeyucca.yumebox.runtime.service.core.CoreProcess
import com.github.yumeyucca.yumebox.runtime.service.log.RuntimeLog
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.yumeyucca.lucide.Download
import io.github.yumeyucca.lucide.Lucide
import java.io.IOException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import timber.log.Timber

@Composable
internal fun RuntimeLogsScreen(navigator: Navigator) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val snapshot by
        produceState<String?>(null) {
            value = withContext(Dispatchers.IO) { readDiagnostics(context) }
        }
    val logs = snapshot
    if (logs == null) {
        Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) { AppProgress() }
        return
    }

    val export =
        rememberLauncherForActivityResult(ActivityResultContracts.CreateDocument("text/plain")) { uri ->
            if (uri == null) return@rememberLauncherForActivityResult
            scope.launch {
                val success = withContext(Dispatchers.IO) { exportDiagnostics(context, uri, logs) }
                context.toast(if (success) YumeTxt.About.Support.ExportSuccess else YumeTxt.About.Support.ExportFailed)
            }
        }
    ConfigPreviewScreen(
        navigator = navigator,
        title = YumeTxt.About.Support.RuntimeLogs,
        initialContent = logs,
        language = LanguageScope.Text,
        extraAction = {
            AppBarIconButton(onClick = { export.launch("yumebox_diagnostics_${System.currentTimeMillis()}.log") }) {
                AppIcon(Lucide.Download, YumeTxt.About.Support.ExportLogs, tint = GlasmioTheme.colors.content)
            }
        },
    )
}

private fun readDiagnostics(context: Context): String {
    val runtimeLog = RuntimeLog.snapshot(context)
    val coreLog = CoreProcess.coreDiagnosticLog(context)
    return buildString {
        appendLine("# YumeBox runtime diagnostics")
        appendLine("# app=${BuildInfo.VERSION_NAME} core=${BuildInfo.CORE_VERSION}")
        appendLine()
        appendLine("# runtime.log")
        append(runtimeLog.ifBlank { "(no runtime entries recorded)\n" })
        if (isNotEmpty() && last() != '\n') appendLine()
        appendLine()
        appendLine("# core.log")
        append(coreLog.ifBlank { "(no core entries recorded)\n" })
    }
}

private fun exportDiagnostics(context: Context, uri: Uri, logs: String): Boolean =
    try {
        context.contentResolver.openOutputStream(uri)?.bufferedWriter(Charsets.UTF_8)?.use { it.write(logs) } != null
    } catch (error: IOException) {
        Timber.e(error, "Failed to write diagnostics")
        false
    } catch (error: SecurityException) {
        Timber.e(error, "Cannot access diagnostics destination")
        false
    }

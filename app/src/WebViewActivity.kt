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

package com.github.yumeyucca.yumebox

import android.app.Activity
import android.content.Context
import android.content.Intent
import android.content.res.Configuration
import android.net.Uri
import android.os.Bundle
import android.view.WindowInsetsController
import android.webkit.ValueCallback
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.result.contract.ActivityResultContracts
import androidx.core.net.toUri
import androidx.core.view.WindowCompat
import com.github.yumeyucca.yumebox.app.util.AppLanguageManager
import com.github.yumeyucca.yumebox.app.util.buildRemotePanelUrl
import com.github.yumeyucca.yumebox.core.model.RemoteProtocol
import com.github.yumeyucca.yumebox.data.model.SubStorePanel
import com.github.yumeyucca.yumebox.data.store.RemoteControllerStore
import com.github.yumeyucca.yumebox.presentation.theme.YumeTheme
import com.github.yumeyucca.yumebox.presentation.webview.WebViewScreen
import org.koin.core.context.GlobalContext
import org.koin.core.component.KoinComponent
import org.koin.core.component.inject
import timber.log.Timber

class WebViewActivity : ComponentActivity(), KoinComponent {
    private val remoteControllerStore by inject<RemoteControllerStore>()

    companion object {
        private const val EXTRA_INITIAL_URL = "initial_url"
        private const val EXTRA_REMOTE_BACKEND_ID = "remote_backend_id"

        internal fun initialUrlOf(intent: Intent?): String? = intent?.getStringExtra(EXTRA_INITIAL_URL)

        fun intent(context: Context, initialUrl: String, remoteBackendId: String? = null): Intent =
            Intent(context, WebViewActivity::class.java).apply {
                action = Intent.ACTION_VIEW
                putExtra(EXTRA_INITIAL_URL, initialUrl)
                if (!remoteBackendId.isNullOrBlank()) putExtra(EXTRA_REMOTE_BACKEND_ID, remoteBackendId)
                if (context !is Activity) addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            }

        fun start(
            context: Context,
            initialUrl: String = "file://${context.filesDir}/frontend/index.html",
        ) {
            context.startActivity(intent(context, initialUrl))
        }
    }

    private var filePathCallback: ValueCallback<Array<Uri>>? = null

    private val fileChooserLauncher =
        registerForActivityResult(ActivityResultContracts.OpenMultipleDocuments()) { uris ->
            filePathCallback?.onReceiveValue(uris.toTypedArray())
            filePathCallback = null
        }

    fun launchFilePicker(callback: ValueCallback<Array<Uri>>?, mimeTypes: Array<String>) {
        filePathCallback?.onReceiveValue(null)
        filePathCallback = callback
        val types =
            if (mimeTypes.isEmpty() || (mimeTypes.size == 1 && mimeTypes[0].isEmpty())) {
                arrayOf("*/*")
            } else {
                mimeTypes
            }
        fileChooserLauncher.launch(types)
    }

    override fun attachBaseContext(newBase: Context) {
        super.attachBaseContext(GlobalContext.get().get<AppLanguageManager>().wrap(newBase))
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        enableEdgeToEdge()
        window.isNavigationBarContrastEnforced = false

        super.onCreate(savedInstanceState)

        WindowCompat.setDecorFitsSystemWindows(window, false)
        val isDarkMode =
            (resources.configuration.uiMode and Configuration.UI_MODE_NIGHT_MASK) == Configuration.UI_MODE_NIGHT_YES
        val useLightNavigationBarIcons = !isDarkMode
        window.insetsController?.setSystemBarsAppearance(
            if (useLightNavigationBarIcons) {
                WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS
            } else {
                0
            },
            WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS,
        )

        val loadableUrl =
            intent.getStringExtra(EXTRA_INITIAL_URL).toLoadableUrl() ?: "file://$filesDir/frontend/index.html"

        val resolvedUrl = resolvePanelUrl(loadableUrl)
        setContent {
            YumeTheme {
                WebViewScreen(
                    initialUrl = resolvedUrl,
                    allowMixedContent = resolvedUrl.usesHttpControllerFromSecurePanel(),
                )
            }
        }
    }

    /**
     * A pinned shortcut stores only the backend id. The secret is read here so it never lands in the launcher's
     * database, and the controller URL is resolved only for a built-in panel host: this activity is exported, and an
     * arbitrary external URL must never receive the bearer secret.
     */
    private fun resolvePanelUrl(loadableUrl: String): String {
        val backendId = intent.getStringExtra(EXTRA_REMOTE_BACKEND_ID)?.takeIf { it.isNotBlank() } ?: return loadableUrl
        if (!loadableUrl.isBuiltInPanelUrl()) return loadableUrl
        val backend =
            remoteControllerStore.backends.value.firstOrNull { it.id == backendId } ?: return loadableUrl
        return buildRemotePanelUrl(loadableUrl, backend)
    }

    private fun String.isBuiltInPanelUrl(): Boolean {
        val baseUrl = substringBefore("/#/").trimEnd('/')
        return SubStorePanel.entries.any { panel ->
            panel.url(RemoteProtocol.HTTP) == baseUrl || panel.url(RemoteProtocol.HTTPS) == baseUrl
        }
    }

    private fun String.usesHttpControllerFromSecurePanel(): Boolean {
        if (!startsWith("https://") || !isBuiltInPanelUrl()) return false
        return substringAfter("#/setup?", missingDelimiterValue = "")
            .substringBefore('&')
            .equals("http=true", ignoreCase = true)
    }

    private fun String?.toLoadableUrl(): String? {
        val url = this?.trim().orEmpty()
        if (url.isEmpty()) return null
        val scheme = url.substringBefore(':', missingDelimiterValue = "").lowercase()
        if (scheme == "http" || scheme == "https") return url
        if (scheme == "file") {
            val uri = url.toUri()
            val path = uri.path ?: return null
            val insideFrontend = runCatching {
                val root = java.io.File(filesDir, "frontend").canonicalFile.toPath()
                java.io.File(path).canonicalFile.toPath().startsWith(root)
            }
                .getOrDefault(false)
            if (uri.authority.isNullOrEmpty() && insideFrontend) return url
        }
        Timber.w("Refusing to load unsupported URL from an external intent: %s", url)
        return null
    }

    override fun onDestroy() {
        try {
            filePathCallback?.onReceiveValue(null)
        } catch (_: Throwable) {}
        filePathCallback = null
        super.onDestroy()
    }
}

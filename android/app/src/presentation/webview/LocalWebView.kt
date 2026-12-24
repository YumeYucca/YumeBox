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

@file:Suppress("FunctionName", "DeprecatedCallableAddReplaceWith")

package com.github.yumeyucca.yumebox.presentation.webview

import android.annotation.SuppressLint
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.view.View
import android.view.ViewGroup
import android.webkit.*
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.viewinterop.AndroidView
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import com.github.yumeyucca.yumebox.BuildInfo
import com.github.yumeyucca.yumebox.WebViewActivity
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.*
import timber.log.Timber

private object NoOpWebViewClient : WebViewClient()

private object NoOpWebChromeClient : WebChromeClient()

@SuppressLint("SetJavaScriptEnabled")
@Composable
fun LocalWebView(
    initialUrl: String,
    modifier: Modifier = Modifier,
    allowMixedContent: Boolean = false,
    onWebViewCreated: (WebView) -> Unit = {},
) {
    val lifecycleOwner = LocalLifecycleOwner.current
    val webViewRef = remember { mutableStateOf<WebView?>(null) }

    LaunchedEffect(Unit) {
        runCatching { WebView.setWebContentsDebuggingEnabled(BuildInfo.DEBUG) }
            .onFailure { Timber.w(it, "Failed to update WebView debugging state") }
    }

    DisposableEffect(lifecycleOwner) {
        val observer = LifecycleEventObserver { _, event ->
            when (event) {
                Lifecycle.Event.ON_PAUSE -> {
                    webViewRef.value?.onPause()
                }

                Lifecycle.Event.ON_RESUME -> {
                    webViewRef.value?.onResume()
                }

                else -> {}
            }
        }
        lifecycleOwner.lifecycle.addObserver(observer)

        onDispose {
            lifecycleOwner.lifecycle.removeObserver(observer)
            webViewRef.value?.let { webView ->
                webView.stopLoading()
                webView.onPause()
                webView.visibility = View.GONE
                webView.webChromeClient = NoOpWebChromeClient
                webView.webViewClient = NoOpWebViewClient
                webView.loadUrl("about:blank")
                webView.clearHistory()
                webView.removeAllViews()
                (webView.parent as? ViewGroup)?.removeView(webView)
                webView.destroy()
            }
            webViewRef.value = null
        }
    }

    if (initialUrl.isEmpty()) {
        Box(
            modifier = modifier.windowInsetsPadding(WindowInsets.safeDrawing),
            contentAlignment = Alignment.Center,
        ) {
            AppText(YumeTxt.Component.WebView.InvalidUrl)
        }
        return
    }

    AndroidView(
        factory = { ctx ->
            createWebView(ctx, initialUrl, allowMixedContent).also {
                webViewRef.value = it
                onWebViewCreated(it)
            }
        },
        modifier = modifier.windowInsetsPadding(WindowInsets.safeDrawing),
    )
}

@SuppressLint("SetJavaScriptEnabled")
private fun createWebView(
    context: Context,
    initialUrl: String,
    allowMixedContent: Boolean,
): WebView {
    val activity = context as? WebViewActivity
    val isBundledFrontend = initialUrl.startsWith("file:")
    val frontendRoot =
        runCatching { java.io.File(context.filesDir, "frontend").canonicalFile.toPath() }.getOrNull()

    fun isAllowedFileUrl(uri: Uri?): Boolean {
        if (!isBundledFrontend || uri == null || uri.scheme != "file") return false
        val path = uri.path ?: return false
        val root = frontendRoot ?: return false
        return runCatching {
            java.io.File(path).canonicalFile.toPath().startsWith(root)
        }
            .getOrDefault(false)
    }

    return WebView(context).apply {
        layoutParams =
            ViewGroup.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                ViewGroup.LayoutParams.MATCH_PARENT,
            )

        settings.apply {
            javaScriptEnabled = true
            domStorageEnabled = true

            allowFileAccess = isBundledFrontend
            allowContentAccess = isBundledFrontend

            setSupportZoom(true)
            builtInZoomControls = false
            displayZoomControls = false

            useWideViewPort = true
            loadWithOverviewMode = true
            mediaPlaybackRequiresUserGesture = false

            cacheMode = WebSettings.LOAD_DEFAULT

            mixedContentMode =
                if (allowMixedContent) {
                    WebSettings.MIXED_CONTENT_ALWAYS_ALLOW
                } else {
                    WebSettings.MIXED_CONTENT_NEVER_ALLOW
                }
        }

        webViewClient =
            object : WebViewClient() {
                override fun shouldOverrideUrlLoading(
                    view: WebView?,
                    request: WebResourceRequest?,
                ): Boolean {
                    val uri = request?.url
                    val scheme = uri?.scheme
                    val isHttpScheme = scheme == "http" || scheme == "https"
                    val isAllowedFile = isAllowedFileUrl(uri)

                    if (scheme != null && !isHttpScheme && !isAllowedFile) {
                        if (scheme == "file" || scheme == "content") return true
                        try {
                            val intent = Intent(Intent.ACTION_VIEW, uri)
                            intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                            context.startActivity(intent)
                            return true
                        } catch (_: Exception) {
                            return true
                        }
                    }

                    return false
                }
            }

        webChromeClient =
            object : WebChromeClient() {
                override fun onConsoleMessage(consoleMessage: ConsoleMessage?): Boolean = true

                override fun onShowFileChooser(
                    webView: WebView?,
                    filePathCallback: ValueCallback<Array<Uri>>?,
                    fileChooserParams: FileChooserParams?,
                ): Boolean {
                    if (activity == null) {
                        filePathCallback?.onReceiveValue(null)
                        return true
                    }
                    val mimeTypes = fileChooserParams?.acceptTypes ?: arrayOf("*/*")
                    activity.launchFilePicker(filePathCallback, mimeTypes)
                    return true
                }
            }

        loadUrl(initialUrl)
    }
}

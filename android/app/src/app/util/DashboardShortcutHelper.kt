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

package com.github.yumeyucca.yumebox.app.util

import android.content.Context
import android.graphics.BitmapFactory
import android.net.Uri
import androidx.core.content.pm.ShortcutInfoCompat
import androidx.core.content.pm.ShortcutManagerCompat
import androidx.core.graphics.drawable.IconCompat
import com.github.yumeyucca.yumebox.R
import com.github.yumeyucca.yumebox.WebViewActivity
import com.github.yumeyucca.yumebox.core.model.RemoteBackend
import com.github.yumeyucca.yumebox.core.model.RemoteProtocol
import com.github.yumeyucca.yumebox.data.model.SubStorePanel
import com.github.yumeyucca.yumebox.data.store.RemoteControllerStore
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import timber.log.Timber

object DashboardShortcutHelper {
    /** Largest edge kept for a shortcut icon; launchers never draw it any bigger. */
    private const val MAX_ICON_EDGE_PX = 192

    /**
     * Older releases put the controller secret in the shortcut URL. Rewrite those pinned shortcuts to the current
     * base-URL + backend-id form so an upgrade removes the secret from the launcher database; shortcuts whose backend
     * no longer exists keep the panel but lose the auto-setup values.
     */
    fun migrateLegacyPanelShortcuts(context: Context, remoteControllerStore: RemoteControllerStore) {
        val pinned = runCatching {
            ShortcutManagerCompat.getShortcuts(context, ShortcutManagerCompat.FLAG_MATCH_PINNED)
        }
            .getOrElse {
                return
            }
        val updates = pinned.mapNotNull { info -> runCatching { migratedShortcut(context, info, remoteControllerStore) }.getOrNull() }
        if (updates.isEmpty()) return
        runCatching { ShortcutManagerCompat.updateShortcuts(context, updates) }
            .onFailure { Timber.w(it, "Could not migrate pinned panel shortcuts") }
    }

    private fun migratedShortcut(
        context: Context,
        info: ShortcutInfoCompat,
        remoteControllerStore: RemoteControllerStore,
    ): ShortcutInfoCompat? {
        val intent = info.intent
        if (intent.component?.packageName != context.packageName) return null
        if (intent.component?.className != WebViewActivity::class.java.name) return null
        val url = WebViewActivity.initialUrlOf(intent) ?: return null
        if (!url.contains("secret=")) return null
        val base = url.substringBefore("#/setup").substringBefore('?').trimEnd('/')
        if (!base.isBuiltInPanelBase()) return null
        return ShortcutInfoCompat.Builder(info)
            .setIntent(WebViewActivity.intent(context, base, legacyBackendOf(url, remoteControllerStore)?.id))
            .build()
    }

    private fun legacyBackendOf(url: String, remoteControllerStore: RemoteControllerStore): RemoteBackend? {
        val parameters = Uri.parse(url)
        val host = parameters.panelParameter("hostname") ?: return null
        val port = parameters.panelParameter("port")?.toIntOrNull() ?: return null
        val protocol =
            when {
                parameters.panelParameter("http") == "true" -> RemoteProtocol.HTTP
                parameters.panelParameter("https") == "true" -> RemoteProtocol.HTTPS
                else -> return null
            }
        val secret = parameters.panelParameter("secret")
        return remoteControllerStore.backends.value.firstOrNull {
            it.host == host && it.port == port && it.protocol == protocol && (secret == null || it.secret == secret)
        }
    }

    private fun Uri.panelParameter(name: String): String? =
        getQueryParameter(name)
            ?: fragment
                ?.substringAfter('?', "")
                ?.takeIf { it.isNotEmpty() }
                ?.let { Uri.parse("?$it").getQueryParameter(name) }

    private fun String.isBuiltInPanelBase(): Boolean =
        SubStorePanel.entries.any { panel ->
            panel.url(RemoteProtocol.HTTP) == this || panel.url(RemoteProtocol.HTTPS) == this
        }

    suspend fun createPanelShortcut(
        context: Context,
        url: String,
        label: String,
        iconUri: Uri? = null,
        remoteBackendId: String? = null,
    ) {
        if (url.isBlank()) return
        val icon =
            withContext(Dispatchers.IO) { iconUri?.let { loadIconFromUri(context, it) } ?: fetchFavicon(context, url) }
        val shortcut =
            ShortcutInfoCompat.Builder(context, "panel_" + (url + remoteBackendId.orEmpty()).hashCode())
                .setShortLabel(label.ifBlank { "Dashboard" })
                .setLongLabel(label.ifBlank { "Dashboard" })
                .setIcon(icon)
                .setIntent(WebViewActivity.intent(context, url, remoteBackendId))
                .build()
        withContext(Dispatchers.Main) {
            if (ShortcutManagerCompat.isRequestPinShortcutSupported(context)) {
                ShortcutManagerCompat.requestPinShortcut(context, shortcut, null)
            }
        }
    }

    private fun loadIconFromUri(context: Context, uri: Uri): IconCompat? {
        return runCatching {
            val resolver = context.contentResolver
            val bounds = BitmapFactory.Options().apply { inJustDecodeBounds = true }
            resolver.openInputStream(uri)?.use { BitmapFactory.decodeStream(it, null, bounds) }
            if (bounds.outWidth <= 0 || bounds.outHeight <= 0) {
                null
            } else {
                val options =
                    BitmapFactory.Options().apply { inSampleSize = iconSampleSize(bounds.outWidth, bounds.outHeight) }
                resolver.openInputStream(uri)?.use { input ->
                    BitmapFactory.decodeStream(input, null, options)?.let(IconCompat::createWithBitmap)
                }
            }
        }
            .getOrNull()
    }

    private fun iconSampleSize(width: Int, height: Int): Int {
        var sampleSize = 1
        while (width / (sampleSize * 2) >= MAX_ICON_EDGE_PX && height / (sampleSize * 2) >= MAX_ICON_EDGE_PX) {
            sampleSize *= 2
        }
        return sampleSize
    }

    private fun fetchFavicon(context: Context, url: String): IconCompat {
        return runCatching {
            val u = java.net.URL(url)
            val faviconUrl = java.net.URL("${u.protocol}://${u.host}/favicon.ico")
            val conn =
                (faviconUrl.openConnection() as java.net.HttpURLConnection).apply {
                    connectTimeout = 5000
                    readTimeout = 5000
                    instanceFollowRedirects = true
                }
            try {
                conn.inputStream.use { input ->
                    val bytes = input.readBytes()
                    val bmp = BitmapFactory.decodeByteArray(bytes, 0, bytes.size) ?: return@runCatching null
                    IconCompat.createWithBitmap(bmp)
                }
            } finally {
                conn.disconnect()
            }
        }
            .getOrNull() ?: IconCompat.createWithResource(context, R.mipmap.ic_launcher)
    }
}

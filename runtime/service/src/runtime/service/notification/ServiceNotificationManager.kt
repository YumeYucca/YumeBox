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

package com.github.yumeyucca.yumebox.runtime.service.notification

import android.app.Notification
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Intent
import android.graphics.Color
import android.net.Uri
import android.os.SystemClock
import android.text.SpannableString
import android.text.Spanned
import android.text.style.ForegroundColorSpan
import androidx.core.app.NotificationChannelCompat
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.util.PollingTimerSpecs
import com.github.yumeyucca.yumebox.core.util.PollingTimers
import com.github.yumeyucca.yumebox.data.model.NotificationDisplaySettings
import com.github.yumeyucca.yumebox.data.store.AppSettingsStore
import com.github.yumeyucca.yumebox.domain.model.resolvePrimaryNode
import com.github.yumeyucca.yumebox.domain.model.toInfo
import com.github.yumeyucca.yumebox.runtime.api.RuntimeComponents
import com.github.yumeyucca.yumebox.runtime.api.CoreApi
import com.github.yumeyucca.yumebox.runtime.api.RuntimeRoute
import com.github.yumeyucca.yumebox.runtime.service.R
import com.github.yumeyucca.yumebox.runtime.service.RuntimeCoordinator
import com.github.yumeyucca.yumebox.runtime.service.config.ServiceStore
import com.github.yumeyucca.yumebox.runtime.service.profile.ImportedDao
import com.github.yumeyucca.yumebox.runtime.service.core.CoreProcess
import com.github.yumeyucca.yumebox.runtime.service.profile.Imported
import com.github.yumeyucca.yumebox.runtime.service.shizuku.ShizukuManager
import com.github.yumeyucca.yumebox.runtime.service.util.ServiceLogoIcons
import com.tencent.mmkv.MMKV
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

class ServiceNotificationManager(
    private val service: Service,
    private val config: Config,
    private val serviceStore: ServiceStore,
    private val appSettings: AppSettingsStore,
    private val importedDao: ImportedDao,
    private val coordinator: RuntimeCoordinator,
    private val components: RuntimeComponents,
    private val shizukuManager: ShizukuManager,
    private val pollingTimers: PollingTimers,
) {
    data class Config(
        val notificationId: Int,
        val channelId: String,
        val channelName: String,
    )

    private val notificationManager by lazy { NotificationManagerCompat.from(service) }
    @Volatile private var released = false

    private var currentNode: String? = null
    private var currentNodeUpdatedAt = 0L

    private var islandShown = false
    private var bypassAcquired = false
    private var lastFrame: NoticeFrame? = null
    private val notificationTime = System.currentTimeMillis()

    fun createChannel() {
        legacyChannelIds.forEach(notificationManager::deleteNotificationChannel)
        notificationManager.createNotificationChannel(
            NotificationChannelCompat.Builder(
                    config.channelId,
                    NotificationManagerCompat.IMPORTANCE_LOW,
                )
                .setName(config.channelName)
                .build()
        )
    }

    fun createInitialNotification(): Notification =
        buildNotification(
            presentation =
                NotificationPresentationFactory.createStatus(
                    profileName = service.applicationInfo.loadLabel(service.packageManager).toString(),
                    status = YumeTxt.Service.Notification.Running,
                ),
            promoteLiveUpdate = false,
        )

    fun startTrafficUpdate(scope: CoroutineScope): Job =
        scope.launch(Dispatchers.IO) {
            try {
                pollingTimers.ticks(PollingTimerSpecs.ServiceTrafficNotification).collect {
                    refreshRunningNotification()
                }
            } finally {
                withContext(NonCancellable) { releaseBypass() }
            }
        }

    /**
     * Stop updating and clear the notification. After this the traffic updater never notifies again. The caller cancels
     * the traffic job; that job releases the XMSF bypass.
     */
    fun release() {
        released = true
        islandShown = false
        lastFrame = null
        try {
            notificationManager.cancel(config.notificationId)
        } catch (_: Throwable) {}
    }

    private sealed interface NoticeFrame {
        data class Plain(
            val presentation: NotificationPresentation,
            val promoteLiveUpdate: Boolean,
        ) : NoticeFrame

        data class Island(val running: NotificationPresentation.Running) : NoticeFrame
    }

    private suspend fun loadFrame(): NoticeFrame {
        val profile = resolveProfile()
        val profileName = profile?.name?.takeIf { it.isNotBlank() } ?: YumeTxt.Service.Notification.UnknownProfile
        if (!shouldShowTrafficNotification()) {
            return NoticeFrame.Plain(
                NotificationPresentationFactory.createStatus(
                    profileName = profileName,
                    status = YumeTxt.Service.Notification.Running,
                ),
                promoteLiveUpdate = appSettings.liveUpdatesEnabled.value,
            )
        }
        val running = loadRunning(profile, profileName)
        return if (isIslandEnabled()) {
            NoticeFrame.Island(running)
        } else {
            NoticeFrame.Plain(
                running,
                promoteLiveUpdate = appSettings.liveUpdatesEnabled.value,
            )
        }
    }

    private suspend fun loadRunning(
        profile: Imported?,
        profileName: String,
    ): NotificationPresentation.Running {
        val core = CoreProcess.controller(service)
        val now = runCatching {
            core.queryTrafficNow()
        }
            .onFailure { error -> if (error is CancellationException) throw error }
            .getOrDefault(0L)
        val total = runCatching {
            core.queryTrafficTotal()
        }
            .onFailure { error -> if (error is CancellationException) throw error }
            .getOrDefault(0L)
        val displaySettings =
            NotificationDisplaySettings(
                firstLine = appSettings.notificationFirstLine.value,
                secondLine = appSettings.notificationSecondLine.value,
                firstLineText = appSettings.notificationFirstLineText.value,
                secondLineText = appSettings.notificationSecondLineText.value,
            )
        return NotificationPresentationFactory.createRunning(
            profileName = profileName,
            profile = profile,
            currentNode = resolveCurrentNode(core),
            trafficNow = now,
            trafficTotal = total,
            displaySettings = displaySettings,
        )
    }

    private suspend fun refreshRunningNotification() {
        if (released) return
        val frame = loadFrame()
        if (released) return
        when (frame) {
            is NoticeFrame.Island -> postIsland(frame)
            is NoticeFrame.Plain -> postPlain(frame)
        }
    }

    private suspend fun postIsland(frame: NoticeFrame.Island) {
        val held = acquireBypass()
        if (released) return
        val promote = held && !islandShown
        if (!promote && frame == lastFrame) return
        deliver(islandNotification(frame.running, promote))
        if (promote) delay(ISLAND_SETTLE_DELAY_MS)
        if (released) return
        if (held) islandShown = true
        lastFrame = frame
    }

    private suspend fun postPlain(frame: NoticeFrame.Plain) {
        if (releaseBypass()) islandShown = false
        if (frame == lastFrame) return
        deliver(buildNotification(frame.presentation, frame.promoteLiveUpdate))
        lastFrame = frame
    }

    private suspend fun acquireBypass(): Boolean {
        if (bypassAcquired) return true
        if (!shizukuManager.acquireXmsfBypass(service)) return false
        bypassAcquired = true
        return true
    }

    private suspend fun releaseBypass(): Boolean {
        if (!bypassAcquired) return true
        if (!shizukuManager.releaseXmsfBypass(service)) return false
        bypassAcquired = false
        return true
    }

    private fun islandNotification(
        running: NotificationPresentation.Running,
        promote: Boolean,
    ): Notification {
        val notification = buildNotification(running, promoteLiveUpdate = false)
        HyperOsIsland.applyExtras(service, notification, running, smallIconRes(), promote)
        return notification
    }

    private fun deliver(notification: Notification) {
        if (!released) {
            service.startForeground(config.notificationId, notification)
        }
    }

    private fun buildNotification(
        presentation: NotificationPresentation,
        promoteLiveUpdate: Boolean,
    ): Notification {
        val contentIntent =
            PendingIntent.getActivity(
                service,
                0,
                Intent().apply {
                    component = components.mainActivity
                    addFlags(
                        Intent.FLAG_ACTIVITY_NEW_TASK or
                            Intent.FLAG_ACTIVITY_CLEAR_TOP or
                            Intent.FLAG_ACTIVITY_SINGLE_TOP
                    )
                },
                PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
            )
        val selectNodeIntent =
            PendingIntent.getActivity(
                service,
                1,
                Intent().apply {
                    component = components.mainActivity
                    data = Uri.parse(RuntimeComponents.PROXY_PAGE_DEEP_LINK)
                    addFlags(
                        Intent.FLAG_ACTIVITY_NEW_TASK or
                            Intent.FLAG_ACTIVITY_CLEAR_TOP or
                            Intent.FLAG_ACTIVITY_SINGLE_TOP
                    )
                },
                PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
            )

        val builder =
            NotificationCompat.Builder(service, config.channelId)
                .setContentTitle(presentation.title)
                .setContentText(presentation.content)
                .setStyle(NotificationCompat.BigTextStyle().bigText(presentation.expandedText))
                .setSmallIcon(smallIconRes())
                .setColor(Color.WHITE)
                .setContentIntent(contentIntent)
                .setOngoing(true)
                .setOnlyAlertOnce(true)
                .setWhen(notificationTime)
                .setCategory(Notification.CATEGORY_SERVICE)
                .setForegroundServiceBehavior(NotificationCompat.FOREGROUND_SERVICE_IMMEDIATE)
                .setPriority(NotificationCompat.PRIORITY_LOW)

        val liveUpdate =
            promoteLiveUpdate &&
                NativeLiveNotification.apply(
                    builder = builder,
                    manager = service.getSystemService(NotificationManager::class.java),
                    criticalText = presentation.criticalText,
                )
        if (liveUpdate) {
            builder.addAction(
                0,
                whiteActionLabel(YumeTxt.Service.Notification.SelectNode),
                selectNodeIntent,
            )
        }
        builder.setShowWhen(!liveUpdate)
        return builder.build()
    }

    private fun smallIconRes(): Int = runCatching { ServiceLogoIcons.resId() }.getOrDefault(R.drawable.ic_logo_service)

    private fun whiteActionLabel(text: String): CharSequence =
        SpannableString(text).apply {
            setSpan(
                ForegroundColorSpan(Color.WHITE),
                0,
                length,
                Spanned.SPAN_EXCLUSIVE_EXCLUSIVE,
            )
        }

    private fun resolveProfile(): Imported? = serviceStore.activeProfile?.let { importedDao.queryByUUID(it) }

    private suspend fun resolveCurrentNode(core: CoreApi): String? {
        val now = SystemClock.elapsedRealtime()
        if (now - currentNodeUpdatedAt < CURRENT_NODE_REFRESH_MS) {
            return currentNode
        }
        currentNodeUpdatedAt = now
        runCatching { core.queryAllProxyGroups() }
            .onFailure { error -> if (error is CancellationException) throw error }
            .onSuccess { groups -> currentNode = groups.map { it.toInfo() }.resolvePrimaryNode()?.name }
        return currentNode
    }

    private fun shouldShowTrafficNotification(): Boolean = appSettings.showTrafficNotification.value

    private fun isIslandEnabled(): Boolean =
        coordinator.routeNow() != RuntimeRoute.Remote &&
            appSettings.superIslandEnabled.value &&
            HyperOsIsland.isSupported()

    companion object {
        /**
         * Kept past the first island `startForeground()`. HyperOS decides whether to keep the island while that
         * notification is delivered, and the XMSF bypass is already held.
         */
        private const val ISLAND_SETTLE_DELAY_MS = 100L

        private val legacyChannelIds = listOf("clash_vpn_service", "clash_http_service")

        private const val CURRENT_NODE_REFRESH_MS = 2500L

        val vpnConfig =
            Config(
                notificationId = 1001,
                channelId = "yumebox_vpn_service",
                channelName = "YumeBox VPN Service",
            )

        val rootConfig =
            Config(
                notificationId = 1002,
                channelId = "yumebox_root_service",
                channelName = "YumeBox Root Service",
            )
    }
}

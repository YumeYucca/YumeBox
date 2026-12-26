/*
 * This file is part of YumeBox.
 *
 * YumeBox is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License.
 */

package com.github.yumeyucca.yumebox.runtime.service

import android.app.Service
import android.content.Context
import android.content.Intent
import android.os.IBinder
import androidx.core.app.ServiceCompat
import com.github.yumeyucca.yumebox.runtime.api.RuntimeOwner
import com.github.yumeyucca.yumebox.runtime.api.RuntimeRoute
import com.github.yumeyucca.yumebox.runtime.api.appContextOrSelf
import com.github.yumeyucca.yumebox.runtime.service.notification.ServiceNotificationManager
import com.github.yumeyucca.yumebox.runtime.service.util.cancelAndJoinBlocking
import kotlinx.coroutines.CoroutineExceptionHandler
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import com.github.yumeyucca.yumebox.data.store.AppSettingsStore
import com.github.yumeyucca.yumebox.runtime.api.RuntimeComponents
import com.github.yumeyucca.yumebox.runtime.service.config.ServiceStore
import com.github.yumeyucca.yumebox.runtime.service.profile.ImportedDao
import com.github.yumeyucca.yumebox.core.util.PollingTimers
import com.github.yumeyucca.yumebox.runtime.service.shizuku.ShizukuManager
import org.koin.core.component.KoinComponent
import org.koin.core.component.get
import timber.log.Timber

/**
 * Foreground notification host for the detached root Tun daemon. The core itself remains a root-owned process so it can
 * survive an app process restart; this service only owns Android's user-visible lifecycle and traffic notification.
 */
class RootForegroundService :
    Service(),
    KoinComponent,
    CoroutineScope by CoroutineScope(
        Dispatchers.Default +
            CoroutineExceptionHandler { _, error ->
                Timber.e(error, "Uncaught failure in RootForegroundService scope")
            }
    ) {
    private val coordinator by lazy { get<RuntimeCoordinator>() }
    private val notificationManager by lazy {
        ServiceNotificationManager(
            this,
            ServiceNotificationManager.rootConfig,
            get<ServiceStore>(),
            get<AppSettingsStore>(),
            get<ImportedDao>(),
            coordinator,
            get<RuntimeComponents>(),
            get<ShizukuManager>(),
            get<PollingTimers>(),
        )
    }
    private var notificationJob: Job? = null
    private var ownerJob: Job? = null

    override fun onCreate() {
        super.onCreate()
        notificationManager.createChannel()
        startForeground(
            ServiceNotificationManager.rootConfig.notificationId,
            notificationManager.createInitialNotification(),
        )
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        ownerJob?.cancel()
        if (coordinator.routeNow() == RuntimeRoute.Remote) {
            stopSelf(startId)
            return START_NOT_STICKY
        }
        // A failed or cancelled launch can finish before Android even creates this service.
        // Only stop after promotion, and never let an old command stop a newer start.
        ownerJob = launch {
            coordinator.state.first { it.owner != RuntimeOwner.RootDaemon || !it.phase.isActiveOrStopping }
            stopSelf(startId)
        }
        if (notificationJob?.isActive != true) {
            notificationJob = notificationManager.startTrafficUpdate(this)
        }
        return START_NOT_STICKY
    }

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onDestroy() {
        notificationJob?.cancel()
        notificationJob = null
        notificationManager.release()
        ServiceCompat.stopForeground(this, ServiceCompat.STOP_FOREGROUND_REMOVE)
        super.onDestroy()
        cancelAndJoinBlocking()
        cancel()
    }

    companion object {
        fun start(context: Context) {
            val appContext = context.appContextOrSelf
            appContext.startForegroundService(Intent(appContext, RootForegroundService::class.java))
        }
    }
}

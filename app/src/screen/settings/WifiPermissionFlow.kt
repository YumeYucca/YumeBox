/*
 * This file is part of YumeBox.
 *
 * YumeBox is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License.
 */

package com.github.yumeyucca.yumebox.screen.settings

import android.Manifest
import android.app.Activity
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.location.LocationManager
import android.net.Uri
import android.provider.Settings
import android.widget.Toast
import androidx.activity.compose.ManagedActivityResultLauncher
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.ActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Stable
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.core.content.ContextCompat
import androidx.core.location.LocationManagerCompat
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.util.toast

/** The Wi-Fi automation action that is waiting for location access. */
internal enum class WifiPermissionAction {
    Enable,
    Scan,
}

/**
 * The whole permission choreography of the Wi-Fi automation section: which action is waiting and the one ladder that
 * turns a permission outcome into either "run the action" or "say what is still missing".
 *
 * There is no in-app explanation step. The system sheet is the only prompt, so a tap on the switch or on "add Wi-Fi"
 * costs exactly one grant screen; every outcome that cannot run the action reports itself with a toast and drops the
 * wait instead of opening a dialog the user has to dismiss first.
 */
@Stable
internal class WifiPermissionFlow(
    private val context: Context,
    private val locationRequested: () -> Boolean,
    private val onEnable: () -> Unit,
    private val onScan: () -> Unit,
    private val onPermissionAsked: () -> Unit,
) {
    private val activity = context as? Activity

    private var pendingAction: WifiPermissionAction? = null

    private lateinit var permissionLauncher: ManagedActivityResultLauncher<Array<String>, Map<String, Boolean>>

    private lateinit var appSettingsLauncher: ManagedActivityResultLauncher<Intent, ActivityResult>

    private lateinit var locationSettingsLauncher: ManagedActivityResultLauncher<Intent, ActivityResult>

    /**
     * Takes the launchers [rememberWifiPermissionFlow] created. They cannot be constructor arguments because each
     * result callback dispatches back into this holder, so they can only exist once it does. Re-attaching on
     * recomposition is a no-op: the launchers are remembered, so the same three instances are assigned again.
     */
    fun attachLaunchers(
        permissions: ManagedActivityResultLauncher<Array<String>, Map<String, Boolean>>,
        appSettings: ManagedActivityResultLauncher<Intent, ActivityResult>,
        locationSettings: ManagedActivityResultLauncher<Intent, ActivityResult>,
    ) {
        permissionLauncher = permissions
        appSettingsLauncher = appSettings
        locationSettingsLauncher = locationSettings
    }

    /**
     * Asks for whatever [action] is still missing. Location comes first because reading SSIDs needs it on every version
     * that ships runtime location permissions; after that the action either runs or the user is told why it cannot.
     */
    fun request(action: WifiPermissionAction) {
        pendingAction = action
        when {
            !systemLocationEnabled() -> launchLocationSettings()
            hasSsidPermission() -> completePendingAction()
            // Only a request the user has already seen can be refused for good, so the settings
            // detour is never the first thing a fresh tap does.
            locationRequested() && rationaleSuppressed() -> openAppSettings()
            else -> askPermissions()
        }
    }

    /** Back from the system location screen: the action can run only if both prerequisites hold. */
    fun onLocationSettingsResult() {
        if (pendingAction == null) return
        if (!systemLocationEnabled()) {
            pendingAction = null
            return
        }
        if (hasSsidPermission()) {
            completePendingAction()
        } else if (locationRequested() && rationaleSuppressed()) {
            openAppSettings()
        } else {
            askPermissions()
        }
    }

    /** The OS answered the grant request: a grant runs the action, anything else names what is still missing. */
    fun onPermissionsResult() {
        when {
            hasSsidPermission() -> completePendingAction()

            // A coarse-only grant still identifies the network nowhere; say so before the denial wording.
            hasCoarsePermission() -> blocked(YumeTxt.NetworkSettings.WifiAutomation.ApproximateMessage)

            rationaleSuppressed() -> {
                blocked(YumeTxt.NetworkSettings.WifiAutomation.SettingsMessage)
                openAppSettings()
            }

            else -> blocked(YumeTxt.NetworkSettings.WifiAutomation.DeniedMessage)
        }
    }

    /**
     * Back from the app-settings screen, where the permission can only have been granted by hand. A denial stays
     * silent: the user is already on the screen that explains it, and re-prompting from there would loop.
     */
    fun onAppSettingsResult() {
        if (pendingAction == null) return
        if (hasSsidPermission() && systemLocationEnabled()) {
            completePendingAction()
        } else {
            pendingAction = null
        }
    }

    private fun askPermissions() {
        onPermissionAsked()
        permissionLauncher.launch(requiredLocationPermissions())
    }

    /** Reports why the pending action cannot run and forgets it, so a later tap starts a fresh ladder. */
    private fun blocked(message: String) {
        pendingAction = null
        context.toast(message, Toast.LENGTH_LONG)
    }

    private fun launchLocationSettings() {
        locationSettingsLauncher.launch(Intent(Settings.ACTION_LOCATION_SOURCE_SETTINGS))
    }

    private fun openAppSettings() {
        appSettingsLauncher.launch(
            Intent(
                Settings.ACTION_APPLICATION_DETAILS_SETTINGS,
                Uri.fromParts("package", context.packageName, null),
            )
        )
    }

    private fun completePendingAction() {
        when (pendingAction) {
            WifiPermissionAction.Enable -> onEnable()
            WifiPermissionAction.Scan -> onScan()
            null -> Unit
        }
        pendingAction = null
    }

    private fun hasSsidPermission(): Boolean = hasPermission(context, Manifest.permission.ACCESS_FINE_LOCATION)

    private fun hasCoarsePermission(): Boolean =
        hasPermission(context, Manifest.permission.ACCESS_COARSE_LOCATION)

    private fun systemLocationEnabled(): Boolean =
        LocationManagerCompat.isLocationEnabled(context.getSystemService(LocationManager::class.java))

    /** True once the OS stopped explaining the request, i.e. the user denied it for good. */
    private fun rationaleSuppressed(): Boolean =
        activity?.shouldShowRequestPermissionRationale(requiredLocationPermissions().last()) == false
}

/**
 * Remembers the section's permission flow. The callbacks are read through [rememberUpdatedState] so a lambda that
 * captures composition values cannot go stale behind [remember], and a new lambda instance on recomposition cannot
 * reset a pending action.
 */
@Composable
internal fun rememberWifiPermissionFlow(
    context: Context,
    locationRequested: () -> Boolean,
    onEnable: () -> Unit,
    onScan: () -> Unit,
    onPermissionAsked: () -> Unit,
): WifiPermissionFlow {
    val locationRequestedState = rememberUpdatedState(locationRequested)
    val onEnableState = rememberUpdatedState(onEnable)
    val onScanState = rememberUpdatedState(onScan)
    val onPermissionAskedState = rememberUpdatedState(onPermissionAsked)

    val flow =
        remember(context) {
            WifiPermissionFlow(
                context = context,
                locationRequested = { locationRequestedState.value() },
                onEnable = { onEnableState.value() },
                onScan = { onScanState.value() },
                onPermissionAsked = { onPermissionAskedState.value() },
            )
        }
    val permissions =
        rememberLauncherForActivityResult(ActivityResultContracts.RequestMultiplePermissions()) {
            flow.onPermissionsResult()
        }
    val appSettings =
        rememberLauncherForActivityResult(ActivityResultContracts.StartActivityForResult()) {
            flow.onAppSettingsResult()
        }
    val locationSettings =
        rememberLauncherForActivityResult(ActivityResultContracts.StartActivityForResult()) {
            flow.onLocationSettingsResult()
        }

    flow.attachLaunchers(
        permissions = permissions,
        appSettings = appSettings,
        locationSettings = locationSettings,
    )
    return flow
}

private fun hasPermission(context: Context, permission: String): Boolean =
    ContextCompat.checkSelfPermission(context, permission) == PackageManager.PERMISSION_GRANTED

private fun requiredLocationPermissions(): Array<String> =
    arrayOf(Manifest.permission.ACCESS_COARSE_LOCATION, Manifest.permission.ACCESS_FINE_LOCATION)

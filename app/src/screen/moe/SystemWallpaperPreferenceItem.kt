package com.github.yumeyucca.yumebox.screen.moe

import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.platform.LocalContext
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import com.github.yumeyucca.yumebox.common.util.startActivitySafely
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.AppSettingsBehavior
import com.github.yumeyucca.yumebox.presentation.component.AppSettingsItem

@Composable
internal fun SystemWallpaperPreferenceItem(
    checked: Boolean,
    onCheckedChange: (Boolean) -> Unit,
) {
    val context = LocalContext.current
    val lifecycleOwner = LocalLifecycleOwner.current
    val currentOnCheckedChange by rememberUpdatedState(onCheckedChange)
    var waitingForAccess by rememberSaveable { mutableStateOf(false) }

    DisposableEffect(lifecycleOwner, waitingForAccess) {
        val observer = LifecycleEventObserver { _, event ->
            if (event == Lifecycle.Event.ON_RESUME && waitingForAccess && SystemWallpaperAccess.isGranted()) {
                waitingForAccess = false
                currentOnCheckedChange(true)
            }
        }
        lifecycleOwner.lifecycle.addObserver(observer)
        onDispose { lifecycleOwner.lifecycle.removeObserver(observer) }
    }

    AppSettingsItem(
        title = YumeTxt.AppSettings.Interface.SystemWallpaperTitle,
        behavior =
            AppSettingsBehavior.Toggle(
                checked = checked,
                onCheckedChange = { enabled ->
                    if (!enabled) {
                        onCheckedChange(false)
                    } else if (SystemWallpaperAccess.isGranted()) {
                        onCheckedChange(true)
                    } else {
                        waitingForAccess = context.startActivitySafely(SystemWallpaperAccess.settingsIntent(context))
                    }
                },
            ),
    )
}

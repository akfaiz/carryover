package com.akfaiz.carryover.ui.components

import android.Manifest
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import android.provider.Settings
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.platform.LocalContext
import androidx.core.content.ContextCompat
import androidx.lifecycle.compose.LifecycleResumeEffect
import com.akfaiz.carryover.core.Storage
import com.akfaiz.carryover.core.hasUsageAccess
import com.akfaiz.carryover.core.usageAccessIntent

/**
 * What the user allowed Carryover, rechecked whenever the app comes back to
 * the front (the grants happen in the system's settings), and how to ask for
 * each.
 */
class Permissions(
    val storage: Boolean,
    val usage: Boolean,
    val notifications: Boolean,
    val localNetwork: Boolean,
    val askStorage: () -> Unit,
    val askUsage: () -> Unit,
    val askNotifications: () -> Unit,
    val askLocalNetwork: () -> Unit,
) {
    companion object {
        /** Android 13+ sends notifications only once the user allowed them. */
        val notificationsAsked: Boolean get() = Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU

        /** Android 17+ reaches the local network only once the user allowed it. */
        val localNetworkAsked: Boolean get() = Build.VERSION.SDK_INT >= Build.VERSION_CODES.CINNAMON_BUN
    }
}

private fun notificationsAllowed(ctx: Context): Boolean =
    Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU ||
        ContextCompat.checkSelfPermission(ctx, Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED

private fun localNetworkAllowed(ctx: Context): Boolean =
    Build.VERSION.SDK_INT < Build.VERSION_CODES.CINNAMON_BUN ||
        ContextCompat.checkSelfPermission(ctx, Manifest.permission.ACCESS_LOCAL_NETWORK) == PackageManager.PERMISSION_GRANTED

/**
 * Runs an action that connects to the cloud, asking for the local network first
 * when it is needed and not yet allowed. The action runs whatever the answer: a
 * server on the internet works without it, and one at home says why it failed.
 */
@Composable
fun rememberLocalNetworkGate(): (needed: Boolean, action: () -> Unit) -> Unit {
    val ctx = LocalContext.current
    var pending by remember { mutableStateOf<(() -> Unit)?>(null) }
    val ask = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) {
        pending?.invoke()
        pending = null
    }
    return { needed, action ->
        if (needed && Build.VERSION.SDK_INT >= Build.VERSION_CODES.CINNAMON_BUN && !localNetworkAllowed(ctx)) {
            pending = action
            ask.launch(Manifest.permission.ACCESS_LOCAL_NETWORK)
        } else {
            action()
        }
    }
}

@Composable
fun rememberPermissions(): Permissions {
    val ctx = LocalContext.current
    var storage by remember { mutableStateOf(Storage.hasAccess(ctx)) }
    var usage by remember { mutableStateOf(hasUsageAccess(ctx)) }
    var notifications by remember { mutableStateOf(notificationsAllowed(ctx)) }
    var localNetwork by remember { mutableStateOf(localNetworkAllowed(ctx)) }
    LifecycleResumeEffect(Unit) {
        storage = Storage.hasAccess(ctx)
        usage = hasUsageAccess(ctx)
        notifications = notificationsAllowed(ctx)
        localNetwork = localNetworkAllowed(ctx)
        onPauseOrDispose {}
    }
    val legacyStorage = rememberLauncherForActivityResult(ActivityResultContracts.RequestMultiplePermissions()) {
        storage = Storage.hasAccess(ctx)
    }
    val notify = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
        notifications = granted
        // Asked before and turned down: Android doesn't ask again, its settings page can.
        if (!granted) ctx.startActivity(notificationSettingsIntent(ctx))
    }
    val network = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
        localNetwork = granted
        // As for notifications: once turned down, only the app's settings page can allow it.
        if (!granted) ctx.startActivity(appSettingsIntent(ctx))
    }
    return Permissions(
        storage = storage,
        usage = usage,
        notifications = notifications,
        localNetwork = localNetwork,
        askStorage = {
            if (Storage.usesAllFilesAccess) {
                ctx.startActivity(Storage.allFilesAccessIntent(ctx))
            } else {
                legacyStorage.launch(Storage.legacyPermissions)
            }
        },
        askUsage = { ctx.startActivity(usageAccessIntent(ctx)) },
        askNotifications = {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
                notify.launch(Manifest.permission.POST_NOTIFICATIONS)
            } else {
                ctx.startActivity(notificationSettingsIntent(ctx))
            }
        },
        askLocalNetwork = {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.CINNAMON_BUN) {
                network.launch(Manifest.permission.ACCESS_LOCAL_NETWORK)
            }
        },
    )
}

private fun notificationSettingsIntent(ctx: Context): Intent =
    Intent(Settings.ACTION_APP_NOTIFICATION_SETTINGS).putExtra(Settings.EXTRA_APP_PACKAGE, ctx.packageName)

private fun appSettingsIntent(ctx: Context): Intent =
    Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.fromParts("package", ctx.packageName, null))

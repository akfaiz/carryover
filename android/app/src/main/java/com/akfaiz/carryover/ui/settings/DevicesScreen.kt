package com.akfaiz.carryover.ui.settings

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.PhoneAndroid
import androidx.compose.material.icons.outlined.WarningAmber
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.akfaiz.carryover.R
import com.akfaiz.carryover.core.DeviceView
import com.akfaiz.carryover.ui.components.SectionHeader
import com.akfaiz.carryover.ui.components.SettingRow
import com.akfaiz.carryover.ui.components.relativeTime
import com.akfaiz.carryover.ui.kit.AppButton
import com.akfaiz.carryover.ui.kit.BtnKind
import com.akfaiz.carryover.ui.kit.Callout
import com.akfaiz.carryover.ui.kit.Hint
import com.akfaiz.carryover.ui.kit.LocalPageInsets
import com.akfaiz.carryover.ui.kit.PageTopBar
import com.akfaiz.carryover.ui.kit.Pill
import com.akfaiz.carryover.ui.kit.SectionCard
import com.akfaiz.carryover.ui.kit.Tone
import com.akfaiz.carryover.ui.kit.dpadStart
import com.akfaiz.carryover.ui.nav.Nav

/**
 * The devices page (the desktop's Devices): this device's name, and the other devices the library holds settings of,
 * to take back an earlier install's settings ("Take over settings", for a phone that was reinstalled) or forget a device that
 * is gone. Each asks first.
 */
@Composable
fun DevicesScreen(nav: Nav, vm: SettingsViewModel = viewModel()) {
    val state by vm.state.collectAsStateWithLifecycle()
    val devices by vm.devices.collectAsStateWithLifecycle()
    // Read each time the page opens: another device may have changed the library meanwhile.
    LaunchedEffect(Unit) { vm.loadDevices() }
    var naming by rememberSaveable { mutableStateOf(false) }
    var reuse by rememberSaveable { mutableStateOf<String?>(null) }
    var forget by rememberSaveable { mutableStateOf<String?>(null) }
    val others = devices.filterNot { it.isThis }
    Scaffold(
        contentWindowInsets = LocalPageInsets.current,
        topBar = { PageTopBar(stringResource(R.string.devices_title), nav::back) },
    ) { padding ->
        Column(
            Modifier.fillMaxSize().padding(padding).verticalScroll(rememberScrollState()),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            Column(Modifier.widthIn(max = 760.dp).fillMaxWidth().padding(horizontal = 16.dp).padding(bottom = 24.dp)) {
                SectionHeader(stringResource(R.string.section_device))
                Group {
                    SettingRow(
                        Icons.Outlined.PhoneAndroid,
                        stringResource(R.string.setting_device_name),
                        state.settings.deviceName,
                        onClick = { naming = true },
                    )
                }

                SectionHeader(stringResource(R.string.setting_devices))
                SectionCard(null) {
                    Hint(stringResource(R.string.devices_intro))
                    if (others.isEmpty()) Text(stringResource(R.string.devices_none))
                    others.forEach { d ->
                        key(d.id) { DeviceItem(d, onReuse = { reuse = d.id }, onForget = { forget = d.id }) }
                    }
                }
            }
        }
    }
    if (naming) {
        DeviceNameDialog(state.settings.deviceName, onDismiss = { naming = false }) {
            naming = false
            vm.setDeviceName(it)
        }
    }
    others.firstOrNull { it.id == reuse && it.canReuse }?.let { d ->
        val name = deviceName(d)
        ConfirmDeviceDialog(
            stringResource(R.string.dialog_reuse_device_title, name),
            stringResource(R.string.dialog_reuse_device_text, name),
            stringResource(R.string.action_take_over),
            danger = false,
            onConfirm = {
                reuse = null
                vm.reuseDevice(d, name)
            },
            onDismiss = { reuse = null },
        )
    }
    others.firstOrNull { it.id == forget }?.let { d ->
        ConfirmDeviceDialog(
            stringResource(R.string.dialog_forget_device_title, deviceName(d)),
            stringResource(R.string.dialog_forget_device_text),
            stringResource(R.string.action_forget),
            danger = true,
            // Set up there lately: it may still be in use, and would have to be set up again.
            warning = if (d.recent) stringResource(R.string.device_forget_recent, deviceName(d), relativeTime(d.lastSeen)) else null,
            onConfirm = {
                forget = null
                vm.forgetDevice(d)
            },
            onDismiss = { forget = null },
        )
    }
}

/** A device's name, or a stand-in when it has none. */
@Composable
private fun deviceName(d: DeviceView): String = d.name.ifEmpty { stringResource(R.string.device_unnamed) }

@Composable
private fun DeviceItem(d: DeviceView, onReuse: () -> Unit, onForget: () -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Text(deviceName(d), style = MaterialTheme.typography.titleSmall)
        if (d.sameName) Pill(stringResource(R.string.device_same_name), Tone.Info)
        Hint(stringResource(R.string.device_line, relativeTime(d.lastSeen), d.games, d.emulators))
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.End) {
            // Only a device on this platform can be this one: save folders differ elsewhere.
            if (d.canReuse) AppButton(onClick = onReuse, kind = BtnKind.Ghost) { Text(stringResource(R.string.action_take_over)) }
            AppButton(onClick = onForget, kind = BtnKind.Danger) { Text(stringResource(R.string.action_forget)) }
        }
    }
}

@Composable
private fun ConfirmDeviceDialog(
    title: String,
    text: String,
    action: String,
    danger: Boolean,
    onConfirm: () -> Unit,
    onDismiss: () -> Unit,
    warning: String? = null,
) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(title) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                if (warning != null) Callout(Tone.Warn, Icons.Outlined.WarningAmber, warning)
                Text(text)
            }
        },
        confirmButton = {
            AppButton(onClick = onConfirm, kind = if (danger) BtnKind.Danger else BtnKind.Primary) { Text(action) }
        },
        dismissButton = { AppButton(onClick = onDismiss, modifier = Modifier.dpadStart(), kind = BtnKind.Ghost) { Text(stringResource(R.string.action_cancel)) } },
    )
}

@Composable
private fun DeviceNameDialog(current: String, onDismiss: () -> Unit, onSave: (String) -> Unit) {
    var name by remember { mutableStateOf(current) }
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(stringResource(R.string.setting_device_name)) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                OutlinedTextField(
                    name,
                    { name = it },
                    singleLine = true,
                    supportingText = { Text(stringResource(R.string.setting_device_name_hint)) },
                    modifier = Modifier.fillMaxWidth(),
                )
            }
        },
        confirmButton = {
            AppButton(onClick = { onSave(name) }, enabled = name.isNotBlank() && name != current) {
                Text(stringResource(R.string.action_save))
            }
        },
        dismissButton = { AppButton(onClick = onDismiss, kind = BtnKind.Ghost) { Text(stringResource(R.string.action_cancel)) } },
    )
}

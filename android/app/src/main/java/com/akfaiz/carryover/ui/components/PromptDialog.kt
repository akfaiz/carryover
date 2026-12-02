package com.akfaiz.carryover.ui.components

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.akfaiz.carryover.R
import com.akfaiz.carryover.core.Answer
import com.akfaiz.carryover.core.Prompt
import com.akfaiz.carryover.core.PromptKind
import com.akfaiz.carryover.ui.kit.AppButton
import com.akfaiz.carryover.ui.kit.BtnKind
import com.akfaiz.carryover.ui.kit.dpadStart
import com.akfaiz.carryover.ui.state.NewerSide
import com.akfaiz.carryover.ui.state.deletesCloud
import com.akfaiz.carryover.ui.state.newerSide

/** A question from a play session (before or after playing); the session waits for the answer. */
@Composable
fun PromptDialog(p: Prompt, onAnswer: (String) -> Unit) {
    val noneHere = p.conflict?.let { deletesCloud(it.local, it.remote) } ?: false
    when (p.kind) {
        PromptKind.Conflict -> AlertDialog(
            onDismissRequest = {},
            title = { Text(stringResource(if (noneHere) R.string.prompt_conflict_none_title else R.string.prompt_conflict_title, p.gameName)) },
            text = {
                Column(Modifier.verticalScroll(rememberScrollState())) {
                    Text(
                        stringResource(
                            when {
                                noneHere -> R.string.conflict_none_here
                                p.beforePlay -> R.string.prompt_conflict_play
                                else -> R.string.prompt_conflict_keep
                            },
                        ),
                    )
                    p.conflict?.let {
                        val newer = newerSide(it.local, it.remote)
                        ConflictSide(R.string.conflict_this_device, it.local, newer == NewerSide.Local, Modifier.padding(top = 12.dp))
                        ConflictSide(R.string.conflict_cloud, it.remote, newer == NewerSide.Cloud, Modifier.padding(top = 8.dp))
                    }
                }
            },
            confirmButton = {
                Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(4.dp), horizontalAlignment = Alignment.End) {
                    KeepLocalButton(noneHere) { onAnswer(Answer.Local.wire) }
                    AppButton(onClick = { onAnswer(Answer.Cloud.wire) }) { Text(stringResource(R.string.action_keep_cloud)) }
                    // Skip leaves both sides as they are: before playing, the game starts with this device's saves.
                    AppButton(onClick = { onAnswer(Answer.Skip.wire) }, modifier = Modifier.dpadStart(), kind = BtnKind.Ghost) {
                        Text(stringResource(if (p.beforePlay) R.string.action_play_no_sync else R.string.action_decide_later))
                    }
                }
            },
        )
        PromptKind.Lock -> AlertDialog(
            onDismissRequest = {},
            title = {
                Text(
                    stringResource(
                        R.string.prompt_lock_title,
                        p.gameName,
                        p.lock?.deviceName?.ifEmpty { null } ?: stringResource(R.string.prompt_lock_another),
                    ),
                )
            },
            text = { Text(stringResource(R.string.prompt_lock_text)) },
            confirmButton = { AppButton(onClick = { onAnswer(Answer.Yes.wire) }) { Text(stringResource(R.string.action_play_anyway)) } },
            dismissButton = {
                AppButton(onClick = { onAnswer(Answer.No.wire) }, modifier = Modifier.dpadStart(), kind = BtnKind.Ghost) { Text(stringResource(R.string.action_dont_play)) }
            },
        )
        PromptKind.SyncError -> AlertDialog(
            onDismissRequest = {},
            title = { Text(stringResource(R.string.prompt_sync_error_title, p.gameName)) },
            text = {
                Column {
                    Text(coreText(p.error, p.errorMsg))
                    if (p.beforePlay) {
                        Spacer(Modifier.height(12.dp))
                        Text(stringResource(R.string.prompt_sync_error_play))
                    }
                }
            },
            confirmButton = {
                AppButton(onClick = { onAnswer(Answer.Yes.wire) }) {
                    Text(stringResource(if (p.beforePlay) R.string.action_play_anyway else R.string.action_ok))
                }
            },
            dismissButton = if (p.beforePlay) {
                {
                    AppButton(onClick = { onAnswer(Answer.No.wire) }, modifier = Modifier.dpadStart(), kind = BtnKind.Ghost) {
                        Text(stringResource(R.string.action_dont_play))
                    }
                }
            } else {
                null
            },
        )
        PromptKind.Emulator -> AlertDialog(
            onDismissRequest = { onAnswer(Answer.Cancel.wire) },
            title = { Text(stringResource(R.string.prompt_emulator_title, p.gameName)) },
            text = {
                Column {
                    for (c in p.choices) {
                        AppButton(onClick = { onAnswer(c.id) }, Modifier.fillMaxWidth(), BtnKind.Secondary) { Text(coreText(c.name, c.nameMsg)) }
                    }
                }
            },
            confirmButton = {},
            dismissButton = { AppButton(onClick = { onAnswer(Answer.Cancel.wire) }, kind = BtnKind.Ghost) { Text(stringResource(R.string.action_cancel)) } },
        )
        PromptKind.Unknown -> onAnswer(Answer.No.wire)
    }
}

/** Keeps this device's side of a conflict. With no saves here ([noneHere]) that deletes the cloud's, so it says that. */
@Composable
fun KeepLocalButton(noneHere: Boolean, onClick: () -> Unit) {
    AppButton(onClick = onClick, kind = if (noneHere) BtnKind.Danger else BtnKind.Primary) {
        Text(stringResource(if (noneHere) R.string.action_delete_cloud_saves else R.string.action_keep_local))
    }
}

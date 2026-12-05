package com.akfaiz.carryover.ui

import androidx.activity.compose.BackHandler
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.AnimatedContentTransitionScope
import androidx.compose.animation.ContentTransform
import androidx.compose.animation.ExperimentalSharedTransitionApi
import androidx.compose.animation.SharedTransitionLayout
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideOutHorizontally
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.WindowInsetsSides
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material.icons.filled.SportsEsports
import androidx.compose.material.icons.filled.VideoLibrary
import androidx.compose.material.icons.outlined.Settings
import androidx.compose.material.icons.outlined.SportsEsports
import androidx.compose.material.icons.outlined.VideoLibrary
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.NavigationRail
import androidx.compose.material3.NavigationRailItem
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.saveable.rememberSaveableStateHolder
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.akfaiz.carryover.R
import com.akfaiz.carryover.core.Resolution
import com.akfaiz.carryover.ui.art.FindArtScreen
import com.akfaiz.carryover.ui.backups.BackupsScreen
import com.akfaiz.carryover.ui.cloud.AddRemoteScreen
import com.akfaiz.carryover.ui.cloud.CloudScreen
import com.akfaiz.carryover.ui.components.ConflictSide
import com.akfaiz.carryover.ui.components.KeepLocalButton
import com.akfaiz.carryover.ui.components.PromptDialog
import com.akfaiz.carryover.ui.emulators.EmulatorScreen
import com.akfaiz.carryover.ui.emulators.EmulatorsScreen
import com.akfaiz.carryover.ui.emulators.FrontendsScreen
import com.akfaiz.carryover.ui.game.AddGameScreen
import com.akfaiz.carryover.ui.game.EditGameScreen
import com.akfaiz.carryover.ui.game.GameScreen
import com.akfaiz.carryover.ui.kit.AppButton
import com.akfaiz.carryover.ui.kit.BtnKind
import com.akfaiz.carryover.ui.kit.LocalPageInsets
import com.akfaiz.carryover.ui.kit.LocalPageScope
import com.akfaiz.carryover.ui.kit.LocalSharedTransition
import com.akfaiz.carryover.ui.kit.dpadStart
import com.akfaiz.carryover.ui.library.LibraryScreen
import com.akfaiz.carryover.ui.nav.Nav
import com.akfaiz.carryover.ui.nav.PageMove
import com.akfaiz.carryover.ui.nav.Place
import com.akfaiz.carryover.ui.nav.Screen
import com.akfaiz.carryover.ui.nav.pageMove
import com.akfaiz.carryover.ui.settings.DevicesScreen
import com.akfaiz.carryover.ui.settings.SettingsScreen
import com.akfaiz.carryover.ui.state.AppViewModel
import com.akfaiz.carryover.ui.state.NewerSide
import com.akfaiz.carryover.ui.state.UiState
import com.akfaiz.carryover.ui.state.deletesCloud
import com.akfaiz.carryover.ui.state.newerSide
import com.akfaiz.carryover.ui.trash.TrashScreen

private data class Tab(val screen: Screen, val label: Int, val icon: ImageVector, val selectedIcon: ImageVector)

private val tabs = listOf(
    Tab(Screen.Library, R.string.nav_library, Icons.Outlined.VideoLibrary, Icons.Filled.VideoLibrary),
    Tab(Screen.Emulators, R.string.nav_emulators, Icons.Outlined.SportsEsports, Icons.Filled.SportsEsports),
    Tab(Screen.Settings, R.string.nav_settings, Icons.Outlined.Settings, Icons.Filled.Settings),
)

@Composable
fun CarryoverApp(vm: AppViewModel) {
    val state by vm.state.collectAsStateWithLifecycle()
    val snackbar = remember { SnackbarHostState() }
    val nav = rememberSaveable(saver = Nav.Saver) { Nav() }

    LaunchedEffect(Unit) {
        vm.messages.collect { snackbar.showSnackbar(it) }
    }
    state.initError?.let { err ->
        Surface(Modifier.fillMaxSize()) {
            Column(Modifier.safeDrawingPadding().padding(24.dp)) {
                Text(stringResource(R.string.init_failed_title), style = MaterialTheme.typography.headlineSmall)
                Text(err, Modifier.padding(top = 12.dp))
            }
        }
        return
    }
    BackHandler(enabled = nav.canGoBack) { nav.back() }

    Surface(Modifier.fillMaxSize(), color = MaterialTheme.colorScheme.background) {
        BoxWithConstraints(Modifier.fillMaxSize()) {
            // Landscape handhelds and tablets: a rail on the side keeps the height for the games.
            val rail = maxWidth >= 600.dp && maxWidth > maxHeight
            val onTab = nav.stack.isEmpty()
            val insets = when {
                !onTab -> WindowInsets.safeDrawing
                rail -> WindowInsets.safeDrawing.only(WindowInsetsSides.Top + WindowInsetsSides.End + WindowInsetsSides.Bottom)
                else -> WindowInsets.safeDrawing.only(WindowInsetsSides.Top + WindowInsetsSides.Horizontal)
            }
            Row(Modifier.fillMaxSize()) {
                if (rail && onTab) {
                    NavigationRail(containerColor = MaterialTheme.colorScheme.surfaceContainer) {
                        Spacer(Modifier.weight(1f))
                        for (t in tabs) {
                            NavigationRailItem(
                                selected = nav.tab == t.screen,
                                onClick = { nav.go(t.screen) },
                                icon = { Icon(if (nav.tab == t.screen) t.selectedIcon else t.icon, null) },
                                label = { Text(stringResource(t.label)) },
                                modifier = Modifier.padding(vertical = 4.dp),
                            )
                        }
                        Spacer(Modifier.weight(1f))
                    }
                }
                Column(Modifier.weight(1f)) {
                    Box(Modifier.weight(1f).fillMaxWidth()) {
                        CompositionLocalProvider(LocalPageInsets provides insets) {
                            Pages(state, vm, nav)
                        }
                    }
                    if (!rail && onTab) {
                        NavigationBar(containerColor = MaterialTheme.colorScheme.surfaceContainer) {
                            for (t in tabs) {
                                NavigationBarItem(
                                    selected = nav.tab == t.screen,
                                    onClick = { nav.go(t.screen) },
                                    icon = { Icon(if (nav.tab == t.screen) t.selectedIcon else t.icon, null) },
                                    label = { Text(stringResource(t.label)) },
                                )
                            }
                        }
                    }
                }
            }
            SnackbarHost(
                snackbar,
                Modifier.align(Alignment.BottomCenter).safeDrawingPadding().padding(bottom = if (onTab && !rail) 80.dp else 16.dp),
            )
        }
    }

    state.prompts.firstOrNull()?.let { p -> PromptDialog(p) { vm.answer(p, it) } }

    state.conflict?.let { c ->
        val noneHere = deletesCloud(c.plan.local, c.plan.remote)
        AlertDialog(
            onDismissRequest = { vm.resolveConflict(null) },
            title = { Text(stringResource(if (noneHere) R.string.prompt_conflict_none_title else R.string.prompt_conflict_title, c.name)) },
            text = {
                Column(Modifier.verticalScroll(rememberScrollState())) {
                    Text(stringResource(if (noneHere) R.string.conflict_none_here else R.string.prompt_conflict_keep))
                    val newer = newerSide(c.plan.local, c.plan.remote)
                    ConflictSide(R.string.conflict_this_device, c.plan.local, newer == NewerSide.Local, Modifier.padding(top = 12.dp))
                    ConflictSide(R.string.conflict_cloud, c.plan.remote, newer == NewerSide.Cloud, Modifier.padding(top = 8.dp))
                }
            },
            // One column in the confirm slot: split over the two slots, the dialog spaces the buttons apart and
            // can cut the last one off.
            confirmButton = {
                Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(4.dp), horizontalAlignment = Alignment.End) {
                    KeepLocalButton(noneHere) { vm.resolveConflict(Resolution.Local) }
                    AppButton(onClick = { vm.resolveConflict(Resolution.Cloud) }) { Text(stringResource(R.string.action_keep_cloud)) }
                    AppButton(onClick = { vm.resolveConflict(null) }, modifier = Modifier.dpadStart(), kind = BtnKind.Ghost) {
                        Text(stringResource(R.string.action_decide_later))
                    }
                }
            },
        )
    }
}

/**
 * The page where the user is. One gives way to another by the way they went, a
 * game's cover flying between the pages that both show it. A page keeps what it
 * saves (its scroll, a search) for as long as it can be returned to, so Back
 * finds it as it was left, with the cover to fly back to in its place.
 */
@OptIn(ExperimentalSharedTransitionApi::class)
@Composable
private fun Pages(state: UiState, vm: AppViewModel, nav: Nav) {
    val saved = rememberSaveableStateHolder()
    val open = nav.openStateKeys
    val known = remember { mutableSetOf<String>() }
    // A page closed for good starts afresh the next time.
    LaunchedEffect(open) {
        for (gone in known - open) saved.removeState(gone)
        known.clear()
        known.addAll(open)
    }
    SharedTransitionLayout {
        AnimatedContent(
            targetState = nav.place,
            transitionSpec = { pageTransition() },
            label = "page",
        ) { place ->
            CompositionLocalProvider(
                LocalSharedTransition provides this@SharedTransitionLayout,
                LocalPageScope provides this,
            ) {
                saved.SaveableStateProvider(place.stateKey) { Page(place.screen, state, vm, nav) }
            }
        }
    }
}

/** Tabs cross-fade. A page opening comes in a little from the end it goes forward to, and Back is the way back. */
private fun AnimatedContentTransitionScope<Place>.pageTransition(): ContentTransform {
    val move = pageMove(initialState, targetState)
    if (move == PageMove.Fade) return fadeIn() togetherWith fadeOut()
    val way = if (move == PageMove.Forward) 1 else -1
    return (slideInHorizontally { way * it / PageSlidePart } + fadeIn()) togetherWith
        (slideOutHorizontally { -way * it / PageSlidePart } + fadeOut())
}

/** How far a page slides: this part of its width. */
private const val PageSlidePart = 10

@Composable
private fun Page(s: Screen, state: UiState, vm: AppViewModel, nav: Nav) {
    when (s) {
        Screen.Library -> LibraryScreen(state, vm, nav)
        Screen.Emulators -> EmulatorsScreen(state, vm, nav)
        Screen.Settings -> SettingsScreen(nav)
        is Screen.Game -> GameScreen(s.id, state, vm, nav)
        is Screen.Emulator -> EmulatorScreen(s.id, state, vm, nav)
        Screen.Cloud -> CloudScreen(nav)
        Screen.Trash -> TrashScreen(nav)
        Screen.Devices -> DevicesScreen(nav)
        is Screen.Backups -> BackupsScreen(s.key, state, nav)
        is Screen.FindArt -> FindArtScreen(s.id, s.kind, state, nav)
        Screen.AddRemote -> AddRemoteScreen(nav)
        Screen.AddGame -> AddGameScreen(state, vm, nav)
        is Screen.EditGame -> EditGameScreen(s.id, state, vm, nav)
        is Screen.Frontends -> FrontendsScreen(s.emulatorId, state, vm, nav)
    }
}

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

@file:Suppress("UnusedSymbol")

package com.github.yumeyucca.yumebox.screen.settings

import android.app.Application
import android.content.pm.ApplicationInfo
import android.content.pm.LauncherApps
import android.content.pm.PackageManager
import android.os.Build
import android.os.Process
import android.os.UserHandle
import android.os.UserManager
import androidx.core.content.ContextCompat
import androidx.lifecycle.viewModelScope
import com.github.yumeyucca.yumebox.core.model.RunMode
import com.github.yumeyucca.yumebox.core.util.UserPackageSpec
import com.github.yumeyucca.yumebox.core.util.formatUserPackageKey
import com.github.yumeyucca.yumebox.core.util.parseUserPackageSpec
import com.github.yumeyucca.yumebox.core.util.stateInWhileSubscribed
import com.github.yumeyucca.yumebox.core.util.uidToAndroidUserId
import com.github.yumeyucca.yumebox.data.controller.AccessControlController
import com.github.yumeyucca.yumebox.data.model.AccessControlImportStrategy
import com.github.yumeyucca.yumebox.data.model.AccessControlSortMode
import com.github.yumeyucca.yumebox.data.store.NetworkSettingsStore
import com.github.yumeyucca.yumebox.presentation.base.AndroidContractStateViewModel
import com.github.yumeyucca.yumebox.presentation.base.LoadableState
import com.github.yumeyucca.yumebox.runtime.api.currentAndroidUserId
import com.github.yumeyucca.yumebox.runtime.api.userHandleForUserId
import com.github.yumeyucca.yumebox.runtime.service.root.RootPackageShell
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.drop
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

class AccessControlViewModel(
    application: Application,
    private val settings: NetworkSettingsStore,
    private val controller: AccessControlController,
) :
    AndroidContractStateViewModel<
        AccessControlViewModel.UiState,
        AccessControlViewModel.AccessControlUiEffect,
    >(
        application,
        UiState(
            showSystemApps = settings.accessControlShowSystemApps.value,
            sortMode = settings.accessControlSortMode.value,
            selectedFirst = settings.accessControlSelectedFirst.value,
            importStrategy = settings.accessControlImportStrategy.value,
        ),
    ) {
    data class AppInfo(
        val key: String,
        val packageName: String,
        val userId: Int = 0,
        val label: String,
        val isSystemApp: Boolean,
        val installTime: Long = 0L,
        val updateTime: Long = 0L,
    )

    private data class ResolvedPackageMeta(
        val label: String,
        val isSystemApp: Boolean,
        val installTime: Long,
        val updateTime: Long,
    )

    data class UiState(
        override val isLoading: Boolean = true,
        val apps: List<AppInfo> = emptyList(),
        val selectedPackages: Set<String> = emptySet(),
        /**
         * Selection snapshot used for ordering the currently visible list. It is refreshed when the screen is entered,
         * so changing a checkbox does not immediately move that row.
         */
        val initialSelectedPackages: Set<String> = emptySet(),
        val searchQuery: String = "",
        val showSystemApps: Boolean = false,
        val sortMode: AccessControlSortMode = AccessControlSortMode.LABEL,
        val selectedFirst: Boolean = true,
        val importStrategy: AccessControlImportStrategy = AccessControlImportStrategy.MERGE,
        val needsMiuiPermission: Boolean = false,
        val filteredApps: AppListResult = AppListResult(emptyList(), null),
        override val message: String? = null,
        override val error: String? = null,
    ) : LoadableState<UiState> {
        val listCriteria: AppListCriteria
            get() = AppListCriteria(searchQuery, sortMode, selectedFirst, showSystemApps)

        override fun withLoading(loading: Boolean): UiState = copy(isLoading = loading)

        override fun withError(error: String?): UiState = copy(error = error)

        override fun withMessage(message: String?): UiState = copy(message = message)
    }

    private val chinaAppDetector = ChinaAppDetector(application)
    @Volatile private var loadedWithRoot = false
    private var appLoadGeneration = 0L
    private var appLoadJob: Job? = null

    data class AppListCriteria(
        val query: String,
        val sortMode: AccessControlSortMode,
        val selectedFirst: Boolean,
        val showSystemApps: Boolean,
    )

    data class AppListResult(val apps: List<AppInfo>, val criteria: AppListCriteria?)

    private data class FilterInput(
        val apps: List<AppInfo>,
        val initialSelectedPackages: Set<String>,
        val query: String,
        val showSystemApps: Boolean,
        val sortMode: AccessControlSortMode,
        val selectedFirst: Boolean,
        val includeCrossUserApps: Boolean,
    )

    private val filteredAppsFlow: StateFlow<AppListResult> =
        combine(
                _uiState
                    .map { state ->
                        Triple(state.apps, state.initialSelectedPackages, state.listCriteria)
                    }
                    .distinctUntilChanged(),
                settings.runMode.state.map { it == RunMode.Tun }.distinctUntilChanged(),
            ) { (apps, initialSelectedPackages, criteria), includeCrossUserApps ->
                FilterInput(
                    apps = apps,
                    initialSelectedPackages = initialSelectedPackages,
                    query = criteria.query,
                    showSystemApps = criteria.showSystemApps,
                    sortMode = criteria.sortMode,
                    selectedFirst = criteria.selectedFirst,
                    includeCrossUserApps = includeCrossUserApps,
                )
            }
            .distinctUntilChanged()
            .map { input ->
                val apps =
                    filterApps(
                        apps = input.apps,
                        initialSelectedPackages = input.initialSelectedPackages,
                        query = input.query,
                        showSystemApps = input.showSystemApps,
                        includeCrossUserApps = input.includeCrossUserApps,
                        sortMode = input.sortMode,
                        selectedFirst = input.selectedFirst,
                    )
                AppListResult(
                    apps,
                    AppListCriteria(
                        input.query,
                        input.sortMode,
                        input.selectedFirst,
                        input.showSystemApps,
                    ),
                )
            }
            .flowOn(Dispatchers.Default)
            .stateInWhileSubscribed(viewModelScope, AppListResult(emptyList(), null))

    /** The page's single state: the mutable selection plus the derived, sorted app list. */
    override val uiState: StateFlow<UiState> =
        combine(_uiState, filteredAppsFlow) { state, filtered ->
                state.copy(filteredApps = filtered)
            }
            .stateInWhileSubscribed(viewModelScope, _uiState.value)

    sealed interface AccessControlUiEffect {
        data class ShowMessage(val message: String) : AccessControlUiEffect

        data class ShowError(val message: String) : AccessControlUiEffect
    }

    init {
        checkInstalledAppsPermission()
        loadApps()
        viewModelScope.launch {
            controller.applyErrors.collect { message ->
                postError(message, AccessControlUiEffect.ShowError(message))
            }
        }
        viewModelScope.launch {
            settings.runMode.state.drop(1).collect { mode ->
                if (mode == RunMode.Tun && !loadedWithRoot) {
                    loadApps()
                }
            }
        }
    }

    /** Ask for MIUI/HyperOS's extra app-list permission as soon as the screen is opened. */
    private fun checkInstalledAppsPermission() {
        viewModelScope.launch {
            val context = getApplication<Application>()
            val supported =
                withContext(Dispatchers.IO) {
                    runCatching {
                            context.packageManager.getPermissionInfo(GET_INSTALLED_APPS_PERMISSION, 0).packageName ==
                                "com.lbe.security.miui"
                        }
                        .getOrDefault(false)
                }
            if (!supported) return@launch

            val granted =
                withContext(Dispatchers.IO) {
                    ContextCompat.checkSelfPermission(context, GET_INSTALLED_APPS_PERMISSION) ==
                        PackageManager.PERMISSION_GRANTED
                }
            if (granted) {
                if (_uiState.value.needsMiuiPermission) {
                    _uiState.update { it.copy(needsMiuiPermission = false) }
                    loadApps()
                }
            } else {
                _uiState.update { it.copy(needsMiuiPermission = true) }
            }
        }
    }

    fun onPermissionResult() {
        _uiState.update { it.copy(needsMiuiPermission = false) }
        loadApps()
    }

    private fun loadApps(showLoading: Boolean = true) {
        val generation = ++appLoadGeneration
        appLoadJob?.cancel()
        appLoadJob = viewModelScope.launch {
            if (showLoading) _uiState.update { it.copy(isLoading = true) }

            val apps = runCatching {
                withContext(Dispatchers.IO) { loadInstalledApps() }
            }
                .getOrElse { error ->
                    if (error is CancellationException) throw error
                    emptyList()
                }
            if (generation != appLoadGeneration) return@launch

            // Read after discovery so checkbox changes during the IO query are not replaced by a
            // stale snapshot.
            val storedSelection = settings.accessControlPackages.value
            val selectedPackages = normalizePackageSet(storedSelection)
            // Older versions saved bare names for the calling user. Persist explicit keys before
            // user-0 semantics can
            // be inferred from those values on a non-primary Android user.
            if (currentAndroidUserId() != 0 && storedSelection.any { '#' !in it }) {
                controller.applyPackages(selectedPackages)
            }
            _uiState.update { state ->
                if (generation != appLoadGeneration) {
                    state
                } else {
                    state.copy(
                        isLoading = false,
                        apps = apps,
                        selectedPackages = selectedPackages,
                        initialSelectedPackages = selectedPackages,
                    )
                }
            }
        }
    }

    /**
     * Synchronize selection-related state when the screen becomes visible again. The ViewModel is activity-scoped by
     * the Compose Koin owner, so navigating away does not recreate it.
     */
    fun refreshSelection() {
        checkInstalledAppsPermission()
        if (!loadedWithRoot && RootPackageShell.hasCachedRootAccess()) {
            // Only the first root read has nothing to show; a later one keeps the rows on screen.
            loadApps(showLoading = _uiState.value.apps.isEmpty())
            return
        }
        val selectedPackages = normalizePackageSet(settings.accessControlPackages.value)
        _uiState.update { state ->
            state.copy(
                selectedPackages = selectedPackages,
                initialSelectedPackages = selectedPackages,
            )
        }
    }

    private fun normalizePackageSet(packages: Set<String>): Set<String> =
        packages.mapNotNull { parseUserPackageSpec(it, currentAndroidUserId())?.key }.toSet()

    private fun loadInstalledApps(): List<AppInfo> {
        val context = getApplication<Application>()
        val pm = context.packageManager
        val selfPackageName = context.packageName
        val currentUserId = currentAndroidUserId()

        val shouldQueryRoot = settings.runMode.value == RunMode.Tun || RootPackageShell.hasCachedRootAccess()
        var rootPackageKeys = if (shouldQueryRoot) RootPackageShell.queryInstalledPackageKeys() else null
        if (rootPackageKeys != null) {
            loadedWithRoot = true
        }

        val pmPackages = runCatching {
            pm.getInstalledApplications(PackageManager.GET_META_DATA)
        }
            .getOrElse { error ->
                if (error is SecurityException) {
                    if (rootPackageKeys == null) {
                        rootPackageKeys = RootPackageShell.queryInstalledPackageKeys()
                        if (rootPackageKeys != null) loadedWithRoot = true
                    }
                    if (rootPackageKeys != null) emptyList() else throw error
                } else {
                    throw error
                }
            }

        val currentUserAppsByPkg = linkedMapOf<String, ApplicationInfo>()
        for (appInfo in pmPackages) {
            if (appInfo.packageName != selfPackageName) {
                currentUserAppsByPkg[appInfo.packageName] = appInfo
            }
        }

        val discovered = linkedMapOf<String, Pair<UserPackageSpec, ApplicationInfo?>>()

        // HyperOS returns an empty (or system-only) list instead of throwing when the app-list
        // permission is missing; let root fill user 0 too whenever no third-party package is
        // visible.
        val hasVisibleThirdParty = currentUserAppsByPkg.values.any { (it.flags and ApplicationInfo.FLAG_SYSTEM) == 0 }
        if (!hasVisibleThirdParty && rootPackageKeys == null) {
            rootPackageKeys = RootPackageShell.queryInstalledPackageKeys()
            if (rootPackageKeys != null) loadedWithRoot = true
        }
        if (hasVisibleThirdParty || rootPackageKeys == null) {
            for ((pkg, appInfo) in currentUserAppsByPkg) {
                val spec = UserPackageSpec(pkg, currentUserId)
                discovered[spec.key] = spec to appInfo
            }
        }

        // Cross-profile launchable apps; API 35+ also exposes system packages present at profile
        // creation. Arbitrary
        // hidden third-party packages cannot be enumerated without root.
        val userManager = context.getSystemService(UserManager::class.java)
        val launcherApps = context.getSystemService(LauncherApps::class.java)
        val myUserHandle = Process.myUserHandle()
        val profiles = buildSet {
            addAll(userManager?.userProfiles.orEmpty())
            addAll(runCatching { launcherApps?.profiles.orEmpty() }.getOrDefault(emptyList()))
        }
        val otherProfiles = profiles.filter { it != myUserHandle }
        collectProfileApps(
            otherProfiles = otherProfiles,
            launcherApps = launcherApps,
            currentUserAppsByPkg = currentUserAppsByPkg,
            selfPackageName = selfPackageName,
            currentUserId = currentUserId,
            probeNonLauncherPackages = rootPackageKeys == null,
            discovered = discovered,
        )

        // Root shell listing (`--user all -U`) covers every user/profile on the device, including
        // system/background
        // packages in Dual Apps (999), Work profiles (10), full secondary users, and HyperOS
        // fallback.
        if (rootPackageKeys != null) {
            for (rawKey in rootPackageKeys) {
                val spec = parseUserPackageSpec(rawKey) ?: continue
                if (spec.packageName == selfPackageName && spec.userId == currentUserId) continue
                if (!discovered.containsKey(spec.key)) {
                    val cachedCurrent =
                        if (spec.userId == currentUserId) currentUserAppsByPkg[spec.packageName] else null
                    discovered[spec.key] = spec to cachedCurrent
                }
            }
        }

        val metadataCache = HashMap<String, ResolvedPackageMeta>()
        return discovered.values.mapNotNull { (spec, knownAppInfo) ->
            val meta =
                metadataCache[spec.key]
                    ?: resolvePackageMeta(
                            pm = pm,
                            launcherApps = launcherApps,
                            spec = spec,
                            knownAppInfo =
                                knownAppInfo
                                    ?: if (spec.userId == currentUserId) currentUserAppsByPkg[spec.packageName]
                                    else null,
                        )
                        ?.also { metadataCache[spec.key] = it }
                    ?: return@mapNotNull null
            AppInfo(
                key = spec.key,
                packageName = spec.packageName,
                userId = spec.userId,
                label = meta.label,
                isSystemApp = meta.isSystemApp,
                installTime = meta.installTime,
                updateTime = meta.updateTime,
            )
        }
    }

    private fun collectProfileApps(
        otherProfiles: List<UserHandle>,
        launcherApps: LauncherApps?,
        currentUserAppsByPkg: Map<String, ApplicationInfo>,
        selfPackageName: String,
        currentUserId: Int,
        probeNonLauncherPackages: Boolean,
        discovered: MutableMap<String, Pair<UserPackageSpec, ApplicationInfo?>>,
    ) {
        if (launcherApps == null || otherProfiles.isEmpty()) return
        for (profile in otherProfiles) {
            val activities = runCatching {
                launcherApps.getActivityList(null, profile)
            }
                .getOrNull()
                .orEmpty()
            var profileUserId: Int? = null
            for (activity in activities) {
                val appInfo = activity.applicationInfo ?: continue
                val userId = uidToAndroidUserId(appInfo.uid)
                profileUserId = userId
                if (appInfo.packageName == selfPackageName && userId == currentUserId) continue
                val spec = UserPackageSpec(appInfo.packageName, userId)
                discovered.putIfAbsent(spec.key, spec to appInfo)
            }
            if (!probeNonLauncherPackages) continue
            val resolvedProfileUserId =
                profileUserId
                    ?: runCatching {
                        launcherApps.getApplicationInfo("android", 0, profile)?.uid?.let(::uidToAndroidUserId)
                    }
                        .getOrNull()
            val packagesToProbe = buildSet {
                addAll(currentUserAppsByPkg.keys)
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.VANILLA_ICE_CREAM) {
                    addAll(
                        runCatching { launcherApps.getPreInstalledSystemPackages(profile) }.getOrDefault(emptyList())
                    )
                }
            }
            for (pkg in packagesToProbe) {
                if (
                    resolvedProfileUserId != null &&
                        discovered.containsKey(formatUserPackageKey(pkg, resolvedProfileUserId))
                ) {
                    continue
                }
                val appInfo =
                    runCatching {
                        launcherApps.getApplicationInfo(
                            pkg,
                            PackageManager.GET_META_DATA,
                            profile,
                        )
                    }
                        .getOrNull() ?: continue
                if ((appInfo.flags and ApplicationInfo.FLAG_INSTALLED) == 0) continue
                val userId = uidToAndroidUserId(appInfo.uid)
                if (pkg == selfPackageName && userId == currentUserId) continue
                val spec = UserPackageSpec(pkg, userId)
                discovered.putIfAbsent(spec.key, spec to appInfo)
            }
        }
    }

    private fun resolvePackageMeta(
        pm: PackageManager,
        launcherApps: LauncherApps?,
        spec: UserPackageSpec,
        knownAppInfo: ApplicationInfo?,
    ): ResolvedPackageMeta? {
        val appInfo = knownAppInfo ?: resolveCrossUserApplicationInfo(pm, launcherApps, spec) ?: return null
        val pkgInfo = runCatching {
            pm.getPackageInfo(
                spec.packageName,
                PackageManager.PackageInfoFlags.of(PackageManager.MATCH_UNINSTALLED_PACKAGES.toLong()),
            )
        }
            .getOrNull()
        val label = runCatching {
            appInfo.loadLabel(pm).toString()
        }
            .getOrDefault(spec.packageName)
            .ifBlank { spec.packageName }
        return ResolvedPackageMeta(
            label = label,
            isSystemApp = (appInfo.flags and ApplicationInfo.FLAG_SYSTEM) != 0,
            installTime = pkgInfo?.firstInstallTime ?: 0L,
            updateTime = pkgInfo?.lastUpdateTime ?: 0L,
        )
    }

    private fun resolveCrossUserApplicationInfo(
        pm: PackageManager,
        launcherApps: LauncherApps?,
        spec: UserPackageSpec,
    ): ApplicationInfo? {
        if (spec.userId != currentAndroidUserId() && launcherApps != null) {
            val handle = userHandleForUserId(spec.userId)
            runCatching {
                launcherApps.getApplicationInfo(
                    spec.packageName,
                    PackageManager.GET_META_DATA,
                    handle,
                )
            }
                .getOrNull()
                ?.let {
                    return it
                }
        }
        return runCatching {
            pm.getApplicationInfo(
                spec.packageName,
                PackageManager.ApplicationInfoFlags.of(
                    (PackageManager.GET_META_DATA or PackageManager.MATCH_UNINSTALLED_PACKAGES).toLong()
                ),
            )
        }
            .getOrNull()
    }

    private fun filterApps(
        apps: List<AppInfo>,
        initialSelectedPackages: Set<String>,
        query: String,
        showSystemApps: Boolean,
        includeCrossUserApps: Boolean,
        sortMode: AccessControlSortMode,
        selectedFirst: Boolean,
    ): List<AppInfo> {
        val currentUserId = currentAndroidUserId()
        val filtered = apps.filter { app ->
            val matchesUserFilter = includeCrossUserApps || app.userId == currentUserId
            val matchesQuery =
                query.isEmpty() ||
                    app.label.contains(query, ignoreCase = true) ||
                    app.key.contains(query, ignoreCase = true)
            val matchesSystemFilter = showSystemApps || !app.isSystemApp
            matchesUserFilter && matchesQuery && matchesSystemFilter
        }
        val comparator =
            when (sortMode) {
                AccessControlSortMode.PACKAGE_NAME ->
                    compareBy<AppInfo, String>(String.CASE_INSENSITIVE_ORDER) { it.packageName }.thenBy { it.userId }

                AccessControlSortMode.LABEL ->
                    compareBy<AppInfo, String>(String.CASE_INSENSITIVE_ORDER) { it.label }
                        .thenBy(String.CASE_INSENSITIVE_ORDER) { it.packageName }
                        .thenBy { it.userId }

                AccessControlSortMode.INSTALL_TIME -> compareBy<AppInfo> { it.installTime }.thenBy { it.userId }
                AccessControlSortMode.UPDATE_TIME -> compareBy<AppInfo> { it.updateTime }.thenBy { it.userId }
            }
        val sorted = filtered.sortedWith(comparator)
        return if (selectedFirst) {
            sorted.sortedByDescending { initialSelectedPackages.contains(it.key) }
        } else {
            sorted
        }
    }

    fun onSearchQueryChange(query: String) {
        _uiState.update { state -> state.copy(searchQuery = query) }
    }

    fun onSortModeChange(mode: AccessControlSortMode) {
        settings.accessControlSortMode.set(mode)
        _uiState.update { state -> state.copy(sortMode = mode) }
    }

    fun onSelectedFirstChange(selectedFirst: Boolean) {
        settings.accessControlSelectedFirst.set(selectedFirst)
        _uiState.update { state -> state.copy(selectedFirst = selectedFirst) }
    }

    fun onImportStrategyChange(strategy: AccessControlImportStrategy) {
        settings.accessControlImportStrategy.set(strategy)
        _uiState.update { state -> state.copy(importStrategy = strategy) }
    }

    fun onShowSystemAppsChange(show: Boolean) {
        settings.accessControlShowSystemApps.set(show)
        _uiState.update { state -> state.copy(showSystemApps = show) }
    }

    fun onAppSelectionChange(packageKey: String, selected: Boolean) {
        _uiState.update { state ->
            state.copy(
                selectedPackages =
                    if (selected) {
                        state.selectedPackages + packageKey
                    } else {
                        state.selectedPackages - packageKey
                    }
            )
        }
        persistSelectionAndApply()
    }

    fun selectAll() {
        val currentFilteredKeys = filteredAppsFlow.value.apps.mapTo(linkedSetOf()) { it.key }
        _uiState.update { state ->
            state.copy(selectedPackages = state.selectedPackages + currentFilteredKeys)
        }
        persistSelectionAndApply()
    }

    fun deselectAll() {
        val currentFilteredKeys = filteredAppsFlow.value.apps.mapTo(linkedSetOf()) { it.key }
        _uiState.update { state ->
            state.copy(selectedPackages = state.selectedPackages - currentFilteredKeys)
        }
        persistSelectionAndApply()
    }

    fun invertSelection() {
        val currentFilteredKeys = filteredAppsFlow.value.apps.mapTo(linkedSetOf()) { it.key }
        _uiState.update { state ->
            val newSelectedPackages = state.selectedPackages.toMutableSet()
            currentFilteredKeys.forEach { pkgKey ->
                if (!newSelectedPackages.add(pkgKey)) {
                    newSelectedPackages.remove(pkgKey)
                }
            }
            state.copy(selectedPackages = newSelectedPackages)
        }
        persistSelectionAndApply()
    }

    fun selectChinaAppsInCurrentList() = applyRegionalSelectionInCurrentList(selectChina = true)

    fun selectNonChinaAppsInCurrentList() = applyRegionalSelectionInCurrentList(selectChina = false)

    /**
     * China-app membership is computed on demand (FlClash-style deep scan behind [ChinaAppDetector]'s cache): the first
     * run dex-scans undecided APKs and can take a while, so the list's loading state is raised for the duration.
     */
    private fun applyRegionalSelectionInCurrentList(selectChina: Boolean) {
        val currentFiltered = filteredAppsFlow.value.apps
        if (currentFiltered.isEmpty()) return
        viewModelScope.launch {
            _uiState.update { it.copy(isLoading = true) }
            val chinaPackages = runCatching {
                chinaAppDetector.detectChinaPackages(
                    currentFiltered
                        .distinctBy { it.packageName }
                        .map { ChinaAppDetector.Candidate(it.packageName, it.updateTime) }
                )
            }
                .getOrElse { error ->
                    if (error is CancellationException) throw error
                    _uiState.update { state -> state.copy(isLoading = false) }
                    return@launch
                }
            _uiState.update { state ->
                val currentKeys = currentFiltered.mapTo(linkedSetOf()) { it.key }
                val targetKeys =
                    currentFiltered
                        .filter { (it.packageName in chinaPackages) == selectChina }
                        .mapTo(linkedSetOf()) { it.key }
                state.copy(
                    isLoading = false,
                    selectedPackages = state.selectedPackages.minus(currentKeys).plus(targetKeys),
                )
            }
            persistSelectionAndApply()
        }
    }

    fun exportPackages(): String = _uiState.value.selectedPackages.joinToString("\n")

    fun importPackages(text: String): Int {
        val currentUserId = currentAndroidUserId()
        val includeCrossUserApps = settings.runMode.value == RunMode.Tun
        val packages = text.lines().mapNotNull { parseUserPackageSpec(it, currentUserId)?.key }.toSet()
        val allowedPackages =
            _uiState.value.apps
                .asSequence()
                .filter { includeCrossUserApps || it.userId == currentUserId }
                .mapTo(linkedSetOf()) { it.key }
        val validPackages = packages.intersect(allowedPackages)

        _uiState.update { state ->
            state.copy(
                selectedPackages =
                    when (state.importStrategy) {
                        AccessControlImportStrategy.MERGE -> state.selectedPackages + validPackages
                        AccessControlImportStrategy.OVERWRITE -> validPackages
                    }
            )
        }

        persistSelectionAndApply()
        return validPackages.size
    }

    private fun persistSelectionAndApply() {
        controller.applyPackages(_uiState.value.selectedPackages)
    }
}

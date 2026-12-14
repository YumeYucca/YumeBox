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

@file:Suppress("ConvertLongToDuration")

package com.github.yumeyucca.yumebox.runtime.transport

import com.github.yumeyucca.yumebox.core.model.*
import com.github.yumeyucca.yumebox.core.util.LenientJson
import com.github.yumeyucca.yumebox.core.util.encodeTrafficValue
import com.github.yumeyucca.yumebox.runtime.api.CoreApi
import com.github.yumeyucca.yumebox.runtime.api.LogObserver
import com.github.yumeyucca.yumebox.runtime.api.LogSubscription
import io.ktor.client.*
import io.ktor.client.engine.okhttp.*
import io.ktor.client.plugins.*
import io.ktor.client.plugins.contentnegotiation.*
import io.ktor.client.request.*
import io.ktor.client.statement.*
import io.ktor.http.*
import io.ktor.http.content.*
import io.ktor.serialization.kotlinx.json.*
import io.ktor.utils.io.*
import java.io.ByteArrayOutputStream
import java.io.EOFException
import java.time.Instant
import javax.net.SocketFactory
import kotlinx.coroutines.*
import kotlinx.coroutines.CancellationException
import kotlinx.serialization.json.Json
import timber.log.Timber

/** Reads one bounded line; unlike `readLineStrict`, a final line without a delimiter is still returned. */
internal suspend fun ByteReadChannel.readBoundedUtf8Line(max: Int): String? {
    val line = StringBuilder()
    val completed =
        try {
            readLineStrictTo(line, limit = max.toLong(), lineEnding = LineEnding.Lenient) >= 0
        } catch (_: EOFException) {
            true
        }
    return if (completed) line.toString() else null
}

/** [CoreApi] over mihomo REST: local unix socket and/or remote TCP backend. */
class CoreController(
    private val local: Local? = null,
    private val backendProvider: () -> RemoteBackend? = { null },
) : CoreApi {
    /** Local controller endpoint: fixed socket factory, secret read per request. */
    class Local(
        val socketFactory: SocketFactory,
        val fileProviders: () -> Map<String, String> = { emptyMap() },
        val secret: () -> String,
    )

    /** One resolved target for a single request: URL and Authorization come from the same backend snapshot. */
    private class Endpoint(
        val baseUrl: String,
        val secret: String,
        val key: String,
    )

    private val json = LenientJson

    @Volatile private var trafficSampleCache: TimedTrafficSample? = null

    /** Off-critical-path refreshes (see [providerSnapshot]); never joined by a request path. */
    private val providerScope = CoroutineScope(SupervisorJob() + Dispatchers.IO)

    @Volatile private var providerSnapshotCache: TimedProviderSnapshot? = null

    @Volatile private var providerSnapshotJob: Pair<String, Deferred<ProviderSnapshot>>? = null

    /** Bumped whenever the profile or a provider changes, so an in-flight fetch cannot republish old nodes. */
    @Volatile private var providerSnapshotGeneration = 0L

    /** The sheet reopens often; one decoded list per [PROVIDER_LIST_CACHE_NS] keeps that off the core. */
    @Volatile private var providerListCache: TimedProviderList? = null

    @Volatile private var providerListJob: Pair<String, Deferred<ProviderList>>? = null

    /** Bumped by [invalidateProviderList] so a fetch that outlived an update cannot publish stale data. */
    @Volatile private var providerListGeneration = 0L

    private val clientDelegate = lazy {
        HttpClient(OkHttp) {
            expectSuccess = true
            install(ContentNegotiation) { json(LenientJson) }
            install(HttpTimeout) {
                connectTimeoutMillis = CONNECT_TIMEOUT_MS
                socketTimeoutMillis = REQUEST_TIMEOUT_MS
                requestTimeoutMillis = REQUEST_TIMEOUT_MS
            }
            local?.let { target -> engine { config { socketFactory(target.socketFactory) } } }
        }
    }
    private val client: HttpClient by clientDelegate

    private val logStreamDelegate = lazy {
        CoreControllerLogStream(
            client = client,
            json = json,
            logTarget = {
                val endpoint = endpoint()
                LogTarget(buildUrl(endpoint, "logs", query = LOG_QUERY), endpoint.secret)
            },
        )
    }
    private val logStream by logStreamDelegate

    /**
     * Releases the background scopes and the HTTP engine. Only the owner of a short-lived controller (one per preview
     * session) calls this; the shared local and remote controllers live for the whole process.
     */
    fun close() {
        providerSnapshotJob?.second?.cancel()
        providerSnapshotJob = null
        providerListJob?.second?.cancel()
        providerListJob = null
        invalidateProviderList()
        providerScope.cancel()
        if (logStreamDelegate.isInitialized()) logStream.close()
        if (clientDelegate.isInitialized()) client.close()
    }

    override val endpointKey: String
        get() = local?.let { LOCAL_ENDPOINT_KEY } ?: backendProvider()?.let(::remoteEndpointKey) ?: REMOTE_NONE_KEY

    private fun remoteEndpointKey(backend: RemoteBackend): String = "remote:${backend.id}:${backend.normalizedBaseUrl}"

    /** Resolve the URL and secret once so a backend switch mid-request cannot send one target's token to another. */
    private fun endpoint(): Endpoint {
        val local = local
        return if (local != null) {
            Endpoint(LOCAL_BASE_URL, local.secret(), LOCAL_ENDPOINT_KEY)
        } else {
            val backend = requireBackend()
            Endpoint(backend.normalizedBaseUrl, backend.secret, remoteEndpointKey(backend))
        }
    }

    private fun requireBackend(): RemoteBackend = backendProvider() ?: error("No active remote controller backend")

    /**
     * Reachability probe for a remote backend (`GET /configs`). Always hits [backendProvider]; do not call this on a
     * local unix-socket controller.
     */
    @Suppress("TooGenericExceptionCaught")
    suspend fun probe(): Boolean {
        if (local != null) return false
        return try {
            queryTunnelState()
            true
        } catch (error: CancellationException) {
            throw error
        } catch (error: Exception) {
            Timber.d(error, "Remote controller probe failed")
            false
        }
    }

    /** Absolute URL under the active endpoint base. */
    private fun buildUrl(
        endpoint: Endpoint,
        vararg pathSegments: String,
        query: Map<String, String> = emptyMap(),
    ): String =
        URLBuilder(endpoint.baseUrl)
            .apply {
                appendPathSegments(*pathSegments)
                query.forEach { (key, value) -> parameters.append(key, value) }
            }
            .buildString()

    private suspend fun request(
        method: HttpMethod,
        vararg pathSegments: String,
        query: Map<String, String> = emptyMap(),
        body: Any? = null,
    ): HttpResponse {
        val endpoint = endpoint()
        val url = buildUrl(endpoint, *pathSegments, query = query)
        return when (method) {
            HttpMethod.Get -> {
                client.get(url) { applyAuth(endpoint) }
            }

            HttpMethod.Delete -> {
                client.delete(url) { applyAuth(endpoint) }
            }

            HttpMethod.Put -> {
                client.put(url) {
                    applyAuth(endpoint)
                    if (body != null) {
                        contentType(ContentType.Application.Json)
                        setBody(body)
                    }
                }
            }

            HttpMethod.Patch -> {
                client.patch(url) {
                    applyAuth(endpoint)
                    if (body != null) {
                        contentType(ContentType.Application.Json)
                        setBody(body)
                    }
                }
            }

            else -> {
                error("Unsupported HTTP method: $method")
            }
        }
    }

    private fun io.ktor.client.request.HttpRequestBuilder.applyAuth(endpoint: Endpoint) {
        if (endpoint.secret.isNotBlank()) {
            header(HttpHeaders.Authorization, "Bearer ${endpoint.secret}")
        }
    }

    /** Encode free-form JSON body without relying on erased Map serializers. */
    private inline fun <reified T> jsonBody(value: T): TextContent =
        TextContent(json.encodeToString(value), ContentType.Application.Json)

    /** `GET /configs`: answers as soon as the controller listens. */
    suspend fun queryTunnelState(): TunnelState {
        val raw = request(HttpMethod.Get, "configs").boundedText()
        return TunnelState(json.decodeFromString<RawConfigs>(raw).mode)
    }

    override suspend fun queryTrafficNow(): Long {
        val sample = readTrafficSample() ?: return 0L
        return (encodeTrafficValue(sample.up) shl 32) or encodeTrafficValue(sample.down)
    }

    override suspend fun queryTrafficTotal(): Long {
        val sample = readTrafficSample() ?: return 0L
        return (encodeTrafficValue(sample.upTotal) shl 32) or encodeTrafficValue(sample.downTotal)
    }

    /** Reuse one stream sample for the adjacent now/total reads performed by the UI. */
    private suspend fun readTrafficSample(): RawTraffic? {
        val endpoint = endpoint()
        val now = System.nanoTime()
        trafficSampleCache
            ?.takeIf { it.endpointKey == endpoint.key && now - it.capturedAtNanos <= TRAFFIC_SAMPLE_CACHE_NS }
            ?.let {
                return it.sample
            }
        return runCatching {
            client
                .prepareGet(buildUrl(endpoint, "traffic")) { applyAuth(endpoint) }
                .execute { response ->
                    val line = response.bodyAsChannel().readBoundedUtf8Line(MAX_LINE_BYTES)
                    line?.let { json.decodeFromString<RawTraffic>(it) }
                }
        }
            .onFailure { error -> if (error is CancellationException) throw error }
            .getOrNull()
            ?.also { sample ->
                trafficSampleCache = TimedTrafficSample(sample, System.nanoTime(), endpoint.key)
            }
    }

    override suspend fun queryConnections(): ConnectionSnapshot {
        val endpoint = endpoint()
        return client
            .prepareGet(buildUrl(endpoint, "connections", query = CONNECTIONS_QUERY)) { applyAuth(endpoint) }
            .execute { response ->
                val line =
                    response.bodyAsChannel().readBoundedUtf8Line(MAX_LINE_BYTES)
                        ?: error("connections stream ended before the first snapshot")
                json.decodeFromString<ConnectionSnapshot>(line)
            }
    }

    override suspend fun queryAllProxyGroups(): List<ProxyGroup> = withGroupQueryTimeout {
        val nodes = fetchProxies()
        orderGroups(fetchGroups(), nodes).map { buildGroup(it, nodes, ProxySort.Default) }
    }

    // A timeout is a normal query failure, not cancellation: every caller rethrows CancellationException to
    // propagate a disposed screen, so throwing TimeoutCancellationException here would silently kill the
    // refresh instead of letting the fallback path run.
    private suspend fun <T> withGroupQueryTimeout(block: suspend () -> T): T =
        if (local == null) {
            block()
        } else {
            withTimeoutOrNull(LOCAL_GROUP_QUERY_TIMEOUT_MS) { block() }
                ?: error("Local proxy group query timed out after ${LOCAL_GROUP_QUERY_TIMEOUT_MS}ms")
        }

    /** Prefer GLOBAL.all order, then name. */
    private fun orderGroups(
        groups: List<RawProxy>,
        nodes: Map<String, RawProxy>,
    ): List<RawProxy> {
        val canonical = nodes["GLOBAL"]?.all ?: emptyList()
        val indexOf = canonical.withIndex().associate { (i, name) -> name to i }
        return groups.sortedWith(compareBy({ indexOf[it.name] ?: Int.MAX_VALUE }, { it.name }))
    }

    override suspend fun queryProxyGroup(
        name: String,
        proxySort: ProxySort,
    ): ProxyGroup {
        val nodes = fetchProxies()
        val group =
            nodes[name]
                ?: return ProxyGroup(
                    name = name,
                    type = Proxy.Type.Unknown,
                    proxies = emptyList(),
                    now = "",
                )
        return buildGroup(group, nodes, proxySort)
    }

    /**
     * Every node the UI can render, keyed by name.
     *
     * `/proxies` (`tunnel.Proxies()` in the core) is the canonical, immediately available snapshot, but it holds only
     * config-declared outbounds and groups: members a group pulls in through `proxy-providers` are absent, so
     * [buildGroup] used to fall back to a placeholder and render every provider-backed node as type Unknown with no
     * latency. Providers therefore form the base layer and `/proxies` is laid on top, so a config-declared proxy of the
     * same name still wins — the same precedence the core itself resolves.
     *
     * The two fetches run concurrently and the provider half is bounded (see [providerSnapshot]), so this never
     * reintroduces the startup regression that made group queries wait on provider initialization.
     */
    private suspend fun fetchProxies(): Map<String, RawProxy> = coroutineScope {
        val direct = async {
            val raw = request(HttpMethod.Get, "proxies").boundedText()
            json.decodeFromString<RawProxiesResponse>(raw).proxies
        }
        providerSnapshot().nodes + direct.await()
    }

    /**
     * Best-effort snapshot of the nodes served by proxy providers, keyed by node name.
     *
     * Group queries use [PROVIDER_SNAPSHOT_WAIT_MS] so a slow provider does not stall the critical path, while an
     * explicit node test can request a longer wait before reporting an unknown provider node as timed out. The
     * in-flight fetch keeps running and fills the cache for the next call.
     */
    private suspend fun providerSnapshot(
        waitMillis: Long = PROVIDER_SNAPSHOT_WAIT_MS,
        forceRefresh: Boolean = false,
    ): ProviderSnapshot {
        val key = endpointKey
        if (!forceRefresh) {
            providerSnapshotCache
                ?.takeIf {
                    it.endpointKey == key && System.nanoTime() - it.capturedAtNanos <= PROVIDER_SNAPSHOT_CACHE_NS
                }
                ?.let {
                    return it.snapshot
                }
        }
        val refresh = refreshProviderSnapshot(key)
        return withTimeoutOrNull(waitMillis) { refresh.await() }
            ?: providerSnapshotCache?.takeIf { it.endpointKey == key }?.snapshot
            ?: ProviderSnapshot.Empty
    }

    @Synchronized
    private fun refreshProviderSnapshot(key: String = endpointKey): Deferred<ProviderSnapshot> {
        providerSnapshotJob?.let { (jobKey, job) ->
            if (jobKey == key && job.isActive) return job
            job.cancel()
        }
        val generation = providerSnapshotGeneration
        return providerScope
            .async {
                runCatching { fetchProviderSnapshot() }
                    .onSuccess { snapshot ->
                        // A provider/profile change may have happened while this fetch was in
                        // flight; its nodes belong to the previous config.
                        if (generation == providerSnapshotGeneration && endpointKey == key) {
                            providerSnapshotCache = TimedProviderSnapshot(snapshot, System.nanoTime(), key)
                        }
                    }
                    .onFailure { error ->
                        if (error is CancellationException) throw error
                        Timber.d(error, "provider node snapshot unavailable")
                    }
                    .getOrElse {
                        providerSnapshotCache?.takeIf { it.endpointKey == key }?.snapshot ?: ProviderSnapshot.Empty
                    }
            }
            .also { providerSnapshotJob = key to it }
    }

    private suspend fun fetchProviderSnapshot(): ProviderSnapshot {
        val nodes = LinkedHashMap<String, RawProxy>()
        val owners = HashMap<String, String>()
        fetchProvidersResponse(category = "proxies").providers.forEach { (key, entry) ->
            // The core also registers a synthetic "compatible" provider per group plus a reserved
            // one holding every config-declared proxy. They carry nothing `/proxies` does not
            // already have, and treating them as owners would send delay probes for ordinary nodes
            // down the provider endpoint for no reason.
            if (parseVehicleType(entry.vehicleType) == Provider.VehicleType.Compatible) {
                return@forEach
            }
            val providerName = entry.name.ifBlank { key }
            entry.proxies.forEach { proxy ->
                if (proxy.name.isBlank()) return@forEach
                nodes[proxy.name] = proxy
                if (providerName.isNotBlank()) owners[proxy.name] = providerName
            }
        }
        return ProviderSnapshot(nodes = nodes, owners = owners)
    }

    /** Startup readiness: `/group` alone, without the `/proxies` + provider join. */
    suspend fun queryGroupCount(): Int = fetchGroups().size

    private suspend fun fetchGroups(): List<RawProxy> {
        val raw = request(HttpMethod.Get, "group").boundedText()
        return json.decodeFromString<RawGroupResponse>(raw).proxies
    }

    @Suppress("TooGenericExceptionCaught")
    override suspend fun patchSelector(
        group: String,
        name: String,
    ): Boolean =
        try {
            request(HttpMethod.Put, "proxies", group, body = SelectBody(name)).status.isSuccess()
        } catch (error: Throwable) {
            // fault barrier: remote REST call must degrade to "not selected"
            if (error is CancellationException) throw error
            false
        }

    @Suppress("TooGenericExceptionCaught")
    override suspend fun closeConnection(id: String): Boolean =
        try {
            request(HttpMethod.Delete, "connections", id).status.isSuccess()
        } catch (error: Throwable) {
            // fault barrier: remote REST call must degrade to "not closed"
            if (error is CancellationException) throw error
            false
        }

    /**
     * Starts a provider snapshot refresh without blocking the test. Probe requests share the in-flight refresh, so a
     * cold cache still resolves ownership once instead of per proxy.
     */
    override suspend fun warmUpProviderSnapshot() {
        val key = endpointKey
        val snapshot = providerSnapshotCache
        if (
            snapshot != null &&
                snapshot.endpointKey == key &&
                System.nanoTime() - snapshot.capturedAtNanos <= PROVIDER_SNAPSHOT_CACHE_NS
        ) {
            return
        }
        refreshProviderSnapshot(key)
    }

    override suspend fun healthCheck(group: String): Map<String, Int> = runCatching {
        request(
                HttpMethod.Get,
                "group",
                group,
                "delay",
                query = delayQuery,
            )
            .boundedText()
            .let { raw -> json.decodeFromString<Map<String, Int>>(raw) }
    }
        .onFailure { error ->
            if (error is CancellationException) throw error
            Timber.d(error, "Group delay test failed: %s", group)
        }
        .getOrDefault(emptyMap())

    override suspend fun healthCheckProxy(proxyName: String): Int {
        readDelay("proxies", proxyName, "delay")?.let {
            return it
        }
        // `/proxies/{name}` resolves against `tunnel.Proxies()`, so a provider-backed node 404s
        // there and would always read as a timeout. Retry through the provider that owns it.
        val owner =
            providerSnapshot().owners[proxyName]
                ?: providerSnapshot(
                        waitMillis = PROVIDER_DELAY_OWNER_WAIT_MS,
                        forceRefresh = true,
                    )
                    .owners[proxyName]
                ?: return -1
        return readDelay("providers", "proxies", owner, proxyName, "healthcheck") ?: -1
    }

    /** Delay in ms, or null when the endpoint rejected the probe (unknown node, timeout, error). */
    @Suppress("TooGenericExceptionCaught")
    private suspend fun readDelay(vararg pathSegments: String): Int? =
        try {
            val response = request(HttpMethod.Get, *pathSegments, query = delayQuery)
            if (response.status.isSuccess()) {
                json.decodeFromString<RawDelayResult>(response.boundedText()).delay
            } else {
                null
            }
        } catch (error: Throwable) {
            // fault barrier: remote REST delay test degrades to "no result"
            if (error is CancellationException) throw error
            null
        }

    /** Proxy + rule providers; built-in Compatible entries are omitted. */
    override suspend fun queryProviders(): ProviderList {
        val key = endpointKey
        providerListCache
            ?.takeIf {
                it.endpointKey == key && System.nanoTime() - it.capturedAtNanos <= PROVIDER_LIST_CACHE_NS
            }
            ?.let {
                return it.providers
            }
        return refreshProviderList(key).await()
    }

    /**
     * One upstream fetch at a time. The deferred runs in [providerScope], so a sheet that closes mid-request cancels
     * only its waiter; the fetch still seeds the cache for the next open.
     */
    @Synchronized
    private fun refreshProviderList(key: String = endpointKey): Deferred<ProviderList> {
        providerListJob?.let { (jobKey, job) ->
            if (jobKey == key && job.isActive) return job
            if (jobKey != key) job.cancel()
        }
        val generation = ++providerListGeneration
        return providerScope
            .async {
                val providers = queryProvidersOnce()
                // A decode that outlived an invalidating update must not repopulate the cache with stale data.
                ensureActive()
                publishProviderList(key, generation, providers)
                providers
            }
            .also { providerListJob = key to it }
    }

    @Synchronized
    private fun publishProviderList(
        key: String,
        generation: Long,
        providers: ProviderList,
    ) {
        if (generation != providerListGeneration || endpointKey != key) return
        providerListCache = TimedProviderList(providers, System.nanoTime(), key)
    }

    @Synchronized
    fun invalidateProviderList() {
        providerListGeneration++
        providerListCache = null
        // Drop the handle instead of cancelling it: a group query already awaiting this job is
        // not cancelled by a provider update, and the generation guard keeps its stale result
        // out of the cache.
        providerListJob = null
        // Node names lag the provider list otherwise: group queries join the snapshot, which was
        // keyed only by endpoint.
        providerSnapshotGeneration++
        providerSnapshotCache = null
        providerSnapshotJob = null
    }

    /** The two categories are independent, so they share the round trip instead of queueing behind each other. */
    private suspend fun queryProvidersOnce(): ProviderList = coroutineScope {
        val proxies = async { runCatching { fetchProviderSummaries(category = "proxies", type = Provider.Type.Proxy) } }
        val rules = async { runCatching { fetchProviderSummaries(category = "rules", type = Provider.Type.Rule) } }
        val proxyResult = proxies.await()
        val ruleResult = rules.await()
        // A cancelled probe is not a provider outage: never degrade cancellation to an empty list.
        (proxyResult.exceptionOrNull() ?: ruleResult.exceptionOrNull())?.let { error ->
            if (error is CancellationException) throw error
        }
        if (proxyResult.isFailure && ruleResult.isFailure) {
            throw requireNotNull(proxyResult.exceptionOrNull()).also { proxyError ->
                ruleResult.exceptionOrNull()?.let(proxyError::addSuppressed)
            }
        }
        ProviderList(proxyResult.getOrDefault(emptyList()) + ruleResult.getOrDefault(emptyList()))
    }

    private suspend fun fetchProvidersResponse(category: String): RawProvidersResponse {
        val raw = request(HttpMethod.Get, "providers", category).boundedText()
        return json.decodeFromString<RawProvidersResponse>(raw)
    }

    private suspend fun fetchProviderSummaries(
        category: String,
        type: Provider.Type,
    ): List<Provider> {
        // The summary model omits the nested node arrays, so the decoder skips them instead of building a tree.
        val raw = request(HttpMethod.Get, "providers", category).boundedText()
        return json.decodeFromString<RawProviderListResponse>(raw).providers.mapNotNull { (key, entry) ->
            val vehicle = parseVehicleType(entry.vehicleType) ?: return@mapNotNull null
            if (vehicle == Provider.VehicleType.Compatible) return@mapNotNull null
            val name =
                entry.name
                    .ifBlank { key }
                    .ifBlank {
                        return@mapNotNull null
                    }
            Provider(
                name = name,
                type = type,
                vehicleType = vehicle,
                updatedAt = parseUpdatedAtMillis(entry.updatedAt),
                path =
                    if (vehicle == Provider.VehicleType.File) {
                        local?.fileProviders?.invoke()?.get("$category:$name").orEmpty()
                    } else "",
            )
        }
    }

    private fun parseVehicleType(raw: String): Provider.VehicleType? =
        when (raw.trim().lowercase()) {
            "http" -> Provider.VehicleType.HTTP
            "file" -> Provider.VehicleType.File
            "inline" -> Provider.VehicleType.Inline
            "compatible" -> Provider.VehicleType.Compatible
            else -> null
        }

    private fun parseUpdatedAtMillis(raw: String?): Long {
        if (raw.isNullOrBlank()) return 0L
        // A core build that reports a malformed timestamp must not be mistaken for "updated in 1970";
        // keep the 0 sentinel the UI already renders, but leave a trace of what the core actually said.
        return runCatching { Instant.parse(raw).toEpochMilli() }
            .onFailure { Timber.w(it, "Unparsable provider updatedAt: %s", raw) }
            .getOrDefault(0L)
    }

    override suspend fun updateProvider(
        type: Provider.Type,
        name: String,
    ) {
        val category = if (type == Provider.Type.Proxy) "proxies" else "rules"
        request(HttpMethod.Put, "providers", category, name)
        invalidateProviderList()
    }

    override suspend fun queryRules(): List<RuntimeRule> {
        val raw = request(HttpMethod.Get, "rules").boundedText()
        return json.decodeFromString<RawRulesResponse>(raw).rules.map { it.toRuntimeRule() }
    }

    /** Toggle a rule, then re-fetch `/rules`. */
    override suspend fun setRuleDisabled(
        rule: RuntimeRule,
        disabled: Boolean,
    ): List<RuntimeRule> {
        request(
            HttpMethod.Patch,
            "rules",
            "disable",
            body = jsonBody(mapOf(rule.index.toString() to disabled)),
        )
        return queryRules()
    }

    override fun subscribeLogs(observer: LogObserver): LogSubscription = logStream.subscribe(observer)

    private fun RawRule.toRuntimeRule(): RuntimeRule =
        RuntimeRule(
            index = index,
            type = type,
            payload = payload,
            proxy = proxy,
            size = size,
            disabled = extra?.disabled ?: false,
            hitCount = extra?.hitCount ?: 0L,
            missCount = extra?.missCount ?: 0L,
        )

    private fun RawProxy.toProxy(): Proxy =
        Proxy(
            name = name,
            title = name,
            subtitle = "",
            type = type,
            delay = history.lastOrNull()?.delay ?: 0,
        )

    private fun buildGroup(
        group: RawProxy,
        nodes: Map<String, RawProxy>,
        sort: ProxySort,
    ): ProxyGroup {
        val members =
            group.all.map { memberName ->
                nodes[memberName]?.toProxy()
                    ?: Proxy(
                        name = memberName,
                        title = memberName,
                        subtitle = "",
                        type = Proxy.Type.Unknown,
                        delay = 0,
                    )
            }
        val sorted =
            when (sort) {
                ProxySort.Default -> {
                    members
                }

                ProxySort.Title -> {
                    members.sortedBy { it.name }
                }

                ProxySort.Delay -> {
                    members.sortedWith(
                        compareBy(
                            { if (it.delay > 0) 0 else 1 },
                            { if (it.delay > 0) it.delay else Int.MAX_VALUE },
                        )
                    )
                }
            }
        return ProxyGroup(
            name = group.name,
            type = group.type,
            proxies = sorted,
            now = group.now,
            icon = group.icon,
            hidden = group.hidden,
        )
    }

    /**
     * Reads a response body with a byte budget. A remote controller is user-supplied, and `/configs`, `/proxies` or
     * `/connections` could otherwise stream an unbounded payload into the app process.
     */
    private suspend fun HttpResponse.boundedText(limit: Long = MAX_BODY_BYTES): String {
        val declared = contentLength()
        if (declared != null && declared > limit) error("Controller response exceeds $limit bytes")
        val channel = bodyAsChannel()
        val output = ByteArrayOutputStream(declared?.coerceAtMost(limit)?.toInt() ?: 8192)
        val buffer = ByteArray(8192)
        var total = 0L
        while (true) {
            val read = channel.readAvailable(buffer, 0, buffer.size)
            if (read == -1) break
            if (read == 0) {
                yield()
                continue
            }
            total += read
            if (total > limit) error("Controller response exceeds $limit bytes")
            output.write(buffer, 0, read)
        }
        return output.toString(Charsets.UTF_8.name())
    }

    private companion object {
        const val CONNECT_TIMEOUT_MS = 5_000L
        const val REQUEST_TIMEOUT_MS = 10_000L
        const val LOCAL_GROUP_QUERY_TIMEOUT_MS = 1_000L
        const val TRAFFIC_SAMPLE_CACHE_NS = 500_000_000L
        const val MAX_BODY_BYTES = 16L * 1024 * 1024
        const val MAX_LINE_BYTES = 8 * 1024 * 1024

        const val PROVIDER_SNAPSHOT_WAIT_MS = 400L
        const val PROVIDER_DELAY_OWNER_WAIT_MS = 5_000L
        const val PROVIDER_SNAPSHOT_CACHE_NS = 5_000_000_000L
        const val PROVIDER_LIST_CACHE_NS = 10_000_000_000L
        const val LOCAL_BASE_URL = "http://localhost"
        const val LOCAL_ENDPOINT_KEY = "local"
        const val REMOTE_NONE_KEY = "remote:none"

        val delayQuery =
            mapOf(
                "url" to "https://www.gstatic.com/generate_204",
                "timeout" to "5000",
            )
        val LOG_QUERY = mapOf("level" to "debug")
        val CONNECTIONS_QUERY = mapOf("interval" to "1000")
    }
}

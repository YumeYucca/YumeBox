'use strict';
'require view';
'require fs';
'require rpc';
'require request';

const service = 'yumebox';
const get = rpc.declare({ object: 'uci', method: 'get', params: [ 'config', 'section' ], reject: true });
const set = rpc.declare({ object: 'uci', method: 'set', params: [ 'config', 'section', 'values' ], reject: true });
const commit = rpc.declare({ object: 'uci', method: 'commit', params: [ 'config' ], reject: true });
const list = rpc.declare({ object: 'rc', method: 'list', params: [ 'name' ], reject: true });

async function pickFile(overrides = false) {
	const input = document.createElement('input');
	input.type = 'file';
	input.accept = overrides ? '.yaml,.yml,.js' : '.yaml,.yml';
	input.multiple = overrides;
	const file = await new Promise(resolve => {
		input.onchange = () => resolve(overrides ? Array.from(input.files) : input.files[0]);
		input.oncancel = () => resolve(null);
		input.click();
	});
	return file;
}

async function upload(file) {
	if (!file.size || file.size > 8388608)
		throw new Error('Invalid file size');

	const data = new FormData();
	data.append('sessionid', rpc.getSessionID());
	data.append('filename', '/etc/yumebox/upload.yaml');
	data.append('filedata', file);
	const response = await request.post(`${L.env.cgi_base}/cgi-upload`, data);
	const reply = response.json();
	if (!response.ok || reply.failure || reply.size !== file.size)
		throw new Error('Upload failed');
	return true;
}

// Keep the LuCI session in this window. Only the local, same-origin MyGo
// frame uses this bridge; no credentials are passed in the panel URL.
async function api(path, fields = {}) {
	const response = await fetch(location.pathname, {
		method: 'POST', credentials: 'same-origin', redirect: 'error',
		body: new URLSearchParams({ api: '1', token: L.env.token, method: 'GET', path, ...fields })
	});
	if (!response.ok)
		throw new Error('Local service unavailable');
	const result = await response.json();
	if (result?.error && /^YB_[A-Z_]+$/.test(result.error))
		throw new Error(result.error);
	return result;
}

async function profileAction(action, settings) {
	const fields = { method: 'PROFILE', action, id: settings.id, name: settings.name, source: settings.subscription };
	// Existing library entries can be validated and selected in one locked
	// request. Older LuCI templates still return a two-step preview.
	if (action === 'select')
		fields.direct = '1';
	if (action === 'upload') {
		const file = await pickFile();
		if (!file)
			return null;
		fields.name = file.name.replace(/\.ya?ml$/i, '') || file.name;
		await upload(file);
	}
	if (action === 'save_file')
		await upload(new File([settings.content], 'profile.yaml', { type: 'application/yaml' }));
	const changesProfile = ['select', 'update', 'save_file'].includes(action);
	const saved = changesProfile ? (await get(service, 'main')).values : null;
	let result = await api('/library', fields);
	if (result.preview) {
		const plan = result.preview;
		if (!plan.revision || !saved)
			throw new Error('YB_STALE');
		result = await api('/library', { ...fields, review: plan.revision });
	}
	if (action === 'read' || action === 'details')
		return result;
	if (saved && settings.id === result.Active) {
		const finish = action => api('/library', { method: 'PROFILE', action, id: result.revision });
		try {
			if (saved.enabled === '1' && !(result.unchanged && (await list(service))[service]?.running))
				await apply(saved);
		} catch (err) {
			if (result.revision) {
				try {
					await finish('rollback');
					await apply(saved);
				} catch (_) {
					throw new Error('YB_ROLLBACK');
				}
			}
			throw err;
		}
		if (result.revision)
			result = await finish('confirm');
	}
	return state(result);
}

function intercepts(values) {
	return values.proxy_enabled === '1' &&
		(['redirect', 'tproxy'].includes(values.tcp_mode || 'tproxy') || (values.udp_mode || 'tproxy') === 'tproxy');
}

async function state(library) {
	const [ { values }, services, profile, source ] = await Promise.all([
		get(service, 'main'), list(service), library || api('/status'), api('/preview').catch(() => ({}))
	]);
	const config = services[service]?.running ? await api('/configs').catch(() => null) : null;
	const running = !!config;
	const tun = values.tun_enabled || 'auto';
	return {
		tunActive: !!config?.tun?.enable, profileTun: source?.tun_enabled === true,
		proxyActive: running && intercepts(values) && await api('/routing').then(v => v.ready).catch(() => false),
		proxyEnabled: values.proxy_enabled || '0',
		writable: !!L.hasViewPermission(), running,
		defaultOverride: profile.defaultOverride,
		overrides: profile.overrides,
		library: profile, configured: profile.configured, enabled: values.enabled === '1',
		tun, allowLAN: values.allow_lan || 'auto', port: values.mixed_port || '',
		tunRoute: values.tun_auto_route || 'auto', redirect: values.tun_auto_redirect || 'auto',
		detect: values.tun_auto_detect || 'auto', bind: values.bind_address || '',
		include: values.tun_include_interface || '', exclude: values.tun_exclude_interface || '',
		tcpMode: values.tcp_mode || 'tproxy', udpMode: values.udp_mode || 'tproxy',
		routerProxy: values.router_proxy || '1', lanProxy: values.lan_proxy || '1',
		ipv6Proxy: values.ipv6_proxy || 'auto',
		httpPort: values.http_port || '', socksPort: values.socks_port || '',
		redirPort: values.redir_port || '', tproxyPort: values.tproxy_port || '',
		stack: values.tun_stack || 'auto', device: values.tun_device || '', mtu: values.tun_mtu || '',
		strictRoute: values.tun_strict_route || 'auto', dnsHijack: values.tun_dns_hijack || '',
		routeExclude: values.tun_route_exclude || ''
	};
}

function networkValues(settings) {
	const values = { tun_enabled: settings.tun, allow_lan: settings.allowLAN, mixed_port: settings.port };
	// An older cached panel cannot edit the new fields.
	if (settings.tcpMode != null)
		Object.assign(values, {
			proxy_enabled: settings.proxyEnabled,
			tcp_mode: settings.tcpMode, udp_mode: settings.udpMode,
			router_proxy: settings.routerProxy, lan_proxy: settings.lanProxy,
			ipv6_proxy: settings.ipv6Proxy,
			http_port: settings.httpPort, socks_port: settings.socksPort,
			redir_port: settings.redirPort, tproxy_port: settings.tproxyPort,
			tun_auto_route: settings.tunRoute, tun_auto_redirect: settings.redirect, tun_auto_detect: settings.detect,
			tun_include_interface: settings.include, tun_exclude_interface: settings.exclude, bind_address: settings.bind
		});
	if (settings.stack != null)
		Object.assign(values, {
			tun_stack: settings.stack, tun_device: settings.device, tun_mtu: settings.mtu,
			tun_strict_route: settings.strictRoute, tun_dns_hijack: settings.dnsHijack,
			tun_route_exclude: settings.routeExclude
		});
	return values;
}

async function reload(action) {
	const result = await fs.exec('/etc/init.d/yumebox', [ action ]);
	if (result.code !== 0) {
		const reason = (result.stderr || '').match(/YB_[A-Z_]+/);
		throw new Error(reason ? reason[0] : 'Service action failed');
	}
}

// A transparent listener must never leave a TUN device active.
function matchesTunnel(active, saved) {
	if (intercepts(saved) || saved.tun_enabled === '0') return !active?.enable;
	if (!active?.enable) return saved.tun_enabled !== '1';
	const flag = (key, value) => !value || value === 'auto' || !!active[key] === (value === '1');
	// The controller can reorder interface and prefix lists.
	const list = (key, value) => !value || [...(active[key] || [])].sort().join(',') ===
		(value === '[]' ? '' : value.split(',').sort().join(','));
	return flag('auto-route', saved.tun_auto_route) &&
		flag('auto-redirect', saved.tun_auto_redirect) &&
		flag('auto-detect-interface', saved.tun_auto_detect) &&
		flag('strict-route', saved.tun_strict_route) &&
		list('include-interface', saved.tun_include_interface) &&
		list('exclude-interface', saved.tun_exclude_interface) &&
		list('dns-hijack', saved.tun_dns_hijack) &&
		list('route-exclude-address', saved.tun_route_exclude) &&
		(!saved.tun_device || active.device === saved.tun_device) &&
		(!saved.tun_mtu || active.mtu === Number(saved.tun_mtu)) &&
		(!saved.tun_stack || saved.tun_stack === 'auto' || active.stack?.toLowerCase() === saved.tun_stack);
}
function matchesListeners(config, saved) {
	return (!saved.http_port || config.port === Number(saved.http_port)) &&
		(!saved.socks_port || config['socks-port'] === Number(saved.socks_port)) &&
		(!saved.mixed_port || config['mixed-port'] === Number(saved.mixed_port)) &&
		(!saved.allow_lan || saved.allow_lan === 'auto' || config['allow-lan'] === (saved.allow_lan === '1')) &&
		(!saved.bind_address || !config['allow-lan'] || config['bind-address'] === saved.bind_address);
}

async function apply(saved, reloadService = true) {
	const enabled = saved.enabled === '1', tun = saved.tun_enabled;
	if (reloadService)
		await reload('reload');
	// Poll quickly on normal reloads and allow slow routers time to create
	// the device, load providers and apply fw4 rules on a cold start.
	const attempts = enabled && (tun === '1' || intercepts(saved)) ? 48 : 24;
	for (let i = 0; i < attempts; i++) {
		await new Promise(resolve => setTimeout(resolve, i < 24 ? 250 : 1000));
		const services = await list(service);
		if (!!services[service]?.running !== enabled)
			continue;
		if (enabled) {
			try {
				const config = await api('/configs');
				if (!matchesListeners(config, saved))
					continue;
				if (!matchesTunnel(config.tun, saved))
					continue;
				if ((intercepts(saved) || (config.tun?.enable && config.tun['auto-route'])) &&
					!(await api('/routing')).ready)
					continue;
			} catch (_) { continue; }
		}
		return;
	}
	throw new Error('Service not ready');
}

// Request an authoritative preview before touching UCI. The second call
// regenerates it under the library lock and rejects a stale revision.
async function router(action, settings) {
	if (action === 'status')
		return state();
	if (!L.hasViewPermission())
		throw new Error('Read only');
	if (action === 'override_builtin' || action === 'override_url')
		return api('/library', {method: 'PROFILE', action, name: settings.name, source: settings.subscription});
	if (action === 'override_import') {
		const files = await pickFile(true);
		if (!files?.length) return null;
		if (files.some(f => !f.size || f.size > 262144 || !/\.(js|ya?ml)$/i.test(f.name)) ||
		    files.reduce((total, f) => total + f.size, 0) > 524288)
			throw new Error('YB_OVERRIDE');
		const entries = await Promise.all(files.map(async f => ({
			name: f.name, content: new TextDecoder('utf-8', {fatal: true}).decode(await f.arrayBuffer())
		})));
		return {content: JSON.stringify(entries)};
	}
	if (action === 'override_save' || action === 'override_library') {
		const { values } = await get(service, 'main');
		const change = (body, previous) => api('/library', { method: 'PROFILE', action, body, previous, id: settings.id || '' });
		await change(settings.content, settings.previousOverride);
		if (values.enabled === '1' && settings.content !== settings.previousOverride) {
			try {
				await apply(values, false);
			} catch (err) {
				try {
					await change(settings.previousOverride, settings.content);
					await apply((await get(service, 'main')).values, false);
				} catch (failure) {
					throw new Error(failure.message === 'YB_STALE' ? 'YB_STALE' : 'YB_ROLLBACK');
				}
				throw err;
			}
		}
		return state();
	}
	if (['upload', 'subscribe', 'update', 'select', 'delete', 'details', 'edit', 'read', 'save_file'].includes(action))
		return profileAction(action, settings);
	const before = await state();
	const previous = { ...networkValues(before), enabled: before.enabled ? '1' : '0' };
	let values;
	switch (action) {
	case 'start': values = { enabled: '1' }; break;
	case 'stop': values = { enabled: '0' }; break;
	case 'tun': values = { tun_enabled: settings.tun }; break;
	case 'proxy': values = { proxy_enabled: settings.proxyEnabled }; break;
	case 'save': values = networkValues(settings); break;
	default: throw new Error('Unknown action');
	}
	// Switch modes in a single revision so rollback restores both switches.
	if (values.proxy_enabled === '1' && values.tun_enabled !== 'auto')
		values.tun_enabled = '0';
	else if (values.tun_enabled === '1')
		values.proxy_enabled = '0';
	else if (action === 'proxy' && before.proxyEnabled === '1')
		values.tun_enabled = '0';
	let rollback;
	if (action === 'stop') {
		// An invalid profile must never prevent stopping the service.
		await set(service, 'main', values);
		await commit(service);
	} else {
		const request = { method: 'NETWORK', body: JSON.stringify(values) };
		const plan = await api('/preview', request);
		if (!plan.revision)
			throw new Error('YB_STALE');
		rollback = (await api('/preview', { ...request, revision: plan.revision })).rollback;
	}
	try {
		await apply({ ...previous, ...values });
	} catch (err) {
		try {
			if (rollback) {
				const result = await api('/preview', { method: 'NETWORK', body: '{}', rollback });
				if (!result.restored)
					throw new Error('YB_ROLLBACK');
			} else {
				// Stop and older templates use the LuCI UCI API directly.
				const current = (await get(service, 'main')).values;
				const keys = Object.keys(values).filter(k => values[k] != null);
				const normalized = v => !v || v === 'auto' ? '' : v;
				if (keys.some(k => normalized(current[k]) !== normalized(values[k])))
					throw new Error('YB_STALE');
				await set(service, 'main', Object.fromEntries(keys.map(k => [k, previous[k]])));
				await commit(service);
			}
			await apply(previous);
		} catch (failure) {
			if (failure.message === 'YB_STALE')
				throw failure;
			throw new Error('YB_ROLLBACK');
		}
		throw err;
	}
	return state();
}

return view.extend({
	handleSaveApply: null,
	handleSave: null,
	handleReset: null,

	render: function() {
		window.yumeboxRouter = router;
		// LuCI changes its resource version after apk/opkg installs. The HTML
		// selects a hashed WASM file, so it must refresh on the same boundary.
		const version = encodeURIComponent(L.env.resource_version || Date.now());
		return E('iframe', { src: '/yumebox/?v=' + version, title: 'YumeBox' });
	}
});

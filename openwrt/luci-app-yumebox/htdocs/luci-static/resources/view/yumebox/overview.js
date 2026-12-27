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

async function pickFile() {
	const input = document.createElement('input');
	input.type = 'file';
	input.accept = '.yaml,.yml';
	const file = await new Promise(resolve => {
		input.onchange = () => resolve(input.files[0]);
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
	return response.json();
}

async function profileAction(action, settings) {
	const fields = { method: 'PROFILE', action, id: settings.id, name: settings.name, source: settings.subscription };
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
	const result = await api('/library', fields);
	if (action === 'read' || action === 'details')
		return result;
	if (saved && settings.id === result.Active) {
		const finish = action => api('/library', { method: 'PROFILE', action, id: result.revision });
		try {
			if (saved.enabled === '1')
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
			await finish('confirm');
	}
	return state();
}

function intercepts(values) {
	return values.proxy_enabled === '1' && (['redirect', 'tproxy'].includes(values.tcp_mode) || values.udp_mode === 'tproxy');
}

// A desktop profile may create the device without installing OpenWrt forwarding rules.
async function tunRouting(tun, setting) {
	if (!tun?.enable || !tun['auto-route'] || !tun['auto-redirect'])
		return false;
	// Profiles in pass-through mode may manage their own interfaces and tables.
	return setting !== '1' || (await api('/routing')).ready === true;
}

async function state() {
	const [ { values }, services, profile ] = await Promise.all([ get(service, 'main'), list(service), api('/status') ]);
	const config = services[service]?.running ? await api('/configs').catch(() => null) : null;
	const running = !!config;
	const tun = values.tun_enabled || 'auto';
	return {
		tunActive: tun === '1' && ['0', 'auto'].includes(values.tun_route)
			? !!config?.tun?.enable : await tunRouting(config?.tun, tun).catch(() => false),
		proxyActive: running && intercepts(values) && await api('/routing').then(v => v.ready).catch(() => false),
		proxyEnabled: values.proxy_enabled || '0',
		writable: !!L.hasViewPermission(), running,
		library: profile, configured: profile.configured, enabled: values.enabled === '1',
		tun, allowLAN: values.allow_lan || 'auto', port: values.mixed_port || '',
		tunRoute: values.tun_route || (tun === '1' ? '1' : 'auto'), storedRoute: values.tun_route || '',
		tcpMode: values.tcp_mode || 'off', udpMode: values.udp_mode || 'off',
		routerProxy: values.router_proxy || '1', lanProxy: values.lan_proxy || '1',
		ipv4Proxy: values.ipv4_proxy || '1', ipv6Proxy: values.ipv6_proxy || 'auto',
		httpPort: values.http_port || '', socksPort: values.socks_port || '',
		redirPort: values.redir_port || '', tproxyPort: values.tproxy_port || '',
		stack: values.tun_stack || 'auto', device: values.tun_device || '', mtu: values.tun_mtu || '',
		strictRoute: values.tun_strict_route || 'auto', dnsHijack: values.tun_dns_hijack || '',
		routeExclude: values.tun_route_exclude || ''
	};
}

function networkValues(settings, includeTunnel) {
	const values = { tun_enabled: settings.tun, allow_lan: settings.allowLAN, mixed_port: settings.port };
	// An older cached panel cannot edit the new fields.
	if (settings.tcpMode != null)
		Object.assign(values, {
			proxy_enabled: settings.proxyEnabled,
			tcp_mode: settings.tcpMode, udp_mode: settings.udpMode,
			router_proxy: settings.routerProxy, lan_proxy: settings.lanProxy,
			ipv4_proxy: settings.ipv4Proxy, ipv6_proxy: settings.ipv6Proxy,
			http_port: settings.httpPort, socks_port: settings.socksPort,
			redir_port: settings.redirPort, tproxy_port: settings.tproxyPort,
			tun_route: settings.tunRoute
		});
	if (includeTunnel)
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

// A live TUN from the previous instance can still answer during a settings change.
function matchesTunnel(active, saved) {
	return (!saved.tun_device || active.device === saved.tun_device) &&
		(!saved.tun_mtu || active.mtu === Number(saved.tun_mtu)) &&
		(!saved.tun_stack || saved.tun_stack === 'auto' || active.stack?.toLowerCase() === saved.tun_stack) &&
		(!saved.tun_dns_hijack || active['dns-hijack']?.join(',') === saved.tun_dns_hijack) &&
		(!saved.tun_route_exclude || active['route-exclude-address']?.join(',') === saved.tun_route_exclude) &&
		(!saved.tun_strict_route || saved.tun_strict_route === 'auto' || !!active['strict-route'] === (saved.tun_strict_route === '1'));
}

function matchesListeners(config, saved) {
	return (!saved.http_port || config.port === Number(saved.http_port)) &&
		(!saved.socks_port || config['socks-port'] === Number(saved.socks_port)) &&
		(!saved.mixed_port || config['mixed-port'] === Number(saved.mixed_port)) &&
		(!saved.allow_lan || saved.allow_lan === 'auto' || config['allow-lan'] === (saved.allow_lan === '1'));
}

async function apply(saved) {
	const enabled = saved.enabled === '1', tun = saved.tun_enabled;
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
				if (intercepts(saved) && !(await api('/routing')).ready)
					continue;
				// procd can still be serving the previous instance during a reload.
				if (tun === '1' || tun === '0') {
					const applied = tun === '0' ? config.tun?.enable === false
						: saved.tun_route === 'auto' ? config.tun?.enable
						: saved.tun_route === '0' ? config.tun?.enable && !config.tun['auto-route'] && !config.tun['auto-redirect']
						: await tunRouting(config.tun, tun);
					if (!applied || (tun === '1' && !matchesTunnel(config.tun, saved)))
						continue;
				}
			} catch (_) { continue; }
		}
		return;
	}
	throw new Error('Service not ready');
}

async function router(action, settings) {
	if (action === 'status')
		return state();
	if (!L.hasViewPermission())
		throw new Error('Read only');

	if (['upload', 'subscribe', 'update', 'select', 'delete', 'details', 'edit', 'read', 'save_file'].includes(action))
		return profileAction(action, settings);
	const before = await state();
	if (!['start', 'stop', 'save', 'tun', 'proxy'].includes(action))
		throw new Error('Unknown action');

	// Power controls must not save an unfinished subscription or network edit.
	const enabled = action === 'start' || (action !== 'stop' && before.enabled);
	const includeTunnel = action === 'save' && settings.tun === '1' && settings.stack != null;
	if (action === 'tun' && settings.tun === '1' && before.proxyEnabled === '1')
		throw new Error('YB_TUN_CONFLICT');
	if (action === 'proxy' && (!['0', '1'].includes(settings.proxyEnabled) ||
		(before.tcpMode === 'off' && before.udpMode === 'off')))
		throw new Error('Invalid interception control');
	const values = action === 'proxy' ? { proxy_enabled: settings.proxyEnabled }
		: action === 'tun' ? { tun_enabled: settings.tun } : action === 'save'
		? networkValues(settings, includeTunnel) : { enabled: enabled ? '1' : '0' };
	const previous = { ...networkValues(before, true), enabled: before.enabled ? '1' : '0' };
	previous.tun_route = before.storedRoute;
	try {
		await set(service, 'main', values);
		await commit(service);
		await apply({ ...previous, ...values });
	} catch (err) {
		try {
			await set(service, 'main', Object.fromEntries(Object.keys(values).map(k => [k, previous[k]])));
			await commit(service);
			await apply(previous);
		} catch (_) {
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
		return E('iframe', { src: '/yumebox/', title: 'YumeBox' });
	}
});

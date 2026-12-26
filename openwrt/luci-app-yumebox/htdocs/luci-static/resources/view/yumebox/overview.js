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

async function upload() {
	const input = document.createElement('input');
	input.type = 'file';
	input.accept = '.yaml,.yml';
	const file = await new Promise(resolve => {
		input.onchange = () => resolve(input.files[0]);
		input.oncancel = () => resolve(null);
		input.click();
	});
	if (!file)
		return false;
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
async function api(path) {
	const response = await fetch(location.pathname, {
		method: 'POST', credentials: 'same-origin', redirect: 'error',
		body: new URLSearchParams({ api: '1', token: L.env.token, method: 'GET', path })
	});
	if (!response.ok)
		throw new Error('Local service unavailable');
	return response.json();
}

async function state() {
	const [ { values }, services, profile ] = await Promise.all([ get(service, 'main'), list(service), api('/status') ]);
	const running = !!services[service]?.running;
	const config = running ? await api('/configs').catch(() => null) : null;
	return {
		tunActive: !!config?.tun?.enable,
		writable: !!L.hasViewPermission(), running,
		configured: profile.configured, enabled: values.enabled === '1', subscription: values.subscription || '',
		tun: values.tun_enabled || 'auto', allowLAN: values.allow_lan || 'auto', port: values.mixed_port || ''
	};
}

async function reload(action) {
	const result = await fs.exec('/etc/init.d/yumebox', [ action ]);
	if (result.code !== 0)
		throw new Error('Service action failed');
}

async function waitForService(enabled) {
	for (let i = 0; i < 24; i++) {
		await new Promise(resolve => setTimeout(resolve, 250));
		const services = await list(service);
		if (!!services[service]?.running !== enabled)
			continue;
		if (enabled) {
			try { await api('/version'); } catch (_) { continue; }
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

	const before = await state();
	if (action === 'import_profile' || action === 'update_subscription') {
		if (action === 'import_profile' && !await upload())
			return null;
		await reload(action);
		if (before.enabled)
			await waitForService(true);
		return state();
	}
	if (!['start', 'stop', 'save', 'tun'].includes(action))
		throw new Error('Unknown action');

	// Power controls must not save an unfinished subscription or network edit.
	const enabled = action === 'start' || (action !== 'stop' && before.enabled);
	const values = action === 'tun' ? { tun_enabled: settings.tun } : action === 'save' ? {
		tun_enabled: settings.tun, allow_lan: settings.allowLAN,
		mixed_port: settings.port, subscription: settings.subscription
	} : { enabled: enabled ? '1' : '0' };
	await set(service, 'main', values);
	await commit(service);
	try {
		await reload('reload');
		await waitForService(enabled);
	} catch (err) {
		const restore = action === 'tun' ? { tun_enabled: before.tun } : action === 'save' ? {
			tun_enabled: before.tun, allow_lan: before.allowLAN,
			mixed_port: before.port, subscription: before.subscription
		} : { enabled: before.enabled ? '1' : '0' };
		await set(service, 'main', restore);
		await commit(service);
		await reload('reload');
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

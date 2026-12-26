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
async function router(action, enabled, subscription, network) {
	const writable = L.hasViewPermission();
	if (action !== 'status' && !writable)
		throw new Error('Read only');

	if (action === 'save') {
		await set(service, 'main', {
			enabled: enabled ? '1' : '0', subscription,
			tun_enabled: network.tun, allow_lan: network.allowLAN, mixed_port: network.port
		});
		await commit(service);
		action = 'reload';
	}
	if (action === 'import_profile' && !await upload())
		return null;
	if (['reload', 'import_profile', 'update_subscription'].includes(action)) {
		const result = await fs.exec('/etc/init.d/yumebox', [ action ]);
		if (result.code !== 0)
			throw new Error('Service action failed');
	}

	const [ { values }, services ] = await Promise.all([ get(service, 'main'), list(service) ]);
	return {
		writable, running: services[service].running,
		enabled: values.enabled === '1', subscription: values.subscription || '',
		tun: values.tun_enabled || 'auto', allowLAN: values.allow_lan || 'auto', port: values.mixed_port || ''
	};
}

return view.extend({
	handleSaveApply: null,
	handleSave: null,
	handleReset: null,

	render: function() {
		const url = new URL(location.href);
		if (!url.searchParams.has('panel')) {
			url.searchParams.set('panel', '1');
			return E('a', {
				class: 'btn cbi-button cbi-button-action', href: url.href,
				target: '_blank', rel: 'noopener noreferrer'
			}, _('打开 YumeBox 面板'));
		}

		window.yumeboxRouter = router;
		document.title = 'YumeBox · OpenWrt';
		return E('iframe', {
			src: '/yumebox/', title: 'YumeBox',
			style: 'position:fixed;inset:0;width:100%;height:100%;border:0;z-index:2147483647;background:Canvas'
		});
	}
});

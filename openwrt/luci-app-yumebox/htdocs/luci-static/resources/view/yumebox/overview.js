'use strict';
'require view';
'require form';
'require fs';
'require rpc';
'require ui';

const service = 'yumebox';
const section = 'main';
const initScript = '/etc/init.d/yumebox';
const uploadPath = '/etc/yumebox/upload.yaml';
const defaultNetwork = 'lan';
const controllerPort = 9090;
const ubusNotFound = 4;

const callRcList = rpc.declare({
	object: 'rc',
	method: 'list',
	params: [ 'name' ],
	reject: true
});

const callNetworkDump = rpc.declare({
	object: 'network.interface',
	method: 'dump',
	expect: { 'interface': [] },
	reject: true
});

const callUciGet = rpc.declare({
	object: 'uci',
	method: 'get',
	params: [ 'config', 'section', 'option' ]
});

const callUciChanges = rpc.declare({
	object: 'uci',
	method: 'changes',
	params: [ 'config' ],
	reject: true
});

function isLocalNetwork(name) {
	return typeof(name) === 'string' && /^[A-Za-z0-9_]+$/.test(name) &&
		!['wan', 'wan6', 'loopback'].includes(name);
}

function isPrivateAddress(address) {
	if (typeof(address) !== 'string' || !/^\d{1,3}(\.\d{1,3}){3}$/.test(address))
		return false;

	const octets = address.split('.').map(Number);
	return octets.every(n => n <= 255) && (octets[0] === 10 ||
		(octets[0] === 172 && octets[1] >= 16 && octets[1] <= 31) ||
		(octets[0] === 192 && octets[1] === 168));
}

const SecretValue = form.Value.extend({
	parse: function(sectionId) {
		const enabled = this.map.lookupOption('enabled', sectionId)?.[0];
		if (enabled?.formvalue(sectionId) === '1' && !this.formvalue(sectionId))
			return Promise.reject(new TypeError(_('启用服务前必须设置控制器密钥。')));

		return this.super('parse', sectionId);
	}
});

return view.extend({
	load: function() {
		return Promise.all([
			L.resolveDefault(callRcList(service), null),
			L.resolveDefault(callNetworkDump(), null),
			L.resolveDefault(callUciGet(service, section, 'network'), null),
			L.resolveDefault(callUciChanges(service), null)
		]);
	},

	renderStatus: function([ services, networks, setting, changes ]) {
		const running = services?.[service]?.running;
		L.dom.content(this.status, E('strong', running === true ? _('运行中') :
			running === false ? _('未运行') : _('无法读取运行状态')));

		// RPC UCI reads may include changes that were saved in LuCI but not applied.
		if (!Array.isArray(changes?.changes) || !networks ||
		    (typeof(setting?.value) !== 'string' && setting !== ubusNotFound)) {
			L.dom.content(this.address, _('无法读取控制器地址。'));
			return;
		}

		if (changes.changes.some(change => change[1] === section &&
		    (change.length < 3 || change[0] === 'rename' || change[2] === 'network'))) {
			L.dom.content(this.address, _('网络设置尚未应用，请先保存并应用。'));
			return;
		}

		const name = setting === ubusNotFound ? defaultNetwork : setting.value;
		const iface = isLocalNetwork(name) ? networks.find(net => net.interface === name) : null;
		const ip = iface?.['ipv4-address']?.[0]?.address;
		if (!isPrivateAddress(ip)) {
			L.dom.content(this.address, _('已应用的网络没有可用的私有 IPv4 地址。'));
			return;
		}

		const controller = `http://${ip}:${controllerPort}`;
		L.dom.content(this.address, [ E('code', controller), ' ', running === true ? E('a', {
			href: `${controller}/ui/`, target: '_blank', rel: 'noopener noreferrer'
		}, _('打开 MyGo 面板')) : '' ]);
	},

	runAction: async function(action, success, failure) {
		try {
			if (action === 'import_profile') {
				try {
					await ui.uploadFile(uploadPath);
				}
				catch (err) {
					if (err.message !== _('Upload has been cancelled'))
						ui.addNotification(null, E('p', _('上传失败，未执行导入。')));
					return;
				}
			}

			if (action) {
				const result = await fs.exec(initScript, [ action ]);
				if (result.code !== 0)
					throw new Error('YumeBox action failed');

				ui.addNotification(null, E('p', success), 'info');
			}
		}
		catch (err) {
			// Do not echo command output, profile contents, or subscription credentials.
			ui.addNotification(null, E('p', failure));
		}
		finally {
			this.renderStatus(await this.load());
		}
	},

	render: function(data) {
		const map = new form.Map(service);
		const s = map.section(form.NamedSection, section, 'settings', _('服务设置'));
		let o;

		o = s.option(form.Flag, 'enabled', _('启用服务'), _('默认关闭。启用前请设置密钥，并先上传配置或更新订阅。'));
		o.default = '0';
		o.rmempty = false;

		o = s.option(SecretValue, 'secret', _('控制器密钥'),
			_('启用前必填，16–128 位，只允许 ASCII 字母、数字和 . _ ~ -。在 MyGo 内填写，不要放进网址。'));
		o.password = true;
		o.validate = (sectionId, value) => !value ||
			(value.length >= 16 && value.length <= 128 && !/[^A-Za-z0-9._~-]/.test(value)) || _('密钥格式不符。');

		o = s.option(form.ListValue, 'network', _('局域网接口'),
			_('控制器和显式代理只监听该逻辑网络的私有 IPv4 地址。不能选择 WAN 或回环接口。'));
		o.default = defaultNetwork;
		o.rmempty = false;
		const names = new Set((data[1] || []).map(net => net.interface).filter(isLocalNetwork));
		const configuredNetwork = data[2]?.value;
		if (isLocalNetwork(configuredNetwork))
			names.add(configuredNetwork);
		names.add(defaultNetwork);
		for (const name of Array.from(names).sort())
			o.value(name);

		o = s.option(form.Value, 'mixed_port', _('显式代理端口'), _('同一端口提供 HTTP 和 SOCKS 代理；默认 7890。'));
		o.default = '7890';
		o.rmempty = false;
		o.datatype = 'range(1024,65535)';
		o.validate = (sectionId, value) => (/^[1-9][0-9]{3,4}$/.test(value) &&
			Number(value) !== controllerPort) || _('请输入 1024–65535 间的整数，不能使用保留端口 9090。');

		o = s.option(form.Flag, 'tun', _('启用 TUN'),
			_('默认关闭，不接管流量。启用后会在选定网络上自动设置路由和流量重定向，可能与现有防火墙、路由或其他 VPN 冲突，甚至导致断网。'));
		o.default = '0';
		o.rmempty = false;

		o = s.option(form.Value, 'subscription', _('订阅链接'),
			_('可留空，仅支持 HTTPS。保存并应用后，再点击下方按钮下载；保存设置不会自动下载。'));
		o.password = true;
		o.validate = (sectionId, value) => {
			if (!value)
				return true;

			try {
				const url = new URL(value);
				if (value.startsWith('https://') && url.hostname && !/[\s"\\\x00-\x1F\x7F]/.test(value))
					return true;
			}
			catch (err) {
				// Invalid input is reported without including the URL.
			}
			return _('请输入有效的 HTTPS 订阅链接。');
		};

		this.status = E('span', { 'aria-live': 'polite' });
		this.address = E('span', { 'aria-live': 'polite' });
		this.renderStatus(data);

		const buttons = new Map();
		let busy = false;
		const canWrite = L.hasViewPermission();
		const button = (label, action, success, failure) => {
			const elem = E('button', {
				class: 'btn cbi-button cbi-button-action',
				type: 'button',
				click: async () => {
					if (busy)
						return;

					busy = true;
					buttons.forEach((needsWrite, btn) => { btn.disabled = true; });
					try {
						await this.runAction(action, success, failure);
					}
					finally {
						busy = false;
						buttons.forEach((needsWrite, btn) => { btn.disabled = needsWrite && !canWrite; });
					}
				}
			}, label);
			elem.disabled = action != null && !canWrite;
			buttons.set(elem, action != null);
			return elem;
		};

		const status = E('div', { class: 'cbi-section' }, [
			E('h3', _('运行状态')),
			E('p', [ this.status, ' ', button(_('刷新状态')) ]),
			E('p', [ _('控制器地址：'), this.address ]),
			E('p', _('MyGo 通过局域网 HTTP 访问，请仅在可信网络中使用。')),
			E('p', [
				button(_('启动／重载'), 'reload', _('已执行重载，请查看运行状态。'),
					_('启动或重载失败，请检查已应用的设置、已导入的配置及系统日志。')), ' ',
				button(_('停止'), 'stop', _('已停止服务。'), _('停止服务失败，请查看运行状态。'))
			]),
			E('p', _('停止不会修改启用设置。'))
		]);

		const profiles = E('div', { class: 'cbi-section' }, [
			E('h3', _('配置文件')),
			E('p', _('上传 YAML 配置（最大 8 MiB），或下载已应用的订阅。仅在验证后替换配置；已启用时会自动应用新配置。请只使用可信来源。')),
			E('p', [
				button(_('上传配置'), 'import_profile', _('配置已导入。'),
					_('导入配置失败，请检查文件大小、配置格式及已应用的设置。')), ' ',
				button(_('更新订阅'), 'update_subscription', _('订阅配置已更新。'),
					_('更新订阅失败，请检查已应用的 HTTPS 链接、网络连接和订阅内容。'))
			])
		]);

		return map.render().then(settings => E('div', [
			E('h2', 'YumeBox'),
			E('p', _('服务和配置文件操作只读取路由器上已应用的设置，不会使用表单中的修改。请先点击「保存并应用」，仅点击「保存」不会生效。')),
			status, settings, profiles
		]));
	}
});

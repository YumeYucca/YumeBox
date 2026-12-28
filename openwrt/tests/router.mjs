// Run with node --test openwrt/tests/router.mjs. Inject the LuCI modules
// used by the real view so no router, profile, or credentials are needed.
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { runInNewContext } from 'node:vm';

const source = readFileSync(new URL('../luci-app-yumebox/htdocs/luci-static/resources/view/yumebox/overview.js', import.meta.url), 'utf8');

function fixture({ ready = true, writable = true, redirect = true, profileTun = false, routing = true, active = {}, listeners = {}, revision, previewProfile = false, beforeCommit, unchanged = false, transactional = false } = {}) {
	const values = { enabled: '0', subscription: '', tun_enabled: 'auto' };
	const actions = [];
	const profiles = [], requests = [];
	let running = false;
	let undo;
	let defaultOverride = '';
	let overrides = '{}';
	const methods = {
		get: () => ({ values }),
		list: () => ({ yumebox: { running } }),
		set: (_, section, changes) => {
			assert.equal(section, 'main');
			Object.assign(values, changes);
		},
		commit: () => {}
	};
	const window = {};
	const env = { token: 'fixture' };
	const view = runInNewContext('(function(){' + source + '\n})()', {
		window, URLSearchParams,
		view: { extend: view => view }, E: (tag, attrs) => ({tag, ...attrs}),
		location: { pathname: '/panel' },
		L: { env, hasViewPermission: () => writable },
		rpc: { declare: ({ method }) => methods[method] },
		fs: { exec: (file, [action]) => {
			assert.equal(file, '/etc/init.d/yumebox');
			actions.push(action);
			running = values.enabled === '1';
			return { code: 0 };
		} },
		setTimeout: fn => fn(),
		fetch: async (url, options) => {
			assert.equal(url, '/panel');
			assert.equal(options.method, 'POST');
			assert.equal(options.credentials, 'same-origin');
			assert.equal(options.body.get('token'), 'fixture');
			const path = options.body.get('path');
			requests.push([path, options.body.get('direct')]);
			if (path === '/preview') {
				if (options.body.get('method') === 'GET')
					return {ok:true, json:()=>({tun_enabled:profileTun})};
				const rollback = options.body.get('rollback');
				if (rollback) {
					assert.equal(rollback, 'network-token');
					if (Object.keys(undo.after).some(key => values[key] !== undo.after[key]))
						return {ok:true, json:()=>({error:'YB_STALE'})};
					for (const [key, value] of Object.entries(undo.before)) {
						if (value == null) delete values[key];
						else values[key] = value;
					}
					return {ok:true, json:()=>({restored:true})};
				}
				const draft = JSON.parse(options.body.get('body'));
				const token = options.body.get('revision');
				if (token) beforeCommit?.(values);
				const plan = {revision: JSON.stringify([values, draft]), effective: {tun_enabled:profileTun}};
				if (token && token !== plan.revision)
					return {ok:true, json:()=>({error:'YB_STALE'})};
				if (token) {
					const pick = () => Object.fromEntries(Object.keys(draft).map(k => [k, values[k]]));
					const before = pick();
					for (const [key, value] of Object.entries(draft)) {
						if (!value || value === 'auto') delete values[key];
						else values[key] = value;
					}
					if (transactional) {
						undo = {before, after:pick()};
						plan.rollback = 'network-token';
					}
				}
				return {ok:true,json:()=>plan};
			}
			if (path === '/routing')
				return { ok: true, json: () => ({ ready: typeof routing === 'function' ? routing() : routing }) };
			if (path === '/configs') {
				const managed = values.tun_enabled === '1';
				const enable = values.proxy_enabled !== '1' && (managed || (profileTun && values.tun_enabled !== '0'));
				const route = enable && values.tun_auto_route !== '0';
				return { ok: typeof ready === 'function' ? ready(defaultOverride) : ready, json: () => ({
					port: Number(values.http_port || 0), 'socks-port': Number(values.socks_port || 0),
					'mixed-port': Number(values.mixed_port || 0), 'allow-lan': values.allow_lan === '1', ...listeners,
					tun: { enable, 'auto-route': route, 'auto-redirect': route && values.tun_auto_redirect==='1' && redirect,
						'dns-hijack': values.tun_dns_hijack?.split(','), 'route-exclude-address': values.tun_route_exclude?.split(','), ...active }
				}) };
			}
			if (path === '/library') {
				assert.equal(options.body.get('method'), 'PROFILE');
				if (options.body.get('action') === 'override_library') {
					if (options.body.get('previous') !== overrides)
						return {ok:true,json:()=>({error:'YB_STALE'})};
					overrides = options.body.get('body');
					return {ok:true,json:()=>({})};
				}
				if (options.body.get('action') === 'override_save') {
					if (options.body.get('previous') !== defaultOverride)
						return {ok:true,json:()=>({error:'YB_STALE'})};
					defaultOverride = options.body.get('body');
					return {ok:true,json:()=>({})};
				}
				if (previewProfile && ['update','select'].includes(options.body.get('action'))) {
					if (!options.body.get('review'))
						return {ok:true,json:()=>({preview:{revision:'candidate'}})};
					assert.equal(options.body.get('review'), 'candidate');
				}
				profiles.push([options.body.get('action'), options.body.get('id')]);
			}
			return { ok: true, json: () => ({ configured: true, Active: 'second', revision, unchanged, defaultOverride, overrides }) };
		}
	});
	const frame = version => {
		// Exercise the real render path with LuCI's package update timestamp.
		env.resource_version = version;
		return view.render();
	};
	view.render();
	const call = (action, settings = {}) => window.yumeboxRouter(action, settings);
	return { call, actions, values, profiles, requests, frame };
}

test('panel HTML is cached per LuCI package revision', () => {
	const { frame } = fixture();
	const old = frame('26.322-100');
	assert.equal(old.src, '/yumebox/?v=26.322-100');
	assert.equal(frame('26.322-100').src, old.src);
	assert.equal(frame('26.322-101').src, '/yumebox/?v=26.322-101');
	assert.match(frame(undefined).src, /^\/yumebox\/\?v=\d+$/);
});

test('power controls start and stop the local core without saving a draft', async () => {
	const { call, values, actions } = fixture();
	assert.equal((await call('status')).running, false);
	assert.equal((await call('start', { tun: '1', subscription: 'draft' })).running, true);
	assert.equal(values.subscription, '');
	assert.equal(values.tun_enabled, 'auto');
	assert.equal((await call('stop')).running, false);
	assert.deepEqual(actions, ['reload', 'reload']);
});

test('saving a default override rolls back on readiness failure and rejects stale edits', async () => {
	const { call } = fixture({ ready: patch => patch !== 'mode: direct' });
	await call('start');
	const result = await call('override_save', { content: 'mode: rule', previousOverride: '' });
	assert.equal(result.defaultOverride, 'mode: rule');
	await assert.rejects(call('override_save', { content: '', previousOverride: '' }), /YB_STALE/);
	await assert.rejects(call('override_save', { content: 'mode: direct', previousOverride: 'mode: rule' }), /Service not ready/);
	assert.equal((await call('status')).defaultOverride, 'mode: rule');
});

test('profile override changes use the previous library as a write guard', async () => {
	const { call } = fixture();
	const content = JSON.stringify({ Files: [], Chains: { second: [{ ID: 'builtin-add-direct-rules', Enabled: true }] } });
	const updated = await call('override_library', { id: 'second', content, previousOverride: '{}' });
	assert.equal(updated.overrides, content);
	await assert.rejects(call('override_library', { content: '{}', previousOverride: '{}' }), /YB_STALE/);
	assert.equal((await call('status')).overrides, content);
	await assert.rejects(fixture({ writable: false }).call('override_import'), /Read only/);
});

test('an unset TUN control follows the profile without managing routing', async () => {
	const { call, values } = fixture({ routing: false });
	delete values.tun_enabled;
	const status = await call('start');
	assert.equal(status.tun, 'auto');
	assert.equal(status.tunActive, false);
	assert.equal(values.tun_enabled, undefined);
});

test('explicit TUN waits for the firewall on a slow cold start', async () => {
	let polls = 0;
	const { call, values, actions } = fixture({ routing: () => ++polls > 30 });
	values.tun_enabled = '1';
	assert.equal((await call('start')).tunActive, true);
	assert.deepEqual(actions, ['reload']);
});

test('TUN device state is independent from automatic redirection', async () => {
	const { call } = fixture({ profileTun: true });
	assert.equal((await call('start')).tunActive, true);
	assert.equal((await call('tun', { tun: '1' })).tunActive, true);
});

test('TUN shortcut does not save unrelated drafts', async () => {
	const { call, values } = fixture();
	await call('start');
	assert.equal((await call('tun', { tun: '1', allowLAN: '1', port: '7890' })).tunActive, true);
	assert.equal(values.allow_lan, undefined);
	assert.equal(values.tun_auto_route, undefined);
	assert.equal(values.tun_auto_redirect, undefined);
	assert.equal(values.mixed_port, undefined);
	assert.equal((await call('tun', { tun: '0' })).tunActive, false);
});

const options = {
	tun: '1', allowLAN: 'auto', port: '', stack: 'mixed', device: 'yb0', mtu: '1400',
	strictRoute: '0', dnsHijack: 'any:53,tcp://any:53', routeExclude: '10.0.0.0/8,fc00::/7'
};

const intercept = {
	proxyEnabled: '1',
	tun: '0', tunRoute: 'auto', allowLAN: '0', port: '', tcpMode: 'tproxy', udpMode: 'tproxy',
	lanProxy: '1', routerProxy: '0', ipv6Proxy: 'auto',
	httpPort: '', socksPort: '', tproxyPort: '', redirPort: ''
};

test('TProxy works without TUN or opening manual proxy ports and clears overrides', async () => {
	const { call, values } = fixture();
	await call('start');
	const active = await call('save', {...intercept, ipv4Proxy: '0'});
	assert.equal('ipv4Proxy' in active, false);
	assert.equal('ipv4_proxy' in values, false);
	assert.equal(active.proxyActive, true);
	assert.equal(active.tunActive, false);
	for (const [key, expected] of Object.entries(intercept))
		assert.equal(active[key], expected);
	const tun = await call('tun', {tun:'1'});
	assert.equal(tun.tunActive, true);
	assert.equal(tun.proxyActive, false);
	assert.equal(values.proxy_enabled, '0');
	assert.equal((await call('proxy', {proxyEnabled: '0', tproxyPort: '9999'})).proxyActive, false);
	assert.equal(values.tproxy_port, undefined);
	assert.equal(values.udp_mode, 'tproxy');
	const proxy = await call('proxy', {proxyEnabled: '1'});
	assert.equal(proxy.proxyActive, true);
	assert.equal(proxy.tunActive, false);
	assert.equal(values.tun_enabled, '0');
	await call('save', {...intercept, tcpMode:'redirect', redirPort:'7891', tproxyPort:'7892'});
	assert.equal(values.redir_port, '7891');
	await call('save', intercept);
	assert.equal(values.redir_port, undefined);
	assert.equal(values.tproxy_port, undefined);
});

for (const transactional of [true, false])
test('a slow failed apply cannot undo a newer controller edit, transactional=' + transactional, async () => {
	const {call, values, actions} = fixture({transactional, routing: () => {
		// Another tab committed a new listener while we waited for routing.
		values.tproxy_port = '8099';
		return false;
	}});
	await call('start');
	await assert.rejects(call('save', {...intercept, tproxyPort:'7892'}), /YB_STALE/);
	assert.equal(values.tproxy_port, '8099');
	assert.deepEqual(actions, ['reload','reload']);
});

test('locked rollback restores missing options and leaves unrelated fields alone', async () => {
	const {call, values} = fixture({transactional:true, routing:false});
	await call('start');
	values.http_port = '8222';
	const before = {...values};
	await assert.rejects(call('save', {...intercept, tproxyPort:'7892', httpPort:''}), /not ready/);
	assert.deepEqual(values, before);
});

test('failed firewall verification rolls back both protocols and all inbound fields', async () => {
	const { call, values } = fixture({routing:false});
	await call('start');
	await assert.rejects(call('save', {...intercept, tproxyPort:'7892', httpPort:'8080'}), /not ready/);
	assert.equal(values.tcp_mode, 'tproxy');
	assert.equal(values.udp_mode, 'tproxy');
	assert.equal(values.tproxy_port, '');
	assert.equal(values.http_port, '');
	assert.equal(values.allow_lan, 'auto');
});

test('TUN options round-trip and only explicit saves change them', async () => {
	const { call, values } = fixture();
	const result = await call('save', options);
	for (const [key, value] of Object.entries(options))
		assert.equal(result[key], value);
	assert.equal(values.tun_mtu, '1400');
	await call('tun', { tun: '0', mtu: '1500' });
	await call('save', { ...options, tun: 'auto' });
	assert.equal(values.tun_mtu, '1400');
	const cleared = await call('save', { ...options, mtu: '', stack: 'auto', strictRoute: 'auto' });
	assert.equal(cleared.mtu, '');
	assert.equal(values.tun_mtu, undefined);
	assert.equal(cleared.stack, 'auto');
	assert.equal(cleared.strictRoute, 'auto');
});

test('save waits for the requested TUN parameters even when the old interface is ready', async () => {
	const active = { stack: 'Mixed', device: 'yb0', mtu: 1500 };
	const { call, values } = fixture({ active });
	values.tun_enabled = '1';
	await call('start');
	await assert.rejects(call('save', options), /not ready/);
	assert.equal(values.tun_mtu, '');
	active.mtu = 1400;
	assert.equal((await call('save', options)).mtu, '1400');
});

test('failure to enable TUN restores the complete previous parameter set', async () => {
	const { call, values } = fixture({ routing: false });
	await call('start');
	await assert.rejects(call('save', options), /not ready/);
	assert.equal(values.tun_enabled, 'auto');
	assert.equal(values.tun_stack, 'auto');
	assert.equal(values.tun_strict_route, 'auto');
	for (const key of ['tun_mtu', 'tun_device', 'tun_dns_hijack', 'tun_route_exclude'])
		assert.equal(values[key], '');
});

test('TUN rolls back when the API is ready but automatic redirection is missing', async () => {
	const { call, values, actions } = fixture({ redirect: false });
	values.tun_auto_redirect='1';
	await call('start');
	await assert.rejects(call('tun', { tun: '1' }), /not ready/);
	assert.equal(values.tun_enabled, 'auto');
	assert.deepEqual(actions, ['reload', 'reload', 'reload']);
});

test('missing routes fail apply but do not hide the actual TUN device', async () => {
	const { call, values } = fixture({ routing: false });
	await call('start');
	await assert.rejects(call('tun', { tun: '1' }), /not ready/);
	assert.equal(values.tun_enabled, 'auto');
	values.tun_enabled = '1';
	assert.equal((await call('status')).tunActive, true);
});

test('a running process without a ready local API rolls back', async () => {
	const { call, values, actions } = fixture({ ready: false });
	await assert.rejects(call('start'), /not ready/);
	assert.equal(values.enabled, '0');
	assert.deepEqual(actions, ['reload', 'reload']);
	assert.equal((await call('status')).running, false);
});

test('the shortcut preserves the chosen TUN routing policy in both directions', async () => {
	for (const route of ['0', 'auto', '1']) {
		const { call, values } = fixture();
		values.tun_enabled = '0';
		values.tun_auto_route = route;
		await call('start');
		assert.equal((await call('tun', {tun:'1'})).tunActive, true);
		assert.equal(values.tun_auto_route, route);
		assert.equal((await call('tun', {tun:'0'})).tunActive, false);
		assert.equal(values.tun_auto_route, route);
	}
});

test('a live controller with missing or stale listeners is not a successful apply', async () => {
	for (const key of ['mixed-port', 'socks-port', 'port', 'allow-lan']) {
		const { call, values } = fixture({listeners:{[key]: key === 'allow-lan' ? false : 0}});
		await call('start');
		await assert.rejects(call('save', {...intercept, proxyEnabled:'0', allowLAN:'1', port:'7890', httpPort:'7891', socksPort:'7892'}), /not ready/);
		assert.equal(values.mixed_port, '');
		assert.equal(values.allow_lan, 'auto');
	}
});

test('a stale TUN list prevents success and failed recovery is reported', async () => {
	for (const key of ['dns-hijack', 'route-exclude-address']) {
		const {call} = fixture({active:{stack:'Mixed',device:'yb0',mtu:1400,[key]:['old']}});
		await call('start');
		await assert.rejects(call('save', options), /not ready/);
	}
	const {call, values} = fixture({listeners:{port:0}});
	await call('start');
	values.http_port = '8080';
	await assert.rejects(call('save', {...intercept, httpPort:'8090'}), /YB_ROLLBACK/);
});

test('read-only sessions cannot start a service', async () => {
	const { call, actions } = fixture({ writable: false });
	await assert.rejects(call('start'), /Read only/);
	assert.deepEqual(actions, []);
});

test('one click applies a validated network change without a dialog', async () => {
	const {call, values, actions} = fixture();
	await call('save', intercept);
	assert.equal(values.proxy_enabled, '1');
	assert.deepEqual(actions, ['reload']);
});

test('concurrent changes still invalidate the pending network revision', async () => {
	const {call, values, actions} = fixture({beforeCommit: saved => { saved.mixed_port = '8080'; }});
	await assert.rejects(call('save', intercept), /YB_STALE/);
	assert.equal(values.mixed_port, '8080');
	assert.equal(values.proxy_enabled, undefined);
	assert.deepEqual(actions, []);
});

test('select requests one locked validation and uses the committed library', async () => {
	const {call, requests} = fixture();
	const result = await call('select', {id:'second'});
	assert.equal(result.library.Active, 'second');
	assert.deepEqual(requests.filter(([path]) => ['/library','/status'].includes(path)), [['/library','1']]);
});

test('identical profiles still change the active ID and confirm without reloading a running core', async () => {
	const {call, profiles, actions} = fixture({unchanged:true, revision:'token'});
	await call('start');
	const result = await call('select', {id:'second'});
	assert.equal(result.library.Active, 'second');
	assert.deepEqual(actions, ['reload']);
	assert.deepEqual(profiles, [['select','second'], ['confirm','token']]);
});

test('subscription updates and profile switches apply the staged revision directly', async () => {
	const {call, values, profiles, actions} = fixture({previewProfile:true});
	Object.assign(values,{tproxy_port:'7893',proxy_enabled:'1',tcp_mode:'tproxy',udp_mode:'tproxy'});
	await call('start');
	await call('update',{id:'second'});
	await call('select',{id:'second'});
	assert.equal(values.tproxy_port,'7893');
	assert.deepEqual(profiles,[['update','second'],['select','second']]);
	assert.deepEqual(actions,['reload','reload','reload']);
});

test('switching from inherited TUN preserves the dormant settings without re-enabling either mode', async () => {
	const {call, values, actions} = fixture({profileTun:true});
	Object.assign(values, {tun_auto_route:'1', tun_auto_redirect:'1', tun_auto_detect:'0', tproxy_port:'7893'});
	assert.equal((await call('start')).tunActive, true);
	const proxy = await call('proxy', {proxyEnabled:'1'});
	assert.equal(proxy.tunActive, false);
	assert.equal(proxy.proxyActive, true);
	assert.equal(proxy.profileTun, true);
	const off = await call('proxy', {proxyEnabled:'0'});
	assert.equal(off.proxyActive, false);
	assert.equal(off.tunActive, false);
	const tun = await call('tun', {tun:'1'});
	assert.equal(tun.tunActive, true);
	assert.equal(tun.proxyActive, false);
	assert.equal(values.tproxy_port, '7893');
	assert.equal(values.tun_auto_detect, '0');
	assert.equal(values.tun_auto_route, '1');
	assert.equal(values.tun_auto_redirect, '1');
	assert.deepEqual(actions, ['reload','reload','reload','reload']);
});

test('legacy dual-on payload is normalized and a stale TUN device prevents accepting interception', async () => {
	const {call, values} = fixture({active:{enable:true}});
	await call('tun', {tun:'1'});
	await call('start');
	await assert.rejects(call('proxy', {proxyEnabled:'1'}), /not ready/);
	assert.equal(values.tun_enabled, '1');
	assert.equal(values.proxy_enabled, '0');
	const legacy = fixture();
	const saved = await legacy.call('save', {...intercept,tun:'1'});
	assert.equal(saved.tun, '0');
	assert.equal(saved.proxyEnabled, '1');
});

test('failed TUN activation restores transparent routing and both mode switches', async () => {
	const {call, values} = fixture({active:{enable:false}});
	await call('save', intercept);
	await call('start');
	await assert.rejects(call('tun', {tun:'1'}), /not ready/);
	assert.equal(values.tun_enabled, '0');
	assert.equal(values.proxy_enabled, '1');
	assert.equal((await call('status')).proxyActive, true);
});

test('reset removes only global overrides and leaves interception choices intact', async () => {
	const {call, values} = fixture();
	await call('save', {...intercept, tproxyPort:'7893', tunRoute:'1', detect:'0', redirect:'1', include:'lo,br-lan'});
	assert.equal(values.tun_auto_detect,'0');
	const st = await call('save', {...intercept, tun:'auto', allowLAN:'auto', detect:'auto', redirect:'auto', include:''});
	for (const key of ['tun_enabled','tun_auto_route','tun_auto_redirect','tun_auto_detect','tun_include_interface','allow_lan','tproxy_port'])
		assert.equal(values[key], undefined);
	assert.equal(st.proxyEnabled, '1');
	assert.equal(st.tcpMode, 'tproxy');
	assert.equal(st.routerProxy, '0');
});

test('only updates to the selected profile reload a running service', async () => {
	const { call, actions, profiles } = fixture();
	await call('start');
	await call('update', { id: 'first' });
	assert.deepEqual(actions, ['reload']);
	await call('select', { id: 'second' });
	await call('update', { id: 'second' });
	assert.deepEqual(actions, ['reload', 'reload', 'reload']);
	assert.deepEqual(profiles, [['update', 'first'], ['select', 'second'], ['update', 'second']]);
	await call('stop');
	await call('select', { id: 'first' });
	assert.equal(actions.length, 4);
});

test('profile changes confirm only after the service is ready, otherwise undo and recheck', async () => {
	let healthy = true;
	const {call, profiles, actions} = fixture({revision:'token', ready:() => healthy || actions.length === 4});
	await call('start');
	await call('select', {id:'second'});
	healthy = false;
	await assert.rejects(call('update', {id:'second'}), /not ready/);
	assert.deepEqual(profiles, [['select','second'], ['confirm','token'], ['update','second'], ['rollback','token']]);
	assert.equal(actions.length, 4);
});

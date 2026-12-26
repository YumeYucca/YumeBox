// Run with node --test openwrt/tests/router.mjs. Inject the LuCI modules
// used by the real view so no router, profile, or credentials are needed.
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { runInNewContext } from 'node:vm';

const source = readFileSync(new URL('../luci-app-yumebox/htdocs/luci-static/resources/view/yumebox/overview.js', import.meta.url), 'utf8');

function fixture({ ready = true, writable = true, redirect = true, profileTun = false, routing = true, monitorOnly = false } = {}) {
	const values = { enabled: '0', subscription: '', tun_enabled: 'auto' };
	const actions = [];
	const profiles = [];
	let running = false;
	const methods = {
		get: () => ({ values }),
		list: () => ({ yumebox: { running: running || monitorOnly } }),
		set: (_, section, changes) => {
			assert.equal(section, 'main');
			Object.assign(values, changes);
		},
		commit: () => {}
	};
	const window = {};
	const view = runInNewContext('(function(){' + source + '\n})()', {
		window, URLSearchParams,
		view: { extend: view => view }, E: () => {},
		location: { pathname: '/panel' },
		L: { env: { token: 'fixture' }, hasViewPermission: () => writable },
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
			if (path === '/routing')
				return { ok: true, json: () => ({ ready: typeof routing === 'function' ? routing() : routing }) };
			if (path === '/configs') {
				if (monitorOnly)
					return { ok: false };
				const managed = (values.tun_enabled ?? '1') === '1';
				const enable = managed || (profileTun && values.tun_enabled === 'auto');
				return { ok: true, json: () => ({ tun: { enable, 'auto-route': enable, 'auto-redirect': managed && redirect } }) };
			}
			if (path === '/library') {
				assert.equal(options.body.get('method'), 'PROFILE');
				profiles.push([options.body.get('action'), options.body.get('id')]);
			}
			return { ok: path !== '/version' || ready, json: () => ({ configured: true, Active: 'second' }) };
		}
	});
	view.render();
	return { call: window.yumeboxRouter, actions, values, profiles };
}

test('power controls start and stop the local core without saving a draft', async () => {
	const { call, values, actions } = fixture();
	assert.equal((await call('status')).running, false);
	assert.equal((await call('start', { tun: '1', subscription: 'draft' })).running, true);
	assert.equal(values.subscription, '');
	assert.equal(values.tun_enabled, 'auto');
	assert.equal((await call('stop')).running, false);
	assert.deepEqual(actions, ['reload', 'reload']);
});

test('a running procd monitor cannot make a stopped core appear active', async () => {
	const { call } = fixture({ monitorOnly: true });
	const status = await call('status');
	assert.equal(status.running, false);
	assert.equal(status.tunActive, false);
});

test('upgrades without a TUN setting wait for managed routing on a slow cold start', async () => {
	let polls = 0;
	const { call, values, actions } = fixture({ routing: () => ++polls > 30 });
	delete values.tun_enabled;
	const status = await call('start');
	assert.equal(status.tun, '1');
	assert.equal(status.tunActive, true);
	assert.deepEqual(actions, ['reload']);
});

test('a profile with a TUN device alone does not light up the routing switch', async () => {
	const { call } = fixture({ profileTun: true });
	assert.equal((await call('start')).tunActive, false);
	assert.equal((await call('tun', { tun: '1' })).tunActive, true);
});

test('TUN applies LAN routing without opening proxy ports or saving drafts', async () => {
	const { call, values } = fixture();
	await call('start');
	assert.equal((await call('tun', { tun: '1', allowLAN: '1', port: '7890' })).tunActive, true);
	assert.equal(values.allow_lan, undefined);
	assert.equal(values.mixed_port, undefined);
	assert.equal((await call('tun', { tun: '0' })).tunActive, false);
});

test('TUN rolls back when the API is ready but automatic redirection is missing', async () => {
	const { call, values, actions } = fixture({ redirect: false });
	await call('start');
	await assert.rejects(call('tun', { tun: '1' }), /not ready/);
	assert.equal(values.tun_enabled, 'auto');
	assert.deepEqual(actions, ['reload', 'reload', 'reload']);
});

test('missing forwarding rules keep the switch off even if the core flags are enabled', async () => {
	const { call, values } = fixture({ routing: false });
	await call('start');
	await assert.rejects(call('tun', { tun: '1' }), /not ready/);
	assert.equal(values.tun_enabled, 'auto');
	values.tun_enabled = '1';
	assert.equal((await call('status')).tunActive, false);
});

test('a running process without a ready local API rolls back', async () => {
	const { call, values, actions } = fixture({ ready: false });
	await assert.rejects(call('start'), /not ready/);
	assert.equal(values.enabled, '0');
	assert.deepEqual(actions, ['reload', 'reload']);
	assert.equal((await call('status')).running, false);
});

test('read-only sessions cannot start a service', async () => {
	const { call, actions } = fixture({ writable: false });
	await assert.rejects(call('start'), /Read only/);
	assert.deepEqual(actions, []);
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

// SPDX-License-Identifier: GPL-2.0-or-later
// Lightweight regression checks without an OpenWrt browser session.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const {execFileSync} = require('node:child_process');
const root = path.join(__dirname, '../packaging/luci');
const views = path.join(root, 'htdocs/luci-static/resources/view/unifi-openwrt');
const acl = JSON.parse(fs.readFileSync(path.join(root, 'root/usr/share/rpcd/acl.d/luci-app-unifi-openwrt.json')));
const methods = JSON.parse(execFileSync('sh', [path.join(root, 'root/usr/libexec/rpcd/luci.unifi-openwrt'), 'list'], {encoding:'utf8'}));
assert.deepEqual(Object.keys(methods).sort(), ['diagnostics','logs','models','status']);
assert.deepEqual(Object.keys(acl['luci-app-unifi-openwrt'].read.ubus), ['luci.unifi-openwrt']);
assert.deepEqual(acl['luci-app-unifi-openwrt'].write, {uci:['unifi-openwrt']});

const values = {};
const form = {Map: function() { this.section = () => ({tab(){},taboption(tab, type, key){ const o={choices:[],value(k,v){this.choices.push([k,v]);}};values[key]=o;return o; }}); this.render = () => values; }};
const E = (tag, attrs, children) => ({tag,attrs,children});
const view = {extend: obj => obj};
String.prototype.format = function(s) { return this.replace('%s', String(s)); };
function make(name, response, fail=false) {
	const rpc = {declare: () => () => fail ? Promise.reject(new Error('test failure')) : Promise.resolve(response)};
	return new Function('view','form','rpc','E','_','poll','dom', fs.readFileSync(path.join(views,name+'.js'),'utf8'))(view,form,rpc,E,s=>s,{add(){}},{content(){}});
}
(async () => {
	const settings = make('settings', {text:'U7IW  UniFi AP-AC-In Wall  Wi-Fi 5  ng+na\nUHDIW  UniFi HD In Wall  Wi-Fi 5 ng+na\nU6IW  UniFi U6 In Wall  Wi-Fi 6 ng+na'});
	settings.render(await settings.load());
	assert.equal(values.model.choices.length,3);
	assert.ok(values.ssh_port && values.locate_beep && values.profile_caps && values.ft_verbose);
	const status = make('status', {status:JSON.stringify({running:true,adopted:true,updated:new Date().toISOString(),system_uptime_seconds:42})});
	const rendered = JSON.stringify(status.render(await status.load()));
	assert.match(rendered,/Running/); assert.match(rendered,/42 seconds/);
	const failed = make('status', {}, true);
	assert.match(JSON.stringify(failed.render(await failed.load())),/Cannot read runtime status/);
	const noStatus = make('status', {status:''});
	assert.match(JSON.stringify(noStatus.render(await noStatus.load())),/No runtime status/);
	const diag = make('diagnostics',{hardware:'test hardware',packages:'wpad-basic',preview:'PASS'});
	assert.match(JSON.stringify(diag.render(await diag.load())),/wpad-basic/);
	const logs = make('logs',{text:'test log'});
	assert.match(JSON.stringify(logs.render(await logs.load())),/test log/);
	console.log('LuCI view and RPC contract regression checks passed');
})().catch(err => { console.error(err); process.exitCode = 1; });

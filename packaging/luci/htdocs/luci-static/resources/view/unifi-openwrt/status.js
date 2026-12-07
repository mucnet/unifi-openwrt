'use strict';
'require view';
'require rpc';
'require poll';
'require dom';

function renderStatus(s) {
	if (s && s.error) return E('p', { 'class': 'alert-message warning' }, s.error);
	if (!s || !s.updated) return E('p', {}, _('No runtime status is available. Enable the daemon in Settings.'));
	var updated = Date.parse(s.updated), age = isNaN(updated) ? null : Math.max(0, Math.round((Date.now() - updated) / 1000));
	var stale = age === null || age > 60;
	var rows = [
		[_('Daemon'), stale ? _('Status is stale; check service') : (s.running ? _('Running (last reported)') : _('Stopped'))],
		[_('Adopted'), s.adopted ? _('Yes') : _('No')],
		[_('Provisioning enabled'), s.apply ? _('Yes') : _('Monitoring only')],
		[_('Provisioning phase'), String(s.provisioning || _('Unknown'))],
		[_('Proposed operations'), String(s.proposed_changes || 0)],
		[_('Last successful inform'), String(s.last_successful_inform || _('Unknown'))],
		[_('Consecutive inform errors'), String(s.consecutive_inform_errors || 0)],
		[_('System uptime'), typeof s.system_uptime_seconds === 'number' ? _('%s seconds').format(s.system_uptime_seconds) : _('Unknown')],
		[_('Available memory'), typeof s.mem_available_kib === 'number' ? _('%s KiB').format(s.mem_available_kib) : _('Unknown')],
		[_('Boot recovery'), s.recovery_ready ? _('Ready') : _('Unavailable or not reported')],
		[_('Rollback pending'), s.rollback_pending ? _('Yes — check provisioning') : _('No')],
		[_('Status age'), age === null ? _('Unknown') : _('%s seconds').format(age)]
	];
	return E('table', { 'class': 'table' }, rows.map(function(row) {
		return E('tr', { 'class': 'tr' }, [E('td', { 'class': 'td left' }, row[0]), E('td', { 'class': 'td left' }, row[1])]);
	}));
}

var callStatus = rpc.declare({ object: 'luci.unifi-openwrt', method: 'status', expect: { '': {} }, reject: true });

function readStatus() {
	return callStatus().then(function(result) {
		if (!result || typeof result.status !== 'string') return {error: _('Invalid response from the UniFi status RPC service.')};
		return result.status ? JSON.parse(result.status) : null;
	}).catch(function(err) { return {error: _('Cannot read runtime status: %s').format(String(err))}; });
}

return view.extend({
	load: readStatus,
	render: function(s) {
		var panel = E('div', {}, [renderStatus(s)]);
		poll.add(function() { return readStatus().then(function(next) { dom.content(panel, renderStatus(next)); }); }, 10);
		return E('div', {}, [E('h2', {}, _('UniFi OpenWrt status')),
			E('p', {}, _('Read-only local status. Controller configuration and adoption secrets are not exposed.')),
			panel]);
	},
	handleSave: null,
	handleSaveApply: null,
	handleReset: null
});

'use strict';
'require view';
'require rpc';
'require dom';

var read = rpc.declare({ object: 'luci.unifi-openwrt', method: 'logs', expect: { '': {} }, reject: true });
function fetchLogs() { return read().then(function(result) { return result.text || _('No matching log messages.'); }).catch(function(err) { return _('Log RPC failed: %s').format(String(err)); }); }

return view.extend({
	load: fetchLogs,
	render: function(text) {
		var output = E('pre', {style:'max-height:60vh;overflow:auto;white-space:pre-wrap;overflow-wrap:anywhere'}, text);
		return E('div', {}, [E('h2', {}, _('UniFi OpenWrt logs')),
			E('p', {}, _('Last 100 matching lines, limited to 16 KiB, from OpenWrt’s existing system log. No persistent log file is created. Review private identifiers before sharing.')),
			E('button', {'class':'btn cbi-button cbi-button-action', 'type':'button', 'click':function() { return fetchLogs().then(function(next) { dom.content(output, document.createTextNode(next)); }); }}, _('Refresh')),
			output]);
	},
	handleSave: null,
	handleSaveApply: null,
	handleReset: null
});

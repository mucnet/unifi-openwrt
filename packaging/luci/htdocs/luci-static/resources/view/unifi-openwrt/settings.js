'use strict';
'require view';
'require form';

return view.extend({
	render: function() {
		var m = new form.Map('unifi-openwrt', _('UniFi OpenWrt'),
			_('UniFi Network manages wireless and network settings. These options control local adoption and capabilities.'));
		var s = m.section(form.NamedSection, 'main', 'unifi', _('Local settings'));
		s.tab('general', _('General'));
		s.tab('features', _('Features'));
		s.tab('advanced', _('Advanced'));
		function flag(tab, key, title, description, initial) {
			var f = s.taboption(tab, form.Flag, key, title, description);
			f.default = initial ? '1' : '0'; f.rmempty = false;
			return f;
		}
		function value(tab, key, title, description, initial) {
			var f = s.taboption(tab, form.Value, key, title, description);
			if (initial != null) f.default = initial;
			return f;
		}
		flag('general', 'enabled', _('Enable daemon'), _('Allow this device to inform the UniFi controller.'), false);
		var u = value('general', 'inform_url', _('Inform URL'), _('Controller inform endpoint, including port and /inform.'), null);
		u.placeholder = 'http://192.0.2.1:8080/inform';
		u.rmempty = false;
		u.validate = function(section_id, v) {
			try { var url = new URL(v); return (url.protocol === 'http:' || url.protocol === 'https:') && url.hostname && !url.username && !url.password ? true : _('Enter an HTTP or HTTPS inform URL without credentials.'); }
			catch (e) { return _('Enter a valid inform URL.'); }
		};
		var model = value('general', 'model', _('Adopted model'), _('Existing adopted devices should retain their model. A different model may require adoption again.'), 'U7PG2');
		model.value('U7PG2', _('UniFi AP AC Pro (U7PG2)'));
		model.value('U7IW', _('UniFi AP AC In Wall (U7IW)'));
		model.value('UHDIW', _('UniFi AP HD In Wall (UHDIW)'));
		flag('general', 'apply', _('Apply controller settings'), _('Enable only after reviewing a successful provisioning preflight. This may reload Wi-Fi and networking. Monitoring works with this disabled.'), false);
		flag('features', 'apply_snmp', _('Manage SNMP independently'), _('Requires an installed SNMP agent and explicit controller credentials.'), false);
		flag('features', 'snmp_temperature', _('SNMP temperature extension'), _('Expose available hardware temperature sensors via the optional SNMP extension.'), false);
		flag('features', 'ft_relay', _('Fast roaming relay'), _('Supports compatible 802.11r configuration.'), true);
		flag('features', 'mesh_uplink', _('Wireless mesh uplink'), _('Optional; verify hardware and controller compatibility before enabling.'), false);
		flag('features', 'background_scan', _('Background RF scanning'), _('Disable to save resources on small devices.'), true);
		var loc = value('features', 'led_locate', _('Locate LEDs'), _('All, status only, or comma-separated sysfs LED names.'), 'all');
		loc.value('all', _('All supported LEDs')); loc.value('status', _('Status LEDs only'));
		value('features', 'led_blackout', _('LED blackout'), _('Use all or comma-separated activity LED names; empty leaves activity LEDs alone.'), null);
		value('advanced', 'led_mapping', _('Status LED mapping'), _('Optional comma-separated sysfs names. Empty selects automatically.'), null);
		flag('advanced', 'legacy_auto_trunk', _('Automatic legacy VLAN trunks'), _('Opt in only after checking upstream tagged VLAN allowance. Existing management membership is preserved.'), false);
		var map = value('advanced', 'wlan_vlan_map', _('Explicit WLAN VLAN mapping'), _('Optional JSON array of id, ssid and vlan (0 means native); only required when controller bridge memberships are ambiguous.'), null);
		map.validate = function(section_id, v) {
			if (!v) return true;
			try { var rows = JSON.parse(v), ids = {}; if (!Array.isArray(rows)) throw 0; for (var i = 0; i < rows.length; i++) { var r = rows[i]; if (!r || typeof r.id !== 'string' || !r.id || typeof r.ssid !== 'string' || !r.ssid || !Number.isInteger(r.vlan) || r.vlan < 0 || r.vlan > 4094 || Object.prototype.hasOwnProperty.call(ids, r.id)) throw 0; ids[r.id] = true; } return true; }
			catch (e) { return _('Enter a valid JSON WLAN mapping with unique IDs and VLANs from 0 to 4094.'); }
		};
		value('advanced', 'uplink_port', _('Uplink override'), _('Normally discovered automatically. Leave empty unless needed.'), null);
		var h = value('advanced', 'history_keep', _('Configuration history'), _('Retained historical controller configurations, capped at 256 KiB.'), '3'); h.datatype = 'range(0,20)';
		var interval = value('advanced', 'inform_every', _('Maximum normal inform interval'), _('Seconds, or 0 to follow the controller. Lower values consume more resources.'), '10'); interval.datatype = 'range(0,300)';
		flag('advanced', 'plan_verbose', _('Verbose provisioning logs'), _('Enable temporarily for diagnostics.'), false);
		flag('advanced', 'inform_trace', _('Inform timing trace'), _('Enable temporarily for diagnostics.'), false);
		return m.render();
	}
});

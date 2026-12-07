// SPDX-License-Identifier: GPL-2.0-or-later

package translate

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// VLANs (docs/internals.md). For a WLAN on a tagged network the UniFi sends a
// second bridge named after the VLAN, holding the WLAN's VAPs and the tagged
// uplink, with no address for the AP:
//
//	vlan.1.devname=eth0  vlan.1.id=77
//	bridge.2.devname=br0.77
//	bridge.2.port.1.devname=wifi0ap5   (the VAP)
//	bridge.2.port.3.devname=eth0.77    (the cable, tagged)
//	netconf.8.devname=br0.77  netconf.8.ip=0.0.0.0
//
// OpenWrt: a bridge br-uow<vid> over <uplink port>.<vid> (an 802.1Q device on
// the cable port; br-lan stays as it is), an interface uow<vid> with proto
// none (the AP has no address there: no DHCP, DNS or RA from it), and the
// WLAN's wifi-ifaces get network=uow<vid>.

var vlanBridge = regexp.MustCompile(`\.(\d{1,4})$`)

// vlanNetworks: VAP devname -> OpenWrt network name, and the VLAN ids in use.
func vlanNetworks(cfg Cfg) (map[string]string, []string) {
	vaps := map[string]bool{}
	for _, n := range indices(cfg, "wireless") {
		if d := cfg["wireless."+n+".devname"]; d != "" {
			vaps[d] = true
		}
	}
	netOf := map[string]string{}
	seen := map[string]bool{}
	for _, n := range indices(cfg, "bridge") {
		m := vlanBridge.FindStringSubmatch(cfg["bridge."+n+".devname"])
		if m == nil || m[1] == "0" {
			continue
		}
		for k, v := range cfg {
			if strings.HasPrefix(k, "bridge."+n+".port.") && strings.HasSuffix(k, ".devname") && vaps[v] {
				netOf[v] = "uow" + m[1]
				seen[m[1]] = true
			}
		}
	}
	var ids []string
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return netOf, ids
}

// planVLAN creates or removes the per-VLAN bridge and interface.
func planVLAN(cfg Cfg, cur UCI, uplinkPort string, r *Result) []Op {
	return planVLANPaths(cfg, cur, uplinkPort, nil, r)
}

func planVLANPaths(cfg Cfg, cur UCI, uplinkPort string, paths map[string]string, r *Result) []Op {
	_, ids := vlanNetworks(cfg)
	return planVLANIDs(ids, cur, uplinkPort, paths, r)
}

func planVLANIDs(ids []string, cur UCI, uplinkPort string, paths map[string]string, r *Result) []Op {
	// the cable port: explicit -uplink-port when set, else the first port of br-lan
	port := uplinkPort
	if port == "" {
		for k, v := range cur {
			if strings.HasPrefix(k, "network.") && strings.HasSuffix(k, ".name") && v == "br-lan" {
				f := strings.Fields(strings.ReplaceAll(cur[strings.TrimSuffix(k, ".name")+".ports"], "'", ""))
				if len(f) > 0 {
					port = f[0]
				}
			}
		}
	}
	var ops []Op
	want := map[string]bool{}
	for _, id := range ids {
		parent := paths[id]
		if parent == "" && port != "" {
			parent = port + "." + id
		}
		if parent == "" {
			r.Notes = append(r.Notes, fmt.Sprintf("vlan %s: no br-lan port found in the network config: not set up", id))
			continue
		}
		dev, ifc := "network.uowvlan"+id, "network.uow"+id
		want[dev], want[ifc] = true, true
		if cur[dev] != "device" {
			ops = append(ops, Op{Key: dev, Value: "device"})
			r.Notes = append(r.Notes, fmt.Sprintf("vlan %s: bridge br-uow%s over %s, no address on the AP", id, id, parent))
		}
		for _, kv := range [][2]string{{"name", "br-uow" + id}, {"type", "bridge"}} {
			if cur[dev+"."+kv[0]] != kv[1] {
				ops = append(ops, Op{Key: dev + "." + kv[0], Value: kv[1], Old: cur[dev+"."+kv[0]]})
			}
		}
		if p := parent; strings.ReplaceAll(cur[dev+".ports"], "'", "") != p {
			ops = append(ops, Op{Key: dev + ".ports", List: []string{p}, Old: cur[dev+".ports"]})
		}
		if cur[ifc] != "interface" {
			ops = append(ops, Op{Key: ifc, Value: "interface"})
		}
		for _, kv := range [][2]string{{"device", "br-uow" + id}, {"proto", "none"}} {
			if cur[ifc+"."+kv[0]] != kv[1] {
				ops = append(ops, Op{Key: ifc + "." + kv[0], Value: kv[1], Old: cur[ifc+"."+kv[0]]})
			}
		}
	}
	// remove what we created for VLANs that are gone
	var stale []string
	for k, v := range cur {
		s := strings.TrimPrefix(k, "network.")
		if strings.Contains(s, ".") || want[k] {
			continue
		}
		if (v == "device" && regexp.MustCompile(`^uowvlan\d+$`).MatchString(s)) || (v == "interface" && regexp.MustCompile(`^uow\d+$`).MatchString(s)) {
			stale = append(stale, k)
		}
	}
	sort.Strings(stale)
	for _, k := range stale {
		ops = append(ops, Op{Del: true, Key: k, Old: cur[k]})
	}
	return ops
}

// validateVLANPlan refuses ambiguous VAP membership and tagged VLANs on
// legacy switches without a confirmed hardware trunk. Do not silently use
// the management LAN or a nested VLAN as a fallback.
func validateVLANPlan(cfg Cfg, cur UCI, f Features) string {
	_, ids, err := resolveWLANVLANs(cfg, f.WLANVLANs)
	if err != nil {
		return err.Error()
	}
	return validateVLANPaths(ids, cur, f)
}

// WLANVLAN pins an otherwise ambiguous logical WLAN to a network, using both
// its controller ID and SSID so an ID reused for another WLAN cannot match.
type WLANVLAN struct {
	ID   string `json:"id"`
	SSID string `json:"ssid"`
	VLAN int    `json:"vlan"` // zero is the native network
}

// ParseWLANVLANs requires an explicit VLAN value, including zero for native.
func ParseWLANVLANs(raw []byte) ([]WLANVLAN, error) {
	var rows []struct {
		ID   string `json:"id"`
		SSID string `json:"ssid"`
		VLAN *int   `json:"vlan"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, fmt.Errorf("invalid wlan_vlan_map JSON")
	}
	if rows == nil {
		return nil, fmt.Errorf("wlan_vlan_map must be an array")
	}
	var out []WLANVLAN
	for _, r := range rows {
		if r.VLAN == nil {
			return nil, fmt.Errorf("wlan_vlan_map requires explicit vlan (zero for native)")
		}
		out = append(out, WLANVLAN{ID: r.ID, SSID: r.SSID, VLAN: *r.VLAN})
	}
	return out, nil
}

func resolveWLANVLANs(cfg Cfg, overrides []WLANVLAN) (map[string]string, []string, error) {
	vaps := map[string]bool{}
	groups := map[string][]string{}
	identities := map[string]string{}
	for _, n := range indices(cfg, "wireless") {
		w := "wireless." + n + "."
		if cfg[w+"usage"] == "uplink" || cfg[w+"vwire"] == "enabled" || cfg[w+"vport"] == "enabled" {
			continue
		}
		if d := cfg[w+"devname"]; d != "" {
			vaps[d] = true
		}
		id, ssid := cfg[w+"id"], cfg[w+"ssid"]
		group := "row:" + n
		if id != "" {
			if old, ok := identities[id]; ok && old != ssid {
				return nil, nil, fmt.Errorf("VLAN: WLAN ID %s has inconsistent SSIDs", id)
			}
			identities[id] = ssid
			group = "id:" + id
		}
		groups[group] = append(groups[group], n)
	}
	membership := map[string]map[string]bool{}
	tagged := false
	for _, n := range indices(cfg, "bridge") {
		b := "bridge." + n
		name := cfg[b+".devname"]
		if name == "" {
			continue
		}
		vid := "untagged"
		invalid := false
		if m := vlanBridge.FindStringSubmatch(name); m != nil {
			tagged = true
			v, err := strconv.Atoi(m[1])
			if err != nil || v < 1 || v > 4094 {
				invalid = true
			}
			vid = strconv.Itoa(v)
		}
		for _, p := range indices(cfg, b+".port") {
			d := cfg[b+".port."+p+".devname"]
			if !vaps[d] {
				continue
			}
			if invalid {
				return nil, nil, fmt.Errorf("VLAN: invalid bridge VLAN ID")
			}
			if membership[d] == nil {
				membership[d] = map[string]bool{}
			}
			membership[d][vid] = true
		}
	}
	pins := map[string]string{}
	for _, p := range overrides {
		if p.ID == "" || p.SSID == "" || p.VLAN < 0 || p.VLAN > 4094 || identities[p.ID] != p.SSID || pins[p.ID] != "" {
			return nil, nil, fmt.Errorf("VLAN: invalid, duplicate or stale WLAN override for ID %s", p.ID)
		}
		v := strconv.Itoa(p.VLAN)
		if p.VLAN == 0 {
			v = "untagged"
		}
		pins[p.ID] = v
	}
	netOf := map[string]string{}
	seen := map[string]bool{}
	keys := make([]string, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		rows := groups[key]
		var common map[string]bool
		for _, n := range rows {
			m := membership[cfg["wireless."+n+".devname"]]
			// Without a membership the legacy translator assumes native LAN. In a
			// tagged config this is unsafe; require an actual bridge association.
			if len(m) == 0 {
				if len(membership) != 0 || tagged {
					return nil, nil, fmt.Errorf("VLAN: no bridge membership for wireless.%s", n)
				}
				m = map[string]bool{"untagged": true}
			}
			if common == nil {
				common = map[string]bool{}
				for v := range m {
					common[v] = true
				}
			} else {
				for v := range common {
					if !m[v] {
						delete(common, v)
					}
				}
			}
		}
		v := pins[strings.TrimPrefix(key, "id:")]
		if v != "" {
			if !common[v] {
				return nil, nil, fmt.Errorf("VLAN: WLAN override for %s conflicts with controller bridge membership", key)
			}
		} else {
			if len(common) != 1 {
				return nil, nil, fmt.Errorf("VLAN: conflicting bridge memberships for %s; explicit WLAN mapping required", key)
			}
			for candidate := range common {
				v = candidate
			}
		}
		for _, n := range rows {
			if v != "untagged" {
				netOf[n] = "uow" + v
				seen[v] = true
			}
		}
	}
	var ids []string
	for v := range seen {
		ids = append(ids, v)
	}
	sort.Strings(ids)
	return netOf, ids, nil
}

func validateVLANPaths(ids []string, cur UCI, f Features) string {
	legacy := f.LegacyVLANPaths != nil
	for k, v := range cur {
		if strings.HasPrefix(k, "network.") && (v == "switch" || v == "switch_vlan") {
			legacy = true
		}
	}
	if legacy {
		for _, id := range ids {
			if f.LegacyVLANPaths[id] == "" || !persistentTrunk(cur, f, id) {
				return "VLAN: tagged CPU/uplink path not confirmed on legacy switch for VLAN " + id + "; provisioning blocked"
			}
			parent := f.LegacyVLANPaths[id]
			for k, value := range cur {
				if !strings.HasPrefix(k, "network.") || k == "network.uowvlan"+id+".ports" {
					continue
				}
				if strings.HasSuffix(k, ".device") && value == parent {
					return "VLAN: CPU VLAN already used by another interface for VLAN " + id
				}
				if strings.HasSuffix(k, ".ports") {
					for _, p := range strings.Fields(strings.ReplaceAll(value, "'", "")) {
						if p == parent {
							return "VLAN: CPU VLAN already used by another bridge for VLAN " + id
						}
					}
				}
			}
		}
	}
	return ""
}

// prepareLegacyTrunks adds only missing VLAN table entries on a positively
// identified single-CPU switch. It never rewrites an existing entry or PVID.
// Slot indexes and VIDs are independent on small switches.
func canonicalSwitchPorts(s string) string {
	var out []string
	seen := map[int]bool{}
	for _, p := range strings.Fields(strings.ReplaceAll(s, "'", "")) {
		n, err := strconv.Atoi(strings.TrimRight(p, "tu"))
		if err != nil || n < 0 || seen[n] {
			return ""
		}
		seen[n] = true
		if p != strconv.Itoa(n) && p != strconv.Itoa(n)+"t" && p != strconv.Itoa(n)+"u" {
			return ""
		}
		out = append(out, strings.TrimSuffix(p, "u"))
	}
	sort.Strings(out)
	return strings.Join(out, " ")
}

func prepareLegacyTrunks(ids []string, cur UCI, f Features) ([]Op, Features, UCI, error) {
	if !f.LegacyAutoTrunk || len(ids) == 0 || f.LegacyVLANPaths == nil {
		return nil, f, cur, nil
	}
	var missing []string
	for _, id := range ids {
		if f.LegacyVLANPaths[id] == "" {
			missing = append(missing, id)
		}
	}
	if len(missing) == 0 {
		return nil, f, cur, nil
	}
	fail := func(why string) ([]Op, Features, UCI, error) {
		return nil, f, cur, fmt.Errorf("VLAN: legacy auto trunk blocked: %s", why)
	}
	if f.LegacySwitch == "" || f.LegacyCPU == f.LegacyUplink || f.LegacyCPUDevice == "" || f.LegacyNativeVLAN <= 0 || f.LegacyCapacity < 2 || f.LegacyCapacity > 4096 || len(f.LegacySlots) == 0 {
		return fail("incomplete switch topology or capacity")
	}
	native := strconv.Itoa(f.LegacyNativeVLAN)
	management := cur["network.lan.device"]
	parent := f.LegacyCPUDevice + "." + native
	bridgeOK := false
	for k, v := range cur {
		if v == "device" && cur[k+".name"] == management && cur[k+".type"] == "bridge" && strings.Trim(cur[k+".ports"], "'") == parent {
			bridgeOK = true
		}
	}
	if management == "" || !bridgeOK {
		return fail("management bridge does not match the confirmed native CPU VLAN")
	}
	used := map[int]int{}
	nativeOK, enabled := false, false
	for k, v := range cur {
		if v == "switch" && cur[k+".name"] == f.LegacySwitch && cur[k+".enable_vlan"] == "1" {
			enabled = true
		}
		if v != "switch_vlan" || cur[k+".device"] != f.LegacySwitch {
			continue
		}
		slot, e := strconv.Atoi(cur[k+".vlan"])
		vid := cur[k+".vid"]
		if vid == "" {
			vid = cur[k+".vlan"]
		}
		vID, e2 := strconv.Atoi(vid)
		if e != nil || e2 != nil || slot < 0 || slot >= f.LegacyCapacity || vID < 1 || vID > 4094 || used[slot] != 0 || f.LegacySlots[slot] != vID {
			return fail("live and persistent VLAN table differ")
		}
		ports := canonicalSwitchPorts(cur[k+".ports"])
		if ports == "" || ports != canonicalSwitchPorts(f.LegacyPorts[slot]) {
			return fail("live and persistent port memberships differ")
		}
		used[slot] = vID
		if vid == native {
			cpu, uplink := false, false
			for _, p := range strings.Fields(strings.ReplaceAll(cur[k+".ports"], "'", "")) {
				cpu = cpu || p == strconv.Itoa(f.LegacyCPU)+"t"
				uplink = uplink || p == strconv.Itoa(f.LegacyUplink) || p == strconv.Itoa(f.LegacyUplink)+"u"
			}
			nativeOK = cpu && uplink
		}
	}
	if !nativeOK || !enabled || len(used) != len(f.LegacySlots) {
		return fail("native VLAN or switch configuration is not confirmed")
	}
	paths := map[string]string{}
	for k, v := range f.LegacyVLANPaths {
		paths[k] = v
	}
	shadow := UCI{}
	for k, v := range cur {
		shadow[k] = v
	}
	var ops []Op
	for _, id := range missing {
		vid, _ := strconv.Atoi(id)
		for _, v := range used {
			if v == vid {
				return fail("requested VLAN already exists without the required tagged path: " + id)
			}
		}
		slot := vid
		if slot >= f.LegacyCapacity || used[slot] != 0 {
			slot = 1
			for slot < f.LegacyCapacity && used[slot] != 0 {
				slot++
			}
		}
		if slot >= f.LegacyCapacity {
			return fail("switch VLAN table full")
		}
		key := "network.uowtrunk" + id
		if _, ok := cur[key]; ok {
			return fail("managed section name already in use")
		}
		for _, kv := range [][2]string{{key, "switch_vlan"}, {key + ".device", f.LegacySwitch}, {key + ".vlan", strconv.Itoa(slot)}, {key + ".vid", id}, {key + ".ports", fmt.Sprintf("%dt %dt", f.LegacyCPU, f.LegacyUplink)}} {
			ops = append(ops, Op{Key: kv[0], Value: kv[1]})
			shadow[kv[0]] = kv[1]
		}
		used[slot] = vid
		paths[id] = f.LegacyCPUDevice + "." + id
	}
	f.LegacyVLANPaths = paths
	return ops, f, shadow, nil
}

// A live-only switch change would disappear on network reload. Require a
// matching persistent VLAN entry as well as the independently observed trunk.
func persistentTrunk(cur UCI, f Features, id string) bool {
	if f.LegacySwitch == "" || f.LegacyCPU == f.LegacyUplink {
		return false
	}
	matches := 0
	for k, v := range cur {
		if !strings.HasPrefix(k, "network.") || v != "switch_vlan" || cur[k+".device"] != f.LegacySwitch {
			continue
		}
		vid := cur[k+".vid"]
		if vid == "" {
			vid = cur[k+".vlan"]
		}
		if vid != id {
			continue
		}
		ports := strings.Fields(strings.ReplaceAll(cur[k+".ports"], "'", ""))
		cpu, uplink := false, false
		for _, p := range ports {
			cpu = cpu || p == strconv.Itoa(f.LegacyCPU)+"t"
			uplink = uplink || p == strconv.Itoa(f.LegacyUplink)+"t"
		}
		if !cpu || !uplink {
			return false
		}
		matches++
	}
	return matches == 1
}

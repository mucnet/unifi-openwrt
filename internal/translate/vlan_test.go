// SPDX-License-Identifier: GPL-2.0-or-later

package translate

import (
	"fmt"
	"testing"
)

func TestPlanReportsUnsupportedEthernetProfile(t *testing.T) {
	cfg := Cfg{"switch.vlan.status": "enabled", "switch.vlan.1.port.1.mode": "untagged"}
	if result := Plan(cfg, nil, Features{}); !result.PortProfilesPending || len(result.Ops) != 0 {
		t.Fatalf("unexpected Ethernet profile plan: %+v", result)
	}
	cfg["switch.vlan.status"] = "disabled"
	if Plan(cfg, nil, Features{}).PortProfilesPending {
		t.Fatal("disabled port VLAN configuration incorrectly reported as pending")
	}
}

func TestVLAN(t *testing.T) {
	cfg := Cfg{
		"wireless.1.devname": "wifi0ap0", "wireless.1.ssid": "home",
		"wireless.6.devname": "wifi0ap5", "wireless.6.ssid": "test",
		"bridge.1.devname": "br0", "bridge.1.port.1.devname": "eth0", "bridge.1.port.2.devname": "wifi0ap0",
		"bridge.2.devname": "br0.77", "bridge.2.port.1.devname": "wifi0ap5", "bridge.2.port.3.devname": "eth0.77",
	}
	netOf, ids := vlanNetworks(cfg)
	if netOf["wifi0ap5"] != "uow77" || netOf["wifi0ap0"] != "" || len(ids) != 1 || ids[0] != "77" {
		t.Fatalf("vlanNetworks: %v %v", netOf, ids)
	}
	cur := UCI{"network.cfg030f15": "device", "network.cfg030f15.name": "br-lan", "network.cfg030f15.ports": "lan1",
		"network.lan": "interface", "network.uow12": "interface", "network.uowvlan12": "device", "network.uowvlan12.name": "br-uow12"}
	var r Result
	got := map[string]string{}
	for _, o := range planVLAN(cfg, cur, "", &r) {
		switch {
		case o.Del:
			got[o.Key] = "<del>"
		case o.List != nil:
			got[o.Key] = o.List[0]
		default:
			got[o.Key] = o.Value
		}
	}
	want := map[string]string{
		"network.uowvlan77": "device", "network.uowvlan77.name": "br-uow77", "network.uowvlan77.type": "bridge",
		"network.uowvlan77.ports": "lan1.77", "network.uow77": "interface", "network.uow77.device": "br-uow77",
		"network.uow77.proto": "none", "network.uow12": "<del>", "network.uowvlan12": "<del>",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
	if len(got) != len(want) {
		t.Errorf("ops: %v", got)
	}
	if _, ok := got["network.lan"]; ok {
		t.Error("network.lan must not be touched")
	}
	// nothing to do once it is in place
	cur2 := UCI{"network.d": "device", "network.d.name": "br-lan", "network.d.ports": "lan1",
		"network.uowvlan77": "device", "network.uowvlan77.name": "br-uow77", "network.uowvlan77.type": "bridge",
		"network.uowvlan77.ports": "lan1.77", "network.uow77": "interface", "network.uow77.device": "br-uow77", "network.uow77.proto": "none"}
	if ops := planVLAN(cfg, cur2, "", &r); len(ops) != 0 {
		t.Errorf("idempotent: %v", ops)
	}
}

func TestVLANUplinkPort(t *testing.T) {
	cfg := Cfg{
		"wireless.6.devname": "wifi0ap5", "wireless.6.ssid": "test",
		"bridge.2.devname": "br0.77", "bridge.2.port.1.devname": "wifi0ap5", "bridge.2.port.3.devname": "eth0.77",
	}
	cur := UCI{"network.d": "device", "network.d.name": "br-lan", "network.d.ports": "lan wan"}
	var r Result
	got := ""
	for _, o := range planVLAN(cfg, cur, "wan", &r) {
		if o.Key == "network.uowvlan77.ports" && len(o.List) == 1 {
			got = o.List[0]
		}
	}
	if got != "wan.77" {
		t.Fatalf("vlan port = %q, want %q", got, "wan.77")
	}
}

func TestLegacyVLANPreflight(t *testing.T) {
	cfg := Cfg{
		"wireless.1.devname":      "wifi0ap0",
		"wireless.1.ssid":         "test",
		"bridge.2.devname":        "br0.77",
		"bridge.2.port.1.devname": "wifi0ap0",
	}
	cur := UCI{"network.switch0": "switch", "network.d": "device", "network.d.name": "br-lan", "network.d.ports": "eth0.1"}
	if r := Plan(cfg, cur, Features{}); r.Blocked == "" || len(r.Ops) != 0 {
		t.Fatal("unconfirmed legacy trunk accepted")
	}
	f := Features{LegacyVLANPaths: map[string]string{"77": "eth0.77"}, LegacySwitch: "switch0", LegacyCPU: 0, LegacyUplink: 1}
	if r := Plan(cfg, cur, f); r.Blocked == "" {
		t.Fatal("live-only trunk accepted")
	}
	cur["network.v"] = "switch_vlan"
	cur["network.v.device"] = "switch0"
	cur["network.v.vlan"] = "2"
	cur["network.v.vid"] = "77"
	cur["network.v.ports"] = "0t 1t"
	r := Plan(cfg, cur, f)
	if r.Blocked != "" {
		t.Fatal(r.Blocked)
	}
	found := false
	for _, op := range r.Ops {
		if op.Key == "network.uowvlan77.ports" {
			found = len(op.List) == 1 && op.List[0] == "eth0.77"
		}
		if op.Key == "network.switch0" {
			t.Fatal("existing switch changed")
		}
	}
	if !found {
		t.Fatal("did not use confirmed CPU VLAN device")
	}
	cfg["bridge.1.devname"] = "br0"
	cfg["bridge.1.port.1.devname"] = "wifi0ap0"
	if r := Plan(cfg, cur, f); r.Blocked == "" || len(r.Ops) != 0 {
		t.Fatal("conflicting tagged and untagged membership accepted")
	}
}

func TestLogicalWLANVLANResolution(t *testing.T) {
	cfg := Cfg{}
	for i, row := range [][4]string{{"a", "wifi0", "4", "guest"}, {"b", "wifi0", "3", "iot"}, {"c", "wifi0", "2", "home"}, {"d", "wifi0", "1", "hidden"}, {"b", "wifi1", "4", "guest"}, {"b", "wifi1", "2", "home"}, {"c", "wifi1", "1", "hidden"}, {"d", "wifi1", "", "mesh"}} {
		w := fmt.Sprintf("wireless.%d.", i+1)
		for j, k := range []string{"devname", "parent", "id", "ssid"} {
			cfg[w+k] = row[j]
		}
		if i == 7 {
			cfg[w+"vwire"] = "enabled"
		}
	}
	for i, ports := range [][]string{{"br0", "b", "c", "d"}, {"br0.90", "a", "b", "d.90"}, {"br0.80", "b", "d.80"}} {
		prefix := fmt.Sprintf("bridge.%d.", i+1)
		cfg[prefix+"devname"] = ports[0]
		for j, p := range ports[1:] {
			cfg[fmt.Sprintf("%sport.%d.devname", prefix, j+1)] = p
		}
	}
	if _, _, err := resolveWLANVLANs(cfg, nil); err == nil {
		t.Fatal("ambiguous IoT was accepted")
	}
	pins := []WLANVLAN{{ID: "3", SSID: "iot", VLAN: 80}}
	nets, ids, err := resolveWLANVLANs(cfg, pins)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 || ids[0] != "80" || ids[1] != "90" || nets["1"] != "uow90" || nets["5"] != "uow90" || nets["2"] != "uow80" || nets["6"] != "" || nets["7"] != "" || nets["8"] != "" {
		t.Fatalf("unexpected mapping %v %v", nets, ids)
	}
	pins[0].VLAN = 99
	if _, _, err := resolveWLANVLANs(cfg, pins); err == nil {
		t.Fatal("unreported VLAN accepted")
	}
	pins[0].SSID = "different"
	if _, _, err := resolveWLANVLANs(cfg, pins); err == nil {
		t.Fatal("stale ID override accepted")
	}
	if _, err := ParseWLANVLANs([]byte(`[{"id":"3","ssid":"iot"}]`)); err == nil {
		t.Fatal("missing VLAN silently defaulted")
	}
}

func TestAdditiveLegacySwitchTrunk(t *testing.T) {
	cur := UCI{"network.lan": "interface", "network.lan.device": "br-lan", "network.d": "device", "network.d.name": "br-lan", "network.d.type": "bridge", "network.d.ports": "eth9.1", "network.s": "switch", "network.s.name": "switch2", "network.s.enable_vlan": "1", "network.v": "switch_vlan", "network.v.device": "switch2", "network.v.vlan": "1", "network.v.ports": "3t 5 6"}
	f := Features{LegacyAutoTrunk: true, LegacyVLANPaths: map[string]string{}, LegacySwitch: "switch2", LegacyCPU: 3, LegacyUplink: 5, LegacyCPUDevice: "eth9", LegacyNativeVLAN: 1, LegacyCapacity: 4, LegacySlots: map[int]int{1: 1}}
	f.LegacyPorts = map[int]string{1: "5 6 3t"}
	ops, planned, shadow, err := prepareLegacyTrunks([]string{"80", "90"}, cur, f)
	if err != nil {
		t.Fatal(err)
	}
	if len(ops) != 10 || shadow["network.uowtrunk80.vlan"] != "2" || shadow["network.uowtrunk90.vlan"] != "3" || shadow["network.uowtrunk80.ports"] != "3t 5t" || planned.LegacyVLANPaths["80"] != "eth9.80" {
		t.Fatalf("unexpected plan %v", ops)
	}
	if reason := validateVLANPaths([]string{"80", "90"}, shadow, planned); reason != "" {
		t.Fatal(reason)
	}
	if len(f.LegacyVLANPaths) != 0 || cur["network.uowtrunk80"] != "" {
		t.Fatal("input mutated")
	}
	if _, _, _, err := prepareLegacyTrunks([]string{"80", "90", "100"}, cur, f); err == nil {
		t.Fatal("capacity overrun accepted")
	}
	f.LegacySlots[2] = 80
	if _, _, _, err := prepareLegacyTrunks([]string{"80"}, cur, f); err == nil {
		t.Fatal("live-only VLAN accepted")
	}
	delete(f.LegacySlots, 2)
	cur["network.d.ports"] = "eth9.2"
	if _, _, _, err := prepareLegacyTrunks([]string{"80"}, cur, f); err == nil {
		t.Fatal("management mismatch accepted")
	}
}

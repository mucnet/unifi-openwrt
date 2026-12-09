// SPDX-License-Identifier: GPL-2.0-or-later
// owprobe-local is a fork test helper (CI branch only, not for upstream).
// It runs the daemon's read-only collect script on the AP itself, twice
// 3 s apart, and prints the UniFi fields the daemon would send, like
// cmd/owprobe does over SSH. Client MACs are shortened in the output.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os/exec"
	"regexp"
	"time"

	"github.com/antoniocosta/unifi-openwrt/internal/openwrt"
)

func collect() *openwrt.Snapshot {
	out, err := exec.Command("/bin/sh", "-c", openwrt.CollectScript()).Output()
	if err != nil && len(out) == 0 {
		log.Fatal(err)
	}
	s, err := openwrt.Parse(out, time.Now())
	if err != nil {
		log.Fatal(err)
	}
	return s
}

func main() {
	s1 := collect()
	time.Sleep(3 * time.Second)
	s2 := collect()
	fmt.Printf("model=%q release=%q radios=%d ports=%d\n", s2.Model, s2.Release, len(s2.Radios), len(s2.Ports))
	b, _ := json.MarshalIndent(s2.Fields(s1, openwrt.CfgInfo{}, nil), "", "  ")
	fmt.Println(regexp.MustCompile(`"([0-9a-fA-F]{2}):([0-9a-fA-F]{2}):[0-9a-fA-F:]{11}"`).ReplaceAllString(string(b), `"$1:$2:…"`))
}

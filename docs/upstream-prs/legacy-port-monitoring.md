<!-- Draft PR: mucnet:contrib-switch-monitor (de2736d) -> antoniocosta/unifi-openwrt:main (0134660)
     Open as draft. -->

# openwrt: Report physical ports on legacy swconfig switches

**What was wrong**

On boards with a legacy swconfig switch (for example the Archer C7 v5 with an AR8337), Linux sees only the CPU-facing Ethernet device. The controller therefore got one port: no link, speed or counters per jack, no wired clients per jack, and no way to tie an LLDP neighbour to a physical jack.

**What changed**

- The collect script reads `@.switch` from `/etc/board.json` and a filtered `swconfig dev <sw> show` (link, pvid, VLAN membership, `RxGoodByte`/`TxByte`, `arl_table`) when `swconfig` exists. It does not write to the switch.
- `withLegacySwitches` replaces the CPU-facing device with the external LAN/WAN jacks from board metadata. CPU and internal ports are not reported. If board metadata or live port readings are incomplete, the Linux interface list stays as before.
- A jack's `mac_table` comes from the ARL only when the uplink jack is known and the jack has exactly one untagged VLAN. The ARL does not reliably report VLAN or age.
- The gateway's jack is looked up in the ARL before the bridge FDB.
- An LLDP neighbour on the shared CPU interface is assigned to a jack only when its chassis MAC is learned on that one jack alone.
- `-dump` keeps only `device` and `role` from `switchmeta`. MAC addresses in the swconfig section are replaced like in other text sections.
- `docs/internals.md` describes this.

Boards without `swconfig` (DSA, single-port APs) take the unchanged path. This does not restart Wi-Fi and does not change what an AP does after an upgrade.

This is monitoring only and complements #25. Switch writes and per-port VLANs stay with the parsing boundary agreed there.

**Tested**

- Device and OpenWrt version: TP-Link Archer C7 v5 (AR8337), OpenWrt 25.12.6 (r33311-981c978eff)
- Adopted as (UniFi model) and Network version, console: UniFi HD In-Wall (`UHDIW`), Network 11.1.61 on a UDM SE (UniFi OS 6.1.7)
- What I ran: on a development build of my fork that contains this code, the controller showed five physical jacks and identified the upstream switch port through LLDP. That build also carried other fork changes, and I did not record which one it was. On GitHub's Ubuntu runner with Go 1.26.0, this branch alone on `0134660` passed `gofmt -l .`, `go vet ./...`, `go test ./...` and `tools/build.sh`. New tests: `TestLegacySwitchMonitoring` (raw and scrubbed fixture), `TestLegacySwitchConservativeFallback`, `TestLegacySwitchUncertainUplink`, `TestLegacySwitchSharedLLDP`.
- Not tested: a second legacy chipset or a different port layout, and a DSA or single-port AP running this exact branch. ARL output from drivers other than AR8337 may differ.

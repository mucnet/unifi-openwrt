# Contribution and acceptance plan

The integration branch is a hardware-test candidate, not an upstream release.
Each upstream change should be rebased on current main, independently tested,
and contain anonymized fixtures only. Do not duplicate existing work.

| Topic | Proposed contribution / acceptance gate |
|---|---|
| Legacy swconfig hardware monitoring | Board metadata and ARL, link and counters; validate on another legacy switch chipset |
| LED control | Native trigger preservation, all-LED blackout and Locate; validate toggle, Locate and restore on several LED layouts |
| Hardware diagnostics | Read-only capabilities, temperature, optional dependency suggestions |
| SNMP | Management IPv4 binding and explicit credentials; actual v2c/v3 polling and controller enable/disable tests |
| Inform cadence | Bounded normal inform interval and trace severity; validate reconnect and configuration updates |
| WLAN VLAN resolution | Logical WLAN identity and explicit fallback; prove tagged client DHCP and isolation on hardware |
| Legacy trunks | Additive, topology-aware slots; test on an isolated legacy switch and verify management traffic |
| Persistent recovery | Boot journal, timed rollback, confirmed-config preservation; test actual reboot during a canary apply |
| Packaging | Safe upgrades, flash budget and status; validate clean install and upgrade on OpenWrt releases |
| LuCI | Separate optional package, narrow UCI and status permissions; validate on a real LuCI installation |

Existing upstream [PR #25](https://github.com/antoniocosta/unifi-openwrt/pull/25)
covers DSA per-port VLANs. Its network-before-Wi-Fi ordering informs the
integration branch; do not submit competing DSA port-profile code. Coordinate
legacy per-port support and integration after the controller switch schema is
captured and tested. [PR #23](https://github.com/antoniocosta/unifi-openwrt/pull/23)
covers mesh uplink detection. Check current upstream issues (including #29 for
802.11k) before opening a PR. Switch-only device emulation is separate scope.

The complete suite must run on a host permitting Unix-domain sockets; nine
existing socket tests cannot run in the current restricted environment.
Hardware-specific functionality must not be labelled complete on the basis
of a synthetic test alone.

## Preparing the VLAN and QoS changes

Use the [feature table](../README.md#what-works) and [device reports](../README.md#tested-devices) for current support and hardware evidence. Attach the relevant [hardware test results](hardware-testing.md) to each proposed change. Scope a claim about a tagged WLAN, a native wired port, or a tagged wired port to the path actually exercised.

The legacy Ethernet profile writer is opt-in via `legacy_port_profiles` and `legacy_auto_trunk`. Preview first. Explicitly managed jacks require one native VLAN; tagged and excluded VLAN membership comes from the controller. An unapplied control such as disabling the jack blocks this plan. A saved baseline restores downlink membership when the controller removes the explicit assignments with switch VLAN provisioning enabled. Additive CPU/uplink trunks may remain. Validate both directions with DHCP on the untagged network, a VLAN-capable test client for tagged networks, and a negative isolation test. Verify management reachability and reboot persistence. Repeat on a second board with different switch numbering before proposing general hardware support.

QoS can use matching wireless and QoS row IDs when the table ordering and device names corroborate them and exactly one WLAN has the ID/name pair. Otherwise only unambiguous aliases qualify. The evaluation script reports equality and match counts without disclosing the IDs. The Archer rate limits need a live check after this change.

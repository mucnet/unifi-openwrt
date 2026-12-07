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

# Archer C7 v5 acceptance

Test platform: Archer C7 v5, OpenWrt 25.12.6, legacy swconfig, daemon R14.
Record the UniFi Network version and test child model before filing an upstream report.
Keep controller configuration, credentials, SSIDs, private addresses and device MACs out of public attachments.

| Area | Acceptance criterion | Evidence |
| --- | --- | --- |
| Upgrade | Package hashes verify, R14 is installed and the daemon responds | Confirmed on the Archer |
| Inform | Last successful inform belongs to the new daemon run | Confirmed with R14, zero consecutive inform errors |
| Read-only preview | Preflight passes, rollback is clear and existing WLANs remain present | Confirmed with nine proposed changes and nine AP interfaces |
| Wired VLANs | Native VLAN 90, 80 and default DHCP on their respective jacks | Confirmed on earlier build |
| LLDP | Uplink peer and port appear on the management VLAN device | Confirmed on earlier build |
| 802.11k | hostapd reports populated neighbor entries on eligible BSSes | Confirmed on earlier build |
| Mesh Parent | With Archer wired, adopted UniFi child associates, stays online, serves a native LAN client and identifies Archer as parent | Blocked before apply by 6,932 KiB available RAM; native-LAN hardware test pending |
| Mesh Connect | With a working wired parent, Archer joins after losing Ethernet and restores wired uplink when the cable returns | Hardware test pending |
| Mesh tagged VLANs | Tagged client VLANs isolated and pass the link | Outside the current native-LAN implementation |
| Client Activity | Compare matching five-minute interval and traffic direction with physical uplink and station counters | Earlier LAN 2 traffic confirmed; historic graph discrepancy unresolved |

Run Mesh Parent and Mesh Connect separately. Review the provisioning plan before enabling apply, keep wired management for Mesh Parent, and restore the child cable after the test. Record management reachability, topology, and client DHCP separately. A configured downlink row alone establishes controller intent.

## Upstream review

Document exact packages and controller version, then check open upstream work before proposing a change. Submit independently reviewable changes for legacy switch support, mesh, packaging/diagnostics and LuCI. Include sanitized fixtures and distinguish a passing unit test from a passing hardware test. Track the historic traffic discrepancy with matched counter and controller samples before changing counter semantics.

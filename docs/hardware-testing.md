# Hardware acceptance: lab-r6

For r9 and newer, use `tools/update-evaluate.sh /tmp/package.apk SHA256`
on the AP after copying the script and the package over. It stops the daemon,
disables provisioning, verifies the package checksum and reports bounded,
non-secret diagnostics. Invoke with no arguments for evaluation only.

Test on an isolated AP with wired management and local recovery access. Back up the configuration and retain the previous APK. Do not factory-reset or forget an adopted AP to upgrade. Never publish raw state files, passwords, SNMP credentials or MAC/IP inventories.

## Install and baseline

Use the APK matching `cat /etc/apk/arch`. From the AP shell:

```sh
sysupgrade -b /tmp/pre-uow-r6.tar.gz
uci set unifi-openwrt.main.apply=0
uci commit unifi-openwrt
/etc/init.d/unifi-openwrt restart
apk add --allow-untrusted /tmp/unifi-openwrt_0.3.1_p20261207-r6_mips_24kc.apk
apk info -v unifi-openwrt
uci -q get unifi-openwrt.main.apply
uow -doctor
uow -temperature
ip route
iw reg get
df -h /overlay
```

Keep the backup securely off-device. Verify country matches the installation location before enabling wireless provisioning. Check adoption, management IP, route, overlay and all existing clients. Keep `apply=0` throughout the monitoring tests.

## Controller and monitoring tests

| Test | Expected outcome |
|---|---|
| LED off/on five times, wait for each change | Status and selected activity LEDs extinguish and restore; AP stays connected |
| Locate then stop, while enabled and while disabled | All supported selected LEDs flash; original activity or blackout returns |
| Change LED setting during Locate | Locate continues until canceled, then most recent LED setting is honored |
| Restart service while locating | Original activity settings recover; subsequent controller state is respected |
| Move one test cable between every physical jack | Correct link, speed and client attribution; uplink remains unchanged |
| Disconnect test client, then reconnect | Client eventually disappears/reappears; no upstream clients shown as local wired clients |
| LLDP | Real upstream switch/port, or no neighbor when discovery is unavailable |
| Reboot, DHCP renewal, 30 min idle | Same adoption identity, stable informs, no repeated service restarts |
| Temperature | Available hwmon/thermal sensors in CLI; no invented controller temperature field |

```sh
uci set unifi-openwrt.main.inform_trace=1
uci commit unifi-openwrt
/etc/init.d/unifi-openwrt restart
logread -f
# separate session
for l in /sys/class/leds/*; do echo "=== ${l##*/} ==="; cat "$l/trigger" "$l/brightness"; done
swconfig dev switch0 show # legacy switches only
swconfig dev switch0 get arl_table # where supported
lldpctl -f json0
```

Disable inform tracing after the test. On DSA devices use `ip link show`, `bridge link` and `bridge vlan show` if available. Do not assume port names or switch indices are identical across boards.

## SNMP (optional independent feature)

Install the supported SNMP package, e.g. `apk add snmpd-ssl`, and ensure no competing daemon is listening. Enable SNMP in the controller, accepting the configured community literally. Prefer a unique monitoring community or SNMPv3; do not expose UDP 161 to untrusted networks.

```sh
uci set unifi-openwrt.main.apply_snmp=1
uci set unifi-openwrt.main.snmp_temperature=1
uci commit unifi-openwrt
/etc/init.d/unifi-openwrt restart
netstat -lnup | grep ':161'
```

From a trusted monitoring host with Net-SNMP tools, replace the example address (and set the community locally):

```sh
snmpget -v2c -c "$COMMUNITY" 192.0.2.10 .1.3.6.1.2.1.1.3.0
snmpget -v2c -c "$COMMUNITY" 192.0.2.10 .1.3.6.1.2.1.1.5.0
snmpwalk -v2c -c "$COMMUNITY" 192.0.2.10 .1.3.6.1.4.1.8072.1.3
```

Verify correct community works, incorrect community fails, disabling controller SNMP stops the managed listener, and enabling it restores access. Confirm temperatures only if sensors and the optional extension are available.

## Provisioning preflight (no writes)

```sh
uow -validate /etc/unifi-openwrt/state/system_cfg.txt
echo "exit=$?"
```

Exit zero means the VLAN preflight passed, not that every controller feature is supported. A nonzero exit is a stop condition. For legacy swconfig tagged WLANs, the uplink must be unambiguous. By default each VLAN must already have both CPU and uplink tagged in live and committed switch configuration. Explicit logical WLAN mappings may be added with `wlan_vlan_map` (see internals). `legacy_auto_trunk=1` permits additive entries when all topology and capacity checks pass. Verify the upstream switch allows these tags and the native VLAN remains the management LAN. Review the printed trunk and WLAN network operations with `apply=0`; never enable provisioning when validation fails.

On an isolated test site only, assign a single untagged test SSID to this AP, with correct country and known supported encryption. Re-run preflight. With local recovery access and backup, enable `apply=1` only after review. Confirm association, DHCP, gateway reachability, DNS, authentication, existing wired clients and inform health. Exercise separate changes to SSID, channel, width and security, one at a time; verify actual association and no management loss. For a tagged test SSID, have an administrator establish a dedicated test trunk and DHCP network beforehand, then rerun the preflight. Verify the client is in the intended VLAN, cannot reach disallowed networks, and cannot obtain a lease from the native LAN. Remove the test SSID and verify only managed VLAN interfaces are removed. Check reboot persistence.

## Recovery and CI

If behavior regresses, stop provisioning via local wired access, set `apply=0`, restart the service and reinstall the previous known-good APK (using `apk add --allow-untrusted --force-old-apk` if needed). Restore the backup only if required and with local recovery access. Verify adoption and management before resuming.

On a development machine: `gofmt -l .`, `go vet ./...`, `go test ./...`, `go test ./... -race` (supported native architecture). The test environment must permit Unix-domain sockets; do not treat skipped tests as a full pass. Run multi-architecture builds and repeat hardware checks on legacy swconfig, DSA, and a single-port AP before upstream submission.

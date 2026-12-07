#!/bin/sh
# SPDX-License-Identifier: GPL-2.0-or-later
# Run on OpenWrt. No network provisioning; credentials and raw state omitted.
# No arguments: evaluation only. Two arguments: verified local APK and SHA256.
set -eu

if [ "$#" -ne 0 ] && [ "$#" -ne 2 ]; then
	echo 'Usage: update-evaluate.sh [absolute-apk-path expected-sha256]' >&2
	exit 2
fi

if [ "$#" -eq 2 ]; then
	pkg=$1; expected=$2
	case "$pkg" in /*) ;; *) echo 'Use an absolute APK path' >&2; exit 2;; esac
	[ -f "$pkg" ] || { echo 'APK missing'; exit 1; }
	actual=$(sha256sum "$pkg" | awk '{print $1}')
	[ "$actual" = "$expected" ] || { echo 'SHA256 mismatch; upgrade canceled'; exit 1; }
	printf '\n=== Upgrade preparation ===\n'
	[ ! -e /etc/unifi-openwrt/rollback/pending ] || { echo 'Persistent rollback pending; upgrade canceled'; exit 1; }
	for f in /tmp/unifi-rollback-*.sh; do
		[ -f "$f" ] || continue
		id=${f#/tmp/unifi-rollback-}; id=${id%.sh}
		[ -f "/tmp/unifi-ok-$id" ] || { echo 'Provisioning rollback pending; upgrade canceled'; exit 1; }
	done
	uci set unifi-openwrt.main.apply=0
	uci commit unifi-openwrt
	/etc/init.d/unifi-openwrt stop || true
	for i in 1 2 3 4 5; do pidof uow >/dev/null 2>&1 || break; sleep 1; done
	if pidof uow >/dev/null 2>&1; then echo 'Daemon still running; upgrade canceled'; exit 1; fi
	available=$(awk '/^MemAvailable:/ {print $2}' /proc/meminfo)
	if [ -n "$available" ] && [ "$available" -lt 16384 ]; then echo 'Less than 16 MiB available RAM; upgrade canceled'; exit 1; fi
	backup_dir=$(mktemp -d /tmp/uow-backup.XXXXXX)
	chmod 700 "$backup_dir"
	sysupgrade -b "$backup_dir/config.tar.gz"
	chmod 600 "$backup_dir/config.tar.gz"
	echo "Private configuration backup: $backup_dir/config.tar.gz (copy off-device securely)"
	free
	df -k /overlay /tmp
	sync
	apk add --allow-untrusted "$pkg"
	[ "$(uci -q get unifi-openwrt.main.apply)" = 0 ] || { echo 'Provisioning not disabled; service will not be started by this script'; exit 1; }
	if [ "$(uci -q get unifi-openwrt.main.enabled || true)" = 1 ]; then
		/etc/init.d/unifi-openwrt enable
		/etc/init.d/unifi-openwrt restart
		sleep 15
	fi
fi

printf '\n=== Package, uptime and resources ===\n'
apk list --installed 2>/dev/null | grep '^unifi-openwrt-' || true
sha256sum /usr/bin/uow
uptime
free
df -k /overlay /tmp
du -k /usr/bin/uow
du -sk /etc/unifi-openwrt/state /etc/unifi-openwrt/state/system_cfg.history 2>/dev/null || true
printf '\n=== Settings (non-secret) ===\n'
for key in enabled apply apply_snmp legacy_auto_trunk history_keep plan_verbose background_scan inform_trace led_locate; do
	printf '%s=%s\n' "$key" "$(uci -q get unifi-openwrt.main.$key || echo default)"
done
printf '\n=== Runtime ===\n'
uow -status || true
if [ -e /etc/unifi-openwrt/rollback/pending ]; then echo 'rollback_pending=yes'; else echo 'rollback_pending=no'; fi
printf '\n=== Hardware ===\n'
uow -doctor || true
printf '\n=== VLAN plan (read-only) ===\n'
if [ -s /etc/unifi-openwrt/state/system_cfg.txt ]; then
	uow -validate /etc/unifi-openwrt/state/system_cfg.txt && echo 'preflight=PASS' || echo 'preflight=BLOCKED'
else
	echo 'preflight=NO_CONTROLLER_CONFIG'
fi
printf '\n=== Hardware VLAN table (no MAC inventory) ===\n'
if command -v swconfig >/dev/null 2>&1; then
	for sw in $(swconfig list | awk '/^Found: / {print $2}'); do
		echo "$sw"
		swconfig dev "$sw" show | awk '/^[[:space:]]*VLAN [0-9]+:|^[[:space:]]*vid:|^[[:space:]]*ports:|^[[:space:]]*link:/'
	done
fi
printf '\n=== Local VLAN bridge and interface counts ===\n'
ip link show | awk '/^[0-9]+: br-uow[0-9]+:/ {print $2}'
iw dev 2>/dev/null | awk '/^[[:space:]]*type AP$/ {n++} END {print "AP interfaces=" n+0}'
if command -v bridge >/dev/null 2>&1; then bridge vlan show || true; fi
printf '\n=== SNMP listener count ===\n'
netstat -lnu 2>/dev/null | awk '$4 ~ /:161$/ {n++} END {print n+0}'
printf '\n=== Recent kernel resource/storage warnings ===\n'
dmesg | grep -Ei 'out of memory|oom-kill|I/O error|EXT4-fs error|reset.*USB|blocked for more than' | tail -15 || true
printf '\n=== End (no network settings changed by evaluation) ===\n'

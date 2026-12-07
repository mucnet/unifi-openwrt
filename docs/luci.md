# Optional LuCI package

The core remains usable without LuCI. The small `luci-app-unifi-openwrt`
package requires the core and LuCI base and contains only native JavaScript
views, menu registration and a scoped rpcd ACL. It does not expose raw
controller configuration or execute commands through the browser.

Install the matching core package first. Then install the local noarch APK
with `apk add --allow-untrusted /tmp/luci-app-unifi-openwrt_0.1.0-r1_noarch.apk`.
Reload rpcd and sign in again if the menu does not appear. Open **Services →
UniFi OpenWrt**. Status refreshes every ten seconds while the page is open;
Settings controls local UCI values. Never enable Apply until the CLI preflight
has been reviewed and the administrator has local recovery access.

To build the standalone test APK run `sh tools/mkluci-apk.sh` with apk-tools
v3. To use the LuCI SDK, place the contents of `packaging/luci` at
`applications/luci-app-unifi-openwrt` in the LuCI feed.

Acceptance: check menu, permissions, status with daemon stopped and running,
invalid URL/mapping input, Save/Apply, persisted configuration after reboot,
and removal without affecting the core or adoption. The browser interface
has not yet been tested on hardware.

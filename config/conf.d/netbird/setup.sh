#!/bin/sh
# netbird: адреса серверов управления из Битвардена → /etc/netguard/netbird.env (root 0600) для netbird-login.
# Переменные NETBIRD_WORK_URL / NETBIRD_HOME_URL есть только при `make secrets` (config/refs/vpn.refs); без них
# файл не трогается. Значения не печатаются.
set -eu
[ -n "${NETBIRD_WORK_URL:-}${NETBIRD_HOME_URL:-}" ] || exit 0
new=$(printf "NETBIRD_WORK_URL='%s'\nNETBIRD_HOME_URL='%s'\n" "${NETBIRD_WORK_URL:-}" "${NETBIRD_HOME_URL:-}")
if [ "$(sudo cat /etc/netguard/netbird.env 2>/dev/null || true)" != "$new" ]; then
	printf '%s\n' "$new" | sudo sh -c 'umask 077; install -d -m 0755 /etc/netguard; cat > /etc/netguard/netbird.env.new && mv /etc/netguard/netbird.env.new /etc/netguard/netbird.env'
	echo "netbird: адреса серверов обновлены из Битвардена"
fi

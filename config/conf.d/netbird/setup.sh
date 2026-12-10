#!/bin/sh
# netbird: адреса серверов управления из Битвардена → /etc/netguard/netbird.env (root 0600) для netbird-login.
# NETBIRD_WORK / NETBIRD_HOME — заметки записей netbird-work / netbird-home, строка «management_url: https://…»
# (есть только при `make secrets`, config/refs/vpn.refs); без них файл не трогается. Значения не печатаются.
set -eu
[ -n "${NETBIRD_WORK:-}${NETBIRD_HOME:-}" ] || exit 0
url() {   # адрес сервера из заметки: строка «<ключ со словом url>: …» (management_url, managment_url, url…)
	#         или просто строка, начинающаяся с http(s)://
	v=$(printf '%s\n' "$1" | sed -n 's/^[[:space:]]*[A-Za-z_-]*[Uu][Rr][Ll][[:space:]]*[:=][[:space:]]*//p' | head -n 1)
	[ -n "$v" ] || v=$(printf '%s\n' "$1" | sed -n 's/^[[:space:]]*\(https\{0,1\}:\/\/[^[:space:]]*\).*/\1/p' | head -n 1)
	printf '%s' "$v" | sed 's/[[:space:]]*$//'
}
work=$(url "${NETBIRD_WORK:-}")
home=$(url "${NETBIRD_HOME:-}")
[ -n "${NETBIRD_WORK:-}" ] && [ -z "$work" ] && echo "netbird: в заметке netbird-work нет адреса сервера (строка «management_url: https://…»)" >&2
[ -n "${NETBIRD_HOME:-}" ] && [ -z "$home" ] && echo "netbird: в заметке netbird-home нет адреса сервера (строка «management_url: https://…»)" >&2
new=$(printf "NETBIRD_WORK_URL='%s'\nNETBIRD_HOME_URL='%s'\n" "$work" "$home")
if [ "$(sudo cat /etc/netguard/netbird.env 2>/dev/null || true)" != "$new" ]; then
	printf '%s\n' "$new" | sudo sh -c 'umask 077; install -d -m 0755 /etc/netguard; cat > /etc/netguard/netbird.env.new && mv /etc/netguard/netbird.env.new /etc/netguard/netbird.env'
	echo "netbird: адреса серверов обновлены из Битвардена"
fi

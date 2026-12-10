#!/bin/sh
# netbird: адреса серверов управления из менеджера паролей → /etc/netguard/netbird.env (root:<группа Сёмы> 0640) для
# netbird-agent (вход по кнопке идёт в его сессии: адрес нужен при первом входе; это его же сервер).
# NETBIRD_WORK / NETBIRD_HOME — заметки записей netbird-work / netbird-home, строка «management_url: https://…»
# (есть только при `make secrets`, config/refs/vpn.refs); без них файл не трогается. Значения не печатаются.
set -eu
ENVF=/etc/netguard/netbird.env
GROUP=$(id -gn)
# консольный вход заменён кнопкой (netbird-agent) — старую команду убрать
[ -e /usr/local/sbin/netbird-login ] && sudo rm -f /usr/local/sbin/netbird-login
# права на файл — и при обычном make install (файл мог остаться 0600 root:root от прошлых версий)
if sudo test -f "$ENVF" && [ "$(sudo stat -c '%G %a' "$ENVF")" != "$GROUP 640" ]; then
	sudo chgrp "$GROUP" "$ENVF" && sudo chmod 0640 "$ENVF"
fi
[ -n "${NETBIRD_WORK:-}${NETBIRD_HOME:-}" ] || exit 0
# Заметка — строго «management_url: https://…». Опечатка в ключе или лишняя строка — ошибка с именем ключа
# (значения не печатаются), адрес не обновляется: утилита не угадывает.
url() {   # $1 — имя записи, $2 — заметка
	bad=$(printf '%s\n' "$2" | grep -v '^[[:space:]]*$' | grep -v '^[[:space:]]*management_url[[:space:]]*:' || true)
	if [ -n "$bad" ]; then
		key=$(printf '%s\n' "$bad" | head -n 1 | sed -n 's/^[[:space:]]*\([A-Za-z_][A-Za-z0-9_-]*\)[[:space:]]*:\([^/].*\)\{0,1\}$/\1/p')
		if [ -n "$key" ]; then
			echo "netbird: запись $1: незнакомый ключ «$key» (нужен ровно «management_url»)" >&2
		else
			echo "netbird: запись $1: строка не в виде «management_url: https://…»" >&2
		fi
		return 1
	fi
	v=$(printf '%s\n' "$2" | sed -n 's/^[[:space:]]*management_url[[:space:]]*:[[:space:]]*//p' | head -n 1 | sed 's/[[:space:]]*$//')
	[ -n "$v" ] || { echo "netbird: запись $1: нет строки «management_url: https://…»" >&2; return 1; }
	printf '%s' "$v"
}
rc=0
work=""; home=""
if [ -n "${NETBIRD_WORK:-}" ]; then work=$(url netbird-work "$NETBIRD_WORK") || rc=1; fi
if [ -n "${NETBIRD_HOME:-}" ]; then home=$(url netbird-home "$NETBIRD_HOME") || rc=1; fi
[ "$rc" = 0 ] || exit 1
new=$(printf "NETBIRD_WORK_URL='%s'\nNETBIRD_HOME_URL='%s'\n" "$work" "$home")
if [ "$(sudo cat "$ENVF" 2>/dev/null || true)" != "$new" ]; then
	printf '%s\n' "$new" | sudo sh -c "umask 077; install -d -m 0755 /etc/netguard; cat > $ENVF.new && chgrp $GROUP $ENVF.new && chmod 0640 $ENVF.new && mv $ENVF.new $ENVF"
	echo "netbird: адреса серверов обновлены из менеджера паролей"
fi

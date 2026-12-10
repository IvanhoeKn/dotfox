#!/bin/sh
# Bitwarden: приложение (.deb) и CLI `bw` — официальные сборки из GitHub-релизов bitwarden/clients.
# Запускается хуком post-packages из mise.desktop.toml при КАЖДОМ `mise bootstrap` → идемпотентен:
#   • стоит та же или более новая версия — ничего не качает и не трогает (не откатываем копию,
#     которую ты обновил руками);
#   • не стоит или стоит старее зафиксированной — качает, сверяет sha256, ставит.
# У Bitwarden нет APT-репозитория, а .deb сам НЕ обновляется (в исходниках desktop-v2026.11.0,
# apps/desktop/src/main/updater.main.ts: `linuxCanUpdate = false`) — новые версии приходят только
# через этот файл: поменять версию и sha256 ниже, прогнать bootstrap.
#
# Откуда версии и хеши (проверено 2026-12-10):
#   приложение  vault.bitwarden.com/download/?app=desktop&platform=linux&variant=deb → 302 на
#               github.com/bitwarden/clients/releases/download/desktop-v2026.11.0/bit-Bitwarden-2026.11.0-amd64.deb
#               sha256 = digest ассета в GitHub API = скачанный файл; sha512 совпал с bit-latest-linux.yml
#               того же релиза. Подписи у .deb нет (внутри только debian-binary, control, data),
#               GitHub-аттестаций у релиза нет — проверка только по хешу.
#   CLI         vault.bitwarden.com/download/?app=cli&platform=linux → 302 на
#               …/releases/download/cli-v2026.11.1/bw-bit-linux-2026.11.1.zip (один файл `bw`, ~155 МБ,
#               самодостаточный Node-бинарник). sha256 = digest ассета в GitHub API = скачанный файл.
#               Отдельных файлов *.sha256 в релизе нет, хотя bitwarden.com/help/cli о них пишет.
# Префикс `bit-` — коммерческая сборка (её раздаёт официальная страница загрузки); `oss-` — чисто
# GPL-сборка без части функций (device approval в CLI и т. п.). Берём `bit-`, как в официальных ссылках.
set -eu

DESKTOP_VERSION=2026.11.0
DESKTOP_SHA256=e8c95d91a96661ea827fbc0626d76a1ef7825ee54c8f46f23f218d7c1c88c95a
DESKTOP_URL=https://github.com/bitwarden/clients/releases/download/desktop-v$DESKTOP_VERSION/bit-Bitwarden-$DESKTOP_VERSION-amd64.deb

CLI_VERSION=2026.11.1
CLI_SHA256=4c074b8d7a4365075d6628a224f65f29e6797d806b0896850973997464346622
CLI_URL=https://github.com/bitwarden/clients/releases/download/cli-v$CLI_VERSION/bw-bit-linux-$CLI_VERSION.zip
# /usr/local/bin, а не ~/.local/bin: ~/.local/bin есть в PATH только у zsh, а `bw` нужен и тому,
# что запускает niri (плагин Noctalia `noctalia/bitwarden` зовёт `bw serve`).
CLI_DST=/usr/local/bin/bw

tmp=$(mktemp -d)
chmod 0755 "$tmp"          # apt читает .deb от пользователя _apt
trap 'rm -rf "$tmp"' EXIT

# скачать и сверить sha256 (не совпало — ошибка, ничего не ставим)
fetch() {
	curl -fsSL --retry 5 --retry-all-errors -o "$2" "$1"
	echo "$3  $2" | sha256sum -c --quiet -
}

# $1 < $2 по правилам версий Debian (2026.9.1 < 2026.11.0)
older() {
	dpkg --compare-versions "$1" lt "$2"
}

# 1. приложение
have=$(dpkg-query -W -f='${db:Status-Status} ${Version}' bitwarden 2>/dev/null || true)
case "$have" in
	"installed "*) have=${have#installed } ;;
	*) have= ;;    # нет пакета или он недоставлен/удалён с конфигами — ставим
esac
if [ -z "$have" ] || older "$have" "$DESKTOP_VERSION"; then
	echo "bitwarden: ставлю приложение $DESKTOP_VERSION${have:+ (было $have)}"
	fetch "$DESKTOP_URL" "$tmp/bitwarden.deb" "$DESKTOP_SHA256"
	sudo DEBIAN_FRONTEND=noninteractive apt-get install -y "$tmp/bitwarden.deb"
fi

# 2. CLI
have=
if [ -x "$CLI_DST" ]; then
	have=$("$CLI_DST" --version 2>/dev/null | head -n 1 || true)
	case "$have" in
		*[!0-9.]*) have= ;;   # не похоже на версию (битый файл) — ставим заново
	esac
fi
if [ -z "$have" ] || older "$have" "$CLI_VERSION"; then
	echo "bitwarden: ставлю CLI bw $CLI_VERSION${have:+ (было $have)}"
	fetch "$CLI_URL" "$tmp/bw.zip" "$CLI_SHA256"
	mkdir "$tmp/cli"
	unzip -q "$tmp/bw.zip" bw -d "$tmp/cli"
	test -f "$tmp/cli/bw"
	# рядом и одним переименованием: оборванная установка не оставит полфайла
	sudo install -o root -g root -m 0755 "$tmp/cli/bw" "$CLI_DST.new"
	sudo mv "$CLI_DST.new" "$CLI_DST"
fi

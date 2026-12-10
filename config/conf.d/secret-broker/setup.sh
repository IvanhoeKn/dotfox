#!/bin/sh
# secret-broker: сборка и установка `sb` (= secret-brokerd) из src/ этой папки.
# Запускается хуком post-packages из mise.desktop.toml при КАЖДОМ `mise bootstrap` → идемпотентен:
#   • BuildID (sha256 исходников, build.sh и образа) совпал с `sb version` — ничего не делает;
#   • иначе собирает в Docker-контейнере golang (по digest), гоняет gofmt/vet/тесты, ставит
#     /usr/local/bin/sb и ссылку secret-brokerd → sb, перезапускает пользовательскую службу.
#
# Почему Docker, а не Go через mise: тулчейн не попадает на хост и в mise.lock, версия Go и образ
# зафиксированы digest'ом (как rust-образ у yamusic/). Зависимость одна — BurntSushi/toml, её версия
# и хеш — в src/go.mod и src/go.sum (go проверяет хеш при скачивании, GOFLAGS=-mod=readonly).
# Новый Go: поменять GO_IMAGE (digest из Docker Hub: tags/<тег> → digest), прогнать bootstrap.
set -eu

# golang:1.27.5-trixie (Debian 13, как на машине), digest списка манифестов на 2026-12-10
GO_IMAGE=golang:1.27.5-trixie@sha256:523e75d7317f946a01ec5c2be132f9b54a7440a23c82cc1c05410652921e8001
DST=/usr/local/bin/sb
UNIT=dev.mise.secret-brokerd.service

HERE=$(dirname "$(readlink -f "$0")")
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# BuildID: хеши всех исходников (по имени файла), build.sh и образа — без конвейеров
(cd "$HERE/src" && find . -type f \( -name '*.go' -o -name go.mod -o -name go.sum \) -exec sha256sum {} + >"$tmp/sums")
sort -o "$tmp/sums" "$tmp/sums"
sha256sum "$HERE/build.sh" | cut -d' ' -f1 >>"$tmp/sums"
echo "$GO_IMAGE" >>"$tmp/sums"
set -- $(sha256sum "$tmp/sums")
id=$(printf '%.16s' "$1")

# policy.toml и items.toml проверяем при каждом прогоне: с ошибкой брокер отклоняет все запросы
check() {
	SB_CONFIG_DIR="$HERE" "$DST" check
}

have=$("$DST" version 2>/dev/null || true)
if [ "$have" = "sb $id" ] && [ -L /usr/local/bin/secret-brokerd ]; then
	check
	exit 0
fi

command -v docker >/dev/null || { echo "secret-broker: нужен Docker (модуль docker/)" >&2; exit 1; }
echo "secret-broker: собираю sb $id${have:+ (было: $have)} в Docker"
mkdir "$tmp/out"
# sudo docker: группа docker действует только со следующего входа (docker/mise.desktop.toml)
sudo docker run --rm --pull missing --network bridge --user "$(id -u):$(id -g)" \
	-v "$HERE/src:/src:ro" -v "$HERE/build.sh:/build.sh:ro" -v "$tmp/out:/out" \
	"$GO_IMAGE" sh /build.sh "$id"
test -x "$tmp/out/sb"
# рядом и одним переименованием: запущенный демон держит старый файл, новые клиенты берут новый
sudo install -o root -g root -m 0755 "$tmp/out/sb" "$DST.new"
sudo mv "$DST.new" "$DST"
sudo ln -sfn sb /usr/local/bin/secret-brokerd
echo "secret-broker: установлен $($DST version)"
check

# Служба появляется на шаге units (после хуков); при обновлении — перезапуск под новый бинарник.
if systemctl --user cat "$UNIT" >/dev/null 2>&1; then
	systemctl --user restart "$UNIT" || true
fi

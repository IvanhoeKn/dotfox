#!/bin/sh
# Noctalia — СВОЯ сборка: исходный пакет Debian с pkg.noctalia.dev (та же версия, что в репо) + наши
# патчи из patches/ (список и зачем — docs/upstream.md). Запускается хуком post-packages из
# mise.desktop.toml при КАЖДОМ `mise bootstrap` → идемпотентен:
#   • стоит noctalia версии PKG_VERSION или новее — ничего не делает;
#   • стоит официальная BASE_VERSION (apt поставил её раньше) — собирает в Docker и ставит три .deb
#     (noctalia, noctalia-data, fonts-noctalia-tabler: у них строгая зависимость по версии).
# Сборка ~10–15 мин. После установки — перезапустить Noctalia (pkill -x noctalia; niri msg action spawn
# -- noctalia) и вернуть «кофе», если он был.
#
# Новый релиз Noctalia: apt поставит его поверх (он новее +dotfoxN) — патч пропадёт, setup.sh об этом
# скажет. Тогда: BASE_VERSION, DSC_SHA256/ORIG_SHA256/DEBIAN_SHA256 (из .dsc), PKG_VERSION, проверить, что
# патчи ложатся, прогнать bootstrap. Поменял патч — подними dotfoxN.
set -eu

BASE_VERSION=5.7.0-1+deb13u1
PKG_VERSION=5.7.0-1+deb13u1+dotfox6   # > официального 5.7.0-1+deb13u1, < следующего 5.7.1-1…
POOL=https://pkg.noctalia.dev/deb/trixie
ORIG=noctalia_5.7.0.orig.tar.gz
DEBTAR=noctalia_5.7.0-1+deb13u1.debian.tar.xz
DSC=noctalia_5.7.0-1+deb13u1.dsc
ORIG_SHA256=f78248f5b91732517f4079d93d2af50cbcb7fe2b3af61ba519521abe1a314e1e
DEBTAR_SHA256=03df856c0ab34a50fc682ed04853eb0ca302249458dc76d5096112b09fe05246
DSC_SHA256=e4bf768139c8ca75cca9727e203d9abe678cf7ff471630ef3f6615ac7f4f7238
# Официальный образ Debian 13 по digest (2026-12-10).
IMAGE=debian:trixie@sha256:3cda3ca472ce45507a5109c6a3907093e24d9ae67d55954c9a07a45665dafba2

HERE=$(dirname "$(readlink -f "$0")")

have=$(dpkg-query -W -f='${db:Status-Status} ${Version}' noctalia 2>/dev/null || true)
case "$have" in
	"installed "*) have=${have#installed } ;;
	*) have= ;;
esac
if [ -n "$have" ] && dpkg --compare-versions "$have" ge "$PKG_VERSION"; then
	case "$have" in
		*+dotfox*) ;;
		*) echo "noctalia: стоит $have без наших патчей (новее $PKG_VERSION) — пересобери под новую версию (setup.sh)" >&2 ;;
	esac
	exit 0
fi
# своя прошлая сборка той же базы (…+dotfox1 при PKG_VERSION …+dotfox2) — пересобираем поверх
if [ -n "$have" ] && [ "$have" != "$BASE_VERSION" ] && [ "${have%+dotfox*}" != "$BASE_VERSION" ]; then
	echo "noctalia: стоит $have, патчи сделаны под $BASE_VERSION — не собираю, обнови setup.sh" >&2
	exit 0
fi

command -v docker >/dev/null || { echo "noctalia: нужен Docker (модуль docker/)" >&2; exit 1; }

echo "noctalia: собираю $PKG_VERSION в Docker (~10–15 мин)"
work=${XDG_CACHE_HOME:-$HOME/.cache}/dotfox/noctalia-build
rm -rf "$work"
mkdir -p "$work"
debdir=$(mktemp -d)
trap 'rm -rf "$work" "$debdir"' EXIT

fetch() { # файл sha256
	curl -fsSL --retry 3 -o "$work/$1" "$POOL/$(printf %s "$1" | sed 's/+/%2B/g')"
	echo "$2  $work/$1" | sha256sum -c --quiet - || { echo "noctalia: $1 — неверная sha256" >&2; exit 1; }
}
fetch "$ORIG" "$ORIG_SHA256"
fetch "$DEBTAR" "$DEBTAR_SHA256"
fetch "$DSC" "$DSC_SHA256"

# sudo docker: группа docker действует только со следующего входа в сессию (docker/mise.desktop.toml).
sudo docker run --rm --pull missing \
	-v "$work:/work" -v "$HERE/patches:/patches:ro" -v "$HERE/build.sh:/build.sh:ro" \
	-v "$HERE/nickh-archive-keyring.asc:/keyring.asc:ro" \
	"$IMAGE" sh /build.sh "$PKG_VERSION" "$(id -u)" "$(id -g)"

# apt читает .deb от пользователя _apt, а домашний каталог закрыт — кладём в отдельный /tmp-каталог.
chmod 0755 "$debdir"
for p in noctalia noctalia-data fonts-noctalia-tabler; do
	install -m 0644 "$work"/"${p}_${PKG_VERSION}"_*.deb "$debdir/$p.deb"
done
sudo DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
	"$debdir/noctalia.deb" "$debdir/noctalia-data.deb" "$debdir/fonts-noctalia-tabler.deb"
echo "noctalia: установлен $PKG_VERSION — перезапусти Noctalia, чтобы он подхватился"

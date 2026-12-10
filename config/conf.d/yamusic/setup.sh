#!/bin/sh
# yamusic-rs (Яндекс Музыка RS) — СВОЯ сборка: тег апстрима + наш патч patches/*.patch, .deb.
# Запускается хуком post-packages из mise.desktop.toml при КАЖДОМ `mise bootstrap` → идемпотентен:
#   • стоит пакет yamusic-rs версии PKG_VERSION или новее — ничего не делает (мгновенно);
#   • нет или старее — клонирует тег, сверяет коммит, накладывает патч, собирает в Docker-контейнере
#     (тулчейн Rust на хост не ставится), ставит .deb через apt. Сборка ~17 мин на i5-13500H
#     (lint + тесты + release с LTO); образ rust:…-slim-trixie (~1,3 ГБ) остаётся в Docker.
#
# Почему сами: в апстриме нет команд снаружи (--wave, --liked, --like, --wave-settings, MPRIS userRating
# и yamusic:source) для виджета и горячих клавиш; патч и его описание — ~/yt-notes/research/yamusic/patch/README.md. Форка на GitHub
# пока нет (агенту нельзя создавать репозитории) — патч лежит здесь.
#
# Новый релиз апстрима: UPSTREAM_TAG, UPSTREAM_COMMIT (git ls-remote … refs/tags/vX.Y.Z), PKG_VERSION
# (X.Y.Z+dotfox1); проверить, что патч ложится (`git apply --check`), прогнать bootstrap.
# Поменял патч — подними dotfoxN в PKG_VERSION, иначе машины его не пересоберут.
set -eu

UPSTREAM_REPO=https://github.com/SpolzerMod/yamusic-rs
UPSTREAM_TAG=v1.2.1
UPSTREAM_COMMIT=324e8cd6bc6d0f3d459658dcb24c106cd3c8d4fd
PKG_VERSION=1.2.1+dotfox2   # > 1.2.1-1 официального .deb, < 1.2.2-1 следующего
# Официальный образ Rust (Debian 13, та же glibc, что на машине), по digest (2026-12-10, rustc 1.100.1;
# проект требует ≥ 1.95). cargo-deb — тот же инструмент, что в CI проекта, версия зафиксирована.
RUST_IMAGE=rust:1.100.1-slim-trixie@sha256:391b75c3f92c9be38199a8c5b93a4e05394f1b33e288aac99f327706f918a578
CARGO_DEB_VERSION=3.8.0

HERE=$(dirname "$(readlink -f "$0")")

have=$(dpkg-query -W -f='${db:Status-Status} ${Version}' yamusic-rs 2>/dev/null || true)
case "$have" in
	"installed "*) have=${have#installed } ;;
	*) have= ;;
esac
if [ -n "$have" ] && dpkg --compare-versions "$have" ge "$PKG_VERSION"; then
	case "$have" in
		*+dotfox*) ;;
		*) echo "yamusic-rs: стоит $have без нашего патча (новее $PKG_VERSION) — не откатываю, обнови PKG_VERSION" >&2 ;;
	esac
	exit 0
fi

command -v docker >/dev/null || { echo "yamusic-rs: нужен Docker (модуль docker/)" >&2; exit 1; }
command -v git >/dev/null || { echo "yamusic-rs: нужен git" >&2; exit 1; }

echo "yamusic-rs: собираю $PKG_VERSION${have:+ (было $have)} в Docker, ~17 мин"
# Каталог сборки — в ~/.cache, не в /tmp (tmpfs: target/ занимает несколько ГБ). Удаляется в конце.
work=${XDG_CACHE_HOME:-$HOME/.cache}/dotfox/yamusic-build
rm -rf "$work"
mkdir -p "$work"
debdir=$(mktemp -d)
trap 'rm -rf "$work" "$debdir"' EXIT

git -c advice.detachedHead=false clone -q --depth 1 --branch "$UPSTREAM_TAG" "$UPSTREAM_REPO" "$work/src"
got=$(git -C "$work/src" rev-parse HEAD)
if [ "$got" != "$UPSTREAM_COMMIT" ]; then
	echo "yamusic-rs: тег $UPSTREAM_TAG указывает на $got, а не на $UPSTREAM_COMMIT — тег перевесили, не собираю" >&2
	exit 1
fi
for p in "$HERE"/patches/*.patch; do
	git -C "$work/src" apply "$p"
done

# sudo docker: группа docker действует только со следующего входа в сессию (docker/mise.desktop.toml).
# Контейнер работает от root (ставит -dev пакеты в себя), результат отдаёт нам через chown.
sudo docker run --rm --pull missing \
	-v "$work/src:/src" -v "$HERE/build.sh:/build.sh:ro" \
	"$RUST_IMAGE" sh /build.sh "$PKG_VERSION" "$CARGO_DEB_VERSION" "$(id -u)" "$(id -g)"

deb=$(ls "$work"/src/target/debian/yamusic-rs_"$PKG_VERSION"_*.deb)
# apt читает .deb от пользователя _apt, а домашний каталог закрыт (0700) — кладём рядом в /tmp
chmod 0755 "$debdir"
install -m 0644 "$deb" "$debdir/yamusic-rs.deb"
# Recommends (xdg-utils, zenity | kdialog) не ставим: xdg-open уже есть, zenity нужен только для
# выбора файлов (обложка плейлиста, локальные треки).
sudo DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends "$debdir/yamusic-rs.deb"
echo "yamusic-rs: установлен $PKG_VERSION"

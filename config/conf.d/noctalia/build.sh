#!/bin/sh
# Сборка Noctalia с нашими патчами ВНУТРИ контейнера debian:trixie (его запускает setup.sh, на хост ничего
# не ставится). Берём исходный пакет Debian того же мейнтейнера (dsc с pkg.noctalia.dev), кладём патчи
# в debian/patches, собираем три .deb с версией $1.
# Монтируется: /work (исходники dsc + сюда же результат), /patches (наши *.patch), /keyring.asc.
# Аргументы: $1 — версия пакета (5.7.0-1+deb13u1+dotfox1), $2:$3 — uid:gid владельца результата.
set -eu
DEB_VERSION=$1
OWNER=$2:$3
trap 'chown -R "$OWNER" /work' EXIT

export DEBIAN_FRONTEND=noninteractive
echo 'Acquire::Retries "5";' > /etc/apt/apt.conf.d/80retries
# Репозиторий Noctalia: из trixie-backports берём только wayland-protocols (>= 1.48 — XML-описания
# протоколов, в Debian 13 есть 1.44). Остальное — из обычного trixie, чтобы готовый пакет зависел от тех же
# библиотек, что официальный, а не от бэкпортов libwayland/libxkbcommon.
apt-get update -qq
apt-get install -y -qq --no-install-recommends ca-certificates dpkg-dev build-essential >/dev/null
mkdir -p /etc/apt/keyrings
cp /keyring.asc /etc/apt/keyrings/nickh-archive-keyring.asc
cat > /etc/apt/sources.list.d/noctalia.sources <<'EOF'
Types: deb
URIs: https://pkg.noctalia.dev/deb/
Suites: trixie/ trixie-backports/
Signed-By: /etc/apt/keyrings/nickh-archive-keyring.asc
EOF
apt-get update -qq
apt-get install -y -qq --no-install-recommends wayland-protocols/trixie-backports >/dev/null

cd /work
rm -rf src
dpkg-source -x --no-check ./*.dsc src >/dev/null
cd src
# Порядок — из /patches/series (без него — по алфавиту).
if [ -f /patches/series ]; then
	list=$(grep -v -e '^#' -e '^[[:space:]]*$' /patches/series | sed 's|^|/patches/|')
else
	list=$(ls /patches/*.patch)
fi
for p in $list; do
	name=dotfox-$(basename "$p")
	cp "$p" "debian/patches/$name"
	echo "$name" >> debian/patches/series
done
{
	printf 'noctalia (%s) trixie; urgency=medium\n\n' "$DEB_VERSION"
	printf '  * dotfox: local patches (github.com/IvanhoeKn/dotfox, config/conf.d/noctalia/patches).\n\n'
	printf ' -- dotfox <dotfox@localhost>  %s\n\n' "$(date -R)"
	cat debian/changelog
} > debian/changelog.new
mv debian/changelog.new debian/changelog

apt-get build-dep -y -qq ./ >/dev/null
# Патчи накладываются при сборке (quilt); проверим, что ложатся, до долгой сборки.
dpkg-source --before-build . >/dev/null

# Тест нашего кода. Сборка пакета идёт с -Dtests=disabled (debian/rules), полный набор тестов Noctalia
# тянет зависимости, которых в пакете нет, — поэтому собираем и гоняем только свой тест.
g++ -std=c++23 -Wall -Wextra -Werror -I. -Isrc -o /tmp/wake_key_guard_test \
	tests/lockscreen_wake_key_guard_test.cpp src/shell/lockscreen/wake_key_guard.cpp
/tmp/wake_key_guard_test
echo "noctalia: тест lockscreen_wake_key_guard — ок"
g++ -std=c++23 -Wall -Wextra -Werror -I. -Isrc -o /tmp/lockscreen_minimal_test \
	tests/lockscreen_minimal_test.cpp src/shell/lockscreen/lockscreen_minimal.cpp
/tmp/lockscreen_minimal_test
echo "noctalia: тест lockscreen_minimal — ок"

dpkg-buildpackage -b -uc -us -j"$(nproc)" >/work/build.log 2>&1 || { tail -60 /work/build.log; exit 1; }
ls -1 /work/*.deb

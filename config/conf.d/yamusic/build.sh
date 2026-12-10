#!/bin/sh
# Сборка yamusic-rs ВНУТРИ контейнера rust:*-slim-trixie (его запускает setup.sh, на хост ничего не ставится).
# /src — исходники тега + наш патч (смонтированы), результат — /src/target/debian/*.deb.
# Аргументы: $1 — версия пакета (1.2.1+dotfox1), $2 — версия cargo-deb, $3:$4 — uid:gid владельца результата.
set -eu
DEB_VERSION=$1
CARGO_DEB_VERSION=$2
OWNER=$3:$4
# target/ создаёт root — отдаём владельцу и при ошибке, иначе setup.sh не сможет его удалить
trap 'chown -R "$OWNER" /src' EXIT

export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
# Зависимости сборки — из .github/workflows/build.yml проекта (job linux) + то, чего нет в slim-образе:
# g++ (libstdc++ для Skia), pkg-config, curl (skia-bindings качает готовую Skia с GitHub),
# dpkg-dev (dpkg-shlibdeps: без него cargo-deb не впишет в Depends libasound2t64, libfontconfig1 и т. п.).
apt-get install -y -qq --no-install-recommends \
	g++ pkg-config curl ca-certificates dpkg-dev \
	libasound2-dev libfontconfig1-dev libfreetype-dev libwayland-dev libxkbcommon-dev \
	libxkbcommon-x11-dev libx11-dev libx11-xcb-dev libxcursor-dev libxi-dev libxrandr-dev >/dev/null
rustup component add clippy

cd /src
# Как в README проекта: clippy -D warnings и тесты (алиасы из .cargo/config.toml, профиль fast),
# потом релиз (Cargo.toml: opt-level 3, lto, codegen-units 1, strip, panic=abort).
cargo lint
cargo tests
cargo build --release --locked
cargo install --locked --version "$CARGO_DEB_VERSION" cargo-deb
cargo deb --no-build --deb-version "$DEB_VERSION"

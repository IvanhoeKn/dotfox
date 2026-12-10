#!/bin/sh
# Telegram Desktop: первая установка официальной сборки с telegram.org в домашний каталог.
# Запускается хуком post-packages из mise.desktop.toml при КАЖДОМ `mise bootstrap` → идемпотентен:
#   • Telegram уже стоит — ничего не качает и не трогает: дальше версию ведёт его встроенный апдейтер,
#     хук не должен откатывать обновлённую копию на зафиксированную здесь версию;
#   • не стоит — качает архив, сверяет sha256, кладёт в ~/.local/opt/Telegram.
# Ссылка ~/.local/bin/telegram и временный пункт лаунчера (до первого запуска) — тоже здесь.
#
# Откуда версия и хеш (2026-12-10): https://telegram.org/dl/desktop/linux → 302 на
# td.telegram.org/linux-x64/td-setup-linux-x64-7.5.2.tar.xz; тот же файл в GitHub-релизе v7.5.2
# (github.com/telegramdesktop/tdesktop/releases), digest из GitHub API совпал со скачанным.
# Новая версия нужна только для НОВЫХ машин: поменять версию и sha256 ниже.
set -eu

TG_VERSION=7.5.2
TG_SHA256=c7a750dab53ae250e778d7b9ed2980fc81c78b5e5330ba1343c121e98fc0406b
TG_URL=https://td.telegram.org/linux-x64/td-setup-linux-x64-$TG_VERSION.tar.xz

DEST=$HOME/.local/opt/Telegram
LINK=$HOME/.local/bin/telegram
APPS=${XDG_DATA_HOME:-$HOME/.local/share}/applications

# 1. сама программа
if [ -x "$DEST/Telegram" ]; then
	:   # стоит (возможно, уже обновилась сама) — не трогаем
elif [ -e "$DEST" ]; then
	echo "telegram: $DEST есть, но без исполняемого Telegram — разберись руками (rm -rf и bootstrap заново)" >&2
	exit 1
else
	echo "telegram: ставлю $TG_VERSION в $DEST"
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	curl -fsSL --retry 5 --retry-all-errors -o "$tmp/tg.tar.xz" "$TG_URL"
	echo "$TG_SHA256  $tmp/tg.tar.xz" | sha256sum -c --quiet -
	mkdir "$tmp/x"
	tar -xJf "$tmp/tg.tar.xz" -C "$tmp/x" --no-same-owner
	test -x "$tmp/x/Telegram/Telegram"
	test -x "$tmp/x/Telegram/Updater"
	mkdir -p "${DEST%/*}"
	# сначала рядом, потом одним переименованием: оборванная установка не оставит полкаталога
	rm -rf "$DEST.new"
	mv "$tmp/x/Telegram" "$DEST.new"
	mv "$DEST.new" "$DEST"

	# Временный пункт лаунчера — только если Telegram ещё ни разу не запускался (своего .desktop нет).
	# Имя telegram.desktop выбрано нарочно: при первом запуске Telegram сам удаляет его и пишет свой
	# org.telegram.desktop._<хеш>.desktop (исходники v7.5.2, platform/linux/specific_linux.cpp),
	# так что дубля в лаунчере не будет.
	if ! ls "$APPS"/org.telegram.desktop*.desktop >/dev/null 2>&1; then
		mkdir -p "$APPS"
		cat > "$APPS/telegram.desktop" <<EOF
[Desktop Entry]
Name=Telegram
Comment=New era of messaging
Exec=$DEST/Telegram -- %U
Icon=org.telegram.desktop
Terminal=false
StartupWMClass=TelegramDesktop
Type=Application
Categories=Chat;Network;InstantMessaging;Qt;
MimeType=x-scheme-handler/tg;
EOF
	fi
fi

# 2. команда telegram в PATH (~/.local/bin)
if [ "$(readlink "$LINK" 2>/dev/null || true)" != "$DEST/Telegram" ]; then
	mkdir -p "${LINK%/*}"
	ln -sfn "$DEST/Telegram" "$LINK"
	echo "telegram: $LINK → $DEST/Telegram"
fi

# 3. значок. В архиве с telegram.org значков нет: Telegram кладёт свой только при первом запуске, а до
#    этого в лаунчере пусто (Icon=org.telegram.desktop не находится). Берём те же PNG, что ставит сборка
#    Telegram (CMake: Resources/art/icon<N>.png → hicolor/<N>x<N>/apps/org.telegram.desktop.png) из тега
#    v7.5.2 на GitHub, по sha256. Уже есть — не трогаем.
ICONS=${XDG_DATA_HOME:-$HOME/.local/share}/icons/hicolor
ART=https://raw.githubusercontent.com/telegramdesktop/tdesktop/v$TG_VERSION/Telegram/Resources/art
while read -r size sum; do
	dst=$ICONS/${size}x$size/apps/org.telegram.desktop.png
	[ -s "$dst" ] && continue
	mkdir -p "${dst%/*}"
	curl -fsSL --retry 5 --retry-all-errors -o "$dst.new" "$ART/icon$size.png"
	if echo "$sum  $dst.new" | sha256sum -c --quiet -; then
		mv "$dst.new" "$dst"
		echo "telegram: значок $size×$size"
	else
		rm -f "$dst.new"
		exit 1
	fi
done <<EOF
16 ea1f36152b143cc2664daef5026656d55be2230ed42d43628e17ef7d2fff718c
32 9e4180c78c895783b4559c5e1a7868a2c9aa30a29969fe5dbe9a4ce4cf5cde6c
48 041b78681a35f07c3c929662fc66b6592c88588dc7297a5394ef7f923f2118e2
64 554dff9f55697d4e8ec69e9aa53678aa5dae3e91aa13adc3b115526d8d51dfc9
128 731431e47a5bc91c697d25c3a54fe7ba004752f5b66e0f282c47588ff7a314e6
256 3fb1400c7dc9bbc3b5cb3ffedcbf4a9b09c53e28b57a7ff33a8a6b9048864090
512 e297771c75bd2f81d637a3234f83568be62092f67d16946be23895fa92fa7119
EOF

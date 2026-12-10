#!/bin/sh
# Hermes Agent + Desktop: первая установка официальным установщиком в домашний каталог.
# Хук post-packages из mise.desktop.toml, на КАЖДОМ `mise bootstrap` → идемпотентен:
#   • hermes уже стоит — ничего не делает (версию ведёт `hermes update`, откатывать нельзя);
#   • не стоит — берёт install.sh из тега релиза, сверяет sha256 и запускает без вопросов.
# Флаги установщика:
#   --channel stable        дальше `hermes update` идёт по выпускам, а не по каждому коммиту;
#   --non-interactive       мастер настройки не запускаем: модель, вход и подключение к серверу — в окне;
#   --include-desktop       собрать окно Hermes Desktop (`hermes desktop`);
#   --no-gateway-service    фоновый шлюз на ноутбуке не нужен: агенты работают на сервере.
# Откуда версия и хеш (2026-12-11): github.com/NousResearch/hermes-agent, тег v1.0.0 (последний стабильный),
# scripts/install.sh — тот же установщик, что отдаёт hermesagent.com/install.sh.
# Новая версия нужна только для НОВЫХ машин: поменять тег и sha256 ниже.
set -eu

HERMES_TAG=v1.0.0
INSTALL_SHA256=834210f073bf44b46d7831cb909287a5582de9dcad322c76e8fd7a70339faa39
URL=https://raw.githubusercontent.com/NousResearch/hermes-agent/$HERMES_TAG/scripts/install.sh
APPS=${XDG_DATA_HOME:-$HOME/.local/share}/applications

if [ -x "$HOME/.local/bin/hermes" ]; then
	:   # стоит (возможно, уже обновился сам) — не трогаем
else
	echo "hermes: ставлю $HERMES_TAG (~/.hermes/hermes-agent), окно Desktop собирается 5–15 мин"
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	curl -fsSL --retry 5 --retry-all-errors -o "$tmp/install.sh" "$URL"
	echo "$INSTALL_SHA256  $tmp/install.sh" | sha256sum -c --quiet -
	bash "$tmp/install.sh" --channel stable --non-interactive --include-desktop --no-gateway-service </dev/null
fi

# Окно Desktop. Установщик собирает его вместе с остальным, но если сборка упала (2026-12-11: не было g++),
# сам hermes уже стоит и повторно установщик не запустится — дособираем отдельно. Пункт в лаунчере
# (~/.local/share/applications/com.nousresearch.hermes.desktop) кладёт сама сборка.
if [ ! -x "$HOME/.hermes/hermes-agent/apps/desktop/release/linux-unpacked/Hermes" ]; then
	echo "hermes: собираю окно Desktop (5–15 мин)"
	"$HOME/.local/bin/hermes" desktop --build-only </dev/null
fi
# прежний самодельный пункт лаунчера — дубль того, что кладёт сборка
rm -f "$APPS/hermes-desktop.desktop"

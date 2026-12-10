#!/bin/sh
# make secrets: ссылки из config/refs/*.refs → значения в окружение → mise bootstrap.
#   ИМЯ=sb://<запись>/<поле> — посредник секретов `sb` (одно окно в Noctalia на весь список). Какой менеджер
#                              паролей стоит за записью, знает только config/conf.d/secret-broker/items.toml —
#                              ни refs, ни модули от него не зависят (сменить менеджер = поменять items.toml).
# Значения живут только в окружении mise bootstrap (и его хуков), на диск их пишут сами модули.
# Аргументы: $1 — корень репо, $2 — путь к mise.
set -eu
REPO=$1
MISE=$2

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cat "$REPO"/config/refs/*.refs >"$tmp/all.refs"

set -- "$MISE" bootstrap --yes
if grep -Eq '^[[:space:]]*(export[[:space:]]+)?[A-Za-z_][A-Za-z0-9_]*=["'\'']?sb://' "$tmp/all.refs"; then
	command -v sb >/dev/null || { echo "в refs есть sb://, а посредника sb ещё нет: make install" >&2; exit 1; }
	set -- sb run --env-file "$tmp/all.refs" --reason "make secrets → mise bootstrap" -- "$@"
else
	echo "в config/refs/*.refs нет ни одной ссылки — нечего подставлять" >&2
fi
cd "$HOME"
# без exec: временный каталог убирает trap после выхода
"$@"

#!/bin/sh
# make secrets: ссылки из config/refs/*.refs → значения в окружение → mise bootstrap.
#   ИМЯ=sb://<запись>/<поле> — посредник секретов `sb` (Bitwarden; одно окно в Noctalia на весь список,
#                              запись → менеджер — config/conf.d/secret-broker/items.toml);
#   ИМЯ=op://…               — 1Password CLI (`op run`), пока там что-то осталось.
# Значения живут только в окружении mise bootstrap (и его хуков), на диск их пишут сами модули.
# Аргументы: $1 — корень репо, $2 — путь к mise.
set -eu
REPO=$1
MISE=$2

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cat "$REPO"/config/refs/*.refs >"$tmp/all.refs"

# строки op:// — в отдельный файл: `op run` грузит ВСЕ переменные файла и перетёр бы значения sb://
# буквальным текстом ссылки
grep -E '^[[:space:]]*(export[[:space:]]+)?[A-Za-z_][A-Za-z0-9_]*=["'\'']?op://' "$tmp/all.refs" >"$tmp/op.refs" || true
has_sb=0
if grep -Eq '^[[:space:]]*(export[[:space:]]+)?[A-Za-z_][A-Za-z0-9_]*=["'\'']?sb://' "$tmp/all.refs"; then
	has_sb=1
fi

set -- "$MISE" bootstrap --yes
if [ -s "$tmp/op.refs" ]; then
	command -v op >/dev/null || { echo "в refs есть op://, а 1Password CLI (op) не установлен" >&2; exit 1; }
	set -- op run --env-file="$tmp/op.refs" -- "$@"
fi
if [ "$has_sb" = 1 ]; then
	command -v sb >/dev/null || { echo "в refs есть sb://, а посредника sb ещё нет: make install" >&2; exit 1; }
	set -- sb run --env-file "$tmp/all.refs" --reason "make secrets → mise bootstrap" -- "$@"
fi
if [ "$#" = 3 ]; then
	echo "в config/refs/*.refs нет ни одной ссылки — нечего подставлять" >&2
fi
cd "$HOME"
# без exec: временный каталог убирает trap после выхода
"$@"

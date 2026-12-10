#!/bin/sh
# 1Password: бинарные ключи APT-репо и debsig — туда же и теми же байтами, что пишет postinst
# пакета (`curl …/1password.asc | gpg --dearmor`), см. mise.desktop.toml рядом. mise [bootstrap.files]
# пишет только текст, поэтому ключи — этим скриптом.
# Запускается хуком pre-packages при КАЖДОМ `mise bootstrap` → идемпотентен: пишет файл, только
# если его нет или он отличается.
# Ключ берём из репо (1password.asc), а не из сети, и сверяем отпечаток с официальным
# (support.1password.com/install-linux). Обновить ключ: скачать заново, сверить отпечаток в доке.
set -eu

FPR=3FEF9748469ADBE15DA7CA80AC2D62742012EA22
HERE=$(dirname "$(readlink -f "$0")")
ASC="$HERE/1password.asc"

# ровно один ключ, и это ключ 1Password
fprs=$(gpg --batch --show-keys --with-colons "$ASC" | awk -F: '$1 == "pub" { want = 1; next } want && $1 == "fpr" { print $10; want = 0 }')
if [ "$fprs" != "$FPR" ]; then
  echo "1password: в $ASC ключи '$fprs', ожидался только $FPR — ничего не пишу" >&2
  exit 1
fi

tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT
gpg --batch --dearmor < "$ASC" > "$tmp"

for dst in /usr/share/keyrings/1password-archive-keyring.gpg \
           /usr/share/debsig/keyrings/AC2D62742012EA22/debsig.gpg; do
  if ! cmp -s "$tmp" "$dst"; then
    sudo install -D -o root -g root -m 0644 "$tmp" "$dst"
    echo "1password: записан $dst"
  fi
done

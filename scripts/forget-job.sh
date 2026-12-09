#!/bin/sh
# Полная зачистка слоя работы: make forget JOB=<слой> [CONFIRM=yes]
# Без CONFIRM=yes только печатает, что будет сделано.
set -eu

job="${1:-}"
confirm="${2:-}"
repo="$(cd "$(dirname "$0")/.." && pwd)"
mise="${MISE:-$HOME/.local/bin/mise}"

if [ -z "$job" ]; then
  echo "Укажи слой: make forget JOB=<слой>" >&2
  exit 1
fi
case "$job" in
  desktop|asus|intel-gpu|nvidia|vivobook|work-laptop)
    echo "'$job' — не слой работы" >&2
    exit 1 ;;
esac

# Файлы слоя: conf.d/*/mise.<job>.toml и config.<job>.toml
files=$(find "$repo/config" -name "mise.$job.toml" -o -name "config.$job.toml" | sort)

# apt-пакеты ("apt:имя" = …) и apt-источники ([bootstrap.apt.sources.имя]) из этих файлов
pkgs=""
sources=""
for f in $files; do
  pkgs="$pkgs $(sed -n 's/^[[:space:]]*"apt:\([^":]*\)[^"]*".*/\1/p' "$f")"
  sources="$sources $(sed -n 's/^\[bootstrap\.apt\.sources\.\([A-Za-z0-9_.-]*\)\].*/\1/p' "$f")"
  sources="$sources $(sed -n 's/^[[:space:]]*\([A-Za-z0-9_.-]*\)[[:space:]]*=[[:space:]]*{.*uris.*/\1/p' "$f")"
done
pkgs=$(echo $pkgs)
sources=$(echo $sources)

echo "Слой: $job"
echo "Файлы слоя в репо:"; for f in $files; do echo "  ${f#$repo/}"; done
echo "1. mise bootstrap unapply $job  (симлинки, файлы, user-сервисы слоя)"
echo "2. apt-get remove: ${pkgs:-—}"
echo "3. удалить apt-источники: $(for s in $sources; do printf '/etc/apt/sources.list.d/mise-%s.sources ' "$s"; done)"
echo "4. rm -rf $HOME/work/$job  $HOME/.config/mise/$job.local.toml"
echo "5. руками: убрать '$job' из [env_sets] в config/miserc.toml, удалить файлы слоя, закоммитить"

if [ "$confirm" != "yes" ]; then
  echo
  echo "Это план. Выполнить: make forget JOB=$job CONFIRM=yes"
  exit 0
fi

"$mise" bootstrap unapply "$job" --yes
[ -n "$pkgs" ] && sudo apt-get remove -y $pkgs
for s in $sources; do sudo rm -f "/etc/apt/sources.list.d/mise-$s.sources"; done
rm -rf "$HOME/work/$job" "$HOME/.config/mise/$job.local.toml"
echo "Готово. Остался шаг 5 (руками в репо)."

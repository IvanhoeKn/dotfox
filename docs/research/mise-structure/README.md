# Структура dotfiles-репо на mise bootstrap

> Исследование от 2026-12-08. Решение внесено в [`docs/plan.md`](../../plan.md), раздел 2.

| Файл | Что внутри |
|---|---|
| [`mise-docs.md`](mise-docs.md) | Документация mise: модель (global config / `--config-dir` / bootstrap project / setup repo), выбор машины (`env_sets`, `miserc.local.toml`), модули (conf.d-папки, `config.<env>.toml`, groups, variants), слияние записей, lockfile, секреты, удаление, будущие ВМ и серверы, подводные камни, рекомендуемое дерево |
| [`known-users.md`](known-users.md) | Как устроены mise-репо у других: jdx, Мокевнин, Omarchy, TechDufus, eggplants/mb, jaeheonji, nettlesh, Nick Nisi и др.; общие паттерны и что взять |
| [`mise-community.md`](mise-community.md) | Зрелость bootstrap/dotfiles: история фич по релизам, позиция jdx в discussions, открытые баги (#16614), ловушки на Debian, сравнение с chezmoi |

## Главное

- Папка = программа (`config/conf.d/<прога>/`), слой = пометка в имени файла
  (`mise.desktop.toml`, `mise.<машина>.toml`), машина = список слоёв в `[env_sets]`.
- Выбор машины явный, в `miserc.local.toml`; по hostname никто не выбирает.
- Каталог mise в репо не называть `mise/` (баг #16614 с двумя путями к одному конфигу).
- apt-пакеты и источники mise не удаляет; `unapply` снимает файлы и симлинки слоя.

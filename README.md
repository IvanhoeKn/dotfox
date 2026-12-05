# dotfiles

Воспроизводимая рабочая станция и серверы на **Debian 13**: niri + Noctalia + Ghostty на
десктопе, Neovim/LazyVim и ИИ-агенты на сервере. Всё ставится через **mise bootstrap**.

> Статус: проектирование. Конфигов пока нет, решения и план лежат в [`docs/plan.md`](docs/plan.md).

## Как будет работать (цель)

```sh
# чистый Debian 13
curl https://mise.run | sh
git clone git@github.com:<user>/dotfiles.git ~/dotfiles && cd ~/dotfiles
echo 'env = ["work-laptop"]' > ~/.config/mise/miserc.local.toml   # выбор машины
mise bootstrap
```

## Структура (планируемая)

```
dotfiles/
├── miserc.toml               # env_sets: машина = роль + железо + хост
├── config.toml               # база: общая для всех машин
├── config.<env>.toml         # слои: desktop, server, intel-gpu, vivobook, work-laptop…
├── mise.lock                 # точные версии
├── home/                     # общее зеркало $HOME (симлинки)
├── hosts/<имя>/home/         # хостовые файлы (мониторы, масштаб и т.п.)
└── docs/
    ├── plan.md               # решения и план
    └── prompts/              # промпты для отдельных исследовательских сессий
```

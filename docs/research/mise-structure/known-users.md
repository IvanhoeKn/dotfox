# Как известные разработчики организуют mise: `bootstrap`, `[dotfiles]`, `conf.d`, env/env_sets

Исследование от 2026-12-08. Все репозитории ниже я открыл сам: дерево через `api.github.com/.../git/trees`,
файлы через `raw.githubusercontent.com` или `git clone --depth 1` в scratch (ничего не запускал и не
устанавливал). Звёзды и даты взяты из GitHub API на 2026-12-08. «Последний коммит» — дата HEAD
основной ветки.

Ограничения: `gh` не установлен, без токена GitHub code search недоступен
(`gh search code '[bootstrap.packages]'` выполнить не удалось). Кандидатов искал через repo search API
(`mise dotfiles`, `mise bootstrap in:description`, `mise workstation`, `topic:dotfiles mise`), веб-поиск,
блог jdx и обсуждения в jdx/mise. Публичных примеров с `mise bootstrap` много, но почти у всех
меньше 20★: функция вышла в 2026 году. Поэтому кроме звёзд я отбирал по качеству: многомашинность, Linux
desktop, внятная структура.

---

## Сводная таблица

| # | Репозиторий | Кто | ★ | Последний коммит | ОС | Как выбирается конфиг машины | Главное, что стоит взять |
|---|---|---|---|---|---|---|---|
| 1 | [mokevnin/dotfiles](https://github.com/mokevnin/dotfiles) | Кирилл Мокевнин (Hexlet) | 444 | 2026-12-05 | macOS | никак: одна машина, один `config.toml` | `home/` повторяет `$HOME`, `--config-dir`, `[doctor.checks]`, CI с `bootstrap --dry-run`, `min_version` + задача `news` |
| 2 | jdx/dotfiles (приватный) и [jdx/dotfiles-ng](https://github.com/jdx/dotfiles-ng) | Jeff Dickey, автор mise | 2 (ng) | 2026-10-05 | macOS (+Linux desktop) | track-режим + `--adopt`; env «work/home» описаны только в предложении для Omarchy | официальный путь автора: `mise dot track` + history-watch + `mise bootstrap --adopt` |
| 3 | [basecamp/omarchy](https://github.com/basecamp/omarchy) | DHH / 37signals | — (не проверил: упёрся в лимит API) | 2026-12-07 | Arch | — | mise только для языковых runtime (`mise use -g`), сам Omarchy через mise ничего не ставит |
| 4 | [TechDufus/dotfiles](https://github.com/TechDufus/dotfiles) | TechDufus (YouTube/стримы) | 415 | 2026-12-07 | Omarchy (Arch) + macOS | `miserc.local.toml` генерирует обёртка: `env=["omarchy","work"]`, `auto_env=true` | модуль = папка `conf.d/<app>/` с `mise.toml`, `mise.linux.toml`, `mise.macos.toml`, `mise.omarchy.toml`; work/personal как отдельная ось |
| 5 | [eggplants/mb](https://github.com/eggplants/mb) (раньше `eggplants/mise-bootstrap`) | eggplants | 1 | 2026-12-03 | Ubuntu desktop/server, Debian 13 (NanoPi), macOS, Termux, Windows | `miserc.local.toml` с упорядоченным списком: `["linux","ubuntu","desktop"]`, `auto_env=false` | слои base→distro→role, guard с проверкой хоста (fail closed), `write_targets`, CI с dry-run каждой комбинации |
| 6 | [jaeheonji/dotfiles](https://github.com/jaeheonji/dotfiles) | Jaeheon Ji | 10 | 2026-12-01 | Arch, Fedora, macOS, WSL | `-E ... --save-env` и `[env_sets]` в `miserc.toml` | `env_sets`, numbered `conf.d`, `dotfile_groups`, профиль **noctalia**, тесты в контейнерах |
| 7 | [nettlesh/dotfiles](https://github.com/nettlesh/dotfiles) | nettlesh | 19 | 2026-10-23 | CachyOS + macOS | `~/.config/mise/miserc.toml`: `env=["desktop","personal","cachyos"]`; ОС через `auto_env` | роли `desktop / work / personal / restricted / cachyos`, `env = "cachyos"` у пакета, `state="absent"` |
| 8 | [nicknisi/dotfiles](https://github.com/nicknisi/dotfiles) | Nick Nisi (подкаст JS Party, WorkOS) | 3004 | 2026-12-07 | macOS + Arch/Hyprland | `os = "linux"/"macos"` у каждой записи; `MISE_ENV=devcontainer` | машина и dotfiles разделены на два конфига; glob-dotfiles; `/etc`-файлы и systemd через bootstrap |
| 9 | [zenobi-us/dotfiles](https://github.com/zenobi-us/dotfiles) | zenobi-us | 69 | 2026-12-08 | Linux, macOS, Windows | платформенные env: `mise.unix.toml`, `mise.linux.toml`, `mise.windows.toml` | ~45 модулей `conf.d/<категория>-<модуль>/`; `MISE_GLOBAL_CONFIG_ROOT` в `.zshenv` |
| 10 | [davidpoblador/dotfiles](https://github.com/davidpoblador/dotfiles) | davidpoblador | 1 | 2026-12-04 | macOS (dev) + Linux-серверы (prod) | `bootstrap.sh`: Darwin → `MISE_ENV=dev`, иначе `prod` | деревья `base/` и `dev/`; `symlink-each` по поддеревьям вместо `~` |
| 11 | [spuranam/bootstrap](https://github.com/spuranam/bootstrap) | spuranam | 0 | 2026-11-24 | macOS + Linux | `env_sets` + `--save-env`; отдельный lock на каждый env | `config.<capability>.toml` по возможностям, `mise.<env>.lock`, `auto_install=false` |
| 12 | [davidosomething/dotfiles](https://github.com/davidosomething/dotfiles) | davidosomething (давний репо с 2012) | 364 | 2026-12-05 | macOS, Arch, Debian/Ubuntu | неотслеживаемые фрагменты `conf.d/*.toml` | mise только для `[tools]` и `[env]` с `required = true`; bootstrap не используется |

Упомяну, но подробно не разбираю: [timmo001/dotfiles](https://github.com/timmo001/dotfiles) (10★, Omarchy):
mise там только для tools, а варианты под хост сделаны stow-пакетами `systemd--laptop/`, `systemd--desktop/`.
[zadykian/ws](https://github.com/zadykian/ws) (0★): Ubuntu-сервер с собственным Go-движком и плагином
пакетного менеджера `ws:`. Это единственный найденный пример с ролью `nvidia` (`ubuntu/roles/nvidia/mise.host.toml`).
[acefei/dotfiles-mise](https://github.com/acefei/dotfiles-mise) (9★) обходится без `[bootstrap]`: только
`mise run bootstrap` на задачах.

---

## 1. Кирилл Мокевнин — mokevnin/dotfiles (444★, 2026-12-05)

**Дерево верхнего уровня:** `home/` (зеркало `$HOME`: `.config/mise/config.toml`, `.config/nvim`,
`.config/zsh/rc.zsh`, `.gitconfig`, `starship.toml`, `Library/...`), `Makefile`, `mise.toml` (симлинк на
`home/.config/mise/config.toml`), `.mise.toml` (задачи самого репо), `hk.pkl`, `.github/workflows/main.yml`,
`.agents/skills`, `.claude/skills`.

**Выбор машины:** не нужен, конфиг один и только под macOS. В шапке `config.toml` так и написано:
«The only config of the machine, macOS only».

**Как устроено:**

- Первый запуск: `make install` ставит brew, затем `brew install mise`, затем `mise bootstrap --yes`.
  Если mise уже стоит, хватает одной команды:
  ```sh
  mise bootstrap --from https://github.com/mokevnin/dotfiles.git --from-dir ~/dotfiles --config-dir home/.config/mise --yes
  ```
  `--config-dir` делает `~/.config/mise` симлинком на `home/.config/mise`. Глобальный конфиг становится
  файлом в репо, поэтому `mise use -g` пишет прямо в репозиторий.
- `[settings]` (из `home/.config/mise/config.toml`):
  ```toml
  min_version = "2026.11.12"
  [settings]
  github.credential_command = '[ -n "$MISE_GH_TOKEN_LOOKUP" ] || MISE_GH_TOKEN_LOOKUP=1 gh auth token'
  minimum_release_age = "24h"
  minimum_release_age_excludes = ["claude-code", "codex", "http:yc"]
  aqua.baked_registry = false
  dotfiles.root = "~/dotfiles/home"
  dotfiles.default_mode = "symlink"
  ```
  Комментарии в файле стоит прочитать целиком, в них разобраны реальные грабли. Защитная переменная в
  `credential_command` появилась после того, как shim `gh` устроил fork bomb примерно на 3300 процессов.
  `minimum_release_age = "24h"` — защита от релизов, выпущенных с украденного токена.
- `[tools]`: около 80 инструментов почти все на `latest`; `java = "temurin-25"`, `python = ["latest", "3.14.10"]`.
  Есть экзотика: `http:yc` с `version_list_url` и `github:docker/docker-credential-helpers` с `asset_pattern`.
- `[bootstrap.packages]`: только `brew:`/`brew-cask:`; `[bootstrap.brew] adopt = true, homebrew_metadata = true`.
- `[bootstrap.hooks.pre-packages]` ставит Homebrew, `[bootstrap.hooks.post-tools]` генерирует zsh-completions.
- `[bootstrap.repos]` клонирует oh-my-zsh, но только ради файлов плагинов, без фреймворка.
- `[dotfiles]` — явный список, без автоматического зеркалирования `home/`:
  ```toml
  "~/.config/nvim" = "~/dotfiles/home/.config/nvim"
  "~/.config/zsh/rc.zsh" = "~/dotfiles/home/.config/zsh/rc.zsh"
  "~/.zshrc/rc" = { line = 'source ~/.config/zsh/rc.zsh' }
  ```
  Line-entry `"~/.zshrc/rc"` дописывает в `.zshrc` одну строку, а весь конфиг shell лежит в отслеживаемом `rc.zsh`.
- `[bootstrap.services.mise-tool-update] builtin = "tool-update"`, `[bootstrap.user] login_shell = "zsh"`,
  `[bootstrap.settings.macos.*]` — в этом файле объявлены только те настройки, которые реально меняли руками.
- `[tasks.upgrade]` / `[tasks.clean]` в глобальном конфиге, `[tasks.lint]` / `[tasks.news]` в `.mise.toml` репо.
  Задача `news` выводит changelog mise с версии `min_version`, то есть с момента, когда конфиг последний раз
  приводили в актуальное состояние.
- `[doctor.checks.*]` проверяют то, что вручную делается один раз: `gh auth status`, ssh-agent 1Password,
  `~/.config/zsh/local.zsh` с секретами, токены в `.npmrc`. Запуск — `mise doctor project`.
- CI (`.github/workflows/main.yml`) на `macos-latest`: делает `ln -s $GITHUB_WORKSPACE ~/dotfiles`, затем
  `mise bootstrap --dry-run --force-dotfiles`, затем `mise run lint`. В lint входит
  `mise config explain --file ... | grep 'not a key mise reads'` — он ловит опечатки в ключах mise.toml.

**Грабли, которые он задокументировал (README):** `mise bootstrap` нужно запускать **из `~/dotfiles`**:
«the sources in `[dotfiles]` are relative, and mise resolves them against whichever config file it loaded
through — from the home directory that is `~/.config/mise/`». В итоге у него абсолютные пути `~/dotfiles/home/...`
и симлинк в CI.

**Что взять Сёме:** почти всё, кроме macOS-части: `min_version` + `news`, `minimum_release_age`,
`credential_command` с защитой от рекурсии, `[doctor.checks]` для ручного чеклиста (1Password, NetBird, gh),
`mise config explain` в lint, CI с dry-run, line-entry для `.zshrc`. **Чего у него нет:** многомашинности.
Сёме придётся добавить слой env сверх его схемы.

---

## 2. Jeff Dickey (jdx), автор mise

**Что я открыл:**

- `github.com/jdx/dotfiles`, `jdx/mise-config`, `jdx/setup` — 404. В блоге jdx прямо пишет:
  «My repository is private», и ставит машину командой
  `mise bootstrap --adopt git@github.com:jdx/dotfiles.git`
  ([jdx.dev, «Dotfiles That Save Themselves», 2026-09-07](https://jdx.dev/posts/2026-09-07-dotfiles-that-save-themselves/)).
- [jdx/dotfiles-ng](https://github.com/jdx/dotfiles-ng) (2★) — публичная заготовка 2025 года. Последний
  коммит 2026-10-05 — это Renovate. Внутри: dotbot как submodule, `install.conf.yaml`, `dotconf/gitconfig`,
  `mise/config.toml` с одной строкой `gh = "latest"`. Скрипт `install`:
  ```bash
  command -v mise 2>/dev/null || curl https://mise.run | sh
  mise install
  ```
  `[bootstrap]` там нет, это состояние до появления bootstrap.
- В его форке Omarchy и в обсуждениях [jdx/mise#12709](https://github.com/jdx/mise/discussions/12709)
  («declarative "my machine" file») и #13022 jdx описывает, как это видит сам.

**Модель автора (по блогу и предложению для Omarchy):**

1. **Track-режим вместо репо с исходниками:** `mise dot track ~/.zshrc ~/.config/nvim ~/.config/mise/config.toml`
   плюс `[bootstrap.services.mise-history] builtin = "history-watch"` (systemd user unit на Linux). Каждая правка
   автоматически сохраняется в history (`~/.local/state/mise/history/repo.git`), а `mise dot origin set
   git@github.com:jdx/dotfiles.git` синхронизирует её между машинами. До этого у него годами были rcm и
   LaunchAgent.
2. **Новая машина:** `mise bootstrap --adopt <repo>`. Восстанавливает файлы, затем выполняет bootstrap.
3. **Различия между машинами:** «mise environments (`-E work`, `-E home`) handle the differences from one config».
   В предложении для Omarchy `~/.config/mise` целиком является git checkout, а `[bootstrap.packages]`,
   `[bootstrap.services]`, `[tools]` и `[dotfiles]` лежат в одном `config.toml`.
4. **Fleet:** `mise bootstrap remote` + inventory с тегами + `-E` на хост — «the Ansible shape without Python on
   the target».

**Вывод:** публичного эталонного репо у автора нет. Эталон — документация:
[bootstrap/modules](https://mise.jdx.dev/bootstrap/modules.html) (модуль = `config.<name>.toml`, выбор через
`miserc.local.toml`, удаление через `mise bootstrap unapply <module>`) и
[configuration/environments](https://mise.jdx.dev/configuration/environments.html) (`env_sets`, `auto_env`,
`env_conf_d`). Track-режим jdx предлагает как **основной** путь, но для Сёмы он хуже воспроизводимости через
`home/`: файлы живут вне репо, а изменения уходят автокоммитами.

---

## 3. Omarchy (DHH / basecamp) — mise только для языков

Смотрел `basecamp/omarchy` (последний коммит 2026-12-07). Справка для агентов `agents/skills/mise-tools.md`:

> mise manages the language runtimes a user sets up from *Install > Development* (`omarchy-install-dev-env`),
> each one written to the user's own config with `mise use --global`. Omarchy installs nothing through mise on
> its own, and ships no lazy tools … Don't split a kind of tool between mise and packages.

`bin/omarchy-install-dev-env` вызывает `mise use --global node|ruby@latest|go@latest|python@latest|...` и
`mise settings add ruby.compile false`. Файл `etc/mise/conf.d/omarchy-tools.toml` пустой (держится ради
миграций), `etc/mise/conf.d/omarchy.toml` содержит только настройки. Предложение jdx (#12709) перевести
`install/config/` Omarchy на `[bootstrap.*]` в текущем коде **не принято**.

**Что взять:** правило «один вид инструмента живёт в одном менеджере». Системный софт ставится пакетами
дистрибутива, языки и CLI-утилиты разработчика — через mise. Это сходится с тем, как у Сёмы уже разделены
apt и `[tools]`.

---

## 4. TechDufus/dotfiles (415★, 2026-12-07) — модули как папки `conf.d`

**Дерево:** `bin/dotfiles` (обёртка), `docs/` (`purpose.md`, `omarchy.md`, `fork.md`), `modules/` (~50 модулей:
`1password, base, bat, btop, ghostty, git, k9s, neovim, omarchy, packages, secrets, ssh, system, tailscale,
zsh, …`), `.github/workflows/mise.yml`. Корневого `mise.toml` нет.

**Выбор машины.** `bin/dotfiles` делает `ln -sfn ~/.dotfiles/modules ~/.config/mise/conf.d` и пишет
`~/.config/mise/miserc.local.toml`:
```bash
miserc_content() {
  if [ "$1" = macos ]; then envs="[\"$PURPOSE\"]"; else envs="[\"$1\", \"$PURPOSE\"]"; fi
  printf '# written by bin/dotfiles; set DOTFILES_PROFILE to override\nauto_env = true\nenv = %s' "$envs"
}
```
Получаются две независимые оси.
- **ОС/сессия:** `omarchy` или `macos`. Linux/macOS подхватывается автоматически через `auto_env`, а
  `omarchy` выбирается явно; профиль определяется по `/etc/os-release`.
- **Назначение:** `work` или `personal`. Хранится в неотслеживаемом файле `~/.config/dotfiles/purpose`.

**Модуль = папка, в которой лежат и конфиг, и исходники:**
```
modules/ghostty/mise.toml         →  [dotfiles] "~/.config/ghostty/config" = { source = "config" }
modules/ghostty/mise.linux.toml   →  "pacman:ghostty" = "latest"
modules/ghostty/mise.macos.toml   →  "brew-cask:ghostty@tip" = "latest"
modules/btop/mise.omarchy.toml    →  "pacman:rocm-smi-lib" + [tasks."bootstrap:btop"]
modules/base/mise.linux.toml      →  [settings] system_packages.managers = ["pacman", "aur"]
```
Пакет только для одного назначения (`modules/packages/mise.linux.toml`):
```toml
"pacman:discord" = { version = "latest", env = "personal" }
```
Императивные шаги оформлены как задачи `bootstrap:<module>`. Главная задача (`modules/base/mise.toml`)
просто запускает их все:
```toml
[tasks.bootstrap]
run = "mise run --jobs 1 'bootstrap:*'"
```
**Железо:** `modules/liquidctl/bootstrap.sh` ищет USB-хаб по `/sys/bus/usb/devices/*/idVendor`. Комментарий
автора: «Deliberately a task, not [bootstrap.packages]/[bootstrap.files]: only machines with the hub get it,
**mise cannot gate files by hardware**, and one failed package install would stop the whole run».
Ненадёжные пакеты (1Password) по той же причине вынесены в задачу, которая при ошибке только предупреждает.

**Ещё полезное:** обёртка переносит мешающие файлы в `<target>.pre-dotfiles.<epoch>.<random>/original`
(в свежем Omarchy уже лежат свои конфиги ghostty/kitty/nvim). Модуль может удалить старые файлы через
`mode = "absent"`. У модулей есть задачи `test:*`, CI гоняет их на Arch и macOS.

**Что взять Сёме:** папку-модуль `conf.d/<app>/` с конфигом и исходниками рядом; отдельную ось
work/personal; задачу `bootstrap` как диспетчер `bootstrap:*`; задачи, которые сами проверяют железо;
бэкап мешающих файлов.

---

## 5. eggplants/mb (1★, 2026-12-03) — лучший пример слоёв для apt-систем

Звёзд мало, но для Сёмы это **самый близкий по задаче** пример: Ubuntu desktop, Ubuntu server и Debian 13
(NanoPi R6S) на одной базе `linux`, плюс macOS, Termux и Windows.

**Дерево:** `config.toml`, `miserc.toml`, `guard.tera`, `conf.d/{linux,ubuntu,desktop,nanopi,macos,termux,windows}/`
(внутри каждой `mise.<name>.toml`, `files/`, `dotfiles/`, `tasks/`, `scripts/`), `shared/workstation-tools.toml`,
`shared/tasks/`, `dotfiles/`, `plugins/pkg/`, `compose/`, `ci/check.sh`, `docs/` (`bootstrap.sh`,
`autoinstall.yaml`).

**Выбор машины** (README и AGENTS.md):

| Машина | `env` в `miserc.local.toml` |
|---|---|
| Ubuntu Desktop | `["linux", "ubuntu", "desktop"]` |
| Ubuntu Server | `["linux", "ubuntu"]` |
| NanoPi R6S (Debian 13) | `["linux", "nanopi"]` |
| macOS | `["macos"]` |

Порядок важен: «`linux` is the shared Ubuntu/NanoPi base … must come first; `desktop` must come last».
Закоммиченный `miserc.toml` содержит только:
```toml
# Pin auto_env so mise 2027.6+ does not start loading config.<os>.toml / mise.<os>.toml files on its own.
auto_env = false
```
**Fail closed.** `guard.tera` рендерится через `[bootstrap.files]` до того, как что-либо изменится, и бросает
`throw()`, если выбор env не входит в разрешённые списки или не подходит этому хосту:
```jinja
{%- elif sel == "linux,ubuntu" or sel == "linux,ubuntu,desktop" -%}{%- set want = "ubuntu" -%}
...
{%- if exec(command="grep -aqsi nanopi /proc/device-tree/model && echo nanopi || echo no") | trim == "nanopi" -%}
```
Базовый `config.toml` ставит задачу-заглушку, которая сразу падает:
```toml
[tasks.bootstrap]
run = "echo 'mise-bootstrap: no platform env selected; run: bash ~/.config/mise/docs/bootstrap.sh' >&2; exit 1"
```
Модуль платформы переопределяет её на `depends = ["host:check"]` и упорядоченный `run` из задач `setup:*`.
Модуль `desktop` только добавляет к ней `depends_post = ["setup:desktop"]`.

**apt-репозитории и ключи** (`conf.d/linux/mise.linux.toml`): один шаблон работает и для Ubuntu, и для Debian:
```toml
[bootstrap.files."/etc/apt/sources.list.d/docker.sources"]
os = "linux"
template = true
phase = "pre-packages"
content = """
Types: deb
URIs: https://download.docker.com/linux/{{ exec(command=". /etc/os-release && echo $ID") }}
Suites: {{ exec(command=". /etc/os-release && echo ${UBUNTU_CODENAME:-$VERSION_CODENAME}") }}
Components: stable
Architectures: {{ exec(command="dpkg --print-architecture") }}
Signed-By: /etc/apt/keyrings/docker.asc
"""
```
Ключ лежит в репо (`conf.d/linux/files/apt/docker.asc`). Старый `docker.list` удаляется через `state = "absent"`.
В `desktop` подключаются Flathub через `/etc/flatpak/remotes.d/` и winehq, а vendor .deb ставит хук
`pre-packages`.

**Правила из AGENTS.md, которые стоит перенять:**

- В `config.toml` только то, что верно на всех платформах. `[tools]`, пакеты, хуки и `[settings]` там
  запрещены, и `ci/check.sh` это проверяет.
- Каждый модуль платформы задаёт свои `write_targets.{tools,packages,dotfiles}`, чтобы `mise use -g` и
  `mise dot add` не писали в общий `config.toml`.
- Конфиг для разработки самого репо называется `.mise.toml`, а не `mise.toml`: внутри `~/.config/mise` файл
  `mise.toml` стал бы глобальным.
- «Hooks accumulate across files and cannot be removed by a later module; … Whole entries (files, dotfiles,
  services, compose) are replaced, not merged.»
- В `conf.d/<m>/` относительные `source`, `{{ config_root }}` и cwd задач указывают на папку модуля.
- В задачах модулей нельзя вызывать `mise`: их cwd внутри `conf.d/<m>/`, а это меняет порядок модулей.
- `ci/check.sh` проходит **каждую** разрешённую комбинацию в одноразовом `HOME` и делает dry-run.

**Что взять Сёме:** почти всё. Упорядоченные слои `["linux","debian","desktop","nvidia"]`, guard, задача-заглушка,
явный `auto_env = false`, шаблон apt-источников, CI-матрица по всем комбинациям.

---

## 6. jaeheonji/dotfiles (10★, 2026-12-01) — `env_sets`, `dotfile_groups`, профиль Noctalia

**Дерево:** `config/` (повседневные конфиги: nushell, nvim, yazi, bat, lazygit, starship), `config-extra/`
(опциональные: `compositor/umbriel`, `desktop/noctalia`, `terminal/kitty`), `mise/` (`config.toml`,
`config.{fedora,fonts,kitty,noctalia,umbriel}.toml`, `miserc.toml`, `conf.d/00-packages.toml … 40-shell.toml`),
`tests/Containerfile.{arch,fedora}`.

**Выбор машины:**
```sh
mise -E kitty,fonts bootstrap --from https://github.com/jaeheonji/dotfiles.git --config-dir mise --save-env
```
`--save-env` записывает выбор в `miserc.local.toml` (он в `.gitignore`). Именованные наборы лежат в
`mise/miserc.toml`:
```toml
[env_sets]
umbriel-desktop = ["fonts", "kitty", "noctalia", "umbriel"]
```
`mise/config.toml`:
```toml
[settings.dotfiles]
root = "{{ config_source | dirname }}/.."        # корень репо, а не mise/
[settings.write_targets]
tools = "{{ config_source | dirname }}/config.local.toml"
[bootstrap]
dotfile_groups = ["nushell", "yazi", "neovim", "default-theme"]
```
Профиль `noctalia` (`mise/config.noctalia.toml`) ставит пакет и **подменяет группу тем по умолчанию**:
```toml
[bootstrap.packages]
"pacman:noctalia" = "latest"
"dnf:noctalia" = "latest"
[dotfile_groups.default-theme]
root = "config"
exclude = ["/*"]
[dotfiles]
"~/.config/noctalia/config.toml" = { source = "../config-extra/desktop/noctalia/config.toml", mode = "symlink" }
"~/.config/nvim/lua/plugins/colorscheme.lua" = { source = "../config-extra/desktop/noctalia/template/lazyvim/colorscheme.lua", mode = "symlink" }
```
Пакет с разными именами в разных менеджерах (`conf.d/00-packages.toml`):
```toml
fd = { names = { dnf = "fd-find" } }
```
Варианты пути по ОС — `variants = [{ os = "linux", target = ... }, { os = "macos", target = "~/Library/..." }]`.
Переключение профилей: `mise dot apply --prune` убирает файлы неактивных групп.
Для проверок — `tests/Containerfile.arch` (`FROM ghcr.io/jdx/mise` → `archlinux`, `COPY mise/`).

**Что взять Сёме:** `env_sets` для именованных машин (`work-laptop = [...]`), числовые фрагменты `conf.d`,
приём `noctalia`-профиля, который заменяет тему по умолчанию (у Сёмы тоже Noctalia и matugen-шаблоны),
и контейнер для проверки `mise bootstrap --dry-run` на Debian.

---

## 7. nettlesh/dotfiles (19★, 2026-10-23) — роли desktop / work / personal / restricted

CachyOS и macOS. Именно этот автор пишет в #12709: «I'm currently fully using mise bootstrap to one-touch setup
all my machines».

**Дерево:** `mise.toml`, `mise.{desktop,linux,macos,personal,restricted,work}.toml`, `mise.lock`,
`.miserc.toml` (`auto_env = true`), `mise/config.toml`, папки приложений (`fish/`, `ghostty/`, `git/`, `nvim/`,
`ssh/`, `fnox/`, …), `Dockerfile`, `install.sh`.

**Выбор машины** (README, раздел Machine settings), файл `~/.config/mise/miserc.toml`:
```toml
env = ["desktop", "work"]                 # рабочий MacBook
env = ["desktop", "personal", "cachyos"]  # домашний десктоп на CachyOS
```
Для headless env не нужны. `restricted` — режим для управляемых машин, где ограничены установка и
синхронизация: «Select it on its own, in place of `desktop`».

Пакеты в `mise.linux.toml`: часть объявлена только для одного дистрибутива, часть удаляется:
```toml
"pacman:alacritty" = { state = "absent", env = "cachyos" }
"pacman:cachyos-gaming-applications" = { env = "cachyos" }
"pacman:docker" = "latest"
```
`mise.desktop.toml` содержит 1Password (`aur:` / `brew-cask:`) и шаблонные ssh/git-конфиги
(`mode = "template"`). `mise.work.toml` выставляет `FNOX_PROFILE=work` и `OP_ACCOUNT` и через хук
`post-dotfiles` записывает их в `config.local.toml`.
`"~/.config/mise" = { source = "mise", mode = "symlink-each" }` — по одному симлинку на файл, поэтому
`~/.config/mise` остаётся обычной папкой, где есть место для локальных `miserc.toml` и `config.local.toml`.

**Что взять Сёме:** оси `desktop` и `work/personal` (у Сёмы два аккаунта NetBird и 1Password work/home),
`restricted` для корпоративного ноутбука, `state = "absent"` с `env` для чистки предустановленного,
`symlink-each` для `~/.config/mise`.

---

## 8. Nick Nisi — nicknisi/dotfiles (3004★, 2026-12-07) — машина и dotfiles разделены

**Дерево:** `config/` (ghostty, git, hypr, kitty, mise, nvim, quickshell, tmux, zsh, …), `home/` (`.??*`),
`mise.toml` (корень), `install.sh`, `bin/`, `.devcontainer/`.

**Два конфига:**
1. `config/mise/config.toml` (497 строк) описывает **машину**: `[tools]`, `[bootstrap.packages]`, services,
   files, repos, user, macOS defaults, hooks, `[tasks.update:*]`. При первом запуске подключается так:
   `MISE_GLOBAL_CONFIG_FILE=$DOTFILES/config/mise/config.toml mise bootstrap --yes --skip-dirty`.
2. Корневой `mise.toml` содержит **только dotfiles**, и запускается из клона:
   ```toml
   # The global ~/.config/mise/config.toml intentionally has no [dotfiles]:
   # relative sources there would resolve against ~/.config (through the
   # ~/.config/mise symlink), not this repo.
   [dotfiles]
   "~/.config/*" = "config/*"
   "~/.??*" = "home/.??*"
   ```
   Применяется через `mise -C "$DOTFILES" bootstrap dotfiles apply --yes`.

**Выбор машины:** env для ОС нет, у каждой записи стоит `os`:
```toml
"pacman:hyprland" = { version = "latest", os = "linux" }
"brew-cask:ghostty" = { os = "macos" }
```
Единственный env — `config.devcontainer.toml` (`[bootstrap.user] login_shell = "/usr/bin/zsh"`), который
включает `"MISE_ENV": "devcontainer"` в `.devcontainer/devcontainer.json`. Smoke-тест всей установки
выполняется в devcontainer.

**Системная часть Linux desktop:** `[bootstrap.services.{NetworkManager,bluetooth,power-profiles-daemon,tailscaled,"paccache.timer"}]`,
`[bootstrap.files."/etc/systemd/system/getty@tty1.service.d/autologin.conf"]` (вход без SDDM: на tty1 сразу
запускается Hyprland через uwsm), `[bootstrap.directories]` для каталога drop-in. Автор отмечает: «mise won't
create a file's missing parent, so declare the drop-in directory».

**Что взять Сёме:** glob-записи для dotfiles; объяснение, почему `[dotfiles]` с относительными путями не
кладут в глобальный конфиг; devcontainer или VM с `MISE_ENV` для smoke-теста; `/etc`-файлы и systemd через
bootstrap (для niri/greeter это пригодится). **Не брать:** один файл на 500 строк с `os=` у каждой записи плохо
масштабируется, когда машин три и больше.

---

## 9. zenobi-us/dotfiles (69★, 2026-12-08) — много модулей и платформенные env

**Дерево:** `mise.toml` / `mise.unix.toml` / `mise.linux.toml` / `mise.windows.toml` в корне,
`mise/conf.d/<категория>-<модуль>/` (около 45 штук: `shells-zsh`, `shells-ghostty`, `devtools-runtimes`,
`browsers-firefox`, `windowmanagers-wireplumber`, `secrets`, `packagemanagers-winget` …), `mise/tasks/`.

**Выбор машины:** только платформенные env (`unix`, `linux`, `windows`), то есть `auto_env`. Ролей машин нет.
Установка: `mise bootstrap --from https://github.com/zenobi-us/dotfiles.git --from-dir ~/.local/share/dotfiles --yes`,
после неё управляемый `.zshenv` выставляет `export MISE_GLOBAL_CONFIG_ROOT="${DOTFILE_REPO_ROOT}"`, и `--from`
больше не нужен. Корневой `mise.linux.toml` перечисляет пакеты сразу для двух дистрибутивов:
```toml
[bootstrap.packages]
"apt:x11-xserver-utils" = "latest"
"dnf:xrdb" = "latest"
```
(запись, чей пакетный менеджер на машине отсутствует, пропускается).

**Что взять Сёме:** схему именования модулей `<категория>-<модуль>` и README/docs внутри каждого модуля.

---

## 10. davidpoblador/dotfiles (1★, 2026-12-04) — dev/prod по ОС, деревья `base/` и `dev/`

`bootstrap.sh`:
```sh
case "$(uname -s)" in
  Darwin) export MISE_ENV=dev ;;
  *)      export MISE_ENV=prod ;;
esac
```
`mise.toml` — общая часть: apt для серверов, `[dotfiles]` из `base/`. `mise.dev.toml` — brew, mas и
dev-инструменты. Полезный комментарий про производительность:
```toml
# Entries are scoped to individual subtrees instead of to `~`. A symlink-each
# entry scans its entire destination to find stale links, so a `~` entry walks
# every file under $HOME (~7M here, about four minutes).
"~/.config" = { source = "base/.config", mode = "symlink-each" }
"~/.local/bin" = { source = "base/.local/bin", mode = "symlink-each" }
```
`[bootstrap.repos]` включает сам репозиторий, так что bootstrap сам делает fast-forward чистого checkout.

**Что взять Сёме:** не делать `"~" = { source = "home", mode = "symlink-each" }`. Сейчас это записано в его
skill как вариант, а такая запись при каждом apply обходит весь `$HOME`. Лучше перечислить поддеревья.

---

## 11. spuranam/bootstrap (0★, 2026-11-24) — модули по возможностям и lock на каждый env

Модули названы по возможностям, а не по машинам: `config.{desktop,ai,cloud,kubernetes,supply-chain,bitwarden,linux,macos}.toml`.
`miserc.toml`:
```toml
auto_env = true
env_conf_d = true
[env_sets]
dev = ["desktop", "ai", "cloud"]
platform = ["cloud", "kubernetes", "supply-chain"]
```
Для каждого env отдельный lockfile: `mise.ai.lock`, `mise.cloud.lock`, `mise.kubernetes.lock`.
В `config.toml` стоит `auto_install = false`, установка возможна только явно.
Пример `examples/miserc.local.toml` лежит в репо, сам файл — нет.

**Что взять Сёме:** `env_conf_d = true` заранее (см. ниже), пример `miserc.local.toml` в репо и проверить,
нужен ли lock на каждый env, если env больше двух.

---

## 12. davidosomething/dotfiles (364★, 2026-12-05) — только tools

`mise/config.toml`: `[tools]` (~60 позиций: LSP, линтеры, runtimes) и обязательные переменные:
```toml
[env]
EMAIL = { required = true }
GIT_AUTHOR_NAME = { required = true }
```
Значения кладутся в неотслеживаемые фрагменты `~/.config/mise/conf.d/*.toml`. Пакеты ОС и симлинки делают его
собственные скрипты `bootstrap/` (symlink, mac, xdg). Это типичный путь большинства давних репозиториев:
mise в них заменил asdf, но `mise bootstrap` они пока не используют.

**Что взять Сёме:** `required = true` для личных и рабочих переменных (email, аккаунты): mise упадёт сразу,
а не через неделю.

---

## Выводы

### Общие паттерны (повторяются у 3 и более авторов)

1. **Глобальный конфиг mise лежит в репо и подключается симлинком.** Используют `--config-dir`
   (mokevnin, jaeheonji), симлинк `conf.d` → `modules/` (TechDufus), `MISE_GLOBAL_CONFIG_FILE`/`ROOT`
   (nicknisi, zenobi-us), `symlink-each` для `~/.config/mise` (nettlesh) или клон прямо в `~/.config/mise`
   (eggplants).
2. **Машину выбирает локальный неотслеживаемый `miserc.local.toml`** (или `~/.config/mise/miserc.toml`), а не
   hostname. Его пишет обёртка или `--save-env` (TechDufus, eggplants, jaeheonji, nettlesh, spuranam).
   jdx в документации предлагает то же самое.
3. **Слои env:** база → ОС/дистрибутив → роль (desktop, headless) → назначение (work, personal).
   Именованные комбинации задаются через `[env_sets]` в закоммиченном `miserc.toml` (jaeheonji, spuranam).
4. **Модуль = папка с конфигом и исходниками** (`conf.d/<m>/mise.toml` + `mise.<env>.toml` + файлы):
   TechDufus, eggplants, zenobi-us. Относительные `source` указывают на папку модуля.
5. **Императивные шаги — задачи `bootstrap:*` / `setup:*`.** Главная `[tasks.bootstrap]` только раскладывает
   их по порядку (TechDufus, eggplants, nettlesh).
6. **Тонкая обёртка `install.sh` / `bin/dotfiles` / `Makefile`** ставит git и mise и вызывает `mise bootstrap`.
   Логики в ней почти нет: определить профиль и создать симлинк.
7. **Проверка без живой машины:** `mise bootstrap --dry-run` в CI (mokevnin, eggplants — по всем комбинациям
   env), контейнеры и devcontainer (jaeheonji, nicknisi, nettlesh).
8. **Пакеты с `env = "<name>"` или `os = "<os>"` прямо в записи** — удобно для единичных исключений
   (Discord только для personal, `state="absent"` только на CachyOS).

### Чего не делает никто

- **Hostname как переключатель конфига.** Ни одного `config.<hostname>.toml` и `{{ hostname }}` в условиях;
  выбор всегда явный, через локальный `miserc`.
- **GPU и железо как декларативное условие.** mise не умеет ставить условие на железо (так прямо и пишет
  TechDufus). Железо проверяют скрипты внутри задач (TechDufus — USB-хаб, zadykian — NVIDIA в своём плагине)
  или guard, который сверяет выбранный env с хостом (eggplants — device-tree). Готового примера
  «Intel+NVIDIA ноутбук против Intel-only» на mise я не нашёл.
- **Debian + niri + Noctalia** — такого публичного примера нет. Ближе всего eggplants (Ubuntu и Debian 13
  через apt) и jaeheonji (Noctalia, но на Arch и Fedora).
- **`mise bootstrap remote` с inventory** — в открытых репо не встретился, только в доках и в предложении jdx.
- **Track-режим jdx** (`mise dot track` + history-watch) в публичных репо с несколькими машинами почти не
  используют: все держат исходники в репо и деплоят симлинками.

### Что стоит взять Сёме (с привязкой к его плану)

1. **Структура репо** (собрано из eggplants, TechDufus и mokevnin):
   ```
   home/                         # зеркало $HOME, как у mokevnin (исходники, общие для всех)
   mise/                         # = ~/.config/mise через --config-dir mise
     config.toml                 # только общее для всех машин: min_version, settings, guard, [dotfiles] base
     miserc.toml                 # auto_env = false (явно!), env_conf_d = true, [env_sets]
     conf.d/
       debian/   mise.debian.toml   (apt-база, OBS-репо danklinux, zsh, login_shell)
       desktop/  mise.desktop.toml  (niri, Noctalia, Ghostty, 1Password, Firefox, LibreWolf) + свои файлы
       nvidia/   mise.nvidia.toml   (драйверы, env для niri render-drm-device) + задача-проверка lspci
       work/     mise.work.toml     (NetBird work, 1Password work, корп. ограничения)
       home/     mise.home.toml
     docs: пример miserc.local.toml
   ```
   `miserc.toml`:
   ```toml
   auto_env = false
   env_conf_d = true
   [env_sets]
   work-laptop = ["debian", "desktop", "nvidia", "work"]
   vivobook    = ["debian", "desktop", "home"]
   vm          = ["debian", "desktop"]
   server      = ["debian"]
   ```
   На машине: `~/.config/mise/miserc.local.toml` → `env = ["work-laptop"]` (или `--save-env` при первом запуске).
2. **Guard и задача-заглушка, как у eggplants:** если env не выбран или не подходит хосту (`nvidia` без
   `lspci | grep -i nvidia`), bootstrap падает до любых изменений.
3. **Из mokevnin:** `min_version` + задача `news`, `minimum_release_age`, `github.credential_command`
   с защитой от рекурсии, `[doctor.checks]` для ручных шагов (1Password, NetBird, gh, ssh-ключи),
   `mise config explain` в lint, CI с `bootstrap --dry-run` (для Сёмы — Debian-контейнер с каждым
   `env_set`).
4. **`write_targets` на модуль/env**, чтобы `mise use -g` писал не в общий `config.toml`, а туда, куда задумано.
5. **`[dotfiles]` по поддеревьям, а не `"~"` с `symlink-each`** (davidpoblador: обход всего `$HOME`).
   Абсолютные `source` через `dotfiles.root` или конфиг внутри `conf.d`-папки, чтобы `mise bootstrap` работал
   из любого cwd (грабли mokevnin и nicknisi).
6. **Ось work/personal отдельно от железа** (TechDufus, nettlesh): у Сёмы рабочий ноутбук и Vivobook отличаются
   и железом, и назначением.
7. **Ненадёжное и зависящее от железа — в задачи**, которые предупреждают, но не роняют весь прогон
   (TechDufus: 1Password, liquidctl).

### Сроки, которые влияют на решение (из доков mise)

- `auto_env` по умолчанию выключен, **mise 2027.6.0 включит его**. Тогда `config.linux.toml` и
  `mise.linux.toml` начнут грузиться автоматически, а с 2026.12.0 mise предупреждает о таких файлах.
  Решение принять сейчас: eggplants фиксирует `false`, TechDufus и nettlesh — `true`.
- `env_conf_d` нужно включать явно до **2027.8.10**: потом суффикс после первой точки в имени фрагмента
  `conf.d` станет именем env. Точки в именах фрагментов уже deprecated: `node.tools.toml` → `node-tools.toml`.

## Источники

- https://github.com/mokevnin/dotfiles — `home/.config/mise/config.toml`, `Makefile`, `.mise.toml`, `README.md`, `.github/workflows/main.yml`
- https://github.com/jdx/dotfiles-ng — `install`, `install.conf.yaml`, `mise/config.toml`
- https://jdx.dev/posts/2026-09-07-dotfiles-that-save-themselves/
- https://github.com/jdx/mise/discussions/12709 ; https://news.ycombinator.com/item?id=48589976 (jdx о bootstrap)
- https://github.com/basecamp/omarchy — `agents/skills/mise-tools.md`, `bin/omarchy-install-dev-env`, `etc/mise/conf.d/`
- https://github.com/TechDufus/dotfiles — `bin/dotfiles`, `docs/purpose.md`, `modules/{base,ghostty,btop,omarchy,packages,liquidctl,1password,zsh}/`
- https://github.com/eggplants/mb — `README.md`, `AGENTS.md`, `miserc.toml`, `config.toml`, `guard.tera`, `conf.d/{linux,desktop}/`
- https://github.com/jaeheonji/dotfiles — `mise/{config,config.noctalia,config.umbriel,miserc}.toml`, `mise/conf.d/`, `tests/`
- https://github.com/nettlesh/dotfiles — `README.md`, `.miserc.toml`, `mise.{desktop,linux,work,restricted}.toml`
- https://github.com/nicknisi/dotfiles — `mise.toml`, `config/mise/config.toml`, `install.sh`, `.devcontainer/`
- https://github.com/zenobi-us/dotfiles — `README.md`, `mise*.toml`, `mise/conf.d/`
- https://github.com/davidpoblador/dotfiles — `bootstrap.sh`, `mise.toml`, `mise.dev.toml`
- https://github.com/spuranam/bootstrap — `miserc.toml`, `config.toml`, `config.desktop.toml`, `examples/`
- https://github.com/davidosomething/dotfiles — `mise/config.toml`, `README.md`
- https://mise.jdx.dev/bootstrap/modules.html ; https://mise.jdx.dev/configuration/environments.html ; https://mise.jdx.dev/bootstrap/from-repository.html

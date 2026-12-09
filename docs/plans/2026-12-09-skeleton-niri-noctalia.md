# Каркас dotfiles + niri и Noctalia на `segfault` — план реализации

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `make install MACHINE=vivobook` на `segfault` ставит каркас mise, рабочий стол niri + Noctalia и вход через greetd; Сёма входит и работает.

**Architecture:** Репо = глобальный конфиг mise (`config/` → `~/.config/mise` через `--config-dir`). Папка = программа (`config/conf.d/<прога>/`), слой = пометка в имени файла, машина = `[env_sets]`. Всё ставится декларативно `mise bootstrap`; проверка — `--dry-run` и команды на машине.

**Tech Stack:** mise v2026.12.6 (bootstrap, dotfiles), Debian 13 apt, niri 26.04 + Ghostty 1.4.0 (OBS DankLinux), Noctalia 5.7.0 + Noctalia Greeter 1.7.2 (pkg.noctalia.dev), greetd 0.10.3 + tuigreet 0.9.1, GNU make.

**Spec:** `docs/specs/2026-12-09-skeleton-niri-noctalia-design.md`

## Global Constraints

- Ставим только на `segfault` и только через репо. На `ren` ничего не ставим.
- Флоу каждой задачи: правка на `ren` → коммит → `git publish` → `ssh segfault 'cd ~/work/dotfiles && git pull --ff-only'` → `make check` → вывод показать Сёме, если меняются пакеты/источники/сервисы → `make install` → проверка.
- `git push … master` и force push не писать никогда (правило Hermes), только `git publish`.
- Shell-команды без `| sh` и `| bash` (правило Hermes): скачать в файл, потом `sh файл`.
- Сеть `segfault` не трогать: никакого NetworkManager, `ifupdown`, ядра. После каждого `make install` — `ip -br a` показывает `wlx202351b41f82` с `192.168.0.112/24`.
- Названия контор, домены, хосты GitLab, почта с работы — не в git. Слой работы — `valhalla`.
- mise: `min_version = { hard = "2026.11.15" }`; ставим `MISE_VERSION=v2026.12.6`.
- Ключ OBS DankLinux: `20CA 3E58 04CA 7500 9B36 71A4 2847 7848 3BC8 6115`. Ключ Noctalia — из `nickh-archive-keyring` (отпечаток снять при задаче 5 и вписать).
- Все GUI-пакеты и конфиги — только в `mise.desktop.toml` (или `mise.<железо|машина>.toml`), в `mise.toml` — то, что годится любой машине.
- Раскладка: `us,ru`, `ctrl:nocaps,grp:win_space_toggle` (Super+Space); лаунчер Noctalia — `Mod+D`.

## Review Focus

- Повторный `make install` после успешного — ничего не меняет (`make check` пустой по пакетам/файлам/сервисам).
- `make install` без `MACHINE` или с опечаткой (`MACHINE=vivbook`) — падает до любых изменений.
- `git pull` на `segfault` после работы mise не ломается: mise пишет `miserc.local.toml`, `mise.lock` в репо через симлинк → `*.local.toml` в `.gitignore`, lock коммитим с `ren`.
- После `make install` SSH жив, донгл с тем же адресом.
- Включение greetd не выкидывает текущую консоль Сёмы: сервис только `enabled`, `state = "unchanged"`.

---

### Task 1: Каркас: Makefile, `config/`, установка mise

**Files:**
- Create: `Makefile`, `config/miserc.toml`, `config/config.toml`, `config/secrets/valhalla.refs`, `scripts/forget-job.sh`
- Modify: `.gitignore`

**Interfaces:**
- Produces: `make install MACHINE=<set>`, `make check`, `make update`, `make secrets`, `make forget JOB=<слой> [CONFIRM=yes]`; набор `vivobook` в `[env_sets]`.

- [ ] **Step 1: `config/miserc.toml`**: `auto_env = false`, `env_conf_d = true`, `[env_sets]` `vivobook = ["desktop", "asus", "intel-gpu", "valhalla", "vivobook"]`, `work-laptop = ["desktop", "asus", "intel-gpu", "nvidia", "valhalla", "work-laptop"]`; ключа `env` нет.
- [ ] **Step 2: `config/config.toml`**: `min_version = { hard = "2026.11.15" }`; `[bootstrap.packages]` `apt:curl`, `apt:gpg`, `apt:intel-microcode` (`latest`). Комментарий-шапка: что грузится везде.
- [ ] **Step 3: `Makefile`.** Переменные `MISE_VERSION := v2026.12.6`, `REPO_URL := https://github.com/IvanhoeKn/dotfox.git`, `MISE := $(HOME)/.local/bin/mise`. Цели:
  - `install`: проверка `MACHINE` задан и есть строкой `^<MACHINE> *=` в `config/miserc.toml`, иначе `exit 1` с подсказкой; `sudo apt-get install -y curl gpg`; если нет `$(MISE)` — `curl -fsSL https://mise.run -o $$TMPDIR/mise-install.sh && MISE_VERSION=$(MISE_VERSION) sh $$TMPDIR/mise-install.sh`; бэкап `~/.zshrc`, `~/.bashrc`, `~/.profile` в `~/.dotfiles-backup/<дата>/` если это обычные файлы, а не симлинки; `cd $(HOME) && $(MISE) bootstrap --from $(REPO_URL) --from-dir $(CURDIR) --config-dir config -E $(MACHINE) --save-env --yes`.
  - `check`: `cd $(HOME) && $(MISE) bootstrap --dry-run`.
  - `update`: `git pull --ff-only && cd $(HOME) && $(MISE) bootstrap --yes`.
  - `secrets`: если нет `op` — сообщение «1Password ещё не установлен» и `exit 1`; иначе `op run --env-file=config/secrets/<слои машины>.refs -- mise bootstrap --yes`.
  - `forget`: `JOB` обязателен; `scripts/forget-job.sh $(JOB) $(CONFIRM)`.
- [ ] **Step 4: `scripts/forget-job.sh <job> [yes]`**: без `yes` печатает план, с `yes` выполняет: `mise bootstrap unapply <job> --yes`; собирает `apt:`-пакеты из `config/conf.d/*/mise.<job>.toml` и `config/config.<job>.toml` → `sudo apt-get remove`; источники `[bootstrap.apt.sources.<имя>]` из тех же файлов → `sudo rm /etc/apt/sources.list.d/mise-<имя>.sources`; `rm -rf ~/work/<job> ~/.config/mise/<job>.local.toml`; в конце печатает «убери <job> из env_sets в config/miserc.toml и закоммить».
- [ ] **Step 5: `.gitignore`** + `*.local.lock`; `config/secrets/valhalla.refs` — шапка-комментарий «только ссылки op://…», без строк.
- [ ] **Step 6: Commit + publish**: `git add -A && git commit -m "feat: каркас — Makefile, config/ с env_sets, слой valhalla" && git publish`.
- [ ] **Step 7: Проверка на `segfault`**:
  - `ssh segfault 'cd ~/work/dotfiles && git remote get-url origin && git pull --ff-only'` → origin = `REPO_URL` (иначе `--from` откажет).
  - `ssh segfault 'cd ~/work/dotfiles && make install MACHINE=vivbook'` → exit ≠ 0, ничего не поставлено (`which mise` пусто).
  - `ssh segfault 'cd ~/work/dotfiles && make install MACHINE=vivobook'` → exit 0; `~/.local/bin/mise --version` = `2026.12.6`; `readlink ~/.config/mise` → `…/work/dotfiles/config`.
  - Закрыть ❓ 2.3: `cat ~/.config/mise/miserc.local.toml` (что пишет `--save-env`); `cd ~/work/dotfiles && mise config ls` (не грузится ли `config/` дважды); `mise -E valhalla config ls` (папка без `mise.toml` — проверится в задаче 2 на `git/`). Записать ответы.
  - `make install MACHINE=vivobook` второй раз → «nothing to do»; `git status` на `segfault` чистый.
  - `make forget JOB=valhalla` без `CONFIRM` → печатает план, ничего не делает.

### Task 2: База любой машины: zsh, git, cli

**Files:**
- Create: `config/conf.d/zsh/{mise.toml,zshrc}`, `config/conf.d/git/{mise.toml,config,mise.valhalla.toml,valhalla.inc}`, `config/conf.d/cli/mise.toml`, `config/mise.lock`

**Interfaces:**
- Consumes: каркас задачи 1.
- Produces: `~/.config/git/valhalla.inc` (только при слое `valhalla`), `includeIf "gitdir:~/work/valhalla/"` в общем gitconfig.

- [ ] **Step 1: zsh** — `mise.toml`: `apt:zsh`, `apt:zsh-autosuggestions`, `apt:zsh-syntax-highlighting`; `[bootstrap.user] login_shell = "zsh"`; `[dotfiles] "~/.zshrc" = "zshrc"`. `zshrc`: история, `bindkey -v`, `source` двух плагинов из `/usr/share/…`, `eval "$(mise activate zsh)"`, starship/zoxide/fzf init, `[[ -r ~/.zshrc.host ]] && source ~/.zshrc.host`. Никаких фреймворков.
- [ ] **Step 2: cli** — `mise.toml` `[tools]`: `starship`, `zoxide`, `fzf` = `"latest"`.
- [ ] **Step 3: git** — `config`: `[user] name = ivanhoe_fx`, `email = 43515140+IvanhoeKn@users.noreply.github.com`, `[init] defaultBranch = master`, `[includeIf "gitdir:~/work/valhalla/"] path = ~/.config/git/valhalla.inc`; `mise.toml`: `apt:git`, `[dotfiles] "~/.config/git/config" = "config"`. `mise.valhalla.toml`: `[dotfiles] "~/.config/git/valhalla.inc" = "valhalla.inc"`; `valhalla.inc` — комментарий «рабочая почта/ключ подставятся из 1Password при make secrets», без значений.
- [ ] **Step 4: Commit + publish**, на `segfault` `make check` → в плане: 3 apt-пакета zsh, login shell, 3 tools, 3 dotfiles. `make install`.
- [ ] **Step 5: Проверка**: `getent passwd loom | cut -d: -f7` = `/usr/bin/zsh`; `ssh segfault 'zsh -ic "starship --version && zoxide --version && fzf --version"'`; `ls -l ~/.config/git/valhalla.inc` (симлинк есть — значит папка без `mise.toml`… здесь `git/` с `mise.toml`, поэтому дополнительно `mise -E valhalla config ls | grep mise.valhalla.toml`); `git -C ~/work/dotfiles config user.email` = noreply; SSH жив.
- [ ] **Step 6: Lock**: на `segfault` `mise lock --global` → `scp segfault:~/work/dotfiles/config/mise.lock config/` на `ren` → commit + publish → на `segfault` `git checkout config/mise.lock && git pull --ff-only`, `git status` чистый.

### Task 3: Основа рабочего стола: звук, питание, шрифты, Intel

**Files:**
- Create: `config/conf.d/pipewire/mise.desktop.toml`, `config/conf.d/power/mise.desktop.toml`, `config/conf.d/fonts/mise.desktop.toml`, `config/conf.d/intel-gpu/mise.intel-gpu.toml`

- [ ] **Step 1**: pipewire — `apt:pipewire-audio`, `apt:wireplumber`; user-сервисы `pipewire`, `wireplumber` (`scope = "user"`, `state = "running"`, `enabled = true`). power — `apt:upower`, `apt:power-profiles-daemon`, системный сервис `power-profiles-daemon` running. fonts — `apt:fonts-inter`, `apt:fonts-jetbrains-mono`, `apt:fonts-noto-color-emoji`. intel-gpu — `apt:intel-media-va-driver`, `apt:firmware-intel-graphics`, `apt:vainfo`; хук `pre-packages`: `lspci -nn | grep -q '8086:.*VGA\|Display.*8086' || { echo 'intel-gpu: нет Intel GPU'; exit 1; }` (предохранитель).
- [ ] **Step 2**: Commit + publish, `make check` (показать Сёме список пакетов), `make install`.
- [ ] **Step 3: Проверка**: `wpctl status` показывает Sinks; `powerprofilesctl get` = `balanced`; `upower -e` содержит `battery_BAT`; `vainfo 2>&1 | grep -i 'Driver version'` = iHD; `fc-list | grep -c -i 'Inter\|JetBrains'` > 0; SSH жив.

### Task 4: niri, Ghostty, Firefox, порталы

**Files:**
- Create: `config/conf.d/niri/{mise.desktop.toml,config.kdl,monitors.kdl,mise.vivobook.toml,vivobook.kdl}`, `config/conf.d/ghostty/{mise.desktop.toml,config}`, `config/conf.d/firefox/mise.desktop.toml`

- [ ] **Step 1: Порталы — замер**. На `segfault`: `apt-get -s install --no-install-recommends xdg-desktop-portal-gnome | grep -c '^Inst'` и с Recommends; то же для `xdg-desktop-portal-gtk`, `gnome-keyring`. Если `-gnome` без Recommends > ~60 пакетов или тянет `gnome-shell`/`mutter` — не ставим (спека §7), пишем ❓ в план.
- [ ] **Step 2: niri** — `mise.desktop.toml`: `[bootstrap.apt.sources.danklinux]` (uris/suites `/`/key/fingerprint из плана), `apt:niri`, `apt:xwayland-satellite`, порталы по замеру, `apt:grim`, `apt:slurp`, `apt:wl-clipboard`; `[dotfiles]` `"~/.config/niri/config.kdl" = "config.kdl"`, `"~/.config/niri/monitors.kdl" = "monitors.kdl"`. Если Recommends niri (`fuzzel`, portal-gnome) не нужны — проверить, ставит ли их `apt-get install -y`; если да и это лишнее, записать как известное поведение (mise не умеет `--no-install-recommends` на пакет).
- [ ] **Step 3: `config.kdl`** = дефолтный конфиг niri 26.04 (`resources/default-config.kdl`) с изменениями: `xkb { layout "us,ru"; options "ctrl:nocaps,grp:win_space_toggle"; }`; `spawn-at-startup "noctalia"`; бинды Noctalia из docs.noctalia.dev/…/compositor-settings/niri (лаунчер на `Mod+D` вместо fuzzel, `Mod+S` control-center, `Mod+Shift+Comma` settings, XF86 звук/яркость, `Mod+Alt+L` → `noctalia msg session lock`); window-rule для `dev.noctalia.Noctalia`; `debug { honor-xdg-activation-with-invalid-serial; }`; терминал `Mod+T` → `ghostty`; в конце `include optional=true "host.kdl"`, затем `include "monitors.kdl"`. `monitors.kdl` — пустой с комментарием.
- [ ] **Step 4: `vivobook.kdl`** — `output "eDP-1" { mode "2880x1620@120"; scale 1.75; position x=0 y=0; }` (режим уточнить по `niri msg outputs` в задаче 7); `mise.vivobook.toml`: `[dotfiles] "~/.config/niri/host.kdl" = "vivobook.kdl"`.
- [ ] **Step 5: Ghostty** — `apt:ghostty`, `config`: `font-family = JetBrains Mono`, `window-decoration = false`, `config-file = ?host`. **Firefox** — `[bootstrap.apt.sources.mozilla]` (`uris = "https://packages.mozilla.org/apt"`, `suites = "mozilla"`, `key = "https://packages.mozilla.org/apt/repo-signing-key.gpg"`, отпечаток снять и сверить с инструкцией Mozilla), `apt:firefox`.
- [ ] **Step 6**: Commit + publish, `make check` → показать Сёме (новые источники и пакеты), `make install`.
- [ ] **Step 7: Проверка**: `niri validate` → ok; `apt-cache policy niri ghostty firefox | grep -A1 Installed`; `ls -l ~/.config/niri/host.kdl`; SSH жив.

### Task 5: Noctalia

**Files:**
- Create: `config/conf.d/noctalia/{mise.desktop.toml,config.toml}`

- [ ] **Step 1**: отпечаток ключа: скачать `nickh-archive-keyring.deb`, `dpkg-deb -x`, `gpg --show-keys` → записать. `mise.desktop.toml`: `[bootstrap.apt.sources.noctalia]` `uris = "https://pkg.noctalia.dev/deb/"`, `suites = "trixie/"`, `key` — URL ключа (если отдельного .asc нет — `[bootstrap.files]` с ключом из репо, `phase = "pre-packages"`), `fingerprint`; `apt:noctalia`, `apt:sound-theme-freedesktop`; `[dotfiles] "~/.config/noctalia/config.toml" = "config.toml"`.
- [ ] **Step 2: `config.toml`**: тема от обоев (`[theme]` source wallpaper, `mode = "dark"`); `[bar.default]` `start = ["launcher", "workspaces"]`, `center = ["clock"]`, `end = ["tray", "notifications", "keyboard_layout", "volume", "brightness", "power_profile", "battery", "control-center", "session"]` (имена виджетов сверить с `noctalia config validate`); `[idle.behavior.lock] timeout = 600, action = "lock", enabled = true`; `[idle.behavior.screen-off] timeout = 660, action = "screen_off", enabled = true`; **без** suspend; `[theme.templates] enable_builtin_templates = true, builtin_ids = ["ghostty", "gtk3", "gtk4", "niri"]` (если шаблон niri пишет в `config.kdl` — исключить, см. спеку §5).
- [ ] **Step 3**: Commit + publish, `make check`, `make install`.
- [ ] **Step 4: Проверка**: `noctalia config validate` → `✓ Config is valid`; SSH жив.

### Task 6: Вход: greetd + tuigreet, первая сессия ⛔ нужен Сёма

**Files:**
- Create: `config/conf.d/greetd/{mise.desktop.toml,config.toml}`

- [ ] **Step 1**: `apt:greetd`, `apt:tuigreet`; `[bootstrap.files."/etc/greetd/config.toml"]` из `config.toml`: `[terminal] vt = 7`, `[default_session] command = "tuigreet --time --remember --asterisks --cmd niri-session"`, `user = "_greetd"` (сверить имя пользователя в пакете Debian: `getent passwd _greetd`); `[bootstrap.services.greetd] state = "unchanged", enabled = true`.
- [ ] **Step 2**: Commit + publish, `make check`, `make install`. Проверка: `systemctl is-enabled greetd` = enabled, `systemctl is-active greetd` = inactive (сессия Сёмы на tty1 не тронута).
- [ ] **Step 3: ⛔ Сёма у ноутбука.** Сказать: «перезагрузи ноутбук (или скажи — я сделаю `sudo systemctl start greetd`), введи пароль в текстовом окне, должен открыться рабочий стол с баром». Ждать ответа.
- [ ] **Step 4: Проверка**: `loginctl` — сессия `loom` type `wayland`; `pgrep -a niri`, `pgrep -a noctalia`.

### Task 7: Проверка сессии, масштаб, обои

- [ ] **Step 1: Скриншот по SSH**: найти окружение сессии (`XDG_RUNTIME_DIR=/run/user/1000`, `WAYLAND_DISPLAY` = `wayland-*` в нём, `NIRI_SOCKET` из `/run/user/1000/niri.*.sock`), снять `grim ~/shot.png`, `scp` на `ren`, конвертировать ≤1600px, отправить Сёме через `MEDIA:`.
- [ ] **Step 2**: `niri msg outputs` → режим и рекомендуемый масштаб; при надобности поправить `vivobook.kdl` (коммит + publish + update), повторный скриншот.
- [ ] **Step 3**: `niri msg action spawn -- ghostty` и `firefox` → скриншот; `niri msg keyboard-layouts` → us, ru; `wpctl status`; `upower -d | grep percentage`; `noctalia msg brightness-up` меняет `/sys/class/backlight/intel_backlight/brightness`; `noctalia msg session lock` → Сёма подтверждает экран блокировки и разблокировку.
- [ ] **Step 4: Обои**: найти 3–4 иллюстрации в стиле SDDM Astronaut (космос, плоская иллюстрация) со свободной лицензией, проверить глазами, показать Сёме через `MEDIA:`; выбранный файл — в `config/conf.d/noctalia/wallpapers/`, `[wallpaper.default] path`, коммит.

### Task 8: Noctalia Greeter: превью → включение ⛔ «ок» Сёмы

**Files:**
- Create: `config/conf.d/greetd/{noctalia-greeter.pref,greeter.toml,mise.desktop.toml (дополнить)}`

- [ ] **Step 1**: `[bootstrap.apt.sources.noctalia-bpo]` (`suites = "trixie-backports/"`, тот же ключ); pin `/etc/apt/preferences.d/noctalia-greeter.pref` (`phase = "pre-packages"`): `Package: noctalia-greeter libwlroots-0.20*`, `Pin: release o=Noctalia,a=trixie-backports`, `Pin-Priority: 500` (suite `NotAutomatic: yes`, остальное из него не придёт); `apt:noctalia-greeter`. **Пока превью**: `[bootstrap.files."/etc/systemd/system/greetd.service.d/noctalia-greeter.conf"] content = ""` — пустой файл перекрывает drop-in пакета, greetd остаётся на tuigreet.
- [ ] **Step 2: `greeter.toml`** → `/var/lib/noctalia-greeter/greeter.toml`, `owner = "_greetd"`, `group = "_greetd"`: `[session] default = "niri"`, `[user] default = "loom"`, `[appearance] scheme = "Synced"`, `font_family = "Inter"`, `hide_logo = true`, `power_buttons_position = "bottom-right"`, `scheme_selector_position = "hidden"`, `[appearance.wallpaper] path = "/var/lib/noctalia-greeter/wallpaper.jpg"` (обои из задачи 7, тоже `[bootstrap.files]`), `fill_mode = "crop"`, `blur = 1.0`, `tint = 0.3`, `[clock] time_font_size = 110`, `date_font_size = 22`, `date_format = "%A, %e %B"`, `[keyboard] layout = "us,ru"`, `options = "ctrl:nocaps,grp:win_space_toggle"`, `[idle] timeout = 120`. Палитру не писать.
- [ ] **Step 3**: Commit + publish, `make check` (показать Сёме: новый suite и pin), `make install`. Проверка: `apt-cache policy libwlroots-0.20 noctalia-greeter` — ставится из `trixie-backports`, ничего больше из этого suite (`apt list --installed 2>/dev/null | grep bpo13`); `systemctl cat greetd | grep ExecStart` — без `noctalia-greeter.toml`.
- [ ] **Step 4: Превью**: в сессии `env -u GREETD_SOCK noctalia-greeter` (окном) → `grim` → `MEDIA:` Сёме. Правки по его словам → повторить. ⛔ Ждать «ок».
- [ ] **Step 5: Включение**: перекрывающий файл → `state = "absent"`, commit + publish, `make install`; `systemctl cat greetd | grep ExecStart` содержит `noctalia-greeter.toml`. Сёма перезагружает, входит через новый экран; подтверждает.

### Task 9: План и документы

- [ ] **Step 1**: `docs/plan.md`: сводная таблица (вход — Noctalia Greeter на greetd ✅; слои работ — проекты OpenJDK ✅; push — `git publish`), раздел 2 (слой `work` → слои работ, `make forget`, ответы на ❓ 2.3), раздел 3 (вход, раскладка, лаунчер `Mod+D`), раздел 8 (закрытые пункты), раздел 9 (следующие шаги). `docs/hardware/vivobook.md`: экран 2880×1620, режим и масштаб.
- [ ] **Step 2**: Commit + publish. Отчёт Сёме: что стоит, что проверено (выводы и скриншоты), что осталось (Wi-Fi в баре через NM, ядро/MT7902, zram).

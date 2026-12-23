# Рабочая станция в духе «vim-философии»: план и решения

> Зафиксировано 2026-12-05. Источник вдохновения — Кирилл Мокевнин, канал
> «Организованное программирование». Подробная выжимка видео:
> `~/yt-notes/orgprog-vim/vim-vyzhimka.md`.
> Статусы: ✅ решено · 🟡 решено, детали позже · ❓ открыто.

---

## 0. Идея и архитектура

- Клавиатурная, красивая, **своя** система. Собираем по кусочкам, а не берём готовую сборку.
  Omarchy, Zirconium, dankinstall и прочие — только как референс.
- **Ноутбук работает тонким клиентом**: композитор, терминал, браузер, мессенджеры, VPN.
- **Основная работа идёт на удалённом Debian-сервере**: Neovim/LazyVim, Java/Gradle, ИИ-агенты
  (Claude Code, Codex, Hermes), herdr или tmux. На ноутбуке тоже можно работать локально,
  конфиги общие.
- **Всё воспроизводимо из одного git-репозитория dotfiles**: на чистой системе ставим mise, затем
  `mise bootstrap`, и получаем все пакеты, репозитории, инструменты и конфиги.
- Обкатываем на Vivobook (`segfault`): он уже стоит с чистым Debian 13 и служит первой машиной
  для обкатки вместо ВМ. Потом ставим на рабочий ноутбук.

## 1. Сводная таблица решений

| Область | Решение | Статус |
|---|---|---|
| Ноутбуки | ASUS Vivobook 15 OLED X1505VA (Intel, встроенная графика, Wi-Fi MT7902 → ядро из backports) и рабочий ROG Zephyrus M16 (Intel + RTX 4070). Отпечатки: на рабочем сканера нет, на Vivobook ELAN `04f3:0c90` пока не поддерживается libfprint | — |
| Дистрибутив | **Debian 13 (trixie)**, как на всех серверах | ✅ |
| Шифрование диска | **Нет**, обычный ext4 | ✅ |
| Воспроизводимость | **mise bootstrap** (пакеты, apt-источники, dotfiles, tools + `mise.lock`), запуск через **Makefile** | ✅ |
| Структура репо | **папка = программа** (`config/conf.d/<прога>/`), **слой = пометка** в имени файла, машина = список слоёв (`env_sets`) | ✅ |
| Секреты | шаблоны в репо, ссылки `sb://` → посредник `sb` (окно в Noctalia) → **Bitwarden** при `make secrets`; старые `op://` — через `op run` | ✅ |
| NVIDIA | драйвер из **apt-репо NVIDIA** (595+, open), настройки «niri на NVIDIA» в папке `niri/` | ✅ проверить на железе |
| Мониторы | **сам niri** (без shikane): `host.kdl` на машину + общий `monitors.kdl`, logind `ExternalPower=lock` | ✅ проверить на железе |
| Питание | **power-profiles-daemon** + лимит заряда 80 % (слой `asus`), без TLP/auto-cpufreq | ✅ |
| Прошивки | явным списком по слоям железа и машин | ✅ |
| Репозиторий dotfiles | **GitHub** | ✅ |
| Композитор | на машинах сейчас **niri**; своя оболочка делается под **Hyprland** (2026-12-23), другие тайлинговые подключаются потом через переводчик | 🟡 niri остаётся, пока своё не готово |
| Оболочка (бар, лаунчер, уведомления, polkit) | сейчас **Noctalia v5**; взамен — **своя** (backlog п. 93, `docs/research/own-shell/`) | 🟡 проектируем |
| Уведомления и «Фокус» | служба — Noctalia; правила — `notify/notify.toml` (свои категории `x-dotfox.*` через `dotfox-notify`, чужие — по имени приложения); «Фокус» = «не беспокоить» Noctalia (`Mod+N`, «Ритм»); звук только у критичного и таймера; без сводки — колокол на баре; вид «как macOS» — своя сборка Noctalia с патчами (`docs/specs/2026-12-10-notifications-design.md`) | ✅ правила работают на segfault; 🔄 вид |
| Внешний вид | строгий «как macOS»: палитра JetBrains (тёмная High Contrast / светлая Light), плоский бар сверху с блюром, окна gaps 6 / рамка 1 px / радиус 10, обои JDM | 🟡 обкатываем на segfault |
| Терминал | **Ghostty**; ждём Rex (Linux-клиент планируется в 2027) | ✅ |
| Шелл | **zsh без фреймворков** (без oh-my-zsh), только нужное | ✅ |
| Браузеры | **Firefox** на каждый день + **LibreWolf** для приватности | ✅ |
| Менеджер паролей | **Bitwarden**; свои утилиты — только через посредника `sb` (ссылки `sb://`), менеджер — сменный бэкенд | ✅ |
| Корпоративная сеть | **NetBird** (рабочий аккаунт) | ✅ |
| Домашняя сеть | **NetBird** (свой отдельный аккаунт), одновременно с рабочим | ✅ схема выбрана |
| VPN / обход | **Amnezia** (свой сервер, протокол AmneziaWG) | ✅ |
| Маршрутизация трафика | **mihomo + Noctalia-плагин + zashboard** или **Hiddify** (ищу ещё) | ❓ |
| Управление VPN-серверами и выдача доступа | не выбрано, нужен мультипротокольный вариант | ❓ |
| Windows на ноутбуке | оставить рядом или стереть | ❓ |

### Отвергнуто и почему

- **Fedora**: «постоянно ломается… сразу после установки уже ошибки валились».
- **Arch / CachyOS**: «слишком много возни».
- **NixOS**: предлагали, не выбран (высокий порог входа).
- **Hyprland** (пересмотрено 2026-12-23): отвергали как сырой, обновления ломают конфиги (переход на Lua в 0.55). Теперь это первый
  тайлинговый для своей оболочки: в нём есть и лента, и стопка, и настраивается он сильнее других. Риск с обновлениями остаётся.
- **Готовые сборки** (Omarchy, Zirconium, DMS one-liner): хочется своё.
- **1Password** (2026-12-11): остановились на Bitwarden; модуль `1password/`, ссылки `op://` и бинд Quick Access
  удалены из репо и с `segfault`. Его всплывающие окна остаются образцом для посредника секретов (§6).

---

## 2. Воспроизводимость: mise bootstrap

> Структура решена 2026-12-08. Исследование с источниками: `~/yt-notes/mise-structure/raw/`
> (`mise-docs.md` — документация mise, `known-users.md` — как делают другие,
> `mise-community.md` — зрелость фичи и позиция автора mise).

**Цикл работы:** ставим Debian, затем `make install MACHINE=<имя>`, потом `make secrets`.
Чтобы добавить софт, правим конфиг и прогоняем `mise bootstrap` снова: доставится только
недостающее.

**Принципы, по которым устроен репо** (так задумано в mise, см. доки
[Machine modules](https://mise.en.dev/bootstrap/modules.html) и
[conf.d folders](https://mise.en.dev/configuration.html#conf-d-folders)):

1. **Папка = программа.** Всё про программу лежит в одной папке `config/conf.d/<программа>/`:
   откуда ставить (apt-репо, пакет), её конфиги и отличия по машинам.
2. **Слой = пометка в имени файла.** `mise.toml` грузится на любой машине, `mise.desktop.toml`
   только на десктопах, `mise.<слой>.toml` только там, где этот слой включён.
3. **Машина = список слоёв** в `config/miserc.toml` (`[env_sets]`), от общего к частному, имя
   машины последним (при совпадении ключей побеждает слой правее).
4. **Машина знает, кто она, из одной строки** в `~/.config/mise/miserc.local.toml`
   (`env = ["work-laptop"]`, не в git). Пишется один раз при `make install`. Автоопределения по
   hostname в mise нет, и так никто не делает.
5. **Всё графическое — в файлах `.desktop`**, без пометки — только то, что годится любой машине
   (zsh, git, CLI). Это задел под ВМ и серверы, сейчас под них ничего не пишем.

### Дерево

```
dotfiles/
├── Makefile                  # install / secrets / update / check
├── README.md
├── docs/
└── config/                   # ← ~/.config/mise — симлинк сюда (mise bootstrap --config-dir config)
    ├── miserc.toml           # список машин: из каких слоёв каждая состоит (без ключа env!)
    ├── config.toml           # настройки mise (min_version, auto_env=false) + мелочь для любой машины
    ├── mise.lock             # точные версии CLI-утилит (mise lock --global), коммитим
    ├── refs/*.refs           # ссылки sb://… (и старые op://…) для make secrets (не сами секреты)
    └── conf.d/
        ├── zsh/        mise.toml  zshrc  env.zsh
        ├── cli/        mise.toml                          # starship, atuin, zoxide, fzf
        ├── git/        mise.toml  config  mise.work.toml  work.inc
        ├── niri/       mise.desktop.toml  config.kdl  monitors.kdl
        │               mise.work-laptop.toml  work-laptop.kdl
        │               mise.vivobook.toml     vivobook.kdl
        │               mise.nvidia.toml       nvidia-gpu.kdl  nvidia-vram-profile.json
        ├── noctalia/  ghostty/  firefox/  bitwarden/  …     # так же
        ├── nvidia/     mise.nvidia.toml                   # драйвер NVIDIA (niri под NVIDIA — в niri/mise.nvidia.toml)
        └── netbird/    mise.desktop.toml  mise.work.toml
```

Папка называется `config/`, а не `mise/`: `mise/config.toml` mise считает ещё и проектным
конфигом, и один файл, видимый по двум путям, ломает симлинки (открытый баг
[#16614](https://github.com/jdx/mise/issues/16614)). По той же причине bootstrap всегда
запускаем из `$HOME` (это делает Makefile).

### Машины и слои

```toml
# config/miserc.toml
auto_env = false        # не грузить config.linux.toml сами (дефолт сменится в 2027.6.0)
env_conf_d = true       # дефолт с 2027.8.10

[env_sets]
work-laptop = ["desktop", "asus", "intel-gpu", "nvidia", "work", "work-laptop"]
vivobook    = ["desktop", "asus", "intel-gpu", "work", "vivobook"]
# на будущее:
# vm        = ["desktop", "vm"]
# server    = ["server"]
```

| Слой | Смысл |
|---|---|
| (без пометки) | нужно любой машине: zsh, git, CLI |
| `desktop` | графика: niri, Noctalia, Ghostty, браузеры, Bitwarden, NetBird-клиент |
| `asus`, `intel-gpu`, `nvidia` | железо: драйверы, VA-API, прошивки, лимит заряда и куски конфигов программ под это железо (правило — в разделе 3, «Железо ноутбуков») |
| `work` | «на этой машине есть рабочее»: рабочий NetBird, AR-токен, kubelogin, рабочий git. Включён **на обоих** ноутбуках, личное стоит везде |
| `work-laptop`, `vivobook` | конкретная машина: её экран и мониторы, тачпад и т. п. |

Работа и личное на одной машине разделяются самими программами: git —
`includeIf "gitdir:~/work/"` (рабочая почта только в репо под `~/work/`), браузер — профили,
секреты — записи в менеджере паролей через `sb://` (свои для каждого слоя работы).

**Как отличия доходят до программы** (пример niri): общий `config.kdl` содержит
`include optional=true "~/.config/niri/host.kdl"`, а `niri/mise.work-laptop.toml` кладёт
`work-laptop.kdl` в `~/.config/niri/host.kdl`. Ghostty: `config-file = ?host`, zsh:
`source ~/.zshrc.host`, если есть.

Как сливаются записи из разных слоёв (закрывает прежний ❓): `[dotfiles]` про **разные** файлы
складываются, про **тот же** файл — более частный слой заменяет запись целиком; хуки
`[bootstrap.hooks]` складываются; `[bootstrap.files]`, сервисы, пакеты с одинаковым ключом
заменяются целиком ([reference](https://mise.en.dev/dotfiles/reference.html#how-entries-combine)).

**Предохранитель:** слои железа (`nvidia`) в начале запуска проверяют, что железо есть
(`lspci`). Ошибся в имени машины — установка падает до любых изменений (идея из `eggplants/mb`).

### 2.1 Установка: Makefile

В свежем Debian нет `make`, `git`, `curl` (приоритет `optional`), поэтому первая строка ручная.
В установщике Debian **оставить пароль root пустым**: тогда поставится `sudo`, и пользователь
попадёт в группу sudo.

```sh
sudo apt install -y make git
git clone https://github.com/<я>/dotfiles ~/work/dotfiles && cd ~/work/dotfiles
make install MACHINE=work-laptop
# открыть Bitwarden (Super+\ → /bw), ответить «Разрешить» в окне посредника
make secrets
```

| Цель | Что делает |
|---|---|
| `make install MACHINE=…` | curl/gpg → mise фиксированной версии (`mise.run` + `MISE_VERSION`) → бэкап мешающих дефолтных файлов → `mise bootstrap --from … --config-dir config -E <машина> --save-env` |
| `make secrets` | `scripts/secrets.sh`: `sb run --env-file …` (ссылки `sb://`, одно окно) и `op run` (оставшиеся `op://`) вокруг `mise bootstrap` (§2.2) |
| `make update` | `git pull` + `mise bootstrap` |
| `make check` | `mise bootstrap --dry-run` |

### 2.2 Секреты

Публичный репо хранит **шаблоны с дырками**, значения лежат в менеджере паролей и подставляются при
`make secrets`: шаблон `{{ secret(name="ar_token") }}` → `[bootstrap.secrets]` берёт значение
из переменной окружения → её заполняет `scripts/secrets.sh` по ссылкам из `config/refs/*.refs`.

**Ссылки не зависят от менеджера (с 2026-12-10):** в refs пишем `ИМЯ=sb://<запись>/<поле>`, а куда
указывает запись (`bw://<ID или имя>` в Bitwarden), знает один файл —
`config/conf.d/secret-broker/items.toml`. Значения отдаёт **посредник секретов** `sb`
(`secret-brokerd`, модуль `secret-broker/`): на весь `make secrets` одно окно в Noctalia «make secrets
просит …» → Разрешить. Строки `op://…` пока работают через `op run` (смешанный файл можно), их
переводим по мере переезда записей. Переезд на другой менеджер = поменять `ref` в `items.toml`.

| Как просить | Что происходит |
|---|---|
| `sb run --env X=sb://запись/поле -- команда` | окно → значение только в окружении команды (агенту — код возврата и вывод) |
| `sb get sb://запись/поле` | значение в stdout — только где в `policy.toml` есть `allow_stdout` (по умолчанию нельзя) |
| `sb status`, `sb log`, `sb check` | состояние, журнал без значений (`~/.local/state/secret-broker/audit.jsonl`), проверка правил |

Правила — `secret-broker/policy.toml` (первое совпавшее: кто × запись → allow / ask / deny, «на 15
минут», deny-лист по меткам), «папки для агентов» в Bitwarden нет.

| Что | Где хранится | Куда попадает |
|---|---|---|
| AR-токен для Gradle | запись в менеджере паролей (`sb://`) | `~/.gradle/gradle.properties` (0600). ⚠️ открытым текстом на диске без шифрования; позже — выдача посредником по запросу, без файла |
| Конфиг AmneziaWG | заметка записи в папке VPN (`sb://awg-home/notes`) | провайдер mihomo (0640) |
| Адрес NetBird и прочее приватное | заметка записи (`ключ: значение`) | конфиг / systemd-сервис |
| Обычные энвы | в репо (`conf.d/zsh/env.zsh`) | симлинк |

Первый вход в менеджер паролей и Telegram остаются ручными, один раз на машину; вход в NetBird — по кнопке (`netbird-agent`).

### 2.3 Общие правила mise

- Порядок `bootstrap`: accounts → plugins → files → packages → services → repos → dotfiles →
  активация шелла → tools → задача `bootstrap`. Есть `--dry-run`, повторный запуск безопасен.
- **Версии:** в конфиге `"latest"` или диапазон, точные версии в `mise.lock`. Все `[tools]`
  держим в файлах без пометки, чтобы lock был один.
  - `mise outdated`, `mise upgrade`, `mise upgrade --bump`, `mise bootstrap --upgrade`.
- **Зрелость:** `mise bootstrap` с июня 2026, `env_sets` и папки-модули с сентября–ноября.
  API стабилен, баги закрывают за часы. `min_version = { hard = "2026.11.15", soft = … }`,
  mise на всех машинах обновляем вместе.
- **Убрать слой с машины:** убрать из набора → `mise bootstrap unapply <слой>` (снимает файлы,
  симлинки, user-сервисы этого слоя во всех папках). Файлы слоя до этого не удалять.
- ⚠️ **apt-пакеты и apt-источники mise не удаляет никогда.** Руками: `apt remove` и
  `/etc/apt/sources.list.d/mise-<name>.sources`.
- При первом запуске дефолтные `~/.zshrc` и т. п. мешают симлинкам → бэкап в Makefile или
  `--force-dotfiles`.
- ❓ Проверить на ВМ: грузится ли папка без `mise.toml` (только `mise.nvidia.toml`); что пишет
  `--save-env` (имя набора или список); `mise config ls` изнутри репо.
- Серверы — отдельный проект, позже. Если пойдут через этот же репо: набор `server`, либо
  `mise bootstrap remote` (inventory с развёрнутым `mise_env`).

**Машины** (подробности в `docs/hardware/`):

| Машина | Железо | Роль |
|---|---|---|
| `work-laptop` | ASUS ROG Zephyrus M16 GU604VI: i9-13900H, 32 ГБ, Iris Xe + **RTX 4070 Laptop**, 16" 2560×1600 240 Гц + внешний 27" 1440p 144 Гц на NVIDIA → [`docs/hardware/work-laptop.md`](hardware/work-laptop.md) | dual boot с Windows 11, ~160–200 ГБ под Debian; ставим после обкатки на Vivobook |
| `vivobook` | ASUS Vivobook 15 OLED X1505VA: i5-13500H, 16 ГБ, Iris Xe, 15,6" OLED, **Wi-Fi/BT MediaTek MT7902** → [`docs/hardware/vivobook.md`](hardware/vivobook.md) | **первая машина для обкатки** (hostname `segfault`, пользователь `loom`), потом основной ноутбук; работа тоже |
| `vm` (если понадобится) | ВМ для обкатки | тот же десктоп без железа |

**Как агент ставит на машины** (с 2026-12-09, проверено на `segfault`). Руками на машине ничего
не правим, кроме разовой первичной настройки:

1. Агент на `ren` правит конфиг в `~/work/dotfiles`, коммитит, пушит в `github.com/IvanhoeKn/dotfox`.
2. Заходит на машину по SSH (`ssh segfault`, ключ `~/.ssh/id_ed25519_loom`):
   `cd ~/work/dotfiles && git pull`, затем `mise bootstrap --dry-run` и показывает, что изменится.
3. Применяет через `make`, проверяет результат и рассказывает.

Первичная настройка машины (один раз): ключ `ren` в `~/.ssh/authorized_keys` через
`ssh-copy-id` с паролем пользователя, `from="<адрес ren, как его видит машина>"`,
`/etc/sudoers.d/90-<пользователь>` с `NOPASSWD: ALL` (ключ `ren` = root на машине; снять доступ —
удалить файл), `git` и `make`, клон по https в `~/work/dotfiles`. Секреты в git не попадают,
пароли агент не вводит.

---

## 3. Рабочий стол

### niri (на Debian только из OBS-репозитория DankLinux)

В официальных репозиториях Debian niri нет.

```toml
[bootstrap.apt.sources.danklinux]
uris = "https://download.opensuse.org/repositories/home:/AvengeMedia:/danklinux/Debian_13/"
suites = "/"
key = "https://download.opensuse.org/repositories/home:AvengeMedia:danklinux/Debian_13/Release.key"
fingerprint = "20CA 3E58 04CA 7500 9B36 71A4 2847 7848 3BC8 6115"   # ключ до 2028-01

[bootstrap.packages]
"apt:niri" = "latest"
"apt:xwayland-satellite" = "latest"
"apt:ghostty" = "latest"
```

- Почему niri: конфиги не ломаются между релизами, 2–3 релиза в год, прокручиваемые колонки.
- Caps → Ctrl: `input { keyboard { xkb { options "ctrl:nocaps"; } } }`.
- Запасной план, если OBS-репозиторий исчезнет: собирать niri из тега в хуке mise.
- Установка Debian: netinst, сессия GNOME как запасная, SSH-сервер; niri рядом.

### Noctalia v5

- Нативный C++/Wayland, **конфиг TOML** с горячей перезагрузкой, в чужие конфиги не лезет,
  есть свой polkit-агент.
- Репозиторий: `pkg.noctalia.dev`. Ставим keyring
  (`https://pkg.noctalia.dev/deb/nickh-archive-keyring.deb`), затем
  `/etc/apt/sources.list.d/noctalia-trixie.sources` из
  `https://pkg.noctalia.dev/deb/noctalia-trixie.sources`, затем `apt install noctalia`.
- Умеет темы Material You от обоев, но **мы их не используем**: они дают бледные пастельные цвета.
  Своя палитра `config/conf.d/noctalia/palettes/JetBrains.json` (`source = "custom"`): тёмная —
  JetBrains High Contrast (чёрный фон, сочные акценты, основной — оранжевый `#ed864a`), светлая —
  JetBrains Light (белый фон, синий `#1750eb`). Из неё же через шаблоны красятся Ghostty и GTK.
  Neovim на сервере берёт 16 цветов терминала.
- Вид (2026-12-09, выбор Сёмы по галереям `~/yt-notes/gallery/`): бар — плоская полоса во всю ширину
  (30 px, без скруглений и «пилюль», прозрачность 0.8 + блюр niri), панели «как macOS» (скругления
  ×0.6, тонкая линия по краю, лёгкая прозрачность), шрифт Inter. Окна niri: `gaps 6`, кольцо фокуса
  выключено, рамка 1 px, тень, `geometry-corner-radius 10`, `prefer-no-csd`. Блюр — только под
  Noctalia, окна не блюрим. Виджеты на рабочем столе — пока нет (из галереи понравились только
  выпадающие панели в стиле glimpse).
- Обои **не в git** (у wallhaven — только личное использование): `~/Pictures/Wallpapers`, по умолчанию
  `W202-r34-golden.jpg`. ❓ Как доставлять обои на новую машину (свой приватный бакет/репо).
- ⚠️ Файл `~/.local/state/noctalia/settings.toml` (правки из GUI) перебивает конфиг из репо: мастер
  первого запуска записал туда `[theme] source = "builtin"`. Если вид «не слушается» репо — смотреть туда.
- **Плагины** (около 410, Luau): ИИ-чат `ai-hub` и `mimir`, Claude Code через
  `claude-sessions`, плеер `flexa` и `lyrics`, визуализаторы, `super-caffeine`. Плагины —
  это доверенный код, смотрим перед установкой.
- Своя оболочка на Quickshell возможна позже, параллельно: переключается одной строкой
  `spawn-at-startup` в niri (quickshell 0.3.0 из `trixie-backports`).
- Медиа для сравнения оболочек лежат в `~/yt-notes/shells/`.

### Терминал

- **Ghostty** (из того же OBS-репозитория).
- **Rex** (Superlogical, Mitchell Hashimoto): бесплатный, клиенты пока только macOS, iOS и
  Windows (альфа), **Linux-клиент обещают в 2027**. Rex Server под Linux уже есть.
  Архитектуру с мультиплексором на сервере сохраняем, чтобы потом переехать на Rex было дёшево.

### Агенты на сервере

- **herdr** (TUI на Rust, переживает отключение, показывает статус агентов) или
  **tmux + отдельное окно Ghostty на задачу** как колонка niri (ближе к Мокевнину).
- Буфер обмена по SSH через OSC 52, превью через `ssh -L` или NetBird.
- ⚠️ Рабочий код на внешнем сервере — сначала проверить политику компании.

### Приложения на ноутбуке

| Приложение | Откуда |
|---|---|
| Telegram | официальный архив с telegram.org в `~/.local/opt/Telegram`, дальше обновляется сам (в Debian 13 только 5.7.2 в backports; Flatpak не используем) — `config/conf.d/telegram/` |
| Claude Desktop | официальный APT Anthropic (Linux beta), отпечаток ключа `31DD DE24 DDFA B679 F42D 7BD2 BAA9 29FF 1A7E CACE`; глобальную горячую клавишу вешаем в niri |
| Hermes Desktop | `install.sh` + `hermes desktop`, подключается к Hermes на сервере (Settings → Gateways) |
| Bitwarden | `.deb` и CLI `bw` с GitHub (sha256), см. раздел 6 |
| Steam (по желанию) | Flatpak `com.valvesoftware.Steam` (свой свежий Mesa, без i386 в системе); игры через Proton; X11-игры через xwayland-satellite (niri запускает сам), проблемные через `gamescope` (trixie-backports) или `PROTON_ENABLE_WAYLAND=1` на Proton-GE; `mangohud`, `gamemode` из apt |

---

### Железо ноутбуков: NVIDIA, мониторы, питание, прошивки

> Решено 2026-12-08. Исследование с источниками: [`docs/research/hw-power/`](research/hw-power/README.md).
> На железе ещё не проверялось — чек-лист в разделе 8.

**Куда класть настройки, которые зависят от железа.** Правило: *папка — программа, ради
которой настройка существует и в чьей документации она описана; пометка — слой, без которого
настройка не нужна.* Проверка: «уберу NVIDIA — должно уйти? сменю niri — должно уйти?».
Оба «да» → `niri/mise.nvidia.toml`; только первое → `nvidia/mise.nvidia.toml`. Так же сделано в
доках mise, у TechDufus (`btop/mise.omarchy.toml`) и в NixOS (модули железа не знают про
композитор). `mise bootstrap unapply nvidia` снимает файлы слоя из всех папок сразу.

```
conf.d/nvidia/   mise.nvidia.toml       # apt-репо NVIDIA, драйвер, /etc/modprobe.d, prime-run, проверка lspci
                 modprobe-nvidia.conf  prime-run
conf.d/niri/     mise.nvidia.toml       # только «niri на NVIDIA»:
                 nvidia-gpu.kdl         #   → ~/.config/niri/gpu.kdl (render-drm-device, если нужен)
                 nvidia-vram-profile.json  # → /etc/nvidia/…/50-limit-free-buffer-pool…json (GLVidHeapReuseRatio=0)
```

#### NVIDIA (work-laptop)

- **Драйвер из apt-репо NVIDIA (NV DC), ветка 595+, open-модули**, а не Debian `nvidia-driver`.
  Debian wiki (2026-12-07): Debian-драйверы «haven't been updated in ages», 550 «no longer
  maintained and contains several security issues», open-550 не собирается на ядре ≥ 6.12.100,
  для Turing/Ampere/Ada рекомендован NV DC v595+ open.
  - репо `https://developer.download.nvidia.com/compute/cuda/repos/debian13/x86_64/`, ключ
    `0218 2E60 104F CDC2 6EAE 1B85 97A5 D4CB 8793 F200`;
  - пакеты `nvidia-open` + `nvidia-driver-pinning-620` (держит ветку; консервативнее `-595`) +
    `linux-headers-amd64`. Прошивка `firmware-nvidia-gsp` приходит зависимостью;
  - в 595+ KMS включён по умолчанию, `/etc/modprobe.d/nvidia.conf` из пакета уже настроен под сон
    (`UseKernelSuspendNotifiers`, `PreserveVideoMemoryAllocations`, S0ix), исправлен баг, из-за
    которого dGPU не засыпала после отключения монитора (595.45.04). Сервисы
    `nvidia-suspend/resume/hibernate` при этом выключить (вики);
  - ⚠️ репо NVIDIA подменяет часть системных пакетов (DKMS). Secure Boot на рабочем ноуте
    выключен, MOK не нужен.
  - Запасной вариант: Debian 550 (`nvidia-kernel-dkms` + `nvidia-driver` +
    `nvidia-suspend-common`, `modeset=1`, только ядро 6.12 из trixie).
- **Запуск одной программы на NVIDIA:** своего `prime-run` в Debian нет → скрипт в
  `~/.local/bin/prime-run` (`__NV_PRIME_RENDER_OFFLOAD=1 __GLX_VENDOR_LIBRARY_NAME=nvidia
  __VK_LAYER_NV_optimus=NVIDIA_only`) или `switcherooctl launch`.
- **Главное для батареи — NVIDIA должна спать** (`runtime_status = suspended`). Под niri это не
  гарантировано (PR niri #4346 не принят) → проверить на железе, смотреть через `runtime_status`,
  а не `nvidia-smi` (он будит GPU).
- **Монитор подключать в левый Thunderbolt** (USB-C → DisplayPort): он на Intel, тогда
  `render-drm-device` не нужен, нет лага гибридной графики, NVIDIA спит, 180 Гц и VRR.

#### Мониторы

Отдельный демон профилей (shikane/kanshi) **не нужен**: niri 26.04 всё делает сам (проверено по
исходникам). Прежняя рекомендация shikane из `docs/research/monitors/` отменена.

| Ситуация | Как |
|---|---|
| Крышка закрыта + монитор | niri гасит eDP и переносит воркспейсы на монитор; открыл — вернул. Работает и при загрузке с закрытой крышкой |
| Свой экран ноутбука | `niri/<машина>.kdl` → `~/.config/niri/host.kdl`: eDP **в `x=0 y=0`**, масштаб, частота |
| Знакомые внешние мониторы | общий `niri/monitors.kdl`: блоки по строке «Make Model Serial» из `niri msg outputs`, работают на любом ноуте |
| Незнакомый монитор | niri сам: режим из EDID, авто-масштаб (1080p/1440p → 1, 27″ 4K → 1.5), встаёт справа |
| Бар Noctalia | на каждом включённом экране; при закрытой крышке сам остаётся на внешнем |

- Порядок в `config.kdl`: в конце `include optional=true "host.kdl"`, потом
  `include "monitors.kdl"` — первый подходящий блок `output` побеждает, поэтому хостовый блок
  перекрывает общий (копировать целиком, по полям не сливаются).
- eDP в `0,0`: незнакомый монитор встаёт правее и касается eDP, курсор переходит.
- Страховка: `lid-open` → `niri msg output eDP-1 on`; бинд, чтобы погасить eDP при открытой крышке.
- ⚠️ **Ловушка со сном:** logind не усыпляет при закрытой крышке, только пока на монитор идёт
  картинка. Когда niri гасит экраны (простой в Noctalia, выход из сессии), logind решает, что
  монитора нет, и усыпляет ноутбук (niri [#4267](https://github.com/niri-wm/niri/issues/4267)).
  Лечение — drop-in `/etc/systemd/logind.conf.d/50-lid.conf`:
  `HandleLidSwitch=suspend`, `HandleLidSwitchDocked=ignore`,
  `HandleLidSwitchExternalPower=lock` (от сети закрытая крышка только блокирует).
- Яркость, ночной режим, idle и блокировка — встроенные в Noctalia (см. `docs/research/monitors/`).

#### Питание

Возни как на Arch нет: ядро само ведёт `intel_pstate` (HWP/EPP). Решения:

- **Один демон — `power-profiles-daemon`** (trixie 0.30), его понимает виджет Noctalia.
  **Не ставить** TLP, tuned, auto-cpufreq (конфликтуют), `thermald` на ROG, сервис
  `powertop --auto-tune` (усыпляет USB-мышь и клавиатуру; powertop — только диагностика).
- **Лимит заряда 80 %** на обоих ASUS — слой `asus`: udev-правило +
  `/usr/lib/systemd/system-sleep/` хук (рецепт ArchWiki). Тумблер Noctalia на trixie, скорее
  всего, не заработает: UPower 1.90.9, поддержка ASUS end-only с 1.91.2.
- **Сон:** по умолчанию (s2idle), замерить расход за ночь; отзывы о `deep` на этой модели
  противоречивы. Гибернацию пока не делаем.
- Видео в Firefox декодируется на Intel по умолчанию; нужен `intel-media-va-driver`.

#### Драйверы и прошивки

- Драйверы Wi-Fi, BT, звука, Intel-графики уже в ядре 6.12. Установщик Debian сам ставит
  прошивки найденного железа, включает `non-free-firmware` и ставит `intel-microcode`.
- **В репо прошивки перечисляем явно** по слоям железа и машин, чтобы установка не зависела от
  установщика. `firmware-linux` — это не «все прошивки» (в нём нет iwlwifi, realtek, cirrus,
  sof-signed). `isenkram-autoinstall-firmware -l` — только как проверка «ничего не забыли».
- Набросок: общий слой — `intel-microcode`; `intel-gpu` — `firmware-intel-graphics`,
  `intel-media-va-driver`, `vainfo`; `work-laptop` — `firmware-iwlwifi`, `firmware-cirrus`,
  `firmware-sof-signed`; `vivobook` — по `lspci -nnk`.
- ⚠️ **Vivobook: подтверждён Wi-Fi MediaTek MT7902** (`14c3:7902`, BT `13d3:3579`). Поддержка
  Wi-Fi и BT — с ядра 7.1, прошивок MT7902 в trixie нет → слой `vivobook` берёт из
  trixie-backports ядро (сейчас 7.3.4) и `firmware-mediatek` (20260916). Ставить по кабелю/USB-модему:
  установщик Wi-Fi не увидит. Подробно — `docs/hardware/vivobook.md`.

---

## 4. Шелл: zsh без фреймворков

| Что | Откуда | Зачем |
|---|---|---|
| `zsh` | apt (5.9) | шелл, совместим с bash-сниппетами и серверами |
| `zsh-autosuggestions` | apt (0.7.1) | серая подсказка из истории, принимается `→` |
| `zsh-syntax-highlighting` | apt (0.8.0) | подсветка, неизвестная команда красная |
| vi-режим | встроен (`bindkey -v`) | правка строки vim-движениями, курсор меняет форму по режиму |
| `starship` | mise | строка приглашения: git, версия Java, время выполнения |
| `atuin` | mise | история в БД, `Ctrl-R`, синхронизация ноутбук ↔ сервер, команды агентов помечаются отдельно |
| `zoxide` | mise | `z проект` |
| `fzf` | mise | `Ctrl-T` файлы, `Alt-C` папки |
| `fzf-tab` | опционально, git clone с фиксированной версией через mise (в Debian нет) | нечёткое меню Tab-дополнения |

- Плагины подключаются через `source /usr/share/...`, **без менеджера плагинов**.
- Вместо git-плагина oh-my-zsh — свои 10–15 алиасов, которыми реально пользуюсь.
- nushell можно поставить отдельным инструментом для работы с JSON и CSV (по желанию).

---

## 5. Браузеры

| | Firefox | LibreWolf |
|---|---|---|
| Роль | каждый день | приватность, «резать всё», подмена часового пояса |
| Откуда | APT Mozilla (`packages.mozilla.org`), **не Flatpak**, иначе расширение менеджера паролей не связывается с его приложением | `repo.librewolf.net` (тот же репо, что даёт `extrepo`, но прописан напрямую `[bootstrap.apt.sources]` с отпечатком, без пакета extrepo), отпечаток ключа `662E3CDD6FE329002D0CA5BB40339DD82B12EF16` |
| Профили | раздельные | раздельные |

- В LibreWolf `resistFingerprinting` по умолчанию **всегда отдаёт UTC**.
- Нужен конкретный пояс: RFP выключаем и запускаем с `TZ=Europe/Berlin librewolf`.
  Сделаем отдельные ярлыки или бинды niri: «LibreWolf (UTC)», «LibreWolf (Berlin)».
- Пояс выдаёт и **IP**: без VPN с выходом в нужной стране подмена мало что даёт.
- Если задача «раствориться в толпе», лучше **Mullvad Browser** (одинаковый отпечаток у всех,
  есть APT).
- Для качества «как на Mac»: нативный Wayland, VA-API на Intel, шрифт Inter.

---

## 6. Менеджер паролей: Bitwarden ✅ (1Password — образец для всплывашек)

**Решение 2026-12-10:** основной менеджер — **Bitwarden** (Сёма пользуется им больше месяца, по функциям
и UI/UX он нравится больше; Premium для TOTP — покупает). 1Password попробован и отвергнут как основной
(«куча всего навалено»), но **его всплывающие окна — образец**: Quick Access, одобрение доступа CLI
(polkit-окно «кто просит»), окно SSH-агента. Их повторяем поверх Bitwarden своим посредником —
исследование и проект: backlog п. 65, `~/yt-notes/research/secret-broker/`.
**Правило (Сёма, 2026-12-11): свои утилиты и плагины не зависят от менеджера паролей.** Секреты берутся
только через посредника `sb`: в `config/refs/*.refs` и в коде — ссылки `sb://<запись>/<поле>`, а в каком
менеджере лежит запись, знает одно место — `secret-broker/items.toml` (§2.2). Сменить менеджер = новый
бэкенд посредника и модуль приложения вместо `bitwarden/`, потребители не меняются. Тексты для человека
говорят «менеджер паролей», а не имя продукта. 1Password удалён (2026-12-11), `op://` больше нет.
**Менеджер — драйвер посредника (2026-12-11, п. 88).** Ядро `sb` знает только интерфейс: имя, значок и «как
открыть сейф» отдаёт бэкенд записи (умолчания — драйвер, подсказка — `policy.toml`), окно, `sb status`,
ошибки и уведомления берут их оттуда. Сменить менеджер — три шага: (1) драйвер
`secret-broker/src/internal/backend/<менеджер>.go` (`backend.Register`); (2) секция `[backends.<менеджер>]`
в `policy.toml` и новые `ref` в `items.toml`; (3) модуль `config/conf.d/<менеджер>/` вместо `bitwarden/` —
он же кладёт клавиши (`~/.config/niri/passwords.kdl`) и настройки своего плагина Noctalia.

**Посредник секретов — MVP сделан (2026-12-10, backlog п. 65).** `secret-brokerd` + `sb` (Go, один
бинарник, сборка в Docker из `secret-broker/src`), служба сессии, сокет `$XDG_RUNTIME_DIR/secret-broker/sock`.
Кто просит — по ядру (`SO_PEERCRED` + pidfd → `/proc/<pid>/exe`, папка, цепочка предков), правила —
`policy.toml`, окно — плагин Noctalia `dotfox/secret-approve` (панель по центру, слой overlay, работает в
«Фокусе»; Enter — Разрешить, Esc — Отклонить, 60 с без ответа — отказ). Агентам можно давать любые записи,
включая рабочий Keycloak с TOTP, **только через окно** и твоё «Разрешить». TOTP считает менеджер
(у Bitwarden — Premium; без него — понятная ошибка `field_unavailable` с причиной от драйвера).
Уровень защиты — 1 из 3 (исследование §3.3): от ошибок и prompt injection агентов, не от вредоносного кода
под твоим пользователем (`bw serve` на 127.0.0.1:8087 открыт всем локальным процессам, пока сейф открыт).
Дальше: свой `bw serve` у брокера на сокете под отдельным пользователем, политика в `/etc`, polkit для
важного (фаза 5), Quick fill (фаза 2).

### 6.1 1Password (справочно, удалён 2026-12-11)

> Не стоит и в репо его нет. Ниже — что выяснили, пока сравнивали: цена, механика окон, сценарии Keycloak.

**Цена:** Individual — $2.99 в месяц при оплате за год, **около $36 за первый год** (промо,
при покупке на 1password.com). Дальше **$3.99 в месяц, около $48 в год**. Есть пробный период
на 14 дней, на нём проверяем все сценарии.

**Установка:** официальный APT.
- ключ `https://downloads.1password.com/linux/keys/1password.asc` →
  `/usr/share/keyrings/1password-archive-keyring.gpg`;
- репозиторий `https://downloads.1password.com/linux/debian/amd64 stable main`;
- политика debsig: `/etc/debsig/policies/AC2D62742012EA22/1password.pol`.

Пакет `1password` в postinst сам переписывает `/etc/apt/sources.list.d/1password.sources` при каждом
обновлении, поэтому модуль (удалён, есть в истории git) клал ровно эти файлы (байт в байт), а не
`[bootstrap.apt.sources]`: два источника с разным `Signed-By` ломают `apt update` целиком.

SSH-агент, CLI и системная разблокировка работают **только при установке из APT**, не из
Flatpak или Snap. Quick Access вешаем на бинд niri (`1password --quick-access`): глобальных
горячих клавиш на Wayland нет.

**Сценарии** (рабочий SSO: Keycloak, логин + пароль, затем TOTP):

| Сценарий | Как | Статус |
|---|---|---|
| Вход в Keycloak в браузере | расширение заполняет логин, пароль и TOTP | ✅ из коробки |
| kubectl на ноутбуке | `kubelogin` открывает браузер, 1Password заполняет форму, токен кэшируется на часы | ✅ |
| kubectl агентом на сервере | device code или туннель `LocalForward 8000 localhost:8000` (см. ниже) | ❓ проверить |
| Агент берёт секрет через `op` | системное окно polkit показывает аккаунт и **процесс-запросчик**, сессия на терминал (10 мин простоя, макс. 12 ч), в журнале видно команду и приложение | ✅ только на ноутбуке |
| SSH-ключи для агентов на сервере | SSH-агент 1Password + `ssh -A`, окно «приложение X хочет ключ Y для хоста Z» | ✅ лучший вариант |
| Агент на сервере без окна | service account с доступом только к отдельному хранилищу | 🟡 |

Ограничения:
- Окно показывает «кто», но не «зачем». Зачем ему доступ, агент пишет в чате, точную команду видно в журнале.
- Подтверждение действует на **весь аккаунт**, не на одну запись. Чтобы ограничить, используем
  **1Password Environments**: у каждого своё подтверждение.
- «1Password for Agents» (октябрь 2026) пока работает только с партнёрскими агентами
  (ChatGPT Work, Grok Bot, Muse; Claude Duet скоро), **не с Claude Code и Hermes**.
- Сканера отпечатков нет (на Vivobook есть ELAN `04f3:0c90`, но libfprint его пока не
  поддерживает, MR !641 не влит), поэтому подтверждаем системным паролем. Позже можно добавить FIDO2-ключ
  (YubiKey) через `pam_u2f` для polkit, проверить на месте.
- ⚠️ **Политика компании:** хранить корпоративный TOTP в личном менеджере, а тем более давать к нему
  доступ агентам, может быть запрещено.

**Проверка device code для Keycloak** (спросить некого, проверяем сами):
1. `https://<keycloak>/realms/<realm>/.well-known/openid-configuration`: есть ли
   `device_authorization_endpoint`.
2. `kubectl oidc-login get-token --grant-type=device-code …` с параметрами из kubeconfig.
   `unauthorized_client` означает, что выключено.
3. Если выключено: обычный вход + `LocalForward 8000 localhost:8000` в `~/.ssh/config` для
   сервера. Ссылку открываем в Firefox на ноутбуке, 1Password заполняет форму, редирект по
   туннелю уходит на сервер.

---

## 7. Сеть и маршрутизация

### Общая схема

```
                 ┌─ NetBird «работа» (wt0, ядро) ── рабочие сети, маршруты и DNS от админов
                 │    (исключён из TUN маршрутизатора)
приложения ──────┤
                 └─ маршрутизатор (TUN) ───────────┬─ netbird-home (SOCKS5 127.0.0.1:1081) ── домашний сервер
                                                   ├─ DIRECT ── РФ-сайты, локалка
                                                   ├─ Amnezia (AmneziaWG) ── заблокированное / остальное
                                                   └─ REJECT ── реклама, трекеры (по желанию)
```

### NetBird: два аккаунта одновременно

- Установка: официальный APT `pkgs.netbird.io/debian`, пакеты `netbird` и `netbird-ui`
  (Debian 13+, нужны `libgtk-4-1 libwebkitgtk-6.0-4 xdg-utils`). Иконка в трее Noctalia.
- Профили NetBird переключают аккаунты, но **подключён только один**, поэтому:
  - **рабочий аккаунт** — основной сервис NetBird с интерфейсом, GUI, маршрутами и DNS;
  - **домашний аккаунт** — второй экземпляр отдельным systemd-сервисом в официальном режиме
    netstack: `NB_USE_NETSTACK_MODE=true`, `NB_SOCKS5_LISTENER_PORT=1081`, свои `--config`,
    `--daemon-addr` и каталог состояния. Без TUN и без GUI, статус через
    `netbird status --daemon-addr …`;
  - в маршрутизаторе правило `IP-CIDR,<домашний диапазон>,netbird-home` → socks5-выход `127.0.0.1:1081`.
- **Чтобы адреса не пересеклись:** в своём домашнем аккаунте меняем диапазон в
  **Settings → Networks → Network Range** (например `10.77.0.0/24`). Оба аккаунта по умолчанию
  берут `/16` из `100.64.0.0/10`.
- ❓ Не проверено: работают ли DNS-имена домашних машин через SOCKS-прокси. Если нет,
  используем `/etc/hosts` или IP.
- Запасной вариант: штатные профили с переключением в один клик.

### Amnezia

- Свой сервер, протокол **AmneziaWG**. Сейчас управляется приложением AmneziaVPN на рабочем Windows.
- На ноутбук переносим управление через **Share → ⋮ → «Поделиться полным доступом к серверу»**
  (ключ `vpn://`) в приложение AmneziaVPN под Linux (`.run`-инсталлятор с GitHub, для Debian 13
  нужны дополнительные xcb-библиотеки, ставим хуком mise).
- ⚠️ **Ключ полного доступа нельзя отозвать**: храним в менеджере паролей, даём только своим
  устройствам. Остальным выдаём гостевые ключи, их можно отзывать.
- Приложение Amnezia остаётся **панелью управления сервером**. Само подключение на ноутбуке
  держит маршрутизатор (раздел ниже).
- Ограничения самого приложения под Linux: split tunneling только по IP, kill switch может
  резать NetBird. Поэтому маршрутизацию отдаём отдельному маршрутизатору.

### ❓ Маршрутизатор на ноутбуке: выбираю между двумя вариантами

Clash Verge Rev **отклонён**: слабый интерфейс, лишнее приложение с root-сервисом. Почти вся
экосистема маршрутизации по правилам (ядра mihomo, sing-box, Xray) родом из сообщества обхода
блокировок, поэтому «Ghostty» здесь нет. Остались два кандидата, поиск продолжается.

#### Вариант A: «голое» ядро mihomo + Noctalia + веб-панель (в духе dotfiles)

- **Ядро mihomo** (MetaCubeX, Go, ~36k★): официальный `.deb` из GitHub-релизов
  (`mihomo-linux-amd64-v1.19.34.deb`, 2026-11-11), версию фиксирует mise. В репозиториях Debian
  его нет. Работает как **systemd-сервис** в режиме TUN, без Tauri/Electron.
- **Конфиг** `config.yaml` полностью в dotfiles: правила, исключения NetBird, узлы, kill switch.
  Ключи подтягиваются из менеджера паролей (`sb://`), в git не попадают.
- **Управление из бара:** Noctalia-плагин **Mihomo Control** (`mdj2812/mihomo-control`, v0.2.1).
  Виджет показывает режим и трафик; панель позволяет переключать rule / global / direct, выбирать
  сервер в группах, мерить задержку, смотреть соединения и перезапускать ядро. Есть кнопка в
  Control Center. Альтернатива — плагин `mihomo-tun` (включение и выключение `mihomo.service`).
  ⚠️ Плагины от сообщества, смотрим код перед установкой.
- **Подробный разбор:** веб-панель **zashboard**. Ядро раздаёт её само через `external-ui` на
  localhost: графики, топология «соединение → правило → выход», счётчики правил, история
  соединений. Альтернатива — официальная **metacubexd**.
- Плюсы: всё текстом в git, ничего лишнего, вписывается в Noctalia.
- Минусы: первичная настройка в YAML, красивого «приложения» нет.

#### Вариант B: Hiddify (готовое отполированное приложение)

- https://hiddify.com · https://github.com/hiddify/hiddify-app (~35k★) · релизы:
  https://github.com/hiddify/hiddify-app/releases
- Flutter, собственный форк sing-box (hiddify-sing-box на базе 1.15). Версия 5.9.15
  (2026-11-19). Для Linux есть deb, rpm и AppImage (x64/arm64), VPN работает как системный сервис,
  есть автообновление и router mode.
- **AmneziaWG вплоть до 3.x**, VLESS-Reality, Hysteria2 и другие; маршрутизация по приложениям,
  встроенные и автообновляемые наборы правил.
- Плюсы: самый красивый и цельный клиент, один и тот же на всех платформах.
- Минусы: настройки живут в GUI, а не в git; правила проще, чем у mihomo.
  ❓ Нужно проверить, получится ли так же гибко исключить NetBird (подсети, DNS) и как работает
  kill switch.

#### Общие требования к маршрутизатору (для любого варианта)

- Правила `DOMAIN`, `GEOSITE`, `GEOIP`, `IP-CIDR`, `PROCESS-NAME`, автообновляемые списки.
- **Kill switch** (для mihomo: TUN + `strict-route`).
- **AmneziaWG** (в mihomo: `type: wireguard` + `amnezia-wg-option`, `version: 3` для v3) и
  другие протоколы. Клиентская сторона **мультипротокольная**.
- Сосуществование с NetBird:
  - исключить из TUN `100.64.0.0/10` (рабочий диапазон), рабочие подсети, домашнюю LAN;
  - трафик процесса `netbird` отправлять напрямую;
  - рабочие домены резолвить через DNS NetBird, чтобы перехват DNS не ломал внутренние имена.
- Домашний NetBird: правило `<домашний диапазон> → socks5 127.0.0.1:1081`.
- Конфиг AmneziaWG берём из Amnezia: гостевой ключ в формате нативного `.conf`.

Отклонены или в запасе: Clash Verge Rev, FlClash (Flutter, mihomo, один разработчик),
Clash Party (Electron), Throne (sing-box, бывший NekoRay, старомодный интерфейс).

### ❓ Управление VPN-серверами и выдача доступа: не решено

- Требование: **не привязываться к одному протоколу Amnezia**, нужна возможность держать и другие
  (VLESS-Reality, Hysteria2 и т.д.) на нескольких серверах, удобно выдавать и отзывать доступ.
- Известный факт: клиент Amnezia для своих серверов даёт только статичные ключи. Подписок по
  ссылке с автообновлением нет (issue amnezia-client#3292 открыт).
- К этому вопросу вернёмся отдельно, когда появятся новые серверы.

---

## 8. Открытые вопросы и что проверить на месте

- [ ] Windows на Vivobook: оставить рядом или стереть. (На рабочем ноутбуке — dual boot.)
- [ ] Рабочий ноутбук: свободное место на ESP (100 МБ), сжать C: (сейчас можно 167 ГБ), выбрать режим гибридной графики — см. `docs/hardware/work-laptop.md`.
- [ ] Device code у Keycloak (раздел 6), иначе туннель `LocalForward`.
- [ ] DNS домашнего NetBird через SOCKS-прокси.
- [ ] Выбрать маршрутизатор: mihomo + Noctalia или Hiddify (раздел 7), продолжаю искать.
- [ ] Kill switch маршрутизатора не ломает рабочий NetBird.
- [ ] Сменить Network Range в домашнем аккаунте NetBird.
- [ ] FIDO2-ключ для подтверждений посредника секретов (по желанию).
- [ ] Политика компании: корпоративный TOTP в личном менеджере паролей, рабочий код на внешнем сервере.
- [ ] Управление VPN-серверами с поддержкой разных протоколов (раздел 7).
- [ ] mise на ВМ: папка conf.d без `mise.toml`; что пишет `--save-env`; `mise config ls` изнутри репо (раздел 2.3).
- [x] Vivobook: железо собрано (`docs/hardware/vivobook.md`) — Wi-Fi MT7902 → ядро и `firmware-mediatek` из backports.
- [ ] Vivobook перед установкой: Secure Boot, Fast Startup, ESP — на месте (BitLocker выключен, под Debian 179,8 ГБ неразмечено); разрешение экрана (1080p или 2.8K) — `niri msg outputs`; USB-Ethernet или USB-модем для установки.
- [ ] Кабель USB-C → DisplayPort, монитор в левый Thunderbolt рабочего ноута.
- [ ] NVIDIA под niri засыпает (`/sys/bus/pci/devices/0000:01:00.0/power/runtime_status` = `suspended`); работает профиль VRAM; сон/пробуждение.
- [ ] Мониторы: строки из `niri msg outputs` в `monitors.kdl`; крышка закрыта + экраны погашены по простою → ноутбук не засыпает; X11-приложения при мониторе над/под ноутбуком.
- [ ] Питание: `powerprofilesctl`, `platform_profile`, лимит 80 % держится после перезагрузки и сна, ватты в простое (ориентир 13–16 Вт), расход за ночь в s2idle.
- [ ] Прошивки: `isenkram-autoinstall-firmware -l` пусто, `journalctl -k | grep -i firmware` без ошибок; звук — `sof-audio-pci-intel-tgl` или `snd_hda_intel`.
- [x] Перед первым push на GitHub: личная git-идентичность в репо и переписать авторов коммитов (2026-12-09: все коммиты от `ivanhoe_fx <…@users.noreply.github.com>`).
- [ ] Wi-Fi в баре Noctalia: виджет и Control Center работают только через **NetworkManager**, а на
  `segfault` сеть сейчас через `ifupdown` + `wpasupplicant` (донгл, по нему же идёт SSH). Проработать
  отдельно: переезд на NM, план отката, только вместе с Сёмой у ноутбука.
- [ ] Доступ `ren` → `segfault` вне дома: домашний NetBird вторым экземпляром в netstack на
  `segfault` и на `ren` (на `ren` основной NetBird рабочий, его не трогаем). Сейчас — только дома (`docs/hardware/vivobook.md`, «Доступ с `ren`»).

## 9. Следующие шаги

1. Скелет по разделу 2: `Makefile`, `config/` (`miserc.toml`, `config.toml`), первые папки
   `conf.d/` (zsh, cli, git, niri, noctalia, ghostty) и слой `vivobook`: ядро и
   `firmware-mediatek` из trixie-backports, чтобы заработал встроенный Wi-Fi и можно было вынуть донгл.
2. Прогнать `make install MACHINE=vivobook` на `segfault` по флоу из раздела 2, закрыть ❓ из
   раздела 2.3, исправить ошибки.
3. Добавить сеть: NetBird (два экземпляра), выбранный маршрутизатор + конфиг, AmneziaVPN.
4. Установить на рабочий ноутбук.
5. Серверная часть: LazyVim, Java, агенты, herdr/tmux, atuin sync.

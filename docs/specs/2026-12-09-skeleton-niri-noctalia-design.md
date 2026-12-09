# Каркас dotfiles + niri и Noctalia на `segfault`: спецификация

> 2026-12-09. Согласовано с Сёмой в чате (brainstorming). Источник правды по решениям — `docs/plan.md`;
> эта спецификация описывает первый рабочий кусок и не пересматривает решённое там.
> Пометка **[моё]** — решение агента, Сёма его не обсуждал; меняется одной строкой.

## Зачем

Сёма хочет уже сейчас нормально работать за Vivobook `segfault`: войти через красивый экран входа,
попасть в niri с баром Noctalia, открыть терминал и браузер, переключить раскладку, видеть звук,
яркость и батарею, заблокировать экран. Всё ставится только из репо одной командой
`make install MACHINE=vivobook`, чтобы так же потом поднять рабочий ноутбук.

Планка качества — «как Ghostty»: отполированные инструменты с текстовым конфигом в git, без
костылей и ручных правок на машине.

## Цели

1. **Каркас репо** по разделу 2 плана: `Makefile` (`install`, `secrets`, `update`, `check`,
   `forget`), `config/` (`miserc.toml` с `env_sets`, `config.toml`, `mise.lock`), первые папки
   `conf.d/`. Закрыть ❓ из раздела 2.3 по факту на `segfault`.
2. **Слои работ** без названий контор (схема ниже), пока пустые или минимальные.
3. **Рабочий стол на `segfault`**: экран входа Noctalia Greeter → niri → Noctalia, Ghostty, Firefox,
   раскладки, звук, яркость, батарея, блокировка.

## Не цели (отдельные задачи)

- **Wi-Fi в баре Noctalia** — нужен NetworkManager вместо `ifupdown`, а SSH идёт через тот же
  донгл. Записано ❓ в `docs/plan.md` (раздел 8), делаем вместе с Сёмой у ноутбука.
- Слой `vivobook`: ядро и `firmware-mediatek` из trixie-backports (встроенный Wi-Fi MT7902).
  Только вместе с Сёмой у ноутбука — может оборвать SSH.
- 1Password, NetBird, маршрутизатор, LibreWolf, Telegram, Claude Desktop, Steam.
- Наполнение слоёв работ (тенанты NetBird, токены, kubelogin).
- Swap (zram + swap-файл) — если останется время, отдельным коммитом.
- Рабочий ноутбук.

## Анти-цели (провал, даже если «работает»)

- Что-то правится на машине руками, мимо репо.
- В публичном репо видно, где Сёма работает (названия, домены, хосты GitLab, адреса тенантов).
- Секреты в git.
- Обрыв SSH-доступа к `segfault` (сеть не трогаем).
- Тяжёлые чужие стеки ради мелочи (пол-GNOME, Qt+Xorg ради экрана входа).
- Ставится что-то на `ren`.

## Ограничения

- `segfault`: Debian 13.8 минимальный, ядро 6.12 из trixie, пользователь `loom`, sudo без пароля,
  есть `git`, `make`, `wget`; **нет** `curl`, `gpg`, `mise`. Экран eDP **2880×1620** (из
  `/sys/class/drm`), `intel_backlight` есть. Сеть — USB-донгл через `ifupdown`. Swap нет.
- Флоу: правка на `ren` → коммит → `git publish` (псевдоним `push origin master`, только в этом
  репо) → `ssh segfault 'cd ~/work/dotfiles && git pull'` → `make check` (dry-run), показать Сёме →
  `make install` → проверка выводом команд и скриншотами `grim` через `MEDIA:`.
- Версии и наличие пакетов проверены 2026-12-09 (madison, `Packages` репозиториев):
  niri 26.04, xwayland-satellite 0.8.3, ghostty 1.4.0 (OBS DankLinux, Debian_13); noctalia 5.7.0
  (`pkg.noctalia.dev`, suite `trixie/`), noctalia-greeter 1.7.2 (`pkg.noctalia.dev`, suite
  **`trixie-backports/`**, тянет `libwlroots-0.20` оттуда же); greetd 0.10.3, tuigreet 0.9.1,
  power-profiles-daemon 0.30, upower 1.90.9, fonts-inter 4.1, fonts-jetbrains-mono 2.304,
  grim 1.4.0 (trixie); mise v2026.12.6. Перед реализацией перепроверить.

## Подходы, которые рассматривали

### Как входить в систему

| Вариант | Итог |
|---|---|
| **Noctalia Greeter** на greetd | ✅ **выбран.** Та же команда и стиль, что у бара, Sync переносит обои, цвета, шрифт и масштаб из Noctalia, пакет для Debian, текстовый конфиг |
| DMS Greeter | стиль чужой оболочки, синхронизируется только с DMS |
| ReGreet | нет пакета в Debian, подгонять под Noctalia через CSS |
| SDDM + тема Astronaut | понравилась внешне, но Qt+Xorg (~240 пакетов), X11, HiDPI и раскладка руками |
| GDM | ~480 пакетов GNOME, вид GNOME |
| tuigreet / ly | консоль; `tuigreet` — **запасной** на том же greetd |
| старт с tty / автовход + блокировка | niri рекомендует менеджер входа: падение niri → открытый шелл; цикл `niri-session` из `.zprofile` (niri #1914) |

Исследование со скриншотами: `~/yt-notes/login/` (`raw/greetd-greeters.md`, `raw/display-managers.md`).

### Как назвать слои работ

| Схема | Итог |
|---|---|
| **Проекты OpenJDK** (`valhalla`, `panama`, `amber`, `leyden`…) | ✅ **выбрана**: пара к пользователю `loom` (Project Loom), имена читаются |
| Магические числа (`cafebabe`, `deadbeef`…) | hex-имена плохо читаются в конфиге |
| Сборщики мусора JVM (`shenandoah`, `zgc`…) | шутка про «мусор» на текущей работе, имён мало |

### Как пушить

Push в `master` разрешён Сёмой для этого репо. Правило Hermes `approvals.deny: 'git push * master*'`
глобальное (шаблон по тексту команды, исключений по репо нет), поэтому в dotfiles заведён
репо-локальный псевдоним `git publish`. В других репо так не делать. Force push запрещён.
Историю git не переписываем: название конторы убрано обычным коммитом.

## Что решено

### 1. Каркас

```
dotfiles/
├── Makefile                 # install MACHINE=… / secrets / update / check / forget JOB=…
├── .gitignore               # *.local.toml, *.local.lock (уже есть *.local.toml — дополнить)
└── config/                  # ← ~/.config/mise (mise bootstrap --config-dir config, запуск из $HOME)
    ├── miserc.toml          # auto_env=false, env_conf_d=true, [env_sets]; без env
    ├── config.toml          # min_version, настройки mise, базовые apt-пакеты любой машины
    ├── mise.lock            # mise lock --global, коммитим
    ├── secrets/             # <слой>.refs — ссылки op://… (пока пусто или шаблон)
    └── conf.d/
        ├── zsh/             # mise.toml: zsh, autosuggestions, syntax-highlighting, zshrc (минимум)
        ├── cli/             # mise.toml: [tools] starship, zoxide, fzf (atuin — позже, нужен sync)
        ├── git/             # mise.toml: общий gitconfig; mise.valhalla.toml: includeIf под ~/work/valhalla/
        ├── niri/            # mise.desktop.toml: OBS-репо, niri, xwayland-satellite, порталы, config.kdl
        │                    # mise.vivobook.toml + vivobook.kdl → ~/.config/niri/host.kdl
        ├── noctalia/        # mise.desktop.toml: репо pkg.noctalia.dev, noctalia, конфиг TOML
        ├── greetd/          # mise.desktop.toml: greetd, tuigreet → noctalia-greeter, greeter.toml, включить greetd
        ├── ghostty/         # mise.desktop.toml: ghostty, config
        ├── firefox/         # mise.desktop.toml: APT Mozilla, firefox
        ├── pipewire/        # mise.desktop.toml: pipewire-audio, wireplumber (если не придут зависимостями)
        ├── fonts/           # mise.desktop.toml: Inter, JetBrains Mono, Noto Color Emoji
        ├── power/           # mise.desktop.toml: upower, power-profiles-daemon
        └── intel-gpu/       # mise.intel-gpu.toml: intel-media-va-driver, firmware-intel-graphics, vainfo
```

- Набор слоёв: `vivobook = ["desktop", "asus", "intel-gpu", "valhalla", "vivobook"]`,
  `work-laptop = ["desktop", "asus", "intel-gpu", "nvidia", "valhalla", "work-laptop"]`.
  Слой `asus` пока пустой (лимит заряда 80 % — позже), `nvidia` не трогаем.
- Общий слой `work` из плана **заменяется** слоями работ (см. ниже).
- `make install MACHINE=…`: ставит `curl` и `gpg` (через apt), mise фиксированной версии
  (`mise.run` + `MISE_VERSION`), бэкапит мешающие дефолтные файлы (`~/.zshrc`, `~/.bashrc` и т. п.),
  затем из `$HOME` запускает `mise bootstrap --config-dir config -E <машина> --save-env`. Без
  `MACHINE` или с неизвестным именем — ошибка до любых изменений.
- `make check` = `mise bootstrap --dry-run`; `make update` = `git pull` + bootstrap;
  `make secrets` = `op run --env-file=… -- mise bootstrap` (пока каркас, 1Password не стоит).
- ❓ из раздела 2.3 закрыть на `segfault` и записать в план: грузится ли папка без `mise.toml`;
  что пишет `--save-env`; `mise config ls` изнутри репо.

### 2. Слои работ

- Каждая работа — свой слой с кодовым именем из проектов OpenJDK, по порядку: первая — `valhalla`,
  следующие — `panama`, `amber`, `leyden`, `babylon`. **[моё]** Сейчас заводим один слой
  `valhalla`; сколько у Сёмы работ, он не сказал — второй слой добавляется так же.
- Что принадлежит слою `valhalla`:
  - код в `~/work/valhalla/`; свой `mise.toml` в этой папке с энвами работы (активны только в ней);
  - `conf.d/git/mise.valhalla.toml` → `~/.config/git/valhalla.inc`, подключается через
    `includeIf "gitdir:~/work/valhalla/"`; рабочая почта и прочее приватное — не в git, а из
    1Password при `make secrets` (сейчас заготовка без значений);
  - `config/secrets/valhalla.refs` — только ссылки `op://…`;
  - настоящее название, домены, хосты GitLab — только в 1Password или
    `~/.config/mise/valhalla.local.toml` (gitignored).
- **Уход с работы** — `make forget JOB=valhalla`: `mise bootstrap unapply valhalla`, удаление
  apt-пакетов и apt-источников, объявленных в файлах `mise.valhalla.toml` (mise их не удаляет),
  удаление `~/work/valhalla/` и локальных секретов этого слоя — с подтверждением. Убрать слой из
  `env_sets` — коммитом в репо (вручную, тем же шагом).
- В этой задаче слой минимальный: структура, `includeIf`, пустой refs, рабочая цель `forget`
  (проверить на пустом слое через `--dry-run`).

### 3. Рабочий стол

**Вход.** greetd + Noctalia Greeter, пакет сам ставит greetd-override (vt 7, пользователь
`_greetd`). Конфиг `/var/lib/noctalia-greeter/greeter.toml` из репо:
- `[user] default = "loom"` — сразу поле пароля; `[session] default = "niri"`;
- обои на весь экран с **полным размытием** (`[appearance.wallpaper] blur = 1.0`, `tint` по вкусу);
- крупные часы над формой (`[clock] time_font_size` ~ 96–120), `hide_logo = true`;
- схема цветов `Synced` (Sync из Noctalia по обоям), шрифт Inter;
- `[keyboard] layout = "us,ru"`, те же опции, что в niri;
- масштаб — как у niri на этом экране (Sync или `[output].scale`).
- Ограничения (сказаны Сёме): размытие только всего экрана, форма всегда в карточке, кнопки
  питания только в углу, индикатора раскладки и Caps Lock в 1.7.2 нет (PR #201, #157).
- **Перед включением** запустить гритер окном внутри niri (`env -u GREETD_SOCK noctalia-greeter`)
  и прислать скриншот. Включать greetd только после «ок» Сёмы. Запасной — `tuigreet`.

**niri.** Из OBS DankLinux (ключ по плану). `config.kdl` в репо: основа — дефолтный конфиг niri
26.04, плюс:
- `input { keyboard { xkb { layout "us,ru"; options "ctrl:nocaps,grp:win_space_toggle"; } } }` —
  **[моё]** переключение раскладки Super+Space; Noctalia по умолчанию вешает туда лаунчер, поэтому
  лаунчер — на `Mod+D` (стандартный бинд niri для лаунчера);
- `spawn-at-startup "noctalia"`; бинды на лаунчер, блокировку и т. п. — командами Noctalia;
- в конце `include optional=true "host.kdl"` (хостовый экран), потом общий `monitors.kdl` по плану;
- `vivobook.kdl` → `~/.config/niri/host.kdl`: eDP в `0,0`, режим и масштаб по `niri msg outputs`.
  **[моё]** стартовый масштаб 1.75, уточнить по скриншоту;
- порталы: `xdg-desktop-portal-gnome` + `-gtk` (Recommends niri) — проверить, сколько тянут, и
  не поставить при этом GNOME-стек; `gnome-keyring` — по Recommends niri.

**Noctalia.** Репо `pkg.noctalia.dev` (keyring + sources, suites `trixie/` и при надобности
`trixie-backports/`). Конфиг TOML в репо, тема от обоев (Material You). Бар: рабочие столы,
часы, раскладка, звук, яркость, батарея, профиль питания, трей; **сеть не выводим** до
NetworkManager. Блокировка — встроенная в Noctalia, плюс блокировка по простою. Recommends:
`upower`, `power-profiles-daemon`, `sound-theme-freedesktop` (`ddcutil` не нужен на Vivobook).

**Обои.** Сёме понравился стиль SDDM Astronaut (космос, иллюстрация). **Подобрать 3–4 варианта
в этом духе со свободной лицензией, показать и дать выбрать** — один файл и для Noctalia, и для
экрана входа. До выбора — обои Noctalia по умолчанию.

**Приложения.** Ghostty (OBS DankLinux), конфиг в репо; Firefox из APT Mozilla
(`packages.mozilla.org`); шрифты Inter, JetBrains Mono, Noto Color Emoji; `grim`, `slurp`,
`wl-clipboard` для скриншотов и буфера.

**Слои.** Всё графическое — `mise.desktop.toml`; Intel VA-API и прошивки графики — `intel-gpu`;
экран Vivobook — `niri/mise.vivobook.toml`. `intel-microcode` — в базу (план, раздел 3).

### 4. Порядок включения входа и кто нужен у ноутбука

Пока нет ни одной сессии, niri некому запустить. Поэтому вход включаем в два шага:
1. Сначала greetd с **`tuigreet`** (запасной вариант, он же первый вход). Сёма один раз вводит
   пароль у ноутбука и попадает в niri.
2. В этой сессии агент по SSH снимает скриншоты и запускает Noctalia Greeter окном для превью.
   После «ок» Сёмы greetd переключается на Noctalia Greeter отдельным коммитом.

Автовход и запуск niri по SSH не используем (см. «Как входить»).

### 5. Кто хозяин конфигов Noctalia и экрана входа

- Репо — источник правды для базового конфига Noctalia (симлинк). Изменения из GUI Noctalia пишет
  отдельным слоем поверх (overlay), в репо они не попадают. По просьбе Сёмы агент переносит
  удачные правки из этого слоя в git. **[моё]**
- Сгенерированное темой (цвета для Ghostty, niri, GTK) в git не кладём — это производное от обоев.
- Экран входа: `greeter.toml` из репо — только то, что задано здесь (обои, размытие, часы, пользователь,
  раскладка). Палитру в него **не** пишем, чтобы схема `Synced` бралась из `sync.toml`, куда её
  кладёт Sync из Noctalia. `sync.toml` в git не идёт.

### 6. Сон на время обкатки

**[моё]** Пока сеть на донгле через `ifupdown` и неизвестно, переподключается ли он после s2idle,
простой Noctalia = блокировка и гашение экрана, **без** засыпания. Закрытие крышки — по умолчанию
logind (засыпание). Drop-in `50-lid.conf` из плана — вместе с мониторами, не в этой задаче.

### 7. Порталы

**[моё]** `xdg-desktop-portal-gnome` (по докам niri нужен для показа экрана) ставим без
Recommends, если `--dry-run` показывает разумный набор зависимостей. Если тянет GNOME-стек —
пока только `xdg-desktop-portal-gtk`, показ экрана откладываем и пишем ❓ в план.

## Как проверяем (готово = проверено на `segfault`)

1. `make check MACHINE=vivobook` показывает план без ошибок; вывод — Сёме до применения.
2. `make install MACHINE=vivobook` проходит; повторный запуск ничего не меняет (идемпотентность).
3. SSH на `segfault` жив всё время; `ip -br a` — донгл с тем же адресом.
4. Превью экрана входа — скриншот, «ок» Сёмы, затем `systemctl is-enabled greetd` = enabled.
5. После перезагрузки Сёма видит экран входа, входит, попадает в niri с баром Noctalia
   (подтверждает Сёма — экран входа `grim` из сессии не снять).
6. Внутри сессии (`grim` по SSH с окружением сессии): скриншот рабочего стола с баром, Ghostty и
   Firefox; `niri msg outputs` — режим и масштаб; `niri msg keyboard-layouts` — us и ru;
   `wpctl status` — звук; `brightnessctl` или ползунок Noctalia — яркость; `upower -d` — батарея;
   блокировка экрана Noctalia срабатывает.
7. ❓ из 2.3 закрыты и записаны в `docs/plan.md`.
8. `docs/plan.md` обновлён в том же коммите, что и решения (вход, нейминг работ, слой `work` →
   слои работ, флоу push).

## Что оставлено исполнителю

- Точный синтаксис mise (apt-источник с suite вида `trixie/`, системные файлы `[bootstrap.files]`,
  включение системных сервисов, `--no-install-recommends` или нет) — по актуальным докам
  mise.en.dev, проверять `--dry-run` на `segfault`.
- Где лежит `greeter.toml` в репо и как mise кладёт его в `/var/lib/noctalia-greeter/` с владельцем
  greetd-пользователя.
- Конкретные бинды niri и раскладка виджетов в баре (по дефолтам niri и Noctalia, потом
  подкрутим по скриншотам).
- Как снимать скриншот по SSH из сессии (`WAYLAND_DISPLAY`, `XDG_RUNTIME_DIR` пользователя `loom`).

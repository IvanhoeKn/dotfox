# Wayland-окружения с тайлингом: что есть в конце 2026 (DE и наборы «композитор + оболочка»)

> Исследование для Сёмы: альтернативы и идеи для его сетапа (Debian 13 + niri + Noctalia v5).
> Дата среза: 21.12.2026. Ничего не устанавливалось; версии Debian сверены через madison,
> звёзды и релизы — через GitHub/Codeberg API в тот же день. Скриншоты лежат в `../img/de/`.
> Бары и оболочки (Quickshell, AGS, Waybar…) — в соседнем отчёте, здесь только «среды целиком».

## 1. Какие бывают категории

**Полноценное DE со встроенным тайлингом**: один вендор делает композитор, панель, апплеты, настройки,
экран входа и блокировки. Тайлинг там — режим, который включаешь, а не отдельная философия (COSMIC;
Plasma, где тайлинг — встроенные «tiles» KWin или JS-скрипты вроде Karousel и Krohnkite; GNOME с
расширениями). **Тайлинговый композитор + своя оболочка**: композитор (Hyprland, niri, sway, mango,
Miracle, Pinnacle, river) управляет только окнами, а бар, лаунчер, уведомления, сеть и блокировку
собираешь сам — как у тебя сейчас (niri + Noctalia). Есть и **готовые сборки** поверх второго типа
(Omarchy, Zirconium, HyDE и т. п.): это чужие dotfiles или образ ОС; ты их отверг, поэтому они здесь
только для справки.

Для твоих «topic»-воркспейсов (по идее xmonad TopicSpace) важны четыре возможности:
(a) **свой layout на каждом воркспейсе**, (b) **правило «окно X → воркспейс Y» + плавающее окно
заданного размера**, (c) **автозапуск приложений при входе на пустой воркспейс**, (d) **правило,
которое зависит от воркспейса** (например, «на `фон` музыка плавает маленькой»).

| | (a) layout на воркспейс | (b) окно → воркспейс, float+размер | (c) запуск на пустом | (d) правило по воркспейсу |
|---|---|---|---|---|
| Hyprland 0.55+ | ✔ `layout`, `layout_opts` | ✔ | ✔ `on_created_empty` (в коде и тестах, в таблице вики нет) | ✔ матчер `workspace` |
| mango | ✔ `tag_rule … layout_name` | ✔ | ✘ в доках правил нет | частично (правила тегов) |
| Pinnacle | ✔ кодом (Lua/Rust, layout получает активные теги) | ✔ кодом | ✔ кодом (своя логика) | ✔ кодом |
| Miracle WM | ✘ (i3-дерево; есть WASM-плагины) | частично | ✘ / плагином | плагином |
| COSMIC | только тайлинг вкл/выкл на воркспейс | ✘ (только float-исключения) | ✘ | ✘ |
| Plasma + Krohnkite | ✔ `Output:Activity:Desktop:layout` | ✔ правила KWin | ✘ | частично |
| Plasma + Karousel | выбор, какие рабочие столы тайлить | ✔ правила KWin | ✘ | ✘ |
| niri (сейчас) | только оверрайды `layout {}` (gaps, ширины…), модель всегда «лента» | ✔ `open-on-workspace` | ✘ | ✘ |
| sway/swayfx | ✘ (дерево i3, вручную) | ✔ `assign`/`for_window` | ✘ (скриптом через IPC) | ✘ |

Источники по строкам: Hyprland[14][17][18], mango[31], Pinnacle[34][35], Miracle[26][29],
COSMIC[4][5][6][7], Krohnkite[23], Karousel[21][50], niri[39].

## 2. Сводная таблица

| Название | Модель тайлинга | Per-workspace layouts / topics | Оболочка в комплекте | Путь на Debian 13 | Конфиг | ★ / последний релиз | Вердикт |
|---|---|---|---|---|---|---|---|
| **COSMIC** (System76, Rust/iced) | авто-тайлинг (деление пополам) + «стопки» (вкладки) + float; режим на каждый воркспейс | тайлинг вкл/выкл на воркспейс, закреплённые воркспейсы; общих правил окон нет | **полная**: панель, док, апплеты (сеть/VPN), лаунчер, настройки, greeter, lock | нет в Debian ни в одной ветке; неофициальный APT-репозиторий `cosmic-trixie` 1.12.0 | RON-файлы `~/.config/cosmic/*/v1/<ключ>`, пишет GUI | 7,1k; epoch-1.12.0 от 01.12.2026 | лучшее «готовое DE с тайлингом», но topics нет, а в Debian только неофициально |
| **KDE Plasma 6.3 + Karousel** | скроллинг-колонки, как в niri (скрипт KWin) | можно выбрать, какие рабочие столы тайлить; правила KWin «окно → стол/activity» | полная (Plasma) | Plasma 6.3.6 в trixie (официально); скрипт ставится tarball'ом в `~/.local/share/kwin/scripts` | INI (kwinrc, kwinrulesrc), пишет GUI | 1,2k; v0.19 от 12.12.2026 | «niri внутри Plasma»; один монитор, VPN-UI лучший |
| **Plasma + Krohnkite** | dwm-like: tile, monocle, columns, spread, stair, binary tree | ✔ layout по умолчанию для `монитор:activity:стол` | полная | trixie + скрипт | INI | Codeberg 185★ (на GitHub архив 1,2k); 0.9.11.1 от 27.11.2026 | самый гибкий тайлинг в Plasma |
| Plasma + Polonium | автотайлинг (наследник Bismuth) | layouts по столу/экрану | полная | **не подходит**: нужна Plasma ≥ 6.4, в trixie 6.3 | INI + DBus | 1,2k; v1.2.2 от 23.10.2026 | только на forky/sid |
| Plasma 6.4+ «tiles» | ручные зоны KWin (Meta+T) | разные tiles на каждом столе | полная | в trixie 6.3 этого нет | GUI | — | на Debian 13 недоступно |
| GNOME + PaperWM / Forge / Tiling Shell | скроллинг / i3-like / зоны | слабо | полная | PaperWM только в forky/sid (51.0.0); GNOME 48 в trixie | gsettings | PaperWM 4,4k; v51.0.0 | GNOME ты отверг, только для справки |
| **Hyprland** (+ hypr*-утилиты) | dwindle, master, scrolling, monocle + **свои layouts на Lua** | **✔ всё нативно**: layout на воркспейс, `on_created_empty`, persistent, правила по воркспейсу | нет (только утилиты: hyprlock, hypridle, hyprpaper, hyprlauncher, hyprpolkitagent, hyprsunset) | trixie-backports 0.55.2; upstream 0.57.2 | Lua (`hl.*`) с 0.55, текст в git | 41k; v0.57.2 от 09.11.2026 | лучший кандидат под topics |
| niri (текущий) | бесконечная лента колонок | именованные воркспейсы + `layout {}`-оверрайды; без смены модели и без запуска на пустом | нет | не в Debian; OBS | KDL, текст | 29,7k; v26.04 | гибкость воркспейсов ниже, чем у Hyprland |
| **mango** (mangowc, на dwl) | scroller, vertical-scroller, master-stack, monocle, dwindle и др.; теги вместо воркспейсов | ✔ `tag_rule=id:N,layout_name:…` | нет | не в Debian; сборка из исходников, нужен wlroots 0.19 (в trixie 0.18) + scenefx | `config.conf` (есть и TOML) | 4,2k; 0.19.19 от 20.12.2026 | интересная смесь niri и dwm, но на Debian всё вручную |
| **Miracle WM** (на Mir) | i3-like ручной тайлинг + float + свой WM на WASM-плагинах | имена воркспейсов; layout на воркспейс только плагином | нет (i3/sway IPC → Waybar) | не в Debian; snap (classic) или PPA для Ubuntu | YAML, hot-reload | 827★; v0.12.0 от 30.11.2026 | красиво, но Debian-путь — snap |
| **Pinnacle** (Smithay, «AwesomeWM для Wayland») | layout-генераторы в конфиге (master-stack, dwindle, spiral, corner, fair) или свои деревья (flexbox) | ✔ программно: конфиг получает активные теги и строит дерево | нет (Snowcap — WIP-виджеты) | не в Debian; AUR/Nix/исходники | Lua или Rust-программа | 654★; v0.2.4 от 27.06.2026 | топики пишешь сам, проект маленький |
| Jay | i3-like | ✘ | нет | `cargo install` | TOML или Rust | 749★; v1.15.1 | нишевый |
| sway | дерево i3 | ✘ (assign/for_window) | swaybar | trixie 1.10.1; forky 1.12 | текст i3 | 17,6k; 1.12 | надёжный, но статичный |
| **swayfx** | sway + blur, тени, скругления, затемнение неактивных | как sway | как sway | не в Debian | текст i3 | 2,5k; 0.6.2 от 19.12.2026 | «sway с эффектами», без новых layout'ов |
| river 0.5 | композитор + **отдельный процесс-WM** по протоколу river-window-management | зависит от выбранного WM | нет | не в Debian; Zig | зависит от WM | Codeberg 1,37k; v0.5.2 от 10.11.2026 | конструктор для своего WM |
| wayfire | stacking + плагин simple-tile | ✘ | нет | trixie 0.9.0 (sid 0.10) | INI | 3,1k; v0.11.0 | не про тайлинг |
| labwc | stacking (как Openbox) | ✘ | нет | trixie 0.8.3 (forky 0.20.3) | XML | 3,0k; 0.20.3 | не тайлинг |

Источники таблицы: COSMIC[2][4][5][10][12]; Plasma[21][22][23][24][25][50]; GNOME[41][58];
Hyprland[13][14][15][16][20][56]; niri[39]; mango[30][31][32][57]; Miracle[26][27][28][29];
Pinnacle[33][34][35]; Jay[36]; sway[47]; swayfx[37]; river[38]; wayfire[55]; labwc[54].

### Готовые сборки (справка, ты их отверг)

- **Omarchy**: Arch + Hyprland + Waybar и набор приложений от DHH/omacom; 48,8k★, v4.6.1 (10.12.2026).[42]
- **Zirconium**: образ Fedora bootc с niri и **Dux Shell** (бывший DankMaterialShell, репозиторий переехал в duxlabs-dev).[43][52]
- **Bluefin / Aurora**: образы uBlue (Fedora atomic) с GNOME и KDE соответственно; тайлинг не главное.[63][64]
- **HyDE**: Arch + Hyprland, темы и скрипты; 9,8k★.[59]
- **ML4W**: Hyprland-dotfiles с собственными приложениями настроек; 5,2k★, 2.17.1.[60]
- **JaKooLit**: Hyprland-dots для нескольких дистрибутивов + отдельный инсталлятор `Debian-Hyprland` (собирает всё из исходников); 1,4k★, последний пуш 02.2026.[44]
- **Caelestia**: оболочка на Quickshell для Hyprland («fluid, morphing shell»); 13,8k★.[61]
- **end-4 (illogical-impulse)**: Quickshell-оболочка и dotfiles для Hyprland; 16,9k★.[62]
- **Exodia OS**: Arch-дистрибутив для пентеста на **BSPWM (X11)**, не Wayland.[65]
- **HyprPanel**: популярный бар для Hyprland, **архивирован** в апреле 2026.[45]
- **cosmic-ext-extra-sessions**: скрипты, которые запускают **оболочку COSMIC поверх niri, sway или Miracle**
  вместо cosmic-comp (автор — разработчица COSMIC Victoria Brekenfeld; последний пуш 04.2025).[3][51]

## 3. Подробно о трёх самых подходящих тебе

### 3.1 COSMIC (Epoch 1.12, декабрь 2026)

**Что это.** Epoch 1 вышел 11.12.2025; COSMIC — «rolling release desktop» внутри Pop!_OS, и Pop!_OS 26.04 LTS
вышел 24.11.2026.[1]
Текущий тег epoch-1.12.0 (01.12.2026) принёс наборы тем Constellations.[2]
Перевод на русский есть (каталог `i18n/ru` в cosmic-settings).[49]

**Тайлинг.** Тайлинг включается на каждом воркспейсе отдельно: значение `autotile_behavior = PerWorkspace`,
переключатель «Tile current workspace» в апплете на панели.[4][5]
`Super+S` превращает окно в стопку с вкладками, а новое окно, запущенное на активной стопке, попадает в неё.[4]
LWN хвалит, что режим выбирается на каждый воркспейс отдельно, но отмечает: на экране ноутбука тайлинг
«быстро становится тесным», а плавающее окно, перенесённое на другой воркспейс, снова становится тайловым.[3]
Воркспейсы можно закреплять (pinned), тогда они переживают перезапуск сессии.[8]

**Topics: нет.** Window rules — это только исключения из тайлинга (float), «окно X → воркспейс Y» и
другие правила висят открытым запросом #847.[6][7]
Значит, «`код` = IDE широко + терминалы стопкой, открываются сами» средствами COSMIC не сделать.

**Вид.** Constellations переключают обои, акцент, шрифты и иконки одним кликом; есть редактор темы
(акцент, фоны окон и контейнеров, оттенок текста, форма углов) и frosted glass отдельно для панелей,
апплетов, системного UI и окон.[1][5]
Раскладка «панель сверху + док снизу» близка к macOS (см. `de-cosmic-2.jpg`), но строгость
«как в macOS» упирается в iced-виджеты COSMIC: тему GTK/Qt-приложений он подгоняет лишь частично.

**Сеть/VPN.** Апплет сети и Settings → Networking → VPN работают через NetworkManager. После перехода на
библиотеку nmrs был баг: OpenVPN поверх Ethernet нельзя было отключить из апплета.[9]
WireGuard в том же разборе классифицировался правильно.[9]

**Конфиг.** Каждый параметр лежит отдельным RON-файлом (например
`~/.config/cosmic/com.system76.CosmicComp/v1/workspaces`). Класть в git можно, но пишет их GUI, а
экспорт Constellation не сохраняет панель, док и шорткаты: их нужно копировать отдельно.[5]

**Debian 13.** В архиве Debian пакетов COSMIC нет ни в trixie, ни в backports, ни в sid.[12]
Есть неофициальный APT-репозиторий `cosmic-trixie` (сборка 1.12.0 под trixie, метапакет
`cosmic-desktop`; greeter спрашивает через debconf, становиться ли менеджером входа).[10]
Для forky/testing есть отдельный неофициальный репозиторий.[11]

**Честные минусы.** Пакеты собирает один человек вне Debian; topics и общих правил окон нет;
на 15″ тайлинг тесный (LWN); баги апплетов ещё встречаются. **Идея на заметку:**
cosmic-ext-extra-sessions запускает панель и апплеты COSMIC поверх niri.[51]
Тогда поведение окон остаётся niri, а оболочка — COSMIC, но репозиторий не обновлялся с 04.2025.

### 3.2 Hyprland (как «набор», без готовых dotfiles)

**Версии.** В trixie-backports лежит 0.55.2, в forky/sid 0.57.2.[13]
Upstream: v0.57.2 от 09.11.2026.[20]
Hyprland официально указывает путь установки для Debian 13 через backports.[48]
С 0.55 конфиг пишется на Lua (`hl.*`); в той же версии появился API простых layouts и
команды expel/consume для scrolling.[19]

**Тайлинг.** Встроены dwindle, master, scrolling (лента колонок, как в niri, с `fit expand`,
`direction`, пресетами ширины) и monocle.[15]
Если их не хватает, свой layout пишется прямо в конфиге: `hl.layout.register(name, {recalculate=…})`,
подключается как `lua:name`.[16]
Так можно сделать «закрыл окно → остальные заняли экран» в ленточной модели.

**Topics: почти всё нативно.** Правило воркспейса задаёт `layout`, `layout_opts`, `persistent`,
`default_name`, gaps, monitor, borders.[14]
Есть `on_created_empty`: в коде и тесте проверено, что
`hl.workspace_rule({ workspace = 2, on_created_empty = 'kitty' })` открывает окно при переходе на пустой воркспейс.[18]
В таблице правил на вики эта опция сейчас не описана.[14]
Window rules матчат по `workspace`, ставят `workspace`, `float`, `size`, `move`, `pin`, `scrolling_width`.[17]
Твои два сценария целиком описываются конфигом:
- `код`: layout `master`, IDE — master шириной ~0,65, терминалы — stack справа;
  `on_created_empty` запускает скрипт, который открывает IDE и два терминала;
- `фон`: layout `monocle` или `dwindle`, браузер на весь экран; для плеера правило
  `float = true, size = {…}, move = {…}, pin` только на этом воркспейсе.

**Оболочка.** Hyprland — только композитор. Набор hypr*-утилит есть в trixie-backports (например
hyprlock 0.9.6).[56]
Рядом с Noctalia или своей Quickshell-оболочкой они не нужны. Quickshell в backports тоже есть: 0.3.0.[53]
HyprPanel архивирован.[45]

**Вид.** Строгий вид собирается: скругления, blur, тени, рамки, gaps задаются глобально, на
воркспейс (`no_rounding`, `no_shadow`, `decorate`) и на окно.[14][17]
Пример обычного dwindle с Waybar — `de-hyprland-1.jpg`.[46]

**Честные минусы.** Почти каждый релиз что-то ломает или помечает устаревшим (0.55 удалил
`dwindle:pseudotile` и др.; hyprlang объявлен deprecated).[19][15]
Backports отстают от upstream на две минорные версии.[13]
Свой Lua-layout — это твой код, и его придётся поддерживать. Переезд с niri — это перевод KDL в Lua
и переписывание всех скриптов на `niri msg`.

### 3.3 KDE Plasma 6.3 + Karousel / Krohnkite

**Что даёт Debian 13.** Plasma 6.3.6 есть в trixie официально, в backports её нет (6.7.4 только в forky/sid).[25]
Отсюда два ограничения. Разные встроенные tiles на каждом рабочем столе появились только в Plasma 6.4.[24]
Polonium требует Plasma ≥ 6.4.[22]
На 6.3 реально работают **Karousel** и **Krohnkite**.

**Karousel** — скроллинг-тайлинг «как niri, PaperWM» внутри KWin: окна центрируются, при нехватке
ширины лента прокручивается, `Meta+X` делает колонку стопкой.[21]
С v0.15 можно выбрать, какие рабочие столы тайлить.[50]
Ограничения из README: не поддерживает несколько мониторов, окна «на всех столах» и окна
в нескольких Activities.[21]
Ставится распаковкой в `~/.local/share/kwin/scripts/`, минимальная Plasma 6.0.[21]

**Krohnkite** (живой форк переехал на Codeberg) — тайлинг в духе dwm с layouts tile, monocle, spread,
stair и др.; layout по умолчанию задаётся строкой `Output:ActivityId:VirtualDesktopName:layout`.
Это и есть layout на каждый рабочий стол или Activity.[23]

**Topics.** Правила окон KWin (стол, Activity, размер, позиция, float) и Activities
(отдельный набор столов под задачу) — ближайший штатный аналог TopicSpace. Автозапуска на пустом
столе нет; для него нужен отдельный KWin-скрипт (это моя оценка, в документации не проверено).

**Сеть/VPN.** plasma-nm в trixie 6.3.4 — самый зрелый GUI NetworkManager из всех вариантов (оценка моя, версия по madison).[66]

**Честные минусы.** Тайлинг здесь — JS-скрипт поверх KWin, а не модель композитора: глитчи на краях
(диалоги, полноэкранные окна) регулярно лечат в issues. Karousel работает только на одном мониторе.
Конфиги — шумные INI, которые пишет GUI. Plasma — большой стек; получится не «моя оболочка», а KDE.
Строгий вид, похожий на macOS, достижим темами, но это отдельная работа.

## 4. Картинки (`~/yt-notes/research/shells2026/img/de/`)

| Файл | Что на картинке | Источник |
|---|---|---|
| `de-cosmic-1.jpg` | COSMIC: тайлинг на воркспейсе (Store + Text Editor + Calculator + Weather), панель сверху | system76.com/cosmic, кроп из `cosmic-screensr20.png` |
| `de-cosmic-2.jpg` | COSMIC 1.12: Settings → Appearance, Constellations, панель сверху + док | релиз epoch-1.12.0 на GitHub[2] |
| `de-hyprland-1.jpg` | Hyprland, dwindle: htop + fastfetch слева стопкой, браузер справа, Waybar сверху | Wikimedia Commons «Hyprland screen.png», CC BY 4.0[46] |
| `de-plasma-karousel-1.jpg` | Plasma + Karousel: колонка Dolphin/Konsole + Kate, лента колонок, панель снизу | кадр 14 с из demo.mp4 в README Karousel[21] |
| `de-plasma-krohnkite-1.jpg` | Plasma + Krohnkite: binary-tree тайлинг пяти Konsole | demo.gif в README Krohnkite[23] |
| `de-plasma-kwin-tiles-1.jpg` | встроенные tiles KWin в Plasma 6.4 (в trixie нет) | анонс Plasma 6.4[24] |
| `de-mango-1.jpg` | mango: master-stack из трёх терминалов, бар сверху | кадр 3 с из видео в README mango[30] |
| `de-mango-2.jpg` | mango: тайлинг с файловым менеджером | кадр 25 с из того же видео[30] |
| `de-miracle-1.jpg` | Miracle WM: браузер + два терминала (i3-раскладка), бар сверху | `resources/screenshot1.png` из репозитория[26] |
| `de-pinnacle-1.jpg` | Pinnacle: редактор, игра, плеер, браузер (тайлинг + float) | картинка из README Pinnacle[33] |
| `de-swayfx-1.jpg` | swayfx: blur, скругления, тени (старая витрина 2023, аниме-обои) | `assets/swayfx_screenshot.jpg`[37] |
| `de-jay-1.jpg` | Jay: ультраширокий экран, i3-раскладка (IDE + игра + терминал) | `static/screenshot.png`[36] |

Все картинки проверены визуально и переведены в JPG ≤ 1600 px (ffmpeg). Hyprland без чужих
dotfiles на официальных ресурсах не нашёлся: в README Hyprland только конкурсные rice'ы. Поэтому
взят снимок с Commons с обычным Waybar.

## Sources

[1] https://system76.com/blog/post/pop_os-26-04-lts-has-landed
[2] https://github.com/pop-os/cosmic-epoch/releases/tag/epoch-1.12.0
[3] https://lwn.net/Articles/1050268
[4] https://support.system76.com/support/pop-basics
[5] https://computingforgeeks.com/customize-cosmic-desktop
[6] https://github.com/pop-os/cosmic-epoch/issues/847
[7] https://github.com/pop-os/cosmic-comp/issues/2802
[8] https://github.com/pop-os/cosmic-epoch/issues/513
[9] https://github.com/pop-os/cosmic-applets/issues/1507
[10] https://codeberg.org/justaguylinux/cosmic-trixie
[11] https://github.com/lcheylus/cosmic-debian
[12] https://qa.debian.org/madison.php?package=cosmic-session&s=trixie,trixie-backports,sid&text=on
[13] https://qa.debian.org/madison.php?package=hyprland&s=trixie,trixie-backports,forky,sid&text=on
[14] https://wiki.hypr.land/configuring/core/rules/workspace-rules
[15] https://wiki.hypr.land/configuring/layouts/scrolling-layout
[16] https://wiki.hypr.land/configuring/layouts/custom-layouts
[17] https://wiki.hypr.land/configuring/core/rules/window-rules
[18] https://github.com/hyprwm/Hyprland/blob/main/hyprtester/src/tests/main/workspaces.cpp
[19] https://github.com/hyprwm/Hyprland/releases/tag/v0.55.0
[20] https://github.com/hyprwm/Hyprland/releases/tag/v0.57.2
[21] https://github.com/peterfajdiga/karousel
[22] https://github.com/zeroxoneafour/polonium
[23] https://codeberg.org/anametologin/Krohnkite
[24] https://kde.org/announcements/plasma/6/6.4.0
[25] https://qa.debian.org/madison.php?package=plasma-workspace&s=trixie,trixie-backports,forky,sid&text=on
[26] https://github.com/miracle-wm-org/miracle-wm
[27] https://wiki.miracle-wm.org/develop/configuration/workspaces
[28] https://wiki.miracle-wm.org/develop/getting_started/installation
[29] https://wiki.miracle-wm.org/develop/configuration/plugins
[30] https://github.com/mangowm/mango
[31] https://github.com/mangowm/mango/blob/main/docs/window-management/rules.md
[32] https://github.com/mangowm/mango/blob/main/docs/installation.md
[33] https://github.com/pinnacle-comp/pinnacle
[34] https://pinnacle-comp.github.io/pinnacle/configuration/layout
[35] https://pinnacle-comp.github.io/pinnacle/configuration/tags
[36] https://github.com/mahkoh/jay
[37] https://github.com/wlrfx/swayfx
[38] https://codeberg.org/river/river
[39] https://niri-wm.github.io/niri/Configuration%3A-Named-Workspaces.html
[41] https://github.com/paperwm/PaperWM
[42] https://github.com/omacom/omarchy
[43] https://github.com/zirconium-dev/zirconium
[44] https://github.com/JaKooLit/Debian-Hyprland
[45] https://github.com/Jas-SinghFSU/HyprPanel
[46] https://commons.wikimedia.org/wiki/File:Hyprland_screen.png
[47] https://qa.debian.org/madison.php?package=sway&s=trixie,forky,sid&text=on
[48] https://wiki.hypr.land/getting-started/installation
[49] https://github.com/pop-os/cosmic-settings/tree/master/i18n
[50] https://github.com/peterfajdiga/karousel/releases/tag/v0.15
[51] https://github.com/Drakulix/cosmic-ext-extra-sessions
[52] https://github.com/duxlabs-dev/dux-shell
[53] https://qa.debian.org/madison.php?package=quickshell&text=on
[54] https://qa.debian.org/madison.php?package=labwc&text=on
[55] https://qa.debian.org/madison.php?package=wayfire&text=on
[56] https://qa.debian.org/madison.php?package=hyprlock&s=trixie-backports,sid&text=on
[57] https://qa.debian.org/madison.php?package=libwlroots-0.19-dev&text=on
[58] https://qa.debian.org/madison.php?package=gnome-shell-extension-paperwm&text=on
[59] https://github.com/HyDE-Project/HyDE
[60] https://github.com/mylinuxforwork/dotfiles
[61] https://github.com/caelestia-dots/shell
[62] https://github.com/end-4/dots-hyprland
[63] https://github.com/ublue-os/bluefin
[64] https://github.com/ublue-os/aurora
[65] https://github.com/Exodia-OS/exodia-bspwm
[66] https://qa.debian.org/madison.php?package=plasma-nm&s=trixie,forky,sid&text=on

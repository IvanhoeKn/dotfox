# Профили мониторов и GUI-раскладка для niri: kanshi, shikane, wdisplays, nwg-displays и другие

Исследование от 2026-12-06. Исходные условия: Debian 13 trixie, niri (из OBS, 26.04 или новее), оболочка Noctalia v5. Встроенный экран eDP 2560x1600@240 подключён к Intel, внешний Xiaomi XMI27B1 2560x1440@144 к NVIDIA.
Нужно:
- три профиля: только внешний, внешний+ноутбук, только ноутбук;
- автопереключение при подключении монитора и закрытии крышки;
- ручное переключение с клавиши или из лаунчера;
- GUI, где мониторы перетаскивают мышью, а результат сохраняется в текстовый конфиг под git.

Метаданные (звёзды, релизы, коммиты) собраны через GitHub/GitLab/Codeberg API, Atom-ленты и страницы репозиториев. Версии в Debian проверены через `qa.debian.org/madison.php` и `packages.debian.org`. Поведение niri сверено с исходниками `niri-wm/niri@main`, ссылки на файлы ниже.

---

## 0. TL;DR

1. **На niri любой внешний инструмент, кроме прямой правки `config.kdl`, меняет выходы только временно.** Это касается kanshi, shikane, wdisplays и wlr-randr, которые работают через wlr-output-management, а также всех утилит поверх `niri msg output`. Изменения живут до перезапуска niri или до изменения `output`-блоков в `config.kdl`. Значит, нужен демон, который применяет профиль заново при каждом старте и подключении монитора. Сохранять раскладку в `config.kdl` умеют только nwg-displays, niri_display_manager и DMS, но у них по одной раскладке на набор мониторов и нет полноценных профилей.
2. **Самый «правильный» и простой демон — kanshi. Его рекомендует FAQ niri, конфиг текстовый (scfg), есть `exec` и `kanshictl switch`.** Ловушка: в trixie лежит kanshi **1.5.1 без `kanshictl`**: Debian вырезал его из-за отсутствия varlink, см. README.Debian. Без `kanshictl` нет ручного `switch`. Кроме того, 1.5.1 не понимает output-блоки `{}`, defaults и aliases (появились в 1.6/1.7), wildcards, `status`, `...output` и `mode preferred` (1.8/1.9). kanshi 1.9.0 с `kanshictl` есть только в sid/forky и зависит от `libscfg2` и `libvali1`, которых тоже нет в trixie.
3. **Альтернатива — shikane 1.1.1 (Rust, MIT, `cargo install shikane` или mise `cargo:shikane`).** Конфиг в TOML. Есть `shikanectl switch <profile>`, `shikanectl export <name>` (снимок текущей раскладки в TOML) и `exec` с `$SHIKANE_PROFILE_NAME`. Мониторы сопоставляются по vendor/model/serial/name/description: точно, подстрокой или regex. Рабочая цепочка: перетащить мониторы в wdisplays, выполнить `shikanectl export docked >> config.toml`, закоммитить. В Debian shikane нет ни в одной ветке.
4. **GUI, которые сами пишут профиль демона:** wdisplays 1.3.0 пишет в kanshi (в Debian 1.3.0 есть только в sid), kanshi-gtk4 тоже пишет в kanshi (официальный .deb, собранный под Debian 13). Но оба генерируют синтаксис kanshi ≥1.6 и рассчитывают на `kanshictl`, то есть со штатным kanshi 1.5.1 из trixie нормально не работают.
5. **Под niri и Noctalia появились собственные утилиты, все молодые, на 0–27 звёзд:**
   - noxdisplays: плагин Noctalia, свои профили, применяет через niri IPC;
   - mic92/display-config: плагин Noctalia, сохраняет профили для kanshi;
   - niri-monitors: Rust, TOML, демон плюс GUI на egui;
   - niri_display_manager: PySide6, .deb, пишет KDL плюс JSON-профили.

   Как ориентиры подходят, как опора для «без костылей» пока нет.
6. **Крышку ноутбука niri обрабатывает сам.** При закрытой крышке и подключённом внешнем мониторе встроенная панель выключается без профилей. Отключить это можно опцией `debug { keep-laptop-panel-on-when-lid-is-closed }`. Поэтому «только внешний» = закрыть крышку, а для того же режима при открытой крышке нужен ручной `switch`.

---

## 1. Как niri обращается с внешними настройками выходов (по исходникам)

| Факт | Источник |
|---|---|
| niri поддерживает `zwlr_output_manager_v1` (v4) с версии 0.1.8 | discussion #582, `src/protocols/output_management.rs` |
| `Apply` от клиента wlr-output-management **заменяет весь** in-memory `config.outputs` записями только для текущих голов (`state.apply_output_config(new_config…)` → `self.niri.config.borrow_mut().outputs = config; reload_output_config()`). Записи для подключённых выходов клонируются из текущего конфига, поэтому niri-специфичные `layout{}`, `hot-corners`, `backdrop-color` и т.п. сохраняются. **Блоки для мониторов, которые сейчас отключены, из памяти пропадают** до следующей загрузки конфига с изменёнными outputs. По этой же причине в #676 после переподключения теряется scale из `config.kdl` | `src/handlers/mod.rs`, `output_management.rs` |
| `Test` в niri всегда отвечает succeeded (в коде `// FIXME: actually test the configuration with TTY`), и `Apply` тоже отвечает succeeded без проверки. Механизмы вида «проверить, иначе откатить» (варианты shikane, tester в kanshi-gtk4) на niri ничего не ловят. Единственная проверка: нельзя выключить все выходы (`any_enabled`) | `output_management.rs` |
| `niri msg output <name> on/off/mode/scale/transform/position/vrr` тоже временный, но меняет только запись одного выхода по имени. Остальные записи остаются, поэтому класс багов #676 его не касается | `src/niri.rs::apply_transient_output_config` |
| **Перезагрузка конфига:** если секция `output` в `config.kdl` не менялась, временные изменения **сохраняются** («Output config did not change from the last disk load, so we need to preserve the transient changes»). Если менялась, временные изменения сбрасываются и применяется `config.kdl`. Правка binds или layout профиль не сбивает, правка `output` сбивает. В README nirimon сказано, что сбивает любая перезагрузка, но в коде не так | `src/niri.rs` (reload_config) |
| kanshi после такого сброса **сам не переприменит** профиль. Он вызывает `match_and_apply` на каждое `done`, но пропускает применение, если подходящий профиль уже `current_profile`. Лечится через `kanshictl reload`/`switch` или перезапуск. Тот же эффект для noxdisplays описан у них как known limitation и лечится командой `reapply` | `kanshi/main.c`, README noxdisplays |
| В `niri msg event-stream` **нет события об изменении выходов**: есть Workspaces/Windows/Keyboard/Overview/`ConfigLoaded`/Casts. Демоны на niri IPC вынуждены опрашивать (niri-monitors делает это раз в 1.5 с) или слушать wlr-output-management. На `ConfigLoaded` можно навесить повторное применение профиля | `niri-ipc/src/lib.rs` |
| Крышка: `should_disable_laptop_panels()` выключает eDP/LVDS/DSI при закрытой крышке, если подключён хоть один внешний выход. Это отдельный override, он перекрывает и конфиг, и `enable` от kanshi. Также есть `switch-events { lid-close {spawn…}; lid-open {…} }` для своих хуков. В вики: «niri will already automatically turn the internal laptop monitor on and off in accordance with the laptop lid» | `src/backend/tty.rs`, wiki Switch-Events |
| Блоки в `config.kdl`, сопоставленные по имени разъёма, побеждают блоки по make/model/serial без всякого предупреждения (#4511, закрыт 2026-09). Не смешивай `output "DP-1"` и `output "Xiaomi … serial"` для одного монитора | issue #4511 |
| Открыто: #676 «Race with kanshi loses output configuration when connected outputs change» (2024-09, последний комментарий 2026-02: «niri still doesn't have built-in output profile management, so many of us rely on kanshi»), #3509 «niri does not detect monitor change when waking from sleep», PR #2926 `niri msg output <name> toggle` (открыт с 2025-11) | GitHub issues |
| Гибридная графика: #4613 (закрыт) «NVIDIA-wired USB-C output intermittently has no signal until toggled off/on», #4374 (закрыт) про eDP на iGPU при рендере на dGPU. В PR DMS #3377 отмечено, что DisplayPort-монитор в standby для niri выглядит как отключение. Hotplug-демон на такое срабатывает, поэтому нужен debounce | issues, duxlabs PR #3377 |
| FAQ niri официально советует kanshi: `spawn-at-startup "/usr/bin/kanshi"` и пример с профилями. Ответ мейнтейнера в discussion #2522: «Kanshi is a recommended one» | docs/wiki/FAQ.md, discussion #2522 |

**Вывод для архитектуры:** выбери **один** «applier» и держи **все** геометрические параметры (mode, scale, position, on/off) в его конфиге. В `config.kdl` оставь только niri-специфичное, а лучше вообще не держи `output`-блоки для внешних мониторов. Всё, что меняет `config.kdl` (nwg-displays, niri_display_manager, DMS outputs.kdl), с демоном не смешивай.

---

## 2. Сводная таблица

Легенда матчинга: **conn** = имя разъёма (DP-1), **EDID** = make/model/serial (description).

### 2a. Демоны профилей (автопереключение)

| Инструмент | Репо / лицензия | Последний релиз | Посл. коммит | ★ | Debian 13 (trixie / bpo / sid) | Механизм на niri | Конфиг (в git?) | Матчинг | Ручное переключение | exec на профиль | Минусы на niri |
|---|---|---|---|---|---|---|---|---|---|---|---|
| **kanshi** | gitlab.freedesktop.org/emersion/kanshi (раньше sr.ht, GitHub-зеркало заархивировано), MIT | **1.9.0** (2026-01-23) | 2026-01-23 (последняя активность в репо 2026-10-31) | 12 (fd.o), 718 у архивного GH-зеркала | **1.5.1** без `kanshictl` / — / **1.9.0** с `kanshictl` | wlr-output-management | `~/.config/kanshi/config` (scfg), `include` с glob, удобно для git | conn, EDID (с ≥1.8 glob-wildcards), aliases `$name` (≥1.7), `*` и `...output` (1.9) | `kanshictl switch <p>` (≥1.4, в trixie **нет**). В 1.5.1 только SIGHUP = reload | `exec <cmd>` после успешного применения | #676 race. Не переприменяет после reload niri. 1.5.1 в trixie урезан |
| **shikane** | gitlab.com/w0lff/shikane (GH-зеркало hw0lff/shikane), MIT | **1.1.1** (2026-06-10) | 2026-06-10 | 49 (GitLab) + 154 (GH-зеркало) | — / — / — (только crates.io, `cargo install shikane`) | wlr-output-management (≥v3) | `~/.config/shikane/config.toml` (TOML), удобно для git | `search` по атрибутам `d,n,m,v,s` (description/name/model/vendor/serial), `=` точно, `%` подстрока, `/` regex, до 5 условий на выход. Профиль подходит, только если каждый подключённый дисплей сопоставлен и ни один output не остался без пары; варианты ранжируются по точности | `shikanectl switch <name>` (временно, до следующего изменения набора), `shikanectl reload [file]` | `exec = [...]` на профиль (`$SHIKANE_PROFILE_NAME`) и на output (`$SHIKANE_OUTPUT_NAME`) | Ранжирование вариантов и retry на niri бесполезны: Test всегда ok. Подтверждение работы с niri только из сообщества (Reddit r/niri: «wdisplays… then save the config with shikane», niri #1197). Не в Debian |
| **way-displays** | github.com/alex-courtis/way-displays, MIT | **2.0.2** (2026-11-26) | 2026-11-26 | 381 | — / — / — | wlr-output-management v4+ | `cfg.yaml` (schema v2), можно в git. `way-displays -w` сохраняет CLI-изменения в файл | имя/description, regex `!^DP-1` | Профилей нет: автоматическая раскладка (`ARRANGE`/`ALIGN`/`ORDER`, `AUTO_SCALE`) и условия `DISABLED: IF: PLUGGED/UNPLUGGED/LID` | `CALLBACK_CMD` (на большинство событий, может срабатывать по нескольку раз) | Официально «blessed» только sway/river. Про niri нигде не заявлено, совместимость не подтверждена. Крышку читает сам через libinput (нужна группа `input`) и тем самым дублирует логику niri |
| **niri-monitors** (`niri-monitorsd` + GUI) | github.com/svart/niri-monitors, MIT | v0.4.0 (2026-10-15) | 2026-11-23 | 0 | — | niri JSON IPC (`niri msg output` по одному выходу) | `~/.config/niri-monitors/config.toml`, хорошо для git: `version=1`, `[[profiles]]`, `priority`, `condition all/any/none_connected` | `connector` / `description` / `make` / `model` / `serial`, все точные, AND | control socket: ручной профиль «wins while it matches» | нет | Опрос niri каждые 1.5 с (событий нет). Один автор, 0★. Делается make install в ~/.local |
| **niri_display_manager** `--daemon` | github.com/rickycbanks/niri_display_manager, MIT | v0.9.5 (2026-09-11) | 2026-09-11 | 16 | — (свой .deb в релизах) | niri IPC-сокет + **пишет `output`-блоки в KDL** | KDL с учётом include-цепочки (иначе создаёт `~/.config/niri/outputs.kdl`) + профили JSON в `~/.config/niri/ndm-profiles/` | (не документировано, нужно смотреть `profile_manager.py`) | GUI / profiles | нет | Переписывает твой KDL (риск для конфига в git). Python + PySide6 |
| **noxdisplays** (плагин Noctalia) | github.com/r1sq/noxdisplays (в README raff4el/noxdisplays), MIT | нет релизов | 2026-09-07 | 0 | — | `niri msg` по одному выходу, неатомарно | `profiles.json` в `~/.local/state/noctalia/plugins/data/` (state, а **не** config, в git не просится) | EDID `make\|model\|serial`, без серийника `make\|model\|@connector` | `noctalia msg plugin raff4el/noxdisplays:service all apply <p>` / `next` / `prev` / `reapply` | нет | Раскладка только в один ряд. Применяется только после старта Noctalia. 10 коммитов, 0★ |
| **nirimon** (TUI, форк hyprmon) | codeberg.org/stepbrobd/nirimon, Apache-2.0 (от hyprmon) | версия 2026.512.0 по скриншоту | 2026-11-12 | 0 | — (Go/Nix) | `niri msg output` | JSON-профили `~/.config/nirimon/profiles/` | (как в hyprmon) | `nirimon -profile <p>` с бинда | нет | Собственного hotplug-демона нет: README предлагает бинды |

### 2b. GUI и TUI для раскладки

| Инструмент | Репо / лицензия | Релиз / коммит | ★ | Debian 13 | Тулкит | Как применяет на niri | Куда сохраняет | Профили | Оценка для задачи |
|---|---|---|---|---|---|---|---|---|---|
| **wdisplays** | github.com/artizirk/wdisplays (живой форк, бывший cyclopsian), GPL-3.0-or-later | **1.3.0** (2026-09-28) | 291 | **1.1.1** / — / **1.3.0** | GTK3 + epoxy, живое превью экранов | wlr-output-management, временно | 1.3.0: опция «Save to kanshi Config» дописывает или переписывает профиль для текущего набора мониторов в `~/.config/kanshi/config` (или `WDISPLAYS_KANSHI_CONFIG`). Новые профили именует по make/model/serial. Генерирует простой `profile { output <crit> … }` и затем вызывает `kanshictl reload`, если он есть | через kanshi | Лучший «чистый» drag&drop. В trixie старая 1.1.1 без записи в kanshi. 1.3.0 есть в sid, зависимости только GTK3 |
| **nwg-displays** | github.com/nwg-piotr/nwg-displays, MIT | **v0.5.0** (2026-10-20). Поддержка niri с **0.4.0 (2026-04-26)** | 1139 | **0.3.20** (без niri) / — / **0.5.0** (Arch: all, зависимости есть в trixie) | GTK3 + gtk-layer-shell, Python | пишет `~/.config/niri/monitor.kdl` и делает `niri msg action load-config-file`, **постоянно** | `monitor.kdl` (KDL, «Do not edit manually», выходы **по имени разъёма**), сам добавляет `include "monitor.kdl"` в `config.kdl`. Профили (с 0.3.27) хранятся в JSON в `~/.config/nwg-displays/profiles/` | ручные, без автопереключения при hotplug | Хороший GUI для «одной раскладки в config.kdl». С профилями демона конфликтует: reload с изменёнными outputs сбрасывает временное состояние kanshi/shikane. Назначение воркспейсов на niri не поддерживается |
| **kanshi-gtk4** | github.com/grigio/kanshi-gtk4, GPL-3.0 | v0.6.1 (2026-12-03) | 27 | — (**свой .deb, собран в контейнере Debian 13**: GTK 4.18 / libadwaita 1.7) | GTK4/libadwaita, Rust | нативный `zwlr_output_manager_v1` (niri указан как «v4 verified, 26.04+, supported», протестирован на Xiaomi Book Pro 14) | управляемый блок в начале `~/.config/kanshi/config` (`# >>> kanshi-gtk4 managed block`), остальное в файле не трогает. Пишет синтаксис 1.6+ (output-блоки `{}`), в примере README выходы указаны по разъёму | пресеты Laptop only / Extend / Mirror / External only, 10-секундный keep/revert со сторожем | Ближе всего к «три профиля + перетаскивание». С kanshi 1.5.1 из trixie не стыкуется (нет `kanshictl status`, синтаксис 1.6+): приложение работает в «native»-режиме, а сохранённый блок kanshi 1.5.1 не распарсит |
| **niri_display_manager** | см. 2a | v0.9.5 | 16 | .deb в релизах | PySide6/QML | IPC + запись KDL | KDL + JSON-профили | да, плюс hotplug-демон | Есть превью с откатом через 10 с, нормальная работа с include. Но редактирует твой KDL |
| **niri-monitors-gui** | см. 2a | v0.4.0 | 0 | — | egui (Rust) | через демон и niri IPC | `config.toml` (TOML) | да | Архитектура аккуратная (dry-run, отказ от небезопасных планов), но проект очень молодой |
| **noxdisplays** | см. 2a | — | 0 | — | Noctalia (Luau/QML) | `niri msg` | state JSON | да | Нативно для Noctalia, но профили не в git |
| **mic92/display-config** (плагин Noctalia) | github.com/Mic92/noctalia-plugins (Mic92 = автор sops-nix) | asset-релиз 2026-11-11, коммит 2026-11-12 | 7 | — | Noctalia | `niri msg` с keep/revert 12 с | **профили kanshi** в `~/.config/kanshi/noctalia.conf` (подключается через `include`), EDID-матчинг для внешних мониторов. Профили из основного конфига показывает, но не редактирует | `kanshiSwitch`, `kanshiSave` через `noctalia msg plugin mic92/display-config:service all …` | Хорошая связка «Noctalia-панель + kanshi», но нужен `kanshictl`, то есть kanshi ≥1.4, не из trixie. Перетаскивания нет: стрелки left/right/above/below для двух мониторов, для 3+ README отсылает к wdisplays |
| **Niri Displays** (официальный каталог community-плагинов Noctalia) | noctalia-dev/community-plugins, `raycursive/niri-displays` | v0.5.1 (2026-10-25) | — | — | Noctalia | `niri msg output …`, временно | ничего не пишет | нет (только `scale_presets`) | Удобно для быстрых правок с панели, профилей нет |
| **kanshi_gui** | github.com/nurkert/kanshi_gui, GPL-3.0 | v2.4.1 (2026-11-08) | 13 | — (.deb есть) | Flutter | live apply | kanshi config + `exec kanshi-gui-workspaced` | да | Крышка поддерживается только для Sway. По niri ничего не нашёл |
| **KanshiUI** | github.com/farion/kanshiui, GPL-3.0 | v1.3.1 (2026-12-04) | 0 | — | Rust | через kanshi | `~/.config/kanshiui/` + systemd drop-in, который принудительно запускает kanshi со своим конфигом | да | Официально Sway/Hyprland. Перехватывает управление сервисом kanshi, с конфигом в git плохо сочетается |
| **DMS Monitor Configurator** (встроен в DankMaterialShell ≥1.2) | duxlabs-dev/dux-shell | — | — | — | Quickshell | пишет `~/.config/niri/dms/outputs.kdl`, постоянно | KDL | цикл выходов, профилей нет | Ориентир того, как shell-проекты делают это «правильно для niri». Для Noctalia не подходит |
| **DMS-Niri_Display_Settings** (плагин DMS) | github.com/JDKamalakar/DMS-Niri_Display_Settings | v2.1.5 (2026-12-03) | 0 (форк) | — | DMS/QML | niri IPC | — | External only / Extend / Mirror / пользовательские, Auto Select при hotplug | Только для DMS |
| **wlr-randr** | gitlab.freedesktop.org/emersion/wlr-randr, MIT | 0.5.0 (2025-02-12), коммит 2026-01-04 | — | **0.4.1** / — / **0.5.0** | CLI | wlr-output-management | — | — | Разовые команды для скриптов. На niri удобнее `niri msg output` |
| **wlay** | github.com/atx/wlay, MIT | нет релизов, коммит 2022-01-27 | 127 | — | — | — | экспорт в kanshi/sway | — | **Заброшен** |
| display-switch | github.com/haimgel/display-switch, MIT | 1.4.1 (2025-09) | 3505 | — | — | — | — | — | **Не про это**: переключает входы монитора через DDC/CI по USB-событию |

---

## 3. Подробности по ключевым инструментам

### kanshi
- **Формат** (kanshi(5) master): `profile [name] { output <criteria> <directives…> }`. Директивы: `enable|disable`, `mode WxH[@R] | --custom | preferred`, `position x,y`, `scale`, `transform`, `adaptive_sync on|off`, `exec`. Глобальные `output`-defaults и `alias $name` появились в 1.7, `include <glob>` есть давно.
- **Матчинг:** по разъёму или по строке `"Make Model Serial"`; пропущенное поле указывается как `Unknown`. Glob-wildcards для EDID с 1.8. Профиль подходит, только если подключены **ровно** перечисленные выходы (исключения: `*` и `...output`).
- **Hotplug:** реагирует на `done`-события менеджера. Если тот же профиль уже текущий, повторно не применяет (с 1.4: «Keep current profile if it still matches»).
- **Ручное переключение:** `kanshictl switch <profile>` (с 1.4.0), `kanshictl reload`, `kanshictl status` (с 1.8). **Debian trixie 1.5.1 поставляется без `kanshictl`** (README.Debian: «not part of the Debian package, because it depends on the varlink library», bug #1026463). В sid 1.9.0 `kanshictl` есть, потому что IPC переведён на `vali`.
- **Пример для FAQ niri:**
  ```
  profile docked {           # первый матч для набора eDP+Xiaomi = автопрофиль
      output eDP-1 enable mode 2560x1600@240 scale 1.25 position 2560,0
      output "Xiaomi Corporation XMI27B1 <SERIAL>" enable mode 2560x1440@144 position 0,0
      exec notify-send "Monitors" "docked"
  }
  profile docked-ext-only {  # тот же набор, только вручную: kanshictl switch docked-ext-only
      output eDP-1 disable
      output "Xiaomi Corporation XMI27B1 <SERIAL>" enable mode 2560x1440@144 position 0,0
  }
  profile laptop { output eDP-1 enable mode 2560x1600@240 scale 1.25 position 0,0 }
  ```
  Точные строки make/model/serial взять из `niri msg outputs`. Refresh в kanshi задаётся целым или с дробью, сопоставление в kanshi нестрогое. Не проверено, нужно ли писать `143.912`.
- **Получить `kanshictl` на trixie без хаков:** (а) дождаться или попросить kanshi 1.9 в trixie-backports (сейчас его нет); (б) собрать 1.9.0 из исходников через meson. В meson.build kanshi есть fallback на подпроект libscfg, а vali подтягивается как зависимость или подпроект; на машине не проверял. (в) Взять shikane.

### shikane
- Подробная документация: man shikane(1/5), shikanectl(1), https://w0lff.gitlab.io/shikane.
- `[[profile]] name=… exec=[…]` + `[[profile.output]] search=… enable=… mode=… position="x,y" scale=… transform=… adaptive_sync=…`.
- `mode`: `"best"`, `"preferred"`, `"WxH@R"`, `"!WxH@R"` (custom) или таблица.
- `shikanectl export [-d -n -m -s -v] NAME` выдаёт TOML-профиль текущей раскладки; по умолчанию поиск идёт по vendor+model+serial. Это мост GUI → git.
- `shikanectl switch NAME` переключает профиль временно, до следующего изменения набора дисплеев. `shikanectl reload [file]`.
- `timeout` (мс) на события. Для DisplayPort/NVIDIA, где hotplug «дребезжит», можно поставить 200–500.
- Режим oneshot (`shikane -o`). Есть конвертер из kanshi-конфига (snippet 3713247).
- Изменения 1.1.x: создаёт пустой config.toml, если его нет (1.1.0), и читает config.toml без прав на запись (1.1.1). Последнее удобно, если `~/.config/shikane` — симлинк на read-only дерево dotfiles.

### wdisplays
- Перетаскивание с прилипанием (Shift отключает), живое превью содержимого экранов, крупные имена выходов поверх экранов, режим Auto-apply.
- 1.3.0: «Save to kanshi Config», опции CLI `--kanshi/--no-kanshi`, `Ctrl+Return` применяет, отрицательные координаты, исправлены падения при отключении мониторов.
- Пишет через kanshi (код `src/store.c`): ищет профиль, подходящий под текущий набор, и переписывает в нём `output`, иначе дописывает новый `profile { … }`. Затем вызывает `kanshictl reload`, если тот есть в PATH. Без `kanshictl` (trixie) надо послать `pkill -HUP kanshi`.
- На niri работает через wlr-output-management. На Reddit отмечают, что применение из wdisplays «перезаписывает» конфигурацию выходов niri до перезагрузки; это совпадает с поведением `Apply`, описанным в разделе 1.

### nwg-displays
- Поддержка niri с v0.4.0 (PR #124). v0.4.2 убрала округление refresh: niri требует точное значение, `@143.912`. v0.5.0 исправила распознавание существующих include с доп. свойствами (`include optional=true …`).
- На niri читает `niri msg -j outputs`, пишет `monitor.kdl` и вызывает `niri msg action load-config-file`. Если в `config.kdl` нет `include "monitor.kdl"`, **дописывает его в начало `config.kdl`**. В git-конфиге лучше добавить include заранее. Путь меняется через `-m PATH`.
- Ограничения: в выводе KDL разъёмы, а не EDID. Назначение воркспейсов на niri отключено. Профили есть, но ручные (JSON). Подключение монитора не обрабатывает.

### Что делают популярные конфиги niri
- **FAQ niri и мейнтейнеры:** kanshi из `spawn-at-startup`.
- **DMS (DankMaterialShell, теперь Dux):** свой Monitor Configurator, пишет `~/.config/niri/dms/outputs.kdl`, подключённый через `include`. Это постоянная раскладка в KDL без демона.
- **Noctalia:** своих настроек мониторов нет. В README noxdisplays: «Noctalia has no display settings either — it binds wlr-output-management read-only». Есть плагины: raycursive/niri-displays (каталог), mic92/display-config (kanshi), noxdisplays (свои профили).
- **Пользователи на r/niri** обходятся kanshi, связкой wdisplays + shikane или `output "Make Model Serial"` в `config.kdl`, если один и тот же набор мониторов не требует нескольких раскладок.
- В конфигах sodiboo (niri-flake) и YaLTeR выходы задаются статически в конфиге; демона профилей в них не нашёл. Проверял поверхностно по выдаче поиска, полный код не читал.

---

## 4. Команда на каждый профиль (exec) и интеграция

| Инструмент | Хук | Переменные | Пример полезного действия |
|---|---|---|---|
| kanshi | `exec <cmd>` в профиле, асинхронно, порядок не гарантирован | — | `exec niri msg action focus-monitor DP-1`, `exec notify-send …` (Noctalia покажет уведомление), `exec noctalia msg …` |
| shikane | `exec=[…]` на профиль и на output | `SHIKANE_PROFILE_NAME`, `SHIKANE_OUTPUT_NAME` | скрипт, который по имени профиля двигает именованные воркспейсы: `niri msg action move-workspace-to-monitor --reference <ws> <out>` |
| way-displays | `CALLBACK_CMD` | `CALLBACK_MSG`, `CALLBACK_LEVEL` | уведомления |
| niri | `switch-events { lid-close/lid-open { spawn … } }` | — | например `kanshictl switch …` или `shikanectl switch …` на открытие крышки |
| niri | `open-on-output`, `workspace "name" { open-on-output "…" }` | — | статическая привязка воркспейсов к монитору по EDID |

---

## 5. Скриншоты (просмотрены, подписи по факту)

Все JPG ≤1600 px по ширине, лежат в `/home/voidfox/yt-notes/monitors/`.

| Файл | Подпись |
|---|---|
| `wdisplays.jpg` | **wdisplays** (GTK3, тёмная тема): слева холст с масштабом 10%, на нём два прямоугольника с живым превью `eDP-1` и `HDMI-A-1`, стоящие рядом. Справа вкладки eDP-1/HDMI-A-1 с полями Enabled, Description, Physical Size, DPI Scale 1.00, Position 0/180, Size 1600×900, Refresh 60.026 Hz, Transform «Don't Rotate», Flipped |
| `nwg-displays.jpg` | **nwg-displays** (старый скриншот README, «version 0.0.1», sway): три прямоугольника `DP-1` (вертикальный, слева), `eDP-1` и `HDMI-A-1`. Внизу View scale, флажки Active, Position X/Y, Size, Scale, Refresh 120,114, Transform, Scale filter, Modes, DPMS, Adaptive sync, кнопки Workspaces/Close/Apply |
| `kanshi-gtk4.jpg` | **kanshi-gtk4** (libadwaita, тёмная): окно «Displays — Arrange and save the layout». Четыре карточки-пресета Laptop only / Extend / Mirror / External only, превью с перетаскиванием (DP-1 1920×1200·0.75 перекрывает eDP-1 3120×2080·2), строки дисплеев с выбором разрешения и переключателями On, предупреждение «DP-1 and eDP-1 overlap». В статусе «kanshi running · current profile: auto-custom · Applying through kanshi» |
| `kanshi_gui.jpg` | **kanshi_gui** (Flutter): фрагмент холста с тремя тёмными плитками мониторов (Samsung 2560×1440 ×2, InfoVision 1920×1080) с чипами landscape / 0° / 60 Hz. Это не окно целиком |
| `kanshiui.jpg` | **KanshiUI** (Rust, тёмная): точечный холст с одной плиткой eDP-1 (Samsung Display, 1920×1200@120, Scale 2.0, «Spiegelt auf DVI-I-3»). Справа карточки eDP-1 и DVI-I-3 с Resolution/Scale/Rotation/Mirror и тумблерами. Внизу Identify Screens, Rescan, «Compositor: sway», Apply |
| `noctalia-display-config-mic92.jpg` | **mic92/display-config** (панель Noctalia): карточка eDP-1 BOE с тумблером, Mode 2880×1920@120★, Scale 2×, Rotation Normal, Position 0,0. Блок «Kanshi profiles»: активный ✓ mobile, docked-home, поле «New profile name» и кнопка «Save current» |
| `noctalia-niri-displays.jpg` | **Niri Displays** (промо-превью плагина Noctalia из каталога): панель «Configure your display outputs in Niri», карточка Example Display DP-1 (Focused) с Resolution 2560x1440→1.5×, Refresh 144 Hz, слайдер Scale 0.5–3× и подсказкой «Auto scale for 2560x1440: 1.5×» |
| `nirimon.jpg` | **nirimon** (TUI): ASCII-рамки мониторов DELL U2410 [ON] 1920x1200@60Hz 90°, DELL P3425WE [ON] 3440x1440@100Hz и NE135A1M-NY1 [OFF] (eDP-1, точками). Строка статуса «Grid: 32 px, Snap: Edges, Loaded 3 monitors», внизу подсказки клавиш (move/grid/snap/scale/mode/mirror/apply/profiles/revert) |
| `dms-niri-display-settings.jpg` | **DMS-Niri_Display_Settings** (плагин DMS, светлая «стеклянная» тема): «Display Settings, 1 displays detected». Слева Project Modes External Only (Active) / Extended Desktop / Mirror Displays, справа Manual Control (Microstep MAG 274QRFW Active) и Display Profiles: Auto Select ✓, JD's Horizontal, JD's Vertical |

Скриншотов niri-monitors, niri_display_manager и noxdisplays в README нет, поэтому их не скачивал.

---

## 6. Рекомендация под эту задачу

**Вариант A, «без костылей, текст в git». Демон: shikane, GUI: wdisplays.**
- shikane ставится через mise `cargo:shikane@1.1.1` (с версией в `mise.lock`). Системный пакет не нужен, хватает `rustc`/`cargo` из mise.
- `~/.config/shikane/config.toml` лежит в dotfiles. В нём три профиля: `docked` (ext+laptop, авто), `docked-ext-only` (тот же набор, ручной) и `laptop`.
- Внешний монитор задаётся через `search = ["v=Xiaomi…", "m=XMI27B1", "s=<serial>"]`, встроенный через `search = "n=eDP-1"`.
- Ручное переключение: бинд niri `Mod+Shift+P { spawn "shikanectl" "switch" "docked-ext-only"; }`, плюс пункт в лаунчере Noctalia.
- Крышку обрабатывает сам niri: закрыта и есть внешний = только внешний.
- После правки `output`-секции в `config.kdl` выполнить `shikanectl reload` (или навесить его на `ConfigLoaded` из event-stream).
- GUI: wdisplays 1.1.1 из trixie: перетащил, Apply, затем `shikanectl export <name>` и вставка в TOML.
- Плюсы: всё из официальных источников (crates.io и Debian main), конфиг текстовый, матчинг точный, есть `exec`.
- Минус: shikane нет в Debian. Совместимость с niri подтверждают пользователи, но не документация niri.

**Вариант B, «эталон niri FAQ». kanshi ≥1.8 + wdisplays 1.3.0, либо kanshi-gtk4, либо плагин mic92/display-config.**
- Сильная интеграция: GUI сам пишет kanshi-профиль, плагин Noctalia переключает его с панели.
- Требует kanshi с `kanshictl`, а в trixie его нет. Значит, собирать 1.9.0 (meson) или ждать backports.
- wdisplays 1.3.0 и nwg-displays 0.5.0 тоже только в sid. wdisplays бинарный, поэтому sid-пакет на trixie ставить нельзя, нужна сборка. nwg-displays `Arch: all`, его .deb из sid по зависимостям ставится и на trixie, но это смешивание веток.

**Не рекомендую** смешивать демон профилей с nwg-displays, niri_display_manager или DMS outputs.kdl, то есть с инструментами, пишущими `config.kdl`. Их reload сбрасывает временное состояние демона (раздел 1). Если профили не нужны, а нужна одна раскладка на монитор, хватит `output "Xiaomi Corporation XMI27B1 <serial>" { … }` в `config.kdl` и встроенной обработки крышки в niri. Для режима «только внешний при открытой крышке» тогда достаточно бинда `niri msg output eDP-1 off` / `on`.

## 7. Что осталось непроверенным
- Реальная работа shikane 1.1.1 и kanshi 1.9 на niri 26.04 с гибридной Intel+NVIDIA (имена разъёмов на dGPU, дребезг DP при hotplug, #4613). Проверить на железе.
- Собирается ли kanshi 1.9.0 на trixie через meson-подпроекты (libscfg и vali) без системных пакетов.
- Ставится ли sid-пакет nwg-displays 0.5.0 на trixie: зависимости без версий, но не устанавливал.
- Как shikane разрешает равные по точности варианты двух профилей с одинаковым набором мониторов (`docked` и `docked-ext-only`): в документации не нашёл. В kanshi при одинаковом наборе побеждает первый подходящий профиль в файле.
- Дробный refresh (`143.912`) в профилях kanshi и shikane против строгого сравнения в niri: shikane ищет режим сам, kanshi сопоставляет приблизительно. Проверить на мониторе Xiaomi.

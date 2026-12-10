# Уведомления и «Фокус» — план реализации

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** политика уведомлений в модуле `notify/` (правила Noctalia + `dotfox-notify`), «Фокус» = DND Noctalia, звук только у критичного и таймера; затем вид истории и всплывашек «как macOS» патчами Noctalia.

**Architecture:** Noctalia — служба уведомлений; `config/conf.d/notify/notify.toml` (секция `[notification]` + `[audio]`) симлинком в `~/.config/noctalia/`. Свои отправители — через `dotfox-notify` (Python stdlib → `notify-send -c x-dotfox.<кат>`). Вид — патчи в `config/conf.d/noctalia/patches/notifications-*.patch` на общей сборке задачи 6.

**Tech Stack:** Python 3.13 stdlib (`tomllib`, `unittest`), `notify-send` (libnotify-bin 0.8.6), Noctalia 5.7.0 (C++, meson, Debian-пакет `5.7.0-1+deb13u1`), mise bootstrap.

**Spec:** `docs/specs/2026-12-10-notifications-design.md` (читать целиком; разделы ниже ссылаются на него как «спека §N»).

## Global Constraints

- Ставим только через репо: `scripts/agent/deploy` (на `ren`); на segfault руками только чтение/диагностика.
- Экран ноутбука — только под `~/.local/bin/with-screen`; тему/язык вернуть до выхода; после перезапуска Noctalia — `noctalia msg caffeine-enable`.
- Коммитить только свои пути (`git add <пути>`), публиковать `scripts/agent/publish`.
- Чужие модули (`noctalia/config.toml`, `noctalia/setup.sh`, `docker/`, бар) не трогать без согласия; общий `noctalia/patches/` — только свои файлы `notifications-*.patch`.
- Цвета UI — только роли палитры; `error` — только рамка critical-всплывашки. Строки UI — только в `assets/translations/{en,ru}.json`, в коде — ключи.
- Язык системы не меняем (en). ru проверяем временным `[shell] lang = "ru"` под `with-screen` и возвращаем.
- Каждое изменение Noctalia — опция конфига, по умолчанию прежнее поведение (под PR); PR не открываем.
- Звук: только `timer.done`, `*.critical`, батарея 5%/2%. Пробивают «Фокус»: `vpn.attention`, `vpn.session-expiring.soon`, `timer.done`, `agent.waiting` (+ Hermes одобрение/ввод, Claude разрешение), `*.critical`, батарея.

## Review Focus

- Пустой `body` / заголовок с кавычками и переводами строк в `dotfox-notify` → уходит как есть, не ломает argv (тест в Task 1).
- `notify.toml` не найден (первый прогон, симлинка ещё нет) → `dotfox-notify` пишет понятную ошибку и код 3, не трейсбек (тест в Task 1).
- `--replace` с протухшим id (уведомление закрыто, Noctalia перезапущена) → `notify-send -r` всё равно показывает новое; файл id перезаписывается (тест в Task 1).
- Уведомление без заголовка (пустой summary) попадает в «всё остальное», а не теряется (тест в Task 2: regex `^` совпадает с пустой строкой).
- Hermes на ru и en: оба заголовка ловятся одним правилом (тест в Task 2 по строкам из переводов Hermes).

---

### Task 1: `dotfox-notify`

**Files:**
- Create: `config/conf.d/notify/dotfox-notify` (исполняемый, `#!/usr/bin/python3 -I`)
- Test: `config/conf.d/notify/tests/test_dotfox_notify.py` (загрузка как в `docker/tests/test_netpool.py`, `SourceFileLoader`)

**Interfaces:**
- Produces (CLI): `dotfox-notify <категория> <заголовок> [текст] --app <имя> [--icon <имя>] [--action <id>=<подпись>]… [--replace <ключ>]`; `dotfox-notify doctor`. Коды: 0 ок, 2 неизвестная категория/аргументы, 3 нет `notify.toml`, 1 `doctor` нашёл проблему.
- Produces (Python, для тестов): `load_categories(path: str) -> set[str]` (категории = `match` фильтров, начинающиеся с `x-dotfox.`, без префикса); `urgency_for(category: str) -> str` (`"critical"` если оканчивается на `.critical`, иначе `"normal"`); `build_argv(category, title, body, app, icon, actions, replace_id) -> list[str]`; `main(argv: list[str], env: dict) -> int`.
- Пути: политика `$HOME/.config/noctalia/notify.toml` (переопределение `DOTFOX_NOTIFY_POLICY` — для тестов); id для `--replace` — `$XDG_RUNTIME_DIR/dotfox-notify/<ключ>`; журнал — `$XDG_STATE_HOME/dotfox/notify.log` (по умолчанию `~/.local/state/dotfox/notify.log`), строка `ISO-время\tкатегория\tapp\tзаголовок`, **без текста**.

- [ ] **Step 1: тесты** — `test_unknown_category_exit_2` (stderr содержит имя категории и путь к `notify.toml`); `test_missing_policy_exit_3`; `test_urgency_critical_suffix` (`disk.critical`→critical, `vpn.attention`→normal); `test_argv_basic` (= `["notify-send","-a","VPN","-u","normal","-c","x-dotfox.vpn.attention","-p","Трафик остановлен","текст"]`; `-p` всегда, чтобы знать id); `test_argv_icon_and_actions` (`-i shield`, `-A open=Открыть панель VPN`); `test_argv_replace` (`-r 42` при сохранённом id); `test_title_with_quotes_newlines_passthrough`; `test_empty_body_omitted`; `test_replace_stale_id_overwritten` (подменённый `notify-send` печатает новый id → файл перезаписан); `test_log_has_no_body`; `test_doctor_flags_notification_in_settings` (временный `settings.toml` с `[notification]` → код 1 и путь в выводе). `notify-send` в тестах подменяется через `DOTFOX_NOTIFY_SEND` (путь к фейку, пишущему argv в файл).
- [ ] **Step 2:** `python3 -I -m unittest discover -s config/conf.d/notify/tests -v` → FAIL (нет файла).
- [ ] **Step 3:** реализовать (stdlib: `argparse`, `tomllib`, `subprocess`, `pathlib`). При `--action` вывод `notify-send` (id нажатой) печатать в stdout.
- [ ] **Step 4:** тесты → PASS.
- [ ] **Step 5:** commit `feat(notify): dotfox-notify — категории из правил Noctalia, replace, журнал без текста`.

### Task 2: `notify.toml` и модуль

**Files:**
- Create: `config/conf.d/notify/notify.toml`, `config/conf.d/notify/mise.desktop.toml`
- Test: `config/conf.d/notify/tests/test_policy.py`

**Interfaces:**
- Consumes: категории — как `load_categories` (Task 1).
- Produces: фильтры (имя → категория): `dotfox-vpn-attention`, `dotfox-vpn-session-expiring`, `dotfox-vpn-session-expiring-soon`, `dotfox-network-conflict` (+ `dotfox-network-legacy` с `match = "x-dotfox.network"`, уровень active, до перехода netpool), `dotfox-timer-done`, `dotfox-agent-waiting`, `dotfox-agent-done`, `hermes-waiting`, `hermes-other`, `calendar` (`enabled = false`), `everything-else` (последний, `match_content = "^"`).

Уровни → ключи фильтра (спека §4.2): passive = `show_toast=false, save_history=true, play_sound=false`; active = `show_toast=true, save_history=true, play_sound=false`; time-sensitive = active + `bypass_dnd=true`; critical (общий фильтр не нужен — категорий `*.critical` пока нет). `timer.done` = time-sensitive + `play_sound=true`, `save_history=false`.
Hermes: `match = "hermes"`, `hermes-waiting.match_content = "^(Approval needed|Input needed|Требуется одобрение|Требуется ввод)"` — строки из `~/.hermes/hermes-agent/apps/desktop/src/i18n/{en,ru}.ts` (`approvalTitle`, `inputTitle`; `*TitleNamed` начинаются так же), `hermes-other` — passive.
Прочее в файле: `[notification] keep_dismissed_in_history = true`, `group_by_app = true`, `show_progress_bar = true`, `position = "top_right"`, `width = 360`, `offset_y` — чтобы верх всплывашки совпал с верхом панелей под баром (бар: `margin_edge 6` + `thickness 30` + зазор панели; подобрать по снимку), `[audio] enable_notification_sounds = true`.
`mise.desktop.toml`: `[dotfiles] "~/.config/noctalia/notify.toml" = "notify.toml"`; `[bootstrap.files."/usr/local/bin/dotfox-notify"]` `source = "dotfox-notify"`, root, `0755`; пакеты `apt:libnotify-bin`, `apt:python3`; `[bootstrap.hooks.post-packages]` `run = 'dotfox-notify doctor || true'` (только предупреждение).

- [ ] **Step 1: тесты** — `test_toml_parses`; `test_filter_order_matches_filters` (множества равны, без повторов); `test_dotfox_filters_match_name` (`dotfox-a-b` ↔ `x-dotfox.a.b`; legacy — исключение); `test_everything_else_last_silent` (последний в `filter_order`, `play_sound=false`, `show_toast=true`, regex `^` совпадает с `""`); `test_bypass_set` (ровно: vpn-attention, vpn-session-expiring-soon, timer-done, agent-waiting, hermes-waiting); `test_sound_set` (ровно: timer-done); `test_hermes_regex_matches_both_languages` (4 заголовка + «Approval needed — dotfiles» совпадают, «Response ready»/«Ответ готов» — нет); `test_no_notification_section_in_noctalia_config` (`config/conf.d/noctalia/config.toml` без `[notification]`); `test_dotfox_notify_knows_all` (`load_categories(notify.toml)` ⊇ категорий из спеки §4.2).
- [ ] **Step 2:** тесты → FAIL. **Step 3:** написать файлы. **Step 4:** тесты → PASS.
- [ ] **Step 5: проверка схемой на segfault** (без установки): `scp` `notify.toml` и `noctalia/config.toml` в `/tmp/vt/`, `ssh segfault 'NOCTALIA_CONFIG_HOME=/tmp/vt noctalia config validate'` → без ошибок.
- [ ] **Step 6:** commit `feat(notify): правила уведомлений Noctalia — уровни, «Фокус», звук только у таймера`.

### Task 3: установка и приёмка политики вживую

**Files:** Modify: `config/conf.d/notify/notify.toml` (фильтры Claude), `docs/backlog.md` (только строки 41, 69, 80–82), `docs/plan.md` (строка «Уведомления» в сводке + раздел).

- [ ] **Step 1:** `scripts/agent/publish && scripts/agent/deploy`; на segfault: `readlink ~/.config/noctalia/notify.toml`, `dotfox-notify doctor; echo $?`, `noctalia msg notification-dnd-status`.
- [ ] **Step 2: факты Ghostty/Claude.** Под `with-screen`: открыть временный Ghostty (`--class=notify-probe`), в нём `printf '\e]777;notify;Claude Code;Claude needs your permission to use Bash\a'`, параллельно `dbus-monitor --session "interface='org.freedesktop.Notifications',member='Notify'"` → записать app-name и `desktop-entry`; закрыть своё окно по `--id`. Точные тексты уведомлений Claude — из `code.claude.com/docs/en/hooks` (`permission_prompt`, `idle_prompt`). Добавить `claude-waiting` (Ghostty + regex разрешения; `bypass_dnd`) и `claude-other` (passive) перед `everything-else`; дополнить тесты Task 2 (`test_bypass_set` += claude-waiting); commit, deploy.
- [ ] **Step 3: приёмка (спека §5.3)** под `with-screen`, `grim` каждого шага: «Фокус» выкл — `notify-send -a Telegram "Аня" "тест"` всплывает, звука нет (проверка: `pw-dump`/журнал Noctalia `~/.cache/noctalia/noctalia.log` без события звука); `dotfox-notify timer.done …` — всплывает со звуком. «Фокус» вкл — Telegram-подобное не всплывает; `vpn.attention`, Hermes-заголовок (`notify-send -a Hermes -h string:desktop-entry:hermes "Approval needed" …`), Claude-текст через временный Ghostty, `timer.done` — всплывают. Вернуть DND как был, очистить только свои тестовые (`notification-clear-history`, если история была пуста до теста — проверить снимком панели до начала).
- [ ] **Step 4: Telegram-звук.** Попросить Сёму прислать себе сообщение в Telegram при выключенном «Фокусе» и при включённом; слышен ли звук. Если звенит сам — вопрос Сёме (настройка Telegram или патч `GetCapabilities`), строка в `docs/upstream.md` уже есть.
- [ ] **Step 5:** снимки — в `~/yt-notes/gallery/notify3/`; `docs/plan.md` — решение «Уведомления» (✅, ссылка на спеку); backlog 41 → ✅ политика (вид — п. 80); commit `docs: уведомления — политика установлена и проверена на segfault`.
- [ ] **Step 6: сообщения соседям (Сёме в чат, текстом):** задача 2 — интерфейс «Ритма» (спека §4.7); задача 3 — колокол (`"notifications"` перед `"control-center"`, `hide_when_no_unread = false`); задача 5 — `netpool` → `dotfox-notify network.conflict --app Сеть --icon network-error`, после — убрать `dotfox-network-legacy`.

### Task 4: стенд для патчей Noctalia

**Блокер:** инфраструктура сборки задачи 6 (`config/conf.d/noctalia/setup.sh`, `build.sh`, `patches/`) должна быть в `master`. Если нет — `kanban`/вопрос Сёме, не делать свою.

**Files:** рабочая копия вне репо: `~/.hermes/cache/scratch/noctalia-src/` (git).

- [ ] **Step 1:** взять исходники так же, как `noctalia/build.sh` (тот же `.orig.tar.gz`/`.debian.tar.xz`, sha256 из `setup.sh`), распаковать, `git init`, коммит «upstream 5.7.0», применить `patches/*.patch` задачи 6, коммит «task-6 patches».
- [ ] **Step 2:** проверить, что сборка `build.sh` на segfault проходит с текущим набором; записать время сборки (для оценки итераций).
- [ ] **Step 3:** договорённость о `dotfoxN`: каждый мой патч поднимает `PKG_VERSION` в `noctalia/setup.sh` одной строкой — согласовать с Сёмой/задачей 6 до первого коммита.

### Task 5: P1 + P2 + P7 — шапка истории и строки

**Files (в рабочей копии; в репо — `config/conf.d/noctalia/patches/notifications-01-history-header.patch`):** `src/config/config_types.h` (`NotificationConfig`), `src/config/schema/config_schema_notifications.cpp`, `src/shell/control_center/tabs/notifications_tab.cpp` (вкладки 853-888, шапка 945-955), `assets/translations/en.json`, `ru.json`.

**Interfaces:** ключи `[notification] history_date_filters: bool = true`, `history_header: "full"|"minimal" = "full"`; строки `control-center.notifications.clear-all-short` («Clear All» / «Очистить всё»), `control-center.notifications.dnd-row` («Do Not Disturb» / «Не беспокоить»), `control-center.notifications.dnd-turn-off` («Turn Off» / «Выключить»).

- [ ] **Step 1:** реализовать: `history_date_filters=false` — нет ряда вкладок, всегда «Все»; `minimal` — заголовок (`control-center.tabs.notifications`) + тихая кнопка `clear-all-short` (вариант кнопки без `Destructive`, роль `on_surface` на `surface_container`), без колокола DND и ×; при DND вкл — строка `dnd-row` + кнопка `dnd-turn-off` (вызывает то же, что `notification-dnd-set off`).
- [ ] **Step 2:** `meson test` в контейнере сборки (если в проекте есть тесты схемы — дополнить на новые ключи), сборка `.deb`.
- [ ] **Step 3:** `git format-patch` → `patches/notifications-01-history-header.patch`; `notify.toml` += `history_date_filters = false`, `history_header = "minimal"`; bump `dotfoxN`; deploy; снимки панели (тёмная/светлая, en; ru — временно `[shell] lang`) против `~/yt-notes/gallery/notify2/p-*.jpg`; commit.

### Task 6: P3 + P4 — карточка и стопки (история)

**Files:** `notifications_tab.cpp` (bind/measure карточки и группы), `config_types.h`, схема; патч `notifications-02-history-card.patch`.

**Interfaces:** `[notification] card_style: "default"|"compact" = "default"`.

- [ ] **Step 1:** `compact`: значок 32 (скругление как у карточек), заголовок 13/600, время справа `on_surface_variant` 11.5 (`time.relative.*`), текст до 2 строк; урны нет; × внутри справа на месте времени только при наведении (hover уже приходит в `bindItem`); свёрнутая группа — карточка + 2 подложки (95%/89% ширины, видимые края 6 px); раскрытая — строка «<App> · `control-center.notifications.collapse` · ×(dismiss-group)». Размеры масштабируются `scale`/`ui_scale`.
- [ ] **Step 2–3:** как Task 5 (сборка, патч, `card_style = "compact"` в `notify.toml`, bump, deploy, снимки против `p-*`, `e-*`, `xin-p-*`), commit.

### Task 7: P5 — высота панели истории

**Files:** `src/shell/control_center/control_center_panel.h:100` (520 px) и место расчёта высоты вкладки; патч `notifications-03-history-height.patch`.

**Interfaces:** `[notification] history_max_height: float = 0` (0 = как сейчас, 520; иначе доля высоты экрана).

- [ ] **Step 1:** высота вкладки уведомлений = содержимое, не больше `history_max_height × высота output`; дальше прокрутка. Другие вкладки центра управления не меняются.
- [ ] **Step 2–3:** сборка, `history_max_height = 0.7`, снимки с 3 и с 15 уведомлениями, commit.

### Task 8: P6 — всплывашка

**Files:** `src/shell/notification/notification_toast.cpp` (рисование и `measure` 398-504 — менять оба); патч `notifications-04-toast.patch`.

**Interfaces:** `[notification] toast_style: "default"|"compact" = "default"`.

- [ ] **Step 1:** `compact`: та же карточка, что в Task 6, без времени и без имени приложения; × внутри справа при наведении; кнопки действий — тихие, справа, по содержимому (без `flexGrow`); полоска прогресса сверху как сейчас; critical — рамка роли `error` остаётся.
- [ ] **Step 2–3:** сборка, `toast_style = "compact"`, снимки (обычная, с кнопками Hermes, критичная — показать Сёме красную рамку: «надо посмотреть как будет»), commit.

### Task 9: P8 — батарея

**Files:** `src/system/battery_warning_monitor.cpp:126-155`, путь `addInternal` (передача категории), `assets/translations/{en,ru}.json`; патч `notifications-05-battery.patch`; `notify.toml`.

**Interfaces:** хинт категории `x-noctalia.battery.low` (порог) и `x-noctalia.battery.critical` (5%, 2%); строка `notifications.internal.battery-low-body-system` («{percent}% remaining» / «Осталось {percent}%»), для батареи ноутбука без имени устройства; периферия — как было.

- [ ] **Step 1:** реализовать; в `notify.toml` — фильтры `battery-low` (active, `bypass_dnd`, без звука) и `battery-critical` (`bypass_dnd`, `play_sound`), тесты Task 2: `test_sound_set` += battery-critical, `test_bypass_set` += оба.
- [ ] **Step 2:** проверка без разряда: сборка + `meson test`; затем один живой прогон под `with-screen` — копия `~/.local/state/noctalia/settings.toml`, в него `[battery] warning_threshold` выше текущего заряда (на батарее, не на зарядке), снимок уведомления, файл вернуть из копии. Критичный уровень (5%) так не вызвать — проверить по коду и `meson test`.
- [ ] **Step 3:** снимки обычной и критичной, commit; `docs/upstream.md` статусы, backlog 80 → ✅ (вид), 81 — батарея ✅, остальное ⏳.

### Task 10: опись остальных системных уведомлений (п. 81, вторая часть)

- [ ] **Step 1:** выписать все `notifications.internal.*` (en/ru) и где они шлются → таблица в `~/yt-notes/research/notifications/system-strings.md` с предложенными текстами (humanizer, стиль Apple: короткий заголовок, текст — что случилось и что сделать).
- [ ] **Step 2:** показать Сёме, после его правок — патч `notifications-06-strings.patch` (как Task 5, Step 2–3).

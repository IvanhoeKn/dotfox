# Dux Modular Shell (DMS, бывш. DankMaterialShell): аудит UI/UX и настраиваемости для Сёмы

Дата: 2026-12-21. Только чтение: на хосте ничего не устанавливалось. Источники: документация duxlabs.dev (версия 2.2), блог релизов, исходники `duxlabs-dev/dux-shell` (master `a798854`, 2026-12-21, `quickshell/VERSION` = `v2.3-beta`; где важно, указано, что речь о master, а не о теге 2.2.1), `dux-qml-common`, OBS-индексы пакетов, GitHub API, Reddit/HN.
Сокращения: **DMS** = Dux Modular Shell; **CC** = Control Center; **Н5** = наш Noctalia v5 с патчами.

---

## 0. Коротко

- DMS — **самая богатая по функциям** оболочка для niri из живых: 539 ключей настроек, GUI на всё, свои greeter/календарь/файлы/монитор, 449 плагинов. Активность огромная: **421 коммит за последние 30 дней**, 178 смёрженных PR, 346 контрибьюторов.
- Визуальная ДНК — **Material 3 Expressive** (пилюли, «морфинг» форм, фиолетовый по умолчанию, тональные заливки). Есть смягчающие режимы **«DMS Classic»** (один радиус, без пилюль) и плотность **«Dense»**, но «строгий macOS» из коробки не получается.
- **Конфиг текстовый (JSON), с drop-in `config.d/` и hot reload**, `settings.json` хранит только отличия от дефолтов. Но GUI **пишет обратно** в тот файл, где лежит ключ (в том числе в `config.d`), а matugen по умолчанию **генерирует файлы в каталоги других программ** (GTK, Qt, ghostty, niri `dms/*.kdl`…). Всё отключаемо.
- **Иконки в баре не открывают свои поповеры**: Wi-Fi, звук и Bluetooth — это значки внутри одной кнопки CC, клик открывает весь CC. Отдельные поповеры делаются **плагинами** (QML, `popoutContent`), форк не нужен.
- Уведомления, кнопки питания на экране блокировки и «красное = удалить» **не настраиваются конфигом**. Нужен небольшой QML-патч: его можно подложить **без пересборки** через `DMS_SHELL_DIR`. Альтернатива — PR апстриму.
- Русский перевод неполный: **~75 %** (982 из 4021 строк пустые), поэтому в интерфейсе будет смесь RU/EN.
- Свежий риск: в **2.2.x на niri 26.04** экран блокировки течёт по GPU-памяти до OOM ([#4705](https://github.com/duxlabs-dev/dux-shell/issues/4705), [#4756](https://github.com/duxlabs-dev/dux-shell/issues/4756)). Обходной путь — отключить render control.

---

## 1. Что такое Dux и в каком он состоянии

| Параметр | Значение | Источник |
|---|---|---|
| Что это | Wayland-оболочка (бар, лаунчер, уведомления, блокировка, CC, OSD, буфер обмена, обои, док, polkit, idle/power, night mode) на Qt Quick + Go-бэкенд `dms` | https://duxlabs.dev/docs/dms/overview |
| Архитектура | Go-процесс `dms` поднимает UI-процесс `dms qs`, который грузит `libdux-qt-runtime.so.0` (форк Quickshell в виде библиотеки); общение по Unix-сокету | https://duxlabs.dev/docs/dms/overview , https://duxlabs.dev/docs/qtruntime/ |
| Ребрендинг | DankMaterialShell → Dux Shell в 2.0 (2026-10-20); конфиг переехал `~/.config/DankMaterialShell` → `~/.config/dms` (оставлен симлинк) | https://duxlabs.dev/blog/v2-0-release , https://duxlabs.dev/docs/dms/managing |
| Текущая версия | **v2.2.1** (2026-12-18); v2.2.0 — 2026-12-17; master уже `v2.3-beta` | GitHub releases API; `quickshell/VERSION` |
| Ритм релизов | 1.0 (2025-12-10) → 1.2 (01-13) → 1.4 (02-17) → 1.5 (07-08) → 1.6 (09-03) → 2.0 (10-20) → 2.1 (11-04) → 2.2 (12-17): минорный релиз раз в 1–4 мес. плюс патчи; заявлена цель «4–6 недель» | releases API; https://duxlabs.dev/blog/v2-2-release («What's coming next») |
| Активность | 421 коммит за 30 дней (292 — с 1 декабря); 178 смёрженных PR с 2026-11-20 | GitHub API `commits?since=`, search |
| Звёзды / форки / открытые issues | 9463 / 649 / ~401 issue (+PR = 450) | `GET /repos/duxlabs-dev/dux-shell` |
| Контрибьюторы | 346; ядро — bbedward (3574 коммита), purian23 (1045) | `/contributors` |
| Лицензия | MIT (перелицензирован с GPL-3.0 ради плагинов, `LICENSE_CHANGE_12_11_2025.md`); dux-qt-runtime — LGPL-3.0 | репозиторий; https://duxlabs.dev/docs/qtruntime/ |
| Производительность 2.2 vs 2.1 | старт −68 %, RAM 372→224 MiB, VRAM 398→259 MiB (их замер) | https://duxlabs.dev/blog/v2-2-release |

### Пакеты для Debian 13 (trixie)

- Официально: OBS `home:duxlabs-dev:dms` (стабильный) и `home:duxlabs-dev:dux-repo` (рантайм, niri, matugen и пр.) для **Debian_13**, Testing и Sid ([installation](https://duxlabs.dev/docs/dms/installation)). Проверено по индексу `…/home:/duxlabs-dev:/dms/Debian_13/Packages`: **`dms 2.2.1db1`**.
- Жёсткие зависимости `dms` в Debian_13: `libdux-qt-runtime0`, `accountsservice`, **`cava`, `dux-search`, `matugen`, `qt6ct`**, набор `qml6-module-*`. Suggests: `dux-gop`, `cups-pk-helper` (индекс OBS). Значит, matugen ставится всегда, даже если тематизацию выключить.
- **Quickshell больше не нужен**: DMS 2.2 работает на `libdux-qt-runtime0 0.4.88` из `dux-repo`, нужен Qt ≥ 6.8 ([repo](https://duxlabs.dev/docs/repo/), [qtruntime/installation](https://duxlabs.dev/docs/qtruntime/installation)). В trixie Qt `6.8.2+dfsg-9+deb13u2` (madison). Рантайм использует приватные API Qt и пересобирается под каждое обновление Qt; на stable это редкость ([repo](https://duxlabs.dev/docs/repo/)).
- Наш niri из старого `home:AvengeMedia:danklinux/Debian_13` (сейчас там `niri 26.04+2.1`): репозитории переехали в `home:duxlabs-dev:*`, для перехода есть `dms migrate dux` ([installation](https://duxlabs.dev/docs/dms/installation)). Старый AvengeMedia всё ещё раздаёт `dms 2.2.1db1` (индекс `home:/AvengeMedia:/dms/Debian_13`). В `dux-repo` лежит `niri 26.04+1.2`.
- Greeter: пакет `dux-greeter 2.2.1` (зависит от `greetd`) в тех же каналах ([dms-greeter/installation](https://duxlabs.dev/docs/dms-greeter/installation)).

---

## 2. Модель конфигурации и пригодность для dotfiles

### Где что лежит

| Файл | Путь | Что внутри | Источник |
|---|---|---|---|
| `settings.json` | `~/.config/dms/` | основные настройки (JSON) | https://duxlabs.dev/docs/dms/cli-doctor |
| `config.d/*.json` | `~/.config/dms/config.d/` | drop-in-фрагменты, все `*.json` подгружаются | https://duxlabs.dev/docs/dms/managing |
| `plugin_settings.json` | `~/.config/dms/` | настройки плагинов | cli-doctor |
| `clsettings.json` | `~/.config/dms/` | буфер обмена | cli-doctor |
| `session.json` | `~/.local/state/dms/` | состояние машины (выходы, профиль дисплеев, пины устройств) | cli-doctor; [#2619](https://github.com/duxlabs-dev/dux-shell/issues/2619) |
| `plugins.lock.json` | `~/.config/dms/` | git-URL и коммиты плагинов для `dms plugins restore` | https://duxlabs.dev/docs/dms/plugins-overview |
| `registries.json` | `~/.config/dms/` | доп. реестры плагинов и тем | plugins-overview |
| профили | `~/.config/dms/profiles/` | снимки настроек, экспорт в tar.gz | https://duxlabs.dev/docs/dms/config-profiles |
| политика | `/etc/dms/cli-policy.json`, `/usr/share/dms/cli-policy.json` | админ может зафиксировать настройки блокировки, запретить реестры и пр. | plugins-overview («Administrator Lock Policy») |
| env | `~/.config/environment.d/90-dms.conf` или `environment {}` в niri | `DMS_*`-переключатели | https://duxlabs.dev/docs/dms/advanced-configuration |

### Как ведут себя файлы (по исходникам)

- **Hot reload**: каждый файл настроек открыт через `FileView` с `watchChanges: true`; внешняя правка перечитывается с дебаунсом (`SettingsData.qml` L4368–4384, master).
- **Только отличия от дефолтов**: с исправлением [#2619](https://github.com/duxlabs-dev/dux-shell/issues/2619) («settings: diff-only configs, machine-state split») при сохранении дефолтные значения отбрасываются, если ключ не задан явно в каком-либо файле. Видно в `SettingsStore.js` L325 и L564–566 («settings.json now stores only changed values»).
- **GUI пишет обратно в тот файл, где ключ уже лежит.** `_splitSettingsByFile()` (`SettingsData.qml` L2447–2477): если ключ есть в `config.d/foo.json`, изменение из GUI запишется **в `foo.json`**. Новые ключи попадают в `settings.json`. Отсюда следствие для mise: если `config.d` — симлинк в репозиторий, правки из GUI окажутся в рабочем дереве репо (видно в `git diff`). Если файл read-only, запись падает с PermissionDenied, и Settings показывает баннер **«Settings are read-only. Changes will not persist.»** (`SettingsData.qml` L4438–4443; `SettingsModal.qml` L409–481; строка в `translations/en.json`; так работает NixOS/home-manager). Пишет ли atomic write *через* симлинк или заменяет его обычным файлом — **не проверено**.
- Битый JSON не перезаписывается: «file will not be overwritten», плюс тост (`SettingsData.qml` L4402–4408).
- Миграции между версиями переписывают файл и сохраняют бэкап `settings.v<old>.json` (`SettingsData.qml` L2242). Учесть при обновлениях: репо-файл может получить диф после апгрейда.
- Скриптовая правка: `dms ipc call settings set|get|dump` (plugins-overview, ключ `disable_settings_ipc_set`).

### Пишет ли DMS чужие конфиги сам

| Что | Поведение | Источник |
|---|---|---|
| niri | `dms setup` создаёт `~/.config/niri/dms/{binds,colors,layout,outputs,cursor,windowrules,alttab,input}.kdl`. `dms/binds-next.kdl` **переписывается при каждом старте DMS**. Сам `config.kdl` DMS не трогает: работает только если ты добавишь `include optional=true "dms/…"` | https://duxlabs.dev/docs/dms/compositors , https://duxlabs.dev/docs/dms/cli-setup |
| niri (рантайм) | Ползунок blur пишет `blur {}` в `dms/layout.kdl`; «Hide popups from screen shares» (вкл. по умолчанию) добавляет правило в `dms/layout.kdl`; «Open floating» управляет `dms/windowrules.kdl`. Правила окон проверяются `niri validate` | https://duxlabs.dev/docs/dms/compositor-blur , https://duxlabs.dev/docs/dms/layers , compositors |
| matugen-шаблоны | **По умолчанию все включены** (`runDmsMatugenTemplates`, `matugenTemplateGtk/Niri/Ghostty/Kitty/Firefox/Qt5ct/Qt6ct/Vesktop…` = `true`, `SettingsSpec.js` L1473–1532). При каждой смене темы перегенерируются `~/.config/gtk-3.0/dank-colors.css`, `~/.config/gtk-4.0/dank-colors.css`, `qt5ct/qt6ct colors/matugen.conf` и т. д. Ghostty подхватывает тему только после твоей строки `theme = dankcolors` | https://duxlabs.dev/docs/dms/application-themes |
| GTK/Qt/иконки | Подключение (`gtk.css` import, adw-gtk3 копия в `~/.local/share/themes`, `qt6ct.conf`, `kdeglobals`) — **только по кнопке** «Apply GTK/Qt colors» или при выборе иконок в Settings, с бэкапами `*.dms-backup`; симлинкнутый `gtk.css` не переписывается | application-themes; https://duxlabs.dev/docs/dms/icon-theming |
| Браузеры Chromium | Политика `BrowserThemeColor` через pkexec — **выкл. по умолчанию** | application-themes |
| Полное отключение | `DMS_DISABLE_MATUGEN=1` или выключить каждый шаблон | advanced-configuration |

**Вывод по dotfiles.** Это ближе к Noctalia, чем казалось («GUI → JSON»): текст, drop-ins, hot reload, только отличия. Ловушка та же, что с `settings.toml` у Noctalia: GUI пишет в файлы. Здесь он пишет **прямо в наш фрагмент `config.d`**, а не в отдельный state-слой. Рецепт: `config.d/*.json` из репо делать read-only (или копировать и сверять диф хуком mise), matugen выключить (`DMS_DISABLE_MATUGEN=1`) или оставить только нужные шаблоны, `dms setup` не запускать, include'ы `dms/*.kdl` в niri не добавлять. Плагины воспроизводить через `plugins.lock.json` + `dms plugins restore` — это прямо подходит под mise bootstrap.

### Бар, раскладка, поповеры

- **Несколько баров, свой на каждый монитор**: массив `barConfigs[]` с ключами `position` (0 = верх), `screenPreferences`, `leftWidgets/centerWidgets/rightWidgets`, `spacing`, `innerPadding`, `widgetStyle: "pills"`, `squareCorners`, `noBackground`, `borderEnabled/borderThickness: 1`, `widgetOutlineThickness`, `transparency`, `fontScale`, `iconScale`, `connectedPopouts`, `hoverPopouts`, `autoHide`, `rightClickAction` и т. д. (`SettingsSpec.js` L1898–1990). Раскладки: Standard / Frame / Island / Dot (снимок 11).
- **Порядок и скрытие виджетов**: drag-n-drop, переключатель, X для удаления; секция с автопереполнением (overflow) (снимок 15; https://duxlabs.dev/docs/dms/island).
- **Каталог виджетов бара**: `launcherButton, workspaceSwitcher, focusedWindow, runningApps, appsDock, island, clock, weather, music, clipboard, sysmon, systemTray, privacyIndicator, controlCenterButton, notificationButton, battery, vpn, idleInhibitor, capsLockIndicator, keyboard_layout_name, input_method_name, notepadButton, colorPicker, systemUpdate, powerMenuButton, spacer, separator` (`Common/BarWidgetCatalog.qml`). **Отдельных виджетов Wi-Fi / звука / Bluetooth нет.**
- **Поповеры**: свои поповеры есть у батареи, VPN, часов (dash), уведомлений, трея, меню питания, обновлений (`Modules/DBar/Popouts/`). Wi-Fi, звук, Bluetooth, микрофон, яркость — **значки внутри `controlCenterButton`** (`showNetworkIcon`, `showAudioIcon`…). Левый клик открывает **весь CC**, правый клик по значку звука переключает mute, колесо меняет громкость или яркость (`Modules/DBar/Widgets/ControlCenterButton.qml` L19–32, L98–121). Сразу развёрнутую секцию открывает только IPC: `dms ipc call control-center openWith <section>` (`DMSShellIPC.qml` L251–271).
- **Карточки CC скрываются и переставляются**: список `controlCenterWidgets` (дефолт: user, settings, lock, power, brightnessSlider, volumeSlider, wifi, bluetooth, audioOutput, audioInput, airplaneMode, diskUsage, doNotDisturb, idleInhibitor), режим правки с библиотекой виджетов, сетка `controlCenterColumns/Rows`, страницы с точками вместо прокрутки (`SettingsSpec.js` L698–800; https://duxlabs.dev/blog/v2-2-release; снимок 03). Открытый баг: «Running apps» всегда показывается в CC ([#4584](https://github.com/duxlabs-dev/dux-shell/issues/4584)).

### Тема: своя палитра вместо обоев

- **Фиксированная палитра поддерживается**: `"currentThemeName": "custom", "customThemeFile": "/path/theme.json"` в `settings.json` или `config.d`. JSON с секциями `dark`/`light` (ключи matugen: `primary`, `surface`, `surfaceContainer*`, `outline`, `error`, `warning`, `info`…), **файл реактивный** (правка сразу видна) (https://duxlabs.dev/docs/dms/custom-themes).
- Уровни поверхностей заданы ролями: `hostSurface`=surface (плавающее над рабочим столом) → `cardSurface`=surfaceContainer → `chipSurface`=surfaceContainerHigh → `chipSurfaceNested`=surfaceContainerHighest. Это хорошо ложится на наше правило слоёв. Производные `softPrimaryContainer`, `selectedContainer` с авто-контрастом 4.5:1 (custom-themes).
- В реестре 50 готовых тем (`dux-plugin-registry/themes`: oxocarbon, gruvbox-material, tokyonight, modus, nord…). JetBrains HC/Light нет — пишем свой `theme.json`.
- Ручки: `interfaceStyle` (`expressive`/`classic`), `density` (spacious/comfortable/compact/dense), «Corner style» Material scale / Fixed + «Radius strength», `popupTransparency`, `blurEnabled` (выкл. по умолчанию) + `blurStrength`, Border 1 px вокруг поповеров, Layer outline, тени (`m3ElevationEnabled`, `barElevationEnabled`), шрифты (страница Fonts) (`SettingsSpec.js` L614–660; снимки 12–13; https://duxlabs.dev/blog/v2-1-release; advanced-configuration).
- Blur через `ext-background-effect-v1` на niri, только если включить; работает только при opacity < 100 % (compositor-blur).

---

## 3. Инвентарь функций

| Функция | Есть? | Заметка / источник |
|---|---|---|
| Бар (несколько, на каждый монитор, верх/низ/бок) | есть | `barConfigs[]`, Standard/Frame/Island/Dot — bar, island |
| Control Center | есть | тайлы, правка, страницы, плотность — blog 2.2/2.1 |
| Поповеры на каждую иконку (Wi-Fi/звук/BT) | частично | только батарея, VPN и др.; сеть/звук/BT — через CC; плагины `volumeMixer`, `orbitBluetooth`, `networkIndicator` в реестре |
| Dash (часы → обзор/медиа/погода/обои) | есть | снимок 05; плагины добавляют вкладки и карточки |
| Лаунчер (приложения, файлы через dsearch, emoji, калькулятор, папки, плагины) | есть | overview; blog 2.2 |
| Уведомления: группировка, действия, история, DND с таймером, правила, приватность, скрытие из скриншаринга | есть | `notification*` в `SettingsSpec.js`; layers |
| Уведомления «как macOS» (без времени на тосте, компактные) | частично | `notificationCompactMode` есть; «App · now» и × на тосте зашиты в код (§4) |
| OSD (громкость, яркость, раскладка, Caps, профиль питания, воркспейс…) | есть | `osd*Enabled`; снимок OSD в блоге 2.1 |
| Экран блокировки | есть | собирается из виджетов: часы, дата, пароль, уведомления, статус, питание; редактор на месте; аватар (стиль ring), стиль pill — plugin-development#lock-screen |
| Блокировка как экран входа macOS (3 круглые кнопки с подписью, отсчёт 10 с) | нет | одна кнопка питания → меню + «нажми и держи» (`LockPowerMenu.qml`) |
| Greeter (greetd) | есть | `dux-greeter`, синхронизация вида с блокировкой (`dms-greeter sync`) |
| Буфер обмена с картинками | есть | cli-clipboard |
| Обои: переходы, по мониторам, папки, видео, свои для light/dark | есть | blog 2.2 |
| Виджеты рабочего стола | есть | встроены часы (аналог/цифра/вертикальные/expressive, размер, вес) и системный монитор; погода, помодоро — официальные плагины; плеер — плагины сообщества |
| Док | есть | docs/dms/dock |
| Список процессов / dgop | есть | `dgop`, системный монитор: пауза, приоритет — system-monitor |
| Календарь | есть | `dcal` + интеграция khal/облаков — calendar-integration |
| Погода | есть | виджет, свои провайдеры плагином (≥2.1.1) |
| Медиа (MPRIS, текст песен, визуализатор cava) | есть | blog 2.1 |
| Polkit-агент | есть | отключается `DMS_DISABLE_POLKIT` |
| Idle/power, блокировка перед сном, AC/батарея | есть | `acLockTimeout`, `batteryLockTimeout`, `lockBeforeSuspend` |
| Night light (гамма) | есть | overview |
| Сеть: NM, iwd, networkd, редактор соединений, 802.1X, WireGuard, Tailscale, VPN-импорт | есть | network, vpn |
| Индикатор раскладки | есть | `keyboard_layout_name` (с 2.2) |
| i18n | частично | 23 языка; RU ≈ 75 % (§4) |
| Конфиг-профили (снимки настроек) | есть | config-profiles |
| Скриншоты с аннотациями | есть | blog 2.2 |
| Firewall, fcitx5, принтеры CUPS | есть | blog 2.2 |

---

## 4. Настраиваемость против его критериев

✔ = закрывается конфигом; ~ = частично или с оговорками; ✘ = нужен QML-патч или плагин.

| # | Критерий | Оценка | Как именно / что нужно |
|---|---|---|---|
| 1 | Строгий «как macOS», не Material, не мультяшно | **~ / ✘** | `interfaceStyle: "classic"` (один радиус, без пилюль и морфинга), `density: "dense"`, Corner style Fixed + малый Radius strength, `squareCorners` у бара. Сами контролы остаются M3: тональные залитые плитки CC, слайдеры M3 с «стопом», табы-пилюли, M3-иконки (снимки 03, 04, 12, 13). Полностью уйти от Material можно только патчем общих компонентов (`dux-qml-common`) — это форк |
| 2 | Без blur везде, умеренный под баром/панелями | ✔ | `blurEnabled` по умолчанию `false`; включается для поверхностей DMS + `popupTransparency`, `blurStrength` ([compositor-blur](https://duxlabs.dev/docs/dms/compositor-blur)). Отдельно «только бар» — через `barConfigs[].transparency` (бар) против общего `popupTransparency` (поповеры) |
| 3 | Тонкие линии 1 px | ✔ | `barConfigs[].borderEnabled/borderThickness: 1`, «Border — edge around popups and modals», «Layer outline» (`blurLayerOutlineOpacity`), `widgetOutlineThickness: 1` |
| 4 | Плотно, маленькие зазоры | ✔ / ~ | `density: "dense"` (снимок 04), `barConfigs[].spacing/innerPadding/widgetPadding`, `popupGapsManual`. Зазоры между окнами niri — в нашем `config.kdl` (DMS туда пишет, только если подключить `dms/layout.kdl`). Battery-popout жалуются на «слишком много отступов» ([#4489](https://github.com/duxlabs-dev/dux-shell/issues/4489)) |
| 5 | Бар сверху | ✔ | `barConfigs[].position: 0` (по умолчанию «Top») |
| 6 | Поповеры на каждую иконку (Wi-Fi: тумблер + текущая сеть + список + «Network settings…»; звук) | **✘ (плагин)** | Встроено: один CC. Отдельный поповер = плагин-виджет бара с `popoutContent` ([plugin-development#widget-with-popout](https://duxlabs.dev/docs/dms/plugin-development)) поверх `qs.Services` (NetworkService, AudioService) — **без форка**. В реестре есть `volumeMixer` (виджет бара), `orbitBluetooth` (бар + CC + рабочий стол) — проверить вид |
| 7 | Без прокрутки в поповерах и без карточек-заполнителей | ~ | CC листается **страницами** (точки, свайп, Ctrl+PgUp), карточки убираются из `controlCenterWidgets`. Центр уведомлений и список Wi-Fi прокручиваются. Наши плагины-поповеры подстраивают высоту под содержимое — это наш код |
| 8 | Красные кнопки удаления | **✘** | `Theme.error` используется в 127 QML-файлах (красный X в редакторе виджетов — снимок 15; «−» в правке CC). Можно задать `error` в теме не красным, но тогда пропадёт и красный для настоящих тревог (батарея и т. п.). Правильно — патч |
| 9 | Фиксированная своя палитра (JetBrains HC dark / Light) | ✔ | `currentThemeName: "custom"` + `customThemeFile` с секциями `dark`/`light`, живая перезагрузка. В app-темы через matugen идёт только то, что включено |
| 10 | Каждая строка переводится, RU + EN по локали системы | ~ | Строки через `I18n.tr()` (4015 уникальных в QML); локаль = `Qt.locale()` (из `LANG`), если в Settings → Locale пусто (`Common/I18n.qml` L16). Плагины несут свои `translations/*.json`. Но **RU ≈ 75 %**: в `poexports/ru.json` 982 из 4021 строк пустые (примеры: «Cached», «Sleeping», «Required», «Bounce»), значит смесь RU/EN. Жалоба: [#3916](https://github.com/duxlabs-dev/dux-shell/issues/3916). Дописывается через POEditor апстрима, без кода |
| 11 | Уведомления как macOS (компактно, без времени на тосте, без красной урны) | **~ / ✘** | Есть `notificationCompactMode`, позиция, таймауты, правила, DND. Но тост всегда рисует «AppName · now» и × (`NotificationPopup.qml` L726–745 не передаёт `showTime: false`; `NotificationCard.qml` L25, L248), а центр имеет вкладки Current/History (снимки 07–08). Нужен маленький QML-патч или PR (опция «показывать время во всплывающих») |
| 12 | Блокировка как экран входа macOS: аватар, поле-пилюля | ✔ | Стили поля пароля: pill / expressive / ring (вокруг аватара) / minimal / dots; аватар из accountsservice; раскладка виджетов в редакторе (plugin-development#lock-screen; снимки 09–10) |
| 13 | Круглые Sleep/Restart/Shut Down с подписью под значком + полноэкранный отсчёт 10 с | **✘** | Стоковая кнопка питания = одна кнопка → меню (Reboot, Log Out, Power Off, Suspend, Hibernate, Switch User) с подтверждением удержанием (`dux-qml-common/DCommon/Session/LockPowerMenu.qml` L30–43, L114–144). Ряд кнопок можно сделать плагином desktop-виджета, добавленным на блокировку, но такие виджеты «не открывают окна и поповеры» (plugin-development#lock-screen). Полноэкранный отсчёт поэтому, скорее всего, = патч `Modules/Lock` (**не проверено**, может ли виджет сам растянуться на весь экран) |
| 14 | Виджеты рабочего стола: дата, тонкие часы, погода, плеер, помодоро | ~ | Часы встроены (стили, **вес** шрифта, цвет); дата — стоковый виджет блокировки, на рабочий стол — **не проверено**; погода — `DankDesktopWeather` (офиц.); помодоро — `DankPomodoroTimer` (офиц., бар); плеер — плагины сообщества. Свободное позиционирование, своя геометрия на каждый монитор. Наш «Ритм» и плеер переписываются на QML-плагины |
| 15 | Конфиг текстом в git, shell не переписывает чужие конфиги сам | ~ | JSON + `config.d` + hot reload + только отличия ✔. GUI пишет в `config.d` ~. matugen по умолчанию генерирует файлы в `~/.config/gtk-*/`, `qt*ct/`, `niri/dms/` и т. д., а `binds-next.kdl` пересоздаётся при каждом старте ✘. Лечится `DMS_DISABLE_MATUGEN=1` + отказом от `dms setup` |
| 16 | Без GNOME-компонентов | ~ | Жёстко зависит от `accountsservice` (D-Bus-сервис freedesktop, исторически из экосистемы GNOME, но не часть GNOME Shell) — решать тебе, считается ли он «GNOME-компонентом». gnome-keyring в зависимостях **нет** (индекс OBS). adw-gtk3 — опционально |
| 17 | Без Flatpak | ✔ | Нативные .deb из OBS |
| 18 | Без всплывающих подсказок при наведении | ~ | Есть пространство имён `dms:tooltip`, `hoverPopouts` выкл. по умолчанию. Глобального выключателя подсказок в `SettingsSpec.js` нет (**не проверено**, отключаются ли по виджетам) |
| 19 | Планка «Ghostty / 1Password» | ~ | Отличная точная документация с ключами и путями. Но поверхность огромная (Island, Dot, Frame, «goth corners», Hyprland-стили blur «Water/Aurora», digital wellbeing…) — это «всё и сразу», а не сдержанность Ghostty |

---

## 5. Слабые места UX (с доказательствами)

1. **Регрессии в блокировке на niri.** Утечка GPU-памяти ~55 МБ/с при выключенных мониторах, OOM, падение niri, регрессия 2.2.0 ([#4705](https://github.com/duxlabs-dev/dux-shell/issues/4705)). То же на 2.2.1, CachyOS ([#4756](https://github.com/duxlabs-dev/dux-shell/issues/4756), открыт 2026-12-21). Мейнтейнер: причина в niri/Smithay, обходной путь — выключить render control (`"renderControlEnabled": false`). Раньше: экран блокировки краснеет от нажатия клавиши ([#3304](https://github.com/duxlabs-dev/dux-shell/issues/3304), открыт с 1.6.0); самый обсуждаемый issue — «Greeter / Lockscreen Auth / Crash» ([#1911](https://github.com/duxlabs-dev/dux-shell/issues/1911), 75 комментариев).
2. **Производительность UI** на 2.1.x: заикания в Settings ([#4471](https://github.com/duxlabs-dev/dux-shell/issues/4471), открыт). Ответ — «новый рантайм 2.2 должен решить».
3. **Темп изменений = риск поломок.** 421 коммит в месяц, миграции `settings.json` (бэкап `settings.v<old>.json`), «breaking» в каждом мажоре: смена App ID в 2.0 ([blog 2.0](https://duxlabs.dev/blog/v2-0-release)), Hyprland только Lua в 2.1 ([blog 2.1](https://duxlabs.dev/blog/v2-1-release)). Ветки `port stable-2.2` есть, но для плагинов, импортирующих внутренние `qs.Services`, стабильного API нет.
4. **Конфиг и dotfiles**: долго смешивались машинные и общие настройки ([#1732](https://github.com/duxlabs-dev/dux-shell/issues/1732), [#2619](https://github.com/duxlabs-dev/dux-shell/issues/2619) — исправлено); плагины не ставились в симлинкнутый конфиг ([#3089](https://github.com/duxlabs-dev/dux-shell/issues/3089) — исправлено); «Copy settings.json копирует только файл с диска» ([#4575](https://github.com/duxlabs-dev/dux-shell/issues/4575), открыт); шаблон fcitx5 перетирает пользовательские настройки ([#4163](https://github.com/duxlabs-dev/dux-shell/issues/4163), открыт); на Reddit: DMS «захламляет dotfiles / лезет в системные настройки» ([r/cachyos](https://www.reddit.com/r/cachyos/comments/1s81ul7/niri_why_noctalia_over_dank_material_shell/), [r/cachyos](https://www.reddit.com/r/cachyos/comments/1s9luyn/dank_material_shell_x_niri/)).
5. **Перевод**: неполный русский в Settings ([#3916](https://github.com/duxlabs-dev/dux-shell/issues/3916)); шрифт заголовка плеера не применялся к кириллице ([#4177](https://github.com/duxlabs-dev/dux-shell/issues/4177)); общий тред по локализации ([#324](https://github.com/duxlabs-dev/dux-shell/issues/324), 59 комментариев).
6. **Мелкие визуальные огрехи**: лишние отступы в battery-popout ([#4489](https://github.com/duxlabs-dev/dux-shell/issues/4489)), blur у Color Picker ([#4481](https://github.com/duxlabs-dev/dux-shell/issues/4481)), «Running apps» всегда в CC ([#4584](https://github.com/duxlabs-dev/dux-shell/issues/4584)), 109 открытых `bug`.
7. **Отношение мейнтейнеров к «сделайте настраиваемым»**: благосклонное. Из 106 issue с `enhancement` 48 закрыты как сделанные и только 3 — «not planned» (GitHub search). Пример: просьба разделить машинное состояние сделана быстро ([#2619](https://github.com/duxlabs-dev/dux-shell/issues/2619)). CONTRIBUTING: «Contributions are welcome and encouraged». Значит, PR «показывать время на тосте: вкл/выкл» имеет хорошие шансы (**не проверено** конкретным PR).
8. **Сообщество о DMS vs Noctalia** (2026): Noctalia хвалят за минимализм, отсутствие вмешательства в dotfiles, плагины и лучший вид бара. DMS — за полноту «как DE» (greeter, монитор, keybind UI), GUI-настройку и надёжность на Fedora/KDE ([r/niri](https://www.reddit.com/r/niri/comments/1sk6bvp/noctalia_vs_dankmaterialshell/), [r/hyprland](https://www.reddit.com/r/hyprland/comments/1sk6bb2/noctalia_vs_dankmaterialshell/), [HN](https://news.ycombinator.com/item?id=50416053)). Повторяется: «стиль DMS не нравится, перестилизовать не стоит усилий» (r/hyprland). Это ровно наш риск.

---

## 6. Сколько пришлось бы менять по сравнению с Noctalia

Контекст: у нас ~3700 строк C++-патчей к Noctalia (уведомления как macOS, блокировка, wake key), каждая пересборка .deb ~20 мин. У DMS есть важное отличие: **UI — это QML, его можно подменить без компиляции**. `dms run -c <dir>` или `DMS_SHELL_DIR` указывают на свою копию `quickshell/` (`core/cmd/dms/commands_root.go` L14; CONTRIBUTING «Building and running»). Плагины тоже QML, ставятся в `~/.config/dms/plugins/` и фиксируются lock-файлом.

| Область | Что даёт DMS | Что делать нам | Как: плагин / патч | Оценка объёма |
|---|---|---|---|---|
| Поповеры у иконок бара (Wi-Fi, звук, BT) | Один CC; плагины умеют `popoutContent` | 2–3 плагина-виджета на `NetworkService`/`AudioService`/`BluetoothService`; кнопку CC скрыть или оставить для прочего | **плагины, без форка** | ~800–1500 строк QML; риск — внутренние сервисы меняются между релизами |
| Скрыть карточки CC | ✔ `controlCenterWidgets` | — | конфиг | 0 |
| Уведомления как macOS | Компактный режим, правила, DND, группировка; время и × на тосте, вкладки Current/History зашиты | Убрать время с тоста, переделать карточку и центр | **QML-патч** (оверлей через `DMS_SHELL_DIR`) или PR | ~100–500 строк; без пересборки, но патч надо переносить на каждый релиз |
| Красные деструктивные кнопки | `Theme.error` в 127 файлах | Отдельная роль «destructive» вместо `error` | патч / PR | средне (много файлов, правки однотипные) |
| Блокировка как macOS | Аватар + pill/ring ✔, раскладка виджетов ✔ | Ряд из 3 круглых кнопок с подписями — плагин на блокировку; полноэкранный отсчёт 10 с — патч `Modules/Lock` | **плагин + небольшой патч** | ~300–700 строк QML; wake-key-логику DMS для наших сценариев — **не проверено** |
| Палитра | ✔ свой `theme.json` dark/light, живая перезагрузка, лестница поверхностей | Перенести JetBrains HC/Light в `theme.json`; выключить matugen или оставить нужные шаблоны | **конфиг** | ~1 файл; проверить контраст поверхностей по нашим правилам |
| Строгий вид (не Material) | Classic + Dense + радиусы + 1 px рамки | Если «Classic» не хватит — переписывать общие контролы `dux-qml-common` | конфиг; дальше — **форк** | от 0 до очень много: главный риск |
| Виджеты рабочего стола | Часы ✔; погода, помодоро — офиц. плагины; плеер — сообщество | Наш «Ритм» и плеер переписать как QML-плагины; дата + тонкие часы + погода в одной типографике — свой плагин | **плагины** | ~600–1200 строк QML (заново, у нас они на Luau/C++) |
| i18n ru | ~75 % | Допереводить через POEditor апстрима; свои плагины со своими `translations/` | **апстрим, без кода** | ~1000 строк перевода |
| Текстовый конфиг из git | ✔ JSON, `config.d`, только отличия | Read-only `config.d` или хук сверки; `DMS_DISABLE_MATUGEN=1`; без `dms setup` | конфиг + mise-хук | мало |

**Итог.** Сравнимую с Noctalia работу придётся сделать (поповеры, уведомления, блокировка, виджеты), но **форма другая**: большая часть — плагины без форка, остальное — маленький QML-оверлей без компиляции. Это заметно дешевле 3700 строк C++ с 20-минутной пересборкой. Цена: (а) визуальный язык M3 Expressive, который Classic/Dense только смягчают; если не устроит — это уже форк общих компонентов; (б) очень высокий темп апстрима ломает и оверлей, и плагины, опирающиеся на внутренние сервисы; (в) свежие регрессии блокировки на niri 26.04.

---

## 7. Скачанные изображения

Каталог: `~/yt-notes/research/shells2026/img/dux/` (JPG ≤1600 px, каждый проверен глазами).

| Файл | Что на нём | Источник |
|---|---|---|
| `dux-01-desktop-launcher-dgop-dark.jpg` | Весь рабочий стол (DMS 1.6, niri), тёмная тема: тонкий верхний бар, лаунчер с поиском файлов, dgop, fastfetch | https://duxlabs.dev/img/desktop.webp |
| `dux-02-desktop-launcher-dgop-light.jpg` | То же в светлой теме | https://duxlabs.dev/img/desktoplight.webp |
| `dux-03-control-center-2.2-edit-dark.jpg` | Новый CC 2.2 в режиме правки: библиотека виджетов слева, тайлы-пилюли M3, точки страниц | https://duxlabs.dev/img/blog/v2.2/cc-dark.png |
| `dux-04-control-center-comfortable-vs-dense-dark.jpg` | CC при Comfortable и Dense — насколько он сжимается | https://duxlabs.dev/img/blog/v2.1/density-dark.png |
| `dux-05-dash-clock-popout-dark.jpg` | Dash из часов в центре бара: обзор (часы, погода, пользователь, календарь, плеер, графики) | README-ассет GitHub (`user-attachments/assets/a937cf35…`) |
| `dux-06-launcher-icons-folders-dark.jpg` | Лаунчер 2.2: сетка иконок, папки, фильтры All/Apps/Files/Plugins | https://duxlabs.dev/img/blog/v2.2/launcher-dark.png |
| `dux-07-notification-toasts-dark.jpg` | Тосты уведомлений: «notify-send · now» + ×, крупные карточки | https://duxlabs.dev/img/blog/v1.4/notification_toast_dark.png |
| `dux-08-notification-center-dark.jpg` | Центр уведомлений: вкладки Current/History, группы, «Clear», «Dismiss», «4m ago» | https://duxlabs.dev/img/blog/v1.4/notification_center_dark.png |
| `dux-09-lock-screen-widget-editor-dark.jpg` | Блокировка 2.0 в режиме правки виджетов: expressive-часы, статусная строка, «Add widget» (Clock, Date, Notifications, Power) | https://duxlabs.dev/img/blog/v2.0/lock-dark.png |
| `dux-10-greeter-dark.jpg` | Dux Greeter: тонкие часы, дата, круглый аватар, поле пароля со скруглением | https://duxlabs.dev/img/blog/v1.6/greeter_dark.png |
| `dux-11-settings-bar-layouts-dark.jpg` | Settings → Bar: несколько баров, раскладки Standard/Frame/Island, Dot; боковая панель Settings | https://duxlabs.dev/img/blog/v2.0/bars-dark.png |
| `dux-12-settings-interface-style-dark.jpg` | Settings → Interface style: Opacity, Layer outline, Border, Background blur, Shadows, Corner style, Radius strength | https://duxlabs.dev/img/blur_dark.png |
| `dux-13-expressive-vs-classic-dark.jpg` | Settings в стиле Expressive и Classic рядом, переключатель плотности | https://duxlabs.dev/img/blog/v2.1/classic-dark.png |
| `dux-14-desktop-widgets-dark.jpg` | Виджеты рабочего стола: системный монитор, часы-«цветок» M3, погода с прогнозом | https://duxlabs.dev/img/blog/widgets/widgets_dark.png |
| `dux-15-bar-widgets-editor-red-x-dark.jpg` | Settings → Bar widgets: перетаскивание, переключатели, **красные X** удаления, overflow | https://duxlabs.dev/img/blog/v2.0/overflow-dark.png |

Не нашлось официальных снимков: отдельных поповеров сети, звука и Bluetooth (их нет как отдельных поверхностей — это секции CC), поповера батареи и **настоящего** (не редактора) экрана блокировки 2.2. Как выглядит блокировка, примерно показывает greeter (`dms-greeter sync` рисует те же стоковые виджеты — plugin-development#lock-screen).

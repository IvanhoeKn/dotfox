# Композитор для своей оболочки

Дата: 2026-12-22. Машины: Vivobook `segfault` (Intel, OLED 2880×1620, масштаб 1.75) и Zephyrus M16
(Intel + RTX 4070). Общая таблица возможностей уже есть в
[`../shells-2026/tiling-des.md`](../shells-2026/tiling-des.md), здесь она не повторяется.

Пометки: **[код]** — прочитано в исходниках указанной версии; **[доки]**; **[отзыв]** — сообщение
пользователя в issue или обсуждении; **[вывод]**; **[не проверено]**. Ноутбук был недоступен: **ни один сеанс
композитора не запускался**.

## 1. Вывод

**Остаться на niri 26.04 и начинать свою оболочку на нём. Hyprland 0.55.2 из trixie-backports основным не
брать, а проверить второй сессией по чек-листу из раздела 9.** Уверенность — около 70 %.

Почему:

1. Его жалобы на niri закрываются малым: одна строка конфига, один чужой патч (или помощник) и небольшой
   помощник на `event-stream`. Менять ради этого композитор дороже.
2. Hyprland умеет все его сценарии штатно, это правда. Но в backports он застыл на 0.55.2 с 4 июня, а падения
   при отключении монитора чинили уже в 0.55.4. Ноутбук + внешний монитор — его ежедневный случай.
3. Из пяти последних больших релизов Hyprland четыре ломали конфиг. Прежний довод из `docs/plan.md:58`
   подтвердился, и с тех пор стало хуже: в 0.57 старый формат конфига удалён совсем.
4. Оболочка от выбора почти не зависит: нужные ей протоколы есть у обоих (раздел 6). Решение обратимо, пока
   слова «niri» и «Hyprland» живут в одной папке адаптера.

**Что перевернёт вывод:**

| Условие | Тогда |
|---|---|
| Патч `fill-empty-space` или помощник на живой пробе дёргает экран либо оставляет пустоту | Hyprland |
| Лента (scrolling) не нравится сама по себе, хочется деления экрана или своей раскладки | Hyprland: niri этого не умеет, планов не нашёл |
| Нужно показывать в звонке **отдельное окно**, а портал GNOME ставить нельзя | Hyprland сейчас, либо ждать следующий релиз niri |
| В backports приехал Hyprland ≥ 0.57.2 и прошёл чек-лист | Hyprland становится равным кандидатом |
| Umbriel (раздел 5) за полгода закроет ошибки сна и блокировки | пересмотреть: он решает обе жалобы строками конфига |

## 2. Сценарии: niri против Hyprland

| Сценарий | niri 26.04 | Hyprland 0.55.2 |
|---|---|---|
| После закрытия окна нет пустоты | ✘ штатно; ✔ патчем [#4400](https://github.com/niri-wm/niri/pull/4400), 🟡 помощником | ✔ в любой раскладке |
| Одинаковое развёртывание | ✔ одной строкой, но без отступов | ✔ с отступами: просьбы приложений глушатся правилом |
| Своя раскладка на стол | 🟡 только параметры ленты | ✔ любая, в том числе своя на Lua |
| Правило окна по столу | ✘; обход — отдельный app-id или помощник | ✔ |
| Вошёл в пустой стол → открылось само | 🟡 помощник | ✔ `on_created_empty` |
| Терминалы стопкой | 🟡 помощник | ✔ раскладка `master` |
| Музыка поверх браузера | ✔ | ✔ |
| Крышка закрыта, внешний монитор | ✔ встроено; есть ошибки после сна | 🟡 свой бинд на крышку |
| Масштаб 1.75 | ✔ | ✘ сам заменит на 1.8 |
| Показ экрана без GNOME | 🟡 весь экран через portal-wlr; окно — нет | ✔ свой портал: экран и окно |
| IDEA | ✔; на NVIDIA возможны рывки с Vulkan | ✔ [не проверено] |

## 3. niri: закрыть жалобы без смены композитора

### 3.1. Пустота после закрытия

> **Поправка второго захода** (`foundation/tiling.md` §3): патч #4400 только двигает экран. Если оставшиеся окна уже
> экрана, пустота останется; ширину растягивает действие `expand-column-to-available-width`, его должен вызвать помощник.

- Это задумано: YaLTeR ответил «Yes, this is intentional» ([#1642](https://github.com/niri-wm/niri/discussions/1642)).
  Просьбы [#2815](https://github.com/niri-wm/niri/discussions/2815),
  [#4327](https://github.com/niri-wm/niri/discussions/4327) и
  [#4876](https://github.com/niri-wm/niri/discussions/4876) открыты.
- **Есть готовый патч.** PR [#4400](https://github.com/niri-wm/niri/pull/4400) от 2026-08-05 добавляет
  `layout { fill-empty-space }`: камера доезжает при закрытии, переносе на другой стол, уходе в float, выходе из
  полного экрана и сужении колонки. Размер: +670/−42 в 5 файлах, вместе с тестами и докой. PR открыт, автор niri в
  нём не ответил.
- Патч накладывается без конфликтов и на v26.04, и на main (проверено `git apply --check`). **Не собирался и не
  запускался.**
- Цена патча: niri придётся собирать самим вместо пакета из OBS и переносить патч на новые релизы.
- Помощник вместо патча работает вслепую. В 26.04 niri не сообщает, где окно ленты стоит на экране:
  `tile_pos_in_workspace_view` для ленты заполняется только в main [код, `src/layout/scrolling.rs:2510`; в v26.04
  там его нет]. Поэтому помощники двигают фокус на соседа и обратно
  ([niri_tweaks](https://github.com/heyoeyo/niri_tweaks), [piri](https://github.com/Asthestarsfalll/piri)). Может быть
  видно дёрганье [вывод].

### 3.2. Развёртывание

- Кнопка Firefox вызывает `set_maximized(&window, true)` [код v26.04, `src/handlers/xdg_shell.rs:409-420`]. Это то же
  действие, что `Mod+M` (`maximize-window-to-edges`), а `Mod+F` у нас — `maximize-column`
  (`config/conf.d/niri/config.kdl:580,587`).
- **Решение в одну строку:** `Mod+F { maximize-window-to-edges; }`. Клавиша и кнопка станут одинаковыми, но без
  отступов.
- Одинаково **с отступами** конфигом нельзя: правила «не слушать просьбу приложения» в `window-rule` нет. Нужен
  патч этой функции.

### 3.3. Правила по столу

- В `Match` полей стола нет [код v26.04, `niri-config/src/window_rule.rs:121-140`]. `niri validate` 26.04 отвечает
  `unexpected property on-workspace` (проверено).
- Просьба [#1012](https://github.com/niri-wm/niri/issues/1012) открыта с января 2025. PR
  [#3474](https://github.com/niri-wm/niri/pull/3474) — про монитор, не про стол, и сейчас с конфликтами.
- Обход: терминал стола «код» запускать со своим app-id (у Ghostty — `--class`) и ловить правилом его.

### 3.4. Что может помощник на event-stream

| Задача | Можно? | Как |
|---|---|---|
| Запустить набор на пустом столе | да | событие `WorkspaceActivated` + нет окон → `spawn`; так делает `empty` в piri |
| Сложить терминалы стопкой | да | новое окно → `ConsumeOrExpelWindowLeft { id }` |
| Float, размер, перенос по столу | да, но после появления окна | действия с `id`; возможен заметный скачок [вывод] |
| Довести камеру | частично | только через смену фокуса |
| Подменить развёртывание приложения | ненадёжно | в 26.04 нет признака «развёрнуто» ([PR #2836](https://github.com/niri-wm/niri/pull/2836) открыт) |
| Своя раскладка (деление, сетка) | нет | лента — единственная модель |

Плагинов и скриптов в планах не нашёл: просьбы [#3839](https://github.com/niri-wm/niri/discussions/3839) и
[#4676](https://github.com/niri-wm/niri/discussions/4676) остались без ответа автора.

JSON в IPC обещают не ломать, а Rust-крейт `niri-ipc` — нет [доки, `docs/wiki/IPC.md:68-84`]. **Помощник писать на
JSON, не на крейте.** Конфиги между релизами обещают не ломать
([политика](https://niri-wm.github.io/niri/Configuration%3A-Introduction.html#breaking-change-policy)).

### 3.5. Известные ошибки niri, важные для него

- [#3783](https://github.com/niri-wm/niri/issues/3783): после сна не замечает открытую крышку; повторено на
  git-сборке в октябре 2026.
- [#3509](https://github.com/niri-wm/niri/issues/3509): после сна не видит, что монитор сменили.
- [#1742](https://github.com/niri-wm/niri/issues/1742): в долгих сеансах память растёт до OOM; части людей помог
  PR #3910.
- [#4729](https://github.com/niri-wm/niri/issues/4729): на NVIDIA при показе экрана течёт 100–440 МБ/ч; причина в
  Smithay и драйвере.
- [#4242](https://github.com/niri-wm/niri/discussions/4242): IDE JetBrains с Vulkan на NVIDIA тормозит, если два окна
  IDE лежат на разных столах. То же повторили на sway и COSMIC. С 2026.3 Vulkan в IDE
  [включён по умолчанию](https://blog.jetbrains.com/platform/2026/11/vulkan-rendering-is-now-the-default-on-linux-wayland/).
  Обход — выключить Vulkan в IDE; исправляющий PR #2609 сейчас с конфликтами.

## 4. Hyprland

### 4.1. Что есть именно в 0.55.2

Проверено в коде тега `v0.55.2`:

| Возможность | Есть | Где |
|---|---|---|
| `on_created_empty` | ✔ | `src/desktop/Workspace.cpp:62-64`, `…/LuaBindingsConfigRules.cpp:215` |
| Раскладка на стол | ✔ | там же, `:219`; `layout_opts` — `:656` |
| Правило окна по столу | ✔ | `src/desktop/rule/Rule.cpp:29`, `matchEngine/WorkspaceMatchEngine.cpp` |
| Своя раскладка на Lua | ✔ | `src/config/lua/layout/LuaLayoutProvider.cpp:307`, примеры в `example/layouts/` |
| Глушить развёртывание | ✔ | `suppress_event = "maximize"`, `src/desktop/view/Window.cpp:1230` |
| Лента без пустоты | ✔ | `ScrollingAlgorithm.cpp:714-731`, «don't leave any cringe extra space» |

Тонкости:

- `on_created_empty` сломали в [#14615](https://github.com/hyprwm/Hyprland/pull/14615) и починили в
  [#16221](https://github.com/hyprwm/Hyprland/pull/16221); оба вошли в 0.57.0. **0.55.2 эта поломка не касается.**
- У постоянного стола (`persistent = true`) команда не сработает: он создаётся с пометкой «не пустой»
  (`src/Compositor.cpp:3158`) [вывод из кода].
- С `on_current_monitor = true` команда тоже не срабатывает
  ([#16024](https://github.com/hyprwm/Hyprland/discussions/16024), 0.56.2; в 0.55.2 тот же путь кода).
- Если уйти со стола, пока IDEA грузится, окно попадёт на нужный стол, но правило «по столу» может не совпасть: оно
  считается раньше переноса (`Window.cpp:2020` и `:2062`) [вывод].
- **Масштаб 1.75 не пройдёт:** 2880/1.75 — не целое число. Hyprland подберёт ближайший чистый, это 1.8, то есть
  1600×900 (`src/helpers/Monitor.cpp:1018-1070`; число посчитано по этому коду).

### 4.2. Что ломалось за 12 месяцев

| Релиз | Дата | Что ломалось |
|---|---|---|
| [0.53.0](https://github.com/hyprwm/Hyprland/releases/tag/v0.53.0) | 2025-12-29 | синтаксис правил окон переписан полностью; удалены 4 настройки |
| [0.54.0](https://github.com/hyprwm/Hyprland/releases/tag/v0.54.0) | 2026-02-27 | убраны `togglesplit`/`swapsplit`; удалены 2 настройки |
| [0.55.0](https://github.com/hyprwm/Hyprland/releases/tag/v0.55.0) | 2026-05-09 | новый конфиг на Lua, старый объявлен уходящим; удалены 4 настройки |
| [0.56.0](https://github.com/hyprwm/Hyprland/releases/tag/v0.56.0) | 2026-07-20 | ничего: «No breaking changes! :)» |
| [0.57.0](https://github.com/hyprwm/Hyprland/releases/tag/v0.57.0) | 2026-10-28 | старый формат удалён ([#15539](https://github.com/hyprwm/Hyprland/pull/15539)); `on_created_empty` объявлен устаревшим |

Итог: **4 релиза из 5**, не меньше 10 удалённых настроек (посчитано сравнением списков настроек в исходниках). IPC:
при Lua-конфиге `hyprctl dispatch` ждёт выражение на Lua, а `hyprctl keyword` не работает
(`src/debug/HyprCtl.cpp:1106-1117,1138`). Quickshell 0.3.0 из backports это учитывает
(`src/wayland/hyprland/ipc/workspace.cpp:164`).

У niri за три релиза (25.08, 25.11, 26.04) — одна настройка, объявленная устаревшей.

### 4.3. Пакет в trixie-backports

- История: 0.54.3 (апрель), 0.55.2 (**2026-06-04**), и всё
  ([snapshot](https://snapshot.debian.org/package/hyprland/)). В testing уже 0.57.2. Отставание — 6,5 месяца.
- **Нет исправлений 0.55.3 и 0.55.4** (59 коммитов). Среди них: падение при отключении монитора
  ([#15048](https://github.com/hyprwm/Hyprland/pull/15048)), включение монитора при погашенном экране
  ([#14818](https://github.com/hyprwm/Hyprland/pull/14818)), зависшие кадры показа экрана
  ([#14837](https://github.com/hyprwm/Hyprland/pull/14837)).
- **Безопасность.** [CVE-2026-129782](https://security-tracker.debian.org/tracker/CVE-2026-129782) (запись за границы
  памяти) официально касается 0.56.0–0.56.2. Но в 0.55.2 проверка написана с той же ошибкой: сверяется прошлый номер
  оси, а не пришедший (`src/protocols/VirtualPointer.cpp:45,68,81`) [код; вывод]. Обновления в backports нет.
- **Библиотеки собраны вразнобой.** Процесс Hyprland грузит сразу три версии `libhyprutils`: 10, 12 и 13
  (проверено `ldd` на распакованных пакетах). Программа стартует и проверяет конфиг; как это ведёт себя в сеансе,
  **не проверено**.

### 4.4. Известные ошибки рядом с его сценариями

| Тема | Что известно | Версия |
|---|---|---|
| Подключение монитора | падения, 15 голосов: [#14857](https://github.com/hyprwm/Hyprland/discussions/14857); одному помог откат с 0.55.3 на 0.55.2 | 0.55.2, 0.55.3 |
| Крышка | бинд не срабатывает: [#14858](https://github.com/hyprwm/Hyprland/discussions/14858); одному помог порядок строк | 0.55.2, 0.57.2 |
| Дробный масштаб | размыто до перечитывания конфига: [#14805](https://github.com/hyprwm/Hyprland/discussions/14805); меню дополнений Firefox: [#14596](https://github.com/hyprwm/Hyprland/discussions/14596) | с 0.55; 0.53–0.55.2 |
| Показ экрана | падение: [#15089](https://github.com/hyprwm/Hyprland/discussions/15089), в том числе на Intel | 0.55.4 |
| Пакет Debian | одно падение за 40 дней работы: [#16082](https://github.com/hyprwm/Hyprland/discussions/16082), Intel | 0.55.2 |
| IDEA | плавающая панель роняет композитор: [#14345](https://github.com/hyprwm/Hyprland/discussions/14345) | май 2026, версия не сверена |
| Intel + NVIDIA | встроенный экран замирает: [#16751](https://github.com/hyprwm/Hyprland/discussions/16751); на 0.56.2 работало | 0.57.0 |

Для 0.55.2 на Intel + NVIDIA и для `ext-session-lock` отдельных подтверждённых ошибок не нашёл. Это не значит, что
их нет.

## 5. Остальные

| Композитор | Итог | Жёсткий признак |
|---|---|---|
| **Umbriel 1.1.0** | наблюдать, вернуться через полгода | 1.0 вышла 2026-12-08; ошибка с показом стола при блокировке |
| sway 1.10.1 | выбывает | нет `ext-workspace` и блюра; столы-задачи — скриптами |
| mango 0.19.19 | выбывает | нет в Debian; нужен wlroots 0.20 (`meson.build:34`), в trixie 0.18.2 |
| river 0.5.2 | выбывает | нет в Debian; нужны Zig 0.17.1 и wlroots 0.20; своего WM нет — его надо написать |
| Pinnacle 0.2.4 | выбывает | нет в Debian; раскладки и правила — своя программа; последний релиз в июне |
| COSMIC comp | выбывает | нет в Debian; нет правил окон и запуска на пустом столе (`tiling-des.md:30`) |
| Miracle 0.13 | выбывает | нет в Debian; свои раскладки — только WASM-плагином |
| KWin 6.3.6 | выбывает | нет `ext-session-lock`: свою блокировку не сделать |

**Umbriel** в прошлых отчётах как вариант не разбирался, а он ближе всех к жалобам Сёмы:

- `layout.client_maximize = "column"` стоит по умолчанию: кнопка приложения = обычное развёртывание с отступами
  [доки, `docs/user/layout.md:63`].
- Лента после закрытия окна сама подтягивается (`src/workspace/workspace.cpp:1246-1251`) [код].
- Раскладка на именованный стол есть, портал свой, без GNOME.
- Пакет для trixie лежит в [репозитории Noctalia](https://pkg.noctalia.dev/deb/noctalia-trixie.sources). Он подменяет
  системные libinput, libdrm и wayland своими сборками.

Против: проекту 4,5 месяца, открыто около 300 issue. После сна заблокированный экран полсекунды показывает рабочий стол
([#1202](https://github.com/noctalia-dev/umbriel/issues/1202)). На NVIDIA после сна бывает чёрный экран
([#1234](https://github.com/noctalia-dev/umbriel/issues/1234)). Запуска на пустом столе нет, только для выдвижных
столов. Скрипты и новые раскладки авторы отклоняют заранее (`SCOPE.md`).

**river 0.5** отвечает на вопрос «можно ли написать свою логику»: да. Окна расставляет отдельный процесс, протокол
объявлен стабильным, просьбы развернуться приходят событием `maximize_requested`. Но это свой оконный менеджер целиком:
фокус, клавиши, столы, мониторы. Сегодняшней нужды в таком слое нет.

## 6. Что композитор обязан дать оболочке

Проверено по коду указанных версий (`niri v26.04 src/niri.rs:2281-2350`,
`Hyprland v0.55.2 src/managers/ProtocolManager.cpp`, `sway 1.10.1 sway/server.c`, `sway/lock.c:341`).

| Протокол | Зачем | niri 26.04 | Hyprland 0.55.2 | sway 1.10.1 |
|---|---|---|---|---|
| layer-shell | бар, панели | ✔ | ✔ | ✔ |
| ext-session-lock | блокировка | ✔ | ✔ | ✔ |
| ext-workspace | столы в баре | ✔ | ✔ | ✘, есть i3 IPC |
| foreign-toplevel | список окон | ✔ | ✔ | ✔ |
| background-effect | блюр просит сама панель | ✔ | ✘, с 0.56; в 0.55.2 блюр правилом `layer_rule` | ✘ |
| idle-notify | гашение по простою | ✔ | ✔ | ✔ |
| output-management | настройка мониторов | ✔ | ✔ | ✔ |
| wlr-screencopy | снимок экрана | ✔ | ✔ | ✔ |
| ext-image-copy-capture | показ отдельного окна | ✘, есть в main | ✔ | ✘, с 1.11 |
| gamma-control | ночной режим | ✔ | ✔ | ✔ |
| Портал показа экрана | звонки | GNOME или wlr | свой, 1.4.1 | wlr 0.7.1 |

**Показ экрана на niri без GNOME.** Исходное условие «niri требует portal-gnome» верно не полностью:

- Весь экран: `xdg-desktop-portal-wlr` работает, по отзыву от
  [июня 2026](https://github.com/niri-wm/niri/discussions/763). Отзыв января 2025 там же говорит о мерцании. В trixie
  версия 0.7.1. **Проверить вживую.**
- Отдельное окно: нужен захват окон, он появился в main 2026-11-05 (`a44ce66d`) и войдёт в следующий релиз. В trixie
  для этого стар и сам portal-wlr.
- Свой портал niri автор отложил: «Stalled»
  ([#1781](https://github.com/niri-wm/niri/discussions/1781)).
- Портал GNOME у нас отложен из-за 224 пакетов с Nautilus (`config/conf.d/niri/mise.desktop.toml:11-12`).

## 7. Наброски двух столов

**В живом сеансе не запускались.** Оба файла прошли проверку конфига той же версии: `Hyprland --verify-config` 0.55.2 и
`niri validate` 26.04. Для этого пакеты распакованы в рабочую папку, на хост ничего не ставилось. Имена классов
(`jetbrains-idea`, `yandex-music`) надо сверить на ноутбуке.

### 7.1. Hyprland 0.55 (Lua)

```lua
hl.monitor({ output = "eDP-1", mode = "2880x1620", position = "0x0", scale = 1.8 })

hl.config({
  general = { layout = "dwindle", gaps_in = 6, gaps_out = 12 },
  master  = { mfact = 0.68, new_status = "slave" },
})

-- развёртывание только по клавише, просьбы приложений не слушаем
hl.window_rule({ name = "no-app-maximize", match = { class = ".*" }, suppress_event = "maximize" })
hl.bind("SUPER + F", hl.dsp.window.fullscreen({ mode = "maximized" }))

-- «код»: IDEA слева широко, терминалы стопкой справа
hl.workspace_rule({
  workspace        = "name:code",
  layout           = "master",
  layout_opts      = { orientation = "left" },
  on_created_empty = "idea & ghostty & ghostty",
})

-- «фон»: браузер на весь стол, музыка поверх
hl.workspace_rule({
  workspace        = "name:background",
  layout           = "monocle",
  on_created_empty = "firefox & yandex-music",
})
hl.window_rule({
  name  = "music-float",
  match = { class = "^(yandex-music|YandexMusic)$", workspace = "name:background" },
  float = true,
  size  = "420 640",
  move  = "monitor_w-444 monitor_h-664",
})

hl.bind("SUPER + 1", hl.dsp.focus({ workspace = "name:code" }))
hl.bind("SUPER + 2", hl.dsp.focus({ workspace = "name:background" }))
```

Слабое место: `master` делает главным первое открывшееся окно. Терминал стартует быстрее IDEA и займёт её место. Это
лечит своя раскладка, где главное окно выбирается по классу (тоже прошла проверку конфига):

```lua
hl.layout.register("ide", {
  recalculate = function(ctx)
    local ide, rest = nil, {}
    for _, t in ipairs(ctx.targets) do
      if not ide and t.window and t.window.class:match("^jetbrains") then ide = t
      else rest[#rest + 1] = t end
    end
    if not ide or #rest == 0 then          -- только IDEA или только терминалы
      local all = ide and { ide } or rest
      for i, t in ipairs(all) do t:place(ctx:column(i, #all)) end
      return
    end
    ide:place(ctx:split(ctx.area, "left", 0.68))
    local side = ctx:split(ctx.area, "right", 0.32)
    for i, t in ipairs(rest) do
      t:place({ x = side.x, y = side.y + side.h * (i - 1) / #rest, w = side.w, h = side.h / #rest })
    end
  end,
})
hl.workspace_rule({ workspace = "name:code", layout = "lua:ide" })
```

### 7.2. niri 26.04 (KDL)

```kdl
workspace "code"
workspace "background"

window-rule {
    match app-id=r#"^jetbrains-idea"#
    open-on-workspace "code"
    default-column-width { proportion 0.66667; }
}
// терминалы этого стола запускаются со своим app-id
window-rule {
    match app-id=r#"^desk\.code\.term$"#
    open-on-workspace "code"
    default-column-width { proportion 0.33333; }
}
window-rule {
    match app-id=r#"^firefox$"#
    open-on-workspace "background"
    open-maximized true
}
window-rule {
    match app-id=r#"^(yandex-music|YandexMusic)$"#
    open-on-workspace "background"
    open-floating true
    default-column-width { fixed 420; }
    default-window-height { fixed 640; }
    default-floating-position x=24 y=24 relative-to="bottom-right"
}

binds {
    Mod+F { maximize-window-to-edges; }
    Mod+1 { focus-workspace "code"; }
    Mod+2 { focus-workspace "background"; }
}
```

Что остаётся помощнику:

1. `WorkspaceActivated`: стол из списка пуст → запустить его набор. Защита от повтора, пока программы грузятся.
2. Второй терминал с app-id `desk.code.term` → втянуть в колонку первого.
3. Без патча #4400: `WindowClosed` → довести камеру.

Минус этого варианта: Firefox **всегда** уходит на «фон», даже если открыт с другого стола.

## 8. Цена переезда с niri на Hyprland

| Файл | Что переписать |
|---|---|
| `config/conf.d/niri/config.kdl` | 237 значащих строк из 693, из них 127 внутри `binds` |
| `config/conf.d/niri/vivobook.kdl`, `monitors.kdl` | 5 строк; масштаб станет 1.8 |
| `config/conf.d/niri/mise.desktop.toml` | пакеты и портал |
| `config/conf.d/bitwarden/passwords.kdl` + `mise.desktop.toml:76` | 3 строки и путь |
| `config/conf.d/noctalia/templates/niri-colors.kdl` + `config.toml:78-80`, `mise.desktop.toml:57` | шаблон цветов рамок |
| `config/conf.d/noctalia/hooks/kbd-layout.sh:7,8,11` | раскладка при блокировке |
| `config/conf.d/agent-tools/with-screen:12,16,17` | сокет, текущий стол, возврат |
| `config/conf.d/agent-tools/shoot:10,11` | «последний пустой стол» — понятие niri |
| `config/conf.d/secret-broker/policy.toml:34` | одна строка: `hyprctl activewindow -j`, поле `pid` там есть |
| `config/conf.d/greetd/config.toml:8` | команда сеанса |

В `notify/` вызовов `niri msg` нет, только комментарии (`notify.toml:26-27`).

Строк немного. **Дороже потери:** обзор окон, переключатель окон и экран снимка в niri встроены, а для Hyprland их
придётся рисовать в своей оболочке. Плюс новые привычки: столы niri растут вниз по одному, у Hyprland они номерные.

## 9. План живой пробы на segfault

Вторая сессия в меню входа; niri и Noctalia не трогаются. Сначала часть A на niri: если она закрывает жалобы, часть B
нужна только для сравнения.

| № | Проверка | Прошло, если |
|---|---|---|
| **A** | **niri** | |
| 1 | `Mod+F` = `maximize-window-to-edges`; развернуть терминал клавишей, Firefox кнопкой | размеры совпали, и вид без отступов его устраивает |
| 2 | Сборка с #4400: три колонки, закрыть правую, потом среднюю | пустоты нет 10 раз из 10 |
| 3 | То же с помощником вместо патча | пустоты нет, дёрганья не видно |
| 4 | Помощник: войти в пустой «код» | IDEA и два терминала на местах; повторный вход ничего не дублирует |
| 5 | Показ всего экрана через portal-wlr в его звонилке, 15 минут | картинка без мерцания, память niri не растёт |
| **B** | **Hyprland 0.55.2** | |
| 6 | Сеанс стартует, `hyprctl configerrors` пуст, Noctalia работает | рабочий день без падений |
| 7 | Стол «код»: вход в пустой, закрытие окон в любом порядке | набор открылся сам, пустоты нет |
| 8 | Стол «фон» | браузер на весь стол, музыка поверх и не прыгает |
| 9 | Уйти со стола, пока грузится IDEA | окно открылось на «коде», фокус не украден |
| 10 | Монитор: 10 раз включить и выключить кабель, 3 раза под блокировкой | ни одного падения (риск #14857) |
| 11 | Крышка: закрыть и открыть с монитором, без него, после сна | нужный экран горит, блокировка на месте |
| 12 | Масштаб 1.8: IDEA, Firefox, одно X11-приложение | текст резкий, меню на месте |
| 13 | Показ экрана и отдельного окна, на ходу подключить монитор | сеанс жив |
| 14 | Блокировка: убить процесс блокировки | стол не показан, войти можно |
| 15 | Сон и пробуждение 5 раз | экран не чёрный, клавиатура отвечает |

**Как решать:**

- Прошли 1, 4 и одна из 2/3 → остаёмся на niri.
- Часть A не прошла, а 6, 7, 10, 11, 13, 14 прошли все → переходим на Hyprland.
- Любое падение в 10, 13 или 14 → 0.55.2 из backports отпадает; ждать ≥ 0.57.2.
- Zephyrus с RTX 4070 проверять отдельно: результат segfault на него не переносится.

## 10. Доводы против этой рекомендации

- **Помощник + патч — тоже свой код.** Сёма хочет «инструменты, а не частные решения», а у Hyprland всё это четыре
  строки конфига без сторонних процессов.
- **niri не хочет того, чего хочет он.** Пустота — осознанное решение автора, PR #4400 четыре месяца без его ответа.
  Патч может остаться нашим навсегда.
- **Релизы niri редкие.** После 26.04 прошло 8 месяцев; захват окон, позиции ленты и другие исправления лежат только в
  main. В том же OBS есть `niri-git`, но обещание не ломать конфиги действует только для релизов.
- **Портал.** Без GNOME у niri сегодня только показ всего экрана, и тот держится на отзывах.
- **Переезд позже дороже:** чем больше оболочка опирается на встроенные обзор и снимок niri, тем труднее уйти.

## 11. Что не проверено

- Всё, что требует живого сеанса: оба наброска, патч #4400, дёрганье помощника, portal-wlr на niri.
- Hyprland с тремя версиями `libhyprutils` под нагрузкой.
- Оба композитора на Intel + RTX 4070; прежние данные — в
  [`../hw-power/nvidia.md`](../hw-power/nvidia.md).
- Переживёт ли набросок Lua обновление 0.55 → 0.57.
- Набор протоколов Miracle и Pinnacle целиком: оба отпали раньше.

Рабочие материалы: `~/.hermes/cache/scratch/own-shell/compositor/` (исходники, распакованные пакеты, `deb/home/desk.*`).
Черновики там удаляются через сутки простоя.

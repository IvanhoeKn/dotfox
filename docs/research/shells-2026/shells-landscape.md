# Готовые оболочки для Wayland-тайлинга: обзор на декабрь 2026

Проверено 21.12.2026. Звёзды, дата последнего коммита, релиз и лицензия взяты из GitHub API (`/repos/<o>/<r>`, `/commits?per_page=1`, `/releases/latest`). Языки интерфейса смотрел по дереву репозитория (`git/trees?recursive=1`). Версии в Debian взяты с `qa.debian.org/madison.php` (trixie, trixie-backports, sid). Ничего не устанавливалось: два .deb скачаны в scratch только для `dpkg-deb -f`. Скриншоты лежат в `~/yt-notes/research/shells2026/img/qs/`, список в §5.

Полные DE (GNOME, KDE, COSMIC как сессия) в обзор не входят. Готовые дистрибутивы и сборки (Omarchy, Ryoku, HyDE, JaKooLit, Zirconium) по его решению тоже исключены, их упоминаю только к слову.

---

## 1. Категории

Оболочки бывают четырёх видов.

- **Конфиги Quickshell (QML/Qt6).** Сам Quickshell — движок, а «оболочка» — это десятки тысяч строк QML поверх него. Сюда относятся Caelestia, end-4, DMS, iNiR, Serpantinum, Ambxst, legacy-ветка Noctalia v4 и большинство новых проектов 2026 года.
- **Оболочки на GTK со скриптовым слоем:** AGS/Astal (TypeScript/GJS), Fabric (Python, GTK3), ignis (Python, GTK4). В 2026 году этот лагерь заметно сжался: HyprPanel, OkPanel, Ax-Shell и Exo архивированы, их авторы ушли на Rust или на Quickshell.
- **Наборная классика:** отдельные демоны (Waybar + swaync/mako + fuzzel/walker/vicinae + hyprlock/swaylock), каждый со своим конфигом. Части стабильные и почти все есть в Debian, но единого стиля и панелей «по иконке» здесь нет.
- **Нативные оболочки без QML:** Noctalia v5 (C++), ashell (Rust + iced), Wayle (Rust + GTK4), ironbar (Rust + GTK4), yami (Rust без тулкита). Плюс новые Rust-тулкиты: amane, pleamar. Это одна программа с текстовым конфигом, а расширяемость ограничена тем, что дают авторы.

---

## 2. Сводная таблица

★ и дата последнего коммита — на 21.12.2026. «Debian 13» означает самый короткий путь без Flatpak и без Arch.

| Название | Тулкит | Композиторы | ★ / посл. коммит | Путь на Debian 13 | Модель конфига | Вид | Вердикт |
|---|---|---|---|---|---|---|---|
| **Noctalia v5** (noctalia-dev/noctalia) | C++, свой рендер (GLES) | niri, Hyprland, sway, Scroll, Mango, labwc, dwl | 12 837 / 20.12 (v5.8.0 14.12) | свой APT pkg.noctalia.dev ✅ | TOML + hot reload; GUI пишет в state-оверлей | M3-палитры, капсулы; настраивается до строгого | текущая база; 3,7k строк наших C++-патчей |
| Noctalia v4 (ветка `legacy-v4`) | Quickshell (свой форк noctalia-qs, архив) | niri, Hyprland, sway, Mango | — / 13.10.2026 (v4.7.7) | ⚠️ нужен noctalia-qs (архив) | JSON + GUI | как v5 | заморожена; MIT-код можно брать кусками |
| **DMS / Dux** (duxlabs-dev/dux-shell) | Quickshell-форк **dux-qt-runtime** + Go | niri, Hyprland, sway, Mango, labwc, Scroll, MiracleWM | 9 463 / 21.12 (v2.2.1 18.12) | OBS-репо Debian_13 ✅ | GUI → JSON; плагины с lockfile | Material You, matugen | готов на Debian, но M3 и правит чужие конфиги (изучено отдельно) |
| **Caelestia** (caelestia-dots/shell) | Quickshell + C++-плагин | **только Hyprland** | 13 837 / 21.12 (v2.6.0 13.12) | ❌ нужен **quickshell-git** + сборка плагина | `shell.json` руками (схема) | M3, «морфящиеся» панели, крупно | самый эффектный; Hyprland + git-Quickshell; GPL |
| **end-4 illogical-impulse** (end-4/dots-hyprland) | Quickshell | **только Hyprland** (0.55, Lua) | 16 935 / 06.12 (2026.05.11) | ⚠️ скрипт для Arch/Fedora; на Debian вручную | dotfiles + JSON-настройки + GUI | M3 «pastel», крупно | эталон M3; Hyprland-only; это dotfiles, а не shell |
| **iNiR** (snowarch/iNiR) | Quickshell → свой **qs-rs** (Rust) | **niri**, Umbriel; Hyprland/Jay экспериментально | 2 083 / 17.12 (v3.2.1) | ⚠️ setup есть, но Debian 13 только «с предупреждением» (нужен Qt ≥ 6.9, в trixie 6.8.2) | GUI Settings + JSON; хаб плагинов | 4 «семейства»: Material/Win11/glass/island | порт end-4 на niri; тяжёлый, уходит на свой рантайм |
| **Serpantinum** (ilyamiro/serpantinum) | Quickshell + C++-демон аудио | Hyprland, niri, sway, Mango, Umbriel | 8 102 / 20.12 (v2.7.4 17.12) | ❌ Arch/Fedora/Void/Gentoo/Nix, Debian нет | `settings.json` + GUI, применяется сразу | плотный тёмный, моно-шрифт; matugen | красиво и плотно; AGPL, нет Debian, автообновляется сам |
| **Ambxst** (Axenide/Ambxst) | Quickshell + Go-бэкенд (axctl) | Hyprland, niri | 1 927 / 04.12 (1.4.2) | ❌ Arch/Fedora/Nix | `~/.config/ambxst` + GUI; **генерирует niri.kdl/hyprland.lua** | «острова», виджеты, скругления | преемник Ax-Shell; AGPL; лезет в конфиг композитора |
| nucleus-shell | Quickshell | Hyprland | 717 / 12.12 (v1.2.0) | ❌ свой bootstrap (бэкап ~/.bashrc!) | JSON + settings app | M3 | идёт переписывание v2; только как пример |
| ekremx25/quickshell | Quickshell | niri, Hyprland, Mango | 57 / 09.12 | ⚠️ Quickshell 0.3 из backports + QML | JSON + GUI | M3, «пресеты macOS/Win11» | маленький (190 QML), MIT, есть адаптеры niri/Hypr/Mango |
| Quickshell-Island (joonaskit/Quickshell-Dynamic-Island) | Quickshell | KDE Plasma; niri (beta) | 1 / 03.12 | ⚠️ вручную | TOML/JSON | плавающий «остров» | игрушка, KDE-first |
| **niri-island** (NiteChill/niri-island) | Quickshell | **niri** | 0 / 07.12 (v0.2.0) | ⚠️ вручную (clone в ~/.config/quickshell) | JSON | **macOS: верхняя полоса + «чёлка»**, плашки, тонко | ближе всех к его вкусу; проекту месяц |
| MacShell (0-ss/MacShell) | Quickshell | **Hyprland 0.55+ (Lua)** | 613 / 17.11 (0.5.3) | ⚠️ вручную; Quickshell 0.3.x | QML/JS-конфиг | **macOS Tahoe**: меню-бар + Dock + liquid glass | macOS-клон для Hyprland; MIT; есть ru.js |
| lickintosh (kelian-4) | Quickshell | Hyprland | 117 / 19.12 (v1.1) | ⚠️ вручную | JSON | macOS Tahoe + глобальное меню | вдохновение |
| hyprquickshell (Rohan2048) | Quickshell | Hyprland | 2 / 11.08 | — | QML | — | не проект, пропустить |
| StatIndet/quickshell («Clavis») | Quickshell + C++-модули | niri | 964 / 12.11 | ⚠️ сборка C++-модулей | GUI | M3 | niri-native, только en/zh |
| Tide Island (enhaoswen) | Quickshell + C++ | Hyprland, niri | 808 / 19.12 | ⚠️ install.sh собирает свой Quickshell | GUI-приложение | Dynamic Island | старый репо заброшен, новый не готов |
| Panacea, ArchEclipse, 43PR, NibrasShell, dhrruvsharma/shell, skwd | Quickshell | в основном Hyprland | 400–2 100 | Arch | разное | «рисы» | в основном Arch/Hyprland-рисы; Panacea и dhrruvsharma также указывают niri. Для нас не база |
| AGS v3 + Astal (Aylur) | GJS/TypeScript, GTK3/4 | любой wlr (сервисы Hyprland/river) | ags 3 125 / 08.04; astal 1 015 / 28.11 | ❌ Astal не в Debian, сборка meson + gjs 1.82 | код TS/TSX | что напишешь | фреймворк живой, но тихий; AGS v1 заброшена |
| HyprPanel (Jas-SinghFSU) | AGS/Astal | Hyprland | 2 175 / 23.04, **архив** | — | JSON + GUI | M3 | **архив → Wayle** |
| matshell (Neurarian) | AGS/Astal | Hyprland, river | 85 / 11.12 | ❌ | TS + TOML | Material | маленький |
| OkPanel → **OkShell** | AGS → Rust | Hyprland | 92, архив / OkShell 36 | ❌ | — | — | ушёл на Rust |
| colorshell (retrozinndev) | AGS/Astal GTK4 | Hyprland | 308 / 13.12 | ❌ | TS | «цветной» | есть ru_RU, но Hyprland-only |
| Fabric (Fabric-Development) | Python, GTK3 | любой wlr | 1 416 / 15.12 (v0.0.2) | ⚠️ pip; gtk-layer-shell есть в Debian | код Python | что напишешь | фреймворк сырой (0.0.x) |
| Ax-Shell (Axenide) | Fabric | Hyprland | 1 557, **архив** | — | — | — | **архив → Ambxst (Quickshell)** |
| Modus (S4NKALP) | Fabric | Hyprland | 342 / 01.12 | ❌ | Python + TOML | M3 | нишевый |
| ignis (ignis-sh) | Python, GTK4 | любой wlr (Hyprland/niri-сервисы) | 696 / 01.08 (v0.6.0) | ⚠️ pip + libgtk4-layer-shell 1.0.4 из trixie | код Python | что напишешь | медленно живёт |
| Exo (debuggyo) | ignis | niri, Hyprland | 734, **архив** | — | — | M3 | архив |
| eww (elkowar) | Rust, GTK3, yuck | любой wlr | 12 804 / 17.07, релиз 2024 | ❌ cargo | yuck + SCSS | что напишешь | застой; только виджеты |
| Waybar | C++, GTK3 | sway, Hyprland, niri, river, Mango | 12 274 / 11.12 (0.16.0) | ✅ trixie **0.12.0** (0.16 только в sid) | JSON + CSS | что сверстаешь в CSS | надёжный бар, панелей нет |
| SwayNotificationCenter | Vala, GTK4 | любой wlr | 2 673 / 30.11 (0.12.7) | ✅ trixie 0.11.0 | JSON + CSS | центр уведомлений + тумблеры | лучший отдельный центр |
| mako / dunst | C | любой | 3 344 / 5 643 | ✅ 1.10 / 1.12.2 | ini | тосты без истории-панели | минимальные |
| fuzzel | C | любой | (codeberg) | ✅ trixie 1.12.0 | ini | dmenu-стиль | лёгкий |
| Walker (abenz1267) | Rust/GTK4 + Go-демон elephant | любой; есть niri-провайдеры | 3 124 / 08.10 (v2.17.2) | ⚠️ tarball + elephant | TOML + CSS | гибкий | хороший лаунчер, два процесса |
| **Vicinae** | C++/Qt6 + React-расширения | любой (layer-shell) | 10 973 / 16.12 (v0.31.2) | ⚠️ AppImage/tarball | TOML/JSON + GUI; **Raycast-совместимые** расширения | Raycast-подобный, аккуратный | лучший «Spotlight» вне оболочек, есть ru |
| anyrun | Rust, GTK4 | любой | 1 328 / 08.11 | ❌ cargo | RON + CSS | минимальный | ок |
| hyprlock / swaylock | C++ / C | любой с ext-session-lock | 1 711 / 1 257 | ✅ bpo 0.9.6 / trixie 1.8.2 | hyprlang / флаги | hyprlock гибок | lock отдельно |
| nwg-panel / nwg-shell | Python, GTK3 | sway, Hyprland (+ таскбар niri) | 784 / 1 091 | ❌ install.sh (не в Debian) | **GUI-конфигуратор** → JSON | «классический» GTK | не наш стиль |
| **ashell** (MalpenZibo) | Rust + iced (wgpu) | **Hyprland, niri, Mango** + generic | 1 198 / 17.12 (0.12.1 16.11) | ✅ **.deb в релизе** (GLIBC ≤ 2.39, в trixie 2.41) | **TOML**, hot reload | плотный бар + меню-панель, пилюли M3 | ближе всего к «один бинарь, текстовый конфиг, ru»; лаунчера и lock нет |
| **Wayle** (wayle-rs, автор HyprPanel) | Rust + GTK4/Relm4 | Hyprland, niri, Mango (sway позже) | 1 063 / 02.11 (v0.7.1) | ⚠️ .deb требует **glibc ≥ 2.43** ✗ → сборка из исходников (Rust ≥ backports 1.99) | **TOML** + GUI + CLI | тёмные карточки-панели у бара | перспективный; i18n только en/fr; без лаунчера/lock |
| ironbar (JakeStanger) | Rust, GTK4 | sway, Hyprland; niri частично | 1 539 / 20.12 (v0.19.1) | ⚠️ tarball/cargo | TOML/YAML/JSON/corn + CSS + **Lua API** | что сверстаешь | бар, не оболочка |
| gBar | C++, GTK | Hyprland | 542 / **12.2024** | ❌ | — | — | заброшен |
| sfwbar | C, GTK3 | любой wlr | 448 / 12.12 (beta17) | ❌ | свой язык | Windows-like | нишевый (есть ru.po) |
| yambar | C | любой | (codeberg) | ✅ trixie 1.11.0 | YAML | текстовый | минимальный |
| COSMIC panel/applets | Rust, libcosmic/iced | COSMIC (cosmic-comp) | 181 / 318 | ❌ не в Debian 13 | RON + GUI | COSMIC | вне COSMIC-сессии непрактично |
| **yami** (Trendorin) | Rust, **без тулкита** | **niri (дом)**, Hyprland, sway… | 507 / 13.12 (v3.1.0) | ⚠️ .deb в релизах (glibc не проверял) + своя сборка niri | GUI → файлы + `~/.config/yami` | пиксель-арт, графит, моно-акцент | интересна инженерно (русский — исходный язык), вид не его |
| amane (MystiaFin) | Rust-библиотека | любой wlr | 529 / 16.12 (0.1.2-experimental) | ⚠️ cargo | **код на Rust** | что напишешь | экспериментальный тулкит |
| pleamar (+ Vitreus) | Rust-рантайм + свой язык сцен | Hyprland, sway, niri, river, labwc | 252 / 15.12 | ⚠️ install.sh | `.plm`/Luau-сцены | liquid glass | молодая альтернатива Quickshell |
| Prism, OkShell, Ringo, Strata | Rust/C/QML | Mango/Hyprland/niri | < 60 | ❌ | — | — | свежие соло-проекты; Prism сам называет себя «vibe-coded» |

---

## 3. Кандидаты по одному

### 3.1 Quickshell-конфиги

**Noctalia v5 (текущая).** Нативная C++-оболочка (Quickshell больше нет). Покрывает бар, док, лаунчер, центр управления, уведомления, обои, lock, OSD, буфер обмена, polkit и десктоп-виджеты. Из коробки работает с niri, Hyprland, sway, Scroll, Mango, labwc и dwl. Конфиг в TOML с hot reload, GUI пишет в state-оверлей (ловушки описаны в скилле). Палитру можно задать свою фиксированную (`source="custom"`). Есть ru, Debian ставится из своего APT-репо. Релизы еженедельные: 5.8.0 вышел 14.12. Расширяется Luau-плагинами примерно 410 штук, но UI-примитивы у плагинов свои, и панели «по иконке» без патчей не сделать (именно поэтому у нас 3,7k строк патчей). Исходный вид мультяшный, строгость достигается настройкой. https://github.com/noctalia-dev/noctalia

**Noctalia v4 legacy (кратко).** Ветка `legacy-v4`, последний коммит 13.10.2026, теги до v4.7.7. Это QML на своём форке noctalia-qs, который уже архивирован. Как программа мертва, но код под MIT, написан для niri, и сервисы из него можно копировать: niri IPC, уведомления, lock, сеть. https://github.com/noctalia-dev/noctalia/tree/legacy-v4

**DMS / Dux Modular Shell (кратко, подробный разбор — в отдельном отчёте).** Полная оболочка: бар, лаунчер «Spotlight», центр управления, уведомления, lock, greeter, плагины с `plugins.lock.json`. Работает на niri, Hyprland, sway, Mango, labwc, Scroll и MiracleWM. С 2026 года DMS больше не использует пакет `quickshell`: он грузит собственный форк **dux-qt-runtime** (`libdux-qt-runtime.so.0`). На Debian 13 ставится из OBS (`home:duxlabs-dev:dms/Debian_13`). Есть ru (POEditor). Стиль Material You через matugen. Конфиг ведётся в основном через GUI в JSON, и DMS умеет править конфиги niri и ghostty. Лицензия MIT, около 1 240 QML-файлов. https://github.com/duxlabs-dev/dux-shell · https://duxlabs.dev/docs/dms/installation

**Caelestia.** Самая «дорогая» на вид Quickshell-оболочка (13,8k ★, релиз 2.6.0 от 13.12). Панели перетекают из рамки экрана; есть дашборд, медиа, лаунчер, уведомления и lock. Работает **только на Hyprland**: кейбинды идут через Hyprland global shortcuts. Требует **quickshell-git** («has to be the git version»), а также сборки C++-плагина через cmake и `caelestia-cli`. Конфиг `~/.config/caelestia/shell.json` пишется руками, все ключи необязательные, то есть он текстовый и подходит для git. Цвета по умолчанию генерируются из обоев (M3), режим и flavour можно зафиксировать в `scheme.smart.*`. Есть инфраструктура i18n (`plugin/src/Caelestia/I18n`), но русских переводов в основном репо нет: `caelestia_ru.ts` есть только в KDE-порте caelestia-kde/caelestia. Вид — M3: крупно, кремово или пастельно, много скруглений. Порт на niri (AyushKr2003/niri-caelestia-shell) архивирован. Лицензия GPL-3. https://github.com/caelestia-dots/shell

**end-4 illogical-impulse.** Самый популярный набор (16,9k ★), задаёт моду на M3-оболочки. Это dotfiles для **Hyprland 0.55 с Lua-конфигом** (в trixie-backports как раз Hyprland 0.55.2), с установщиком под Arch и Fedora. Внутри Quickshell-оболочка `ii` (586 QML-файлов): бар, сайдбары с AI-чатом, обзор, лаунчер, уведомления, lock, есть ru_RU. Конфиг смешанный: dotfiles, JSON и GUI. Вид — эталон Material «pastel» с крупными элементами, то есть ровно то, что он называет мультяшным. Лицензия GPL-3. https://github.com/end-4/dots-hyprland

**iNiR.** Форк end-4, переделанный под niri (2,1k ★, v3.2.1 от 14.12). Даёт 4 «семейства» вида: Material, Waffle в стиле Win11, glass NiHiL и остров iRiS. Есть хаб плагинов, GUI Settings с превью и обновления с откатом. Работает на niri и Umbriel, Hyprland и Jay — экспериментально. Скрипт `./setup` знает Debian, но, по документации, «Debian 13 installs with a warning, because it ships Qt 6.8», а нужен Qt ≥ 6.9 (в trixie qt6-base 6.8.2). Проект уходит на собственный рантайм **qs-rs** («Quickshell rewritten in Rust, for exactly one shell»). Есть ru_RU. Это самая полная оболочка под niri, но тяжёлая, и через подсистемы обновления и хаба тянет за собой свою экосистему. Лицензия GPL-3. https://github.com/snowarch/iNiR · https://inir.space/docs/install/

**Serpantinum.** Новинка 2026 года: создана в декабре 2025, уже 8,1k ★, автор русскоязычный (ilyamiro). Полная оболочка с баром, доком, лаунчером, центром, виджетами и эквалайзером на своём C++-демоне serpantinum-audio. Работает на Hyprland, niri, sway, Mango и Umbriel. Конфиг `~/.config/serpantinum/settings.json`, изменения применяются сразу. В `general.language` есть `ru`, тема — пресеты или matugen. Установка через curl-скрипт для Arch, Fedora, Void и Gentoo, **Debian нет**. Установленные файлы read-only, по умолчанию включено автообновление с GitHub. Вид из всех QML-оболочек самый плотный и «технический»: моно-шрифт, тонкий тёмный бар, аккуратные панели настроек. Лицензия AGPL-3. https://github.com/ilyamiro/serpantinum · https://serpantinum.dev/configure

**Ambxst.** Преемник Ax-Shell: автор перешёл с Fabric на Quickshell и добавил Go-бэкенд `axctl`. Работает на Hyprland и niri. Ставится через `curl get.axeni.de/ambxst | sh`, поддерживаются Arch, Fedora и NixOS. Команда `ambxst install niri` добавляет `include` в config.kdl, а **`~/.local/share/ambxst/niri.kdl` перегенерируется при каждой смене темы, зазоров или биндов**: формально «не трогает ваш конфиг», но по сути управляет компоновщиком. Есть ru. Вид — «острова» и виджеты со скруглениями. Лицензия AGPL-3. https://github.com/Axenide/Ambxst

**nucleus-shell** (717 ★): Hyprland-only. Сейчас идёт переписывание на v2, его bootstrap советует бэкапить `~/.bashrc` и `~/.config`, то есть он вмешивается в систему. **ekremx25/quickshell** (57 ★, MIT): небольшой (около 190 QML), настоящие адаптеры для niri, Hyprland и Mango, JSON-конфиг и GUI, M3 с «пресетами раскладки» macOS/Win11. В README просьба о донатах. **Quickshell-Island** (joonaskit/Quickshell-Dynamic-Island, 1 ★): плавающий остров для KDE Plasma, niri в бете. **niri-island** (NiteChill, 0 ★, создан 17.11.2026): верхняя полоса в духе macOS с «чёлкой» Dynamic Island, плашки уведомлений, календарь, Spotlight и плеер, всё тонко, плотно и в одном стиле. Визуально ближе всех к его вкусу, но проекту месяц и у него один автор. **MacShell** (613 ★, MIT) и **lickintosh** (117 ★, GPL): клоны macOS Tahoe (меню-бар, Dock, Control Center, liquid glass) только для Hyprland 0.55+ с Lua; у MacShell есть `lang/ru.js`. «hyprquickshell» (Rohan2048) — 2 ★, игрушка. Остальные из топа темы `quickshell` с более чем 500 ★, которых он не называл: pctrade/end4-pC (4k ★, кастом end-4), qylock (lock/SDDM-темы), 43PR/dotfiles, NibrasShell (AI-оболочка, Hyprland), ArchEclipse, Tide Island, impasto, CyberArch-Shell. Всё это Hyprland/Arch-рисы, для нас не база.

Debian и Quickshell в целом: в trixie-backports **quickshell 0.3.0-1~bpo13+1**, в sid 0.3.2. Qt в trixie 6.8.2. Конфиги, которым нужен quickshell-git (Caelestia) или Qt ≥ 6.9 (iNiR), на Debian 13 «как есть» не поедут. DMS и iNiR вообще уходят на собственные рантаймы.

### 3.2 AGS/Astal, Fabric, ignis

**AGS/Astal.** AGS v1 (чистый GJS, 2023–24) заброшена. Текущая AGS v3.1.2 (апрель 2026) — это CLI-обёртка над библиотеками **Astal** (Vala/GObject: сервисы сети, звука, батареи, Hyprland, river), UI пишется на TS/TSX с GTK3 или GTK4. Astal в Debian нет, gjs 1.82 есть, так что Astal пришлось бы собирать через meson. Лагерь сжался: **HyprPanel архивирован** («Active development has moved to Wayle»), **OkPanel → OkShell** на Rust. Живые: matshell (85 ★, Hyprland/river, Material) и colorshell (308 ★, Hyprland, с ru_RU). Aylur's dotfiles сейчас на Lua/NixOS, AGS-оболочки там больше нет. Как база для нас AGS не годится: под niri нет готового сервиса, а экосистема угасает. https://github.com/Aylur/ags · https://github.com/Jas-SinghFSU/HyprPanel

**Fabric.** Python + GTK3, версия 0.0.2 (август 2026), AGPL. Флагман **Ax-Shell архивирован** в пользу Ambxst на Quickshell, жив Modus (342 ★, Hyprland). В Debian нет (pip), хотя `python3-gi` и `libgtk-layer-shell0` в trixie есть. Внимание: `python3-fabric` в Debian — это совсем другая библиотека, SSH-Fabric. https://github.com/Fabric-Development/fabric

**ignis.** Python + GTK4, версия 0.6.0 (август 2026), LGPL. Самая заметная оболочка на нём, **Exo** (niri + Hyprland, M3), архивирована. Ставится через pip с `libgtk4-layer-shell0` 1.0.4 из trixie. Фреймворк живой, но развивается медленно. https://github.com/ignis-sh/ignis

**Eww (кратко).** Rust, GTK3, язык yuck. Последний релиз v0.6.0 вышел ещё в апреле 2024, коммиты редкие (последний 17.07.2026). Подходит для виджетов, не для оболочки. https://github.com/elkowar/eww

### 3.3 Наборная классика

- **Waybar** (12,3k ★, 0.16.0 от 05.11): эталонный бар с модулями `niri/*` и `hyprland/*`, JSON + CSS. В trixie **0.12.0**, бэкпорта нет. Клики могут открывать только внешние программы, своих панелей «по иконке» нет.
- **SwayNotificationCenter** (0.12.7): центр уведомлений с виджетами (тумблеры, MPRIS, громкость), JSON + CSS. В trixie 0.11.0. **mako** 1.10 и **dunst** 1.12.2 есть в trixie, но это только тосты.
- Лаунчеры. **fuzzel** 1.12 в trixie. **Walker** v2 (Rust/GTK4) работает в паре с демоном **elephant** на Go, есть провайдеры niri-actions и niri-sessions, ставится tarball'ом. **Vicinae** (11k ★, C++/Qt6): Raycast-подобный, **совместим с Raycast-расширениями** (React/TS) и скрипт-командами, есть `vicinae_ru.ts`, распространяется как AppImage или tarball. По аккуратности это лучший отдельный «Spotlight». **anyrun** собирается через cargo.
- Lock: **hyprlock** 0.9.6 в trixie-backports, **swaylock** 1.8.2 в trixie.
- **nwg-panel / nwg-shell**: GTK3 и Python, основная фишка — GUI-конфигуратор. Поддерживают sway и Hyprland, для niri есть только таскбар. В Debian нет.
- Итог по стеку: всё стабильно и почти всё есть в Debian, но «единый вид» придётся собирать из 4–5 CSS-диалектов, а поповеры «по иконке» с нашей логикой (VPN-щит, approval) в этой модели писать негде.

### 3.4 Нативные оболочки (не QML)

**ashell.** Rust + iced/wgpu, GPL-3, версия 0.12.1, проекту 3 года. Это «готовый» верхний бар с меню-панелями: workspaces, трей, часы с календарём и погодой, медиа, индикаторы приватности, **центр уведомлений с тостами**, settings-меню (звук, яркость, сеть, Bluetooth, VPN, питание). Выделенные бэкенды для **Hyprland, niri и Mango**, для остальных универсальный (generic) бэкенд по протоколам Wayland. Конфиг в TOML с hot reload, палитра и шрифты задаются там же. Переводы в Fluent: en, de, fr, **ru-RU**, uk-UA. В релизе лежит **.deb**; бинарь требует GLIBC ≤ 2.39 при 2.41 в trixie, так что формально ставится, но вживую не проверял. Лаунчера, lock'а и плагинов нет, «custom»-модули только скриптовые. По виду: плотная полоса, но меню на крупных синих «пилюлях» в стиле M3. https://github.com/MalpenZibo/ashell · https://malpenzibo.github.io/ashell/docs/compositor-support

**Wayle.** Rust + GTK4/Relm4, MIT, версия 0.7.1. Это преемник HyprPanel от того же автора: бар, уведомления, OSD, обои, панели устройств, дашборд. Работает на Hyprland, niri и Mango, sway обещан. Конфиг `config.toml` плюс GUI `wayle-settings` и CLI `wayle config`; темы — TOML-палитры в `~/.config/wayle/themes/`, то есть фиксированная палитра возможна. i18n только en-US и fr. **Готовый .deb требует `libc6 (>= 2.43)` и на trixie (2.41) не встанет**, остаётся сборка из исходников (README называет Debian 13 поддерживаемым, нужен Rust из trixie-backports 1.99 или rustup). Лаунчера и lock'а нет. Вид: тёмные карточки-панели, плотные, Material-ish. https://github.com/wayle-rs/wayle · https://wayle.app/guide/themes

**ironbar.** Rust + GTK4, MIT, версия 0.19.1. Только бар (с попапами), CSS, конфиг в TOML/YAML/JSON/corn, есть встроенный **Lua API**. Поддержка niri заявлена как «partial». https://github.com/JakeStanger/ironbar
**gBar** заброшен (последний коммит в декабре 2024). **sfwbar** — нишевый бар в стиле Windows на C/GTK3. **yambar** — 1.11 в trixie, минималистичный. **COSMIC panel/applets** (Rust/libcosmic) завязаны на cosmic-comp и в Debian 13 отсутствуют, вне COSMIC-сессии непрактичны.

**yami.** Создан 03.11.2026, 507 ★. Оболочка на Rust **без тулкита** (около 15 МБ RAM): бар, лаунчер, док, уведомления, lock, виджеты, настройки, а также свой greeter и **свой патченый niri** (yami-niri). Дом — niri, на Hyprland подключается одной строкой. Русский язык исходный (строки в коде по-русски, en/pt-BR — таблицы). В релизе есть .deb. Вид пиксельный: пиксель-шрифты, точечная сетка, графит с одним акцентом — строго, но «ретро», а не macOS. Пишет KDL-фрагменты для niri (`~/.config/yami/niri/*.kdl`). Интересен как доказательство, что Rust-оболочка под niri реальна, но целиком брать не стоит. https://github.com/Trendorin/yami

**amane / pleamar (новые тулкиты 2026).** amane — библиотека на Rust (0.1, experimental), оболочка пишется как Rust-код. pleamar — Rust-рантайм со своим языком «сцен», где анимации идут через пружины; на нём уже есть оболочки Vitreus и Beskar в стиле liquid glass. Обе пока сырые по сравнению с Quickshell. https://github.com/MystiaFin/amane · https://github.com/k4ditano/pleamar

---

## 4. Шортлист: 8 самых отполированных и как они проходят его критерии

Обозначения: ✔ подходит, ~ частично, ✘ нет.

| | Вид «строгий macOS» | Своя фикс. палитра | ru | Текст в git, не трогает чужое | Debian 13 | niri + Hyprland | Живость | Расширяемость |
|---|---|---|---|---|---|---|---|---|
| Noctalia v5 | ~ (только после нашей настройки) | ✔ | ✔ | ✔ (кроме state-ловушек) | ✔ свой APT | ✔ | ✔ | ~ Luau-плагины, без патчей панели не сделать |
| DMS / Dux | ✘ M3 | ~ | ✔ | ✘ правит конфиги niri/ghostty | ✔ OBS | ✔ | ✔ | ✔ QML-плагины |
| Caelestia | ✘ M3 крупный | ~ (scheme в json) | ✘ в основном репо | ✔ shell.json | ✘ нужен quickshell-git | ✘ только Hyprland | ✔ | ✔ форк QML (GPL) |
| end-4 / iNiR | ✘ M3 «pastel» (у iNiR ещё glass/Win11) | ~ | ✔ | ✘ dotfiles / свой setup и обновлятор | ✘ / ~ (Qt 6.9) | ✘ end-4 только Hyprland; iNiR — niri | ✔ | ✔ хаб плагинов (iNiR) |
| Serpantinum | ~ плотно и строго, но «райс» | ✔ пресеты, matugen опционален | ✔ | ✔ settings.json, но сам обновляется | ✘ | ✔ | ✔ | ~ AGPL-форк |
| Ambxst | ✘ острова | ~ | ✔ | ✘ генерирует niri.kdl | ✘ | ✔ | ✔ | ~ AGPL |
| ashell | ~ плотная полоса, M3-пилюли в меню | ✔ TOML | ✔ | ✔ | ✔ .deb | ✔ (+ Mango) | ✔ | ✘ нет плагинов, только скрипты |
| Wayle | ~ тёмные карточки | ✔ TOML-темы | ✘ (en/fr) | ✔ | ~ только сборка | ✔ | ✔ (молод) | ~ shell-модули |

Плюсы и минусы коротко:

1. **Noctalia v5.** Плюсы: единственная оболочка, которая уже стоит, пакуется и проходит его правила о Debian, тексте в git и ru. Минусы: UX и цвета ему не нравятся, а панели «по иконке», approval и VPN-щит упираются в C++-патчи.
2. **DMS.** Плюсы: самая «полная» и niri-native, Debian 13 через OBS. Минусы: Material, GUI-first, правит конфиги niri и ghostty, свой рантайм вместо стокового Quickshell.
3. **Caelestia.** Плюсы: лучший моушн и полировка в QML-мире, текстовый `shell.json`. Минусы: только Hyprland, quickshell-git, M3-эстетика, нет ru.
4. **end-4 / iNiR.** Плюсы: самый богатый функционал; iNiR — лучший end-4 под niri. Минусы: M3-пастель, тяжесть, свои установщики и обновляторы; iNiR на Debian 13 официально «с предупреждением» из-за Qt 6.8.
5. **Serpantinum.** Плюсы: самый плотный и строгий из Quickshell-оболочек, ru, niri + Hyprland, JSON применяется мгновенно. Минусы: нет Debian, AGPL, самообновление из GitHub (против воспроизводимости).
6. **Ambxst.** Плюсы: красиво, niri + Hyprland, ru. Минусы: генерирует конфиг niri, нет Debian, AGPL.
7. **ashell.** Плюсы: Rust-бинарь с .deb, TOML, ru-RU, niri + Hyprland + Mango, уведомления и меню-панели «как центр». Минусы: только бар и меню (лаунчер, lock и OSD — отдельными программами), M3-пилюли в меню, плагинов нет.
8. **Wayle.** Плюсы: TOML-палитры, GUI плюс CLI, дашборд и уведомления, автор с опытом HyprPanel. Минусы: на trixie только сборка из исходников (glibc 2.43 в .deb), нет ru, нет лаунчера и lock.

Ориентиры по виду, которые в шортлист не попали из-за зрелости: **niri-island** (macOS-полоса для niri, 0 ★, месяц от роду) и **MacShell / lickintosh** (Tahoe-клоны для Hyprland).

Честный итог. Оболочки уровня «Ghostty среди оболочек», которая сразу проходила бы все его критерии, в декабре 2026 нет. Полированные QML-оболочки почти все Material/«рисы» и привязаны к Arch/Hyprland. Те, что ведут себя как нормальные программы (Noctalia, ashell, Wayle), упираются либо в UX, либо в объём функций. macOS-вид в чистом виде есть только у молодых соло-проектов.

---

## 5. Что годится в базу для своей оболочки, а что только во вдохновение

**Базы (можно форкнуть или копировать модули):**
- **DMS / dux-shell** (MIT, niri-native, в Debian через OBS): самый полный набор QML-сервисов (niri IPC, сеть, Bluetooth, уведомления, lock, greeter). Минусы: около 1 240 QML-файлов и привязка к **dux-qt-runtime**, а не к стоковому Quickshell 0.3 из backports, так что форк = собственная ветка и их рантайм либо адаптация к стоковому `qs`. Брать сервисы, а не UI.
- **Noctalia v4 `legacy-v4`** (MIT, QML, писалась под niri, заморожена в октябре 2026): удобно копировать сервисный слой без «живого» апстрима, с которым пришлось бы мёржиться. Учесть, что она шла на своём noctalia-qs, и проверить API на Quickshell 0.3.0.
- **ekremx25/quickshell** (MIT, около 190 QML) и **imiric/quickshell-niri** (MIT, примеры плюс плагин qml-niri): маленькие и читаемые адаптеры niri / Hyprland / Mango. Это хороший старт для «своего с нуля».
- **niri-island** (GPL-3): единственный в нужной эстетике и сразу под niri. Если копировать код, наша оболочка обязана стать GPL-3. Если лицензия dotfox этого не допускает, брать только идеи и вёрстку «на глаз».

**Только вдохновение (лицензия, композитор или рантайм мешают взять код):**
- Caelestia (GPL, Hyprland, quickshell-git): моушн панелей из рамки, дашборд.
- end-4 / iNiR (GPL, свои рантайм и обновлятор): набор функций, настройки с превью (iNiR).
- Serpantinum, Ambxst (AGPL): плотные панели настроек, острова. Копирование AGPL-кода переводит наш код под AGPL.
- MacShell, lickintosh: меню-бар и Control Center в стиле macOS (Hyprland-only).
- ashell, Wayle: как устроить меню-панели у бара и TOML-схему темы. Код на Rust, в QML не переносится.
- yami: строгая плотная типографика, русский как исходный язык, «одна палитра на все приложения».

Практический вывод для решения «Noctalia или свой Quickshell». Готовой базы «форкнул и получил macOS-строгость» нет. Реалистичный путь своей оболочки: стоковый Quickshell 0.3.x из backports, MIT-сервисы из DMS и legacy-v4 (niri IPC, уведомления, lock), свой UI-слой по `docs/ui-rules.md`, а визуальные решения смотреть у niri-island и MacShell. Это сходится с уже описанной в скилле миграцией по кусочкам (strangler-fig).

---

## 6. Картинки

Все файлы в `~/yt-notes/research/shells2026/img/qs/`, JPG не шире 1600 px, проверены просмотром.

| Файл | Что на картинке | Источник |
|---|---|---|
| qs-caelestia-1.jpg | Caelestia: дашборд выезжает из верхней рамки (погода, календарь, медиа), светлая кремовая M3-тема, слева вертикальный бар | кадр 2 с из README-видео github.com/user-attachments/assets/0840f496-575c-4ca6-83a8-87bb01a85c5f (caelestia-dots/shell) |
| qs-caelestia-2.jpg | Caelestia: тёмный лаунчер на ярких обоях | кадр 32 с того же видео |
| qs-caelestia-demo.mp4 | Caelestia: 12 с анимации панелей | то же видео, обрезано |
| qs-end4-1.jpg | end-4 illogical-impulse: тёмно-фиолетовая M3-тема, настройки, крупные часы | github.com/user-attachments/assets/5d4e7d07-d0b4-4406-a4c9-ed7ba90e3fe4 (end-4/dots-hyprland README) |
| qs-inir-1.jpg | iNiR, семейство Material: бар сверху, левая (виджеты, плеер) и правая (тумблеры, уведомления, календарь) боковые панели | raw.githubusercontent.com/snowarch/iNiR/main/docs/shots/readme-material.webp |
| qs-inir-2.jpg | iNiR, NiHiL: стеклянная панель с часами и календарём на светлых обоях | …/docs/shots/readme-nihil.webp |
| qs-inir-3.jpg | iNiR: окно Settings (тёмное, плотное) | …/docs/shots/readme-settings.webp |
| qs-serpantinum-1.jpg | Serpantinum: переключатель обоев веером | raw.githubusercontent.com/ilyamiro/serpantinum/master/docs/assets/previews/preview_1.png |
| qs-serpantinum-2.jpg | Serpantinum: тонкий нижний бар, плеер с текстом песни, контрибуционный граф GitHub — плотно, моно-шрифт | …/previews/preview_2.png |
| qs-serpantinum-3.jpg | Serpantinum: верхний бар и окно Settings → Wallpapers (тёмное, строгие списки, сайдбар) | …/previews/preview_3.png |
| qs-serpantinum-4.jpg | Serpantinum: виджеты-часы и таймер на картине | …/previews/preview_4.png |
| qs-ambxst-1.jpg | Ambxst: три «острова» сверху, справа колонка виджетов (календарь, погода, помодоро), снизу док | raw.githubusercontent.com/Axenide/Ambxst/main/assets/screenshots/2.png |
| qs-ambxst-2.jpg | Ambxst: светлая стеклянная тема с панелями | …/assets/screenshots/4.png |
| qs-niriisland-1.jpg | niri-island: 4 состояния macOS-подобной полосы (тосты, календарь с уведомлениями, Spotlight, плеер в «чёлке») | raw.githubusercontent.com/NiteChill/niri-island/main/docs/panels.png |
| qs-niriisland-2.jpg | niri-island: верхняя полоса целиком | …/docs/hero.png |
| qs-macshell-1.jpg | MacShell: меню-бар macOS сверху, Dock снизу, виджеты слева (Hyprland) | github.com/user-attachments/assets/600f75bc-b4d1-442d-bec5-41ee7dfa5023 (0-ss/MacShell) |
| qs-macshell-2.jpg | MacShell: стопка виджетов Tahoe (часы, календарь, погода, плеер) | github.com/user-attachments/assets/95f97669-3d3e-4859-965d-affcb1499f6a |
| qs-lickintosh-1.jpg | lickintosh: macOS-рабочий стол на Hyprland | github.com/user-attachments/assets/bba9e432-9503-44a3-b68d-7e639a09ac38 (kelian-4/lickintosh) |
| qs-ekremx25-1.jpg | ekremx25/quickshell: окно настроек поверх рабочего стола | кадр 14 с из github.com/user-attachments/assets/c32273fd-03a5-41d9-ab4e-100727b9591d |
| rs-ashell-1.jpg | ashell: полоса бара (островной вариант), 2880 px шириной | raw.githubusercontent.com/MalpenZibo/ashell/main/website/static/img/gallery/ashell.png |
| rs-ashell-2.jpg | ashell: settings-меню (батарея, звук, яркость, Wi-Fi, Bluetooth, VPN, idle) — плотное, но с синими M3-пилюлями | …/gallery/network-menu.png |
| rs-ashell-3.jpg | ashell: панель System Info (CPU, RAM, температура, сеть) | …/gallery/system-menu.png |
| rs-wayle-1.jpg | Wayle: ультраширокий экран, верхний бар и открытые панели (дашборд, медиа, уведомления, погода, сеть) | raw.githubusercontent.com/wayle-rs/wayle/master/assets/wayle-preview.png |
| rs-wayle-2.jpg | Wayle: GUI wayle-settings | …/assets/wayle-settings-preview.png |
| rs-yami-1.jpg | yami: пиксельная тема, русский интерфейс, лаунчер «программы», часы, календарь, сенсоры | raw.githubusercontent.com/Trendorin/yami/main/.github/assets/desktop-ru.png |
| rs-yami-2.jpg | yami: поповер звука от иконки бара (русский) | …/.github/assets/popup-sound-ru.png |
| stack-swaync-1.jpg | SwayNotificationCenter: панель с плеером, тумблерами и уведомлениями | github.com/user-attachments/assets/5993cbb2-a54d-4d1c-9289-b7e2b9d0a09f |
| stack-vicinae-1.jpg | Vicinae: Raycast-подобное окно поиска | raw.githubusercontent.com/vicinaehq/vicinae/main/extra/screenshot.png |
| stack-ironbar-1.jpg | ironbar: тема «desktop» (полоса) | f.jstanger.dev/github/ironbar/themes/desktop.png |
| stack-waybar-1.jpg | Waybar: полоса по умолчанию (1920×30) | raw.githubusercontent.com/alexays/waybar/master/preview-2.png |

Для DMS и Noctalia v5 картинки уже есть: `~/yt-notes/shells/dms-*.jpg`, `dms-demo.mp4`, `noctalia-*.jpg`, а также `research/shells2026/img/dux*` (другой отчёт).

---

## 7. Источники

- Quickshell: https://quickshell.org/about/ · зеркало https://github.com/quickshell-mirror/quickshell (v0.3.2, 08.10.2026)
- Debian madison: https://qa.debian.org/madison.php?package=quickshell&s=trixie,trixie-backports,sid&text=on (то же для waybar, sway-notification-center, mako-notifier, fuzzel, hyprlock, swaylock, yambar, dunst, hyprland, qt6-base, glibc, libgtk4-layer-shell0, rustc)
- Noctalia: https://github.com/noctalia-dev/noctalia (ветка legacy-v4)
- DMS: https://github.com/duxlabs-dev/dux-shell · https://duxlabs.dev/docs/dms/installation
- Caelestia: https://github.com/caelestia-dots/shell · KDE-порт https://github.com/caelestia-kde/caelestia
- end-4: https://github.com/end-4/dots-hyprland · iNiR: https://github.com/snowarch/iNiR, https://inir.space/docs/install/, https://github.com/snowarch/qs-rs
- Serpantinum: https://github.com/ilyamiro/serpantinum · https://serpantinum.dev/installation · https://serpantinum.dev/configure
- Ambxst: https://github.com/Axenide/Ambxst · https://axeni.de/ambxst ; Ax-Shell (архив): https://github.com/Axenide/Ax-Shell
- nucleus-shell https://github.com/nucleus-hq/nucleus-shell · ekremx25 https://github.com/ekremx25/quickshell · Quickshell-Island https://github.com/joonaskit/Quickshell-Dynamic-Island · niri-island https://github.com/NiteChill/niri-island · imiric https://github.com/imiric/quickshell-niri · MacShell https://github.com/0-ss/MacShell · lickintosh https://github.com/kelian-4/lickintosh · StatIndet https://github.com/StatIndet/quickshell · Tide Island https://github.com/enhaoswen/Tide-island
- AGS https://github.com/Aylur/ags · Astal https://github.com/Aylur/astal · HyprPanel https://github.com/Jas-SinghFSU/HyprPanel · matshell https://github.com/Neurarian/matshell · OkPanel https://github.com/JohnOberhauser/OkPanel → OkShell https://github.com/JohnOberhauser/OkShell · colorshell https://github.com/retrozinndev/colorshell
- Fabric https://github.com/Fabric-Development/fabric · Modus https://github.com/S4NKALP/Modus · ignis https://github.com/ignis-sh/ignis · Exo https://github.com/debuggyo/Exo · eww https://github.com/elkowar/eww
- Waybar https://github.com/Alexays/Waybar · swaync https://github.com/ErikReider/SwayNotificationCenter · mako https://github.com/emersion/mako · Walker https://github.com/abenz1267/walker · Vicinae https://github.com/vicinaehq/vicinae · anyrun https://github.com/anyrun-org/anyrun · hyprlock https://github.com/hyprwm/hyprlock · nwg-panel https://github.com/nwg-piotr/nwg-panel
- ashell https://github.com/MalpenZibo/ashell · https://malpenzibo.github.io/ashell/docs/installation · Wayle https://github.com/wayle-rs/wayle · https://wayle.app/guide/themes · ironbar https://github.com/JakeStanger/ironbar · sfwbar https://github.com/LBCrion/sfwbar · gBar https://github.com/scorpion-26/gBar · COSMIC https://github.com/pop-os/cosmic-panel
- yami https://github.com/Trendorin/yami · amane https://github.com/MystiaFin/amane · pleamar https://github.com/k4ditano/pleamar · Vitreus https://github.com/natepayn3/Vitreus · Prism https://github.com/Hellcat5011/Prism
- Обсуждения: r/niri «Noctalia vs DankMaterialShell» https://www.reddit.com/r/niri/comments/1sk6bvp/ · «iNiR (end-4 port)» https://www.reddit.com/r/niri/comments/1qkqyaq/ · «Minimalistic shell options» https://www.reddit.com/r/niri/comments/1qwfufm/ · r/unixporn Amane https://www.reddit.com/r/unixporn/comments/1wx69vv/

## Не проверено и оговорки

- На машине ничего не запускалось. Совместимость ashell .deb с trixie выведена только из символов GLIBC в бинаре (максимум 2.39). glibc у yami-.deb не смотрел.
- Пункт «вид» оценён по скриншотам авторов, а это всегда лучший ракурс.
- Fuzzel и yambar живут на Codeberg, их ★ и даты в таблице не указаны, версии взяты из Debian.

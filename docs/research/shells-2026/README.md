# Dux (DMS) и другие оболочки и окружения для Wayland с тайлингом — декабрь 2026

Вопрос Сёмы (backlog п. 92): насколько хорош Dux Modular Shell (duxlabs.dev, бывший DankMaterialShell)
по UI/UX, насколько он настраивается, придётся ли переделывать столько же, сколько в Noctalia, есть ли
нужные виджеты (особенно VPN и управление трафиком); плюс обзор других оболочек и окружений для Wayland
с тайлингом.

Ничего не ставилось; всё по документации, исходникам (GitHub API, master `a798854`), индексам пакетов
(OBS, madison) и issue-трекерам. Полные отчёты со ссылками — рядом:

| Файл | Что |
|---|---|
| `dux-ux.md` | Dux: вид, конфиг, функции, ✔/✘ по каждому нашему правилу, сколько переделывать |
| `dux-network-vpn.md` | сеть/VPN/трафик в Dux, Noctalia и других против нашего стека (mihomo, 2× NetBird, AmneziaWG, kill switch) |
| `shells-landscape.md` | 60+ готовых оболочек (Quickshell, AGS, Fabric, Rust, Waybar-стек) |
| `tiling-des.md` | окружения и композиторы с тайлингом (COSMIC, Plasma + скрипты, Hyprland, mango, Miracle, Pinnacle…) |
| `sheets/*.jpg` | пронумерованные листы скриншотов 1–51 (подписи на плитках) |

Исходные скриншоты (≈11 МБ, чужие) — на `ren` в `~/yt-notes/research/shells2026/img/`.

## Главное

1. **Dux** — v2.2.1 (18.12.2026), MIT, 9,5k ★, ~420 коммитов в месяц, пакет `dms` для Debian 13 в OBS
   `home:duxlabs-dev:dms`. Работает на собственном рантайме `dux-qt-runtime` (форк Quickshell), а не на
   `quickshell` из backports. Функций больше, чем у Noctalia (greeter, редактор сетевых профилей, 802.1X,
   Tailscale, монитор процессов, календарь, 449 плагинов).
2. **Вид — Material 3 Expressive.** Режимы «Classic» + «Dense» и своя палитра (`currentThemeName: "custom"` +
   `theme.json` с dark/light) смягчают, но плитки, слайдеры и табы остаются M3. Красный `error` для
   удаления — в 127 файлах.
3. **То же, что мы переделываем в Noctalia, в Dux тоже придётся делать:** отдельные поповеры у значков бара
   (Wi-Fi/звук/BT — только целый центр управления, проверено по `Modules/DBar/Widgets/`), уведомления «как
   macOS» (время и × на тосте зашиты), ряд круглых кнопок и отсчёт на блокировке, наши виджеты стола.
   Разница в форме: это **QML-плагины и QML-оверлей без компиляции** (`DMS_SHELL_DIR`), а не C++-патчи с
   20-минутной сборкой. Но API плагинов опирается на внутренние сервисы, которые меняются от релиза к релизу.
4. **Конфиг** — JSON `~/.config/dms/settings.json` + `config.d/*.json`, горячая перезагрузка, хранит только
   отличия. Окно настроек пишет прямо в тот файл, где лежит ключ (в том числе в наш из репо). По умолчанию
   matugen пишет цвета в GTK/Qt/ghostty/`niri/dms/*.kdl` — выключается `DMS_DISABLE_MATUGEN=1`.
5. **Русский ~75 %** (982 из 4021 строк пустые) — интерфейс будет смесью.
6. **Риск сейчас:** экран блокировки 2.2.x на niri 26.04 течёт по видеопамяти до OOM niri (#4705, #4756,
   открыты); обход — `"renderControlEnabled": false`.
7. **VPN и трафик:** обычная сеть у Dux сильная (NM по D-Bus). Но **ни одна оболочка не умеет наш стек**:
   встроенные индикаторы VPN у Dux и Noctalia видят только VPN-соединения NetworkManager → для AmneziaWG и
   TUN mihomo покажут «выключено». Плагины: Dux «Mihomo VPN» (без пароля API, порт 9090), «NetBird Status»
   (один экземпляр, без срока сессии); у Noctalia лучший — mihomo-control. Щит VPN + попап — свой код в
   любой оболочке (~500–900 строк QML поверх `netguard status --json`, `netbird-agent status --json`, REST
   mihomo). Трафик по программам честно видит только mihomo (`/connections`, metacubexd).
8. **Другие оболочки:** готовой, проходящей все правила (строго, Debian 13, текст в git, ru, niri+Hyprland),
   нет. Material/«райсы» под Arch+Hyprland (Caelestia, end-4, Ambxst), без Debian (Serpantinum), только
   бар (ashell, Wayle). macOS-вид — у молодых соло-проектов (niri-island, MacShell). База для своей
   оболочки: MIT-сервисы DMS и Noctalia `legacy-v4`, маленькие ekremx25/quickshell, imiric/quickshell-niri.
9. **Окружения:** per-workspace раскладки и правила «из коробки» есть только у Hyprland (0.55.2 в
   trixie-backports). COSMIC — лучшее готовое DE с тайлингом, но в Debian его нет (только неофициальный
   репо), «столов-задач» нет. Plasma 6.3 в trixie: Karousel (как niri, один монитор) и Krohnkite; Polonium и
   встроенные tiles требуют 6.4+. mango интересен (layout на тег), но в Debian нет и нужен wlroots 0.19.

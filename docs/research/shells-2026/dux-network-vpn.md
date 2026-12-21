# Dux (DMS) и сеть/VPN/трафик против стека Сёмы — исследование (2026-12-21)

Только чтение: доки, исходники (GitHub API), реестры плагинов. Ничего не ставилось. Проверить
на ноутбуке не вышло: `segfault` был недоступен (`No route to host`), поэтому всё, что касается
поведения на его машине, помечено «проверить».

Его стек, с которым сравниваю: NetworkManager (Wi-Fi/Ethernet) · mihomo TUN + правила + DNS, REST
`127.0.0.1:19090` с секретом, веб-панель **metacubexd** (в репо сейчас стоит она, а не zashboard:
`config/conf.d/mihomo/config.yaml` → `external-ui: /usr/local/share/metacubexd`) · выходы AmneziaWG
(`awg0`, не профиль NM) · `netguard` (своя таблица `inet netguard` + портал) · два NetBird (рабочий
на ядре `wt0`, домашний в netstack, без интерфейса) · Docker. Для щита уже есть готовый бэкенд:
`netguard status [--json]` выдаёт `normal | off | attention`, код причины и туннели
(`config/conf.d/netguard/netguard`, строки 13–14), и `netbird-agent status --json`.

---

## 1. Что умеет Dux Modular Shell с сетью из коробки

Версия: dux-shell `master` (push 2026-12-21, 9.4k★), доки 2.1/2.2 (релиз v2.2 вышел 2026-12-17).

### Бэкенд
- Сеть ведёт **Go-ядро `dms`** (`core/internal/server/network/`). Ядро говорит с демонами по
  **D-Bus** через библиотеку `Wifx/gonetworkmanager`. `nmcli` не нужен: его вызывают только для
  импорта VPN-файлов. Какой бэкенд взять, ядро решает само по тому, кто занял шину
  (`detect.go`): если есть NetworkManager, берётся он. Если его нет, по очереди пробуются
  ConnMan+iwd, iwd+systemd-networkd, iwd, networkd и wpa_supplicant.
  [detect.go](https://github.com/duxlabs-dev/dux-shell/blob/master/core/internal/server/network/detect.go)
- Ядро регистрируется в NM как **secret agent**: пароли Wi-Fi, 802.1X и VPN спрашивает окно DMS.
  [API.md](https://github.com/duxlabs-dev/dux-shell/blob/master/core/internal/server/network/API.md)
- Профили — обычные профили NM: изменения, сделанные в DMS, видны в `nmcli`, а сделанные в `nmcli` — в DMS.
  [docs/dms/network](https://duxlabs.dev/docs/dms/network)

### Wi-Fi и Ethernet (выше уровня Noctalia)
| Функция | Есть? | Где/источник |
|---|---|---|
| Список сетей, сигнал, вкл/выкл, обновление | ✅ | Control Center → Network, Settings → Network → Wi-Fi (скрин 01) |
| Окно пароля, повторный запрос при неверном пароле | ✅ | `WifiPasswordModal.qml`, `network.credentials` в API.md |
| Скрытые сети | ✅ | `network.wifi.connect {hidden, security}` |
| Enterprise 802.1X (PEAP/TTLS/TLS/PWD, CA, домен сервера), импорт eduroam `.eap-config` | ✅ | docs/dms/network → Security, eduroam |
| Забыть сеть, приоритет, закрепить, QR-код сети | ✅ | `wifi_saved.go`, `WifiQRCodeModal.qml`, скрин 01 (корзина/булавка) |
| Подробности: IP, интерфейс, сигнал; полный редактор профиля (IPv4/6, DNS включая DoT `dns+tls://`, MAC, metered, band, power saving) | ✅ | v2.2, скрин 02 |
| Ethernet: подключить/профили, 802.1X, cloned MAC, WoL | ✅ | docs/dms/network → Ethernet |
| Точка доступа + QR | ✅ | Settings → Network → Hotspot |
| **Captive portal**: проверка связности NM, кнопка «Log in to network» | ✅ | docs/dms/network → Connectivity checking |
| Режим «в самолёте» (rfkill), Bluetooth (bluez, свой pairing-агент, кодеки) | ✅ | `AirplaneModeTile.qml`, `core/internal/server/rfkill`, `BluetoothDetail.qml` (скрин 03) |
| Системный прокси (HTTP/SOCKS для GNOME/env) | ❌ | в коде есть только поля паролей прокси для VPN-плагинов NM |

### VPN
- Работает **только через NetworkManager**: `iwd` и `networkd` VPN не дают.
  [docs/dms/vpn](https://duxlabs.dev/docs/dms/vpn)
- Список, подключение и отключение, импорт и удаление есть в двух местах: Control Center → VPN
  и Settings → Network → VPN.
- Импорт из файла: OpenVPN, **WireGuard (`wg-quick .conf`, без плагина)**, vpnc, strongSwan, PPTP/L2TP,
  `openfortivpn`. Отдельно сделаны вход через браузер (SAML) для Fortinet и GlobalProtect и
  закрепление сертификатов. Можно создать профиль WireGuard с нуля и сгенерировать ключи
  (`network.wireguard.keys`), экспортировать профиль (`network.connection.export`).
- Виджет **VPN на баре** (`Modules/DBar/Widgets/Vpn.qml`): значок в двух состояниях, `vpn_lock`
  или `vpn_key_off`, левый клик открывает попап с профилями, правый включает/выключает. Состояние
  берётся из **активных соединений NM типа `vpn`/`wireguard`**
  ([backend_networkmanager_vpn.go](https://github.com/duxlabs-dev/dux-shell/blob/master/core/internal/server/network/backend_networkmanager_vpn.go), `ListActiveVPN`).
- **Встроенный Tailscale**: несколько аккаунтов с переключением, вход по `authUrl`, exit node,
  prefs, operator через polkit (`core/internal/server/tailscale`, API.md → `tailscale.*`).
  Это ровно то, что ему нужно для NetBird, но **NetBird в ядре нет** (поиск `netbird` по репо
  даёт 0 совпадений).
- AmneziaWG, mihomo, Clash, sing-box: **нет** (по `mihomo` 0 совпадений, `clash` встречается
  один раз, и то в комментарии про док).

### Трафик
- Виджет бара **Network speed monitor** показывает ↓/↑ по всем интерфейсам, прячется при
  скорости меньше 1 KB/s. [docs](https://duxlabs.dev/docs/2.1/dms/network-speed-monitor)
- Системный монитор (dgop) показывает графики по каждому интерфейсу: rx/tx, IP, MTU, байты с
  загрузки (`ProcessList/NetworkPane.qml`).
- **Трафик по процессам в dgop есть, но только TCP**: счётчики байт берутся из дампа сокетов
  ядра (`procextras.go`: `tcpCounters`, «UDP has no byte counters»). Значит, QUIC/HTTP3 и
  WireGuard в эти цифры не попадают. При TUN-mihomo счётчики приложений будут верными (их
  сокеты считают свои байты), но тот же трафик ещё раз всплывёт у процесса `mihomo`.
  [dux-gop/gops/procextras.go](https://github.com/duxlabs-dev/dux-gop/blob/master/gops/procextras.go)
- Отдельная страница **Firewall** (v2.2) работает только с **ufw и firewalld**
  (`core/internal/server/firewall/manager.go`). Голый nftables она не трогает. Без ufw/firewalld
  страница просто ничего не умеет.

### Будет ли Dux мешать его стеку
- **DNS / resolv.conf: не трогает.** Поиск `resolv.conf`/`nftables` по репо пуст. DNS меняется,
  только если вручную отредактировать DNS в профиле NM. systemd-resolved → mihomo остаются как есть.
- **nftables / kill switch: не трогает.** Firewall-модуль работает только с ufw/firewalld.
- Кнопка **Preference** (Settings → Network → Status) меняет метрики маршрутов NM (100/300), но
  только если её нажать. TUN-маршруты mihomo и `ip rule` netguard она не задевает (по докам).
- ⚠ **Риск, который надо проверить на машине:** `ListActiveVPN` не отсеивает «внешние»
  (external) соединения NM, а фильтр `nmConnFlagExternal` стоит только в общем редакторе
  профилей. Если NM видит `wt0` от NetBird как внешнее соединение типа `wireguard`, бар Dux
  покажет «VPN Connected • wt0», а правый клик попросит NM его деактивировать. Проверка:
  `nmcli -f NAME,TYPE,DEVICE,STATE,FLAGS connection show --active`. Если `wt0` там есть,
  виджет VPN от Dux на бар не ставить, или объявить `wt*` unmanaged.
- Встроенный значок VPN **показывает неправду для его схемы**: `awg0` (awg-quick) и TUN mihomo
  не являются профилями NM, поэтому бар покажет `vpn_key_off`, хотя трафик идёт через VPN.
  У Noctalia ровно та же проблема: у него стоит `vpn_status = "both"` в
  `noctalia/config.toml:112`, а этот режим тоже смотрит только на VPN-соединения NM.
- Secret agent может быть только один: Dux и Noctalia одновременно запускать нельзя, но
  это и так понятно.

---

## 2. Плагины Dux про сеть/VPN/прокси/трафик

Официальных плагинов в [dux-plugins](https://github.com/duxlabs-dev/dux-plugins) (14 штук,
106★) по сети нет. Реестр сообщества
[dux-plugin-registry](https://github.com/duxlabs-dev/dux-plugin-registry) содержит **449**
плагинов (каталог [duxlabs.dev/plugins](https://duxlabs.dev/plugins)), из них про сеть такие:

| Плагин | Репо | ★ | Последний коммит | Что делает | Для него |
|---|---|---|---|---|---|
| **Mihomo VPN** (korbash) | [korbash/mihomo-dms-widget](https://github.com/korbash/mihomo-dms-widget) `plugin/` | 2 | 2026-10-02 | Группы `Selector`, переключение узла, проверка задержки с историей, обновление HTTP-провайдеров, кнопка VPN = `mode: direct` ↔ `rule/global`, открыть MetaCubeXD (скрин 05) | ❌ как есть: API жёстко `http://127.0.0.1:9090` и **пустой secret** (README: `secret: ""`; `mihomo-dms`, строка 5). У него порт 19090 и есть секрет, значит нужен форк. Нет трафика, соединений и режима global в UI |
| **NetBird Status** (Dadangdut33) | [Dadangdut33/dms-plugins/NetbirdStatus](https://github.com/Dadangdut33/dms-plugins/tree/master/NetbirdStatus) | 16 | 2026-05-26 | Порт плагина Noctalia v4: статус, пиры, Copy IP / SSH / Ping, Connect/Disconnect, Admin Console (скрин 06) | 🟡 Один экземпляр NetBird (`netbird status --json`, `netbird up/down` без `--daemon-addr`). Нет срока сессии и SSO-входа. Два аккаунта не видит |
| **Proxy Traffic** (Lemon-mon-254) | [Lemon-mon-254/dms-proxy-traffic](https://github.com/Lemon-mon-254/dms-proxy-traffic) | 2 | 2026-12-04 | ↓/↑ и накопленный трафик прокси, история по дням, «приложения» через `ss` (скрин 07) | ❌ Считает только **порт прокси** (7890 и т.п.), а в TUN-режиме трафик через этот порт не идёт. `sudo setup-nftables.sh` создаёт **свою таблицу `inet proxy_stat`**, systemd-юнит и правило sudoers. С `inet netguard` не конфликтует (другая таблица), но это лишний root-след |
| **VPN Control** (schneipp) | [schneipp/dms-plugin-vpn-control](https://github.com/schneipp/dms-plugin-vpn-control) | 0 | 2026-09-23 | Переключатели VPN NM: OpenVPN, WireGuard (скрин 04) | ❌ Почти то же, что уже есть в ядре Dux |
| Clash Verge (smithyyang) | [smithyyang/dms-clash-verge-plugin](https://github.com/smithyyang/dms-clash-verge-plugin) | 1 | 2026-05-13 | Обзор и переключение для Clash Verge, только Hyprland | ❌ Clash Verge он отверг |
| Dankscale (dwright134) | [dwright134/dms-dankscale](https://github.com/dwright134/dms-dankscale) | 8 | 2026-12-03 | Полное управление Tailscale | — (как образец UI для NetBird) |
| Tailscale Dashboard (HotcocoaCanary) | [repo](https://github.com/HotcocoaCanary/Canary-DMS-TailscaleDashboard) | 1 | 2026-12-01 | Только чтение: пиры, графики трафика и задержек | — |
| Network Indicator (gemb0-0) | [gemb0-0/Network-Indicator](https://github.com/gemb0-0/Network-Indicator) | 3 | 2026-12-12 | Скорость ↓/↑ + расход за 30 дней по каждой сети, проверка связности | 🟡 Вместо встроенного speed monitor |
| Network Status (noahm-05) | [noahm-05/dms-net-status](https://github.com/noahm-05/dms-net-status) | 0 | 2026-10-21 | IP локальный / VPN / Tailscale, правый клик переключает | 🟡 Мелочь |
| IP Indicator (hthienloc) | [hthienloc/dms-plugins/ipIndicator](https://github.com/hthienloc/dms-plugins) | 53 | 2026-12-20 | Внешний IP, провайдер, страна | 🟡 Даёт ответ на «куда я сейчас выхожу», но через внешний сервис |
| DNS Switcher (JDKamalakar) | [repo](https://github.com/JDKamalakar/DMS-DNS_Switcher) | 3 | 2026-12-03 | Переключает системный DNS | ❌ DNS у него ведёт mihomo/resolved |
| EasyTier, Pangolin, ZeroTier, Mullvad, Proton, AdGuard VPN, WARP, Nipe (Tor) | см. реестр | 0–7 | 2026 | Свой клиент на каждый сервис | — не его сервисы |

Поиск по реестру и GitHub по словам `sing-box`, `v2ray`, `xray`, `throne`, `hiddify`, `amnezia`,
`netguard`/`kill switch` ничего не нашёл. **Плагина для AmneziaWG у Dux нет**, плагина под два
NetBird тоже нет.

---

## 3. То же для Noctalia v5 (для сравнения)

Поправка к исходной вводной: **встроенная сеть Noctalia v5 — это не только NetworkManager.**
В 5.8.0 (2026-12-14) есть бэкенды NM, **iwd** и **wpa_supplicant**, ModemManager, свой secret
agent и `vpn_auth_dialog` (`src/dbus/network/*`). Список VPN в Control Center → Network
состоит из VPN-соединений NM с кнопкой plug/plug-off
([network_tab.cpp](https://github.com/noctalia-dev/noctalia/blob/main/src/shell/control_center/tabs/network_tab.cpp)).
Виджет бара `network` с `vpn_status = replace|both|hidden` рисует щит по VPN-соединениям NM
([docs/user/bar/widgets/network.mdx](https://github.com/noctalia-dev/noctalia/blob/main/docs/user/bar/widgets/network.mdx)).

Плагины ([community-plugins](https://github.com/noctalia-dev/community-plugins), 209★; в
[official-plugins](https://github.com/noctalia-dev/official-plugins) сетевых нет). Пишутся на
**Luau**, не QML:

| Плагин | Версия | Коммит | Что делает | Для него |
|---|---|---|---|---|
| **mihomo-control** (`mdj2812/mihomo-control`, существует только в community-plugins) | 0.2.1 | 2026-10-26 | Живой график трафика, режим rule/global/direct, **Restart**, группы с задержками и Test all, число соединений + «закрыть все», **несколько контроллеров с host/port/secret/TLS**, ярлык режима в Control Center (скрин 08) | ✅ Ближе всех: поддерживает секрет, режим, выход и трафик. Списка соединений с процессами нет (только счётчик), про NetBird и AWG ничего не знает |
| vpn-manager (andrewdems) | 1.1.1 | 2026-12-09 | VPN из NM: импорт, автоподключение вне доверенных сетей, лаунчер `/vpn` (скрин 09) | ❌ Те же профили NM |
| proton-wireguard, noctaproton-vpn, mullvad, warp, openvpn3 | — | 2026-11/12 | Клиенты конкретных сервисов | — |
| tailscale, tailnet | 1.1.3 / 2.2.1 | 2026-11 | Управление Tailscale | — (образец UI) |
| sing-box-status | 1.1.0 | 2026-09-06 | Только «запущен ли sing-box» | ❌ |
| ruh-vpn | 0.1.1 | 2026-08-14 | Свой менеджер sing-box (VLESS/VMess/SS, правила, kill switch) | ❌ Это второй маршрутизатор, он бы конкурировал с mihomo |
| network-monitor, net-indicator, network-toolkit, network-control, dns-switcher, easytier, ip/geoip/link-ip/ping-monitor, speedtest-meter, ufw | — | 2026 | Скорость, порты, Wi-Fi/IP, DNS, пинги | 🟡 Мелочи; `ufw` и `dns-switcher` ему не подходят |
| **netbird** | 1.1.0 | — | Только в [legacy-v4-plugins](https://github.com/noctalia-dev/legacy-v4-plugins/tree/main/netbird) (QML, `minNoctaliaVersion 4.0.0`) | ❌ **Для v5 плагина NetBird нет** (это его автор портировал в Dux, см. §2) |

---

## 4. Другие оболочки (кратко)

| Оболочка | Сеть | VPN/прокси |
|---|---|---|
| **Caelestia** ([caelestia-dots/shell](https://github.com/caelestia-dots/shell), 13.8k★, живая) | Попап сети, страницы Nexus: добавить сеть, сохранённые сети, Ethernet; трафик (`networkusage.cpp`) | **Модель провайдеров** ([services/VPN.qml](https://github.com/caelestia-dots/shell/blob/main/services/VPN.qml)): адаптеры `wireguard` (wg-quick), `warp`, **`netbird`** (`netbird up --no-browser`, статус `--json`, `wt0`), `tailscale` + **свои команды connect/disconnect со статусом по наличию интерфейса**. Минус: одновременно выбран только один провайдер. По идее ближе всех к его «туннели из интерфейсов», но это Hyprland-дотфайлы |
| **end-4 illogical-impulse** ([dots-hyprland](https://github.com/end-4/dots-hyprland)) | Тоггл и диалог Wi-Fi | ❌ VPN нет (в `Network.qml` 0 совпадений) |
| **HyprPanel** | Меню Wi-Fi/Ethernet (Astal) | ❌; **репозиторий в архиве** |
| **Ax-Shell** | `services/network.py` | ❌; **репозиторий в архиве** |
| **nwg-shell / nwg-panel** | Своего сетевого модуля нет: executor-скрипты + трей (nm-applet) | ❌ |
| **COSMIC** ([cosmic-applet-network](https://github.com/pop-os/cosmic-applets/tree/master/cosmic-applet-network)) | Апплет NM | ✅ Раздел «VPN connections»: VPN-соединения NM и отдельная ветка для WireGuard, запрос секретов (`app.rs`: `known_vpns`, `PendingVpnAction::Wireguard`). mihomo нет |
| **KDE Plasma** ([plasma-nm](https://invent.kde.org/plasma/plasma-nm)) | Самый полный апплет NM | ✅ Все VPN-плагины NM, редактор WireGuard (`wireguardinterfacewidget.ui`), OpenVPN и т.д. Прокси, mihomo, NetBird нет |

Вывод по разделу: все оболочки показывают **VPN как профили NetworkManager**. Внешние
туннели (сделанные не через NM) умеет показывать только Caelestia, и то по одному провайдеру
за раз. **Ни одна оболочка не знает про mihomo из коробки.**

---

## 5. Отдельные GUI (для контекста)

| Инструмент | Что это | Debian 13 | С его стеком |
|---|---|---|---|
| **metacubexd** ([MetaCubeX/metacubexd](https://github.com/MetaCubeX/metacubexd), 4.9k★, v1.280.4, 2026-12-20) | Веб-панель mihomo: прокси, правила, логи, **соединения с процессами** | статика, раздаёт сам mihomo | ✅ Уже стоит (v1.278.1 в репо). Это его «окно трафика» |
| **zashboard** ([Zephyruso/zashboard](https://github.com/Zephyruso/zashboard), 3.8k★) | Веб-панель mihomo (скрин 10) | статика | ⚠ **Репозиторий в архиве** (архив после 2026-11-27, v3.30.0), онлайн-версия «Going offline soon». Хорошо, что в репо уже metacubexd |
| **Throne** ([throneproj/Throne](https://github.com/throneproj/Throne), 9.1k★, 1.4.7, 2026-12-17) | Qt-GUI на sing-box/Xray | ✅ свой `.deb`/APT | Это **второй маршрутизатор**, а не «пульт» к mihomo. Его kill switch режет NetBird, конфиг лежит в SQLite (подробно: `~/yt-notes/net-router/research.md`) |
| **Hiddify** ([hiddify/hiddify-app](https://github.com/hiddify/hiddify-app), 35k★, v5.9.15) | Flutter + sing-box | ⚠ В последнем релизе для Linux только **AppImage** | Тоже второй маршрутизатор. Правила только Proxy/Direct/Block, kill switch обещан в 6.0 |
| mihomo-party / **Clash Party**, GUI.for.Clash | Electron/Wails-обёртки над mihomo | deb/AppImage | ❌ Категория, которую он отверг |
| **Sniffnet** ([GyulyVGC/sniffnet](https://github.com/GyulyVGC/sniffnet), 44k★, v1.6.0) | iced (нативный Wayland), захват пакетов | ✅ `.deb` с GitHub, в Debian пакета нет | Показывает **программы** с 1.5.0 (#1056; фильтр Program на скрине 11). Но в TUN-схеме весь трафик на `wlo1` принадлежит `mihomo`. По приложениям видно только на интерфейсе TUN, и это нужно проверить |
| **bandwhich** (12k★) | TUI: трафик по процессам | только sid (0.23.1) | Та же оговорка про TUN. Консоль, не кнопка |
| **nethogs** (3.7k★) | TUI по процессам | ✅ trixie 0.8.8 | То же |
| **OpenSnitch** ([evilsocket/opensnitch](https://github.com/evilsocket/opensnitch), 14k★; Debian 1.6.9) | Интерактивный файрвол приложений (скрин 12) | ✅ trixie 1.6.9 | ⚠ Ставит **свои** правила NFQUEUE (iptables или nftables, свои таблицы и цепочки mangle/filter output) и **сам перезаливает их, если они пропали** («firewall rules changed, reloading»). Окна-вопросы для mihomo, netbird и docker. Свою таблицу netguard удаляет точечно (`delete table inet netguard`, не `flush ruleset`), поэтому прямой войны таблиц не будет. Но в TUN-схеме почти все исходящие соединения делает mihomo, и правила по приложениям теряют смысл |
| **Portmaster** ([safing/portmaster](https://github.com/safing/portmaster), 14.5k★, v2.2.9) | Файрвол приложений + свой DNS (скрин 13) | `.deb` с сайта | ❌ **Конфликт по конструкции**: хранит решения в **пакетных и conntrack-метках** и перехватывает DNS. FAQ прямо говорит, что софт, который сам использует метки, «will break each other» ([docs.safing.io/portmaster/faq](https://docs.safing.io/portmaster/faq), [#708](https://github.com/safing/portmaster/issues/708), [#445](https://github.com/safing/portmaster/issues/445)). А у него метки используют mihomo (`routing-mark`) и NetBird (`fwmark 0x1bd00`) |
| picosnitch ([elesiuta/picosnitch](https://github.com/elesiuta/picosnitch), 1k★) | Монитор трафика по приложениям на BPF, только наблюдает | нет в Debian (pip) | 🟡 Ничего не блокирует, с nft не спорит. Но у mihomo та же оговорка |

**Главное про «трафик по приложениям» в его схеме.** Надёжный источник один, сам mihomo:
`GET /connections` отдаёт каждое соединение с `metadata.process`/`processPath`, байтами
up/down и цепочкой выхода. У него уже включено `find-process-mode: strict`. `/traffic` даёт
общую скорость раз в секунду, `/proxies` и `PUT /proxies/{group}` переключают выход, `PATCH
/configs {mode}` меняет режим. Все запросы с `Authorization: Bearer <secret>`
([wiki.metacubex.one/en/api](https://wiki.metacubex.one/en/api/)). Sniffnet, OpenSnitch и
nethogs стоят «под» mihomo и видят mihomo вместо приложений.

---

## Таблица: функция → кто даёт

| Что ему нужно | Dux из коробки | Плагин Dux | Noctalia v5 (ядро/плагин) | Придётся писать самим |
|---|---|---|---|---|
| Wi-Fi-попап: тоггл, текущая сеть, список, «Настройки сети…» | ✅ (+ скрытые, 802.1X, забыть, QR, редактор) | — | ✅ ядро (NM/iwd/wpa) | Нет. Если нужен строго его минимальный вид, это перестилизация, не новая логика |
| Captive portal: кнопка «войти» | ✅ через проверку связности NM | — | 🟡 | Только связка с `netguard-portal`: под жёстким kill switch браузер без его хелпера портал не откроет |
| Bluetooth, airplane mode | ✅ | — | ✅ | — |
| Щит VPN, 3 состояния, по **реальному** состоянию (AWG + mihomo + kill switch) | ❌ (видит только VPN-соединения NM, покажет «off») | ❌ | ❌ (`vpn_status` тоже только NM) | **Да.** Бэкенд готов: `netguard status --json` |
| Туннели, найденные по существующим интерфейсам | ❌ | ❌ (Caelestia частично, но это другая оболочка) | ❌ | **Да** (берём туннели из `netguard status`) |
| Два NetBird, срок сессии, кнопка SSO-входа | ❌ (Tailscale есть, NetBird нет) | 🟡 NetBird Status: один экземпляр, без срока и входа | ❌ в v5 нет (только v4) | **Да** (через `netbird-agent status --json`) |
| Одна фраза о проблеме + одна кнопка-исправление | ❌ | ❌ | ❌ | **Да** |
| Переключить выход/группу mihomo | ❌ | 🟡 korbash: без секрета и порта, нужен форк | ✅ mihomo-control | Можно взять готовое (Noctalia) или форк/свой виджет (Dux) |
| Режим rule/global/direct | ❌ | 🟡 korbash: только direct ↔ прежний режим | ✅ mihomo-control | то же |
| Живой трафик (общий) | ✅ speed monitor (по интерфейсам) | ✅ Network Indicator | ✅ mihomo-control (график по mihomo) | — |
| Живые соединения / трафик по приложениям | 🟡 dgop: по процессам, только TCP, mihomo считается дважды | ❌ (Proxy Traffic в TUN не работает) | 🟡 mihomo-control: только счётчик и «закрыть все» | Открывать metacubexd (уже есть). Или свой список из `/connections` по процессам |
| AmneziaWG / VLESS / Hysteria2 | ❌ | ❌ | ❌ | Не в оболочке: это забота mihomo, оболочке нужен только статус выхода |
| Не ломать kill switch и DNS | ✅ не трогает nft/resolv | ⚠ Proxy Traffic добавляет свою nft-таблицу и sudoers | ✅ | — |

---

## Вывод

1. **Готового виджета, который управляет mihomo + NetBird + AmneziaWG так, как он задумал, нет
   ни в одной оболочке.** Есть куски: mihomo-control у Noctalia (лучший по mihomo),
   NetBird Status у Dux (слабый, один экземпляр), модель провайдеров у Caelestia. Логики
   «3 состояния + одна фраза + одна кнопка» нет нигде. Встроенные щиты VPN у Dux и у Noctalia
   смотрят только на VPN-соединения NetworkManager, поэтому для его схемы они **врут**
   (AWG и TUN не профили NM).
2. **Что Dux даёт сверх Noctalia по сети:** редактор профилей NM, 802.1X/eduroam, QR, точка
   доступа, кнопка captive portal, импорт и создание WireGuard, полный Tailscale и трафик по
   процессам в dgop (только TCP). Это «стандартная» сеть. Его задачу про VPN и трафик ничто из
   этого не закрывает. Конфликтов с его стеком Dux не создаёт: nftables и resolv.conf не
   трогает. Одно «проверить»: не показывает ли NM `wt0` как внешний WireGuard.
3. **Значит, щит VPN и попап остаются нашим кодом в любой оболочке.** Объём небольшой, потому
   что вся логика уже есть в `netguard`:
   - данные: `netguard status --json` (состояние, причина, туннели), `netbird-agent status --json`
     (оба NetBird, срок сессии, вход), REST mihomo (`/proxies`, `PUT /proxies/{g}`,
     `PATCH /configs`, `/traffic`, `/connections`);
   - **плагин Dux / свой Quickshell:** QML-плагин (bar pill + popout) примерно на **500–900
     строк QML** плюс строки ru/en. Сам он сетевой логики не содержит, только вызывает эти три
     источника через `Process`/`XMLHttpRequest`. Кнопки «исправить» и «войти» вызывают те же
     команды, что сейчас висят на уведомлениях;
   - **Noctalia:** тот же объём, но на Luau. В QML этот код потом не перенести;
   - **отдельная задача: секрет mihomo.** Сейчас он лежит в `/etc/mihomo/secret.env` (0600,
     root), и виджет от пользователя его не прочтёт. Нужен либо маленький мост от
     `netguard`/`sb` с узким набором действий (режим, выбор выхода), либо выдача секрета через
     брокер. Это меньше 100 строк, но решение по безопасности должен принять он.
4. **Что это значит для выбора оболочки:** плагин Dux пишется на **QML/Quickshell**, то есть
   тем же кодом, что пойдёт в «свой Quickshell». Виджет щита, написанный под Dux, перейдёт в
   свою оболочку почти без переписывания, а Luau-плагин Noctalia придётся переписать. Для
   выхода и режима mihomo на Noctalia уже сегодня можно поставить **mihomo-control**
   (поддерживает секрет и порт). У Dux аналог korbash придётся форкать ради секрета и порта.
5. Для «трафика по приложениям» новое ставить не нужно: правильный источник — `/connections`
   mihomo, и **metacubexd уже стоит**. zashboard ушёл в архив, переходить на него не надо.
   Portmaster исключён (конфликтует по меткам с mihomo и NetBird). OpenSnitch в TUN-схеме
   почти ничего полезного не даст.

---

## Картинки (`~/yt-notes/research/shells2026/img/dux-net/`)

| Файл | Что на нём, чьё |
|---|---|
| `01-dux-settings-network-wifi-vpn-v1.jpg` | Dux Settings → Network: бэкенд `networkmanager`, Wi-Fi со списком сетей (булавка/корзина), блок VPN с Import и профилями OpenVPN. Скрин из блога Dux v1 (dux-docs) |
| `02-dux-settings-connection-editor-v2.2.jpg` | Dux v2.2: редактор профиля Wi-Fi (Autoconnect, Priority, Metered, VPN при подключении, Hidden, Band, MAC, MTU). Блог v2.2 |
| `03-dux-control-center-tiles-v2.2.jpg` | Control Center Dux v2.2 в режиме правки: группа Network (Network, Bluetooth, Airplane mode, Tailscale), тайлы Wi-Fi/BT/Airplane |
| `04-dux-plugin-vpn-control-nm-schneipp.jpg` | Плагин Dux «VPN Control»: переключатели VPN из NM (OpenVPN, WireGuard) |
| `05-dux-plugin-mihomo-vpn-korbash.jpg` | Плагин Dux «Mihomo VPN» (korbash): тоггл, группа «International VPN» с узлами и задержками |
| `06-dux-plugin-netbird-status-dadangdut33.jpg` | Плагин Dux «NetBird Status»: пиры, Copy IP / SSH / Ping, Disconnect, Admin Console |
| `07-dux-plugin-proxy-traffic-nftables-lemon.jpg` | Плагин Dux «Proxy Traffic»: ↓/↑, итоги, домены и процессы (счётчики nftables на порту прокси) |
| `08-noctalia-plugin-mihomo-control-mdj2812.jpg` | Noctalia v5 «Mihomo Control» (превью из каталога): режим Rule, Restart, график трафика, 40 соединений |
| `09-noctalia-plugin-vpn-manager-andrewdems.jpg` | Noctalia v5 «VPN Manager» (превью): VPN из NM, OpenVPN/WireGuard, Add VPN |
| `10-zashboard-proxies-archived.jpg` | zashboard: страница прокси-групп (README). Репозиторий в архиве |
| `11-sniffnet-1.6-inspect-program-filter.jpg` | Sniffnet 1.6 Inspect: таблица соединений с фильтрами Country/Domain/ASN/**Program** |
| `12-opensnitch-prompt-and-stats.jpg` | OpenSnitch: окно-вопрос «Firefox ESR is connecting…» + статистика по процессам (README) |
| `13-portmaster-app-connections.jpg` | Portmaster: приложения, соединения Firefox, SPN (с сайта safing.io, интерфейс Windows) |

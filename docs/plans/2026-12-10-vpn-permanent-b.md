# VPN на постоянку, план B: DNS и выходы из Битвардена, «всегда VPN вкл», NetBird ×2

> **For agentic workers:** REQUIRED SUB-SKILL: superpowers:executing-plans. Spec:
> `docs/specs/2026-12-10-vpn-permanent-design.md` (§4.2, 4.4, 4.5, 4.9a). План A — `2026-12-10-vpn-permanent-a.md` (✅).

**Goal:** выход AmneziaWG и DNS Сёмы приходят из Битвардена через `make secrets`, после каждого старта mihomo VPN
включён, оба NetBird стоят в автозапуске (вход — Сёма через SSO, один раз).

**Architecture:** `mihomo-render` (Python stdlib, тесты) — три шага: `secrets` (при `make secrets`: `.conf` AmneziaWG →
провайдер выходов `/etc/mihomo/secret/vpn.yaml`, DNS → `/etc/mihomo/secret/dns.json`), `assemble` (при каждом старте
mihomo, `ExecStartPre=+`: репо-конфиг + секреты → `/run/mihomo/config.yaml` по строкам-меткам `@render:…`). Реестр
`netguard` берёт выходы и DNS из тех же файлов. NetBird: штатный юнит (рабочий) + свой `netbird-home.service`
(netstack, SOCKS 127.0.0.1:1081), вход — `sudo netbird-login work|home`.

## Global Constraints
- Всё, что из Битвардена, — только через `make secrets` (одно окно одобрения у Сёмы), на диск — root:mihomo 0640 /
  root 0600; значения не печатаются ни в лог, ни в чат.
- `make install` без секретов ничего не ломает: последние значения остаются; если их не было никогда (новая машина) —
  DNS публичный DoH, `Default` = DIRECT (иначе свежая установка без выходов осталась бы без зарубежного интернета),
  щит потом покажет «VPN не настроен» (план C).
- Есть хотя бы один выход → после каждого старта mihomo `Default` = VPN, `VPN-only` = VPN (решение Сёмы «всегда вкл»;
  «выкл» живёт до перезапуска mihomo).
- DNS задан → только он (строго), запросы идут через выход из поля `via`; российские домены — через Яндекс.
- Внутренний адрес выхода (`Address`) в реестр не попадает, только адрес сервера.

## Tasks
1. **`mihomo-render` + тесты** (`config/conf.d/mihomo/mihomo-render`, `tests/test_render.py`): `parse_awg(name, text)` —
   `[Interface]` PrivateKey/Address(v4→ip, v6→ipv6)/MTU, ключи Amnezia (Jc, Jmin, Jmax, S1–S4, H1–H4, I1–I5, J1–J3,
   Itime) → `amnezia-wg-option` в нижнем регистре (числа → int, диапазоны H — строкой), `[Peer]` PublicKey/
   PresharedKey/Endpoint(host:port, [v6]:port)/PersistentKeepalive; `DNS` и `AllowedIPs` игнорируются
   (`allowed-ips: [0.0.0.0/0]`); без PrivateKey/Peer/Endpoint — ошибка с именем записи, без значений.
   `assemble(base, dns, have_exits)` — замена строк с метками `@render:dns`, `@render:default`, `@render:vpn-only`.
2. **mihomo:** `config.yaml` — метки, `proxy-providers.vpn` (file), группа `VPN` = fallback по провайдеру + REJECT,
   `store-selected: false`; `setup.sh` зовёт `mihomo-render secrets` (переменные `MIHOMO_DNS_ADDRESS`,
   `MIHOMO_DNS_VIA`, `MIHOMO_EXIT_<ИМЯ>`) и создаёт пустой провайдер, если его нет; drop-in: `RuntimeDirectory=mihomo`,
   `ExecStartPre=+mihomo-render assemble`, `-f /run/mihomo/config.yaml`. `refs/vpn.refs` + записи в
   `secret-broker/items.toml` (`vpn-dns`, `awg-home`, `netbird-work`, `netbird-home`).
3. **netguard:** элементы `vpn:<имя>` (адрес сервера /32, если IP) и `dns` (адрес /32) из файлов секретов; тест.
4. **NetBird ×2:** `netbird.service` enabled+running; `netbird-home.service` (`NB_STATE_DIR=/var/lib/netbird-home`,
   `NB_USE_NETSTACK_MODE=true`, `NB_SOCKS5_LISTENER_ADDRESS=127.0.0.1`, `NB_SOCKS5_LISTENER_PORT=1081`, свой
   `--config`, `--daemon-addr unix:///var/run/netbird-home.sock`); `netbird/setup.sh` пишет адреса серверов в
   `/etc/netguard/netbird.env` (0600) из `NETBIRD_WORK_URL`/`NETBIRD_HOME_URL`; `netbird-login work|home` —
   `netbird up --management-url … [--daemon-addr … --wireguard-port 51821 --disable-dns]`, печатает ссылку SSO.
5. **Выкатка:** `deploy` → `deploy secrets` (Сёма одобряет окно) → проверки: выход в группе VPN живой,
   `curl https://ifconfig.me` = адрес VPS, `vpn-only` открывается, DNS идёт через туннель (0 пакетов :53 наружу,
   `dig` с `+trace` не нужен — счётчик nft), после `systemctl restart mihomo` `Default` = VPN; `ss -ltnp | grep 1081`
   → только 127.0.0.1; Сёма: `sudo netbird-login work`, `sudo netbird-login home` → `netbird status` Connected,
   kill switch не мешает (метка 0x1BD00), реестр видит `wt0`; перезагрузка — всё поднялось само.

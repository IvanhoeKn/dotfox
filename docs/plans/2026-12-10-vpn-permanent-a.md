# VPN на постоянку, план A: swap, реестр сетей, этап 2 из файлов, Docker под kill switch

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or
> superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** после перезагрузки `segfault` сам поднимает TUN mihomo, DNS через mihomo и жёсткий kill switch (с
Docker), исключения TUN и «локалка» kill switch берутся из живого реестра сетей, а не вписаны; есть swap.

**Architecture:** новый `netguard` (Python stdlib, как `netpool`) собирает живые сети (аплинк, маршруты `wt*`,
пул Docker), ищет конфликты по старшинству и пишет сгенерированные наборы: файл-провайдер исключений для mihomo
и nft-наборы kill switch. Системная служба-сторож пересобирает их на каждое изменение маршрутов. mihomo/resolved/
kill switch включены в файлах репо; адрес DNS-слушателя mihomo — одна переменная mise `[vars]`.

**Tech Stack:** mise bootstrap 2026.12.6 (`[vars]` + `template = true`), mihomo v1.19.34, nftables 1.1.3,
systemd 257, Python 3 stdlib + unittest, systemd-zram-generator 1.2.1.

**Spec:** `docs/specs/2026-12-10-vpn-permanent-design.md` (§4.1, 4.3, 4.10). Старый поэтапный план:
`docs/plans/2026-12-10-vpn-stack.md`.

**Что НЕ в этом плане** (следующие планы): B — DNS и выходы VPN из Битвардена, «всегда VPN вкл» после загрузки,
NetBird ×2 автостарт; C — `netguard status --json`, уведомления, вход в NetBird с одобрением, портал Wi-Fi;
D — переезд с донгла. ⚠️ «Всегда VPN вкл» нельзя включать раньше выходов VPN: без них группа VPN = REJECT и
весь зарубежный интернет закрыт — поэтому оно в плане B вместе с выходами.

## Global Constraints

- Ставим только через репо: правка на `ren` → коммит только своих путей (`git add <пути>`) →
  `scripts/agent/publish` → `scripts/agent/deploy` (или `deploy secrets`). Руками в `/etc` на `segfault` — только
  чтение/диагностика и команды `netguard-try`.
- Мои модули: `config/conf.d/{mihomo,netguard,netbird,network-manager,docker(сетевое),swap(новый)}`,
  `config/refs/vpn.refs`, `scripts/agent/deploy`. В `docs/backlog.md` — только строки 32–34, 36, 39, 43, 46, 59, 60,
  62, 71–74.
- Ни одного вписанного диапазона, который должен стыковаться с другими (пул Docker, исключения TUN, «локалка»
  kill switch). Допустимы константы протокола: loopback, link-local `169.254.0.0/16`/`fe80::/10`, multicast,
  broadcast, DHCP-порты, fake-ip `198.18.0.0/16` из конфига mihomo.
- mihomo не перезагружать через `PUT /configs` (баг #3255) — только `restart`.
- Любое включение, способное отрезать SSH, — под `sudo netguard-try arm 10` и с `confirm` только после проверки.
- SSH с `ren` приходит на `segfault` с `192.168.0.229` (NAT `torii`) — это подсеть аплинка, она обязана быть в
  «локалке» kill switch и в исключениях TUN **с первых секунд после поднятия Wi-Fi**.
- Перезагрузку `segfault` делать только после согласия Сёмы в чате (у него открыт сеанс).
- Тексты в репо и сообщения — по-русски.

## Review Focus

1. Реестр не запустился / упал → наборы пусты → SSH из локалки закрыт: юнит kill switch сам делает `netguard sync`
   при старте, сторож — `Restart=always`; тест: пустой реестр не роняет загрузку kill switch, `sync` без сети
   пишет пустые, но валидные файлы.
2. Wi-Fi сменил сеть (дом → кафе `10.0.0.0/24`): старая подсеть ушла из «локалки» и исключений, новая пришла;
   тест в Task 3 на смену аплинка.
3. Два аплинка одновременно (донгл + `wlo1`, сейчас так и есть): обе подсети в «локалке»; тест в Task 3.
4. nft интервальный набор с пересекающимися элементами (`192.168.0.0/24` дважды от двух интерфейсов) — `nft -f`
   падает без `auto-merge`; тест рендера в Task 4 и `nft -c` в namespace.
5. mihomo стартует раньше, чем появился файл исключений, или файл пустой — mihomo не должен падать; проверка
   в Task 2 (спайк) и Task 5.

---

### Task 1: Swap — zram половина RAM + файл 16 ГБ

**Files:**
- Create: `config/conf.d/swap/mise.desktop.toml`
- Modify: `docs/backlog.md` (строка 39)

- [ ] **Step 1:** `mise.desktop.toml`: пакет `apt:systemd-zram-generator`; файл `/etc/systemd/zram-generator.conf`
  (`[zram0]`, `zram-size = ram / 2`, `compression-algorithm = zstd`, `swap-priority = 100`), `notify` не нужен;
  хук `post-packages`, идемпотентный: если `/swapfile` нет — `fallocate -l 16G` (ext4), `chmod 600`, `mkswap`;
  блок в `/etc/fstab` (`[bootstrap.files."/etc/fstab"]` с `block`, см. mise files.md «Keep a block») строкой
  `/swapfile none swap defaults,pri=10 0 0`; `swapon -a` и `systemctl start systemd-zram-setup@zram0` (`|| true` нет —
  ошибка должна быть видна). Шапка-комментарий: зачем, откат (`swapoff /swapfile; rm`; убрать слой).
- [ ] **Step 2:** `scripts/agent/publish`, `scripts/agent/deploy`; в логе нет ошибок хука.
- [ ] **Step 3: Verify** `ssh segfault 'swapon --show; zramctl; grep swapfile /etc/fstab'` — `/dev/zram0` prio 100
  размер ≈7.6G, `/swapfile` 16G prio 10. Повторный `deploy` ничего не меняет (`make check` без изменений swap).
- [ ] **Step 4:** backlog п. 39 → ✅, коммит `feat(swap): zram (половина RAM, zstd) + файл 16 ГБ`.

### Task 2: Спайк в namespace на `segfault` — что умеет mihomo с исключениями и DNS для Docker

Одноразовый, без коммита кода. Результат — абзац в спеке §4.3/§4.1 (заменить «❓ Проверить спайком»).

- [ ] **Step 1:** на `segfault` в `/tmp/ng-spike`: `sudo ip netns add ngspike`, veth-пара в основной netns с NAT
  (или без выхода — достаточно локальных проверок), второй экземпляр mihomo (тот же бинарник, свой `-d`, свой
  порт API 29090, TUN `Spike`, `auto-redirect`, `route-exclude-address-set: [ex]`, `ex` — `type: file`,
  `behavior: ipcidr`, `format: text`).
- [ ] **Step 2: Вопрос 1:** дописать CIDR в файл `ex` → `PUT /providers/rules/ex` → появился ли он в nft-наборе
  mihomo (`nft list table inet mihomo` в netns) и в `ip rule`/маршрутах без перезапуска TUN? Пустой файл и
  отсутствующий файл при старте — mihomo стартует?
- [ ] **Step 3: Вопрос 2:** из netns-«контейнера» за bridge отправить DNS-запрос на адрес шлюза TUN (`tun.inet4-address`,
  по умолчанию первый адрес `198.18.0.1/30`) и на `198.18.0.2` — какой ответит через `dns-hijack`? Это и будет `"dns"`
  для `daemon.json` (вывести из конфига mihomo в Task 6).
- [ ] **Step 4:** убрать за собой (`ip netns del ngspike`, процесс mihomo, `/tmp/ng-spike`). Записать ответы в спеку,
  коммит `docs(vpn): спайк — exclude-set без перезапуска / DNS для Docker`.
  Если ответ на Вопрос 1 «нет» — в Task 5 изменение исключений = `systemctl restart mihomo` (kill switch держит).

### Task 3: `netguard` — реестр сетей и конфликты (чистая логика, TDD)

**Files:**
- Create: `config/conf.d/netguard/netguard` (исполняемый, `#!/usr/bin/python3 -I`)
- Create: `config/conf.d/netguard/tests/test_netguard.py`
- Create: `config/conf.d/netguard/tests/fixtures/` (вывод `ip -j route show table all`, `ip -j addr` для сценариев)

**Interfaces:**
- Produces (используют Task 4, 6 и план B/C):
  - `Element(id: str, kind: str, rank: int | None, nets: list[ipaddress.IPv4Network | IPv6Network])` —
    `kind ∈ {"uplink", "netbird", "vpn-exit", "dns", "docker"}`, `rank`: uplink 1, netbird:work 2, netbird:home 3,
    vpn-exit 4, docker `None` (не выключается — переезжает).
  - `collect_live(routes: list[dict], addrs: list[dict], docker_pool: IPv4Network | None) -> list[Element]` —
    аплинк = интерфейсы с маршрутом `default` (кроме `Meta`, `wt*`, `docker*`, `br-*`, `veth*`, `lo`), их
    подсети — из `addrs` (адрес/префикс, `scope global`); `netbird:<iface>` — подсеть интерфейса `wt*` + маршруты
    с `dev wt*`; docker — переданный пул.
  - `Conflict(a: str, b: str, cidr: str, disabled: str | None, move: str | None)`.
  - `find_conflicts(elements: list[Element]) -> list[Conflict]` — пересечение сетей двух элементов разных `id`;
    выключается элемент с большим `rank`; при равенстве — тот, чей `id` больше лексикографически (детерминизм);
    если один из них docker — `disabled=None`, `move="docker"`. Элементы `vpn-exit` сравниваются только по
    `nets` (= адрес сервера `/32`), не по внутреннему адресу туннеля.
  - `Sets(lan4: list[str], lan6: list[str], tun_exclude: list[str])`; `render_sets(elements, conflicts) -> Sets` —
    `lan*` = сети аплинков + пул Docker (без выключенных), `tun_exclude` = `lan` + сети `netbird:*` (кроме
    выключенных маршрутов). Списки отсортированы, без дублей (`ipaddress.collapse_addresses`).
- [ ] **Step 1: Тесты** (`python3 -m unittest discover -s config/conf.d/netguard/tests`), каждый — фикстура → assert:
  - `test_uplink_from_default_route`: дом (донгл `192.168.0.111/24` + `wlo1 192.168.0.207/24`, оба с default) →
    один элемент на интерфейс, `render_sets(...).lan4 == ["172.17.0.0/16", "192.168.0.0/24"]` при пуле `172.17.0.0/16`.
  - `test_uplink_changes_network`: та же машина в «кафе» `wlo1 10.0.0.23/24` → `lan4` содержит `10.0.0.0/24` и не
    содержит `192.168.0.0/24`.
  - `test_own_and_tun_devices_ignored`: маршруты `dev Meta`, `dev docker0`, `dev veth…`, `dev br-…` не дают элементов.
  - `test_netbird_routes_excluded_from_tun`: `wt0 100.92.1.5/16` + маршрут `10.20.0.0/16 dev wt0` →
    `tun_exclude ⊇ {"100.92.0.0/16", "10.20.0.0/16"}`, в `lan4` их нет.
  - `test_conflict_uplink_vs_netbird_route`: кафе `10.20.0.0/24` + маршрут wt0 `10.20.0.0/16` →
    `Conflict(a="uplink:wlo1", b="netbird:wt0", cidr="10.20.0.0/24", disabled="netbird:wt0", move=None)`, и
    `10.20.0.0/16` нет в `tun_exclude`.
  - `test_docker_moves_never_disabled`: пул `172.17.0.0/16` и маршрут wt0 `172.17.5.0/24` → `move="docker"`,
    `disabled=None`.
  - `test_vpn_exit_internal_address_not_conflict`: два `vpn-exit` с `nets=[server/32]` разных серверов — конфликтов нет
    (внутренние `10.8.1.0/24` в реестр не попадают).
  - `test_empty_state`: нет маршрутов вовсе → `Sets([], [], [])`, без исключений.
- [ ] **Step 2:** запустить — FAIL (нет модуля). Тест грузит файл без расширения через
  `importlib.machinery.SourceFileLoader("netguard", <путь>)`.
- [ ] **Step 3:** реализовать в `netguard` функции из Interfaces (без побочных эффектов).
- [ ] **Step 4:** тесты PASS.
- [ ] **Step 5:** коммит `feat(netguard): реестр сетей — аплинк, NetBird, Docker, конфликты по старшинству (тесты)`.

### Task 4: `netguard sync/watch` + kill switch с живыми наборами и цепочкой forward

**Files:**
- Modify: `config/conf.d/netguard/netguard` (команды), `killswitch.nft`, `netguard-killswitch.service`, `mise.vpn.toml`
- Create: `config/conf.d/netguard/netguard-watch.service`
- Modify: `config/conf.d/netguard/tests/test_netguard.py`

**Interfaces:**
- Consumes: Task 3 (`collect_live`, `find_conflicts`, `render_sets`).
- Produces:
  - `/run/netguard/exclude-cidr.txt` (строка = CIDR; mihomo rule-provider `netguard-exclude`), `/run/netguard/state.json`
    (`{"elements": [...], "conflicts": [...], "sets": {...}, "updated": "<ISO>"}`; план C расширит), файлы пишутся
    атомарно (tmp + rename), 0644.
  - `render_nft(sets: Sets) -> str` — одна транзакция: `flush set inet netguard lan4`, `add element … { … }`, то же
    `lan6`; пустой набор → только `flush`.
  - CLI: `netguard sync` (собрать, записать файлы, применить nft если таблица есть, обновить провайдер mihomo через
    API — пароль из `/etc/mihomo/secret.env`, как в `netguard-try`; если Task 2 сказал «нет» — `systemctl try-restart
    mihomo` только при изменении `tun_exclude`), `netguard watch` (`ip monitor route address` + антидребезг 2 с →
    `sync`), `netguard check` (печать конфликтов, код 1 если есть).
- [ ] **Step 1: Тесты:** `test_render_nft_empty` (только две строки `flush set`), `test_render_nft_overlap_merged`
  (`192.168.0.0/24` от двух интерфейсов → один элемент), `test_state_json_roundtrip`.
- [ ] **Step 2:** FAIL → реализовать → PASS.
- [ ] **Step 3: `killswitch.nft`:** вместо вписанных RFC 1918 — пустые наборы `lan4`/`lan6`
  (`flags interval; auto-merge`) + постоянный набор констант `const4 = {169.254.0.0/16, 224.0.0.0/4,
  255.255.255.255}`, `const6 = {fe80::/10, ff00::/8}`. Цепочка `output` — как сейчас, но `ip daddr @lan4`/`@const4`.
  **Новая** цепочка `forward` (`type filter hook forward priority filter; policy drop;`):
  `ct state established,related accept`; `iifname "lo" accept`; `oifname "Meta" accept`; `oifname "wt*" accept`;
  `meta l4proto {tcp,udp} th dport {53,853} jump blocked`; `ip daddr @lan4 accept`; `ip daddr @const4 accept`;
  `ip6 daddr @lan6 accept`; `jump blocked`. ⚠️ Docker ставит `ip filter FORWARD` с policy drop — наша цепочка
  отдельная (inet netguard), пакет должен пройти обе: проверить, что контейнер → интернет при живом mihomo работает.
- [ ] **Step 4: Юниты:** `netguard-killswitch.service` — `ExecStartPost=-/usr/local/sbin/netguard sync`;
  `netguard-watch.service` (system): `After=netguard-killswitch.service`, `ExecStart=/usr/local/sbin/netguard watch`,
  `Restart=always`, `RestartSec=2`, `WantedBy=multi-user.target`. В `mise.vpn.toml`: файл `/usr/local/sbin/netguard`
  (0755), юнит, `[bootstrap.services.netguard-watch] state="running" enabled=true`. Kill switch пока
  остаётся `stopped` (включает Task 7).
- [ ] **Step 5: Verify в namespace** (на `segfault`, как на этапе 2): `nft -c -f killswitch.nft`; загрузить таблицу
  в `ip netns`, выполнить `render_nft` с набором из двух пересекающихся подсетей — `nft -f` проходит; в основной
  системе `netguard sync` при включённом временном kill switch: `sudo nft list set inet netguard lan4` →
  `192.168.0.0/24` и пул Docker; SSH жив.
- [ ] **Step 6:** коммит `feat(netguard): sync/watch — живые наборы kill switch и исключения TUN; цепочка forward для Docker`.

### Task 5: mihomo, resolved, `netguard-try` — этап 2 в файлах

**Files:**
- Modify: `config/conf.d/mihomo/config.yaml`, `mise.vpn.toml`, `mihomo.service.conf`, `setup.sh`;
  `config/conf.d/netguard/netguard-try`, `mise.vpn.toml`; удалить `config/conf.d/mihomo/lists/{work,home}-cidr.example.txt`.
- Create: `config/conf.d/netguard/resolved-mihomo.conf` (шаблон drop-in resolved; слой vpn — без mihomo он не нужен)

**Interfaces:**
- Produces: mise `[vars] mihomo_dns_listen = "127.0.0.1:1053"` в `mihomo/mise.vpn.toml` — единственное место адреса.
  Используют: `config.yaml` (`dns.listen`), drop-in resolved (`DNS=`), `netguard-try` (читает его из
  `/etc/systemd/resolved.conf.d/60-mihomo.conf` или `/etc/mihomo/dotfiles.yaml`, а не вписывает).
- [ ] **Step 1: `config.yaml`** → шаблон (`template = true` у `[bootstrap.files."/etc/mihomo/dotfiles.yaml"]`):
  `dns.listen: {{ vars.mihomo_dns_listen }}`; `tun.enable: true`; `route-exclude-address` убрать целиком,
  `route-exclude-address-set: [netguard-exclude]`; rule-provider `netguard-exclude` (`type: file`, `behavior: ipcidr`,
  `format: text`, `path: /run/netguard/exclude-cidr.txt`); убрать провайдеры и правила `work-cidr`, `home-cidr`;
  `IP-CIDR,100.64.0.0/10,work-wt0` оставить (диапазон CGNAT NetBird — константа протокола). Шапку-комментарий
  обновить: этап 2 постоянный.
- [ ] **Step 2:** `mihomo.service.conf`: `SAFE_PATHS=/etc/mihomo:/usr/local/share/metacubexd:/run/netguard`;
  `After=netguard-killswitch.service` (файл исключений уже создан `ExecStartPost` kill switch). `setup.sh`: `LISTS`
  без `work-cidr home-cidr`; удалить их файлы в `/etc/mihomo/lists/`, если лежат.
- [ ] **Step 3:** `mihomo -t` на `ren` по распакованному `.deb` (рецепт `unshare -rn` из скилла) с отрендеренным
  конфигом и пустым `/run/netguard/exclude-cidr.txt` → `test is successful`.
- [ ] **Step 4: resolved:** в `netguard/mise.vpn.toml` файл `/etc/systemd/resolved.conf.d/60-mihomo.conf`
  (`template = true`, источник `resolved-mihomo.conf`): `[Resolve]`, `DNS={{ vars.mihomo_dns_listen }}`, `Domains=~.`;
  `notify = ["systemd-resolved"]` (restart).
- [ ] **Step 5: `netguard-try`:** убрать `dns-on`/`tun-on`/`ks-on` (теперь всё в файлах); оставить `arm [мин]`,
  `confirm`, `status`, `revert`. `revert` = временно снять защиту до перезагрузки: `systemctl stop
  netguard-killswitch`, `PATCH tun false`, drop-in `/run/systemd/resolved.conf.d/99-netguard-revert.conf` с пустыми
  `DNS=` и `Domains=` + restart resolved (проверить, что пустые значения сбрасывают глобальные — `resolvectl status`).
  `status` читает адрес DNS из drop-in. Справка в шапке обновлена.
- [ ] **Step 6:** коммит `feat(vpn): этап 2 в файлах — TUN включён, исключения из реестра, DNS-адрес одной переменной`.
  **Не деплоить** до Task 7.

### Task 6: Docker — пул и DNS из реестра

**Files:**
- Modify: `config/conf.d/docker/netpool`, `config/conf.d/docker/mise.desktop.toml` (шапка-комментарий)

**Interfaces:**
- Consumes: `/run/netguard/state.json` (Task 4) — занятые сети = все `elements[].nets`, кроме `kind == "docker"`;
  нет файла (машина без слоя vpn) — как сейчас, по живым маршрутам.
- Produces: `daemon.json` = `{"default-address-pools": [...], "dns": ["<адрес из Task 2>"]}`; адрес вычисляется из
  `/etc/mihomo/dotfiles.yaml` (`tun.inet4-address`, иначе первый хост `dns.fake-ip-range`… — как решил Task 2); нет
  конфига mihomo — ключа `dns` нет.
- [ ] **Step 1: Тесты** (`config/conf.d/docker/tests/test_netpool.py`): `test_reserved_from_state_json`,
  `test_render_with_dns` (`"dns": ["198.18.0.2"]` — значение по итогам Task 2), `test_no_mihomo_no_dns`.
- [ ] **Step 2:** FAIL → убрать `LIST_FILES`/`LOCAL_LISTS`, читать реестр; `render(pool, dns)` → PASS.
- [ ] **Step 3:** коммит `feat(docker): netpool — занятые сети из реестра netguard, DNS контейнеров через mihomo`.

### Task 7: Выкатка на `segfault`, проверка, перезагрузка

**Files:**
- Modify: `config/conf.d/netguard/mise.vpn.toml` (`[bootstrap.services.netguard-killswitch] state="running"
  enabled=true`, `on_change="restart"`), `scripts/agent/deploy` (убрать блок возврата kill switch и строку о нём в
  шапке), `docs/plans/2026-12-10-vpn-stack.md` (этап 2 — ✅ постоянный, ссылка на этот план), `docs/backlog.md`
  (п. 32, 34, 57-примечание Docker, 59, 60), скилл `linux-workstation-setup` → `references/networking-vpn.md`
  (убрать «временное состояние слетает при make install», добавить уроки).
- [ ] **Step 1:** перед деплоем на `segfault`: `sudo netguard-try arm 10` (взвести откат на всё время выкатки).
- [ ] **Step 2:** коммит + `scripts/agent/publish` + `scripts/agent/deploy`; лог без ошибок.
- [ ] **Step 3: Verify (всё по SSH, SSH жив):**
  - `systemctl is-enabled mihomo netguard-killswitch netguard-watch` → `enabled ×3`; `is-active` → `active ×3`;
  - `ip -br link show Meta`; `cat /run/netguard/exclude-cidr.txt` → `192.168.0.0/24` и пул Docker, без `172.16.0.0/12`;
  - `sudo nft list set inet netguard lan4` — то же; `resolvectl status` → `DNS Servers: 127.0.0.1:1053`, `~.`;
  - утечки DNS: временный счётчик `oifname != "lo" meta skuid != "mihomo" th dport {53,853}` (рецепт скилла), 5×
    `resolvectl query --cache=no` разных имён → 0 пакетов; удалить таблицу счётчика;
  - kill switch: `sudo systemctl stop mihomo` → `curl -m5 https://ya.ru` — отказ сразу; `ping -c1 192.168.0.1` идёт;
    из контейнера (`docker run --rm alpine wget -T5 -qO- https://ya.ru`) — отказ; `sudo systemctl start mihomo` → оба
    работают; из контейнера `nslookup example.com` → `198.18.x`, на :53 наружу 0 пакетов;
  - `netguard check` → код 0.
- [ ] **Step 4:** `sudo netguard-try confirm`.
- [ ] **Step 5: Перезагрузка** — спросить Сёму в чате; после согласия `sudo systemctl reboot`, ждать SSH ≤ 3 мин;
  повторить Step 3 без `stop mihomo` + `journalctl -b -u mihomo -u netguard-killswitch -u netguard-watch` без ошибок.
  SSH не вернулся за 5 мин → Сёма у ноутбука: `sudo systemctl disable --now netguard-killswitch` (это в отчёте заранее).
- [ ] **Step 6:** доки/backlog/скилл, коммит `feat(vpn): этап 2 постоянный — kill switch включён, deploy без временного возврата`,
  publish.

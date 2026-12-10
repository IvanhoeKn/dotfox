# План C: вход в NetBird по кнопке, данные щита, Wi-Fi со страницей входа

Спека: `docs/specs/2026-12-10-vpn-permanent-design.md` §4.6–4.8. Планы A и B закрыты (`…-a.md`, `…-b.md`).
Решение Сёмы (2026-12-10): в NetBird входим **только по кнопке**, консольный `netbird-login` не используем.

## Что умеет NetBird 0.85 сам (проверено по исходникам v0.85.0 и на segfault)

- Демон пускает обычного пользователя сессии (уровень «session holder», `client/internal/ipcauth/methods.go`):
  `netbird up --no-browser` без sudo печатает ссылку SSO (device flow Keycloak) и ждёт входа — проверено
  от `loom` на домашнем экземпляре 2026-12-10.
- Срок сессии: демон сам шлёт события за 10 и за 2 минуты до истечения (`sessionwatch/watcher.go`,
  `WarningLead`/`FinalWarningLead`), с метаданными `session_warning`, `session_expires_at`, `lead_minutes`;
  они видны в `netbird status --json` → `events`.
- Продление без разрыва туннеля: `netbird login --extend` (`RequestExtendAuthSession`/`WaitExtendAuthSession`).
- `netbird-ui` (трей) не запускаем: он управляет только одним экземпляром и показывает свои окна.

## C1. Вход в NetBird по кнопке (сейчас)

- `config/conf.d/netbird/instances.toml` → `/etc/netguard/netbird.toml`: экземпляры (`work`, `home`): сокет,
  ключ адреса сервера в `netbird.env`, флаги `up`. Список не вписан в код.
- `/etc/netguard/netbird.env` (адреса из Битвардена) — `0640 root:<группа Сёмы>`: агенту в сессии нужен адрес
  для первого `up`; это его собственный сервер, не секрет от него самого.
- `netbird-agent` (Python stdlib, `/usr/local/bin`), пользовательская служба `netbird-agent` в графической сессии:
  - `watch` — раз в 20 с `netbird status --json` по каждому экземпляру; переход в «нужен вход» или событие
    «сессия истекает» → **одно** уведомление с кнопкой «Войти» / «Продлить» (повтор — только при новом
    переходе); подключился — уведомление закрывается;
  - `login <id>` — то, что вызывает кнопка (и позже щит задачи 3): `up` или `login --extend`, ссылку — в
    открывашку: `sb web-login` (задача 1, когда появится) или браузер по умолчанию (`xdg-open`); замок на
    экземпляр, чтобы два нажатия не запускали два входа; не вышло — уведомление «Вход не завершён» с «Войти»;
  - `status --json` — состояние экземпляров для щита.
- Тексты ru/en по локали (`docs/ui-rules.md`), имена экземпляров — из переводов по id.
- Проверка: тесты логики (`netbird/tests/`), на машине — уведомление видно (скриншот), кнопка открывает
  страницу входа, после входа Сёмы — оба подключены, kill switch и mihomo им не мешают
  (`PROCESS-NAME,netbird,DIRECT`), домашняя сеть доступна через SOCKS 1081.

## C2. Данные щита и событие «щит покраснел»

- `netguard status --json` (схема §4.8): состояние `normal | off | attention`, причина кодом, действие,
  туннели (выходы VPN из API mihomo, NetBird из `netbird-agent status --json`), DNS, kill switch, портал,
  конфликты из реестра.
- Переход в `attention` → одно уведомление (`x-dotfox.vpn.attention`), выход из него — без уведомления.
- Отдельно (из плана B): `make secrets` проверяет, что mihomo действительно загрузил выход (иначе причина
  `exit_not_loaded`, а не тишина).

## C3. Wi-Fi со страницей входа (вариант B)

- Обнаружение, окно Firefox через отдельный прокси мимо TUN только пока «портал», эмуляция «кафе» в netns —
  по §4.7. Делается после C1–C2.

## Что сделано (2026-12-10)

- **C1** ✅ `netbird-agent` + пользовательская служба: уведомления «… ждёт входа» / «сессия заканчивается» с
  кнопкой, вход и продление через демон без sudo, ссылка — в `sb web-login` или браузер. Проверено: уведомления
  на экране, кнопка жива и из истории.
- **C2** ✅ `netguard status --json` (файл `/run/netguard/status.json`, пишет `netguard-watch` раз в 10 с; читать
  может любой), `netguard-notify`: одно уведомление `vpn.attention`, если красный держится 20 с. Выход «мёртв»
  только после своей перепроверки (первая проверка mihomo после старта давала ложный красный). Проверено:
  остановка mihomo → `attention — mihomo_down` → уведомление → норма.
- **C3** ✅ `netguard-portal` (служба, свой пользователь, `tun.exclude-uid`, набор `portal_if` в kill switch),
  проверка только когда VPN не достучаться, окно Firefox по кнопке «Войти в сеть», закрывается само. Эмуляция
  «кафе» (`netguard/tests/portal-emulation.sh`) пройдена; в настоящем кафе — при случае.

## Договорённость с задачей 3 (щит)

`/usr/local/sbin/netguard status --json` — печатает всегда (сбой или старый файл → `state: "unknown"`):

| Поле | Что |
|---|---|
| `state` | `normal` / `off` (Сёма выбрал «VPN выкл») / `attention` / `unknown` |
| `reason`, `reasons` | главная причина и все: `{code, args}`; коды — `mihomo_down`, `killswitch_off`, `portal`, `no_exits_configured`, `exit_not_loaded`, `no_exit`, `dns_unreachable`, `conflict` (`a`, `b`, `cidr`), `netbird_login` (`id`) |
| `action` | кнопка в поповере: `portal_login`, `netbird_login`, `open_settings` или `null` |
| `tunnels` | выходы VPN (`vpn:<имя>`, `state` up/down, `latency_ms`, `selected`) и NetBird (`netbird:<id>`, `state` up/connecting/login_required/down/unknown, `session_expires_at`) |
| `killswitch`, `dns.ok`, `portal`, `portal_login` | `hard`/`off`; DNS жив; страница входа в Wi-Fi и прокси окна |
| `conflicts` | пересечения из реестра |

Кнопки щита: вход в NetBird — `netbird-agent login <id>` (id без `netbird:`); «Войти в сеть» — пока через
уведомление (`netguard notify` открывает окно); отдельная команда для щита — по запросу задачи 3. Тексты — по
кодам, переводит щит (готовые ru/en есть в `netguard` → `TEXT`, можно взять оттуда).

## Зависимости

| Кто | Что | Пока нет |
|---|---|---|
| Задача 1 | `sb web-login --url <url> --for <кто>`: окно одобрения → логин, пароль, TOTP по origin страницы | браузер по умолчанию |
| Задача 3 | строка NetBird в поповере щита, кнопка вызывает `netbird-agent login <id>` | кнопка в уведомлении |
| Задача 4 | категория `x-dotfox.vpn.attention` в политике | `notify-send -c x-dotfox.vpn.attention` |

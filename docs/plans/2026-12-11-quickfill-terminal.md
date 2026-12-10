# Quick fill, часть 1: терминал — план

> **Для исполнителя:** superpowers:executing-plans (или subagent-driven-development), шаги — чекбоксы.

**Цель:** `ssh`/`sudo` в терминале ждут пароль → под баром подсказка «Пароль для {запись}» → Super+\\ или
клик → пароль вписан; следом код → «Код проверки для {запись}».

**Архитектура:** наблюдатель внутри `secret-brokerd` (фокус из niri, состояние pty из `/proc` + termios) →
подсказка — новая панель плагина Noctalia `dotfox/quick-fill` → ввод `wtype -` (значение через stdin).
Запись ищется по адресам записей в менеджере (`ssh://bastion`, `sudo://segfault`) через новый метод
бэкенда — Quick fill про Bitwarden не знает (п. 88).

**Стек:** Go 1.27 (модуль `config/conf.d/secret-broker/src`, только stdlib + BurntSushi/toml), Luau-плагин
Noctalia (plugin_api 43), niri IPC, wtype 0.4.

**Спек:** `docs/specs/2026-12-11-quickfill-design.md` (раздел «Терминал (цель 1)», «Общее»).

## Глобальные ограничения

- Значения секретов — только брокер → stdin `wtype`; не в argv, не в журнале, не в ответах `sb`.
- Строки UI — только `translations/{ru,en}.json`: `hint.password` = «Пароль для {item}» / «Password for
  {item}», `hint.code` = «Код проверки для {item}» / «Verification code for {item}». Другие языки → en.
- Цвета — роли палитры (`surface`, `outline_variant`, `on_surface`, `on_surface_variant`,
  `surface_container`), рамка как у панелей (правило «Слои», `docs/ui-rules.md`).
- Имя менеджера, значок — из `backend.Info` записи; слово «bitwarden» в новом коде только в драйвере.
- Программы — по **абсолютному пути exe** из `policy.toml [quickfill] programs`, не по имени процесса
  (свой бинарник `ssh` в папке агента подсказку не получит).
- Лучше не вписать, чем вписать не туда: перед вводом повторная проверка (то же окно в фокусе, тот же
  pid ждёт, эхо выключено); у Ghostty — ровно одна ждущая вкладка в окне и заголовок окна содержит её
  команду.
- Тесты — `scripts/sb-gotest.sh` скилла (`~/.hermes/cache/scratch/task1-go/gotest.sh`), gofmt — `gofmt.sh`.

## Review Focus

1. Неверный пароль: ssh спрашивает пароль повторно. Текст приглашения снаружи не виден, поэтому правило:
   у записи с кодом после вписанного нами пароля следующее приглашение того же процесса — «Код проверки»,
   следующее за ним — снова «Пароль»; у записи без кода — всегда «Пароль» (тест
   `TestCodeThenPasswordAgain`). Ошибётся только при неверном пароле у записи с кодом — один лишний шаг.
2. Фокус ушёл на 0,1 с до ввода (Alt+Tab сразу после Super+\\) — не вписывать (`TestFillRefusesOtherWindow`).
3. В окне Ghostty две вкладки, обе ждут пароль — подсказки нет (`TestTwoWaitingTabsNoHint`).
4. Сейф закрыт — подсказка не появляется; Super+\\ открывает менеджер (`open` бэкенда)
   (`TestLockedNoHint`).
5. `sudo` на машине, где адреса `sudo://<эта машина>` ни в одной записи нет — подсказки нет, Super+\\
   → `open` (`TestNoMatchingEntry`).

---

### Task 1: бэкенд отдаёт список записей с адресами

**Files:** modify `src/internal/backend/backend.go`, `bitwarden.go`, `selftest.go`; tests
`bitwarden_test.go`, `registry_test.go`.

**Interfaces — Produces:**
```go
type Entry struct {
    ID       string   // как адресовать в Get (target)
    Name     string   // имя записи как в менеджере
    Username string
    URIs     []string // адреса записи как есть: "ssh://bastion", "https://…"
    HasTOTP  bool
}
// в интерфейс Backend:
List(ctx context.Context) ([]Entry, error) // без значений; ErrLocked, если сейф закрыт
```

- [ ] Тест `TestBitwardenList`: фейк `bw serve` отдаёт `/list/object/items` с двумя логинами (один с
  `login.totp`, `login.uris=[{uri:"ssh://bastion"}]`) и одной заметкой (type 2) → 2 Entry, `HasTOTP`
  верный, заметки нет; при `locked` → `ErrLocked`.
- [ ] Тест `TestSelftestList`: одна Entry `{ID:"selftest", Name:"sb self-test", Username:"selftest",
  URIs:["sudo://sb-selftest"], HasTOTP:true}`.
- [ ] Реализация: Bitwarden — `GET /list/object/items` (кеш 30 с в драйвере, сброс при `ErrLocked`).
- [ ] Тесты проходят → коммит `feat(secret-broker): бэкенд отдаёт список записей с адресами`.

### Task 2: какая запись подходит команде

**Files:** create `src/internal/quickfill/match.go`, `match_test.go`.

**Interfaces — Produces:**
```go
type Target struct{ Scheme, Host, User string } // ssh://admin@bastion → {"ssh","bastion","admin"}
func TargetsFor(argv []string, exe string, hostname string, sshG func(host string) (map[string]string, error)) []Target
func Match(entries []backend.Entry, ts []Target) []backend.Entry
```

- [ ] Тесты таблицей: `ssh bastion` → Targets `ssh://bastion` и `ssh://<hostname из ssh -G>`;
  `ssh -p 2222 -l admin bastion` → user `admin`; `ssh admin@bastion uptime`; `sudo -i` → `sudo://segfault`
  (hostname машины); незнакомая программа → пусто. `Match`: хост без учёта регистра, `ssh://bastion`
  подходит к `ssh://admin@bastion` только если user совпадает или в адресе его нет; одна запись → 1.
- [ ] Реализация: разбор флагов ssh с аргументами (`-p -l -i -J -o -F -E -c -m -b -L -R -D -W -S -O -Q -w
  -B -e`), `ssh -G` даёт `hostname`/`user`.
- [ ] Коммит.

### Task 3: кто в терминале ждёт пароль

**Files:** create `src/internal/quickfill/tty.go`, `tty_test.go`.

**Interfaces — Produces:**
```go
type Waiting struct {
    TTY  string // /dev/pts/N
    PID  int    // процесс переднего плана, который ждёт
    Exe  string // абсолютный путь /proc/PID/exe
    Argv []string
    Start uint64 // starttime из /proc/PID/stat — отличает переиспользованный pid
}
type TTYState func(dev string) (echo, icanon bool, fgPgrp int, err error) // по умолчанию — ioctl
func WaitingUnder(procRoot string, rootPID int, st TTYState) []Waiting
```

- [ ] Тест `TestTTYStateReal`: открыть пару pty через `/dev/ptmx`, выключить ECHO на slave → `echo=false,
  icanon=true`.
- [ ] Тест `TestWaitingUnder` на поддельном `/proc` (дерево ghostty → zsh(pts/1) → ssh; zsh(pts/2) без
  ожидания): одна Waiting с pts/1 и exe `/usr/bin/ssh`.
- [ ] Реализация: потомки rootPID из `/proc/*/stat` (ppid), уникальные tty_nr → `/dev/pts/N`,
  `open(O_RDONLY|O_NOCTTY|O_NONBLOCK)`, `TCGETS`, `TIOCGPGRP`; ждёт = `!echo && icanon`; процесс — лидер
  группы переднего плана.
- [ ] Коммит.

### Task 4: наблюдатель и подсказка

**Files:** create `src/internal/quickfill/watcher.go`, `watcher_test.go`; modify
`src/internal/policy/policy.go` (+ тест), `config/conf.d/secret-broker/policy.toml`.

**Interfaces — Consumes:** Task 1–3. **Produces:**
```go
type Hint struct {
    ID       string // новый на каждое появление
    Key      string // ключ для ответа панели (как у окна одобрения)
    WindowID uint64
    Waiting  Waiting
    Entry    backend.Entry
    Scheme   string // бэкенд записи
    Field    string // "password" | "totp"
}
type Watcher struct { /* Focus func() (Window, error); Inspect…; Clock; Show/Hide func(Hint) */ }
func (w *Watcher) Tick(ctx context.Context)          // один опрос (250 мс снаружи)
func (w *Watcher) Current(windowID uint64) (Hint, bool)
```
`policy.toml`:
```toml
[quickfill]
programs = ["/usr/bin/ssh", "/usr/bin/sudo"]
terminals = ["com.mitchellh.ghostty", "kitty", "foot", "Alacritty"] # app_id окон-терминалов
open_hint = ["/usr/bin/noctalia", "msg", "panel-open", "dotfox/quick-fill:hint"]
close_hint = ["/usr/bin/noctalia", "msg", "panel-close", "dotfox/quick-fill:hint"]
type_command = ["/usr/bin/wtype", "-"]
```

- [ ] Тесты (фейковые фокус, инспектор, часы, Show/Hide): подсказка появляется для `/usr/bin/ssh` с одной
  подходящей записью; не появляется для `/tmp/x/ssh`, для окна не из `terminals`, при двух ждущих
  вкладках (Review 3), при закрытом сейфе (Review 4), без подходящей записи (Review 5); исчезает, когда
  ожидание кончилось или фокус ушёл; `TestCodeThenPasswordAgain` (Review 1: пароль → код → пароль, код
  только при `HasTOTP`); Ghostty: вписываем, только если заголовок окна содержит `argv[0]` и хост.
- [ ] Реализация, policy: `Quickfill` с неизвестными ключами — ошибка (как остальное).
- [ ] Коммит.

### Task 5: ввод по Super+\\ и по клику

**Files:** modify `src/internal/proto/proto.go`, `src/internal/broker/broker.go`, `src/cmd/sb/main.go`
(+ тесты); create `src/internal/quickfill/typer.go`.

**Interfaces — Produces:** ops `quickfill.show` (`id` → `{item, field, backend, backend_icon}`),
`quickfill.fill` (`id`, `key` — от панели; без id — «для окна в фокусе», от `sb fill`). Ответ `no_hint`,
если подсказки для окна в фокусе нет. CLI: `sb fill` (нет подсказки → запускает `open` бэкенда по
умолчанию: новый общий ключ `[backends.*] open = [...]`), `sb quickfill show|fill <id> <key>`.

- [ ] Тесты: `TestFillTypesValue` (фейковый Typer получил ровно значение + `\n`, в ответе значения нет,
  в журнале `requester=quick-fill` без значения); `TestFillRefusesOtherWindow` (Review 2);
  `TestFillRechecksEcho`; `TestFillFromAgentRefused` (peer без niri/noctalia в цепочке → `denied`);
  `TestSbFillFallsBackToOpen` (`no_hint` → запущена команда `open` бэкенда).
- [ ] Реализация: повторная проверка через Watcher → `backend.Get(Entry.ID, field)` → `type_command`,
  значение в stdin. Значения нет ни в каких логах.
- [ ] Коммит.

### Task 6: подсказка в Noctalia

**Files:** create `config/conf.d/secret-broker/noctalia/quick-fill/{plugin.toml,hint.luau,translations/ru.json,
translations/en.json}`; modify `config/conf.d/noctalia/config.toml` (`[plugins] enabled` +
`dotfox/quick-fill`, точечно).

- [ ] Панель `hint`: `position = "top"`, `layer = "overlay"`, `keyboard_focus = "none"`,
  `height = "content"`; одна строка: значок менеджера (`backend_icon`, нет — глиф `key`), текст шаблона
  (имя записи — полужирным), клавиша `Super \\` (роль `surface_container`, рамка `outline_variant`).
  Клик → `sb quickfill fill <id> <key>`, панель закрывается. Вид — как макет
  `~/yt-notes/research/secret-broker/quickfill/mock2/chips.jpg`.
- [ ] Проверка: `noctalia config validate`, снимок области подсказки на segfault в обеих темах, ru/en,
  сравнить с макетом элемент за элементом.
- [ ] Коммит.

### Task 7: клавиша и установка

**Files:** modify `config/conf.d/secret-broker/mise.desktop.toml` (`apt:wtype`, симлинк
`~/.config/niri/passwords.kdl` ← `secret-broker/passwords.kdl`), create
`config/conf.d/secret-broker/passwords.kdl` (`Mod+Backslash` → `sb fill`); modify
`config/conf.d/bitwarden/mise.desktop.toml` (убрать свой `passwords.kdl`), `policy.toml`
(`[backends.bitwarden] open = ["sh","-c","noctalia msg panel-open launcher /bw && sleep 0.15 && wtype ' '"]`),
`docs/plan.md` §6, `docs/backlog.md` п. 65/85, задача 3 — заметка про Super+\\.

- [ ] `niri validate`, deploy, перезапуск `dev.mise.secret-brokerd`.
- [ ] Живая проверка с Сёмой: `sudo -k; sudo true` (нужна запись с адресом `sudo://segfault`) и `ssh` на
  хост с паролем → подсказка, Super+\\, вошёл. Снимки подсказки (только её область).
- [ ] Коммит.

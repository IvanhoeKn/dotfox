# mise bootstrap / [dotfiles] для нескольких машин: сообщество, зрелость, риски

> Исследование на 2026-12-08 (последний релиз — 2026.12.5 от 2026-12-07). Источники: CHANGELOG и PR jdx/mise, GitHub Discussions/Issues, документация из `docs/` в main, HN, блоги. Ничего не устанавливалось.
> Оговорка: многие ответы jdx в Discussions помечены «AI-assisted — Tool: Claude Code/Codex» и опубликованы им как maintainer (иногда «with coder-jdx»). Я считаю их официальной позицией проекта, но короткие реплики «своими словами» встречаются реже.

## 0. Коротко

- `mise bootstrap` появился в 2026.6.6 (2026-06-13) как experimental, experimental-гейт сняли уже в 2026.7.4 — ядро bootstrap/dotfiles сейчас **stable**.[1][2][4]
- Почти всё, на чём строится твой дизайн, вышло в сентябре–ноябре 2026: conf.d-папки (2026.9.14), dotfile_groups (2026.10.3), apt sources (2026.10.9), env_sets (2026.11.1).[1]
- Темп огромный: с июня 115 релизов, 489 строк CHANGELOG в скоупах bootstrap/dotfiles/system/history.[50][1]
- Формальных `**breaking**` в bootstrap/dotfiles после стабилизации нет. Зато были переименования команд, депрекейт `config_roots` и смена рекомендуемого паттерна (подробности в §2).[1][7][28]
- Модель, которую закрепил jdx: bootstrap живёт только в global/system config. Модуль = config environment (файл или conf.d-папка). Машина выбирает env в `miserc.local.toml`, роли задаются через `env_sets`, комбинации — отдельным env. Новых условий/селекторов не будет.[22][26][25]

## 1. Хронология фич

| Фича | Версия (дата) | Что важно |
|---|---|---|
| `mise bootstrap` + `[system.files]` (вкл. `symlink-each`) | 2026.6.6 (06-13) | В PR прямо: «both experimental»; режим `symlink-each` был с первого дня.[2] |
| `[dotfiles]`, перенос `[system.*]` → `[bootstrap.*]` | 2026.6.6 | «No backwards compatibility is kept for unreleased experimental `[system.*]`…».[3] |
| systemd user units | 2026.6.7 | `[bootstrap.linux.systemd.units]`.[1] |
| **Снят experimental-гейт** с bootstrap и dotfiles | 2026.7.4 (07-09) | «Bootstrap and dotfiles are stable… work with `MISE_EXPERIMENTAL=0`».[4] |
| `dotfiles unapply`; команды сведены в `mise bootstrap dotfiles` | 2026.7.16 | Unapply stateless, по умолчанию консервативный.[10][33] |
| system services (systemd) | 2026.8.2 | `manage system services` #11688.[1] |
| `bootstrap remote`: `mise_env` на хост / установка mise на хост | 2026.8.10 / 2026.8.11 | `[bootstrap.remote].mise_env` и `--remote-env`.[12][1] |
| env-специфичные `conf.d/<name>.<env>.toml` | 2026.8.9 | После этого точки в именах фрагментов зарезервированы под env.[23] |
| dotfile `variants`: profile-источники / платформенные destination | 2026.8.15 / 2026.9.5 | «reconcile profile source switches», «platform-specific destination variants».[1] |
| `[bootstrap].config_roots` → **deprecated** | добавлен в авг., deprecated в 2026.9.4 | Удаление запланировано на 2027.3.3.[7][22] |
| Модули + `mise bootstrap unapply <module>` | 2026.9.13 | «remove module resources with unapply».[1] |
| **conf.d-папки** (`conf.d/<app>/mise.toml` + `mise.<env>.toml`) | 2026.9.14 | Папка является config root для своих файлов, может быть симлинком.[6] |
| **dotfile_groups** | 2026.10.3 | Выбор групп через `[bootstrap] dotfile_groups`, по умолчанию `symlink-each`.[8] |
| machine variant (`variants = [{ machine = true }]`) | 2026.10.5 | Своя версия tracked-файла на каждую машину.[9] |
| systemd units: `absent` + unapply | 2026.10.5 | #14139.[1] |
| **`[bootstrap.apt.sources]`** (deb822, Signed-By, PPA) | 2026.10.9 | PPA на Debian — no-op.[11][29] |
| `run0`/`doas` + `system_packages.elevate_with` | 2026.10.9 | #14351.[1][30] |
| `--config-dir`, Stow-пакеты с минимумом конфига | 2026.10.21 | #15025.[1][28] |
| **`env_sets`** + `mise bootstrap --save-env` | 2026.11.1 (11-04) | Закрыл discussion #15316.[5][24] |
| Предупреждения о ключах, которые dotfile-entry/hook не читает | 2026.11.9 | Раньше `env = "work"` на dotfile молча игнорировался.[1][26] |
| `remote exec` / `remote status` | 2026.11.16 | Записывает каждое apply по хостам.[1] |
| `conf.d/*.local.toml` грузятся вместе с другими local | 2026.12.4 | Свежее изменение порядка загрузки.[1] |

**Что сейчас experimental.** В списке experimental-фич (каждой с 2026.12.3 назначена версия пересмотра) есть только `bootstrap settings plugins` (пересмотр в 2027.12.0) и `age encryption` (2027.3.0). Ядро bootstrap/dotfiles/apt/services в этот список не входит.[13][14] В таблице top-level ключей `[bootstrap]`, `[dotfiles]`, `[dotfile_groups]` и `[history]` идут без пометки «(experimental)», в отличие от `[daemons]`, `[oci]` и `[deps]`.[15]

**Уже объявленные миграции, которые затронут твой репо:**
- `auto_env` станет `true` в 2027.6.0: файлы `mise.linux.toml` и подобные начнут грузиться сами. С 2026.12.0 mise об этом предупреждает.[16]
- `env_conf_d` станет `true` в 2027.8.10: точки в именах single-file фрагментов conf.d задепрекейчены, суффикс после первой точки будет означать env. conf.d-**папок** эта миграция не касается.[16][15]
- `config_roots` удалят в 2027.3.3.[7]

## 2. Темп и характер изменений

- В июне–декабре 2026 вышло 115 релизов (июнь 15, июль 16, август 17, сентябрь 19, октябрь 25, ноябрь 17, декабрь 6 на 07.12).[50]
- В CHANGELOG 489 записей со скоупом `(bootstrap)/(dotfiles)/(system)/(history)` в 97 релизах. По месяцам: июнь 29, июль 32, август 49, сентябрь 119, октябрь 133, ноябрь 100, декабрь 25 (на 07.12).[1]
- Формальные `**breaking**` за этот период касались только backend/npm/java/task (удаление ubi, provenance npm, Temurin по умолчанию), но не bootstrap/dotfiles.[1]
- Фактическая «текучка» поверхности:
  - Команды: `mise dotfiles` → `mise bootstrap dotfiles` (2026.7.16) → top-level алиас `mise dot` (2026.9.8) → `mise bootstrap dotfiles` скрыт из help (2026.10.5).[1]
  - `--from-git` добавлен в 2026.9.2 и удалён как deprecated в 2026.10.0. `generate bootstrap` переименован в `generate install-script` (2026.8.11). macOS-настройки переехали в `[bootstrap.settings.macos]` (2026.11.8).[1]
  - `config_roots` прожил около трёх недель до депрекейта. jdx: «I think `[bootstrap].config_roots` was premature».[22] И позже: «yeah it definitely wasn't obvious how to design it, i got it wrong the first time too».[23]
  - Рекомендуемый способ держать репо дотфайлов поменялся за месяц. Сначала jdx советовал self-link `"~/.config/mise/conf.d/dotfiles" = { source = ".", mode = "symlink" }`. Потом пришёл к «The recommended way to share global config is now to track the whole directory» и `--config-dir`.[28]
- Сторонний пользователь (ppat, август) писал: «`mise bootstrap` is roughly **eight weeks old**, its CLI reshaped materially within eight days of first shipping, and the published JSON schema already lags the binary».[45]
- Позиция jdx по breaking changes (HN, июнь, ещё до стабилизации): «ALL mise features are experimental until the design is finalized. I don't do breaking changes except in exceptional circumstances with a long procedure… That said, in practice I don't make them often».[41]
- Реакция на баги очень быстрая. Из 61 issue с bootstrap/dotfiles/dot в заголовке с 2026-06-01 закрыты 60; медиана от создания до закрытия ≈7 ч, p90 ≈24 ч (мой подсчёт по GitHub Search API).[49] Открыт ровно один — #16614 (см. §4).[34]

## 3. Что рекомендует maintainer (цитаты)

**Где живёт bootstrap.** «Bootstrap is machine-level configuration and should stay in global or system config; composing arbitrary independent roots creates unclear expectations about which sections participate, precedence, execution context, and ordering.»[22]

**Модули = config environments, лучше в виде conf.d-папок.** «Modules are the supported way to split machine setup across files without a single big file… they cover every section, including tools, packages, services and hooks.»[22] Для модулей на хост: «put each reusable module in a folder and select it per host with an environment… `docker/mise.docker.toml # loads only when the "docker" env is selected`».[23] Папка нужна затем, чтобы конфиг лежал рядом с файлами: «a folder inside `conf.d` is a config fragment, and the folder is the config root for its own files».[23]

**Различение машин (WSL/хосты).** «platform environments are `unix`, `linux`/`macos`/`windows`… so WSL2 is just `linux`. To tell them apart, select an explicit environment on the WSL machine, e.g. `env = ["wsl"]`… Explicit environments take precedence over platform ones.»[23] Для твоих двух ноутбуков то же самое: явный env (`nvidia`, `intel-only`) в `miserc.local.toml`, а не детект по железу.

**Комбинации (work+ssh, laptop+nvidia) — отдельный env, новых селекторов не будет.** «A combination gets its own file: `MISE_ENV=workstation,omarchy,workstation-omarchy`… You're right that this grows as a product of purposes and OSes. That's the cost of the model, and we'd rather pay it than grow a condition language across every section.»[26] Там же: «We're not adding more selectors. That means none on edits or hooks, and no merging of `dotfile_groups` lists.»[26]

**Dotfile `variants` с `profile`.** «a `profile` variant matches when its name is _anywhere_ in `MISE_ENV`, and an entry that matches no variant (with no `default`) is skipped».[26] Уточнение: «`profile` matches a whole entry of the `MISE_ENV` list, in any position. It isn't a substring match.»[26] Работает только для whole-file entries: на block/line-edit `variants` раньше игнорировались и ломали apply.[37]

**Профили/роли машин.** От отдельного концепта `[profiles]` jdx отказался: «I don't think we should add profiles, at least not now. It adds a lot…». Его совет: всё общее держать в базовом `config.toml` или в conf.d-папке без env-суффикса, модулями оставлять только опциональное. Как минимальный шаг он предложил «a named set of environments in the shared `miserc.toml`».[25] Из этого через неделю появился `env_sets`, автор запроса подтвердил: «It works well with mise 2026.11.1».[24] Компромисс jdx назвал сам: «an always-loaded folder can't be left off one machine or removed with `mise bootstrap unapply <module>`».[25]

**Новая машина.** `mise bootstrap --from <url> --from-dir ~/.dotfiles --config-dir mise -E workstation,work --save-env`, дальше `--update` без `-E`. Интерактивный prompt выбора ролей jdx делать не стал.[24][5]

**Стили дотфайлов.** «mise dotfiles support 3 main workflows: 1. chezmoi style… copy/template 2. stow style: symlink mode 3. mise style: tracking real files in place. I use a mix, but mise style is my preferred.»[44]

**Структура `[dotfiles]` закреплена.** На предложение собрать всё под `[dotfiles.entries]`/`[dotfiles.groups]` в будущем мажоре jdx ответил: «i think this is a poor design despite the breaking change» и «i have considered it, i have many reasons for this decision but i do not want to discuss it further».[27] Это сигнал, что разделение `[dotfiles]` / `[dotfile_groups]` трогать не планируют.

**Пример из сообщества (до conf.d-папок).** Пользователь делал per-host конфиг через `MISE_SYSTEM_CONFIG_DIR=~/.config/mise/hosts/$(hostname)` и симлинки `mise.<lang>.toml` в `hosts/<host>/conf.d`.[32] Это обходной путь; сейчас ту же задачу решают env + conf.d-папки.

## 4. Подводные камни для твоего дизайна (Debian/apt/sudo/services/dotfiles)

**apt**
- mise не удаляет ни пакеты, ни sources: «Deleting an entry leaves its file in place; delete `/etc/apt/sources.list.d/mise-<name>.sources` yourself», а для пакетов нужен `apt-get remove`.[18] `unapply` тоже только подсказывает, что сделать с пакетами и репозиториями.[17]
- Устаревшие списки пакетов на свежей системе после ISO валили весь bootstrap: «a single package it can't find fails the whole bootstrap before repos/dotfiles/tools run».[35] Исправлено в 2026.9.15: сейчас mise делает `apt-get update`, если `apt-get --simulate` падает.[1][18] Но один невалидный пакет по-прежнему ломает общую транзакцию `apt-get install`. Это мой вывод из того, что все пакеты идут одной командой, отдельно не проверял.
- Состояние «пакет уже переведён на объявленный source» хранится на пользователя: «running both `mise` and `sudo mise` can move a package one more time».[18] Запускай bootstrap от своего пользователя, не через `sudo mise`.
- `DEBIAN_FRONTEND=noninteractive` выставлен, но «A maintainer script that reads from the terminal directly can still prompt».[18]
- Для sources нужны `uris`, `key` и `fingerprint`. Ключ кладётся в `/etc/apt/keyrings/mise-<name>.gpg` и доверяется только этому репо.[11][18]

**sudo / повышение прав**
- mise вызывает `sudo` только при необходимости. `system_packages.sudo = false` запрещает это совсем, `system_packages.elevate_with` задаёт `run0`/`doas`.[19][48] Без TTY проверяется `sudo -n`; если не проходит, mise печатает команду для ручного запуска.[30]

**services**
- System services (systemd) только для Linux и требуют root. `unapply` их не трогает: «Other bootstrap sections, including system services, are outside unapply's scope».[17][19]
- Если удалить декларацию user-сервиса, он останется установленным: нужно `state = "absent"` или `mise bootstrap services remove`. Linger mise не включает (`sudo loginctl enable-linger $USER`).[19]

**unapply**
- План строится по декларациям, которые сейчас лежат на диске: «Deleting a module's file first leaves mise without the information it needs to remove its resources». Порядок такой: убрать модуль из `env`, сделать `unapply`, только потом удалять файл.[17]

**Слияние dotfiles между файлами/env**
- «A more local config file replaces an entry with the same target, including its variants.» Если локальная декларация невалидна или ни один её variant не подошёл, остаётся унаследованная.[20]
- Когда два модуля в одной директории объявляют один ключ, побеждает тот, что стоит в `env` позже.[17] conf.d-папки грузятся после single-file фрагментов, в алфавитном порядке, и **до** `config.toml` директории, так что `config.toml` их перекрывает.[15]
- **Ловушка для per-app модулей:** списки `[bootstrap] dotfile_groups` из разных файлов не сливаются, а заменяют друг друга. Пример из #15148: два conf.d-файла с `dotfile_groups = ["a"]` и `["b"]` дают в `mise dot status` только `b`.[26] jdx отказался это менять. Значит, выбирать группы нужно в одном месте (в env-файле роли), а не в каждой папке приложения.
- Ключ `env = "work"` на dotfile-entry или hook раньше молча игнорировался. С 2026.11.9 mise об этом предупреждает, но гейтинга по-прежнему нет.[26][1]
- Tracking-entries (`mode = "track"`) и `[history]` читаются только из global/system config.[21]

**Открытый баг, бьющий прямо в твою схему.** #16614 (открыт 2026-12-07, воспроизводится на 2026.12.5): если checkout дотфайлов прилинкован в `~/.config/mise/conf.d/…` и использует `symlink-each`, то `mise dot apply`, запущенный из другого каталога, чем в прошлый раз, **удаляет** все symlink-each-ссылки. Следующий запуск из того же каталога их возвращает. Обходной путь: «always run `mise dot apply` from the same directory».[34]

**Прочие недавние баги (все закрыты, но показывают класс проблем):**
- Первый apply dotfile-групп удалял уже существующие ссылки при миграции со Stow (исправлено в тот же день).[38]
- Сломанный TOML-коммит в общем конфиге не давал `mise bootstrap --update` подтянуть фикс, потому что падали все команды mise.[36] Вывод: проверять `mise.toml` в CI до push.
- `[bootstrap.groups]` падал с ENOENT на хостах с `sss` в `/etc/nsswitch.conf` (Ubuntu 26.04, 2026.12.1–12.2).[39]
- Парсинг вывода `snap list` ломался на французской локали.[40] С apt (`dpkg-query`) я такого не нашёл, но при `ru_RU` стоит держать это в голове.

**Конфликт имён модулей с платформенными env.** Модуль с именем `macos` или `linux` столкнётся с `auto_env`, который станет дефолтом в 2027.6.0. Совет jdx: «Rename the module (`macos-apps`, say)».[25][16]

## 5. Сравнения с chezmoi / stow / yadm / home-manager

- **jdx (блог).** У mise три модели. Отличие в том, «what happens after you edit a file»: в таблице у mise «Live files: Regular, Git history: Auto, Two-way sync: Auto», у chezmoi «Generated / On command / Manual», у Stow «Symlinks / External / External».[43] Автосинк в публичный репо он не советует: «Use a private repository».[43]
- **jdx про chezmoi (HN):** «chezmoi is a darling of the community and I highly recommend checking it out».[41] Про Nix как «единственное решение»: «how nix-pilled do you have to be to think that nix is the "only real solution" to dotfile managers?».[41] Про apt: bootstrap «dependency free», кроме системных менеджеров вроде apt-get и dnf, «which it calls under the hood».[41]
- **Плюсы по отзывам пользователей:**
  - Мигрировавший с chezmoi пишет, что mise «improves on Chezmoi» за счёт автотрекинга целых каталогов и автоматического двустороннего git-синка.[42]
  - Пользователь Omarchy: «The [bootstrap.packages] is something Chezmoi lacks».[44]
  - В ray-manaloto: у chezmoi нет `unapply`, «On this axis mise has **more** than chezmoi».[46]
  - Блогер со Stow: настройка «slightly more complex than just using Stow», но он доволен компромиссом.[47]
- **Минусы и пробелы:**
  - waynehoover перенёс 220 entries с chezmoi. Track-модель ему «genuinely nicer», но нашлись пробелы: нет preview объёма (оказалось, что `mise dot paths --preview` уже есть), права каталогов, nested git, нет hook после apply на первом adopt.[31]
  - ppat оставил chezmoi оркестратором: «lifecycle position — before/after dotfiles are written, on-content-change — is the one thing mise has no lever for», и «chezmoi's templating and secrets integration have no mise equivalent».[45]
  - Пользователь Stow (lhs-12) называет рекомендованный self-link через conf.d «a patch stitched together from three mechanisms».[28] Ещё он отмечает, что у chezmoi проблемы multi-env дизайна не чинятся из-за совместимости.[27]
- **home-manager:** структурного сравнения mise vs home-manager от jdx или пользователей я не нашёл. Есть только спор в HN-треде (Nix-сторонники против jdx).[41] Отдельных отчётов про опыт именно на Debian тоже не нашёл. Почти все отзывы — с macOS, Ubuntu или Arch/Omarchy.

## 6. Вывод для дотфайлов Сёмы

**Насколько стабильно.** Формально bootstrap и `[dotfiles]` стабильны с 2026.7.4.[4] Фичи, на которых держится твоя схема (env_sets, conf.d-папки, apt sources, dotfile_groups, unapply модулей), отсутствовали ещё 2–3 месяца назад. Каждую неделю выходят десятки исправлений, а рекомендуемые паттерны за осень менялись минимум дважды.[1][22][28] Строить можно, но считай это «stable API, молодой продукт». Баги закрывают за часы, но они есть, включая открытый #16614 ровно про `symlink-each` + checkout в conf.d.[49][34]

**Что пинить.**
- В каждом корневом `config.toml` поставь `min_version = { hard = "2026.11.1", soft = "<версия, на которой проверял, сейчас 2026.12.5>" }`. `hard` = `env_sets`, самая свежая фича из твоего дизайна. Синтаксис `hard`/`soft` из доки.[15][5]
- `min_version` ограничивает только снизу. Поэтому версию самого mise на машинах фиксируй в install-скрипте (например `MISE_VERSION=v2026.12.5`, как в репро #16513) и поднимай осознанно, читая CHANGELOG по `(bootstrap)` и `(dotfiles)`.[39][1] Это моя рекомендация, не jdx.
- Не используй `config_roots`. Не давай модулям имена `linux`/`macos`/`unix`. Для single-file conf.d-фрагментов используй дефисы, не точки. Либо сразу выставь `auto_env`/`env_conf_d` явно в `miserc.toml`.[7][16]

**Какие риски отслеживать.**
1. #16614: запускай `mise dot apply` и `mise bootstrap` всегда из одного места или не линкуй checkout в conf.d, пока баг не закрыт.[34]
2. Флипы дефолтов в 2027.6.0 (`auto_env`) и 2027.8.10 (`env_conf_d`).[16]
3. Нет удаления apt-пакетов и sources, system-services не покрыты unapply. Держи ручной чек-лист отката.[17][18]
4. `[bootstrap] dotfile_groups` не сливаются между файлами.[26]
5. Битый TOML в общем репо блокирует update. Нужен CI-линт (`mise config` / `mise bootstrap plan`) до push.[36]

**Паттерн, который считает правильным maintainer.**
- Bootstrap только в global config. База (`config.toml` и conf.d без env-суффикса) грузится всегда.[22][25]
- Опциональные куски — модули-env: `conf.d/<app>/mise.<env>.toml` или `config.<env>.toml`.[23][17]
- Машина выбирает env/роль в некоммитимом `miserc.local.toml`. Роли (`laptop-nvidia`, `laptop-intel`, `vm`) задаются через `[env_sets]` в общем `miserc.toml`, первый раз выбираются через `-E … --save-env`.[24][16]
- Сочетания ролей оформляются отдельным env-файлом (`mise.laptop-nvidia.toml`), whole-file dotfiles гейтятся `variants = [{ profile = "…" }]`. Отказ от модуля: `mise bootstrap unapply <env>`.[26][17]
- Твоя исходная схема (apt sources + services + `symlink-each` + env_sets + conf.d-папки + profile-variants + unapply) полностью совпадает с этой моделью. Две оговорки: выбирать `dotfile_groups` в одном месте и учитывать, что always-loaded папку нельзя выключить на одной машине или снять через `unapply`.[25][26]

## Sources

[1] https://github.com/jdx/mise/blob/main/CHANGELOG.md — mise CHANGELOG.md
[2] https://github.com/jdx/mise/pull/10365 — PR #10365 add mise bootstrap and [system.files]
[3] https://github.com/jdx/mise/pull/10376 — PR #10376 bootstrap: add dotfiles workflow
[4] https://github.com/jdx/mise/pull/10869 — PR #10869 stabilize bootstrap commands
[5] https://github.com/jdx/mise/pull/15327 — PR #15327 env_sets in miserc.toml
[6] https://github.com/jdx/mise/pull/13603 — PR #13603 conf.d folders as config fragments
[7] https://github.com/jdx/mise/pull/13010 — PR #13010 deprecate config root composition
[8] https://github.com/jdx/mise/pull/13945 — PR #13945 dotfile groups
[9] https://github.com/jdx/mise/pull/14062 — PR #14062 machine variant
[10] https://github.com/jdx/mise/pull/11437 — PR #11437 dotfiles unapply
[11] https://github.com/jdx/mise/pull/14306 — PR #14306 [bootstrap.apt.sources]
[12] https://github.com/jdx/mise/pull/12182 — PR #12182 forward config environments to remote hosts
[13] https://github.com/jdx/mise/pull/16452 — PR #16452 experimental features revisit versions
[14] https://github.com/jdx/mise/blob/main/crates/mise-config/src/experimental.rs — experimental.rs (list of experimental features)
[15] https://github.com/jdx/mise/blob/main/docs/configuration.md — docs: configuration.md (top-level keys, conf.d folders, min_version)
[16] https://github.com/jdx/mise/blob/main/docs/configuration/environments.md — docs: config environments (env_sets, env_conf_d, auto_env)
[17] https://github.com/jdx/mise/blob/main/docs/bootstrap/modules.md — docs: Machine modules / unapply
[18] https://github.com/jdx/mise/blob/main/docs/bootstrap/packages/apt.md — docs: apt packages and sources
[19] https://github.com/jdx/mise/blob/main/docs/bootstrap/services.md — docs: bootstrap services
[20] https://github.com/jdx/mise/blob/main/docs/dotfiles/reference.md — docs: dotfiles reference (variants, merging)
[21] https://github.com/jdx/mise/blob/main/docs/dotfiles.md — docs: dotfiles
[22] https://github.com/jdx/mise/discussions/12987 — Discussion #12987 config_roots follow-up
[23] https://github.com/jdx/mise/discussions/12120 — Discussion #12120 playbook-like automation
[24] https://github.com/jdx/mise/discussions/15316 — Discussion #15316 named sets of environments
[25] https://github.com/jdx/mise/discussions/15123 — Discussion #15123 machine profiles
[26] https://github.com/jdx/mise/discussions/15148 — Discussion #15148 conditional config for multiple envs
[27] https://github.com/jdx/mise/discussions/13934 — Discussion #13934 dotfiles UX from Stow user
[28] https://github.com/jdx/mise/discussions/14945 — Discussion #14945 bootstrapping from dotfiles repo
[29] https://github.com/jdx/mise/discussions/14290 — Discussion #14290 apt PPAs
[30] https://github.com/jdx/mise/discussions/14280 — Discussion #14280 run0/doas
[31] https://github.com/jdx/mise/discussions/13410 — Discussion #13410 six gaps migrating off chezmoi
[32] https://github.com/jdx/mise/discussions/10679 — Discussion #10679 multiple hosts showcase
[33] https://github.com/jdx/mise/discussions/11434 — Discussion #11434 dotfiles unapply
[34] https://github.com/jdx/mise/issues/16614 — Issue #16614 symlink-each links deleted (open)
[35] https://github.com/jdx/mise/issues/13653 — Issue #13653 apt-get update never runs
[36] https://github.com/jdx/mise/issues/15727 — Issue #15727 bootstrap --update broken TOML
[37] https://github.com/jdx/mise/issues/15726 — Issue #15726 variants on block/line edit
[38] https://github.com/jdx/mise/issues/14021 — Issue #14021 dotfile groups first apply deletes links
[39] https://github.com/jdx/mise/issues/16513 — Issue #16513 nsswitch sss ENOENT
[40] https://github.com/jdx/mise/issues/15515 — Issue #15515 snap French locale
[41] https://news.ycombinator.com/item?id=48588413 — HN: Migrating from GNU Stow to Chezmoi (jdxcode comments)
[42] https://news.ycombinator.com/item?id=49930189 — HN: Dotfiles – Mise-En-Place
[43] https://jdx.dev/posts/2026-09-07-dotfiles-that-save-themselves — jdx blog: Dotfiles That Save Themselves
[44] https://github.com/omacom/omarchy/discussions/3796 — Omarchy discussion #3796 dotfile tools
[45] https://github.com/ppat/dotfiles/issues/747 — ppat/dotfiles #747 mise bootstrap PoC
[46] https://github.com/ray-manaloto/dotfiles-legacy/issues/448 — ray-manaloto #448 chezmoi or mise bootstrap dotfiles
[47] https://blog.verybadfrags.com/posts/manage-dotfiles-with-mise — blog: Manage your dotfiles with mise
[48] https://github.com/jdx/mise/blob/main/settings.toml — mise settings.toml
[49] https://github.com/jdx/mise/issues?q=is%3Aissue%20created%3A%3E2026-06-01%20bootstrap%20OR%20dotfiles%20OR%20dot%20in%3Atitle — GitHub issue search: bootstrap/dotfiles issues since 2026-06-01
[50] https://github.com/jdx/mise/releases — mise releases

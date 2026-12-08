# mise bootstrap: как «по-мизовски» устроить один dotfiles-репозиторий на несколько машин

Исследование официальной документации mise (сайт mise.en.dev = mise.jdx.dev, исходники
`jdx/mise/docs/` ветки `main`), CHANGELOG и PR. Дата: 2026-12-08. Последний релиз на эту
дату: **2026.12.5** (2026-12-07, <https://github.com/jdx/mise/releases/tag/v2026.12.5>).
Живой сайт совпадает с `main`. Для проверки сравнил страницу modules,
<https://mise.en.dev/bootstrap/modules.html>.

Прочитаны целиком: bootstrap (overview), setup, from-repository, modules, remote, pull,
packages (index, apt), secrets, services, files, repos, accounts, shell, systemd, dotfiles
(overview, managed, groups, edits, history, sync, reference, encryption), configuration
(mise.toml, environments), templates, mise-lock + reference, settings.toml (ключи `env`,
`env_sets`, `auto_env`, `env_conf_d`, `experimental`, `lockfile`, `dotfiles.root`), сайдбар
`docs/.vitepress/sidebar.ts`, CHANGELOG.md, PR #10869, #12715, #13603, #15025, #15327, пост
jdx «Dotfiles That Save Themselves».

> Отдельной страницы «dotfiles/templates» в доках нет: шаблоны описаны в
> `dotfiles/managed#templates` и `/templates`. Отдельной bootstrap-страницы про hooks тоже нет:
> `[bootstrap.hooks]` описаны в `/bootstrap#hooks`. Страница `/hooks` про shell-хуки
> `[hooks]` (cd, enter), к настройке машины она не относится.

---

## 0. Коротко (TL;DR)

1. **Bootstrap и dotfiles стабильны: `experimental = true` не нужен.** `mise bootstrap`
   появился в **2026.6.6** (PR #10365). Экспериментальные флаги для bootstrap, его
   подкоманд и `mise dotfiles` сняли в **2026.7.4** (PR #10869: «remove experimental guards
   from mise bootstrap, bootstrap package subcommands, and dotfiles commands»).
   Экспериментальными остаются только settings-плагины, fnox-интеграция `[secrets]` и
   `mise oci`.
2. **Для твоего сценария (свой git-репо, правишь руками, ревьюишь diff, симлинки) в доках
   есть прямой рецепт** «Global config in another directory»: каталог mise лежит внутри
   dotfiles-чекаута, а `mise bootstrap --from <url> --from-dir <dir> --config-dir <subdir>`
   делает `~/.config/mise` ссылкой на него
   (<https://mise.en.dev/bootstrap/from-repository.html#global-config-elsewhere>, флаг
   появился в **2026.10.21**, PR #15025). Наш эскиз (`mise/` → `~/.config/mise`) ровно в
   парадигме.
3. **Машина выбирает слои через `env` в `~/.config/mise/miserc.local.toml`.** Именованные
   наборы задаются через `[env_sets]` в общем `miserc.toml` (с **2026.11.1**). На новой
   машине это делает `-E <set> --save-env`. По hostname mise слои **не** выбирает: в доках
   такого механизма нет, выбор всегда явный.
4. **Модули.** Канон в доках: опциональный модуль = файл окружения `config.<name>.toml`
   (<https://mise.en.dev/bootstrap/modules.html>). Если модулю нужны свои файлы-источники,
   доки прямо советуют **conf.d-папку** с `mise.toml` и `mise.<env>.toml` внутри. Папки
   появились в **2026.9.14** и заменили устаревший `[bootstrap].config_roots`.
   `dotfile_groups` сделаны под Stow-деревья. `variants` (`profile`, `os`) нужны для
   точечной развилки одной записи. Наш эскиз с `conf.d/<app>/` = идиоматичен.
5. **Удаление не полностью декларативно.** `mise bootstrap unapply <env>` снимает файлы,
   dotfiles, user-сервисы и systemd user units модуля. **apt-пакеты и apt-источники mise не
   удаляет никогда**, git-чекауты тоже. Чистить их надо руками.
6. **Lockfile.** Инструменты из глобального конфига лочит только `mise lock --global`.
   Файл пишется в `~/.config/mise/mise.lock`, а при нашей ссылке это `mise/mise.lock` в
   репозитории. Коммитим его.
7. **Секреты.** `[bootstrap.secrets]` объявляет только имя и env-переменную, значение
   приходит из окружения во время запуска. mise всё равно, откуда оно взялось («fnox, CI,
   shell»). Для 1Password: `op run … -- mise bootstrap` (это механизм 1Password, не mise).
   В шаблонах вместо `exec("op read …")` используем `secret(name=…)`.
8. **Будущие VM и серверы.** Самый документированный путь: на хосте выполнить ту же
   команду, что и на десктопе, но с другим `-E`. Для флота есть inventory
   `[bootstrap.remote.hosts]` с `mise_env` и `tags`, плюс pull mode. Но remote и pull
   ожидают «bootstrap project» (`mise.toml` в корне). Работу с раскладкой `--config-dir` в
   доках не нашёл, см. §6.

---

## 1. Версии и зрелость

| Что | Версия | Источник |
|---|---|---|
| `mise bootstrap` + декларативные файлы | 2026.6.6 (2026-06-13) | CHANGELOG, PR #10365 |
| Bootstrap и dotfiles выведены из experimental | **2026.7.4** (2026-07-09) | PR #10869 |
| env-специфичные conf.d-файлы (`tools.dev.toml`) | 2026.8.9 | PR #12151 |
| Форвард config environments на remote-хосты | 2026.8.10 | PR #12182 |
| Глобальный конфиг из git (`--from-git`, потом `--adopt`) | 2026.9.2 | PR #12715 |
| История и синхронизация dotfiles (`mise dot track`) | 2026.9.2 | PR #12918, пост jdx |
| `unapply` модулей, `.miserc.local.toml` | 2026.9.13 | PR #13441, #13440 |
| **conf.d-папки** (folder fragments) | **2026.9.14** | PR #13603 |
| **dotfile groups** | 2026.10.3 | PR #13945 |
| `[bootstrap.apt.sources]` | 2026.10.9 | PR #14306 |
| `--adopt <url>?ref=<branch>` | 2026.10.10 | PR #14400 |
| **`--config-dir`**, группы без таблиц | **2026.10.21** | PR #15025 |
| **`env_sets`** + `--save-env` | **2026.11.1** | PR #15327 |
| `{{ bootstrap.host }}`, inventory `vars` в шаблонах | 2026.11.15 | PR #16216 |
| `bootstrap remote status`, `exec`, controller hooks, pull mode | 2026.11.16 | CHANGELOG |

**Предстоящие смены поведения по умолчанию** (стоит зафиксировать явно уже сейчас):
- `auto_env` (платформенные окружения `unix`, `linux`, `linux-x64`) по умолчанию выключен.
  С **2027.6.0** включится. Начиная с 2026.12.0 mise предупреждает, если находит
  платформенный файл (<https://mise.en.dev/configuration/environments.html#rollout>).
- `env_conf_d`: env-суффиксы у **однофайловых** conf.d-фрагментов пока opt-in. По
  умолчанию это станет в **2027.8.10**. Точки в именах фрагментов устарели
  (<https://mise.en.dev/configuration/environments.html#conf-d-environments>). На папки это
  **не влияет**: «`mise.<env>.toml` files load for explicit config environments … and are
  not affected by the env_conf_d migration»
  (<https://mise.en.dev/configuration.html#conf-d-folders>).
- Старые имена частей bootstrap (`shell`, `defaults`, `systemd`…) удалят в **2027.10.4**
  (<https://mise.en.dev/bootstrap.html#how-it-runs>).

**Темп.** mise выпускает «several releases a week». Версии календарные, «numbers say
nothing about compatibility». Новые фичи могут прятаться за `experimental`, а устаревшее
удаляют примерно через 12 месяцев после предупреждения
(<https://mise.en.dev/releases.html#versioning>). Функциональность bootstrap моложе
полугода, и семантика ещё дорабатывается, поэтому в конфиг стоит поставить `min_version`
(<https://mise.en.dev/configuration.html#minimum-mise-version>). Если используешь общую
историю dotfiles, доки требуют одинаковую версию mise на всех машинах: «Run the same mise
release on every machine that shares a history»
(<https://mise.en.dev/dotfiles/sync.html#mixed-mise-versions>).

---

## 2. Ментальная модель: что задумали авторы

В доках **четыре способа** держать настройку машины в git. Они разведены явно:

| Вариант | Команда | Что такое репозиторий | Для кого (по докам) |
|---|---|---|---|
| A. **Setup repository** (история dotfiles) | `mise dot track …` + `mise dot origin set <url>`; новая машина: `mise bootstrap --adopt you/setup` | git-история, которой владеет mise (bare-репо в `~/.local/state/mise/history/repo.git`). Файлы живут на месте обычными файлами, watcher автокоммитит и синхронизирует | **«Recommended setup … If you are not sure where to start»** (<https://mise.en.dev/dotfiles.html#recommended-setup>) |
| B. **Глобальный конфиг = git-чекаут** | `mise bootstrap --adopt you/mise-config` | корень репо = `~/.config/mise` (`config.toml`, `config.work.toml`, `conf.d/`, `tasks/`) | <https://mise.en.dev/bootstrap/from-repository.html#global-mise-configuration> |
| C. **Свой dotfiles-чекаут, mise-конфиг внутри** | `mise bootstrap --from <url> --from-dir ~/.dotfiles --config-dir .config/mise` | обычный dotfiles-репо, в нём каталог mise, на который указывает ссылка `~/.config/mise` | **«If you keep a dotfiles checkout of your own instead»** (<https://mise.en.dev/bootstrap/from-repository.html#global-config-elsewhere>) |
| D. **Bootstrap project** | `mise bootstrap --from <url>` | `mise.toml` и файлы к нему, клон в `~/.local/share/mise/bootstrap-repo`, глобальный конфиг не трогается | «a team's workstation repository … that you apply but do not make your own configuration» (<https://mise.en.dev/bootstrap/from-repository.html#choose---from-or---adopt>) |

Ключевые цитаты:
- «Use `--from` for a setup project that stays apart from your own configuration, such as a
  team's workstation repository, and `--adopt` for a repository that becomes this machine's
  own configuration» (<https://mise.en.dev/bootstrap.html#starting-from-a-repository>).
- Про C: «From then on, `config.toml`, `config.<env>.toml`, `conf.d/`, and `miserc.toml` in
  that directory are your global config … `mise use -g`, `mise dot add`, and the other
  commands that write global config now write to the checkout, through the link. Commit
  their changes there.» Обновление: «`--update` fast-forwards the checkout that the link
  points into, then bootstraps from the new commit»
  (<https://mise.en.dev/bootstrap/from-repository.html#global-config-elsewhere>).
- Вариант A авторы рекламируют как третью модель после Stow и chezmoi: «automatic
  bidirectional syncing of the files I already edit, without symlinks»
  (<https://jdx.dev/posts/2026-09-07-dotfiles-that-save-themselves/>).

**Что подходит тебе.** Репо правится руками, ревьюится в git, нужны симлинки, будет на
GitHub. Значит **вариант C**: он описан в доках, и по нему же работает mokevnin/dotfiles
(`home/.config/mise/config.toml`; в комментарии его конфига: «`mise bootstrap --config-dir`
links ~/.config/mise to this directory»). Вариант A (watcher автокоммитит в отдельный
bare-репо) противоречит требованию «каждое изменение проходит review». Кроме того, доки
запрещают подключать origin к тому же репозиторию: «Give the origin a repository of its own.
Connecting your global config repository can put mise's history on its default branch…»
(<https://mise.en.dev/dotfiles/sync.html#origin-and-global-config>). Вариант B требует, чтобы
корень репо был `~/.config/mise`, и тогда конфиги остальных приложений лежали бы внутри
каталога mise. Вариант D держит конфиг вне глобального, и `mise use -g` писал бы мимо репо.

Локальную историю (`mode = "track"` без origin, или `track-local`) можно добавить позже
точечно, для файлов, которые переписывает приложение. Это совместимо с C, но не обязательно.

---

## 3. Как выбирается набор слоёв на машине

### 3.1 Механизм (только явный выбор)

- **Config environment** (окружение) — это дополнительный файл конфига, который грузится
  поверх базового. В глобальном каталоге он называется `config.<env>.toml`, в проекте
  `mise.<env>.toml`. Выбор: `-E a,b`, `MISE_ENV=a,b` или `env = [...]` в miserc (порядок
  приоритета именно такой). Внутри `mise.toml` выбрать окружение нельзя: «You cannot select
  an environment in mise.toml, because the selection decides which config files load»
  (<https://mise.en.dev/configuration/environments.html#select-environments>).
- **Порядок важен:** «When two selected environments set the same value in one directory,
  the last one wins»
  (<https://mise.en.dev/configuration/environments.html#select-environments>). Для модулей:
  «When two modules in the same directory declare the same key, the one listed later in env
  wins» (<https://mise.en.dev/bootstrap/modules.html#how-modules-combine>). Значит, в
  наборе слои идут **от общего к частному**, хост последним.
- **Выбор на машине.** Его пишут в `~/.config/mise/miserc.local.toml`, общий список
  кладут в `miserc.toml`: «Choose this machine's modules in miserc.local.toml … Its env list
  replaces any list in a shared miserc.toml, so put the setup every machine needs in the base
  config.toml, which always loads» (<https://mise.en.dev/bootstrap/modules.html#select-and-preview-modules>).
  Отсюда правило: **в общем `miserc.toml` ключ `env` не задаём**.
- **`env_sets`**: «When machines select several environments at once, name the groups in a
  shared miserc.toml with env_sets and select the names». Пример из доков, ближайший к
  «несколько машин / роли»:
  ```toml
  # miserc.toml
  [env_sets]
  server = ["server", "ssh", "pac"]
  workstation = ["workstation", "ssh", "pac", "raycast"]
  # ~/.config/mise/miserc.local.toml
  env = ["workstation"]
  ```
  Правила: набор раскрывается на один уровень и не может содержать другой набор; набор
  может включать окружение со своим же именем; дубль сохраняет первую позицию;
  `{{ mise_env }}` содержит уже раскрытый список
  (<https://mise.en.dev/configuration/environments.html#env-sets>). Наборы из нескольких
  miserc сливаются по имени (PR #15327).
- **`--save-env`**: «Save the environments of -E or MISE_ENV to miserc.local.toml, so later
  runs select them without -E» (<https://mise.en.dev/bootstrap.html#choose-what-runs>). В
  PR #15327 сценарий прописан прямо: «a new machine runs
  `mise bootstrap --from <url> -E workstation --save-env` and later
  `mise bootstrap --update` runs select the same sets».
- **`-E` на один запуск** «replaces the selection from miserc.local.toml for that run instead
  of adding to it» (<https://mise.en.dev/bootstrap/modules.html>).
- Вопрос `.local.toml` при общем каталоге в доках закрыт явно: «Files ending in .local.toml
  are never shared, so each machine can keep its own miserc.local.toml to choose its config
  environments, and config.local.toml for settings that only apply there»
  (<https://mise.en.dev/bootstrap/setup.html#share-your-setup-optional>). Это про setup
  repository; в нашем варианте C то же самое обеспечивает `.gitignore`.

### 3.2 Платформенные окружения (`auto_env`)

При `auto_env = true` активны `unix`, `linux` и `linux-x64`, а файлы вида
`config.linux.toml` и `mise.linux.toml` грузятся автоматически. Их приоритет ниже явно
выбранных окружений. В `{{ mise_env }}` и `MISE_ENV` они **не попадают**
(<https://mise.en.dev/configuration/environments.html#platform-environments>). У тебя все
машины на Linux, так что пользы нет. Рекомендация: явно поставить `auto_env = false` в
`miserc.toml` (это гасит предупреждение и не даёт поведению поменяться в 2027.6.0) и **не
называть свои окружения `linux`, `unix`, `linux-x64`**.

### 3.3 Hostname

- **Автовыбора окружения по hostname в доках нет.** В шаблонах miserc доступны только
  `env`, `os()`, `arch()`, `get_env()` и т. п.; `exec()` и `read_file()` недоступны
  (<https://mise.en.dev/templates.html#miserc-template-support>). Технически можно написать
  `env = ["{{ get_env(name='HOST', default='') }}"]`, но доки так не советуют, а `HOST` и
  `HOSTNAME` обычно не экспортируются. Поэтому **выбор явный** (miserc.local.toml или
  `--save-env`).
- Hostname доступен **внутри bootstrap-шаблонов**: `{{ bootstrap.host.hostname }}` и
  `{{ bootstrap.host.name }}`; при локальном запуске это «This machine's hostname»
  (<https://mise.en.dev/bootstrap/remote.html#per-host-values>).
- Для отслеживаемых (`track`) файлов есть `variants = [{ machine = true }]`. Имя
  потока = hostname + случайный суффикс, его можно задать через `[history] machine = "desk"`
  в `config.local.toml` (<https://mise.en.dev/dotfiles/history.html#machine-variants>). Это
  только для режима track.

### 3.4 Как называть и раскладывать слои

Готовой таксономии «железо / хост / фича» в доках нет. Из примеров видно:
- окружения называют по роли или фиче: `server`, `workstation`, `ssh`, `gpg`, `work`, `pac`,
  `raycast`, `mac-ci` (environments, modules, remote);
- наборы называют по роли (`server`, `workstation`), и набор может включать одноимённое
  окружение.

Что из этого следует для твоих слоёв:

| Слой | Пример | Чем является в mise |
|---|---|---|
| base | всё, что нужно **любой** машине, включая будущий сервер | `config.toml` + conf.d-папки с `mise.toml` («always loads») |
| роль | `desktop` (потом `server`) | окружение; в папках файлы `mise.desktop.toml` |
| железо | `intel-gpu`, `nvidia-hybrid` | окружение (модуль), часто только `mise.<env>.toml` |
| опция / контекст | `work` (рабочий NetBird-тенант, рабочий git email) | окружение-модуль |
| хост | `work-laptop`, `vivobook` | окружение, **последнее** в наборе; `config.<host>.toml` и/или `conf.d/<app>/mise.<host>.toml` |
| набор | `work-laptop = [...]` | `[env_sets]`; имя набора = имя хоста |

Имена окружений: буквы, цифры, `_`, `-`, `.`, начинаются с буквы или цифры (жёстко для
проектных miserc, <https://mise.en.dev/configuration.html#miserc>). **Точек избегай**: в
conf.d «the suffix after the first dot selects an environment». Дефисы безопасны:
`work-laptop`, `nvidia-hybrid`.

---

## 4. Модули: conf.d-папки, `config.<env>.toml`, dotfile_groups, variants

### 4.1 Что говорят доки

- **Определение модуля** = файл окружения: «A module is a config environment file that holds
  one piece of machine setup, such as SSH or GPG, with its packages, dotfiles, and services
  together… Keep shared setup in ~/.config/mise/config.toml and put each optional piece in a
  config.<name>.toml file beside it» (<https://mise.en.dev/bootstrap/modules.html#define-a-module>).
- **Модуль вместе с исходниками** = conf.d-папка: «Setup that should always load belongs in
  the base config or in a conf.d fragment without an environment suffix, such as
  conf.d/ssh.toml. **To keep a module together with its source files, use a conf.d folder.**
  Relative dotfile sources resolve inside the folder, and mise.<env>.toml files in it load
  only for that environment» (там же, «Combine modules»). Пример из доков:
  ```text
  ~/.config/mise/conf.d/ssh/
  ├── mise.toml          # always loaded; "~/.ssh/config" = "ssh_config"
  ├── mise.linux.toml    # when the linux environment is active
  └── ssh_config
  ```
- **Как устроены папки** (<https://mise.en.dev/configuration.html#conf-d-folders>):
  - папка является config root: относительные пути, `{{ config_root }}` и задачи относятся
    к ней; папка может быть симлинком;
  - читаются только `mise.toml`, `mise.local.toml`, `mise.<env>.toml` и
    `mise.<env>.local.toml`, без рекурсии; скрытые папки игнорируются;
  - порядок загрузки: после однофайловых фрагментов, по алфавиту, до `config.toml`
    каталога. Env-файлы папки занимают место `conf.d/<name>.<env>.toml`, то есть
    перекрывают базовые файлы;
  - история: папки пришли на смену устаревшему `[bootstrap].config_roots` (PR #13603:
    «People used `[bootstrap].config_roots` for this, which is deprecated (#13010)»).
- **`include` модули не заменяет**: в include-файле запрещены `[dotfiles]`, `[tasks]`,
  `[settings]` («machine sections such as [dotfiles] and [daemons]» вызывают ошибку,
  <https://mise.en.dev/configuration.html#include>).
- **dotfile_groups** — «a named directory tree of dotfiles, such as one per application or
  one per machine role» (<https://mise.en.dev/dotfiles/groups.html>). Особенности:
  - относительный `root` считается **от `dotfiles.root`**, а не от каталога конфига;
  - выбор идёт **одним списком** `[bootstrap] dotfile_groups`: «A more local config file's
    list replaces the others». Список заменяется, а не складывается, поэтому слоить его
    через окружения неудобно;
  - «Every declared group applies until you select some»;
  - у групп есть свой учёт осиротевших файлов: `mise dot apply --prune` и
    `mise dot unapply --group`.

  По таблице «Coming from GNU Stow» группы задуманы как замена Stow-пакетов. Под
  «env-модули с пакетами и сервисами» они не сделаны: в группе только файлы.
- **variants**: развилка **одной записи** по `os`, `profile` (выбранное окружение) или
  `default`; у отслеживаемых файлов ещё `machine`
  (<https://mise.en.dev/dotfiles/reference.html#variant-selectors>). Чтобы дать запись
  только при сочетании окружений: «To deploy a dotfile only while another module is also
  selected, give its entry a profile variant» (modules). Ограничения: «Block, line, and
  merge edits take no variants, and dotfile entries take no env key… To apply edits, hooks,
  or anything else only for a combination of environments, give the combination its own
  config file, such as mise.ssh-work.toml»
  (<https://mise.en.dev/dotfiles/managed.html#only-for-a-profile>). Когда что брать, доки
  говорят прямо: «Use variants when one entry needs a different target on each machine»
  (там же), а для целого набора записей под ОС использовать платформенный файл.
- У пакетов есть свой ключ `env`: `"apt:postgresql" = { env = ["server","ci"] }`
  (<https://mise.en.dev/bootstrap/packages/#by-config-environment>). Это ещё один способ
  точечного выбора без отдельного файла.
- **Где объявлять `[dotfiles]`** (<https://mise.en.dev/dotfiles.html#where-to-declare-dotfiles>):
  глобальный конфиг, «A conf.d folder next to the sources it uses. The folder can be a
  symlink into your dotfiles repository», либо `mise.toml` dotfiles-репо как проект.

### 4.2 Сравнение для твоего случая

| Инструмент | Когда брать | Минусы |
|---|---|---|
| **conf.d-папка `conf.d/<app>/`** | приложение со своими файлами: niri, ghostty, zsh, noctalia, firefox, 1password, netbird | на один `mise.toml` больше; `mise.toml` папки грузится всегда, поэтому для «только desktop» содержимое кладём в `mise.desktop.toml` |
| **`config.<env>.toml` в корне** | модуль без своих файлов: только пакеты, сервисы, `/etc`-файлы inline. Каноничный пример из доков | исходники лежали бы отдельно |
| **`[env_sets]`** | сборка «машина = список слоёв» | один уровень вложенности |
| **`variants = [{ profile = "work" }]`** | одна запись в «всегда загруженном» модуле, которая нужна только в одном окружении (например, `~/.config/git/work.inc`) | не работает для block/line/merge-правок и хуков |
| **`env = …` у пакета** | один пакет только для роли | только для `[bootstrap.packages]` |
| **dotfile_groups** | Stow-подобное дерево `home/` с выбором пакетов | список заменяется, root считается от `dotfiles.root`, нет пакетов и сервисов |
| **`mode = "template"` + `{{ mise_env }}`, `{{ bootstrap.host.* }}`** | один файл с мелкими различиями по машинам (email, тема, масштаб) | шаблон рендерится на каждом `status`/`diff`; `mise dot add` не захватывает правки обратно |

### 4.3 Как сливаются записи (закрывает открытый вопрос в plan.md)

- `[dotfiles]` сливаются **по пути назначения (target)**: «A more local config file replaces
  an entry with the same key, including its variants… If a more local declaration is
  invalid, or none of its variants matches this machine, the inherited entry stays active»
  (<https://mise.en.dev/dotfiles/reference.html#how-entries-combine>). Значит, запись с тем
  же target в `mise.work-laptop.toml` **заменяет** базовую целиком, а записи с другими
  target **добавляются**.
- `[tools]` сливаются по инструменту; `[env]` и `[vars]` по переменной
  (<https://mise.en.dev/configuration.html#merge-behavior-by-section>).
- `[bootstrap.files]`, `[bootstrap.services]`, `[bootstrap.repos]` и systemd units: «the most
  local declaration is used as a whole; mise does not merge keys across files» (files,
  services, systemd, repos).
- `[bootstrap.packages]`: «an entry with the same key in a more local file replaces the
  global one, including its version and state».
- `[bootstrap.hooks]` **складываются**: «Hooks from every config file are combined»
  (<https://mise.en.dev/bootstrap.html#hooks>). `[tasks.bootstrap]` один на всю машину,
  задачи сливаются по имени. Поэтому модульные шаги лучше делать хуками, а не
  bootstrap-задачей в каждом модуле.
- `[bootstrap.mise_shell_activate]`: побеждает самое локальное значение для каждого файла.
- Для `symlink-each` при смене окружения mise перенаправляет ссылки: «applying with the other
  environment … removes links that only the old source had, repoints shared paths»
  (<https://mise.en.dev/dotfiles/managed.html#modes>). Для `symlink`, `copy` и `template` при
  смене target: «Changing which target a machine selects does not remove the file deployed at
  the old one».

---

## 5. Как связать с репозиторием (раскладка C) — детали и ловушки

- Команда: `mise bootstrap --from <url> --from-dir ~/work/dotfiles --config-dir mise`.
  Условия: каталог `--config-dir` должен существовать в чекауте; `~/.config/mise` должен
  отсутствовать, быть пустым или уже быть этой ссылкой; путь относительный и не выходит за
  пределы чекаута (PR #15025). С `--dry-run` ссылка не создаётся.
- Если чекаут уже есть, его `origin` должен совпадать с переданным URL
  (<https://mise.en.dev/bootstrap/from-repository.html#a-bootstrap-project>). Поэтому
  клонируй по тому же URL (https), который передаёшь в `--from`, или запускай без `--from`.
- Файлы без `source` берутся из `dotfiles.root` (по умолчанию `~/.dotfiles`): «If you keep the
  checkout elsewhere, set dotfiles.root to it». Если все источники лежат в conf.d-папках и
  указаны относительно, `dotfiles.root` не нужен. Он может быть шаблоном, например
  `"{{ mise_config_dir }}/home"` (<https://mise.en.dev/templates.html#settings-templates>).
- `config_root` глобального конфига = `$HOME`, **а не репо**. У conf.d-папки это сама папка.
  Относительный `source` в `[dotfiles]` считается от каталога объявляющего файла
  (<https://mise.en.dev/dotfiles/managed.html#whole-file-entries>), а у `[bootstrap.files]`
  от каталога объявляющего файла (files reference). В базовом `config.toml` на
  `{{ config_root }}` не опираемся.
- **Всё, что mise пишет в глобальный конфиг, окажется в репозитории** (через ссылку):
  `miserc.local.toml` (`--save-env`), `config.local.toml` (туда же
  `mise dot origin set` кладёт `[history.origin]`), `conf.d/dotfiles-tracking.toml` (от
  `mise dot track` уже развёрнутого файла,
  <https://mise.en.dev/dotfiles/reference.html#state-files>), `mise.lock` и `locks/`. В
  `.gitignore` должны быть `*.local.toml`, `*.local.lock`, `locks/mise.local*/`.
- `mise lock` внутри репо: доки упоминают кейс «config.toml — симлинк в dotfiles-репо», и
  mise тогда считает файл глобальным
  (<https://mise.en.dev/dev-tools/mise-lock.html#global-lockfiles>). Каталог `mise/` в корне
  репо совпадает с одной из проектных локаций (`mise/config.toml`,
  `mise/conf.d/*/mise.toml`, <https://mise.en.dev/configuration.html#mise-toml>). Что mise
  схлопывает дубль при `cd ~/work/dotfiles`, в доках явно сказано только для lock. **На ВМ
  проверить `mise config ls` изнутри репо.** Пример `--config-dir` в доках (`.config/mise`
  внутри `~/.dotfiles`) находится в той же ситуации.
- **Активация в zsh.** Если `~/.zshrc` целиком развёрнут записью `[dotfiles]`, mise свой блок
  в него **не пишет**: «mise skips its own block for a file … when [dotfiles] already covers
  it: An entry that deploys the whole file to the same path»
  (<https://mise.en.dev/bootstrap/shell.html#existing-startup-files>). Строку
  `eval "$(mise activate zsh)"` держи в своём zshrc, а для `~/.zprofile` (shims) оставь
  `zprofile = "shims"`. Login shell: `[bootstrap.user] login_shell = "zsh"`
  (<https://mise.en.dev/bootstrap/shell.html#set-your-login-shell>).
- Если файл переписывает само приложение (настройки Noctalia из GUI и т. п.), бери
  `merge = true` или `merge = "missing"`, а не симлинк: «Own a few keys in a file that an
  application also writes» (<https://mise.en.dev/dotfiles.html#choose-an-approach>,
  <https://mise.en.dev/dotfiles/edits.html#merge>).

---

## 6. Будущие VM и серверы (не строим, но закладываем)

Документированные пути:

1. **Тот же one-liner на самом хосте** (VM, сервер), но с другим набором:
   `mise bootstrap --from <url> --from-dir ~/work/dotfiles --config-dir mise -E server --save-env`.
   Ничего нового не требуется. Нужно только, чтобы базовый `config.toml` и `mise.toml`
   папок не тащили десктоп: GUI-вещи живут в окружении `desktop`.
2. **`mise bootstrap remote`** (<https://mise.en.dev/bootstrap/remote.html>): inventory
   ```toml
   [bootstrap.remote.hosts.homeserver]
   host = "homeserver"          # ssh-алиас
   tags = ["server"]
   mise_env = ["server", "homeserver"]
   install_mise = true
   vars = { netbird_tenant = "home" }
   ```
   - `mise_env` передаётся хосту как `MISE_ENV`. Если ни `mise_env`, ни `--remote-env` не
     заданы, окружения выбирает собственный miserc хоста (с 2026.11.11).
   - `{{ bootstrap.host.vars.* }}`, `.tags`, `.name` доступны в bootstrap-шаблонах и в
     шаблонах dotfiles.
   - Секреты с локальной машины передаются через `[bootstrap.remote.forward]`.
   - `mise bootstrap remote status` показывает дрейф.
   - Голый `mise bootstrap remote` хосты не выбирает (нужно имя, `--tag` или `--all`).
   - **Ограничение для нашей раскладки.** remote отправляет на хост *bootstrap project*
     (`--source <DIR>`, архив без `.git`), а `--adopt` на хосте понимает только «репо = global
     config» или setup repository. Работу remote с раскладкой `--config-dir` в доках **не
     нашёл**. По таблице локаций `mise/config.toml`, `mise/config.<env>.toml` и
     `mise/conf.d/*/mise.toml` — валидные проектные файлы, так что
     `--source ~/work/dotfiles`, скорее всего, сработает. Но `mise/miserc.toml` проект **не
     читает** (проект смотрит `.miserc.toml` или `.config/miserc.toml` в корне), поэтому в
     inventory надо писать **развёрнутый** `mise_env`, без имён наборов. Класть
     `.miserc.toml` в корень репо **нельзя**: локально он прочитается как проектный, а
     «A project .miserc.toml cannot define a set named like one the system or global
     miserc.toml defines» (environments#env-sets). Проверить на ВМ.
   - mokevnin решает похожую задачу симлинком `mise.toml` в корне репо на свой
     глобальный конфиг («for CI: there the repo is a plain project»).
3. **Pull mode** (<https://mise.en.dev/bootstrap/pull.html>): root-сервис по таймеру
   применяет только подписанные коммиты. Требует «a repository with a mise.toml, laid out
   like a bootstrap project»; нацелен на флот (CI-раннеры). Для пары своих серверов это
   избыточно.

Что заложить сейчас (бесплатно):
- base = только то, что годится и серверу (zsh, git, CLI-tools); всё GUI держать под
  `desktop`;
- inventory не создавать; когда появится, положить его отдельным фрагментом
  `conf.d/inventory.toml` (хост «ignores [bootstrap.remote]», так что хосты друг друга не
  бутстрапят);
- в шаблонах не полагаться на `bootstrap.host.vars.*` без `is defined` или
  `default(...)`. Доки: «A template that reads a var the host lacks fails to render».

---

## 7. Lockfile и версии при глобальном конфиге в репо

- Глобальные инструменты лочит **только** `mise lock --global`: «writes
  ~/.config/mise/mise.lock (and /etc/mise/mise.lock)»
  (<https://mise.en.dev/dev-tools/mise-lock.html#global-lockfiles>). Коммитить: «Only if you
  keep that config in a repository» (таблица «Which lockfile a tool uses»). При нашей
  ссылке на весь каталог `mise.lock` и `locks/` сразу оказываются в репо. Отдельные
  симлинки на lock (как в доках для случая «симлинк одного config.toml») не нужны.
- conf.d: «fragments in conf.d share the lockfile of the directory that holds conf.d»
  (settings.toml, `lockfile`). Значит, `[tools]` из `conf.d/*/mise.toml` лочатся в тот же
  `mise.lock`.
- Env-файлы: в проекте `mise.<env>.toml` лочится в `mise.<env>.lock` («holds only the
  tools that its own config declares»). Как это работает для глобальных
  `config.<env>.toml` и `conf.d/<dir>/mise.<env>.toml`, в доках **явно не нашёл**. Отсюда
  рекомендация: **все `[tools]` держать в базовых (не env) файлах**, тогда lock один. Если
  нужен инструмент только для работы, проверить на ВМ, куда его запишет
  `MISE_ENV=… mise lock --global`.
- Настройка `lockfile`: если не задана, mise читает и обновляет существующие lockfile, но
  новых не создаёт. Глобальный lock создаётся только через `mise lock --global`
  (settings.toml). Строгий режим: `locked = true` (+ `locked_scopes`).
  `mise install --locked`, `mise lock --check`, `mise upgrade` (в пределах запроса),
  `mise lock --bump`.
- Связь с bootstrap: шаг `tools` = «`[tools]`, as `mise install` would». `--upgrade`
  поднимает пакеты и инструменты в пределах пинов и диапазонов
  (<https://mise.en.dev/bootstrap.html#choose-what-runs>).
- apt-пакеты mise **не лочит**. Пин делается версией в формате apt
  (`"apt:curl" = "8.5.0-2"`), и такая версия должна быть в источниках
  (<https://mise.en.dev/bootstrap/packages/apt.html#version-pins>).
- Сам mise: `min_version` в `config.toml` плюс `mise bootstrap --self-update` (обновить mise
  и затем бутстрапить).

---

## 8. Секреты

- **`[bootstrap.secrets]`** объявляет имя и env-переменную; значение читается в момент
  запуска (<https://mise.en.dev/bootstrap/secrets.html>). Оно попадает в
  `[bootstrap.files]` с `template = true`, в `[dotfiles]` с `mode = "template"` и в
  `merge = "missing"` + `template = "tera"` через `{{ secret(name="…") }}`. Block- и
  line-правки секреты не принимают.
  - «mise does not care where a value comes from. fnox can inject values…». Также подходят
    CI secret, systemd credential, shell. Есть `--prompt-secrets` (ввод без эха).
  - До первого изменения mise резолвит все нужные секреты и рендерит шаблоны. Если значения
    нет, запуск останавливается, и полуписанных файлов не остаётся.
  - `secret()` ничего не экранирует. «mise redacts resolved values from its output».
  - **1Password в доках mise как источник `[bootstrap.secrets]` не описан.** Совместим по
    контракту «из env»: `op run --env-file=secrets.env -- mise bootstrap`, где в
    закоммиченном `secrets.env` лежат только `op://…`-ссылки. Механизм `op run` из доков
    1Password, не mise. В доках mise `op://` встречается в примере
    `--sudo-askpass 'op read "op://ci/$MISE_REMOTE_HOST/sudo-password"'`
    (<https://mise.en.dev/bootstrap/remote.html#sudo>).
- **fnox** (experimental как интеграция `[secrets]` в mise) умеет брать значения из
  1Password. Есть режим dotfiles `mode = "fnox"`: «deploys a file whose content fnox stores
  … so the content never sits in your dotfiles repository» (fnox ≥ 1.44.0,
  <https://mise.en.dev/dotfiles/managed.html#fnox>).
- **age.** Шифрование работает только для отслеживаемых файлов (`mode = "track"`,
  `encrypt = true`, `[history.encryption] recipients`), то есть для истории варианта A
  (<https://mise.en.dev/dotfiles/encryption.html>). Для deploy-модели (симлинки из git)
  встроенного age-шифрования источников в доках **не нашёл**: age в mise есть для `[env]`
  (<https://mise.en.dev/environments/secrets/age.html>), не для файлов-источников.
- **SSH через агент 1Password:** `[bootstrap.ssh.config."*"] identity_agent = "1password"`,
  на Linux это `~/.1password/agent.sock` (<https://mise.en.dev/bootstrap/ssh.html>).
  Приватные репо помечать `optional = true`, пока агент не включён
  (<https://mise.en.dev/bootstrap/repos.html#optional>).
- Чего избегать: `{{ exec(command="op read …") }}` в шаблонах dotfiles. Такие шаблоны
  рендерятся на `mise bootstrap status` и `mise dot status` (но не на dry-run), то есть
  каждый статус дёргал бы 1Password (<https://mise.en.dev/bootstrap.html#templates-that-run-commands>).

---

## 9. Удаление и уборка

| Ресурс | Убрали запись из конфига | Декларативное удаление | Команда |
|---|---|---|---|
| Модуль (окружение) целиком | ресурсы остаются | — | **`mise bootstrap unapply <env>`**: managed files, directories, user services, systemd user units, dotfile entries и edits. Декларации должны остаться на диске: «Deleting a module's file first leaves mise without the information it needs» (<https://mise.en.dev/bootstrap/modules.html#remove-a-module-s-resources>) |
| `[dotfiles]` запись | файл, ссылка, блок остаются | `mode = "absent"` | `mise dot unapply <target>` (только пока ссылка или содержимое совпадает; иначе `--force`) |
| Файлы dotfile-группы | `orphaned` в status | — | `mise dot apply --prune`, `mise bootstrap --prune-dotfiles`, `mise dot unapply --group X` |
| **apt-пакет** | **остаётся** | **нет**: `state = "absent"` у apt даёт только отчёт о дрейфе, удаления нет | руками `apt-get remove`. «mise does not remove apt packages» (<https://mise.en.dev/bootstrap/packages/apt.html#remove-packages>). `packages prune` умеет только brew, brew-cask и плагины |
| **apt-источник** | **файл остаётся** | нет | руками `rm /etc/apt/sources.list.d/mise-<name>.sources` (apt#remove-a-source) |
| `[bootstrap.files]` | остаётся | `state = "absent"` (`recursive = true` для каталогов) | также `unapply` модуля |
| user service | остаётся | `state = "absent"` | `mise bootstrap services remove <name>` |
| system service (готовый unit) | в текущем состоянии | `state = "stopped"`, `enabled = false`, `masked = true` | unapply его не трогает |
| systemd user unit (`dev.mise.*`) | остаётся | `state = "absent"` | также `unapply` |
| `[bootstrap.repos]` | чекаут остаётся | нет | «mise never deletes a checkout» |
| Инструменты `[tools]` | установленные версии остаются | — | `mise prune` (общая функция mise) |

Общее правило: «A run is a sequence, not a transaction: if a later step fails, earlier changes
stay» (<https://mise.en.dev/bootstrap.html#reruns-and-failures>). Для отслеживаемых файлов
есть `mise dot undo` (контрольные точки до и после каждого запуска).

---

## 10. Подводные камни и ограничения

1. **Молодая и быстро меняющаяся функциональность.** Bootstrap существует полгода, ключевые
   для нас вещи (`--config-dir`, `env_sets`, apt sources, conf.d-папки) появились в
   сентябре–ноябре 2026. Ставь `min_version` и обновляй машины вместе.
2. **`miserc.local.toml` заменяет `env` из общего miserc**, а не дополняет его. Базу клади в
   `config.toml`, а не в окружение `base`.
3. **`mise.toml` в conf.d-папке грузится на всех машинах.** Desktop-модули оформляй как
   `mise.desktop.toml`. Требует ли папка обязательного `mise.toml`, в доках **не сказано**:
   написано лишь «mise reads only mise.toml, mise.local.toml, mise.<env>.toml…». Папку только
   с `mise.nvidia-hybrid.toml` проверить на ВМ через `mise -E nvidia-hybrid config ls`.
4. **Хуки и задача `bootstrap` выполняются при каждом запуске**, поэтому они должны быть
   идемпотентны. Задача `bootstrap` запускается, только если она и всё, что она вызывает, из
   глобального или доверенного конфига (<https://mise.en.dev/bootstrap.html#the-bootstrap-task>).
5. **Dry-run не рендерит шаблоны `[dotfiles]`**, зато рендерит `[bootstrap.files]` с
   `template = true`. `exec()` в таких шаблонах выполняется на status, plan и dry-run.
6. **Симлинк не заменяет существующий реальный файл без `--force`** (`--force-dotfiles` в
   bootstrap). Даже совпадающий по содержимому файл требует `--force`
   (<https://mise.en.dev/dotfiles/managed.html#conflicts>). На свежей машине дефолтные
   `~/.zshrc` и `~/.config/niri/config.kdl` убирай заранее или запускай с `--force-dotfiles`.
7. **`copy` обратно не течёт.** Правки скопированного файла перезапишутся при apply; вернуть
   их в источник можно через `mise dot add`.
8. **`mode = "absent"` удаляет только файлы и симлинки**, каталоги не трогает.
9. **Без терминала** (скрипт, `ssh` без `-t`) apply не перезапишет изменённую `copy`-цель
   без `--yes`.
10. **Состояние в `~/.local/state/mise/dotfiles/`** нужно для prune и unapply: «Keep them: they
    are how mise recognizes what it wrote» (<https://mise.en.dev/dotfiles/reference.html#state-files>).
11. **Однофайловые conf.d-фрагменты с точкой в имени** (`niri.work.toml`) до 2027.8.10
    грузятся всегда, а не по окружению. Либо включи `env_conf_d = true`, либо используй
    только папки.
12. **apt:**
    - `DEBIAN_FRONTEND=noninteractive`;
    - объявленный источник **заменяет** уже установленный пакет из другого источника (пакет
      «переезжает»), если нет пина;
    - PPA на Debian пропускаются;
    - встроенные ключи требуют apt ≥ 2.4 (Debian 12+);
    - multiarch объявление пакета не включает.

    Всё это на <https://mise.en.dev/bootstrap/packages/apt.html>.
13. **Источники `[dotfiles]` из `[bootstrap.repos]`-репо, которое не склонировалось**, дают
    падение даже при `optional = true`.
14. `--update` для `--from` только fast-forward. Чекаут с локальными изменениями в
    `[bootstrap.repos]` останавливает запуск (`--skip-dirty`).
15. Ветка на машину (`--adopt 'repo?ref=laptop'`) в доках упомянута, но это путь к
    расходящимся веткам. С env-слоями он не нужен.
16. `[dotfiles]` нельзя положить во `include`-файл.

---

## 11. Рекомендуемое дерево репозитория

```text
~/work/dotfiles/                         # git → GitHub; клон по https (тот же URL, что в --from)
├── README.md                            # one-liner бутстрапа, список наборов, «что чистить руками»
├── AGENTS.md, docs/                     # как сейчас (plan.md, hardware/, research/)
├── .gitignore                           # *.local.toml, *.local.lock, mise/locks/mise.local*/
└── mise/                                # == ~/.config/mise (ссылка от --config-dir mise)
    ├── miserc.toml                      # env_sets + auto_env/env_conf_d; БЕЗ env
    ├── miserc.local.toml                # (gitignored) env = ["work-laptop"] — пишет --save-env
    ├── config.toml                      # base: min_version, settings, [tools] CLI, базовые apt, login shell, hooks
    ├── config.desktop.toml              # роль без своих файлов (общие GUI-пакеты, шрифты, pipewire…)
    ├── config.work.toml                 # опция «работа» без файлов (если появится)
    ├── config.work-laptop.toml          # хост: мелочи без файлов (пакеты/сервисы только этой машины)
    ├── config.vivobook.toml
    ├── mise.lock                        # mise lock --global (коммитим), + locks/ если появятся sidecars
    ├── conf.d/
    │   ├── zsh/        mise.toml  zshrc  zshenv  zprofile             # всем, включая сервер
    │   ├── git/        mise.toml  gitconfig  mise.work.toml  work.inc # work-инклюд только при env work
    │   ├── cli/        mise.toml  starship.toml  atuin.toml           # [tools] starship/atuin/zoxide/fzf
    │   ├── niri/       mise.desktop.toml  config.kdl
    │   │               mise.work-laptop.toml  mise.vivobook.toml  hosts/{work-laptop,vivobook}.kdl
    │   ├── noctalia/   mise.desktop.toml  settings-base.json(merge)  mise.<host>.toml…
    │   ├── ghostty/    mise.desktop.toml  config  hosts/…
    │   ├── firefox/    mise.desktop.toml  (apt source Mozilla, policies.json)
    │   ├── 1password/  mise.desktop.toml  (apt source, пакеты, ssh identity_agent)
    │   ├── netbird/    mise.desktop.toml  mise.work.toml               # общий клиент + рабочий тенант
    │   ├── intel-gpu/  mise.intel-gpu.toml                             # VA-API и т. п.
    │   └── nvidia/     mise.nvidia-hybrid.toml  modprobe-nvidia.conf  niri-nvidia.kdl
    └── tasks/                           # file-tasks (по желанию)
```

Что зачем:
- **`mise/` вместо `home/`-зеркала.** Каждое приложение — модуль-папка, где рядом лежат
  его пакеты, apt-источник, сервисы и конфиги. Ровно это доки советуют для «module together
  with its source files». Зеркало `home/` с `symlink-each` (как у mokevnin) тоже в
  парадигме, но слоить его по окружениям хуже: groups выбираются одним заменяемым списком,
  а per-host файлы пришлось бы разносить отдельно.
- **Корневые `config.<env>.toml`** — для слоя, у которого нет своих файлов. Так выглядит
  канон в modules.
- **Файлы `mise.desktop.toml` в GUI-папках.** Без них будущий сервер получил бы niri. Это и
  есть «оставить место», ничего не строя.
- **`mise.<host>.toml` внутри папки приложения** держит хостовую дельту рядом с
  приложением. Сам конфиг приложения делим на общую часть и хостовый include
  (`include optional=true "~/.config/niri/host.kdl"`, как в plan.md). Тогда записи mise
  **добавляются** (другой target), а не заменяют друг друга.
- **`tasks/` и `[tasks.bootstrap]`** — только для того, что не покрывают декларативные
  секции. Модульные шаги делаем через `[bootstrap.hooks]`, потому что хуки складываются.

Первая установка на машине (после Debian, git, curl):

```sh
curl -fsSL https://mise.run | sh && export PATH="$HOME/.local/bin:$PATH"
mise bootstrap --from https://github.com/<you>/dotfiles.git --from-dir ~/work/dotfiles \
  --config-dir mise -E work-laptop --save-env --dry-run   # затем то же без --dry-run
# дальше: git -C ~/work/dotfiles pull && mise bootstrap    (или mise bootstrap --update)
```

### 11.1 `mise/miserc.toml`

```toml
# Читается до любых конфигов. Здесь НЕТ `env`: машина выбирает набор в miserc.local.toml
# (его `env` всё равно заменил бы список отсюда).
auto_env = false   # только Linux; фиксируем поведение до смены дефолта в 2027.6.0
env_conf_d = true  # дефолт с 2027.8.10; на conf.d-папки не влияет, только на файлы-фрагменты

[env_sets]
# от общего к частному: роль → железо → опции → хост (последний выигрывает)
work-laptop = ["desktop", "intel-gpu", "nvidia-hybrid", "work", "work-laptop"]
vivobook    = ["desktop", "intel-gpu", "vivobook"]
# на будущее, пока не используется:
# vm         = ["desktop", "vm"]
# homeserver = ["server", "homeserver"]
```

### 11.2 `mise/config.toml` (base: годится любой машине, включая сервер)

```toml
min_version = { hard = "2026.11.15", soft = "2026.12.5" }

[settings]
dotfiles.default_mode = "symlink"
# lockfile: глобальный mise.lock создаём `mise lock --global` и коммитим

[tools]                      # все [tools] только в базовых (не env) файлах → один mise.lock
usage = "latest"             # пример; CLI-набор лежит в conf.d/cli/mise.toml

[bootstrap.packages]
"apt:zsh" = "latest"
"apt:git" = "latest"
"apt:curl" = "latest"

[bootstrap.user]
login_shell = "zsh"          # имя, mise сам найдёт путь и допишет /etc/shells

[bootstrap.mise_shell_activate]
zprofile = "shims"           # ~/.zshrc целиком наш (dotfiles), туда mise блок не пишет

[bootstrap.hooks.final]
description = "Напомнить про то, что mise не удаляет"
run = "echo 'apt-пакеты и apt-источники mise не удаляет — см. README'"
```

### 11.3 Модуль niri с хостовой дельтой

`mise/conf.d/niri/mise.desktop.toml`:

```toml
# Грузится только в окружении desktop. config_root = эта папка, относительные source — отсюда.
[bootstrap.apt.sources.danklinux]          # OBS-репо (проверено в skill-reference, ключ до 2028-01)
uris = "https://download.opensuse.org/repositories/home:/AvengeMedia:/danklinux/Debian_13/"
suites = "/"
key = "https://download.opensuse.org/repositories/home:AvengeMedia:danklinux/Debian_13/Release.key"
fingerprint = "20CA 3E58 04CA 7500 9B36 71A4 2847 7848 3BC8 6115"

[bootstrap.packages]
"apt:niri" = "latest"
"apt:xwayland-satellite" = "latest"

[dotfiles]
"~/.config/niri/config.kdl" = "config.kdl"   # внутри: include optional=true "~/.config/niri/host.kdl"
```

`mise/conf.d/niri/mise.work-laptop.toml`:

```toml
# Только на work-laptop (последний в наборе → выигрывает при совпадении ключей).
[dotfiles]
"~/.config/niri/host.kdl" = "hosts/work-laptop.kdl"   # outputs/масштаб внешнего монитора и т. п.
```

`mise/conf.d/niri/mise.vivobook.toml`:

```toml
[dotfiles]
"~/.config/niri/host.kdl" = "hosts/vivobook.kdl"
```

Если когда-нибудь понадобится **заменить** базовый файл целиком, хватит записи с тем же
target `"~/.config/niri/config.kdl"` в `mise.<host>.toml`: более локальная запись заменяет
базовую (dotfiles/reference#how-entries-combine). Include-схема чище: дельта маленькая, и
`unapply` хоста не трогает общий файл.

### 11.4 Опциональный модуль железа: `mise/conf.d/nvidia/mise.nvidia-hybrid.toml`

```toml
# Папка без mise.toml: всё грузится только при окружении nvidia-hybrid.
# Конкретные пакеты и параметры драйвера — из отдельного hardware-исследования, тут только форма.
[bootstrap.packages]
"apt:nvidia-driver" = "latest"          # имя и компонент non-free сверить отдельно (вне темы отчёта)

[bootstrap.files."/etc/modprobe.d/nvidia-options.conf"]
source = "modprobe-nvidia.conf"         # относительно этой папки
owner = "root"
mode = "0644"

[dotfiles]
"~/.config/niri/gpu.kdl" = "niri-nvidia.kdl"   # niri: include optional=true "~/.config/niri/gpu.kdl"

[bootstrap.hooks.post-packages]
description = "Проверка, что модуль nvidia собран"
run = "dkms status | grep -q nvidia || echo 'WARN: nvidia dkms не собран'"
```

Отключить модуль на машине (например, если сменилось железо): убрать `nvidia-hybrid` из
набора, затем `mise bootstrap unapply nvidia-hybrid --dry-run` и
`mise bootstrap unapply nvidia-hybrid`. Сам `.toml` при этом **не удалять**. Драйвер
снимается руками через `apt remove`.

### 11.5 Точечная развилка без отдельного файла (пример `profile`-варианта)

```toml
# mise/conf.d/git/mise.toml — грузится везде
[dotfiles]
"~/.config/git/config" = "gitconfig"     # внутри: [include] path = ~/.config/git/work.inc (git молча пропустит отсутствующий)

[dotfiles."~/.config/git/work.inc"]
source = "work.inc"
variants = [{ profile = "work" }]        # без default → на машинах без env work запись пропускается
```

### 11.6 `.gitignore` (корень репо)

```gitignore
*.local.toml
*.local.lock
mise/locks/mise.local*/
```

---

## 12. Что проверить на ВМ (в доках не нашёл или не уверен)

1. Папка conf.d **без** `mise.toml` (только `mise.<env>.toml`) грузится?
   `mise -E nvidia-hybrid config ls`.
2. `cd ~/work/dotfiles && mise config ls`: не грузится ли `mise/config.toml` второй раз как
   проектный (и не просит ли `mise trust`)?
3. Куда `mise lock --global` пишет инструменты из env-файлов (`config.work.toml`,
   `conf.d/x/mise.work.toml`)?
4. Раскрывает ли `-E work-laptop --save-env` набор из `miserc.toml` на **первом** запуске
   `--from … --config-dir` (PR #15327 обещает именно этот сценарий) и что именно пишется в
   `miserc.local.toml`: имя набора или раскрытый список.
5. Будущее: `mise bootstrap remote --source ~/work/dotfiles` с раскрытым `mise_env`. Видит
   ли он `mise/config.toml` и `mise/conf.d/*` как проектный конфиг?
6. Поведение ссылок: ведёт ли `~/.config/niri/config.kdl` на
   `~/.config/mise/conf.d/niri/config.kdl` (через ссылку) или на канонический путь в репо.
   Работает в обоих случаях, но это видно в `ls -l`.

---

## Источники

- Bootstrap overview: <https://mise.en.dev/bootstrap.html>
- Set up a machine: <https://mise.en.dev/bootstrap/setup.html>
- Bootstrap from a repository: <https://mise.en.dev/bootstrap/from-repository.html>
- Machine modules: <https://mise.en.dev/bootstrap/modules.html>
- Remote hosts: <https://mise.en.dev/bootstrap/remote.html>; pull mode: <https://mise.en.dev/bootstrap/pull.html>
- Packages: <https://mise.en.dev/bootstrap/packages/>; apt: <https://mise.en.dev/bootstrap/packages/apt.html>
- Secret inputs: <https://mise.en.dev/bootstrap/secrets.html>; services: <https://mise.en.dev/bootstrap/services.html>
- Files: <https://mise.en.dev/bootstrap/files.html>; repos: <https://mise.en.dev/bootstrap/repos.html>
- Accounts: <https://mise.en.dev/bootstrap/accounts.html>; shell: <https://mise.en.dev/bootstrap/shell.html>
- systemd: <https://mise.en.dev/bootstrap/systemd.html>; ssh: <https://mise.en.dev/bootstrap/ssh.html>
- Dotfiles: <https://mise.en.dev/dotfiles.html>, managed: <https://mise.en.dev/dotfiles/managed.html>
- Dotfiles groups: <https://mise.en.dev/dotfiles/groups.html>; edits: <https://mise.en.dev/dotfiles/edits.html>
- Dotfiles history: <https://mise.en.dev/dotfiles/history.html>; sync: <https://mise.en.dev/dotfiles/sync.html>
- Dotfiles reference: <https://mise.en.dev/dotfiles/reference.html>; encryption: <https://mise.en.dev/dotfiles/encryption.html>
- mise.toml (conf.d, conf.d folders, miserc, include, config_root): <https://mise.en.dev/configuration.html>
- Config environments (env_sets, conf.d envs, platform envs): <https://mise.en.dev/configuration/environments.html>
- Templates: <https://mise.en.dev/templates.html>
- Lockfile: <https://mise.en.dev/dev-tools/mise-lock.html>, reference: <https://mise.en.dev/dev-tools/mise-lock-reference.html>
- Settings (источник): <https://github.com/jdx/mise/blob/main/settings.toml>; releases/versioning: <https://mise.en.dev/releases.html>
- CHANGELOG: <https://github.com/jdx/mise/blob/main/CHANGELOG.md>
- PR: #10365, #10869 (stabilize), #12715, #13603 (conf.d folders), #15025 (`--config-dir`), #15327 (env_sets), #16216 (bootstrap.host vars)
- Пост jdx: <https://jdx.dev/posts/2026-09-07-dotfiles-that-save-themselves/>
- Референс-реализация: <https://github.com/mokevnin/dotfiles> (`home/.config/mise/config.toml`, `--config-dir home/.config/mise`, `dotfiles.root = "~/dotfiles/home"`, `min_version = "2026.11.12"`)

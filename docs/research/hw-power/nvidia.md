# NVIDIA (RTX 4070 Laptop, Ada) + niri на Debian 13: как поставить и где это держать в репо

Дата исследования: 2026-12-08. Ничего не устанавливалось. Версии взяты из madison, листинга репозитория
NVIDIA и распакованных `.deb` (в scratch, без установки). Для каждого неочевидного утверждения дана
ссылка; где подтверждения нет, так и написано: «не нашёл».

---

## 0. Коротко

**Вопрос про репо.** Разделить по владельцу:

- `conf.d/nvidia/mise.nvidia.toml`: драйвер, прошивка, `/etc/modprobe.d`, сон, udev, свой `prime-run`.
  Это нужно любой программе на этой машине, и к niri это отношения не имеет.
- `conf.d/niri/mise.nvidia.toml`: всё, что существует только ради niri на NVIDIA. Это kdl-фрагмент
  (`render-drm-device` / `ignore-drm-device`) и JSON-профиль `GLVidHeapReuseRatio` для процесса `niri`.

Правило: **папка = чья это настройка (ради какой программы она существует и в чьих доках описана),
суффикс = при каком слое она нужна.** Такую же форму показывают доки mise, jdx, TechDufus и NixOS
(доказательства в §1).

**Вопрос про драйвер.** Пакет Debian `nvidia-driver` 550.163.01 ставится и работает (вариант B,
запасной). Но Debian wiki (правка от 2026-12-07) прямо называет его «no longer maintained… contains
several security issues». Для Turing/Ampere/Ada вики рекомендует **NV DC driver v595+ (open-модули)
из apt-репозитория NVIDIA для debian13**. Сейчас там есть 595.91 / 610.57 / 615.71 / 620.70.10.
Для ноутбука на Ada это лучший вариант (A). Причины:

- исправлен баг, из-за которого `fbdev=1` не даёт dGPU уснуть (595.45.04);
- KMS включён по умолчанию;
- `/etc/modprobe.d/nvidia.conf` уже настроен под сон;
- open-модули рекомендованы для Ada, а open-сборка Debian 550 не собирается на текущем ядре trixie.

---

## 1. Где держать NVIDIA-куски niri: доказательства

### 1.1 Что говорят доки mise

- **Модуль = окружение, а папка conf.d держит модуль рядом с его файлами.** «A module is a config
  environment file that holds one piece of machine setup… with its packages, dotfiles, and services
  together». И: «To keep a module together with its source files, use a conf.d folder… mise.<env>.toml
  files in it load only for that environment».
  <https://mise.en.dev/bootstrap/modules.html>
- **Сочетание «программа × слой» в доках оформлено ровно так.** Пример «Deploy an entry only for a
  profile»: ключ `~/.ssh/work_key` лежит в **`mise.ssh.toml`** (файле программы ssh) и
  гейтится `variants = [{ profile = "work" }]`. Он не лежит в модуле `work`. «MISE_ENV=ssh skips
  ~/.ssh/work_key, and MISE_ENV=ssh,work links it.» Для edits, хуков и прочего: «give the combination
  its own config file, such as mise.ssh-work.toml».
  <https://mise.en.dev/dotfiles/managed.html#only-for-a-profile>
- **Папка = config root.** Относительные `source` резолвятся внутри папки. mise читает из папки только
  `mise.toml`, `mise.local.toml`, `mise.<env>.toml`, `mise.<env>.local.toml`.
  <https://mise.en.dev/configuration.html#conf-d-folders>
- **unapply работает по окружению, а не по папке.** «mise compares the current configuration with and
  without the named environments». Он удаляет managed files, directories, user services, systemd user
  units, dotfiles. Пакеты не удаляет (предлагает `packages prune`). «Other bootstrap sections,
  including system services, are outside unapply's scope.»
  <https://mise.en.dev/bootstrap/modules.html>
  **Следствие:** для `mise bootstrap unapply nvidia` неважно, лежит файл в `conf.d/nvidia/` или в
  `conf.d/niri/`. Оба файла называются `mise.nvidia.toml` и снимаются одинаково. Значит, выбор места
  касается только владения и чистоты, а не механики.
- `[bootstrap.files]` (системные файлы вроде `/etc/...json`) **не принимают `variants`**: на странице
  <https://mise.en.dev/bootstrap/files.html> слово «variants» не встречается ни разу. Гейтить их можно
  только окружением (именем файла).

### 1.2 Что говорит jdx

- #15148, ответ jdx от 2026-11-14: «We're not adding more selectors… The way to gate anything, at any
  granularity, is a config file that loads only for that environment. A combination gets its own file:
  `MISE_ENV=workstation,omarchy,workstation-omarchy`… That's the cost of the model».
  От 2026-10-29: «Everything else (services, packages, tasks, [env]): there's no "only when A and B"
  condition. Make the combination its own env instead: put that setup in mise.ssh-work.toml».
  <https://github.com/jdx/mise/discussions/15148>
- #15123 (2026-10-28): «Setup that should always load can live in the base config.toml or in a conf.d
  folder with no environment suffix… Keep only the genuinely optional pieces… as modules». Компромисс:
  «an always-loaded folder can't be left off one machine or removed with mise bootstrap unapply
  <module>». Там же автор (owpac) проверил: «I tested `conf.d/aerospace/mise.workstation.toml`, and it
  loads only with workstation». Это эмпирическое подтверждение формы «папка программы + суффикс
  слоя». <https://github.com/jdx/mise/discussions/15123>
- #13934 (2026-10-04): jdx предлагает «named dotfile groups, with each application's files and rules
  kept together, plus a versioned selection of groups for each machine profile». Направление то же:
  единица = приложение. <https://github.com/jdx/mise/discussions/13934>
- Обсуждения именно «laptop-nvidia» с ответом jdx **не нашёл**. Есть только общее правило про
  комбинации (#15148).

### 1.3 Реальные репо

- **TechDufus/dotfiles** (415★, push 2026-12-07). Особенности программы под платформу живут
  **в папке программы с суффиксом платформы**:
  - `modules/btop/mise.omarchy.toml` ставит `rocm-smi-lib` для GPU-виджета btop и настраивает ключи
    btop поверх темы Omarchy;
  - `modules/k9s/mise.omarchy.toml` кладёт k9s-скин в каталог хуков Omarchy;
  - в `modules/omarchy/mise.omarchy.toml` лежит только то, что принадлежит самому Omarchy: hypr,
    темы, плагины.

  То есть файл, лежащий в «чужом» каталоге (`~/.config/omarchy/hooks/...`), всё равно хранится у той
  программы, ради которой он существует.
  <https://github.com/TechDufus/dotfiles/tree/main/modules>
- **eggplants/mb** (1★): только папки-слои (`conf.d/desktop/`, `conf.d/nanopi/`, `conf.d/ubuntu/`),
  программных папок нет. Это другая схема, «папка = слой». У Сёмы она отвергнута решением «папка =
  программа» (`docs/plan.md`, строка 30). <https://github.com/eggplants/mb>
- zadykian/ws (0★): `ubuntu/roles/nvidia/mise.host.toml`, роль-папка железа. Это единственный
  NVIDIA-пример на mise, и в нём нет compositor-кусков (из прошлого отчёта
  `~/yt-notes/mise-structure/raw/known-users.md`).

### 1.4 Как это сделано в NixOS (самый зрелый «модульный» мир)

- **В nixos-hardware нет модуля для GU604.** В `asus/zephyrus/` есть только `ga401`, `ga401iv`,
  `ga402`, `ga402x/{amdgpu,nvidia}`, `ga502`, `ga503`, **`gu603h`**, `gu605cw`, `gu605my` (дерево
  репо через GitHub API, 1704 пути). <https://github.com/NixOS/nixos-hardware/tree/master/asus/zephyrus>
  - `gu603h` (Ampere): импортирует `common/gpu/nvidia/prime.nix` и `…/ampere`, задаёт
    `prime.intelBusId = "PCI:0:2:0"`, `nvidiaBusId = "PCI:1:0:0"`.
  - `gu605my` (Ada, Zephyrus G16 2024, ближайший к GU604VI): то же плюс `…/ada-lovelace`,
    `modesetting.enable`, `dynamicBoost.enable`, `services.asusd.enable`, hwdb для клавиш и
    `shared/backlight.nix`. В последнем: `i915.enable_dpcd_backlight=1`,
    `nvidia.NVreg_EnableBacklightHandler=0`, `nvidia.NVreg_RegistryDwords=EnableBrightnessControl=0`,
    комментарий «to enable backlight control when the dGPU is working in hybrid mode».
  - `common/gpu/nvidia/prime.nix`: `prime.offload.enable = true` и `enableOffloadCmd` (команда
    `nvidia-offload`). Опционально есть specialisation `battery-saver`, которая полностью выключает dGPU.
  - `common/gpu/nvidia/ada-lovelace`: `hardware.nvidia.open = true` по умолчанию, если пакет это
    поддерживает.
  - `ga402x/nvidia`: `powerManagement.finegrained` **закомментирован** с пометкой «unreliable on the
    4060; works a few times, then hangs».
  - **`powerManagement.finegrained` не включён ни в одном Zephyrus-модуле.**
- **NixOS-модуль `hardware.nvidia`** (nixpkgs `nixos/modules/hardware/video/nvidia.nix`):
  - `modesetting` ⇒ `nvidia-drm.modeset=1`; для драйверов ≥545 ещё и `fbdev=1`;
  - `powerManagement.enable` ⇒ `NVreg_PreserveVideoMemoryAllocations=1` и сервисы
    `nvidia-suspend/hibernate/resume`, либо `NVreg_UseKernelSuspendNotifiers=1` для open-модулей ≥595;
  - `finegrained` ⇒ `NVreg_DynamicPowerManagement=0x02` и udev-правила `power/control=auto`;
  - скрипт offload: `__NV_PRIME_RENDER_OFFLOAD=1`, `__NV_PRIME_RENDER_OFFLOAD_PROVIDER=NVIDIA-G0`,
    `__GLX_VENDOR_LIBRARY_NAME=nvidia`, `__VK_LAYER_NV_optimus=NVIDIA_only`;
  - в `/etc/nvidia/nvidia-application-profiles-rc` ставится **только штатный файл драйвера**, своих
    правил под компоновщики модуль не добавляет.

  <https://github.com/NixOS/nixpkgs/blob/master/nixos/modules/hardware/video/nvidia.nix>
- **Модули компоновщика.**
  - nixpkgs `programs.niri` (`nixos/modules/programs/wayland/niri.nix`) **ни слова про NVIDIA**:
    только пакет, сессия, порталы, keyring.
  - niri-flake: в README NVIDIA не упоминается. `render-drm-device` — это просто ключ
    `programs.niri.settings.debug` в home-manager-конфиге niri, рядом с остальными настройками niri.
    <https://github.com/sodiboo/niri-flake/blob/main/docs.md>
  - NixOS wiki, страницы NVIDIA и Niri: ни `GLVidHeapReuseRatio`, ни niri+NVIDIA не упоминаются
    (проверено grep по <https://wiki.nixos.org/wiki/NVIDIA> и <https://wiki.nixos.org/wiki/Niri>).
- **Вывод по NixOS.** Аппаратный модуль содержит только железо: драйвер, busId, prime,
  finegrained/powerManagement, параметры подсветки конкретной модели. Модуль компоновщика не знает
  про NVIDIA. Квирк «niri на NVIDIA» не входит ни в тот, ни в другой: он остаётся в пользовательском
  конфиге niri (`programs.niri.settings.debug.render-drm-device`).

### 1.5 Контраргумент (честно)

Сама NVIDIA кладёт правила под конкретные компоновщики **в файл драйвера**. В
`/usr/share/nvidia/nvidia-application-profiles-620.70.10-rc` из пакета `nvidia-driver_620.70.10`
(распакован из репо NVIDIA) есть профиль `"No VidMem Reuse"` с `GLVidHeapReuseRatio=0` для
`plasmashell`, `cosmic-comp`, `Hyprland`, `Xwayland`, `libkwin`, `libmutter`, `libwlroots`,
`libweston`. **niri в списке нет до сих пор (620.70.10).** Почему: «all smithay-based compositors are
absent from the list» (<https://github.com/NVIDIA/egl-wayland/issues/126#issuecomment-3067810714>).

Поэтому в пользу `conf.d/nvidia/` можно сказать: «это файл NVIDIA, вендор сам держит там список
компоновщиков». Но вендор делает так, потому что *список его*. У нас это *наш* квирк для *нашего*
компоновщика, описанный в *доках niri* (<https://yalter.github.io/niri/Nvidia.html>). Если уйти с niri,
файл надо убирать вместе с niri. Если убрать NVIDIA, он должен уйти вместе со слоем `nvidia`.
`conf.d/niri/mise.nvidia.toml` даёт оба эффекта.

### 1.6 Правило и тест

**Правило:** *папка = программа, ради которой настройка существует и в чьей документации она
описана. Суффикс = слой (железо, роль, хост), без которого она не нужна. Если настройка нужна
независимо от программы, её папка — это само железо (`conf.d/nvidia/`).*

**Тест «что останется мусором».** Для каждого куска задай два вопроса:

1. «Убрал слой `nvidia` — кусок должен уйти?»
2. «Заменил niri на другой компоновщик — кусок должен уйти?»

Если «да» на оба, это `conf.d/niri/mise.nvidia.toml`. Если «да» только на первый, это
`conf.d/nvidia/mise.nvidia.toml`. Если кусок зависит от модели ноутбука, а не от NVIDIA, это слой
хоста (`mise.work-laptop.toml`).

| Кусок | Убрал NVIDIA | Сменил niri | Куда |
|---|---|---|---|
| `nvidia-driver` / `nvidia-open`, `firmware-nvidia-gsp`, apt-репо NVIDIA | уходит | остаётся | `conf.d/nvidia/mise.nvidia.toml` |
| `/etc/modprobe.d/*` (modeset, fbdev, PreserveVideoMemoryAllocations, TemporaryFilePath…) | уходит | остаётся (нужно любому Wayland) | `conf.d/nvidia/` |
| сон: `nvidia-suspend-common` + сервисы (только в Debian 550) | уходит | остаётся | `conf.d/nvidia/` |
| `prime-run`-скрипт, udev RTD3 (если понадобится) | уходит | остаётся | `conf.d/nvidia/` |
| JSON `GLVidHeapReuseRatio` для процесса `niri` | уходит | уходит | **`conf.d/niri/mise.nvidia.toml`** |
| kdl `render-drm-device` / `ignore-drm-device` | уходит | уходит | **`conf.d/niri/mise.nvidia.toml`** |
| `acpi_backlight=…`, `i915.enable_dpcd_backlight`, MUX | зависит от модели | остаётся | `mise.work-laptop.toml` (хост) |

Оговорки:

- **Сервер с NVIDIA без desktop** (сейчас такого нет). `conf.d/niri/mise.nvidia.toml` загрузится и
  там. Для `[dotfiles]` это гейтится `variants = [{ profile = "desktop" }]`, а для `[bootstrap.files]`
  (JSON в `/etc`) вариантов нет. Тогда по jdx заводится комбинированный слой `desktop-nvidia`
  (`conf.d/niri/mise.desktop-nvidia.toml`). Пока это YAGNI.
- **Папка без `mise.toml`** (`conf.d/nvidia/` только с `mise.nvidia.toml`). В доках не сказано, что
  она обязана быть. В плане это уже открытый пункт «проверить на ВМ» (`docs/plan.md:204`).
- **`unapply` не снимает пакеты и system services.** Драйвер снимается руками (`apt purge`), см.
  modules.html выше.

### 1.7 Набросок дерева

```
config/conf.d/
├── nvidia/                                   # железо: нужно любой программе на машине с NVIDIA
│   ├── mise.nvidia.toml                      # apt-репо NVIDIA, пакеты, файлы ниже, guard lspci
│   ├── modprobe-nvidia.conf                  # → /etc/modprobe.d/50-dotfiles-nvidia.conf
│   └── prime-run                             # → ~/.local/bin/prime-run (в Debian такого скрипта нет)
└── niri/
    ├── mise.desktop.toml                     # сам niri + config.kdl (там include optional=true "gpu.kdl")
    ├── config.kdl
    ├── mise.nvidia.toml                      # ТОЛЬКО квирки «niri на NVIDIA»
    ├── nvidia-gpu.kdl                        # → ~/.config/niri/gpu.kdl (ignore-/render-drm-device)
    └── nvidia-vram-profile.json              # → /etc/nvidia/nvidia-application-profiles-rc.d/50-niri…json
```

`conf.d/niri/mise.nvidia.toml` (форма; ключи сверены с доками, значения проверить на железе):

```toml
# Квирки niri на NVIDIA. Загружается только со слоем nvidia; снимается `mise bootstrap unapply nvidia`.
[bootstrap.files."/etc/nvidia/nvidia-application-profiles-rc.d/50-limit-free-buffer-pool-in-wayland-compositors.json"]
source = "nvidia-vram-profile.json"   # рецепт из https://yalter.github.io/niri/Nvidia.html
owner = "root"
mode = "0644"

[dotfiles]
"~/.config/niri/gpu.kdl" = "nvidia-gpu.kdl"   # niri: include optional=true "gpu.kdl"
```

`conf.d/nvidia/mise.nvidia.toml` для варианта A (репо NVIDIA):

```toml
[bootstrap.apt.sources.nvidia-cuda]
uris = "https://developer.download.nvidia.com/compute/cuda/repos/debian13/x86_64/"
suites = "/"                                        # плоский репо: suites — путь, кончающийся на "/"
key = "https://developer.download.nvidia.com/compute/cuda/repos/debian13/x86_64/8793F200.pub"
fingerprint = "0218 2E60 104F CDC2 6EAE 1B85 97A5 D4CB 8793 F200"   # Kitmaker (Debian 13 Trixie), проверено gpg

[bootstrap.packages]
"apt:nvidia-driver-pinning-620" = "latest"          # или -595: держит ветку; см. §2.1
"apt:nvidia-open" = "latest"                         # = nvidia-kernel-open-dkms + nvidia-driver + …
"apt:linux-headers-amd64" = "latest"                 # мета-пакет, не headers-$(uname -r) (Debian wiki)
```

---

## 2. Как правильно поставить NVIDIA на GU604VI

### 2.1 Какой драйвер

Что доступно (madison, 2026-12-08, <https://qa.debian.org/madison.php?package=…&s=trixie,trixie-backports&text=on>):

| Пакет | trixie | trixie-backports | Примечание |
|---|---|---|---|
| `nvidia-driver` (non-free) | 550.163.01-2 | 550.163.01-4~bpo13+1 | в sid тоже 550 (‑6) |
| `nvidia-kernel-dkms` (проприетарные модули) | 550.163.01-2 | 550.163.01-4~bpo13+1 | `Depends: firmware-nvidia-gsp` |
| `nvidia-open-kernel-dkms` (contrib) | 550.163.01-2 | 550.163.01-4~bpo13+1 | **не собирается на ядре ≥6.12.100**, bug #1143204; фикс 550.163.01-4.1 только в sid |
| `nvidia-kernel-open-dkms` | — | — | так пакет называется в репо **NVIDIA**, не в Debian |
| `firmware-nvidia-gsp` (non-free-firmware) | 550.163.01-2 | -4~bpo13+1 | ставится зависимостью; **`firmware-misc-nonfree` для GSP не нужен** |
| `nvidia-suspend-common` | 550.163.01-2 | -4~bpo13+1 | входит только в `nvidia-driver-full`, не в `nvidia-driver` |
| `switcheroo-control` | 2.6-3 | — | |
| `nvidia-primus-vk-wrapper`, `bumblebee-nvidia` | есть | — | устарело, не нужно |
| `linux-image-amd64` | 6.12.117 / security 6.12.121 | 7.3.4 | |
| `firmware-intel-graphics` | 20250410-2 | 20260916 | для Iris Xe |

Зависимости проверены по `debian/control` пакета 550.163.01-2 на sources.debian.org:
`nvidia-kernel-dkms` → `Depends: firmware-nvidia-gsp`; `nvidia-driver-full` → `nvidia-suspend-common`.
<https://sources.debian.org/src/nvidia-graphics-drivers/550.163.01-2/debian/control/>

Что говорит Debian wiki (<https://wiki.debian.org/NvidiaGraphicsDrivers>, last modified 2026-12-07):

- Таблица «Community driver recommendations for Trixie & Bookworm»: для **Turing, Ampere, Ada/Hopper,
  Blackwell** рекомендован «NV DC driver v595 or the most recent… open flavor».
- Про Debian 550: «This version is no longer maintained and contains several security issues. It should
  be used only in properly isolated, trusted environments.»
- Про open-вариант 550 в trixie: «As of kernel 6.12.100, the open flavor of this driver (550.163.01-2)
  no longer compiles (1143204)».
- Про backports 550: «As of kernels 6.19.x… (550.163.01-4~bpo13+1) no longer compiles».
- Как ставить NV DC: `cuda-keyring` → `apt update && apt dist-upgrade` (репо NVIDIA подменяет
  некоторые системные пакеты, «most notably DKMS») → по желанию `nvidia-driver-pinning-<ver>` →
  `apt install nvidia-open`.
- Репо NVIDIA debian13 сейчас содержит `nvidia-open` 595.91.07, 610.43.02, 610.57.04, 615.71.09/10,
  620.70.06/10, а также `nvidia-driver-pinning-595/610/615/620`
  (<https://developer.download.nvidia.com/compute/cuda/repos/debian13/x86_64/>).
  В таблице вики v580 — LTS до июня 2028, v590+ только Turing+.
- Secure Boot: надо зарегистрировать MOK для подписи DKMS-модулей (раздел SecureBoot той же вики).

Сравнение:

| | A: NV DC `nvidia-open` 595+ (репо NVIDIA) | B: Debian `nvidia-driver` 550 (proprietary) |
|---|---|---|
| Поддержка | актуальная ветка | «no longer maintained», дыры безопасности |
| Модули для Ada | open (рекомендованы NVIDIA и вики) | проприетарные (open-550 сломан на 6.12.100+) |
| KMS (`modeset`) | включён по умолчанию (README 595: «enabled by default») | **выключен по умолчанию** (README 550, гл. KMS) → нужен `modeset=1` |
| Сон | `/etc/modprobe.d/nvidia.conf` из пакета уже содержит `UseKernelSuspendNotifiers=1`, `PreserveVideoMemoryAllocations=1`, `EnableS0ixPowerManagement=1`, `TemporaryFilePath=/var/tmp` | всё закомментировано в `/etc/nvidia/nvidia-options.conf`; нужны `nvidia-suspend-common` и правки |
| dGPU засыпает после отключения монитора с dGPU-порта при `fbdev=1` | исправлено в **595.45.04** (open-gpu-kernel-modules#759) | баг есть; обход — `fbdev=0` |
| VRAM-профиль `GLVidHeapReuseRatio` | ключ документирован, штатные правила есть (без niri) | ключ **не документирован** в key-documentation 550; строка `VidHeapReuseRatio` в `libnvidia-glcore.so.550.163.01` есть → работает ли, проверить на железе |
| Ядро из backports | работает («These drivers usually work fine with kernels from Backports») | 550-bpo не собирается на 6.19+ |
| Цена | сторонний apt-репо, подмена DKMS, «FrankenDebian-ish» | всё из Debian |

**Рекомендация: A**, ветка 620 (или 595 через `nvidia-driver-pinning-595` для консерватизма).
**Запасной вариант: B**, если репо NVIDIA сломает обновления. Тогда `nvidia-kernel-dkms` + `nvidia-driver`
+ `nvidia-suspend-common` и только ядро 6.12 из trixie.

Источники для таблицы:

- README 550, KMS: «NVIDIA's DRM KMS support… is disabled by default»
  <https://download.nvidia.com/XFree86/Linux-x86_64/550.163.01/README/kms.html>
- README 595, KMS: «enabled by default» <https://download.nvidia.com/XFree86/Linux-x86_64/595.58.03/README/kms.html>
- modprobe-файл 620 — из распакованного `nvidia-kernel-support_620.70.10-1_amd64.deb`
- баг fbdev / RTD3: <https://github.com/NVIDIA/open-gpu-kernel-modules/issues/759>; ответ NVIDIA от
  2026-03-07: «the fix should be out in the 595.45.04 driver»; от 2026-03-11: «did not backport… to 580»

### 2.2 Параметры модулей (что писать в `conf.d/nvidia/modprobe-nvidia.conf`)

| Параметр | Вариант A (NV DC 595+/620) | Вариант B (Debian 550) | Источник |
|---|---|---|---|
| `nvidia-drm modeset=1` | уже по умолчанию | **нужен** | README kms 550/595; Debian wiki → Wayland configuration |
| `nvidia-drm fbdev=1` | по умолчанию; с 595.45.04 не мешает RTD3 | вики требует для Wayland; **на гибриде лучше `fbdev=0`** (иначе после подключения монитора к dGPU-порту GPU не засыпает) | Debian wiki; open-gpu-kernel-modules #759, #999 |
| `NVreg_PreserveVideoMemoryAllocations=1` | в `nvidia.conf` пакета | раскомментировать; вики: «mandatory for Wayland» для проприетарного, но «On some Optimus laptops… may break things» | Debian wiki → Suspend; README 550 гл. 21 |
| `NVreg_TemporaryFilePath=/var/tmp` | в пакете | добавить (в trixie `/tmp` = tmpfs) | Debian wiki |
| `NVreg_EnableS0ixPowerManagement=1` | в пакете | по желанию, если платформа S0ix (проверка `acpidump`/`iasl`, «Low Power S0 Idle») | Debian wiki; README 550 гл. 21 |
| `NVreg_UseKernelSuspendNotifiers=1` | в пакете; **сервисы `nvidia-suspend/hibernate/resume` выключить** | нет (только open 595+) | Debian wiki, «Versions 595 and 610» / «from 615» |
| `NVreg_DynamicPowerManagement` | **не трогать**: по умолчанию 0x03 = fine-grained на Ampere+ ноутбуках | так же | README 550, гл. 22: «0x03… For Ampere or later notebooks… translates to fine-grained» |
| udev `power/control=auto` | не нужно: «For Ampere or later notebooks… runtime D3 power management is enabled by default» | так же | README 550 гл. 22 |

Тонкость Debian 550: пакет переименовывает модули (`nvidia-current*.ko`), а его собственный шаблон
опций пишет `options nvidia-current …` (`debian/nvidia-options.conf.in`). Вики при этом даёт
`options nvidia-drm modeset=1`. `modprobe.d(5)` допускает в `options` имя-алиас. **Проверить на
железе:** `cat /sys/module/nvidia_drm/parameters/{modeset,fbdev}` и `cat /proc/driver/nvidia/params`.
Если не применилось, писать в Debian-шаблон `/etc/nvidia/nvidia-options.conf`.

Initramfs: в Debian модули NVIDIA в initramfs не попадают, поэтому параметры ядра в GRUB не нужны,
хватает `/etc/modprobe.d` (Debian wiki, Wayland). Шапка `nvidia.conf` из пакета NVIDIA 620 говорит
«run update-initramfs -u after editing».

### 2.3 Сон / гибернация

- Механизм `PreserveVideoMemoryAllocations=1` + `/proc/driver/nvidia/suspend` + systemd-сервисы
  `nvidia-suspend.service`, `nvidia-hibernate.service`, `nvidia-resume.service` описан в README 550,
  гл. 21 (<https://download.nvidia.com/XFree86/Linux-x86_64/550.163.01/README/powermanagement.html>).
- В Debian 550 сервисы и drop-in `systemd-suspend.service.d/nvidia.conf`
  (`SYSTEMD_SLEEP_FREEZE_USER_SESSIONS=false`) приходят из `nvidia-suspend-common`.
  `debian/rules` ставит юниты через `dh_installsystemd --no-start`, то есть они включаются, но не
  стартуют. Пакет **не тянется** `nvidia-driver`, его надо поставить явно.
- В NV DC 595+ open с `UseKernelSuspendNotifiers=1` сервисы устарели, вики велит их **отключить**.
  `nvidia-suspend-common_620` в репо NVIDIA — пустой переходный пакет. Drop-in «nofreeze» лежит в
  `xserver-xorg-video-nvidia_620`.
- Риски гибрида:
  - вики предупреждает, что `PreserveVideoMemoryAllocations` на некоторых Optimus «may break things»;
  - nixos-hardware для ga402x (RTX 4060) держит `powerManagement` выключенным, «works a few times, then
    hangs»;
  - niri #4613: монитор на NVIDIA-USB-C после сна «No Signal», лечится
    `niri msg output … off/on`; воспроизводится и на sway/cosmic, фикс в smithay, в релизе niri его
    ещё нет (<https://github.com/niri-wm/niri/issues/4613>).

  → **Проверять на железе.**

### 2.4 Специфика niri

- **VRAM-профиль** обязателен: «Niri should use on the order of 100 MiB of VRAM… if you see anywhere
  close to 1 GiB… you are likely hitting this issue». Рецепт: JSON с `procname = "niri"`,
  `GLVidHeapReuseRatio = 0` в `/etc/nvidia/nvidia-application-profiles-rc.d/`.
  <https://yalter.github.io/niri/Nvidia.html>
  Ключ появился в 565.77: «Added a new application profile key, "GLVidHeapReuseRatio"…»
  (<https://www.nvidia.com/en-us/drivers/details/237587/>). В штатном rc 620.70.10 правила для niri
  нет (проверено распаковкой), поэтому файл нужен в обоих вариантах. На 550 эффект **проверить**:
  `nvidia-smi` или `nvtop` смотрят VRAM niri. Важно: эти утилиты будят dGPU (§2.5).
- **`render-drm-device` не нужен**, если внешний Xiaomi подключён к **левому TB4 (Intel)**. Тогда всё
  рендерится на Intel, а NVIDIA ничего не выводит. По FAQ niri, рендер на dGPU нужен только при лагах
  монитора на dGPU-порту: «Keep in mind that using the discrete GPU for rendering will make the
  laptop's battery deplete much faster» (<https://yalter.github.io/niri/FAQ.html>). Автовыбор dGPU YaLTeR
  отклонил: «The current default works as intended… Rendering on the dGPU causes massively more battery
  drain» (<https://github.com/niri-wm/niri/pull/3678>). Известные баги рендера на dGPU с панелью на
  Intel:
  - #4374: белый экран eDP из-за 10-bit; есть debug-флаг `disable-10bit-output`;
  - #4858: перекос окон iGPU-клиентов, оказался рассинхроном версий драйвера.
- **`ignore-drm-device`** (с 25.11): «List DRM devices that niri will ignore»
  (<https://yalter.github.io/niri/Configuration:-Debug-Options.html>). Если внешний монитор всегда на TB4,
  можно велеть niri вообще не открывать NVIDIA. Это самый надёжный способ не будить dGPU, но тогда
  HDMI и правый USB-C работать не будут. Вариант для `nvidia-gpu.kdl`. Номер `renderD12x` проверить на
  железе.

### 2.5 Засыпает ли dGPU под niri (факты vs проверить)

Факты:

- RTD3 fine-grained включён по умолчанию на Ampere+ ноутбуках с Coffee Lake+ (README 550, гл. 22,
  <https://download.nvidia.com/XFree86/Linux-x86_64/550.163.01/README/dynamicpowermanagement.html>).
- dGPU не засыпает, пока «it is driving a display» или работает CUDA (там же).
- `fbdev=1` + хотплаг монитора на dGPU-порту не дают уйти в D3 до 595.45.04 (#759). В #999 пользователь
  niri с 590 + `fbdev=0` всё равно не получал D3cold, потом перестал воспроизводиться
  (<https://github.com/niri-wm/niri/issues/3265>).
- PR niri #4346 «dynamically suspend idle secondary GPUs»: автор пишет, что на RTX 5060 «the NVIDIA dGPU
  stayed awake with no display and no workload». PR закрыт **не смёрженным** (LLM-policy)
  (<https://github.com/niri-wm/niri/pull/4346>). То есть в niri нет кода, который специально
  отпускает dGPU.
- Мониторинг будит dGPU: `nvidia-smi`, `nvtop`, виджеты температуры. В #3265 причиной был
  DankMaterialShell. **Noctalia v5 dGPU не будит:** «never runs nvidia-smi… Skipped while a hybrid
  laptop's dGPU sleeps; the iGPU is reported instead»
  (<https://docs.noctalia.dev/noctalia/services/system-monitor/>). В v4 это был баг #1052.

Проверка на железе (Arch wiki PRIME, <https://wiki.archlinux.org/title/PRIME>):

- `cat /sys/bus/pci/devices/0000:01:00.0/power/runtime_status` → должно быть `suspended`;
- если там `active`, смотреть, растёт ли `runtime_suspended_time`;
- `cat /proc/driver/nvidia/gpus/0000:01:00.0/power` (Runtime D3 status);
- кто держит GPU: `lsof +c0 /dev/nvidia*` («doesn't wake up the GPU», в отличие от `nvidia-smi`).

Если при мониторе на TB4 не засыпает, по очереди пробовать: `fbdev=0` → `ignore-drm-device` NVIDIA в
niri → поиск процесса через `lsof`.

### 2.6 Как запустить одну программу на dGPU

- Переменные (README 550, гл. 35, <https://download.nvidia.com/XFree86/Linux-x86_64/550.163.01/README/primerenderoffload.html>):
  - `__NV_PRIME_RENDER_OFFLOAD=1` (для Vulkan и EGL этого достаточно);
  - для GLX ещё `__GLX_VENDOR_LIBRARY_NAME=nvidia`;
  - `__VK_LAYER_NV_optimus=NVIDIA_only` ставит NVIDIA первой в списке Vulkan.

  Глава написана под X, но Arch wiki даёт те же переменные для Wayland: «If you are using a Wayland
  compositor and unable to start applications on the dGPU… make sure modesetting is enabled».
- **`prime-run` в Debian нет.** Поиск по содержимому trixie находит только
  `/usr/share/fish/completions/prime-run.fish`
  (<https://packages.debian.org/search?searchon=contents&keywords=prime-run&suite=trixie>). Поэтому свой
  скрипт из `conf.d/nvidia/` по образцу NixOS `nvidia-offload`: 4 `export` + `exec "$@"`.
- **switcheroo-control 2.6** (trixie) для драйвера nvidia отдаёт именно эти переменные: в
  `src/switcheroo-control.c` есть `__GLX_VENDOR_LIBRARY_NAME=nvidia`, `__NV_PRIME_RENDER_OFFLOAD=1`,
  `__VK_LAYER_NV_optimus=NVIDIA_only`. `switcherooctl launch` работает с любым лаунчером
  (<https://gitlab.freedesktop.org/hadess/switcheroo-control>). `PrefersNonDefaultGPU` в `.desktop`
  уважают GNOME/KDE/Cinnamon/COSMIC/Budgie (Arch wiki). **В Noctalia поддержку `PrefersNonDefaultGPU`
  не нашёл.** Есть только `launch_apps_custom_command`, который оборачивает *все* запуски
  (<https://docs.noctalia.dev/noctalia/configuration/shell/>), так что для одной программы это не
  подходит.
- **Vulkan / DXVK:**
  - `MESA_VK_DEVICE_SELECT=10de:2860` (Mesa device-select layer,
    <https://docs.mesa3d.org/envvars.html>);
  - для Proton `DXVK_FILTER_DEVICE_NAME="RTX 4070"` (Arch wiki PRIME).
- **Steam (deb):** Launch Options игры:
  `__NV_PRIME_RENDER_OFFLOAD=1 __GLX_VENDOR_LIBRARY_NAME=nvidia __VK_LAYER_NV_optimus=NVIDIA_only %command%`
  (Arch wiki PRIME).
- **Steam (flatpak):** нужны расширения `org.freedesktop.Platform.GL.nvidia-<версия>` и `GL32` ровно
  под версию модуля (`/sys/module/nvidia/version`). Flatpak ставит их сам при `flatpak update`
  (<https://docs.flatpak.org/en/latest/extension.html>). На flathub есть и `…nvidia-550-163-01`, и
  `…nvidia-620-70-10` (HTTP 200 на refs). Переменные те же, через Launch Options.
- **Blender:** Cycles на CUDA/OptiX требует `libcuda1` и `libnvoptix1`. В Debian они входят в
  `nvidia-driver-full`, в репо NVIDIA — в `nvidia-open` / `cuda-drivers`. Viewport на dGPU — через
  `prime-run blender`.

### 2.7 MUX / «только dGPU» на GU604VI

- ASUS: «MUX Switch + NVIDIA Advanced Optimus» (<https://rog.asus.com/laptops/rog-zephyrus/rog-zephyrus-m16-2023-series/spec/>).
  Переключение: BIOS → Advanced → Display Mode → **dGPU Only / Dynamic**, или Armoury Crate → GPU Mode
  «Ultimate» (<https://www.asus.com/ph/support/faq/1049763/>, FAQ про GU604V).
- Из Linux: `asus-wmi` `/sys/devices/platform/<platform>/gpu_mux_mode` (0 = discrete, 1 = hybrid,
  нужна перезагрузка; ядро ≥6.1, помечено «DEPRECATED… use asus-armoury»)
  (<https://www.kernel.org/doc/Documentation/ABI/testing/sysfs-platform-asus-wmi>).
- Что меняется в режиме dGPU Only:
  - eDP-панель подключена к NVIDIA, niri по умолчанию рендерит на NVIDIA, копий между GPU нет (FAQ
    niri), `render-drm-device` не нужен;
  - **dGPU не спит никогда** → батарея заметно хуже;
  - подсветка идёт через NVIDIA/EC.
- Динамическое переключение Advanced Optimus без перезагрузки на Linux: **поддержки не нашёл**.
- Подсветка: ядро само выбирает `nvidia_wmi_ec`, если прошивка его поддерживает (`video_detect.c`,
  ветка 6.12: «Special cases such as nvidia_wmi_ec… if (nvidia_wmi_ec_present) return
  acpi_backlight_nvidia_wmi_ec»,
  <https://git.kernel.org/pub/scm/linux/kernel/git/stable/linux.git/tree/drivers/acpi/video_detect.c?h=linux-6.12.y>).
  Поэтому `acpi_backlight=nvidia_wmi_ec`, скорее всего, **не нужен**. Проверить
  `ls /sys/class/backlight`. Для гибридного режима ориентир — nixos-hardware gu605my
  (`i915.enable_dpcd_backlight=1` и т. д., §1.4). Это слой хоста.

---

## 3. Факты vs проверить на железе

**Факты (с источником выше):**

- версии пакетов;
- `firmware-nvidia-gsp` ставится зависимостью;
- 550 KMS выключен по умолчанию, 595 включён;
- open-550 сломан на 6.12.100+;
- вики рекомендует NV DC open 595+ для Ada;
- `prime-run` в Debian отсутствует;
- в штатном профиле 620 нет niri;
- баг fbdev/RTD3 исправлен в 595.45.04;
- RTD3 fine-grained по умолчанию на Ada-ноутбуках;
- unapply снимает файлы по окружению независимо от папки;
- `[bootstrap.files]` без variants;
- nixos-hardware без GU604;
- модули компоновщиков в NixOS без NVIDIA.

**Проверить на железе / ВМ:**

1. `runtime_status` = `suspended` под niri с монитором на TB4; влияние `fbdev`.
2. Применились ли опции на Debian 550 (`/sys/module/nvidia_drm/parameters/*`, `/proc/driver/nvidia/params`).
3. VRAM niri до и после JSON-профиля (особенно на 550).
4. Сон и пробуждение: `PreserveVideoMemoryAllocations` на этом Optimus; монитор на NVIDIA-порту после сна.
5. Номера `renderD128/129` и `card*`; какой порт какой GPU (`/sys/class/drm/card*-*/status`).
6. Подсветка mini-LED в гибриде (`/sys/class/backlight`).
7. MUX через `gpu_mux_mode` на 6.12.
8. Грузится ли `conf.d/nvidia/` без `mise.toml` (`mise -E nvidia config ls`).
9. Secure Boot + MOK для DKMS.

---

## 4. Источники

- mise: <https://mise.en.dev/bootstrap/modules.html>, <https://mise.en.dev/configuration.html#conf-d-folders>,
  <https://mise.en.dev/dotfiles/managed.html#only-for-a-profile>, <https://mise.en.dev/bootstrap/files.html>,
  <https://mise.en.dev/bootstrap/packages/apt.html>
- jdx: <https://github.com/jdx/mise/discussions/15148>, <https://github.com/jdx/mise/discussions/15123>,
  <https://github.com/jdx/mise/discussions/13934>
- Репо: <https://github.com/TechDufus/dotfiles> (`modules/btop/mise.omarchy.toml`, `modules/k9s/mise.omarchy.toml`,
  `modules/omarchy/mise.omarchy.toml`), <https://github.com/eggplants/mb>
- NixOS: <https://github.com/NixOS/nixos-hardware/tree/master/asus/zephyrus> (gu603h, gu605my, ga402x/nvidia,
  shared/backlight.nix), <https://github.com/NixOS/nixos-hardware/tree/master/common/gpu/nvidia>,
  <https://github.com/NixOS/nixpkgs/blob/master/nixos/modules/hardware/video/nvidia.nix>,
  <https://github.com/NixOS/nixpkgs/blob/master/nixos/modules/programs/wayland/niri.nix>,
  <https://github.com/sodiboo/niri-flake/blob/main/docs.md>
- niri: <https://yalter.github.io/niri/Nvidia.html> (исходник `docs/wiki/Nvidia.md`, репо переехало в
  `niri-wm/niri`), FAQ, Debug Options; issues/PR #3674, #3678, #4708, #4374, #4858, #3265, #4346, #4613
- NVIDIA: README 550.163.01 (гл. 21 powermanagement, 22 dynamicpowermanagement, 35 primerenderoffload,
  kms, gsp) <https://download.nvidia.com/XFree86/Linux-x86_64/550.163.01/README/>; README 595 kms;
  <https://github.com/NVIDIA/open-gpu-kernel-modules/issues/759>, #999;
  <https://github.com/NVIDIA/egl-wayland/issues/126>; 565.77 release notes
  <https://www.nvidia.com/en-us/drivers/details/237587/>; репо
  <https://developer.download.nvidia.com/compute/cuda/repos/debian13/x86_64/>
- Debian: <https://wiki.debian.org/NvidiaGraphicsDrivers>, bug <https://bugs.debian.org/1143204>, исходники
  пакета <https://sources.debian.org/src/nvidia-graphics-drivers/550.163.01-2/debian/>, madison,
  `modprobe.d(5)` <https://manpages.debian.org/trixie/kmod/modprobe.d.5.en.html>
- Прочее: Arch wiki PRIME <https://wiki.archlinux.org/title/PRIME>; Mesa envvars; Flatpak extensions;
  switcheroo-control; Noctalia system monitor; ASUS spec/FAQ; kernel ABI asus-wmi; `video_detect.c`

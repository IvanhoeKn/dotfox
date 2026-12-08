# Питание ноутбука и драйверы/прошивки на Debian 13 (trixie) для niri + Noctalia v5

> Исследование 2026-12-08. Ничего не устанавливалось. Версии сверены через
> `https://qa.debian.org/madison.php?package=<p>&s=trixie,trixie-backports&text=on`.
> Машины: **work-laptop** = ASUS ROG Zephyrus M16 GU604VI (i9-13900H, Iris Xe + RTX 4070, AX211, ALC285 + 2× CS35L41);
> **vivobook** = ASUS Vivobook, Intel 13 gen, только Intel-графика, Wi-Fi неизвестен.
> Пометки: **[факт]** — подтверждено источником; **[вывод]** — моя рекомендация; **[проверить]** — решается только на железе.

## TL;DR — короткий ответ Сёме

**Ковыряться почти не надо, в отличие от Arch пятилетней давности.** Ядро само держит `intel_pstate` в
active/HWP-режиме, драйверы Wi-Fi/BT/звука/графики уже в ядре, а установщик Debian 13 сам ставит
нужные прошивки и микрокод. Остаётся 4–5 осознанных решений, их можно один раз записать в репо:

1. **Один демон профилей питания: `power-profiles-daemon` (ppd).** Его понимает виджет Noctalia. TLP,
   tuned и auto-cpufreq не нужны, они конфликтуют с ppd.
2. **Лимит заряда 80 % на ASUS:** файл udev-правила + sleep-хук в `[bootstrap.files]`. UPower в trixie
   для ASUS этого не умеет, поэтому тумблер Noctalia, скорее всего, не появится (подробности в §1.6).
3. **NVIDIA:** dGPU должна засыпать (RTD3) — на батарее это главный пункт. Плюс настройки сна драйвера.
4. **Крышка:** дефолты logind уже делают то, что нужно (с внешним монитором — не спать). Фиксируем их
   drop-in-файлом для наглядности.
5. **Прошивки:** установщик поставит их сам. Для воспроизводимости явно перечисляем пакеты в
   hardware-слоях. Isenkram — только как проверка.

---

## 1. Управление питанием

### 1.1. Что есть в Debian 13 и что с чем конфликтует

| Инструмент | trixie | trixie-backports | Что делает | Конфликт (в Debian-пакете) |
|---|---|---|---|---|
| power-profiles-daemon | **0.30-1.1** | — | 3 профиля по D-Bus: меняет EPP/EPB и `platform_profile` | `Conflicts: laptop-mode-tools, tlp`; юнит `Conflicts=tuned.service tlp.service auto-cpufreq.service system76-power.service` |
| tlp (+tlp-rdw) | 1.8.0-1 | **1.10.2-2~bpo13+1** (+ `tlp-pd`) | множество sysfs-настроек: ASPM, runtime PM, USB autosuspend, пороги заряда | `Conflicts: laptop-mode-tools, tuned` (1.8 ещё и `power-profiles-daemon`) |
| tlp-pd | — | 1.10.2-2~bpo13+1 | замена ppd: тот же D-Bus API, `Provides: power-profiles-daemon` | `Conflicts: power-profiles-daemon, tuned-ppd` |
| tuned / tuned-ppd | 2.25.1-1 | — | адаптивный тюнинг; `tuned-ppd` — совместимый с ppd слой | `tuned-ppd: Conflicts: power-profiles-daemon; Provides: power-profiles-daemon` |
| auto-cpufreq | **нет** (есть только в forky/sid 3.2.0-1) | — | динамика частот по нагрузке и батарее | юнит ppd конфликтует с ним |
| thermald | 2.5.9-1 | 2.5.13-1~bpo13+1 | термоконтроль Intel (RAPL, DPTF-таблицы) | формального конфликта нет |
| powertop | 2.15-4 | — | анализ + `--auto-tune` | перетирает настройки TLP/ppd |
| upower | 1.90.9-1 | — | батарея по D-Bus (нужен Noctalia) | — |

Источники: madison (см. шапку); зависимости — `apt-cache show` и https://packages.debian.org/trixie/tuned-ppd;
юнит ppd — https://gitlab.freedesktop.org/upower/power-profiles-daemon/-/blob/main/data/power-profiles-daemon.service.in;
auto-cpufreq: madison показывает только forky/sid, и пакет стоит в очереди на autoremoval из testing — https://tracker.debian.org/pkg/auto-cpufreq.

**Правило ArchWiki: запускать только один такой инструмент.**
https://wiki.archlinux.org/title/Power_management#Userspace_tools — «Only run **one** of these tools to avoid possible conflicts».

### 1.2. Что рекомендуют апстримы в 2026

- **ppd** — дефолт GNOME/KDE, разработка активна (коммиты в main от 2026-12-05). Последний релиз 0.30
  (2025-02-18) — он и лежит в trixie. https://gitlab.freedesktop.org/upower/power-profiles-daemon
  - Начиная с 0.21 ppd учитывает питание: в профиле *balanced* от батареи ставит EPP `balance_power`
    и EPB 8, от сети — `balance_performance`. С 0.20 одновременно управляет CPU (intel_pstate) и
    ACPI `platform_profile`. С 0.30 появились `powerprofilesctl configure-battery-aware` и `configure-action`.
    https://gitlab.freedesktop.org/upower/power-profiles-daemon/-/raw/0.30/NEWS
  - На Intel ppd работает через intel_pstate в active-режиме с HWP (или через EPB). https://gitlab.freedesktop.org/upower/power-profiles-daemon#operations-on-intel-based-machines
- **TLP** (автор linrunner): «ppd — это троттлинг CPU, полезный под нагрузкой. Настроек для простоя у него нет,
  а TLP экономит именно в простое». Совет автора: сравнить на своём железе.
  С версии 1.9 `tlp-pd` полностью заменяет ppd по D-Bus. https://linrunner.de/tlp/faq/ppd.html
  Последний релиз — 1.11.0 (2026-11-12), в Debian backports — 1.10.2.
- **tuned-ppd** — в Fedora с F41 используется по умолчанию вместо ppd (предложение и спор по нему — по ссылкам
  в https://wiki.archlinux.org/title/CPU_frequency_scaling#tuned).
- **Framework/AMD** (Mario Limonciello): лучше ppd, потому что «агрессивные» дефолты runtime PM в TLP
  мешают сну. Цитата есть в TLP FAQ (ссылка выше). К Intel+ASUS напрямую не относится.
- **asusctl/asusd** тоже управляет `platform_profile` и конфликтует с ppd — нужно отключить одно из двух.
  https://wiki.archlinux.org/title/Asusctl#Power_profiles. Debian asusctl официально не поддерживает
  («Only Fedora … and OpenSUSE Tumbleweed officially») — https://asus-linux.org/faq/; в Debian пакета нет (madison пусто).

**[вывод] Для Сёмы — ppd.** Причины: он есть в trixie main и ставится одной строкой; Noctalia управляет
им из коробки (виджет `power_profile`, IPC `noctalia msg power-set|power-cycle`, нужен D-Bus
`org.freedesktop.UPower.PowerProfiles` — https://docs.noctalia.dev/noctalia/ipc/system-controls/#power-profile);
при этом ppd сам переключается на экономный EPP от батареи и сам дёргает ASUS `platform_profile`.
Это вариант «поставил и забыл». **TLP через `tlp-pd`** (backports) — запасной путь, если замеры покажут,
что в простое ppd проигрывает. Noctalia тоже будет его видеть (тот же D-Bus API — https://github.com/linrunner/TLP/blob/1.10.2/tlp-pd.in),
но это уже пакеты из backports и много настроек.

### 1.3. intel_pstate + EPP на 13-м поколении

- В режиме **active с HWP** intel_pstate используется по умолчанию для CPU с HWP, а 13900H — именно такой.
  Губернатор `powersave` здесь — это не «медленно»: решение о частоте принимает железо по подсказке EPP.
  https://docs.kernel.org/admin-guide/pm/intel_pstate.html ; https://wiki.archlinux.org/title/CPU_frequency_scaling#Autonomous_frequency_scaling
- EPP лежит в `/sys/devices/system/cpu/cpu*/cpufreq/energy_performance_preference`. Его выставляет ppd,
  руками трогать не нужно.
- intel_pstate поддерживает гибридные CPU (P+E ядра), если включён HWP. EAS включается только на гибридах **без** SMT,
  а у 13900H SMT есть. Ничего настраивать не надо (тот же документ, раздел «Support for Hybrid Processors»).
- `intel-lpmd` (выключает P-ядра в простое) в Debian отсутствует (madison пусто). Пропускаем.

### 1.4. thermald на 13-м поколении

- Что делает thermald: держит температуру через RAPL/P-state/powerclamp и читает OEM-таблицы DPTF
  (режим `--adaptive`). На ноутбуках Tiger Lake и **ASUS X1504VAP (Raptor Lake-U, то есть Vivobook)**
  отмечен прирост производительности: он поднимает лимиты RAPL выше тех, что отдаёт ACPI.
  https://wiki.archlinux.org/title/CPU_frequency_scaling#thermald
- На ASUS с режимами EC/`platform_profile` пользователи жалуются, что thermald «держит температуру
  минимальной и борется» с режимом performance — https://github.com/dominiksalvet/asus-fan-control/issues/151 (это анекдот, не официальная позиция).
- Апстрим жив (последний push 2026-12-05) — https://github.com/intel/thermal_daemon.
- **[вывод]** work-laptop (ROG): **не ставить**, вентиляторами и лимитами управляет ASUS EC через `platform_profile`.
  Vivobook: можно попробовать как эксперимент, если CPU троттлит раньше времени (сравнить `turbostat`/бенч с thermald и без).
  В базовый слой не включать. Debian-пакет в trixie 2.5.9 — **[проверить]** на Vivobook, есть ли DPTF-таблицы (`thermald --adaptive` в логе).

### 1.5. powertop --auto-tune: подводные камни

- Включает autosuspend для **всех** USB-устройств, в том числе мыши и клавиатуры: они «засыпают» и
  лагают или отваливаются. Поэтому ArchWiki даёт костыль `ExecStartPost`, который возвращает `on` для usbhid.
  https://wiki.archlinux.org/title/Powertop
- Вместе с TLP/ppd кто запустился последним, тот и прав. TLP перезаписывает настройки при каждой смене
  источника питания. https://linrunner.de/tlp/faq/powertop.html
- Оценки мощности по устройствам — «rough estimations», им нельзя верить как замеру (там же).
- **[вывод]** powertop поставить **только для диагностики**: интерактивный режим и
  `powertop --auto-tune-dump`, чтобы посмотреть, что не так. Сервис `--auto-tune` не включать.

### 1.6. ASUS: platform_profile и лимит заряда

**platform_profile.** Модуль `asus-wmi` даёт `/sys/firmware/acpi/platform_profile` (quiet/balanced/performance),
и ppd ≥0.20 крутит его вместе с EPP. Ничего ставить не надо, проверка: `cat /sys/firmware/acpi/platform_profile_choices`.
(ppd README; конфликт с asusd — https://wiki.archlinux.org/title/Asusctl#Power_profiles)

**Лимит заряда (`charge_control_end_threshold`):**
- Работает через `asus_wmi` с ядра 5.4. **Сбрасывается в 100 при каждом выключении питания.** Атрибут
  появляется, только когда загрузится `asus-nb-wmi`, поэтому писать в него нужно после этого.
  https://wiki.archlinux.org/title/Laptop/ASUS#Battery_charge_threshold
- У ASUS есть только **порог остановки** (порога старта нет). Некоторые модели молча игнорируют всё,
  кроме 40/60/80, — значит, ставим **80**. При старте есть короткое окно, когда порог ещё не применён.
  https://linrunner.de/tlp/settings/bc-vendors.html#asus
- После сна (suspend) значение сохраняется, после **гибернации** сбрасывается. Нужен sleep-хук.
  https://wiki.archlinux.org/title/Laptop/ASUS#Persist_after_hibernation

Способы сделать лимит постоянным:

| Способ | Плюсы | Минусы |
|---|---|---|
| **udev-правило + хук `system-sleep`** (рецепт ArchWiki) | 2 простых файла в `[bootstrap.files]`, без демонов, совместимо с ppd | нет GUI-тумблера |
| TLP (`STOP_CHARGE_THRESH_BAT0=80`) | штатно, умеет `tlp fullcharge` | TLP 1.8 в trixie конфликтует с ppd. Нужен bpo 1.10 + `tlp-pd` вместо ppd |
| asusctl (`asusctl battery limit 80`) | GUI в rog-control-center | в Debian нет, надо собирать (Rust), конфликтует с ppd |
| **Noctalia** (Control Center → Power → «Battery charging») | GUI | см. ниже — на trixie для ASUS, скорее всего, **не заработает** |

**Noctalia и лимит заряда — важная деталь.** С v5.1 (PR #3829, merged 2026-08-19, https://github.com/noctalia-dev/noctalia/pull/3829)
в Control Center → Power есть карточка порогов. Сама Noctalia в sysfs **не пишет**: она включает/выключает
*пресет UPower* через D-Bus. А UPower в trixie — версия **1.90.9**, где:
- udev-правило `60-upower-battery.rules` импортирует `CHARGE_LIMIT` только при наличии
  `charge_control_start_threshold` (https://gitlab.freedesktop.org/upower/upower/-/raw/v1.90.9/rules/60-upower-battery.rules). У ASUS этого файла нет, значит
  `ChargeThresholdSupported=false`;
- поддержку «только end threshold» добавили лишь в **UPower 1.91.2** (MR !310, «Add charge limit support for systems
  providing only charge_control_end_threshold»), а «Fix for Asus Battery Charge Threshold Detection» — в 1.91.3.
  https://gitlab.freedesktop.org/upower/upower/-/raw/master/NEWS ; https://gitlab.freedesktop.org/upower/upower/-/merge_requests/310
- В trixie-backports upower нет (madison).

**[вывод/проверить]** По исходникам 1.90.9 (`up-device-supply-battery.c`) видно, что UPower начнёт считать порог
поддерживаемым, если у устройства просто **есть udev-свойство `CHARGE_LIMIT`**. Формат `"_,80"`: `_` отключает порог старта,
UPower пишет только `charge_control_end_threshold`, а состояние «включено» хранит в
`/var/lib/upower/charging-threshold-status` и восстанавливает при старте. Значит, правило вида
`SUBSYSTEM=="power_supply", KERNEL=="BAT0", ENV{CHARGE_LIMIT}="_,80"` теоретически оживит тумблер Noctalia
на trixie. **На железе не проверено** — это эксперимент, а не базовый путь.

Базовый путь (ArchWiki), два файла для `[bootstrap.files]`:

```text
# /etc/udev/rules.d/90-asus-charge-limit.rules
ACTION=="add", KERNEL=="asus-nb-wmi", RUN+="/bin/sh -c 'echo 80 > /sys/class/power_supply/BAT0/charge_control_end_threshold'"

# /usr/lib/systemd/system-sleep/asus-charge-limit   (chmod +x)
#!/bin/sh
case "$1" in post) echo 80 > /sys/class/power_supply/BAT0/charge_control_end_threshold ;; esac
```
Имя батареи (BAT0/BAT1/BATT) — **[проверить]** `ls /sys/class/power_supply/`. Применение: `cat .../status` → `Not charging` выше 80 %.
Подходит обоим ASUS (Zephyrus и Vivobook — оба на `asus-wmi`) → кладём в общий слой `asus` или в оба host-слоя.

### 1.7. NVIDIA dGPU: RTD3 — главный фактор батареи на work-laptop

- В драйвере 550 RTD3 по умолчанию `NVreg_DynamicPowerManagement=0x03` (fine-grained) для Ampere и новее (Ada — тоже).
  **dGPU не уснёт, пока к ней подключён дисплей** и пока работает CUDA-приложение.
  https://download.nvidia.com/XFree86/Linux-x86_64/550.163.01/README/dynamicpowermanagement.html
- Значит: внешний монитор на порту NVIDIA → dGPU всегда активна. Это ожидаемо, дома ноутбук от сети.
  В дороге без монитора dGPU должна быть в `suspended`.
- Ловушки:
  - `nvidia-smi` будит GPU. Noctalia sysmon `nvidia-smi` не вызывает, а NVML **пропускает, пока dGPU спит**.
    https://docs.noctalia.dev/noctalia/services/system-monitor/#gpu-data-sources
  - Описан случай, когда niri не давал NVIDIA уйти в D3cold, даже с `ignore-drm-device`: https://github.com/niri-wm/niri/issues/3265.
    У KDE похожая проблема с похожим решением.
  - На некоторых ASUS прошивка через ACPI NVPCF будит dGPU каждые ~23 с — https://github.com/NVIDIA/open-gpu-kernel-modules/issues/1564 (TUF A15).
    **[проверить]** счётчик `runtime_suspended_time`.
  - ArchWiki по похожему ROG Zephyrus M16 GU603Z: «Bad battery life: cannot power down NVIDIA GPU»; по Zephyrus M 2023 — «13–16 W draw possible with Nvidia module configuration».
    https://wiki.archlinux.org/title/Laptop/ASUS
  - Если RTD3 не работает: udev-правило `power/control=auto` для 10de:030000/030200 — https://wiki.archlinux.org/title/PRIME#PCI-Express_Runtime_D3_(RTD3)_Power_Management
- Сон с NVIDIA (вики Debian, trixie): в `/etc/modprobe.d/nvidia-options.conf` раскомментировать
  `NVreg_PreserveVideoMemoryAllocations=1` (для Wayland «mandatory»), при поддержке S0ix — `NVreg_EnableS0ixPowerManagement=1`,
  и **для trixie** добавить `options nvidia NVreg_TemporaryFilePath=/var/tmp` (там `/tmp` — tmpfs).
  Предупреждение вики: «On some Optimus laptops `NVreg_PreserveVideoMemoryAllocations` may break things» — это как раз наш случай, **[проверить]**.
  https://wiki.debian.org/NvidiaGraphicsDrivers#suspend-hibernate (raw: `?action=raw`)
- **Правка в `docs/hardware/work-laptop.md`:** прошивка GSP для проприетарного драйвера — это пакет `firmware-nvidia-gsp`
  (550.163.01), он приезжает зависимостью `nvidia-kernel-dkms`/`nvidia-open-kernel-dkms` — https://packages.debian.org/trixie/nvidia-kernel-dkms.
  `firmware-misc-nonfree` → `firmware-nvidia-graphics` — это прошивки для **nouveau**.

### 1.8. Сон: s2idle vs deep, крышка, гибернация

**s2idle vs deep.**
- Современные Intel-ноутбуки по умолчанию используют s2idle (S0ix, Modern Standby). Принудительный `deep` ArchWiki считает
  рискованным: «Manufacturers have stopped fixing bugs with the ACPI S3 state…».
  https://wiki.archlinux.org/title/Power_management/Suspend_and_hibernate#Changing_suspend_method
- Zephyrus M16 2023: `mem_sleep` = `[s2idle] deep` (S3 объявлен) — https://www.reddit.com/r/linuxquestions/comments/1c44uj6/
  Отчёты **противоречат друг другу**: на GU604V «deep (S3) does not resume… s2idle is reliable» —
  https://gist.github.com/tarik/815a86a70472f2813eef357d4d161042 ; на GU604VI, наоборот, `mem_sleep_default=deep` вылечил пробуждение
  (с проприетарной NVIDIA) — https://discussion.fedoraproject.org/t/2023-2024-asus-zephyrus-m16-laptop-wont-wake-from-sleep/180641
- **[вывод]** Начать с дефолтного s2idle, включить NVIDIA S0ix-опцию и замерить. Если засыпает плохо или батарея тает
  (>~1–2 %/ч), попробовать `deep` через `/etc/systemd/sleep.conf.d/` → `MemorySleepMode=deep` (ArchWiki).
- Как проверить S0ix: после сна должен расти `/sys/devices/system/cpu/cpuidle/low_power_idle_system_residency_us`.
  https://docs.kernel.org/firmware-guide/acpi/lpit.html
- Подвох из ArchWiki: **ddcutil может мешать S0i3** (EliteBook, 12 gen) — https://github.com/rockowitz/ddcutil/issues/429.
  Это касается DDC-яркости внешнего монитора в Noctalia: **[проверить]**, если сон «пустой».

**Крышка (logind, systemd 257 в trixie).** Дефолты:
`HandleLidSwitch=suspend`; `HandleLidSwitchDocked=ignore`; «docked» = док-станция **или подключено больше одного дисплея**;
`HandleLidSwitchExternalPower` по умолчанию игнорируется (тогда работает `HandleLidSwitch`); `HoldoffTimeoutSec=30s` после загрузки
и пробуждения. https://manpages.debian.org/trixie/systemd/logind.conf.5.en.html
niri сам гасит встроенную панель при закрытой крышке (`keep-laptop-panel-on-when-lid-is-closed` — флаг для обратного поведения).
https://github.com/niri-wm/niri/blob/main/docs/wiki/Configuration:-Switch-Events.md ; …/Configuration:-Debug-Options.md
Сама Noctalia крышкой не управляет, только блокирует экран по `PrepareForSleep` (см. `~/work/dotfiles/docs/research/monitors/noctalia.md` §4).

→ То, что хочет Сёма (внешний монитор + закрытая крышка = работаем, иначе спим), — **это уже дефолт**. Фиксируем явно:
```ini
# /etc/systemd/logind.conf.d/10-lid.conf
[Login]
HandleLidSwitch=suspend
HandleLidSwitchExternalPower=suspend
HandleLidSwitchDocked=ignore
```
**[проверить]**, видит ли logind монитор на порту NVIDIA:
`busctl get-property org.freedesktop.login1 /org/freedesktop/login1 org.freedesktop.login1.Manager Docked` → `true`.

**Гибернация без swap-раздела.**
- Нужен swap-**файл** не меньше образа (при 32 ГБ RAM — порядка 16–32 ГБ). Zram для гибернации не годится:
  его можно держать с более высоким приоритетом, но рядом нужен файл. https://wiki.archlinux.org/title/Power_management/Suspend_and_hibernate#Hibernation
- Рецепт Debian для initramfs-tools: `resume=UUID=… resume_offset=…` в GRUB **и** `/etc/initramfs-tools/conf.d/resume`, затем `update-initramfs`.
  https://wiki.debian.org/Hibernation/Hibernate_Without_Swap_Partition
  Автоматика systemd через EFI-переменную `HibernateLocation` описана в ArchWiki. Как она работает с Debian initramfs-tools — **не нашёл подтверждения**,
  поэтому надёжнее прописать явно.
- **С Secure Boot гибернация в Debian не работает** (kernel lockdown) — https://wiki.debian.org/Suspend.
  На work-laptop SB выключен. Состояние SB на Vivobook — **[проверить]**.
- После гибернации ASUS сбрасывает лимит заряда — хук выше это закрывает.
- **[вывод]** Гибернацию **не** делать в первой итерации. s2idle + лимит 80 % — этого достаточно. Включать, только если сон съедает батарею за ночь.

### 1.9. Что реально влияет на батарею (без шаманства)

1. **dGPU спит** (§1.7) — больше всего ватт.
2. **Аппаратное декодирование видео в браузере.** Firefox включает VA-API на Intel по умолчанию с версии 115
   (в trixie `firefox-esr` 153.5.1esr) — https://wiki.archlinux.org/title/Firefox#Hardware_video_acceleration. Проверка: `about:support` → *HARDWARE_VIDEO_DECODING*.
   На гибриде можно задать `MOZ_DRM_DEVICE=/dev/dri/renderD128` (Intel) — там же.
   Драйвер iHD: свободного `intel-media-va-driver` **достаточно для декодирования**, non-free нужен только для кодирования
   (https://wiki.debian.org/HardwareVideoAcceleration). `libva2` → Recommends `va-driver-all` → тянет `intel-media-va-driver`, то есть он ставится сам.
   Non-free (25.2.3, раздел `non-free`) — по желанию для кодирования/QSV. Проверка: `vainfo`.
3. **ppd на balanced** — от батареи он сам ставит `balance_power`. Для поездок power-saver одним кликом в Noctalia.
4. **240 Гц панель:** на батарее можно снизить до 60 Гц через niri `mode` в host-include. **[вывод]**: экономия на глаз ощутима, замер не нашёл.
5. Лимит заряда 80 % — для здоровья батареи, а не для автономности.
6. **Не запускать на постоянку** то, что будит dGPU или мешает S0ix (`nvidia-smi` в цикле, ddcutil-поллинг).

### 1.10. Минимальная рекомендуемая настройка (слои mise)

```
desktop  (общий для обоих ноутов)
  packages: power-profiles-daemon upower powertop(диагностика)
  files:    /etc/systemd/logind.conf.d/10-lid.conf
  services: power-profiles-daemon (включится сам из postinst; явно указать для наглядности)

asus  (или в host-слои work-laptop и vivobook)
  files:    /etc/udev/rules.d/90-asus-charge-limit.rules
            /usr/lib/systemd/system-sleep/asus-charge-limit (+x)

intel-gpu
  packages: intel-media-va-driver (или -non-free) vainfo intel-gpu-tools(диагностика)

nvidia-hybrid  (только work-laptop)
  files:    /etc/modprobe.d/nvidia-options.conf (PreserveVideoMemoryAllocations, S0ix, TemporaryFilePath=/var/tmp)
            + профиль GLVidHeapReuseRatio для niri (уже в плане)
  services: nvidia-suspend / nvidia-hibernate / nvidia-resume (в trixie, по вики, должны быть включены — проверить)
```
Не ставить: TLP, tuned, auto-cpufreq, thermald (на ROG), asusctl, сервис `powertop --auto-tune`.

### 1.11. Проверить на железе (чек-лист)

- [ ] `cat /sys/devices/system/cpu/intel_pstate/status` → `active`; `powerprofilesctl` показывает 3 профиля; EPP меняется при отключении зарядки.
- [ ] `cat /sys/firmware/acpi/platform_profile_choices` → `quiet balanced performance`; ppd его меняет.
- [ ] `ls /sys/class/power_supply/` → имя батареи; после перезагрузки и после сна `charge_control_end_threshold` = 80.
- [ ] Без внешнего монитора: `cat /sys/bus/pci/devices/0000:01:00.0/power/runtime_status` → `suspended`, `runtime_suspended_time` растёт; `/proc/driver/nvidia/gpus/*/power` → «Enabled (fine-grained)».
- [ ] Ватты в простое: `upower -i /org/freedesktop/UPower/devices/battery_BAT0 | grep energy-rate`. Ориентир по ArchWiki для Zephyrus M 2023 — 13–16 Вт.
- [ ] Сон: `cat /sys/power/mem_sleep`; ночь в s2idle → расход %/ч; `low_power_idle_system_residency_us` растёт.
- [ ] Крышка: с внешним монитором `Docked=true`, ноутбук не засыпает, niri гасит eDP; без монитора — засыпает.
- [ ] `vainfo` → iHD + профили H264/HEVC/VP9/AV1; Firefox `about:support` → hardware decoding.

---

## 2. Драйверы и прошивки

### 2.1. Как Debian 13 работает с прошивками

- С Debian 12 появился компонент **`non-free-firmware`**. Официальные образы (netinst тоже) содержат все пакеты прошивок.
  https://wiki.debian.org/Firmware
- **Установщик сам** находит нужные прошивки по логам ядра и modalias, ставит пакеты и **сам включает `non-free-firmware`**
  в sources.list, чтобы они получали обновления. Отключается через `firmware=never`.
  https://www.debian.org/releases/trixie/amd64/ch02s02.en.html ; https://www.debian.org/releases/trixie/amd64/ch06s04.en.html
- Микрокод: hw-detect ставит **`intel-microcode`** на `GenuineIntel` (и `amd64-microcode` на AMD) с bookworm RC1.
  https://www.debian.org/devel/debian-installer/News/2023/20230403 . В trixie: `intel-microcode 3.20260925.1~deb13u1`.
- Нюанс: при установке **по сети (netboot)** прошивок в initramfs нет, их нужно доложить вручную (wiki Firmware).
  Если ставить с USB netinst/DVD — всё уже есть.

**Метапакеты — это не «все прошивки»:**
- `firmware-linux` = `firmware-linux-free` + `firmware-linux-nonfree`; `firmware-linux-nonfree` = `firmware-amd-graphics` + `firmware-misc-nonfree`
  (+ Recommends оба микрокода). `firmware-misc-nonfree` → Recommends `firmware-intel-graphics`, `firmware-intel-misc`, `firmware-mediatek`, `firmware-nvidia-graphics`.
  https://packages.debian.org/trixie/firmware-linux ; …/firmware-linux-nonfree ; …/firmware-misc-nonfree
- **Не входят:** `firmware-iwlwifi`, `firmware-realtek`, `firmware-cirrus`, `firmware-sof-signed`, `firmware-intel-sound`, `firmware-atheros` и т. д.
  Их надо перечислять явно.

**Isenkram (trixie 0.69+deb13u1):** `isenkram-autoinstall-firmware` смотрит, какие файлы прошивок запросили загруженные модули, и ставит
пакеты по данным AppStream. `isenkram-autoinstall-firmware -l` только показывает список (dry-run). В trixie-update обновили таблицы прошивок.
https://manpages.debian.org/trixie/isenkram-cli/isenkram-autoinstall-firmware.8.en.html ; https://release.debian.org/proposed-updates/trixie_diffs/isenkram_0.69+deb13u1.debdiff ;
пример `-l`: http://www.hungry.com/~pere/blog/Isenkram_updated_with_a_lot_more_hardware_package_mappings.html

**`check-support-status`** (пакет `debian-security-support`) — это про **сроки security-поддержки пакетов**, к железу и прошивкам не относится.
https://manpages.debian.org/trixie/debian-security-support/check-support-status.1.en.html

### 2.2. Что где лежит (trixie: firmware-* 20250410-2; backports 20260916-1~bpo13+1)

| Железо | Драйвер (в ядре) | Пакет прошивки | Комментарий |
|---|---|---|---|
| Intel AX211 Wi-Fi (8086:51f1) + BT 8087:0033 | `iwlwifi`, `btusb`/`btintel` | **firmware-iwlwifi** | один пакет на Wi-Fi и BT (в нём есть `iwlwifi-so-a0-gf-a0-*`, `intel/ibt-0040-*`) |
| Realtek Wi-Fi 6/6E/7 (RTL8852AE/BE/BE-VT/CE, 8851BE, 8922AE) + BT | `rtw89`, `btrtl` | **firmware-realtek** | в trixie есть `rtw89/rtw8852b*_fw`, `rtw8922a_fw`, `rtl_bt/rtl8852*`; драйверы `rtw8852bte.c`, `rtw8922ae.c` есть в v6.12 |
| MediaTek MT7921/MT7922/MT7925 | `mt7921e`/`mt7925e`, `btusb`/`btmtk` | **firmware-mediatek** | файлы MT7922/MT7961/MT7925 есть уже в trixie; ядро 6.12 — ок |
| **MediaTek MT7902 (14c3:7902)** — часто стоит в Vivobook | `mt7921e` **с ядра 7.1** (Wi-Fi и BT) | **firmware-mediatek из backports** | в trixie (20250410) файлов MT7902 **нет**, в bpo 20260916 есть. Ядро 6.12 не поддерживает → нужен **linux-image-amd64 7.3.4 из backports** |
| Intel SST/SOF аудио (DSP на RPL) | `snd_sof_pci_intel_tgl` или `snd_hda_intel` | **firmware-sof-signed** (2025.01-1; `intel/sof-ipc4/rpl/sof-rpl.ri`, `sof-hda-generic-*.tplg`) | `firmware-intel-sound` — это старые SST/AVS (`dsp_fw_*`, `catpt`), на 13-м поколении скорее не нужен |
| Cirrus CS35L41 (ROG) | `snd_hda_scodec_cs35l41` | **firmware-cirrus** | без него «тихий звук» |
| Intel iGPU (i915/xe) | `i915` | **firmware-intel-graphics** (`i915/adlp_dmc`, `adlp_guc_70`, `tgl_*`) | в trixie выделен из misc-nonfree; приходит как Recommends `firmware-misc-nonfree` |
| NVIDIA (проприетарный) | `nvidia` (DKMS) | **firmware-nvidia-gsp** 550.163.01 | зависимость DKMS-пакета, ставится сам |
| CPU | — | **intel-microcode** | установщик ставит сам |

Филлисты: https://packages.debian.org/trixie/all/firmware-iwlwifi/filelist (аналогично для `firmware-realtek`, `firmware-mediatek`, `firmware-sof-signed`, `firmware-intel-sound`, `firmware-intel-graphics`);
bpo: https://packages.debian.org/trixie-backports/all/firmware-mediatek/filelist.
MT7902 в ядре: `drivers/net/wireless/mediatek/mt76/mt7921/pci.c` — в v7.0 записи `0x7902` нет, в v7.1 есть; в `btusb.c` v7.1 есть
«MediaTek MT7902 Bluetooth devices» (https://git.kernel.org/pub/scm/linux/kernel/git/torvalds/linux.git/plain/drivers/net/wireless/mediatek/mt76/mt7921/pci.c?h=v7.1).
То, что MT7902 часто стоит в Vivobook: https://forums.linuxmint.com/viewtopic.php?t=455166 (X1504ZA), https://github.com/abdullaabdullazade/mt7902_driver (X1605VA).
Также бывают RTL8852BE (https://linux-hardware.org/?id=pci:10ec-b85b-103c-88e6) и MT7921.
У RTL8852BE известна проблема с обрывами связи из-за ASPM — https://github.com/TheoCerveraLede/rtl8852be-linux-wifi-fix (**[проверить]**, только если появятся обрывы).

**Правка в `docs/hardware/work-laptop.md`:** в слое стоит `firmware-intel-sound`. Для RPL-P со Smart Sound нужен **`firmware-sof-signed`**,
если ядро загрузит SOF-драйвер. Безопасно ставить оба. **[проверить]** `lspci -nnk | grep -A3 -i audio` → `Kernel driver in use: sof-audio-pci-intel-tgl` или `snd_hda_intel`.

### 2.3. Автоматически или надо объявлять

| Что | Автоматически | Объявлять в репо? |
|---|---|---|
| Драйверы Wi-Fi/BT/аудио/GPU Intel | ✅ в ядре 6.12 (кроме MT7902) | нет |
| `non-free-firmware` в sources | ✅ установщик включает | **да**: deb822-файл источников всё равно стоит держать в репо |
| Прошивки найденного железа | ✅ установщик (если ставить с образа) | **да**, явным списком в hardware-слоях: новая установка, VM и смена Wi-Fi-карты не должны зависеть от установщика |
| intel-microcode | ✅ установщик | да, в общем слое (дёшево, страхует) |
| VA-API-драйвер Intel | ✅ через `libva2` → `va-driver-all` (если ставятся Recommends) | да, явно |
| Прошивка GSP NVIDIA | ✅ зависимость драйвера | нет |
| Ядро/прошивки из backports | ❌ | **да**, только в слое, где нужно (MT7902) |

**[вывод] Как сделать воспроизводимо:**
1. **Явный список пакетов по hardware-слоям** — основной путь. Он виден в diff, одинаков на любой установке и не зависит от того, что увидел установщик.
2. На установщик полагаемся как на «первый запуск» (сеть сразу работает), но список в репо — источник правды.
3. **Isenkram не запускать в хуке как установщик:** это недетерминированно и ставит то, чего нет в репо. Его роль — **проверка**: хук или
   ручной шаг `isenkram-autoinstall-firmware -l` (пусто = ок), плюс `journalctl -k | grep -i 'firmware.*fail\|Direct firmware load'`.
   Если что-то выпало, пакет дописываем в слой.

Набросок слоёв:
```
base:          intel-microcode  (+ sources: main contrib non-free non-free-firmware)
intel-gpu:     firmware-intel-graphics  intel-media-va-driver[-non-free]  vainfo
intel-audio:   firmware-sof-signed  (firmware-intel-sound — если понадобится)
wifi-intel:    firmware-iwlwifi
wifi-realtek:  firmware-realtek
wifi-mediatek: firmware-mediatek   (MT7902 → + -t trixie-backports linux-image-amd64 firmware-mediatek)
nvidia-hybrid: nvidia-driver (тянет firmware-nvidia-gsp; firmware-misc-nonfree для NVIDIA не нужен — там прошивки nouveau)
work-laptop:   = base + intel-gpu + intel-audio + wifi-intel + nvidia-hybrid + firmware-cirrus
vivobook:      = base + intel-gpu + intel-audio + wifi-<по lspci>
```

### 2.4. Что собрать на Vivobook (с live-USB Debian 13 или из уже установленной системы)

```sh
lspci -nnk                                   # Wi-Fi: 8086:* / 10ec:* / 14c3:*; аудио: какой драйвер в use
lsusb                                        # Bluetooth (часто USB: 8087:*, 0bda:*, 13d3:*/0489:* = MediaTek)
journalctl -k -b | grep -iE 'firmware|iwlwifi|rtw89|mt79|sof|cs35l|hda'   # какие прошивки просил/не нашёл
cat /sys/power/mem_sleep; ls /sys/class/power_supply/; cat /sys/firmware/acpi/platform_profile_choices
ls /sys/class/power_supply/BAT*/charge_control_*_threshold
mokutil --sb-state                           # Secure Boot (гибернация)
cat /proc/cpuinfo | grep -m1 'model name'
```
Решение по Wi-Fi:
- `8086:*` (AX2xx) → `firmware-iwlwifi`, ядро 6.12;
- `10ec:8852/b852/b85b/c852/8922` → `firmware-realtek`, 6.12;
- `14c3:7961/7922/0616/7925` → `firmware-mediatek`, 6.12;
- **`14c3:7902` → backports: ядро 7.3 + firmware-mediatek bpo** (или поменять M.2-карту на Intel AX210 — дёшево и надёжно; **[вывод]**).

Если Debian ещё не стоит: в Windows Device Manager → Network adapters → Hardware IDs (`PCI\VEN_14C3&DEV_7902…`) — скрипт
`collect-hw-windows.ps1` из скилла уже собирает эти ID.

---

## 3. Чего не нашёл / неуверенно

- Совместимость автоматики `HibernateLocation` (systemd/EFI) с Debian initramfs-tools — **не нашёл** явного подтверждения; использовать рецепт вики Debian.
- Есть ли в GU604VI MUX/Advanced Optimus и как это влияет на RTD3 — вне этого отчёта (см. `docs/hardware/work-laptop.md`).
- Реальная экономия от 240→60 Гц на этой панели — **не нашёл** замеров.
- Включены ли `nvidia-suspend*.service` по умолчанию в trixie — вики подразумевает, что да (отдельный шаг описан только для bookworm). **[проверить]** `systemctl is-enabled nvidia-suspend.service`.
- Хак с UPower `CHARGE_LIMIT="_,80"` для Noctalia на trixie — вывод по исходникам 1.90.9, на железе не проверен.

# Мониторы на niri: раскладка, профили, яркость, ночной режим, idle

> Исследование от 2026-12-06 по промпту [`docs/prompts/monitors-search.md`](../../prompts/monitors-search.md).
> Статус: **частично устарело.** Яркость, ночной режим, idle — в силе. Раскладку и профили пересмотрели
> в [`docs/research/hw-power/monitors-multi.md`](../hw-power/monitors-multi.md): **shikane не нужен**,
> niri сам обрабатывает крышку и незнакомые мониторы. Решение — `docs/plan.md`, раздел 3.
> На железе ничего не проверялось: всё, что требует ноутбука, вынесено в чек-лист.

## Файлы

| Файл | Что внутри |
|---|---|
| [`niri.md`](niri.md) | Возможности niri 26.04 по выходам: синтаксис `output`, сопоставление по EDID, `include`, `niri msg output`, крышка, `render-drm-device`, воркспейсы при отключении, VRR/HDR/гамма, idle, масштаб, GUI-конфигураторы для niri |
| [`noctalia.md`](noctalia.md) | Noctalia v5.6: яркость (backlight + ddcutil), ночной режим, idle и блокировка, каталог плагинов про дисплеи, **код-ревью noxdisplays** |
| [`profiles-gui.md`](profiles-gui.md) | Демоны профилей и GUI: kanshi, shikane, wdisplays, nwg-displays, way-displays, kanshi-gtk4 и молодые проекты под niri; как niri обращается с внешними настройками выходов (по исходникам) |
| [`brightness-night-idle.md`](brightness-night-idle.md) | XMI27B1 и DDC/CI, ddcutil и NVIDIA, подсветка GU604VI, ночной режим (wlsunset, gammastep, sunsetr), idle/lock, HDR и VRR со стороны драйверов |
| [`img/`](img/) | Скриншоты GUI и плагинов (подписи в разделах «Скриншоты» отчётов выше; там пути указаны как `~/yt-notes/monitors/`, здесь те же файлы в `img/`) |

## Главные факты (проверено по исходникам и документации)

- **niri 26.04** (2026-04-25) — последний релиз. В OBS danklinux для Debian 13 лежит `26.04.db1+1.2`.
- **Всё, что меняет мониторы через `niri msg output` или wlr-output-management (kanshi, shikane,
  wdisplays), действует временно.** Сбрасывается при перезапуске niri и при изменении `output`-блоков
  на диске. Правка других секций (binds, layout) временные изменения сохраняет.
- **В `niri msg event-stream` нет событий о подключении мониторов.** Демонам нужен
  wlr-output-management или опрос.
- **Крышка:** с 0.1.10 niri сам гасит `eDP-1`, если крышка закрыта **и** подключён внешний монитор,
  и включает обратно при открытии. Если eDP выключен (`off`) и монитор отключить, niri сам eDP
  не включит.
- **Сопоставление выходов:** по разъёму или по полной строке `"Make Model Serial"`
  (без подстановок, регистр не важен). Нельзя смешивать оба способа для одного монитора (#4511).
- **`include`** с 25.11, `optional=true` и `~` с 26.04. Блоки `output` из include не сливаются:
  при двух блоках для одного монитора побеждает первый. Все `output` держать в одном файле.
- **`render-drm-device`** по-прежнему в `debug {}`, глобальный и **меняется только перезапуском
  niri**. Переключать его вместе с профилем нельзя. Пока рендерит NVIDIA, она не засыпает даже без
  внешнего монитора. Отдельного render-устройства на выход нет (#3969).
- **Воркспейсы** при отключении монитора переезжают на оставшийся и возвращаются при подключении.
  Именованные с `open-on-output` помнят свой монитор жёстко.
- **VRR** есть (`variable-refresh-rate on-demand=true`). **HDR, color management и ICC в niri нет**
  (#1128, #4394). Гамма (wlr-gamma-control) есть с 0.1.4, поэтому ночной режим работает.
- **Idle:** ext-idle-notify, idle-inhibit, ext-session-lock, `power-off-monitors`.
  Встроенного таймаута нет. wlr-output-power-management (`wlopm`) **не реализован**.
- **Noctalia v5.6.0** (2026-11-20, пакет `5.6.0-1+deb13u1` на pkg.noctalia.dev):
  - яркость встроенная: ноутбук через logind `SetBrightness`, внешний через CLI `ddcutil`;
    IPC `noctalia msg brightness-up [current|all|<выход>]`, шаг 5%;
  - ночной режим встроенный (wlr-gamma), расписание по координатам или по времени;
  - idle и lock встроенные, на niri гасит экраны через `PowerOffMonitors`;
  - **настроек раскладки мониторов нет и не будет** (SCOPE.md);
  - конфиг: все `~/.config/noctalia/*.toml` склеиваются по алфавиту, есть `[include]`;
    изменения из GUI идут в `~/.local/state/noctalia/settings.toml` и перекрывают файлы.
- **Debian 13:** kanshi **1.5.1 без `kanshictl`** (Debian вырезал, 1.9 только в sid);
  shikane нет (crates.io 1.1.1, бинарей в релизах нет); wdisplays 1.1.1 (сохранение в kanshi только
  в 1.3.0 из sid); nwg-displays 0.3.20 без niri (0.5.0 в sid); ddcutil 2.2.0, в backports 2.2.7.
- **noxdisplays:** 0★, 10 коммитов за 2026-09-07, нет в каталоге Noctalia, профили в
  `~/.local/state`, применение неатомарное и без отката, раскладка только в один ряд.
  Код аккуратный, но для основы сырой.

## Железо рабочего ноутбука (дополнение к `docs/hardware/work-laptop.md`)

- **Порты GU604:** HDMI 2.1 и правый USB-C → **NVIDIA**, левый Thunderbolt 4 → **Intel**
  ([ultrabookreview](https://www.ultrabookreview.com/62286-asus-rog-zephyrus-m16-gu604-review/),
  r/ZephyrusM16). Проверить на месте.
- По спецификации ASUS у GU604VI экран **ROG Nebula HDR mini-LED** с MUX и Advanced Optimus.
  Владельцы пишут, что встроенный экран регулируется только с `acpi_backlight=nvidia_wmi_ec`
  (устройство `nvidia_wmi_ec_backlight`), **не** с `native`.
- **XMI27B1** = Xiaomi «Mi Monitor» 27" 2560×1440. По EDID: DP до 180 Гц, HDMI до 144 Гц,
  FreeSync 48–180 (DP) / 48–144 (HDMI), HDR10 ~427 нит, широкий охват ~95% DCI-P3.
  Скорее всего модель **G27Qi (P27QCA-RGGL)**, не подтверждено. Под Windows работал на 143 Гц,
  значит, подключён по HDMI.
- **DDC/CI есть** (дамп Twinkle Tray, Windows): яркость `0x10`, контраст `0x12`, вход `0x60`.
  Под Linux никто не подтверждал.
  - ⚠️ **Никогда не писать VCP `0xD6`** (DDC power mode): на прошивках Xiaomi это даёт чёрный OSD.
    Экраны гасить только через niri.
- **VRR через HDMI на NVIDIA**, скорее всего, не будет: у монитора FreeSync по HDMI, а не HDMI 2.1 VRR.
  Через DP (правый USB-C или TB4) должно работать.

## Кандидаты по задачам

| Задача | Кандидат | С niri | Конфиг в git | Debian 13 | Зрелость | Noctalia |
|---|---|---|---|---|---|---|
| Раскладка, крышка | **сам niri 26.04** | родное | ✅ KDL | OBS danklinux | ✅ | — |
| Профили | **shikane 1.1.1** | ✅ через wlr-output-management | ✅ TOML | ❌ только crates.io → mise | 🟡 один автор, релиз 2026-06 | нет (через `exec`) |
| Профили | kanshi | ✅ его советует FAQ niri | ✅ | 1.5.1 без `kanshictl`, 1.9 только в sid | ✅ эталон | плагины есть, но им нужен `kanshictl` |
| Профили + GUI | noxdisplays | ✅ через `niri msg` | 🟡 JSON в `~/.local/state` | ❌ | 🔴 0★, один день работы | ✅ нативно |
| Профили | niri-monitors, niri_display_manager | ✅ | TOML / сам правит твой KDL | ❌ | 🔴 0–16★ | — |
| GUI раскладки | **wdisplays** | ✅ временно | 1.1.1 ничего не сохраняет | ✅ 1.1.1 (1.3 в sid) | 🟡 291★ | — |
| GUI раскладки | kanshi-gtk4 | ✅ (заявлено для 26.04) | пишет профиль kanshi | свой .deb под 13 | 🔴 27★ | — |
| GUI раскладки | nwg-displays | ✅ с 0.4 | пишет `monitor.kdl`, но по разъёму | 0.3.20 без niri | ✅ 1.1k★ | — |
| GUI с бара | Niri Displays (плагин) | ✅ временно | — | — | 🟡 есть в каталоге | ✅ |
| Яркость ноутбука | **Noctalia** (logind) | ✅ | ✅ TOML | ✅ | ✅ | встроено |
| Яркость внешнего | **Noctalia + `ddcutil`** | ✅ | ✅ | 2.2.0 (bpo 2.2.7) | ✅ | встроено |
| Яркость внешнего | ddcci-dkms | — | — | 0.4.5 | 🔴 конфликтует с ddcutil | через backlight |
| Ночной режим | **Noctalia night light** | ✅ | ✅ | ✅ | ✅ | встроено |
| Ночной режим | sunsetr 0.12.8 / wlsunset 0.3.0 | ✅ | ✅ | ❌ / ✅ | 🟡 / ✅ | — |
| Idle и блокировка | **Noctalia idle + lock** | ✅ | ✅ | ✅ | ✅ | встроено |
| Idle и блокировка | swayidle + swaylock | ✅ рецепт из вики niri | args | ✅ | ✅ | — |

## Рекомендация (предварительная)

1. **Сначала железо:** подключить монитор в **левый TB4 кабелем USB-C → DP**. Монитор окажется на
   Intel: не нужен `render-drm-device`, NVIDIA спит, нет лага, DDC и гамма идут через i915,
   180 Гц и VRR 48–180. Если так нельзя, `render-drm-device` выбирается один раз на сессию
   (drop-in к `niri.service` с `ExecStartPre`, который пишет `gpu.kdl` по наличию монитора).
   Подключил монитор посреди сессии — перелогин.
2. **Основная связка:**
   - niri: геометрия в хостовом `host.kdl` с сопоставлением по EDID, крышку обрабатывает сам;
   - shikane: профили `external` (по умолчанию, eDP выключен), `dual` (вручную), `laptop`;
   - ручное переключение биндами niri на `shikanectl switch`;
   - GUI: wdisplays, затем `shikanectl export <имя>` и вставка в TOML;
   - Noctalia: яркость, ночной режим, idle и блокировка.
3. **Запасной вариант:** kanshi 1.9 (собрать) + kanshi-gtk4 + плагин Noctalia `mic92/display-config`.
   GUI сам пишет профили, но kanshi с `kanshictl` в trixie нет.
4. **Минимум без демона:** только niri + бинд `niri msg output eDP-1 off/on`. Минус: если отключить
   монитор при погашенном eDP, экран чёрный до нажатия бинда.

## Наброски конфигов

| Файл | Куда в dotfiles |
|---|---|
| `config.kdl`: `include optional=true "~/.config/niri/host.kdl"`, бинды | общий `home/.config/niri/` |
| `host.kdl`: мониторы, воркспейсы | `hosts/work-laptop/home/.config/niri/` |
| `shikane/config.toml` | `hosts/work-laptop/home/.config/shikane/` |
| Noctalia: общие настройки | `home/.config/noctalia/config.toml` |
| Noctalia: яркость по мониторам | `hosts/work-laptop/home/.config/noctalia/50-host.toml` |
| Ядро `acpi_backlight=nvidia_wmi_ec`, ddcutil | слой mise `work-laptop` / `nvidia-hybrid` |

```kdl
// host.kdl — точные строки и частоты взять из `niri msg outputs`
output "Xiaomi Corporation XMI27B1 SERIAL" {
    mode "2560x1440@143.912"
    scale 1
    position x=0 y=0
    variable-refresh-rate on-demand=true
    focus-at-startup
}
output "eDP-1" {
    mode "2560x1600@240.000"
    scale 1.5                    // логически 1707×1067
    position x=427 y=1440        // под монитором по центру, поправить под стол
}
workspace "main" { open-on-output "Xiaomi Corporation XMI27B1 SERIAL"; }
```

```toml
# shikane/config.toml — при одинаковом наборе мониторов побеждает первый профиль
# (стабильная сортировка по точности в profile_manager.rs, проверить на месте)
timeout = 500                     # подавить дребезг hotplug

[[profile]]
name = "external"                 # по умолчанию, когда монитор подключён
exec = ["notify-send Мониторы 'Только внешний'"]
  [[profile.output]]
  search = ["m=XMI27B1", "s=SERIAL"]
  enable = true
  mode = "2560x1440@143.912Hz"
  position = "0,0"
  scale = 1.0
  [[profile.output]]
  search = "n=eDP-1"
  enable = false

[[profile]]
name = "dual"                     # только вручную
  [[profile.output]]
  search = ["m=XMI27B1", "s=SERIAL"]
  enable = true
  position = "0,0"
  scale = 1.0
  [[profile.output]]
  search = "n=eDP-1"
  enable = true
  position = "427,1440"
  scale = 1.5

[[profile]]
name = "laptop"
  [[profile.output]]
  search = "n=eDP-1"
  enable = true
  position = "0,0"
  scale = 1.5
```

```kdl
// config.kdl (общий): яркость по умолчанию на экране с активным окном, с Shift — на всех сразу
binds {
    XF86MonBrightnessUp         allow-when-locked=true { spawn "noctalia" "msg" "brightness-up"; }
    XF86MonBrightnessDown       allow-when-locked=true { spawn "noctalia" "msg" "brightness-down"; }
    Shift+XF86MonBrightnessUp   { spawn "noctalia" "msg" "brightness-up" "all"; }
    Shift+XF86MonBrightnessDown { spawn "noctalia" "msg" "brightness-down" "all"; }
    Mod+Ctrl+P       { spawn "shikanectl" "switch" "dual"; }
    Mod+Ctrl+Shift+P { spawn "shikanectl" "switch" "external"; }
}
spawn-at-startup "shikane"
```

```toml
# Noctalia
[brightness]
enable_ddcutil = true
[brightness.monitor.eDP-1]
backend = "backlight"
backlight_device = "nvidia_wmi_ec_backlight"   # проверить: ls /sys/class/backlight

[nightlight]
enabled = true
temperature_day = 6500
temperature_night = 4000
[location]
latitude = 55.75
longitude = 37.62

[idle]
behavior_order = ["lock", "screen-off"]
[idle.behavior.lock]
timeout = 600
action = "lock"
enabled = true
[idle.behavior.screen-off]
timeout = 660
action = "screen_off"
enabled = true
```

## Проверить на ноутбуке

- [ ] Монитор через левый TB4 (USB-C → DP): 180 Гц, VRR, нет лага, NVIDIA спит (`cat /sys/bus/pci/devices/0000:01:00.0/power/runtime_status`).
- [ ] `niri msg outputs`: имена, точная строка make/model/serial, частоты, «VRR supported».
- [ ] Подсветка: `ls /sys/class/backlight`, `acpi_backlight=nvidia_wmi_ec`, яркость реально меняется.
- [ ] `ddcutil detect --verbose`, `getvcp 10 12`. На NVIDIA при ошибках — `RMUseSwI2c=0x01;RMI2cSpeed=100`.
- [ ] Ночной режим Noctalia работает на обоих выходах (особенно на NVIDIA). Иначе sunsetr.
- [ ] shikane на niri: профиль `external` выбирается автоматически, `dual` по бинду, `laptop` после отключения; нет потери настроек (#676).
- [ ] Крышка закрыта/открыта в каждом профиле.

## Вопросы к Сёме

1. Есть ли кабель USB-C → DisplayPort и готов ли подключать монитор через левый TB4?
2. Где стоит ноутбук относительно монитора в режиме «оба экрана»: под ним, слева или справа?

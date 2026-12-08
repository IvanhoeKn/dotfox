# Рабочий ноутбук: ASUS ROG Zephyrus M16 (2023, GU604VI)

> Собрано 2026-12-06 из Windows. Исходный вывод:
> [`work-laptop.windows-hw-info.txt`](work-laptop.windows-hw-info.txt).
> Это **первая машина для обкатки** (dual boot с Windows 11 Pro). mise-окружение: `work-laptop`.

## Железо

| Компонент | Что стоит | PCI/USB ID | Linux |
|---|---|---|---|
| Модель | ROG Zephyrus M16 GU604VI, BIOS GU604VI.313 (2024-08-13) | — | — |
| CPU | Intel Core i9-13900H, 14 ядер / 20 потоков | — | ✅ |
| RAM | 32 ГБ | — | — |
| iGPU | Intel Iris Xe | `8086:a7a0` | ✅ i915, Mesa; VA-API: `intel-media-va-driver-non-free` |
| dGPU | **NVIDIA GeForce RTX 4070 Laptop** (Ada) | `10de:2860` | ⚠️ проприетарный драйвер, см. ниже |
| Встроенный экран | 16", 2560×1600, **240 Гц**, подключён к Intel | — | ✅ масштаб ~1.25–1.5 в niri |
| Внешний монитор | Xiaomi 27" (`XMI27B1`), 2560×1440 @ 144 Гц, **подключён к NVIDIA** | — | ⚠️ см. «Гибридная графика» |
| Wi-Fi | Intel Wi-Fi 6E AX211 | `8086:51f1` | ✅ iwlwifi + `firmware-iwlwifi` |
| Bluetooth | Intel | `8087:0033` | ✅ тот же `firmware-iwlwifi` |
| Аудио | Realtek ALC285 + **2× Cirrus CS35L41** (усилители вуферов, SPI, `CSC3551`) | `10ec:0285`, subsys `1043:1473` | ✅ quirk в ядре с 6.7 (в Debian 6.12 есть), нужен `firmware-cirrus`. Без него «тихий звук», играют только твитеры |
| Аудио (прочее) | Intel Smart Sound (USB/BT offload), NVIDIA HDMI audio | `8086:ae50`, `8086:ae30`, `10de:00a6` | ✅ `firmware-intel-sound` |
| Камеры | FHD UVC + **IR** (Windows Hello) | `3277:0018` | ✅ UVC; вход по лицу через IR (howdy) по желанию, в Debian нет |
| Диск | NVMe Micron 2400, 1 ТБ, GPT | — | ✅ |
| Прошивка | UEFI, **Secure Boot выключен** | — | ✅ |

Сканера отпечатков нет (в списке устройств Biometric пусто).

## Состояние Windows для dual boot

| Параметр | Значение | Что делать |
|---|---|---|
| Windows | 11 Pro 23H2 (22631) | — |
| Права администратора | **есть** | — |
| BitLocker | **выключен** (FullyDecrypted) | ключ восстановления не нужен |
| Fast Startup | **включён** | выключить: `powercfg /h off` в админской консоли |
| Свободно на C: | 299 ГБ | — |
| Можно сжать C: сейчас | **167 ГБ** | для 200 ГБ: `powercfg /h off`, временно отключить файл подкачки и «Защиту системы», перезагрузка, сжать, вернуть настройки. Либо взять ~160 ГБ |
| Разделы | ESP 100 МБ (FAT32) · MSR 16 МБ · C: 953,75 ГБ | **раздела восстановления Windows нет** |
| ESP | 100 МБ, свободное место неизвестно | ❓ проверить (команда ниже). Debian нужно ~10 МБ (shim + grub). ESP **не форматировать** |

Проверка свободного места на ESP (PowerShell от администратора):

```powershell
Get-Volume | Where-Object FileSystem -eq 'FAT32' | Select-Object @{n='Size_MB';e={[math]::Round($_.Size/1MB)}}, @{n='Free_MB';e={[math]::Round($_.SizeRemaining/1MB)}}
```

## Гибридная графика: главное, что отличает эту машину

- Порты: **левый Thunderbolt 4 → Intel**, HDMI и правый USB-C → NVIDIA. Встроенный экран на Intel.
- **Решение: внешний монитор подключать в левый TB4** (кабель USB-C → DisplayPort). Тогда он на
  Intel: нет лага от копирования кадров между GPU (niri FAQ, niri#3674), `render-drm-device` не нужен,
  NVIDIA может спать, 180 Гц и VRR.
- Если монитор всё же на NVIDIA-порту: `debug { render-drm-device "/dev/dri/renderD129"; }` —
  глобально и только при старте niri (выбор на сессию). MUX («только dGPU») — ❓ проверить, есть ли.
- **Драйвер: из apt-репо NVIDIA (NV DC), ветка 595+, open-модули** (`nvidia-open` +
  `nvidia-driver-pinning-620`), а не Debian `nvidia-driver` 550: Debian wiki считает его
  неподдерживаемым и с дырами, open-550 не собирается на ядре ≥ 6.12.100. В 595+ KMS включён сам,
  настройки сна приходят в `/etc/modprobe.d/nvidia.conf` пакета. Подробно:
  [`docs/research/hw-power/nvidia.md`](../research/hw-power/nvidia.md), решение — `docs/plan.md`, раздел 3.
- Обязательная правка для niri на NVIDIA (иначе niri съедает ~1–2,5 ГБ VRAM): профиль
  `/etc/nvidia/nvidia-application-profiles-rc.d/50-limit-free-buffer-pool-in-wayland-compositors.json`
  с `GLVidHeapReuseRatio = 0` для процесса `niri` (рецепт в docs niri → Nvidia).
- Раскладка в репо: драйвер, репо, modprobe, `prime-run` — `conf.d/nvidia/mise.nvidia.toml`;
  профиль VRAM и `gpu.kdl` — `conf.d/niri/mise.nvidia.toml`. Утилиты: `nvtop`.
- Подсветка встроенного экрана: ядро, скорее всего, само выберет `nvidia_wmi_ec_backlight`;
  `acpi_backlight=nvidia_wmi_ec` — только если яркость не меняется.

## ASUS-специфика (по желанию)

- **asusctl / supergfxctl** (asus-linux.org): подсветка клавиатуры, профили вентиляторов, режим
  GPU, MUX. **На Debian официально не поддерживаются**, только сборка из исходников (Rust).
- Без них через ядро (`asus-wmi`) уже работают: лимит заряда
  (`/sys/class/power_supply/BAT0/charge_control_end_threshold`), профили питания через
  `power-profiles-daemon`. Лимит заряда 80 % — слой `asus` (udev + sleep-хук), см. `docs/plan.md`, яркость подсветки клавиатуры.
- Решение: сначала живём без asusctl; если понадобятся вентиляторы, RGB или MUX из Linux,
  соберём хуком mise с фиксированной версией.

## Прошивки и пакеты для слоя `work-laptop`

Из `non-free-firmware` (установщик Debian 13 ставит найденные прошивки сам, но фиксируем в конфиге):
`firmware-iwlwifi` (Wi-Fi и BT), `firmware-cirrus` (усилители вуферов), `firmware-sof-signed`
(звук Raptor Lake через SOF; `firmware-intel-sound` — старые SST, ставить можно, скорее не нужен),
`firmware-intel-graphics` (слой `intel-gpu`). Прошивка NVIDIA `firmware-nvidia-gsp` приходит
зависимостью драйвера; `firmware-misc-nonfree` для NVIDIA **не нужен** (там прошивки nouveau).
Ядро — стандартное 6.12 из trixie. Backports (сейчас 7.3) — только если что-то не заработает.

## Проверить после установки

- [ ] Звук: играют ли вуферы (`dmesg | grep cs35l41`, без ошибок про прошивку).
- [ ] Внешний монитор через левый TB4: 180 Гц, VRR, без лагов; NVIDIA при этом `runtime_status = suspended`.
- [ ] Имена выходов: `niri msg outputs` (ожидается `eDP-1` и HDMI/DP на NVIDIA).
- [ ] Сон и пробуждение с NVIDIA (595+: `UseKernelSuspendNotifiers`, сервисы `nvidia-suspend/resume` выключены).
- [ ] Звук: `lspci -nnk | grep -A3 -i audio` → `sof-audio-pci-intel-tgl` или `snd_hda_intel`.
- [ ] Wi-Fi 6E и Bluetooth.
- [ ] Сбор `lspci -nnk`, `lsusb`, `inxi -Fxz` → дописать сюда.

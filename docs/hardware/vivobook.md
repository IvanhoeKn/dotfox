# Основной ноутбук: ASUS Vivobook 15 OLED (X1505VA)

> Собрано 2026-12-08 из Windows. Исходный вывод:
> [`vivobook.windows-hw-info.txt`](vivobook.windows-hw-info.txt) (вывод оборвался на разделах:
> Secure Boot, BitLocker, Fast Startup и версию Windows проверяем на месте перед установкой).
> **Первая машина для обкатки** (с 2026-12-09). mise-окружение: `vivobook`.

## Установлено (2026-12-09)

| Что | Значение |
|---|---|
| Hostname / пользователь | `segfault` / `loom` (root без пароля, `loom` в группе sudo) |
| Система | Debian 13.8 минимальный: без рабочего стола, SSH-сервер + standard system utilities; ядро `6.12.121+deb13-amd64` |
| Сеть сейчас | USB Wi-Fi донгл TP-Link Archer T3U Nano (`2357:012e`, драйвер `rtw_8822bu`), интерфейс `wlx202351b41f82`, настроен установщиком через `/etc/network/interfaces` + `wpasupplicant`. Встроенный MT7902 ждёт ядро и `firmware-mediatek` из backports |
| Адрес | `192.168.0.111/24` по DHCP от домашнего роутера `192.168.0.1` (закреплён резервацией на роутере) |
| Поставлено руками | `git`, `make` (первичная настройка, дальше только через репо) |

## Доступ с `ren`

- `ren` стоит в домашнем хоумлабе за OpenWrt-роутером `torii` (сеть `192.168.100.0/24`), ноутбук —
  в домашней сети `192.168.0.0/24`. `torii` выпускает внутреннюю сеть только в туннель, поэтому для
  ноутбука одно узкое правило `Allow-ren-SSH-to-segfault`: `192.168.100.30` → `192.168.0.111`, TCP 22.
  Ноутбук видит `ren` с адреса `torii`, `192.168.0.229`.
- На `ren` в `~/.ssh/config`: `Host segfault` → `192.168.0.111`, `User loom`,
  `IdentityFile ~/.ssh/id_ed25519_loom` (`SHA256:OkyP8rgw…`), `IdentitiesOnly yes`.
- На ноутбуке: ключ в `~/.ssh/authorized_keys` с `from="192.168.0.229"`, sudo без пароля —
  `/etc/sudoers.d/90-loom` (снять доступ агента — удалить файл). Ключ хоста ED25519
  `SHA256:eiSeTlPnK49s1/bbghEAbOvUol/43rqoRvo4W/Nelvo`.
- Работает **только дома**. Вне дома — домашний NetBird вторым экземпляром (`docs/plan.md`, раздел 8).
  Если поменяется адрес ноутбука, править правило на `torii` и `HostName`.

## Железо

| Компонент | Что стоит | PCI/USB ID | Linux |
|---|---|---|---|
| Модель | Vivobook 15 OLED X1505VA, BIOS X1505VA.305 (2025-02-11) | — | — |
| CPU | Intel Core i5-13500H, 12 ядер / 16 потоков | — | ✅ |
| RAM | 16 ГБ | — | — |
| GPU | Intel Iris Xe (единственная) | `8086:a7a0` | ✅ i915, Mesa; VA-API: `intel-media-va-driver` |
| Экран | 15,6\" OLED Samsung `SDC4180`; Windows сейчас выдаёт 1920×1080 @ 60 Гц | — | ✅ яркость OLED через `intel_backlight` (DPCD). ❓ панель: обзоры приписывают `SDC4180` 2880×1620 120 Гц — проверить «рекомендуемое» разрешение в Windows |
| Wi-Fi | **MediaTek MT7902** (Wi-Fi 6E, AzureWave) | `14c3:7902` | ⚠️ драйвер `mt7921e` с **ядра 7.1**; прошивок MT7902 в trixie нет. Нужны **ядро и `firmware-mediatek` из trixie-backports** |
| Bluetooth | MediaTek (часть MT7902) | `13d3:3579` | ⚠️ ID в `btusb` с 7.1 (commit `51c4173b89fe`); прошивка `BT_RAM_CODE_MT7902` там же, в backports |
| Аудио | Realtek ALC256 + Intel Smart Sound (Raptor Lake, `8086:51ca`) | `10ec:0256`, subsys `1043:1803` | ✅ `firmware-sof-signed` (если микрофон на SOF/DMIC); проверить драйвер после установки |
| Камера | HD UVC | `13d3:5463` | ✅ uvcvideo |
| Сканер отпечатков | **ELAN 04f3:0c90** (match-on-chip) | `04f3:0c90` | ❌ **пока не работает**: в libfprint в списке «известных неподдерживаемых»; драйвер в MR [libfprint!641](https://gitlab.freedesktop.org/libfprint/libfprint/-/merge_requests/641) (открыт с 2026-08, не влит, в 1.94.100 нет) |
| Диск | NVMe Intel 660p (`SSDPEKNW010T8`), 1 ТБ, GPT | — | ✅ |
| Прошивка | UEFI; ❓ Secure Boot — проверить в BIOS перед установкой; BitLocker выключен | — | — |

## Wi-Fi и Bluetooth MT7902: главное, что отличает эту машину

- В штатном ядре trixie (6.12) MT7902 **нет совсем**: ни Wi-Fi, ни BT. Поддержку влили весной
  2026 (`mt7921: add MT7902 PCIe device support`, btusb `13d3/3579`) → ядро 7.1+.
- Сейчас в trixie-backports: `linux-image-amd64` **7.3.4-1~bpo13+1**,
  `firmware-mediatek` **20260916-1~bpo13+1** (в нём `WIFI_MT7902_patch_mcu_1_1_hdr.bin`,
  `WIFI_RAM_CODE_MT7902_1.bin`, `BT_RAM_CODE_MT7902_1_1_hdr.bin`). В trixie-версии
  `firmware-mediatek` 20250410 файлов MT7902 нет.
- **Установка:** установщик Debian 13 Wi-Fi не увидит → ставить по **кабелю** (USB-Ethernet
  адаптер) или USB-модемом с телефона. Сразу после первой загрузки: подключить backports,
  поставить `linux-image-amd64/trixie-backports` + `firmware-mediatek/trixie-backports`.
- В репо: слой `vivobook` включает backports для ядра и `firmware-mediatek` (apt pin только на эти
  пакеты, остальное из trixie).
- Запасной вариант, если MT7902 на 7.3 нестабилен: заменить карту на Intel AX210 (M.2 2230,
  если карта не распаяна — ❓ проверить при вскрытии).

## Сканер отпечатков

- Сейчас под Linux не работает (см. таблицу). Подтверждения 1Password и polkit — системным
  паролем, как и планировалось.
- Следить за [libfprint!641](https://gitlab.freedesktop.org/libfprint/libfprint/-/merge_requests/641):
  автор проверил enroll/verify/`sudo` через fprintd на ASUS Vivobook X1404ZA. Ограничение: libfprint
  не умеет удалять шаблоны с чипа, у сенсора 9 слотов.
- Когда драйвер выйдет в релизе и в Debian (сейчас trixie: libfprint 1.94.9), — `fprintd` +
  `libpam-fprintd` в слое `vivobook`, плюс отпечаток в замке Noctalia (умеет fprintd).

## Прошивки и пакеты для слоя `vivobook`

Из trixie-backports: ядро `linux-image-amd64`, `firmware-mediatek`.
Из trixie (`non-free-firmware`): `firmware-sof-signed`; слой `intel-gpu` —
`firmware-intel-graphics`, `intel-media-va-driver`, `vainfo`. Общий слой — `intel-microcode`.
`firmware-iwlwifi`, `firmware-cirrus`, NVIDIA здесь **не нужны**.

## Состояние Windows

| Параметр | Значение | Что делать |
|---|---|---|
| Windows | 11, сборка 26100 (24H2) | — |
| BitLocker | **выключен** (2026-12-09, `manage-bde -status C:`: «Полностью расшифровано», защита отключена, предохранителей нет) | ключ восстановления не нужен |
| Разметка (после сжатия, 2026-12-09) | ESP 100 МБ · C: 772,90 ГБ NTFS · **не распределено 179,80 ГБ** · раздел восстановления 1,05 ГБ (в конце диска) | Debian ставить в неразмеченные 179,8 ГБ |
| Сжатие C: | Windows дала только ~180 ГБ из запланированных 256: мешали `pagefile.sys` (~880 ГБ), теневая копия (~790 ГБ), затем `$MFT` (~773 ГБ). Подкачку и «Защиту системы» выключали на время сжатия, потом включили обратно | +76 ГБ можно досжать `ntfsresize` в установщике Debian (переносит части `$MFT`, кроме первого экстента) — по желанию |
| Fast Startup | **выключен** вместе с гибернацией (`powercfg /h off`, 2026-12-09) | — |
| Secure Boot | ❓ проверить в BIOS (F2) | можно оставить включённым |
| ESP | **96 МБ, свободно 26 МБ** | хватает: в ESP идут только shim + GRUB (~5–6 МБ), ядра лежат в `/boot` на ext4. **Не форматировать** |
| Сон | только **Modern Standby (S0)**, S3 нет (`powercfg /a`) | в Linux `s2idle`, как и в плане |

Решение «Windows оставить или стереть» — `docs/plan.md`, раздел 8.

## Проверить после установки

- [ ] Wi-Fi 6E и BT на ядре 7.3: `dmesg | grep -i mt79`, `journalctl -k | grep -i firmware`; стабильность после сна.
- [ ] Звук и микрофон: `lspci -nnk | grep -A3 -i audio` → `sof-audio-pci-intel-tgl` или `snd_hda_intel`.
- [ ] Яркость OLED: `ls /sys/class/backlight` → `intel_backlight`, ползунок Noctalia работает.
- [ ] Разрешение и частота экрана: `niri msg outputs`.
- [ ] Лимит заряда 80 % (`asus-wmi`), `power-profiles-daemon`, расход за ночь в s2idle.
- [ ] Сбор `lspci -nnk`, `lsusb`, `inxi -Fxz` → дописать сюда.

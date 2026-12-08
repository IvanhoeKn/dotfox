# Brightness (backlight + DDC/CI), night light, idle/lock: Debian 13 + niri, Zephyrus M16 GU604VI + Xiaomi XMI27B1

Researched 2026-12-06. Debian versions come from `qa.debian.org/madison.php`. Upstream versions come from the GitHub API, GitLab API, or the project sites. Anything marked **UNVERIFIED** has not been confirmed on this hardware or in a primary source.
Hardware facts are from `~/work/dotfiles/docs/hardware/work-laptop.windows-hw-info.txt`: GU604VI, BIOS 313, Iris Xe (eDP 2560x1600@240) + RTX 4070 Laptop. Windows ran the monitor `DISPLAY\XMI27B1` on NVIDIA at **2560x1440@143 Hz**.

---

## TL;DR

* **XMI27B1 = Xiaomi "Mi Monitor" 27" 2560x1440, max 180 Hz on DP / 144 Hz on HDMI, FreeSync 48–180 (DP) / 48–144 (HDMI), HDR10 signalling (~427 nit EDID), 2×DP + 2×HDMI.** This most likely matches the **Xiaomi 2K Gaming Monitor G27Qi (P27QCA-RGGL)** (product match is UNVERIFIED, details in §1). Windows drove it at 143 Hz, and the HDMI EDID caps at 144 Hz, so the monitor is almost certainly on the **HDMI 2.1 port, which is wired to the RTX 4070**.
* **DDC/CI: yes.** A Twinkle Tray dump of an XMI27B1 shows `ddcciSupported: true`, with brightness **0x10 (0–100)**, contrast **0x12 (0–100)** and input **0x60** (DP1/DP2/HDMI1/HDMI2 = 0x0F/0x10/0x11/0x12) all working. A G27Qi owner also confirms DDC/CI brightness from Windows. Nobody has confirmed it on Linux yet (**UNVERIFIED**).
* ⚠️ **Never use VCP 0xD6 (DDC power mode) on Xiaomi monitors.** Xiaomi MStar firmware (models 0x3444/0x3445/0x3446/0x2701) gets a stuck "DDC power-down pending" bit that turns the OSD black. ddcutil only blocklists 0x3444. Brightness 0x10 is safe. Turn the screen off with `niri msg action power-off-monitors` (DRM DPMS), not with DDC.
* **NVIDIA 550 + DDC:** usually works over HDMI/DP. If `ddcutil detect` says "DDC communication failed", use `options nvidia NVreg_RegistryDwords=RMUseSwI2c=0x01;RMI2cSpeed=100` (https://www.ddcutil.com/nvidia/). Debian ships a sample of this config in the ddcutil package.
* **Internal backlight on GU604VI:** on this model the EC controls the backlight through NVIDIA WMI. The proven fix is the **`acpi_backlight=nvidia_wmi_ec`** kernel parameter, which gives `/sys/class/backlight/nvidia_wmi_ec_backlight` (max 100). Do **not** use `acpi_backlight=native`. The alternative recipe (Fedora gist: `i915.enable_dpcd_backlight=1` + `NVreg_RegistryDwords=EnableBrightnessControl=0;RMBacklightControl=0`) also exists, but it reverts to `nvidia_0` after resume. Test on the machine.
* **Night light on niri:** niri has implemented `wlr-gamma-control-unstable-v1` since v0.1.4. NVIDIA added `GAMMA_LUT`/`CTM` in 545/550, so it should work on the NVIDIA output too (**UNVERIFIED on niri+550**). Pick: **wlsunset** (Debian) or **sunsetr** (niri-aware, smooth transitions, TOML in git, not in Debian). gammastep also works. hyprsunset is Hyprland-only.
* **Idle/lock:** `swayidle` 1.8.0 + `swaylock` 1.8.2 come from trixie main. `hypridle` 0.1.8 and `hyprlock` 0.9.6 are in **trixie-backports** and also work on niri (ext-idle-notify / ext-session-lock).

---

## Tool table

| Tool | Purpose | Debian 13 (trixie) | trixie-backports / sid | Upstream latest | niri compat | Config in git |
|---|---|---|---|---|---|---|
| **ddcutil** | DDC/CI CLI | 2.2.0-2 | bpo 2.2.7-1~bpo13+1; sid/forky 3.0.2-2 | **3.0.2 (2026-09-23)**; 3.0.0 2026-09-11 | n/a (I2C, compositor-agnostic) | `~/.config/ddcutil/ddcutilrc` |
| libddcutil5 | shared lib (Noctalia/KDE/vdu_controls) | 2.2.0-2 | bpo 2.2.7; sid 3.0.2 | 3.0.2 | n/a | — |
| ddcui | Qt GUI | 0.6.0-1 | sid 0.6.0-6 | 0.6.0 | XWayland/Qt Wayland | — |
| ddcutil-service | D-Bus session service over libddcutil | **not in Debian** | — | v1.0.15 (2026-06-01), github.com/digitaltrails/ddcutil-service | n/a | systemd user unit / D-Bus activation |
| vdu_controls | Qt DDC panel (uses ddcutil-service) | **not in Debian** | — | 2.6.9 (2026-08-08) | Qt | `~/.config/vdu_controls/*.conf` |
| ddcci-dkms (ddcci-driver-linux) | kernel driver → `/sys/class/backlight/ddcciN` | 0.4.5-1 (patched for 6.8/6.10/6.11) | sid/forky 0.4.5-2 (+linux-7.2 patch) | tag v0.4.5 (2024-07-22), last commit 2025-09 | n/a | modprobe/udev files |
| **brightnessctl** | sysfs backlight CLI | 0.5.1-3.1 (+ `brightness-udev` 0.5.1-3.1) | same | 0.5.1 (2020) | n/a | — |
| light | old backlight CLI | 1.2.2-2 | — | dead upstream | n/a | — |
| **wlsunset** | night light (geo/time) | **0.3.0-1** | sid 0.3.0 | **0.4.0** (2024-04) | ✅ wlr-gamma-control | CLI args in niri `spawn-at-startup` / systemd unit |
| **gammastep** | night light (Redshift fork) | 2.0.9-1 | sid/forky 2.0.11-1 | v2.0.11 (2025-03-29) | ✅ wlr-gamma-control | `~/.config/gammastep/config.ini` |
| **sunsetr** | night light, smooth, presets, IPC | **not in Debian** | — | **v0.12.8 (2026-12-04)** | ✅ explicitly supports niri | `~/.config/sunsetr/sunsetr.toml` (+ `geo.toml` gitignored) |
| wl-gammarelay-rs | D-Bus gamma/temperature daemon (manual) | **not in Debian** | — | v1.0.1 (2025-03-22), cargo | ✅ wlr-gamma-control | none (D-Bus calls in keybinds) |
| hyprsunset | night light | — | **bpo 0.4.0-1~bpo13+1**; sid 0.4.0 | v0.4.0 (2026-07-13) | ❌ Hyprland-only (`hyprland-ctm-control-v1`; niri 26.04 = x) | `hyprsunset.conf` |
| **swayidle** | idle daemon | 1.8.0-1 | sid/forky 1.9.1-1 | ≥1.9.1 (latest tag UNVERIFIED, GitHub API rate-limited) | ✅ ext-idle-notify (niri ≥0.1.2) | args in systemd user unit |
| hypridle | idle daemon | — | **bpo 0.1.8-1~bpo13+1** | v0.1.8 (2026-07-26) | ✅ ext-idle-notify (UNVERIFIED on niri, generic protocol) | `~/.config/hypr/hypridle.conf` |
| **swaylock** | locker | 1.8.2-1 | sid 1.8.6-1 | ≥1.8.6 | ✅ ext-session-lock | `~/.config/swaylock/config` |
| hyprlock | locker | — | **bpo 0.9.6-1~bpo13+1**; sid 0.9.7 | v0.9.7 (2026-11-01) | ✅ ext-session-lock (UNVERIFIED on niri) | `~/.config/hypr/hyprlock.conf` |
| gtklock | locker | 4.0.0-1 | sid 5.0.1-1 | 5.x | ✅ ext-session-lock | `~/.config/gtklock/` |
| wlopm | generic wlr output power | 0.1.0-1 | sid 1.0.0-1 | 1.0.0 | ✅ wlr-output-power-management (niri implements it, UNVERIFIED) | — |
| i2c-tools | i2cdetect etc. | 4.4-2 | sid 4.4-3 | 4.4 | n/a | — |
| nvidia-driver | | 550.163.01-2 (non-free) | bpo 550.163.01-4~bpo13+1 | — | — | modprobe.d |

Noctalia v5 has its own brightness (backlight + ddcutil) and probably its own night-light/idle/lock. The table lists the generic tools underneath.

---

## 1. XMI27B1: what it is, DDC/CI

### Identification
* EDID vendor `XMI`, product code `0x27B1` (= 10161), name string `Mi Monitor`, 598×336 mm. linux-hardware.org has 19 hosts with it, all "works": https://linux-hardware.org/?id=eisa:mi-xmi27b1
* Two decoded EDIDs are in the linuxhw/EDID repo:
  * DP EDID (week 44/2024): https://github.com/linuxhw/EDID/blob/master/Digital/Mi/XMI27B1/76D8AFEC6F00. 10-bit, DisplayPort, range limits **48–180 Hz**, AMD FreeSync VSDB **48–180 Hz**, DisplayID modes 165/180 Hz, primaries R 0.676/0.316, G 0.278/0.653, B 0.147/0.057 (wide gamut, roughly 95% DCI-P3).
  * HDMI EDID (week 17/2025): https://github.com/linuxhw/EDID/blob/master/Digital/Mi/XMI27B1/51F3502086B2. Max TMDS 340 MHz / HF-VSDB 600 MHz (HDMI 2.0), range **48–144 Hz**, FreeSync VSDB 1.1 **48–144 Hz**, flags 0xED "(MCCS)", **HDR Static Metadata: SMPTE ST2084 (PQ), BT2020 RGB/YCC, desired max 427 cd/m², max-FALL 375, min 0.013**. The HDMI-Forum VSDB has **no VRRmin/VRRmax**, so there is no HDMI-2.1 VRR.
* Likely product: **Xiaomi 2K Gaming Monitor G27Qi, model P27QCA-RGGL**. It is 27" 2560x1440 Fast IPS, 180 Hz, 1 ms, 95% DCI-P3 / 100% sRGB, 300 nits typ, DP1.4×2 + HDMI2.0×2, and the newer listing says HDR400. Specs: https://www.mi.com/global/product/xiaomi-2k-gaming-monitor-g27qi/specs/. The input-source list in the Twinkle Tray dump (DP1, DP2, HDMI1, HDMI2) matches the 2×DP + 2×HDMI ports.
  * **UNVERIFIED alternative:** Xiaomi Mini LED G Pro 27i (P27QBA-RGPGL) is also 2K 180 Hz with 2×DP + 2×HDMI. Its HDR1000 should report a much higher luminance than the ~427-nit EDID value, so G27Qi fits better. To check: OSD → System → About device, or the sticker on the back.
* Why the user sees 144 Hz: HDMI 2.0 tops out at 1440p144. **Right USB-C (DP Alt, also NVIDIA) → DP cable would allow 180 Hz + VRR.**

### DDC/CI evidence
* **Twinkle Tray issue #1274** (Windows, 2026) dumps an XMI27B1 over DisplayPort: https://github.com/xanderfrangos/twinkle-tray/issues/1274
  * `ddcciSupported: true`, `highLevelSupported: {brightness: true, contrast: true}`
  * `0x10` brightness 64/100 ✅, `0x12` contrast 75/100 ✅, `0x60` input 0x0F (current) of [0x11, 0x12, 0x0F, 0x10] ✅, `0xD6` power [1, 4, 5], `0x14` color preset [5, 8, 11, 12], `0x62` audio volume: false (the same dump's XMI27A1 over HDMI had 0x62)
  * capability VCP list: 02 04 05 08 10 12 14 16 18 1A 52 60 AA AC AE B2 B6 C6 C8 C9 D6 DF FD
* A G27Qi owner says DDC/CI brightness works from Windows: https://www.reddit.com/r/PHbuildapc/comments/1mnex5i/xiaomi_g27qi_p27gcarggl_review_and_information/
* The Xiaomi/Redmi manuals I found do not mention a DDC/CI OSD toggle (**UNVERIFIED** whether one exists; if `ddcutil detect` says "DDC communication failed", look in OSD → System).
* No Linux `ddcutil` report for 0x27B1 specifically (**UNVERIFIED**). Expected commands:
  ```sh
  ddcutil detect --verbose          # note "I2C bus: /dev/i2c-N", driver nvidia
  ddcutil --bus N capabilities
  ddcutil --bus N getvcp 10 12
  ddcutil --bus N --noverify setvcp 10 40
  ```
* ⚠️ **Xiaomi firmware OSD-black bug (VCP 0xD6):**
  * ddcutil #153 (Curved 34, 0x3444) is labelled "bricked". The ddcutil quirk table only lists `{"XMI","Mi Monitor",13380}` → `MQ_NO_SETTING`: https://github.com/rockowitz/ddcutil/issues/153
  * Fix scripts and analysis: supermar1010 (0x3444) https://gist.github.com/supermar1010/3e81e3f23ce16c826e383edbf9442351 ; leag (0x3446) https://gist.github.com/leag/3b8234b3f217489eb279eb8ce174a307 ; Batmaaaaan (27" 2K gaming **0x2701**) https://github.com/Batmaaaaan/Xiaomi-2K-27-Gaming-Monitor-XMI2701-OSD-Screen-Goes-Black-Fix-for-Windows
  * The trigger is DDC power mode **VCP 0xD6** (DPMS on/off via DDC), which sets a stuck "DDC power-down pending" bit in the MStar scaler EEPROM. XMI27B1 is not in ddcutil's quirk table, so ddcutil will allow it. Rule: **only touch 0x10/0x12 (and 0x60 if needed); never write 0xD6.**

---

## 2. ddcutil

* Debian: trixie **2.2.0-2**, trixie-backports **2.2.7-1~bpo13+1**, forky/sid **3.0.2-2**. Upstream **3.0.2 (2026-09-23)**; 3.0.0 came out 2026-09-11. Release notes: https://www.ddcutil.com/release_notes_220/ (covers 2.2.x–3.0.2). Tarballs: https://www.ddcutil.com/releases/
  * 3.0.1 added `--bus-drm-connector` for when sysfs does not link bus↔connector (relevant for NVIDIA, see §3) and `setvcp 10 plus 5`. 3.0.2 reverted the combined I2C_RDWR EDID read (slow without an EDID) and fixed "slow setvcp 10 + 5" (#634).
  * 2.2.7 made the udev rule set group i2c + 0660; 3.0.1 reverted that to plain `uaccess`.
* **Debian trixie package file list** (https://packages.debian.org/trixie/amd64/ddcutil/filelist):
  * `/usr/lib/modules-load.d/ddcutil.conf` loads `i2c-dev` at boot.
  * `/usr/lib/udev/rules.d/60-ddcutil-i2c.rules`: `SUBSYSTEM=="i2c-dev", KERNEL=="i2c-[0-9]*", ATTRS{class}=="0x030000", TAG+="uaccess"` gives the **logged-in seat user** access with no `i2c` group. Docs: https://www.ddcutil.com/i2c_permissions/ ; group-based fallback: https://www.ddcutil.com/i2c_permissions_using_group_i2c/
  * `/usr/share/ddcutil/data/nvidia-i2c.conf` + `90-nvidia-i2c.conf` are samples for the NVIDIA workaround.
* Performance (https://www.ddcutil.com/performance_options/, FAQ https://www.ddcutil.com/faq/):
  * About 90% of runtime is the sleeps the DDC/CI spec requires. **Dynamic sleep is on by default** (`--enable-dynamic-sleep`, stats in `~/.cache/ddcutil/stats`).
  * `--sleep-multiplier .x` lowers the waits (some monitors work at 0.1). Don't combine it with dynamic sleep, because it resets the stats.
  * `--bus N` skips detection, the main cost on a cold start. `--noverify` skips the read-back after setvcp. Capabilities are cached in `~/.cache/ddcutil/capabilities`.
  * Latency (**UNVERIFIED** estimate): `--bus N --noverify setvcp 10 X` takes about 0.1–0.3 s; a cold `ddcutil setvcp` with detection takes about 1–3 s. A daemon (libddcutil / ddcutil-service) avoids the re-detection.
  * Cross-process locking: `--enable-cross-instance-locks`.
* Config file `~/.config/ddcutil/ddcutilrc` (https://www.ddcutil.com/config_file/), e.g. `[global] options: --enable-dynamic-sleep` / `[ddcutil] options: --noverify`. It can live in git.
* **ddcutil-service** (by digitaltrails, Michael Hamilton; not "digitaltrapeze"): https://github.com/digitaltrails/ddcutil-service. It is a D-Bus *session* service over libddcutil, latest v1.0.15 (2026-06-01). It sends hotplug/DPMS signals and `VcpValueChanged`. Used by vdu_controls (https://github.com/digitaltrails/vdu_controls, 2.6.9, 2026-08-08). **Neither is in Debian.** They are packaged on openSUSE (official), and in AUR/Fedora (community). The vdu_controls master branch is moving to `local.ddc_ci.DdcCiInterface` (Rust `ddc-ci-dbus`/varlink), so the interface name will change. Man page: https://manpages.opensuse.org/Leap-16.0/ddcutil-service/ddcutil-service.1.en.html

## 3. DDC/CI over NVIDIA proprietary 550 on a hybrid laptop

* The docs page **Special Nvidia Driver Settings** is https://www.ddcutil.com/nvidia/. Create `/etc/modprobe.d/nvidia_i2c.conf` with
  `options nvidia NVreg_RegistryDwords=RMUseSwI2c=0x01;RMI2cSpeed=100`, rebuild the initramfs, reboot, and verify with `grep RegistryDwords /proc/driver/nvidia/params`.
  * **Merging warning:** NVreg_RegistryDwords is a single string. If you also need `EnableBrightnessControl=0;RMBacklightControl=0` (backlight recipe, §5), put **all of them in one** `RegistryDwords` value. Two separate `options nvidia` lines will override each other (**UNVERIFIED** precedence, but this is the standard warning).
  * Use the fix only if needed (symptoms: "DDC communication failed", "Maximum retries exceeded"). Many cards work without it.
* NVIDIA creates `NVIDIA i2c adapter N at 1:00.0` buses at module load, one per physical output. A connector behind an **MST hub/dock gets no I2C bus** (bug 1417009, still present on 580). Our case is a direct HDMI/USB-C port, so this does not apply. FAQ: https://www.ddcutil.com/faq/
* The NVIDIA driver **does not create the `ddc` symlink** in `/sys/class/drm/cardX-HDMI-A-N/`. Tools that rely on it fail, but `ddcutil detect` still works (example from monmux on an RTX 5080 + ddcutil 3.0.2: https://github.com/leinardi/monmux/issues/80). This is the case `--bus-drm-connector` (3.0.1) exists for. The NVIDIA `enabled` sysfs attribute can be wrong, and driver 550.54 sometimes left `edid` empty after hotplug (FAQ). Workaround: `echo detect > /sys/class/drm/<conn>/status` or reboot.
* HDMI vs DP vs USB-C:
  * DDC/CI over HDMI uses I2C on the DDC pins. DP and USB-C DP-Alt carry I2C over the AUX channel; ddcutil says "if a Type-C to monitor connection displays a video signal, the I2C connection required by DDC/CI works" (https://www.ddcutil.com/typec/).
  * Xiaomi-specific: ddcutil #487 reports Curved 34 "DDC communication failed when output is DP2" (UNVERIFIED for 27B1). A G Pro 27i user saw SoftMCCS say "missing DPtx services" on DP. **If DDC fails on one input, try the other port.**
* **GU604VI port wiring** (Reddit r/ZephyrusM16, consistent across threads; **UNVERIFIED** officially): **HDMI 2.1 + right USB-C 3.2 → RTX 4070 (dGPU); left Thunderbolt 4 → Iris Xe (iGPU)**.
  * https://www.reddit.com/r/ZephyrusM16/comments/152w2vw/which_ports_use_igpudgpu_on_2023_model/
  * https://www.reddit.com/r/ZephyrusM16/comments/15unrqo/question_about_thunderport_4_docks/
  * Option worth testing: the **TB4 → DP cable** puts the monitor on i915. DDC then goes through i915 (no NVIDIA I2C quirks), gamma/VRR through i915, 180 Hz over DP, the dGPU can sleep, and there is no cross-GPU copy (asus-linux FAQ recommends this: https://asus-linux.org/faq/). Trade-off: no G-SYNC; games render on the dGPU and get copied.
* Does DDC work when the monitor is on a dGPU driven by nvidia-drm? Yes, the I2C adapters belong to the nvidia kernel module, independent of which GPU renders the compositor. They exist as long as the nvidia module is loaded and the dGPU is not runtime-suspended (an attached display keeps it awake; **UNVERIFIED** what happens to i2c while the dGPU is in D3 with the display off).

## 4. ddcci-driver-linux (ddcci-dkms)

* Upstream: https://gitlab.com/ddcci-driver-linux/ddcci-driver-linux. Last tag **v0.4.5 (2024-07-22)**, last commit 2025-09-27, 75★. It is effectively in maintenance mode: fixes for new kernels sit in MRs (#17, #20), and distros carry patches. Forks: Toxblh (ALT, with `ddcci-attach.service`), nullbytepl.
* Debian: **trixie 0.4.5-1** carries patches for 6.8, 6.10 and 6.11, so it should build on trixie's 6.12 and backports kernels. **forky/sid 0.4.5-2** adds a linux-7.2 fix (bug #1146542, severity serious, fixed). Tracker: https://tracker.debian.org/pkg/ddcci-driver-linux
* What it does: module `ddcci` binds I2C address 0x37, and `ddcci-backlight` exposes `/sys/class/backlight/ddcciN` (VCP 0x10). brightnessctl, logind `SetBrightness`, Noctalia's backlight path and KDE then treat the monitor as a backlight.
* Caveats:
  * Since **kernel 6.8 (removal of I2C_CLASS_DDC autoprobe)** you must instantiate it manually: `echo 'ddcci 0x37' > /sys/bus/i2c/devices/i2c-N/new_device` via a udev rule or systemd unit. Bus numbers on NVIDIA can change.
  * It **conflicts with ddcutil**: the bus is claimed, so ddcutil gets EBUSY unless `--force-slave-address` is used. Two brightness paths can fight.
  * DKMS rebuilds on every kernel; secure boot is off on this laptop, so no signing issue.
  * Hotplug can leave stale clients (Toxblh notes "probe failed: -17").
  * Arch Wiki note: "Using ddcci and i2c-dev simultaneously may result in resource conflicts such as Device or resource busy" (https://wiki.archlinux.org/title/Backlight).
* Verdict: **not recommended here.** Noctalia already speaks ddcutil, and the driver adds a DKMS module + manual bind on NVIDIA buses for little gain. Use it only if a tool absolutely needs a `/sys/class/backlight` device.

## 5. Internal panel backlight (GU604VI)

* **Reported fix for this exact model** (GU604VI, Tianma 2560x1600@240 IPS, not mini-LED; CachyOS 2026): https://www.reddit.com/r/cachyos/comments/1x5fiq5/rog_zephyrus_m16_gu604vi_internal_screen_wont_dim/
  * Symptom: `intel_backlight` (max 19200, PWM) changes but the panel stays at max; `nvidia_0` does nothing.
  * Cause: dynamic-mux / Advanced Optimus design. **The EC owns the backlight**, exposed via WMI GUID `603E9613-EF25-4338-A3D0-C46177516DB7` → in-kernel `nvidia_wmi_ec_backlight`.
  * Fix: **`acpi_backlight=nvidia_wmi_ec`** on the kernel cmdline; remove `acpi_backlight=native` and `i915.enable_dpcd_backlight` (native blocks the WMI driver from binding).
  * Check: `ls /sys/bus/wmi/devices | grep -i 603E9613`; expect `/sys/class/backlight/nvidia_wmi_ec_backlight` with max_brightness 100.
* **Alternative recipe** (Fedora 43, GU604V gist): https://gist.github.com/tarik/815a86a70472f2813eef357d4d161042
  * `i915.enable_dpcd_backlight=1 nvidia.NVreg_RegistryDwords="EnableBrightnessControl=0;RMBacklightControl=0"` makes `intel_backlight` work.
  * After suspend, brightness control falls back to `nvidia_0` (no effect); the author's workaround is `brightnessctl -d intel_backlight set …`.
* Arch Wiki Backlight: https://wiki.archlinux.org/title/Backlight. Its nvidia_wmi_ec note concerns MUX/dGPU-only mode, where `acpi_backlight=native` was needed. So **the fix depends on the MUX mode**: hybrid → `nvidia_wmi_ec`; Ultimate/dGPU-only → maybe `native` or `nvidia_0` (**UNVERIFIED** for GU604). Zephyrus G16 docs make the same split: https://zephyrus-linux.thectic.nl/docs/known-issues/
* If several backlight devices exist, desktop tools may pick the wrong one. KDE bug 399646 shows the problem and a udev workaround that tags preferred devices `ENV{BACKLIGHT_CLASS}`. Noctalia's choice of device should be checked by the other agent.
* Panel variant: ASUS lists GU604VI with the **Nebula HDR mini-LED** (2560x1600 240 Hz, 100% DCI-P3, G-Sync, MUX + Advanced Optimus), but the Reddit unit was Tianma IPS. Check with `edid-decode /sys/class/drm/card*-eDP-1/edid` (**UNVERIFIED** which one this unit has).
* **brightnessctl in Debian:** 0.5.1-3.1, **built without logind** (Build-Depends has no libsystemd; only libc6 dep; upstream Makefile `ENABLE_SYSTEMD` not set).
  * Non-root access comes from the separate package **`brightness-udev`** (udev rule chgrp `video` + g+w on `/sys/class/backlight/*/brightness`), so add the user to **`video`**.
  * Upstream: https://github.com/Hummer12007/brightnessctl ; Debian sources: https://sources.debian.org/src/brightnessctl/0.5.1-3.1/
* **logind D-Bus without root** (systemd ≥243): `busctl call org.freedesktop.login1 /org/freedesktop/login1/session/auto org.freedesktop.login1.Session SetBrightness ssu backlight nvidia_wmi_ec_backlight 50`. Works for the active seat session, no group needed (also works on `ddcciN` if the ddcci driver is used).

## 6. Night light on niri

* **niri support:** `wlr-gamma-control` has been implemented since **niri v0.1.4**. The release note says "setting the gamma is pretty slow… suggest wlsunset because it only sets gamma when it needs to change": https://github.com/niri-wm/niri/discussions/272. Wayland Explorer lists niri 26.04 = v1: https://wayland.app/protocols/wlr-gamma-control-unstable-v1
  * niri needs DRM `GAMMA_LUT` (or legacy gamma). A CTM fallback for drivers without it (Asahi) is in PR #4629 / issue #3672: https://github.com/niri-wm/niri/pull/4629
  * Gamma is a 1D LUT only; grayscale or invert would need niri shaders (#913).
* **NVIDIA proprietary:** the driver lacked `GAMMA_LUT` before 545, which is why older reports say "gammastep doesn't work on NVIDIA" (https://www.reddit.com/r/archlinux/comments/173okhu/). **545.23.06 / 550.40.07 added `CTM`, `DEGAMMA_LUT`, `GAMMA_LUT` DRM-KMS CRTC properties** ("used by Night Light in GNOME / Night Color in KDE"): https://www.nvidia.com/en-us/drivers/details/218826/ . So on Debian 550.163 + `nvidia-drm.modeset=1`, gamma on the NVIDIA-driven output **should work**.
  * **UNVERIFIED on niri + 550**: no explicit niri+NVIDIA gamma report found. Test with `wlsunset -t 3000 -T 3001` and watch both outputs, or check niri's debug log for "couldn't get gamma properties".
  * sunsetr fixed a bug where different gamma-table sizes on multiple monitors (e.g. Intel vs NVIDIA) made niri reject updates (sunsetr release notes). This matters for the mixed iGPU/dGPU setup here.
* Per tool:
  * **wlsunset** (https://sr.ht/~kennylevinsen/wlsunset/). Trixie has **0.3.0**, upstream **0.4.0** (2024). 0.4.0 fixed "recreate controls if gamma size is zero", relevant when outputs are disabled or hotplugged.
    * Geo (`-l/-L`) or fixed times (`-S 07:00 -s 20:00`), with a configurable transition duration (`-d`).
    * No config file; args go in a systemd user unit or niri `spawn-at-startup`, which is still text in git. Minimal, and it only writes when the value changes (niri-friendly).
  * **gammastep** (https://gitlab.com/chinstrap/gammastep). Trixie 2.0.9, upstream 2.0.11.
    * INI config `~/.config/gammastep/config.ini`. Location manual or GeoClue2; `dawn-time`/`dusk-time` for time mode; fade.
    * Historically it rewrites gamma periodically (the niri note prefers wlsunset).
  * **sunsetr** (https://github.com/psi4j/sunsetr, guide https://psi4j.github.io/sunsetr/). **v0.12.8 (2026-12-04)**, very active. "Automatic blue-light filter for Hyprland, **Niri**, and everything Wayland"; niri recipe: `spawn-at-startup "sunsetr"`.
    * Geo (10k-city picker, `sunsetr geo`) or time-based; smoothstep transitions; `update_interval "auto"`; presets.
    * Runtime control: `sunsetr set current_temp-=200` for keybinds, plus a Unix-socket IPC.
    * TOML config, hot-reloaded; `geo.toml` can be gitignored.
    * **Not in Debian**: install via `cargo install sunsetr` (crates.io) or GitHub release binaries (**UNVERIFIED** asset formats).
  * **wl-gammarelay-rs** (https://github.com/MaxVerevkin/wl-gammarelay-rs). v1.0.1, cargo. No schedule; it exposes temperature/brightness/gamma on D-Bus (`busctl --user set-property rs.wl-gammarelay / rs.wl.GammaRelay Temperature q 3500`). Good for manual keybinds or a script driver.
    * **Run only one gamma client at a time** (wlroots/niri allow one gamma control per output).
  * **hyprsunset**: Hyprland-only (uses `hyprland-ctm-control-v1`; niri does not implement it). Debian's description says the same: https://packages.debian.org/sid/hyprsunset
* Note: gamma LUT night light is not HDR-safe. If HDR is ever enabled (niri forks only), gamma tools break or behave oddly.

## 7. Idle / lock

* niri has implemented `ext-idle-notify` + `idle-inhibit` + `org.freedesktop.ScreenSaver` inhibit since **v0.1.2** (https://github.com/YaLTeR/niri/discussions/206), and supports `ext-session-lock`.
* **swayidle** (trixie 1.8.0) + **swaylock** (trixie 1.8.2). Official niri wiki recipe as a systemd user unit (https://niri-wm.github.io/niri/Example-systemd-Setup.html):
  ```ini
  # ~/.config/systemd/user/swayidle.service
  [Unit]
  PartOf=graphical-session.target
  After=graphical-session.target
  Requisite=graphical-session.target
  [Service]
  ExecStart=/usr/bin/swayidle -w timeout 601 'niri msg action power-off-monitors' timeout 600 'swaylock -f' before-sleep 'swaylock -f'
  Restart=on-failure
  ```
  `systemctl --user add-wants niri.service swayidle.service`. Resume: `niri msg action power-on-monitors` (or any input wakes the monitors).
  * Because of the Xiaomi 0xD6 bug, **use only niri DPMS (power-off-monitors), never `ddcutil setvcp D6`** for screen-off.
  * Typical extra step: `timeout 150 'brightnessctl -s set 10%' resume 'brightnessctl -r'` dims the laptop panel first (dimming the external monitor via DDC is possible but slow).
* **hypridle 0.1.8 / hyprlock 0.9.6** are in **trixie-backports**. Both use generic protocols (ext-idle-notify, ext-session-lock), so they should work on niri (**UNVERIFIED** in this setup). hypridle offers a text config with `listener {}` blocks plus `lock_cmd`/`before_sleep_cmd`, and calls `loginctl lock-session`.
* gtklock 4.0.0 is in trixie as another locker.
* Noctalia v5 likely has its own lock screen and idle handling (the other agent covers it). Avoid running two idle daemons at once.

## 8. HDR (driver side)

* **NVIDIA 550 (R550, 550.40.07/550.54.14):** "Added support for **HDR signaling via HDR_OUTPUT_METADATA and Colorspace** per-connector DRM properties when nvidia-drm is loaded with `modeset=1`". It also added experimental HDMI 10 bpc (`nvidia-modeset.hdmi_deepcolor=1`) and GAMMA_LUT/CTM: https://www.nvidia.com/Download/driverResults.aspx/218826/en-us/New/
  * The driver-side plumbing exists in 550.163. Users of niri HDR forks on NVIDIA report needing `nvidia-modeset.hdmi_deepcolor=1` against 8-bit banding over HDMI (https://github.com/niri-wm/niri/discussions/1128).
* **niri upstream has no HDR** (since 25.08 it turns HDR off). HDR exists only in forks (dividebysandwich, losnoco, niri-spicy). See the other agent.
* **Iris Xe (i915) eDP:** i915 exposes HDR_OUTPUT_METADATA/Colorspace on Gen12. Mini-LED Nebula panels use Intel-specific DPCD backlight ("IHDR" path). **UNVERIFIED** for GU604 under Linux HDR.
* **Monitor:** the HDMI EDID advertises PQ + BT.2020 with **max ~427 nits, 300 nits typ, no local dimming** (edge-lit IPS) → HDR400-class. **HDR on XMI27B1 is not worth it.** Keep SDR; the wide gamut (≈95% P3) without colour management will oversaturate sRGB content, and the OSD sRGB mode (VCP 0x14 preset) may help (**UNVERIFIED** which preset value is sRGB).
* If the laptop has the mini-LED Nebula HDR panel, it is the only HDR-worthy screen. That is still blocked by niri upstream.

## 9. VRR

* **XMI27B1 range:** **48–180 Hz over DP**, **48–144 Hz over HDMI** (AMD FreeSync VSDB in EDID; no HDMI-Forum VRR block).
* **NVIDIA proprietary on Wayland:** Wayland VRR needs Volta or newer (Ada OK) (https://wiki.archlinux.org/title/Variable_refresh_rate).
  * NVIDIA supports **G-SYNC Compatible over DisplayPort**, and over HDMI only for **HDMI 2.1 VRR** displays (since 440.31).
  * FreeSync-over-HDMI (the AMD VSDB) is an AMD mechanism, so **VRR on this monitor through the HDMI port on NVIDIA most likely won't work** (**UNVERIFIED**; check `niri msg outputs` → "Variable refresh rate: supported/not supported").
  * Over the **right USB-C → DP** (NVIDIA) or **TB4 → DP** (Intel), VRR 48–180 should be available.
  * 550 fixed "VRR not working with Wayland" and "VRR driven below min refresh → flicker".
* niri config: `output "DP-1" { variable-refresh-rate on-demand=true }` plus a window rule for games/video (https://niri-wm.github.io/niri/Configuration:-Outputs.html). niri warns that NVIDIA doesn't always set the VRR-capable property, and some monitors modeset-flash; there are NVIDIA-specific VRR quirks in niri issue #2989.
* **Intel eDP:** the panel is sold as "G-Sync" (adaptive sync over eDP). i915 supports eDP VRR on Gen12 when the EDID declares a range (**UNVERIFIED** range; read `edid-decode` on eDP-1 and `niri msg outputs`).
  * PSR/PSR2 are on by default on Iris Xe; if you see flicker or stutter, use `i915.enable_psr=0`.
  * In hybrid mode the eDP is on Intel; Ultimate (MUX) mode puts it on NVIDIA.

---

## Suggested stack (for this user, pending on-device tests)

1. Kernel cmdline: `acpi_backlight=nvidia_wmi_ec` (test first), `nvidia-drm.modeset=1` (check Debian default).
2. Packages: `ddcutil` (consider trixie-backports 2.2.7) + `brightness-udev` + `brightnessctl` (user in `video`) + `wlsunset` or `sunsetr` + `swayidle swaylock` (or Noctalia's built-ins).
3. External monitor: test DDC on HDMI first. If DDC is flaky, add `RMUseSwI2c` (merged with any backlight RegistryDwords). Consider moving to right USB-C → DP (180 Hz + G-SYNC Compatible) or TB4 → DP (Intel path).
4. Never write VCP 0xD6 to the Xiaomi.

### On-device verification checklist
```sh
ls /sys/class/backlight/; cat /proc/cmdline
ls /sys/bus/wmi/devices | grep -i 603E9613
ddcutil detect --verbose; ddcutil --bus N getvcp 10 12 60
grep RegistryDwords /proc/driver/nvidia/params
niri msg outputs            # VRR supported?, names (eDP-1, HDMI-A-1/DP-x)
edid-decode /sys/class/drm/card*-eDP-1/edid | grep -iE 'range|hdr|luminance'
wlsunset -t 3000 -T 3001     # both outputs warm?
```

# Noctalia v5: display features + plugin catalog + noxdisplays review

Researched 2026-12-06. Sources: shallow clones of `noctalia-dev/noctalia` (HEAD cddb53b, 2026-12-05), `noctalia-dev/official-plugins` (b5d3e2d, 2026-12-04), `noctalia-dev/community-plugins` (875b560, 2026-12-05) and `r1sq/noxdisplays` (06e24e2), plus pkg.noctalia.dev and noctalia.dev.
Anything not checked in source or docs is marked **UNVERIFIED**.

## 0. Repos and links

- The main repo is now **https://github.com/noctalia-dev/noctalia**. `noctalia-dev/noctalia-shell` redirects there with a 301. It has about 12.5k stars and 1,057 forks (from the GitHub HTML; the API was rate-limited). License: MIT (`LICENSE` in the repo).
- Docs live at **https://docs.noctalia.dev/noctalia/...**. `https://noctalia.dev/docs` returns HTTP 410. The doc sources are in the repo under `docs/user/*.mdx`.
- Plugin catalog: https://noctalia.dev/plugins. Its sources are https://github.com/noctalia-dev/official-plugins (17 plugins) and https://github.com/noctalia-dev/community-plugins (393 plugins). Each repo has a generated `catalog.toml`.
- Scope statement: https://github.com/noctalia-dev/noctalia/blob/main/SCOPE.md. It lists these as **out of scope**: "monitor arrangement, and compositor configuration belong to the compositor" and "Compositor-specific controls are opt-in plugins".

## 1. Version and Debian package

- **Latest release: v5.6.0, published 2026-11-20** (GitHub release `datetime=2026-11-20T14:22:42Z`). The tag commit is dated 2026-11-20 15:21 +0100. https://github.com/noctalia-dev/noctalia/releases/tag/v5.6.0
  - Tags so far: v5.1.0, 5.2.0, 5.2.1, 5.3.0, 5.4.0, 5.4.1, 5.5.0, 5.6.0. `main` is past 5.6.0 (`VERSION` file reads 5.6.0, plugin API 60 on main vs 56 in the v5.6.0 tag).
- **Debian trixie: available** from the APT repo at `pkg.noctalia.dev`. Install steps are in `docs/user/getting-started/installation.mdx` (https://docs.noctalia.dev/noctalia/getting-started/installation/):
  ```bash
  wget https://pkg.noctalia.dev/deb/nickh-archive-keyring.deb && sudo dpkg -i nickh-archive-keyring.deb
  sudo wget -O /etc/apt/sources.list.d/noctalia-trixie.sources https://pkg.noctalia.dev/deb/noctalia-trixie.sources
  sudo apt update && sudo apt install noctalia
  ```
  - The `.sources` file sets `Suites: trixie/ trixie-backports/` (a flat repo), `Signed-By: /usr/share/keyrings/nickh-archive-keyring.gpg` and `Architectures: amd64`.
  - `trixie/InRelease` is dated 2026-12-04. It ships **`noctalia 5.6.0-1+deb13u1`**, plus `noctalia-data`, `fonts-noctalia-tabler`, `luciole` and `xdg-desktop-portal-umbriel`.
  - The `trixie-backports` suite in the same repo backports libwayland 1.25, wlroots 0.20, libinput 1.31, libdrm 2.4.134, libdisplay-info 0.3 and others. Note that adding the .sources file also enables this suite.
  - Package `Recommends: upower, ddcutil, power-profiles-daemon, sound-theme-freedesktop`.
  - Package `Depends` includes `libsdbus-c++2`, `libpipewire`, `libwireplumber`, `libpam0g`, `libpolkit-agent-1-0`, `git` and others.
  - The docs state that the repo is community/maintainer-run ("other repositories listed here are community-maintained").

## 2. Brightness (built-in service)

Docs: https://docs.noctalia.dev/noctalia/services/brightness/ (`docs/user/services/brightness.mdx`). Code: `src/system/brightness_service.cpp`.

Config:
```toml
[brightness]
enable_ddcutil     = false   # opt-in DDC/CI discovery for external monitors
ignore_mmids       = []      # passed as --ignore-mmid to every ddcutil call
minimum_brightness = 0.0     # floor 0..1
sync_all_monitors  = false   # when ANY display's brightness changes, set all others to the same level (event-driven, not periodic)
enable_scheduled_brightness = false   # day/night brightness on the [location] schedule
scheduled_day_brightness    = 1.0
scheduled_night_brightness  = 0.5

[brightness.monitor.eDP-1]
backend = "backlight"               # auto | none | backlight | ddcutil
backlight_device = "intel_backlight" # list: noctalia msg brightness-list-backlight-devices
[brightness.monitor.DP-1]
backend = "ddcutil"
ddc_bus = 6                          # pin I2C bus when monitors share EDID
scheduled_day_brightness = 0.8       # per-monitor override
```
- **There is no `step` config key.** The default step is hard-coded: `kDefaultBrightnessStep = 0.05` (5%). You can pass a step per IPC call.
- Monitors are matched by connector name or description, using the same rules as bar monitor overrides.
- `auto` prefers kernel backlight and falls back to ddcutil.
- **DDC goes through the `ddcutil` CLI**, not libddcutil and not the ddcutil-service D-Bus API. The service spawns `ddcutil --noconfig ... getvcp/setvcp` per bus (`ddcBaseArgs()`, lines ~530–550, 1645). Detection uses `ddcutil detect`.
  - If DDC fails repeatedly, the monitor gets a cooldown.
  - Discovery retries three times (1/2/4 s) after startup or hotplug.
  - The Control Center → Monitor tab has a **Rescan DDC/CI monitors** button.
  - ddcutil must be installed (it is a Recommends of the package) and needs i2c access: the `i2c-dev` module plus group permissions (**UNVERIFIED** for Debian).
- **Backlight goes through logind `org.freedesktop.login1.Session.SetBrightness("backlight", <dev>, raw)` over D-Bus.** If that fails, it writes `/sys/class/backlight/<dev>/brightness` directly (`setBacklightBrightness()`, around line 1484). **No brightnessctl.** External changes are picked up by watching the sysfs `brightness` file.
- **Bar widget** `brightness` (https://docs.noctalia.dev/noctalia/bar/widgets/brightness/):
  - Shows glyph and %; scrolling changes the monitor the bar is on; clicking opens the Control Center display tab.
  - Settings: `show_glyph`, `show_label`, `glyph_position`, `peek`, `peek_delay_ms`, `show_when_unavailable`.
- **Control Center → Monitor tab:** per-display brightness sliders and the DDC rescan button.
- **Settings → Location → Monitors** (advanced): per-monitor scheduled day/night brightness.
- **OSD:** `[osd.kinds] brightness = true`. You can also show the OSD without changing brightness: `noctalia msg brightness-osd 72`.
- **IPC** (https://docs.noctalia.dev/noctalia/ipc/system-controls/#brightness):
  - `brightness-set [target] <value>`, `brightness-up [target] [step]`, `brightness-down [target] [step]`, `brightness-osd <value>`, `brightness-list-backlight-devices`.
  - Targets: `current` (default), `all`, `*`, a connector (`eDP-1`, `DP-1`) or a monitor selector.
  - Values: `65`, `65%` or `0.65`.
  - From a keybind, `current` resolves to the output of the active toplevel, then the "preferred interactive output" (code ~2046).
- **niri binds.** These are the official snippet from `docs/user/compositor-settings/niri.mdx`:
  ```kdl
  XF86MonBrightnessUp   { spawn-sh "noctalia msg brightness-up"; }
  XF86MonBrightnessDown { spawn-sh "noctalia msg brightness-down"; }
  ```
  **To change all monitors at once from a key, use the `all` target:**
  ```kdl
  XF86MonBrightnessUp   allow-when-locked=true { spawn "noctalia" "msg" "brightness-up" "all"; }
  XF86MonBrightnessDown allow-when-locked=true { spawn "noctalia" "msg" "brightness-down" "all" "10%"; }
  ```
  - Pitfall: `spawn-sh "noctalia msg brightness-up *"` would let `sh` glob `*` into filenames. Use `all`, or the argv `spawn` form.
  - `allow-when-locked=true` is a niri bind property. Whether Noctalia applies brightness while the Noctalia lock screen is up is **UNVERIFIED**.
  - Alternative: set `sync_all_monitors = true` and keep the plain `brightness-up`. Any change then propagates to every display.

## 3. Night light (built-in)

Docs: https://docs.noctalia.dev/noctalia/services/night-light/ and https://docs.noctalia.dev/noctalia/services/location/. Code: `src/system/gamma_service.cpp`.

- **Backend:** Noctalia's native **`wlr-gamma-control-unstable-v1`** client (`zwlr_gamma_control` in `shell/wayland/shell_globals.cpp` and `gamma_service.cpp`). There is no reference to wlsunset, hyprsunset or gammastep in the core. niri supports this protocol, as stated in the docs.
- **Schedule:** sunrise/sunset is computed astronomically from `[location]`. Coordinates are resolved in this order: `auto_locate` (IP lookup via noctalia.dev) → `address` (geocoded) → manual `latitude`/`longitude`. With `custom_schedule = true` + `sunset`/`sunrise` "HH:MM" you get fixed times instead.
  - The fade lasts 1 hour, centred on the boundary.
  - Toggling or forcing snaps immediately.
  - Disabling releases gamma control.
```toml
[nightlight]
enabled           = false
force             = false   # hold night temp, ignore schedule
temperature_day   = 6500    # K, must exceed night by >= 100
temperature_night = 4000

[location]
auto_locate = false
address     = ""
# latitude = 55.75
# longitude = 37.62
# custom_schedule = true
# sunset  = "21:30"
# sunrise = "07:00"
```
- **IPC:** `nightlight-enable | nightlight-disable | nightlight-toggle | nightlight-force-toggle | nightlight-temperature-set 4500 | nightlight-temperature-clear`.
- **Bar widget** `nightlight`: left click toggles; right click toggles force. States: moon-off / moon / moon-stars.
- **OSD kind:** `nightlight`.
- **Plugin API:** `noctalia.nightlight.setTemperature()` (plugin API ≥58).
- **Scheduled brightness** (see §2) reuses the same schedule and also works on DDC and backlight displays.

## 4. Idle and lock (built-in)

Docs: https://docs.noctalia.dev/noctalia/services/idle/ and https://docs.noctalia.dev/noctalia/lockscreen/

- **Built-in idle manager**, based on `ext_idle_notifier_v1`:
  - Respects Wayland idle inhibitors.
  - Implements `org.freedesktop.ScreenSaver` D-Bus inhibit, so browser video blocks idle.
  - Behaviours are named entries; the defaults are seeded disabled.
```toml
[idle]
behavior_order = ["lock", "screen-off", "suspend"]
pre_action_fade_seconds = 2.0     # dim overlay (layer-shell overlay) before action; input cancels

[idle.behavior.lock]
timeout = 600
action = "lock"
enabled = true

[idle.behavior.screen-off]
timeout = 660
action = "screen_off"        # off on idle, back on at activity
enabled = true

[idle.behavior.suspend]
timeout = 900
action = "lock_and_suspend"  # or "suspend" + lock_before_suspend=false
# per behaviour: locked_timeout, command, resume_command (action="command")
```
- **Actions:** `lock`, `screen_off`, `suspend`, `lock_and_suspend`, `command`. You can set `locked_timeout` for a shorter timeout while locked (e.g. screen off after 30 s once locked).
- **Does it call niri power-off-monitors? Yes, natively.** `src/compositors/niri/niri_output_backend.cpp` sends a niri IPC action `{"PowerOffMonitors":{}}` / `{"PowerOnMonitors":{}}` over the niri socket, not via the CLI. Other compositors use `wlr-output-power-management`.
  - IPC: `noctalia msg dpms-off | dpms-on`.
- **Caffeine:** built in, with bar widget `caffeine` and IPC `caffeine-enable|disable|toggle`.
- **Lock screen:** built in (`[lockscreen]`).
  - Uses PAM; also fingerprint via fprintd (`src/auth/fingerprint_authenticator.cpp`).
  - `lock_before_suspend = true` locks on logind `PrepareForSleep`, including lid-close sleep. You don't need swayidle or hypridle.
  - `loginctl lock-session` → Noctalia lock.
  - IPC: `noctalia msg session lock | suspend | lock-and-suspend`.
  - Options: `grace_period_seconds`, `blurred_desktop`, transitions, `monitors = [...]`.
- **Lid:** the core has no lid handling beyond logind sleep locking. Lid policy is left to logind (`HandleLidSwitch*`) and niri. Lid-related features exist only in plugins (§6).

## 5. Display/output settings in core: none (confirmed)

- Noctalia binds `wlr-output-management` **read-only**. `src/shell/wayland/output_management_globals.h` says: "Read-only wlr-output-management client. Publishes each head's make, model, serial, scale and transform as output metadata".
- No layout, scale, mode or arrangement UI exists in core. SCOPE.md explicitly puts "monitor arrangement" and "compositor configuration" out of scope.
- Per-output things that do exist in core:
  - Brightness per monitor.
  - `monitors = [...]` filters for bar, OSD, lockscreen and dock.
  - niri `PowerOff/OnMonitors`.
  - `[shell]` niri overview options.
- Display config therefore stays in niri `config.kdl` (`output "..." {}` blocks, `debug { render-drm-device }`), or goes through plugins (§6).

## 6. Plugin catalog: display, brightness, night light, idle and lid plugins

There are 410 catalog rows (17 official, 393 community). **None of the relevant ones are official.** All are community plugins (https://github.com/noctalia-dev/community-plugins/tree/main/<slug>). "Updated" is the catalog `updated_at` date. **noxdisplays is NOT in either catalog** (grep for `nox`/`r1sq`/`raff4el` finds nothing).

### Display layout, profiles and mirroring

| id | ver | updated | what | how | niri? |
|---|---|---|---|---|---|
| `raycursive/niri-displays` | 0.5.1 | 2026-10-26 | Toggle outputs on/off; temporarily change resolution, refresh, scale, rotation and position; per-resolution scale presets; bar shows focused output and resolution | `niri msg --json outputs`, `niri msg output <port> ...` (shell string with its own `quoteShellArgument`); Noctalia output hook + 30 s recovery poll; **no profiles; changes temporary** | yes |
| `goldesquemoon/screen-mirror` | 1.1.2 | 2026-11-10 | Mirror main niri output onto every other display; auto on hotplug | bundled Python daemon `engine/niri_mirror.py` + **wl-mirror**; watches `niri msg event-stream` | yes |
| `elijaharch/wl-screen-mirror` | 1.1.1 | 2026-10-26 | Pick source/destination and mirror | wl-mirror | any wlroots |
| `emar10/kanshi-profile` | 0.1.0 | 2026-12-01 | Status widget + profile picker for **kanshi** | `kanshictl status` / `kanshictl switch <name>` (kanshi ≥1.8, parses kanshi config for names) | works where kanshi works (niri supports wlr-output-management) |
| `micahg/nwg-displays` | 1.0.1 | 2026-10-26 | Switch nwg-displays profiles from bar, panel or launcher `/nwg` | `nwg-displays-apply -p <name>` | tagged hyprland (nwg-displays targets Hyprland/sway) |
| `omerfuyar/screen-control` | 1.6.4 | 2026-12-01 | One panel for per-monitor brightness, "extra dim", night light (Off/Scheduled/On, custom times, warmth), caffeine; **layout/modes/scale/VRR/HDR per monitor set — Hyprland only** | Noctalia's own brightness/nightlight/caffeine via `noctalia msg`/`config-set`; hyprctl + hyprsunset for layout and gamma dim; black layer dim elsewhere | brightness/night light/dim yes; layout no |
| `prponkshe/mango-displays` | 1.3.1 | 2026-10-26 | Resolution/refresh/scale/mirror | MangoWC | no |
| `prponkshe/umbriel-displays` | 1.0.7 | 2026-12-01 | Resolution/refresh/scale/arrangement | Umbriel | no |
| `muhammadessam/umbriel-monitor-control` | 0.3.2 | 2026-10-26 | Arrange/res/rotation, saved to config | Umbriel | no |
| `michael-retunzew/hyprland-settings` | 1.0.1 | 2026-10-26 | Hyprland Lua config settings incl. displays, 15 s keep/revert | hyprctl | no |
| `profidev/hypr-screen-mirror` | 0.1.0 | 2026-07-22 | Hyprland mirroring | hyprctl | no |
| `iwasironman/tablet-display` | 0.3.0 | 2026-11-14 | Android tablet/iPad as extended or mirrored display | Sunshine→Moonlight virtual output; tested niri 26.04 | yes |

### Brightness and DDC

| id | ver | updated | what | how |
|---|---|---|---|---|
| `zhangdm/als-brightness` | 0.9.0 | 2026-11-29 | Ambient-light-sensor adaptive panel brightness + keyboard backlight; manual key press = intent | IIO sensor → `noctalia msg brightness-set <conn> ...`, `keyboard-backlight-set` |
| `manishmodak/aocctl` | 1.0.0 | 2026-11-05 | AOC monitor brightness on the bar + full OSD settings (overdrive, Low Blue, presets) | `aocctl` over i2c |
| `omerfuyar/screen-control` | (above) | | per-monitor sliders + extra dim below minimum | Noctalia brightness service |

### Night light and gamma

- There is no dedicated plugin. Night light is in core (§3).
- `omerfuyar/screen-control` gives it a richer UI: a warmth slider and custom times that write Noctalia config.
- `rsmendes/wallpaper-brightness` (1.0.0, 2026-11-10) only darkens the wallpaper image. It is not gamma.

### Idle, caffeine and lid

| id | ver | updated | what | how |
|---|---|---|---|---|
| `jonfriesen/caffeinate-plus` | 0.2.2 | 2026-12-01 | Caffeine with timed presets (5 m–8 h), countdown, auto-off on lock, optional **lid-close inhibit** | `noctalia msg caffeine-*` + `systemd-run`/`systemd-inhibit --what=handle-lid-switch`; reads `/proc/acpi/button/lid` |
| `bagusk99/super-caffeine` | 1.0.1 | 2026-10-23 | Noctalia caffeine + logind lid-switch inhibitor in one toggle | `noctalia msg caffeine-*`, `systemd-run --user ... systemd-inhibit` |
| `8bury/lid-guard` | 1.0.0 | 2026-07-24 | Keep laptop awake with lid closed | transient user unit holding `systemd-inhibit` lid inhibitor |
| `maeromono/medinhibitor` | 0.1.1 | 2026-12-01 | Caffeine while any MPRIS player is active | `noctalia msg caffeine-*` (shell strings) |
| `zhangdm-520/niri-media-idle` | 1.5.0 | 2026-11-29 | Bar control for a bundled media-aware idle bridge (Python, PipeWire `pw-dump`) | systemd user unit + `systemd-inhibit` |
| `zhangdm/inhibit-idle-while-watching` | 0.4.0 | 2026-10-27 | Webcam face check before idle acts; resets countdown via synthetic input | python3 + ffmpeg + v4l2-ctl + wtype |
| `mgeldi/pixel-shift` | 1.2.1 | 2026-10-26 | OLED burn-in protection: shifts the bar | — |

Other display-adjacent plugins:
- `nikolaj-zwergius/iio_lock`: 2-in-1 orientation lock for Hyprland/sway.
- `whyoolw/sharednd`: DND during a niri screencast.

## 7. noxdisplays code review (https://github.com/r1sq/noxdisplays)

Repo facts:
- **Identity:** `github.com/raff4el/noxdisplays` 301-redirects to `r1sq/noxdisplays`, so the account was renamed. The README, catalog.toml and plugin id still say `raff4el`. The plugin id is `raff4el/noxdisplays`.
- **Popularity:** 0 stars, 0 forks, 0 watchers (GitHub HTML). No releases.
- **History:** **10 commits, all on 2026-09-07**, from 12:00 to 16:44 UTC, single author `raff4el`. No commits in the 3 months since. Last commit: 06e24e2 "docs: say Noctalia and niri where people actually read it".
- **License:** MIT.
- **Size:** ~3.1k lines total, of which 790 are the vendored `noctalia.d.luau`. Plugin code is ~1.6k lines of Luau: panel 656, service 391, lib/niri 213, lib/profiles 194, lib/layout 141, bar 69, shortcut 65. Pack size 41 KiB.
- **Version:** 0.1.0, `plugin_api = 24`. Noctalia v5.6.0 supports API 3–56, so it should still load. Not tested here.
- **Catalog:** not in the official or community catalog. You install it from its own git source (`noctalia msg plugins source add noxdisplays git https://github.com/raff4el/noxdisplays`) or with `make install`.
- **CI:** `.github/workflows/lint.yml` runs luau-lsp type-check + `noctalia plugins lint`. **There are no tests.**

### How the layout GUI works
- Panel: `[[panel]]`, 820×680, floating, centred, not dismissed on outside click.
- The model is an **ordered single row**, left to right, with per-output vertical alignment (top/center/bottom) and rotation.
  - Tiles are reordered with `ui.dragSource`/`ui.dropZone` or arrow buttons.
  - Absolute x/y positions are *derived* (`Layout.arrange`). The Noctalia `ui.*` toolkit is flex-only, with no free canvas.
  - **Stacking monitors vertically is impossible** (documented limitation).
- Per output you can set: on/off, mode (from niri's reported modes; refresh kept in mHz, e.g. `3840x2160@59.997`), scale, transform.
- Buttons: **Apply** (live, not saved), **Save** (name → profile, then apply), plus per-profile apply/delete.
- Extra UI: a bar widget showing the active profile name, and a control-center tile (click opens the editor, right-click goes to the next profile).
- IPC: `noctalia msg plugin raff4el/noxdisplays:service all apply <name>|next|prev|rescan|reapply`.

### Where profiles are stored
- `noctalia.pluginDataDir()` resolves to `$XDG_STATE_HOME/noctalia/plugins/data/raff4el/noxdisplays/profiles.json` (source: `src/scripting/plugin_source_paths.cpp`, `stateDir()+"/plugins/data/"+id`). The default is `~/.local/state/...`.
- Format: JSON `{version:1, profiles:[{name, fingerprint:[identity...], outputs:[{identity, connector, enabled, mode{width,height,refresh_mhz,preferred}, scale, transform, align, position, match}]}]}`.
- Writes are atomic: `profiles.json.tmp` then rename.
- **Can it live in git?** Yes, but symlink the **directory** (`.../plugins/data/raff4el/noxdisplays`), not the file. The rename-over-target replaces a symlinked file with a regular file. That conclusion comes from reading the code; it was not tested.
- The JSON includes monitor **serial numbers**. That is a minor privacy point for a public repo.

### Does it write niri config?
**No.** It only runs `niri msg output <conn> on|off|mode|scale|transform|position set X Y` via the argv form of `noctalia.runAsync` (lib/niri.luau). Changes are runtime-only, and niri resets them on config reload or restart (README).

### Hotplug detection
- Noctalia core calls the plugin's `onOutputsChanged()` hook. That comes from Noctalia's own Wayland output reconcile (`PluginServiceHost::onOutputChange`). It does **not** use `niri msg event-stream` and does not poll.
- Flow: debounce `apply_debounce_ms` (default 400 ms) → `niri msg --json outputs` → compare the *set* fingerprint.
- It auto-applies the **first** saved profile whose fingerprint equals the connected set.
- Geometry-only changes are ignored on purpose, so a niri config reload is not detected. Use `... all reapply` (for example from a niri `spawn-at-startup` or after a reload).
- Before Noctalia starts, niri's defaults show briefly.

### Monitor matching
- By **`make|model|serial`**. If there is no serial (typical for laptop panels), it falls back to `make|model|@connector`. Ports can change without breaking a profile.
- At apply time the stored identity is mapped to the current connector (`Profiles.resolve`).
- If a saved mode has disappeared, it keeps the current mode and warns.

### Lid handling
- **None explicit**: no logind or `/proc/acpi` code.
- A "desk" profile can set the internal panel `enabled=false`.
- Lid close does not change the output set (niri still lists the panel), so it never triggers a profile switch. Built-in lid-close output handling in niri is **UNVERIFIED**.

### render-drm-device
- Not handled and not possible: it is a niri `debug {}` config option and not part of output IPC. On the hybrid ROG laptop it must stay in `config.kdl`.
- VRR state is read but **not settable**. No HDR settings.

### Safety
Good:
- Every process call uses argv arrays (`plugin_api 24` reason documented in plugin.toml). `/bin/sh` is never used, so profile names and monitor names cannot inject shell commands.
- Only `niri` is executed.
- The panel and tile can only post typed requests to the service via `noctalia.state`.
- Plugins are trusted Luau with no sandbox (Noctalia SCOPE.md), which is the same trust level as any plugin.

### Bugs, risks and TODOs
There are no TODO or FIXME markers. Issues found by reading the code:
1. **Non-atomic apply with no rollback or "keep changes?" timer.**
   - Disabled outputs are turned off first, then enabled outputs get on/mode/scale/transform/position, and the sequence stops at the first failure.
   - Worst case is a laptop panel already off while the external output's command fails. Compare `hyprland-settings`, which has a 15 s revert.
2. **Config reload resets layouts silently.** niri reloads `config.kdl` on every save. Because only set changes trigger auto-apply, the profile is lost until `reapply`.
3. **Partial profiles are applied unchecked.** `apply <name>` via IPC on a profile saved for a different monitor set applies only the matching outputs. Unmanaged outputs keep their positions, so the layout can overlap.
4. **Identity collisions without serials.** Serial-less external monitors use `@connector`, so moving them to another port breaks the match. Two identical monitors with identical or empty serials both depend on the connector.
5. **Shared request key.** The panel and the shortcut write one `noctalia.state` key named `request`, with ids from `nowMs()`. Concurrent posts from both could drop one (last write wins). Minor.
6. **Single row only.** No vertical stacking.
7. **Concurrent applies are dropped, not queued.** A second apply while one is in flight is logged and ignored.
8. **No tests**, and the plugin was written in one day.

### Verdict
- **Experimental and immature (v0.1.0)**: a weekend-style project, unpublished in the catalog, with zero users or stars and inactive for 3 months.
- On the plus side, the code is clean, well commented and defensively written: argv-only, atomic store, identity matching, debounce.
- Fine as a reference or for trying out. For a reproducible, git-managed setup on niri, these are more robust options:
  - (a) niri `output` blocks in `config.kdl` (optionally per host via `include optional=true`), plus
  - (b) **kanshi** (declarative profiles in a dotfiles-friendly text config) with `emar10/kanshi-profile` as the bar UI.
  - Caveat for kanshi: the README links niri issue #676, a race when toggling the internal panel. Note that this link is noxdisplays' own claim.
- For quick temporary tweaks, `raycursive/niri-displays` is the published niri-native panel. It has no profiles.

## 8. Screenshots (in `/home/voidfox/yt-notes/monitors/`; originals in `src/`)

- **noxdisplays: no screenshots exist.** There are no images in the repo or README (only CI and API badges) and no releases. Nothing was downloaded.
- `noctalia-site-lemmy.jpg` (1600×900, from noctalia.dev showcase): a real Noctalia v5 desktop.
  - Control Center "Home" tab is open: Noctalia v5.0.0, user card, media card, clock/weather.
  - Shortcut tiles: Wi-Fi, Bluetooth (active), **Caffeine**, **Scheduled** (night light in scheduled mode), DND, Balanced (power profile).
  - The left rail includes a **Monitor** (display) icon tab.
  - Desktop widgets on the right: clock, weather, sysmon graph, media.
  - There is no brightness slider on this tab.
- `noctalia-control-center-home-crop.jpg` (1100×520): a crop of the above, with the tiles readable.
- `plugin-screen-control-panel.jpg` (376×434): omerfuyar/screen-control panel.
  - "Built-in display 54%" brightness slider.
  - Night light Off / **Scheduled** / On, "Set the times myself" toggle, From 21:30 until 07:00.
  - Note: "Noctalia's automatic dark mode follows these times too". Warmth 3400 K slider.
- `plugin-screen-control-layout.jpg` (448×596): screen-control Layout view (Hyprland only).
  - Monitor "Legion 24-1r (DP-1)" preview.
  - Controls: On, Resolution 1920×1080·280 Hz, Scale 100%, Rotation None, VRR Off, HDR toggle, Workspaces 4, "These screens keep this layout." and Reset.
- `plugin-screen-control-bar.jpg` (920×60): bar strip with the Screen Control sun/moon icon.
- `plugin-screen-control-thumb.jpg`: catalog card, "Brightness, extra dim, night light, caffeine and the screens' layout"; panel with Built-in display 54% and Night light Off/Scheduled/On.
- `plugin-niri-displays-thumb.jpg`: catalog card "Niri Displays — Inspect and adjust Niri outputs from the Noctalia bar".
  - Panel shows "Example Display DP-1 [Focused]", Resolution 2560x1440 → 1.5×, Refresh 144 Hz, Scale slider 0.5×–3× at 1.5×, "Auto scale for 2560x1440: 1.5×".
- `plugin-kanshi-profile-thumb.jpg`: "kanshi Profile" card; panel "Choose a display profile" listing "docked".
- `plugin-nwg-displays-thumb.jpg`: "NWG Display Profiles" card; dropdown from bar listing profiles "1440" and "4k" (checked).
- `plugin-screen-mirror-thumb.jpg`: "Screen Mirror" card; settings page (Chinese UI) for source/excluded outputs.
- `plugin-wl-screen-mirror-thumb.jpg`: "Wayland Screen Mirror" card; Source monitor DP-1 (PNP LQ27F165L), Destination DP-2 (PNP KF27C240L), "Choose two different monitors".
- `plugin-tablet-display-thumb.jpg` and `plugin-tablet-display-panel.jpg` (1200×676): Tablet Display panel (Sunshine/Moonlight extended display) over a wallpaper.
- `plugin-als-brightness-thumb.jpg`: "Adaptive-Brightness" card; ALS learned-thresholds settings list with Override/Reset buttons.
- `plugin-aocctl-thumb.jpg`: "AOC Monitor" card; panel "AOC 24G4 DP-1" with Brightness, Contrast, Shadow control sliders.
- `plugin-caffeinate-plus-thumb.jpg` and `plugin-caffeinate-plus-panel.jpg` (634×584): Caffeine on/off switch, presets 5m/15m/30m/1h/4h/8h, cancel timer, "Ignore lid close" switch.
- `plugin-super-caffeine-thumb.jpg`: "Super Caffeine" card; Noctalia control-center Home with a "Super Caffeine" tile among Bluetooth/DND tiles.
- `plugin-lid-guard-thumb.jpg`: "Lid Guard" card. Logo only (owl on moon), no UI.

No official Noctalia v5 screenshot of the Monitor (brightness) tab or the Night-light settings page was found. The repo `docs/assets` has only niri overview, Hyprland blur, nwg-look and window-switcher images, and docs.noctalia.dev pages have no images.

# niri: display/output capabilities (research as of 2026-12-06)

Target setup: Debian 13, niri from OBS `home:AvengeMedia:danklinux`, Noctalia v5 shell, ASUS Zephyrus M16 with
eDP-1 2560x1600@240 on the Intel iGPU and a Xiaomi XMI27B1 2560x1440@144 on the RTX 4070 (dGPU).

## Sources and how each claim was checked

- niri source: `git clone --depth 1 https://github.com/YaLTeR/niri` (redirects to `niri-wm/niri`). Checked-out
  `main` @ `cdd93aa` (2026-12-05), `Cargo.toml` version `26.4.0`. Docs are in `docs/wiki/*.md` and published at
  https://niri-wm.github.io/niri/ .
- Release notes came from the GitHub API (`/repos/niri-wm/niri/releases/tags/vXX`).
- **Labels:**
  - **[docs]** = the niri wiki says it.
  - **[src]** = I read it in the source code.
  - **[rel]** = the release notes say it.
  - **[inference]** = my conclusion from reading the source, not tested on hardware.
  - **UNVERIFIED** = I couldn't confirm it.
- Docs on `main` mark some features "Since: next release". Those are **not in 26.04**. They're only in
  `niri-git` builds. Each one is flagged below.

---

## 1. Versions

| What | Value | Source |
|---|---|---|
| Latest niri release | **v26.04**, published **2026-04-25** | https://github.com/niri-wm/niri/releases/tag/v26.04 |
| Previous releases | v25.11 (2025-11-29), v25.08 (2025-08-30), v25.05 (2025-05-17), v25.02 (2025-02-22), v25.01 (2025-01-11), v0.1.10 (2024-11-09) | GitHub releases API |
| OBS danklinux `Debian_13`: `niri` | **`26.04.db1+1.2`** (amd64 + arm64) | https://download.opensuse.org/repositories/home:/AvengeMedia:/danklinux/Debian_13/Packages |
| OBS danklinux `Debian_13`: `niri-git` | **`26.04+git3079.ef54ab54+1.2`**: a build of `main`, so it has the "next release" features | same Packages index |

- No release after 26.04 was published as of 2026-12-06.
- The repo moved from `YaLTeR/niri` to the **`niri-wm`** GitHub org in 26.04 [rel 26.04]. Old URLs redirect.

---

## 2. The `output` block

Docs: https://niri-wm.github.io/niri/Configuration:-Outputs.html (source file `docs/wiki/Configuration:-Outputs.md`)

### Full syntax as documented (main branch)

```kdl
output "eDP-1" {
    // off
    mode "1920x1080@120.030"
    scale 2.0
    transform "90"
    position x=1280 y=0
    variable-refresh-rate // on-demand=true
    // drm-lease
    focus-at-startup
    backdrop-color "#001100"
    // max-bpc 8

    hot-corners {
        // off
        top-left
        // top-right
        // bottom-left
        // bottom-right
    }

    layout {
        // ...layout settings for eDP-1...
    }

    // Custom modes. Caution: may damage your display.
    // mode custom=true "1920x1080@100"
    // modeline 173.00  1920 2048 2248 2576  1080 1083 1088 1120 "-hsync" "+vsync"
}

output "HDMI-A-1" {
    // ...settings for HDMI-A-1...
}

output "Some Company CoolMonitor 1234" {
    // ...settings for CoolMonitor...
}
```

### Each property

| Property | Since | Notes |
|---|---|---|
| `off` | old | Turns the output off completely. |
| `mode "WxH"` or `mode "WxH@R"` | old | The refresh rate must match `niri msg outputs` **exactly, to 3 decimals** (e.g. `"2560x1440@143.912"`). If you omit the rate, niri picks the highest one for that resolution. If the mode is missing or invalid, niri picks one automatically. |
| `mode custom=true "WxH@R"` | **25.11** | A mode the monitor doesn't advertise. The refresh rate is required. "May damage your monitor." |
| `modeline <clock> <hdisp> <hss> <hse> <htot> <vdisp> <vss> <vse> <vtot> "±hsync" "±vsync"` | **25.11** | Overrides `mode`. You can generate one with `cvt` or `gtf`. |
| `scale <float>` | fractional since 0.1.7 | Valid range is 0 < scale ≤ 10. If unset, niri guesses (see section 11). |
| `transform "normal"\|"90"\|"180"\|"270"\|"flipped"\|"flipped-90"\|"flipped-180"\|"flipped-270"` | old | Rotates counter-clockwise. |
| `position x=… y=…` | old | Uses **logical** (scaled) pixels. If unset or overlapping, the output is auto-placed: outputs are sorted by name and put to the right of the previous ones. niri recomputes all positions on every output config change, including hotplug. |
| `variable-refresh-rate` / `variable-refresh-rate on-demand=true` | 0.1.5 / on-demand since 0.1.9 | With `on-demand=true`, VRR turns on only while the output shows a window that matches a `variable-refresh-rate true` window rule. |
| `focus-at-startup` | **25.05** | If several connected outputs have it, the one listed first in the config wins. Otherwise niri focuses the first output by name. |
| `background-color "#rrggbb"` | 0.1.8 | **Deprecated since 25.11.** Use `output { layout { background-color "…" } }` instead. |
| `backdrop-color "#rrggbb"` | **25.05** | The color between workspaces and in the overview. Alpha is ignored. |
| `hot-corners { off \| top-left … }` | **25.11** | Per-output hot corners. |
| `layout { … }` | **25.11** | Per-output layout overrides. Accepts everything the top-level `layout {}` accepts. To unset a flag, write `flag false`. |
| `drm-lease` | **next release (not in 26.04)** | Forces the output to be offered for DRM leasing (VR). Useful on NVIDIA when the `non-desktop` property isn't set. |
| `max-bpc 6\|8\|10\|12\|14\|16` | **next release (not in 26.04)** | Limits link bandwidth. Docs say "you do not need to set this normally". 25.11 had stopped setting max-bpc at all; the old `debug { keep-max-bpc-unchanged }` was a workaround [rel 25.08/25.11]. |

- **HDR, color, ICC, brightness and gamma:** the `output` block has **none** of these. See section 9.

### Matching outputs by name vs by make/model/serial

[docs] Outputs are matched by connector name (`eDP-1`, `HDMI-A-1`) **or** by
`"<make> <model> <serial>"`, with exactly one space between the parts. You can see all three in
`niri msg outputs`.

- Matching by make/model/serial: since 0.1.9.
- Case-insensitive names: since 0.1.6.

[src] `niri-config/src/output.rs::OutputName::matches()`:

- It compares the connector, or the **full** `make model serial` string, case-insensitively.
- There is **no partial or wildcard matching**. You can't match by model only.
- A missing field is written as the literal `Unknown`, e.g. `"Xiaomi Corporation XMI27B1 Unknown"`.

So **yes**, this will match the Xiaomi no matter which NVIDIA connector name it gets:

```kdl
output "Xiaomi Corporation XMI27B1 <serial>" { ... }
```

Copy the exact make string from `niri msg outputs`. "Xiaomi Corporation" is what the EDID PNP-ID
database usually gives, but that's **UNVERIFIED** for this monitor.

- The same name format works in:
  - `workspace "x" { open-on-output "…" }` (since 0.1.9)
  - the window rule `open-on-output`
  - `niri msg output "<make model serial>" …` [src: `modify_output_config()` comment: "Even if name is 'make model serial', matching will work fine this way."]
- `debug { disable-monitor-names }` turns off make/model/serial names. It's a workaround for an old 0.1.9/0.1.10 crash when two monitors had identical EDIDs.

### Example for this laptop (assumes 26.04 syntax)

```kdl
output "eDP-1" {
    mode "2560x1600@240.000"          // copy the exact string from `niri msg outputs`
    scale 1.5
    position x=0 y=0
    variable-refresh-rate on-demand=true
}

output "Xiaomi Corporation XMI27B1 XXXXXXXX" {   // exact make/model/serial from `niri msg outputs`
    mode "2560x1440@143.999"          // placeholder: copy the exact rate
    scale 1
    position x=1707 y=0               // 2560/1.5 = 1706.67 logical px → round up
    variable-refresh-rate on-demand=true
    focus-at-startup
}
```

---

## 3. Hot reload and `include`

### Hot reload

[docs] niri watches the config and reloads it live. Output changes apply immediately, including `off`,
`mode`, `scale` and `position`.

[src] `State::reload_config()` decides what to do with outputs:

- If the `outputs` section **differs from the last on-disk version**, niri applies it. Any transient changes made through IPC or wlr-output-management are **discarded**.
- If the `outputs` section is **unchanged**, niri keeps the current runtime output config, so transient changes survive a reload caused by editing something else (e.g. binds).

### `include`

Docs: https://niri-wm.github.io/niri/Configuration:-Include.html

| Feature | Since | Source |
|---|---|---|
| `include "file.kdl"` | **25.11** | [docs, rel 25.11] |
| `include optional=true "file.kdl"` | **26.04** | [docs, rel 26.04] |
| `~/` expansion in include paths | **26.04** | [docs, rel 26.04] |

How includes behave [docs]:

- Includes are only allowed at the **top level**, not inside other sections.
- Paths can be relative to the current file, absolute, or (since 26.04) start with `~`.
- Included files can include further files.
- **All included files are watched.** Editing any of them triggers a live reload.
- **Includes are positional:** they override settings that appear *before* them.
- Most sections are merged property by property.
- **"Multipart sections like `window-rule`, `output`, or `workspace` are inserted as is without merging."**
  - Example from the docs: `output "DP-2"` in `config.kdl` plus `include "laptop.kdl"` containing `output "eDP-1"` gives you both.
- `binds`: a later conflicting key overrides the earlier one.
- Flags can be turned off again with `flag false`.
- Non-merging sections: `struts`, `preset-column-widths`, individual `animations` subsections, and the pointing-device sections in `input`.

**Two `output` sections for the same monitor (one in `config.kdl`, one in an include):**

- The docs don't spell this out.
- [src] `Outputs::find()` returns the **first** section that matches (`niri-config/src/output.rs`).
- [src] `modify_output_config()` has a comment saying that if a new section is added while another existing section also matches, "our new section won't do anything".
- So an included file **cannot override** an `output` block that appears *earlier* for the same monitor.
- **Advice:** keep every `output` block in **one** included file, e.g. `include "outputs-active.kdl"`, and switch profiles by rewriting that file or repointing a symlink. niri reloads on save or rename.
- [inference] I didn't check whether niri's file watcher follows a symlink swap. DMS does this itself: `dms/outputs.kdl` is a symlink to the active profile and DMS writes through it. **UNVERIFIED** for a plain `ln -sf`. The safe way is an atomic write: temp file, then `mv`.

**`optional=true` semantics** [docs]:

- A missing file only produces a warning in the logs, on every reload.
- niri still watches the missing path, so creating the file later triggers a reload.
- A file that exists but has invalid syntax still makes the config fail to load.

---

## 4. `niri msg output` / `niri msg outputs` / event stream

Docs: https://niri-wm.github.io/niri/IPC.html
API: https://niri-wm.github.io/niri/niri_ipc/enum.OutputAction.html and https://docs.rs/niri-ipc/latest/niri_ipc/

### Subcommands

[src] `niri-ipc/src/lib.rs` `enum OutputAction`, on main:

```
niri msg output <NAME> off
niri msg output <NAME> on
niri msg output <NAME> mode <WxH[@R] | auto>
niri msg output <NAME> custom-mode <WxH@R>              # 25.11+
niri msg output <NAME> modeline <clock> <hdisplay> <hsync_start> <hsync_end> <htotal> \
                                <vdisplay> <vsync_start> <vsync_end> <vtotal> <+hsync|-hsync> <+vsync|-vsync>   # 25.11+
niri msg output <NAME> scale <float | auto>
niri msg output <NAME> transform <normal|90|180|270|flipped|flipped-90|flipped-180|flipped-270>
niri msg output <NAME> position set <X> <Y>    |   niri msg output <NAME> position auto
niri msg output <NAME> vrr <on|off> [--on-demand]
niri msg output <NAME> max-bpc <N>                      # main only (next release) — UNVERIFIED in 26.04
```

### Changes are temporary

- [src, doc comment on `Request::Output`]: "The configuration is changed temporarily and not saved into the config file. If the output configuration subsequently changes in the config file, these temporary changes will be forgotten."
- [rel 0.1.6] The same applies to a niri restart: transient changes are lost.
- `<NAME>` can be the connector or the make/model/serial string.
- If the output isn't connected, niri replies `OutputWasMissing` and still stores the change; it applies when the output connects [src: `OutputConfigChanged::OutputWasMissing` doc comment].

### `niri msg --json outputs`

[src] It returns a map of `Output` objects. Each has:

- `name` (connector), `make`, `model`, `serial` (may be null)
- `physical_size` [mm], `modes[]` (`width`, `height`, `refresh_rate` in mHz, `is_preferred`)
- `current_mode` (index; null if the output is disabled), `is_custom_mode`
- `vrr_supported`, `vrr_enabled`
- `logical` (`x`, `y`, `width`, `height`, `scale`, `transform`; null if disabled)
- `max_bpc`

### Event stream

`niri msg event-stream` (since 0.1.9) **does not emit output connect/disconnect events.**

- [src] The full `enum Event` on main has:
  - Workspaces*, WorkspaceUrgencyChanged, WorkspaceActivated, WorkspaceActiveWindowChanged
  - Windows*, WindowOpenedOrChanged, WindowClosed, WindowFocusChanged, WindowFocusTimestampChanged, WindowUrgencyChanged, WindowLayoutsChanged
  - KeyboardLayouts*, OverviewOpenedOrClosed, ConfigLoaded, ScreenshotCaptured, Casts*
  - There is **no `Output*` event.**
- Indirect signal: when a monitor disappears, its workspaces move, so a `WorkspacesChanged` event fires and each workspace's `output` field changes. You can use that as a trigger to re-query `niri msg --json outputs`. **[inference]**
- Options for a hotplug daemon:
  - (a) Listen to **wlr-output-management** heads, as kanshi and shikane do (section 5).
  - (b) Listen to udev `drm` change events and then run `niri msg --json outputs`.
  - (c) React to `WorkspacesChanged` from the event stream, plus slow polling.
  - Noctalia's `niri-displays` plugin uses "Noctalia's output-change hook" plus slow polling as a fallback (see section 12).

---

## 5. wlr-output-management (kanshi, shikane, wdisplays, way-displays)

- **Added in niri 0.1.8.** [rel 0.1.8: "@gmorer implemented the wlr-output-management protocol… you can now use third-party tools like kanshi or wdisplays"]
  - https://github.com/niri-wm/niri/releases/tag/v0.1.8
- [src] `src/protocols/output_management.rs`: `zwlr_output_manager_v1` at **version 4**. It's exposed only to unrestricted clients (`client_is_unrestricted`).
- **Changes are transient**, same as `niri msg output` [rel 0.1.8].
  - [src] `OutputManagementHandler::apply_output_config` replaces the in-memory `config.outputs` and reloads.
  - Nothing is written to disk. The changes are lost when you edit the `output` sections in the config file or restart niri.
- **niri FAQ recommends kanshi** for "different output configurations depending on what outputs are connected".
  - https://niri-wm.github.io/niri/FAQ.html#how-do-i-change-output-configuration-based-on-connected-monitors
- **Known bug:** [niri#676](https://github.com/niri-wm/niri/issues/676) "Race with kanshi loses output configuration when connected outputs change" is **still OPEN**. [#3333](https://github.com/niri-wm/niri/issues/3333) was closed as a duplicate of it.
  - Trigger: kanshi toggles the internal panel at the same moment the external monitor appears. niri's config-file settings (scale, transform) for the external monitor then get lost.
  - The noxdisplays plugin README calls out this race as its reason for using `niri msg` instead of kanshi.
- Third-party claims [UNVERIFIED by me on niri]:
  - kanshi-gtk4: "niri: v4 verified (26.04+)".
  - way-displays and wdisplays should work, since they use the same protocol.
- **wlr-output-power-management is NOT implemented.** [src: no `output_power` in `src/`] So `wlopm` won't work. Use `niri msg action power-off-monitors` / `power-on-monitors` instead.
- gnome-control-center's Displays panel can also apply changes transiently, through the Mutter D-Bus API [rel 25.02].

---

## 6. Laptop lid

- **niri turns off the internal panel automatically when the lid is closed AND an external monitor is connected.**
  - **Since 0.1.10** (2024-11-09) [rel 0.1.10: "I implemented disabling of the internal laptop monitor when closing the lid. So your workspaces will automatically move to the external screen."]
  - [docs Switch-Events]: "niri will already automatically turn the internal laptop monitor on and off in accordance with the laptop lid."
- **It turns back on when the lid opens.**
  - [src] `State::set_lid_closed()` calls `backend.on_output_config_changed()`.
  - `Tty::should_disable_laptop_panels()` returns false once the lid is open, so eDP is re-enabled unless the config/runtime has `off`.
- How niri decides [src: `src/backend/tty.rs`]:
  - Laptop panel = connector name starts with `eDP-`, `LVDS`, or `DSI-` (`utils::is_laptop_panel`).
  - The panel is disabled only if the lid is closed **and** at least one non-laptop connector is connected (has a CRTC).
  - With **no external monitor**, closing the lid leaves eDP on. Suspend is up to logind.
- **[inference] Edge case:** the check counts *connected* external connectors, even ones set to `off` in the config. Lid closed + external connected but set to `off` = no lit screen.
- Opt-out: `debug { keep-laptop-panel-on-when-lid-is-closed }` (since 0.1.10). It's hot-reloadable [src: triggers `output_config_changed`].
- **25.11** added lid-state monitoring through **logind**, alongside libinput. This fixes cases where niri missed the lid-open event after suspend and turned the panel off wrongly [rel 25.11].
- **How `off` on eDP interacts with the lid:**
  - `config.off || should_disable(...)`: either one turns the panel off [src].
  - Opening the lid **does not override** `off` in the config or a transient `niri msg output eDP-1 off`.
  - [inference] If eDP is `off` and you unplug the external monitor, niri won't turn eDP back on. You end up with no outputs, and something external has to run `niri msg output eDP-1 on`. The JDKamalakar DMS plugin advertises exactly this "Laptop Screen Protection" feature.

### `switch-events`

Since 0.1.10. Only `spawn` actions are allowed. **They run even while the session is locked.** [docs]
Docs: https://niri-wm.github.io/niri/Configuration:-Switch-Events.html

```kdl
switch-events {
    lid-close { spawn "notify-send" "The laptop lid is closed!"; }
    lid-open { spawn "notify-send" "The laptop lid is open!"; }
    tablet-mode-on { spawn "bash" "-c" "gsettings set org.gnome.desktop.a11y.applications screen-keyboard-enabled true"; }
    tablet-mode-off { spawn "bash" "-c" "gsettings set org.gnome.desktop.a11y.applications screen-keyboard-enabled false"; }
}
```

### Mapping the requested profiles onto what niri does

- **"Only external, lid closed"**: built in, nothing to configure.
- **"Only external, lid open"**: needs `off` on eDP, through either:
  - a transient `niri msg output eDP-1 off`, or
  - an included profile file.
- **"Laptop only"**: nothing to do once the external monitor is unplugged. But if eDP was set `off`, something must turn it back `on` (see the edge case above).
- **Manual switch:**

```kdl
binds {
    Mod+Shift+P { spawn "sh" "-c" "~/.local/bin/niri-display-profile next"; }
}
```

---

## 7. `render-drm-device`, `ignore-drm-device`, hybrid GPUs

Docs: https://niri-wm.github.io/niri/Configuration:-Debug-Options.html#render-drm-device

```kdl
debug {
    render-drm-device "/dev/dri/renderD129"
    // ignore-drm-device "/dev/dri/renderD130"   // 25.11+, repeatable
}
```

**Still under `debug {}`.**

- No non-debug or per-output equivalent exists in 26.04 or on main [src: `niri-config` has only `debug.render_drm_device`].
- Per-output render device is only a feature request:
  - [discussion #3969](https://github.com/niri-wm/niri/discussions/3969), 2026-05-03.
  - YaLTeR: "it is a hard problem that affects many parts of niri architecture" and "cosmic-comp supports it somewhat".
  - Nothing is planned.

**Hot reload: no. Changing it needs a niri restart.** [src]

- It's read in exactly one place, `primary_node_from_config()`, called from `Tty::new()` when the backend starts.
- `reload_config()` doesn't look at `render_drm_device`. (It does look at `ignored_drm_devices`.)

**`ignore-drm-device`:**

- Since **25.11** [docs, rel 25.11]. It's **hot-reloadable** [src: `ignored_nodes_changed` → `update_ignored_nodes_config()`].
- Since 26.04 it's re-evaluated when a new GPU is plugged in, so `/dev/dri/by-path/` symlinks work there [rel 26.04].
- Intended for GPU passthrough.
- If you ignore the NVIDIA card, the external monitor wired to it stops working entirely.

**FAQ entry** "How to fix lag on external monitors connected to a hybrid GPU laptop?":

- Added by YaLTeR in commit `4f0db78` on 2026-04-16, closing [#3674](https://github.com/niri-wm/niri/issues/3674).
- Link: https://niri-wm.github.io/niri/FAQ.html#how-to-fix-lag-on-external-monitors-connected-to-a-hybrid-gpu-laptop
- Its advice:
  - Use the laptop's **MUX switch** (dGPU-only mode) if it has one. The Zephyrus M16 has a MUX / "Ultimate" mode in Armoury Crate or `asusctl`/`supergfxctl`; that part is **UNVERIFIED** for this model and BIOS.
  - Otherwise set `render-drm-device` to the dGPU.
  - "Keep in mind that using the discrete GPU for rendering will make the laptop's battery deplete much faster."
- The #3674 reporter also added `wait-for-frame-completion-before-queueing` to the workaround. That's a reporter recommendation, not maintainer guidance.

**What if the render device is NVIDIA and the external monitor is unplugged?** [inference]

- niri picks its single render node at startup and keeps rendering *everything* on it, including eDP. It then copies frames from the dGPU to the iGPU for scanout.
- So the dGPU stays busy and can't reach D3cold: more battery drain and heat.
- niri won't move back to the iGPU on its own. You need a restart with a different config, i.e. log out and back in.
- Practical workaround:
  - Choose `render-drm-device` at session start, e.g. a wrapper script picks an include depending on whether you're on AC or docked.
  - Or accept a logout when switching between docked and mobile.
- Related: [#3265](https://github.com/niri-wm/niri/issues/3265) "ignore-drm-device didn't let nvidia gpu enter D3cold" (2026-01). The reporter later couldn't reproduce it; it was linked to NVIDIA open-gpu-kernel-modules#999 and to shell GPU monitors polling the dGPU.
  - Tip from that thread: turn off any dGPU temperature/usage widget in DMS/Noctalia, or the dGPU stays awake.
- dGPU hot-unplug (releasing the dGPU while running): [discussion #683](https://github.com/niri-wm/niri/discussions/683). Not supported; niri keeps the device open.

**Other hybrid-related debug flags** [docs]:

- `disable-10bit-output`, **next release**: "can currently cause problems on some Intel + NVIDIA mixed-GPU setups: the screen doesn't light up, or displays only white".
- `wait-for-frame-completion-before-queueing`
- `force-disable-connectors-on-resume`
- [rel 25.11] "Niri will now retry adding a DRM device if it previously failed. This fixes some cases where plugging a monitor into a laptop's port connected to the discrete GPU didn't work."

**NVIDIA VRAM fix** (docs, Nvidia page): set an application profile with `GLVidHeapReuseRatio 0` for the `niri` process.

- https://niri-wm.github.io/niri/Nvidia.html

---

## 8. Workspaces and windows on disconnect/reconnect

Docs: https://niri-wm.github.io/niri/Workspaces.html

[docs] "When you disconnect a monitor, its workspaces will automatically move to a different monitor. But, they will also 'remember' their original monitor, so when you reconnect it, the workspaces will automatically move back to it."

**Unnamed workspaces:**

- They "forget" their original monitor when you open a new window on them.

**Named workspaces** keep their original monitor until you move them explicitly:

- Since **25.02**, opening a window doesn't make them forget [docs Named-Workspaces, rel 25.02].
- Explicitly moving one (e.g. `move-workspace-to-monitor-*`) updates its original monitor, even if the move did nothing [rel 25.02].

**Other behavior:**

- Since 0.1.10 [rel], the **active workspace is preserved** across disconnect and reconnect.
- When the lid closes with an external monitor attached, eDP's workspaces move to the external monitor [rel 0.1.10].

**Named workspaces with `open-on-output`** (docs: https://niri-wm.github.io/niri/Configuration:-Named-Workspaces.html):

```kdl
workspace "chat" {
    open-on-output "Some Company CoolMonitor 1234"
}
```

- `open-on-output` has accepted make/model/serial since 0.1.9.
- **Next release only (not in 26.04):** you can write several `open-on-output` lines as a fallback list. The order is re-evaluated on every connect/disconnect, and "Connecting a higher-priority output will move the workspace there."

```kdl
workspace "browser" {
    open-on-output "DP-9"
    open-on-output "DP-4"
}
```

**Window rule `open-on-output`:**

- It applies once, when the window opens.
- It takes a connector or a make/model/serial string.
- Docs: https://niri-wm.github.io/niri/Configuration:-Window-Rules.html

```kdl
window-rule {
    match app-id=r#"^org\.telegram\.desktop$"#
    open-on-output "HDMI-A-1"
}
```

---

## 9. VRR, HDR, color management, ICC, gamma

**VRR: supported.**

- Per output since 0.1.5; `on-demand=true` since 0.1.9.
- The window rule `variable-refresh-rate true` controls the on-demand case.
- Known driver caveats [docs]:
  - The cursor can update at a low rate. Fix: `debug { disable-cursor-plane }` and reconnect the monitor.
  - Some monitors keep modesetting.
- `debug { skip-cursor-only-updates-during-vrr }` (25.08).

**HDR / `wp_color_management_v1`: NOT supported.**

- [src] There's no color-management protocol handler in `src/`.
- [rel 25.08] "@my4ng made niri turn off HDR. We don't support HDR yet, so enabled HDR carried over from other compositors would just result in broken colors."
- Tracking:
  - [discussion #1128](https://github.com/niri-wm/niri/discussions/1128). YaLTeR in 2025-02: "The plan for HDR and color management is to wait for cosmic-comp to implement it, then copy from there". 2025-11: blocked on [Smithay#1143](https://github.com/Smithay/smithay/pull/1143). 2026-06: a contributor is prototyping fullscreen passthrough.
  - [discussion #4394](https://github.com/niri-wm/niri/discussions/4394) (2026-08) "HDR/ICC Support" request.
- 10-bit output: niri tries 10-bit formats first. The `disable-10bit-output` debug flag (next release) exists for Intel+NVIDIA problems.

**ICC profiles: not supported by niri.**

- [discussion #2458](https://github.com/niri-wm/niri/discussions/2458), [reddit](https://www.reddit.com/r/niri/comments/1rc5kk7/color_managementicc_profile_support_any_plans/).
- DMS (DankMaterialShell / dux-shell) has `dms icc` for per-output ICC. It applies the profile through the **gamma** LUT, not real color management.
  - Docs: https://duxlabs.dev/docs/dms/cli-icc
  - PR: [dux-shell#3388](https://github.com/duxlabs-dev/dux-shell/pull/3388)
  - How that works is **UNVERIFIED** in detail.

**Gamma control (`wlr-gamma-control-unstable-v1`): supported since v0.1.4 (2024-03-30).**

- Release notes: https://github.com/niri-wm/niri/releases/tag/v0.1.4
- [src] `src/protocols/gamma_control.rs`, `GammaControlManagerState::new`.
- So **wlsunset, gammastep, and the DMS/Noctalia night light** all work.

**Brightness:** niri has no brightness setting. Use `brightnessctl` for the eDP backlight, and `ddcutil` (DDC/CI) for the external monitor.

---

## 10. Idle, DPMS, locking

| Feature | Status | Source |
|---|---|---|
| `ext-idle-notify-v1` | Supported (`IdleNotifierState`). **idle-notify v2** (ignores inhibitors) since **25.02** | [src `src/handlers/mod.rs`], [rel 25.02] |
| Idle inhibit (`zwp_idle_inhibit_manager_v1`) | Supported. The FreeDesktop ScreenSaver D-Bus inhibitor is also registered at `/ScreenSaver` since 25.08 (VLC etc.) | [src], [rel 25.08] |
| `ext-session-lock-v1` | Supported: swaylock, hyprlock, gtklock, the Noctalia/DMS lock. A dead locker leaves a red screen; recovery is in the FAQ. niri sets logind `LockedHint` since 25.08 | [src], [docs FAQ], [rel 25.08] |
| DPMS | `niri msg action power-off-monitors` / `power-on-monitors` (any input also wakes the monitors). Default bind `Mod+Shift+P { power-off-monitors; }` | [src `niri-ipc` `Action::PowerOffMonitors/PowerOnMonitors`], `resources/default-config.kdl` |
| wlr-output-power-management (`wlopm`) | **Not implemented** | [src] |
| Built-in idle timeout | **None.** No idle/timeout option exists in `niri-config`. Use swayidle/hypridle, or the shell's idle manager | [src grep], [docs Example-systemd-Setup] |

The documented swayidle unit (https://niri-wm.github.io/niri/Example-systemd-Setup.html):

```
ExecStart=/usr/bin/swayidle -w timeout 601 'niri msg action power-off-monitors' timeout 600 'swaylock -f' before-sleep 'swaylock -f'
```

- Lock binds:
  - `Super+Alt+L allow-when-locked=true { spawn "swaylock"; }` respawns a locker when the screen is red.
  - `allow-inhibiting=false` lets a lock bind work even while a client inhibits shortcuts.

---

## 11. Scale

- **Fractional scale:** supported since 0.1.7, using `wp-fractional-scale-v1` [src: `FractionalScaleManagerState`].
- [src] The scale is snapped to the nearest **N/120** (`closest_representable_scale`).
- Layout uses fractional logical coordinates rounded to physical pixels. See https://niri-wm.github.io/niri/Development:-Fractional-Layout.html .
- **Mixed scales:** fully supported. Every output has its own scale, and windows re-round their sizes when they move between outputs [docs Fractional-Layout].
- Xwayland apps go through xwayland-satellite and are rendered at scale 1, so they're blurry on scaled outputs. That's the usual satellite limitation and is **UNVERIFIED** here.

**What niri picks automatically** when `scale` is unset [src `src/utils/scale.rs`, ported from Mutter]:

- Target DPI is 135 below 20" and 110 at 20" and above.
- Steps of 0.25, between 1 and 4.
- The logical area must be at least 800×480.

I ran that algorithm with assumed physical sizes; the real EDID mm values aren't verified:

| Panel | Approx. DPI | Ideal | Auto-picked | Logical size | Practical choice |
|---|---|---|---|---|---|
| 16" 2560×1600 (~345×215 mm) | ~189 | 1.40 | **1.5** | 1707×1067 | 1.5. Or 1.6 → exactly 1600×1000, and 1.6×120 = 192 is representable. 1.25 → 2048×1280 if you want more space |
| 27" 2560×1440 (~597×336 mm) | ~109 | 0.99 | **1.0** | 2560×1440 | 1.0 |

- Positioning uses logical pixels. With eDP at 1.5 on the left, the external monitor goes at `x=1707` (1706.67 rounded up). Otherwise niri moves it because the outputs overlap.

---

## 12. GUI / output configurators for niri

Stars, last push and license come from the GitHub/Codeberg APIs on 2026-12-06.

| Tool | URL | Stars | Last push / release | License | Approach |
|---|---|---|---|---|---|
| **nwg-displays** | https://github.com/nwg-piotr/nwg-displays | 1139 | 2026-10-20 | MIT | GTK3. Supports sway, Hyprland, **niri**, mangowm. Writes `~/.config/niri/monitor.kdl` and adds `include "monitor.kdl"` to `config.kdl`, which niri live-reloads. Needs `wlr-randr` to read state on niri. Workspace assignment is disabled for niri. **Persistent (KDL)**. No hotplug profiles |
| **DMS / dux-shell built-in Display Config** (DankMaterialShell, renamed dux-shell) | https://github.com/duxlabs-dev/dux-shell | 9299 | 2026-12-05 | MIT | [src] Writes `~/.config/niri/dms/outputs.kdl`, which is a **symlink to the active profile**, after running `niri validate`. Live changes are sent with `niri msg output … on/off/mode/position set/vrr [--on-demand]`. Has display profiles with an "Auto" profile-select toggle. The Go core also has a wlr-output-management client. Monitor configurator since DMS 1.2 (https://duxlabs.dev/blog/v1-2-release) |
| **noxdisplays** (Noctalia plugin) | https://github.com/r1sq/noxdisplays (README says `raff4el/noxdisplays`) | 0 | 2026-09-07 | MIT | Noctalia ≥ 5.0.1 (plugin API 24). Profiles keyed to the exact set of connected monitors, **reapplied on hotplug**, with a keybindable profile switch. Uses **only `niri msg`**, keeps its own store, never writes config.kdl. Avoids kanshi on purpose because of niri#676. **Closest match to the requested profiles under Noctalia** |
| **Niri Displays** (Noctalia community plugin `raycursive/niri-displays`) | https://noctalia.dev/plugins/community/niri-displays · https://github.com/noctalia-dev/community-plugins/tree/main/niri-displays | repo 189 | v0.5.1, 2026-10-25 | repo has no license field | Bar widget and panel. Transient changes through `niri msg output` (on/off, mode, scale, transform, position). Has resolution→scale presets. Event-driven through Noctalia's output-change hook, with polling as a fallback. **Doesn't persist** |
| **Niri Display Manager** | https://github.com/rickycbanks/niri_display_manager | 16 | 2026-09-11 | MIT | PySide6/QML. Talks to the niri IPC socket directly. Preview with a 10 s auto-revert. JSON profiles in `~/.config/niri/ndm-profiles/`. **`--daemon` mode, with a systemd user unit, auto-applies profiles on hotplug.** Writes `output` blocks into whichever KDL file they're in, following includes, or creates `outputs.kdl` plus an include. Ships .deb, .rpm, and AUR packages |
| **NiriMod** | https://github.com/srinivasr/nirimod | 522 | 2026-11-13 | MIT | GTK4/libadwaita editor for the whole config, including a drag-and-drop multi-monitor layout. Writes KDL into the file each node came from (follows `include`s up to 5 levels). Runs `niri validate` before saving and writes atomically |
| **niri-settings** | https://github.com/stefonarch/niri-settings (Codeberg mirror: https://codeberg.org/stefonarch/niri-settings) | 162 | 2026-12-03 | GPL-2.0 | PyQt6 settings GUI for appearance, input and binds, plus an outputs info "toolbox". Writes `basicsettings.kdl` and `keybinds.kdl` and adds includes (needs ≥ 25.11). **No output layout editor**, as far as the README describes |
| **kanshi-gtk4** | https://github.com/grigio/kanshi-gtk4 | 27 | 2026-12-03 | GPL-3.0 | Rust/GTK4. Talks `zwlr_output_manager_v1` directly ("niri: v4 verified (26.04+)"). Arranges outputs and saves them as a **kanshi profile** in `~/.config/kanshi/config`. Hotplug switching is then done by kanshi, which is exposed to niri#676 |
| **Monique** | https://github.com/ToRvaLDz/monique | 203 | 2026-11-22 | GPL-3.0 | Supports Hyprland, Sway, niri, Umbriel. On niri it writes `~/.config/niri/monitors.kdl` and talks JSON to the niri socket. Has profiles |
| **DMS-Niri_Display_Settings** (DMS plugin `niriDSA`) | https://github.com/JDKamalakar/DMS-Niri_Display_Settings | 0 | 2026-12-03 | none | Profiles: Internal only / External only / Extend / Mirror (mirror uses `wl-mirror`). Auto-apply on hotplug. **"Automatically enables laptop display when external screens are unplugged."** IPC: `dms ipc call niriDSA …`. **Requires DMS, not Noctalia** |
| dms-niri-display-settings | https://github.com/hthienloc/dms-niri-display-settings | 10 | 2026-09-01 | MIT | **Archived** DMS plugin |
| nirimon (TUI) | https://codeberg.org/stepbrobd/nirimon | 0 | 2026-11-12 | ? | TUI with visual layout, drag-and-drop, and profiles. Approach **UNVERIFIED** (README not fetched) |
| shikane | https://github.com/hw0lff/shikane (mirror) | 156 | 2026-06-20 | MIT | Profile daemon over wlr-output-management. Same transient semantics. Matches by make/model/serial |
| way-displays | https://github.com/alex-courtis/way-displays | 381 | 2026-11-26 | MIT | Auto-arrange daemon over wlr-output-management. niri compatibility **UNVERIFIED** |
| wdisplays | https://github.com/artizirk/wdisplays | 291 | 2026-10-05 | NOASSERTION in the API (UNVERIFIED) | GTK GUI over wlr-output-management. Transient. Mentioned in the niri 0.1.8 release notes |
| kanshi | https://gitlab.freedesktop.org/emersion/kanshi (the GitHub mirror is archived) | — | — | MIT | Recommended in the niri FAQ. Subject to niri#676 |

Not output tools:

- `cachyos-niri-settings` (https://github.com/CachyOS/cachyos-niri-settings, 75 stars, last push 2025-12) is only CachyOS's default config files, not a GUI.
- `niri-settings-git` on the AUR is stefonarch's niri-settings.

---

## Practical takeaways for the profile setup [inference, built from the verified facts above]

1. Put all `output` blocks in **one** file that `config.kdl` includes, e.g. `include "outputs.kdl"`, where `outputs.kdl` is generated by a script or a GUI.
   - Match the Xiaomi by `"Xiaomi Corporation XMI27B1 <serial>"` and eDP by `"eDP-1"`.
2. Lid-closed external-only needs nothing; niri ≥ 0.1.10 handles it.
3. For external-only with the lid open, use `niri msg output eDP-1 off`. It's transient, which is good: a niri restart brings the panel back. Or rewrite `outputs.kdl` with `off` for persistence.
   - Either way, a hotplug watcher must run `niri msg output eDP-1 on` when the Xiaomi disappears.
   - The event stream has no output events, so trigger on wlr-output-management heads, udev, or `WorkspacesChanged`, plus a re-query of `niri msg --json outputs`.
4. Ready-made options under Noctalia:
   - **noxdisplays**: hotplug profiles through `niri msg`.
   - **Niri Display Manager** `--daemon`: hotplug profiles that write KDL.
   - DMS plugins need DMS, not Noctalia.
5. `render-drm-device` is restart-only and global.
   - When the dGPU renders, it stays powered even after you unplug the external monitor.
   - Choose it once per session. Or use the MUX/dGPU-only mode when docked: it needs a reboot but gives no cross-GPU copies and no Optimus hassle.
6. No HDR or ICC in niri. Night light through gamma works.

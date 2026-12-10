#!/usr/bin/env python3
"""Экран блокировки — из репо, а не из GUI.

Noctalia копирует раздел [lockscreen_widgets] в ~/.local/state/noctalia/settings.toml (при первом
запуске и при правке в редакторе виджетов), и эта копия перекрывает config.toml. Скрипт убирает копию,
если в репо раздел задан; Noctalia после config-reload берёт раздел из config.toml.
Запуск: хук final в mise.desktop.toml (при каждом bootstrap). Идемпотентно.
"""
import os
import re
import subprocess
import sys

STATE = os.path.expanduser("~/.local/state/noctalia/settings.toml")
REPO = os.path.join(os.path.dirname(os.path.realpath(__file__)), "config.toml")
SECTION = "lockscreen_widgets"


def strip_section(text: str, section: str) -> tuple[str, bool]:
    out, skip, removed = [], False, False
    for line in text.split("\n"):
        header = re.match(r"^\s*\[\[?\s*([^\]]+?)\s*\]\]?\s*(#.*)?$", line)
        if header:
            name = header.group(1).strip().strip('"')
            skip = name == section or name.startswith(section + ".")
            removed |= skip
        if not skip:
            out.append(line)
    return "\n".join(out), removed


def main() -> int:
    with open(REPO, encoding="utf-8") as f:
        if not re.search(rf"^\[{SECTION}\]", f.read(), re.M):
            return 0
    if not os.path.exists(STATE):
        return 0
    with open(STATE, encoding="utf-8") as f:
        text = f.read()
    new, removed = strip_section(text, SECTION)
    if not removed:
        print("noctalia: экран блокировки — из репо, копии в settings.toml нет")
        return 0
    with open(STATE, "w", encoding="utf-8") as f:
        f.write(new)
    print("noctalia: убрал копию [lockscreen_widgets] из settings.toml — экран блокировки снова из репо")
    subprocess.run(["noctalia", "msg", "config-reload"], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    return 0


if __name__ == "__main__":
    sys.exit(main())

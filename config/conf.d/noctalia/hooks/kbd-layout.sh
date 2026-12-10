#!/bin/sh
# dotfiles (config/conf.d/noctalia): пароль на экране блокировки всегда вводится в первой раскладке (US).
# lock — запомнить текущую раскладку niri и включить первую; unlock — вернуть прежнюю.
state="${XDG_RUNTIME_DIR:?}/noctalia-kbd-idx"
case "$1" in
lock)
	niri msg -j keyboard-layouts | grep -o '"current_idx":[0-9]*' | cut -d: -f2 > "$state"
	niri msg action switch-layout 0
	;;
unlock)
	[ -s "$state" ] && niri msg action switch-layout "$(cat "$state")"
	;;
esac
exit 0

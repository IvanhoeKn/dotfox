"""Тесты правил уведомлений notify.toml: python3 -I -m unittest discover -s config/conf.d/notify/tests -v"""
import importlib.machinery
import importlib.util
import os
import re
import tomllib
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
MOD = os.path.join(HERE, "..")
REPO_CONF = os.path.join(MOD, "..")
POLICY = os.path.join(MOD, "notify.toml")

_loader = importlib.machinery.SourceFileLoader("dotfox_notify", os.path.join(MOD, "dotfox-notify"))
_spec = importlib.util.spec_from_loader("dotfox_notify", _loader)
dn = importlib.util.module_from_spec(_spec)
_loader.exec_module(dn)

with open(POLICY, "rb") as _f:
    DATA = tomllib.load(_f)
NOTIF = DATA["notification"]
FILTERS = NOTIF["filter"]
ORDER = NOTIF["filter_order"]

# Категории из спеки (docs/specs/2026-12-10-notifications-design.md § 4.2)
SPEC_CATEGORIES = {"vpn.attention", "vpn.session-expiring", "vpn.session-expiring.soon", "network.conflict",
                   "timer.done", "agent.waiting", "agent.done"}
# Пробивают «Фокус» и звенят — решения Сёмы (спека § 2)
BYPASS = {"dotfox-vpn-attention", "dotfox-vpn-session-expiring-soon", "dotfox-timer-done", "dotfox-agent-waiting",
          "hermes-waiting", "claude-waiting"}
SOUND = {"dotfox-timer-done"}
LEGACY = {}   # временные фильтры старых категорий (сейчас нет: netpool перешёл на network.conflict, 2386b46)

# Заголовки Hermes Desktop (apps/desktop/src/i18n/{en,ru}.ts: approvalTitle, inputTitle, *TitleNamed)
HERMES_WAITING = ["Approval needed", "Input needed", "Требуется одобрение", "Требуется ввод",
                  "Approval needed — dotfiles", "Требуется ввод — dotfiles"]
HERMES_OTHER = ["Response ready", "Ответ готов", "Turn failed", "Background task finished"]


def enabled(name):
    return FILTERS[name].get("enabled", True)


class TestPolicy(unittest.TestCase):
    def test_filter_order_matches_filters(self):
        self.assertEqual(len(ORDER), len(set(ORDER)), "повтор в filter_order")
        self.assertEqual(set(ORDER), set(FILTERS))

    def test_dotfox_filters_match_name(self):
        for name, flt in FILTERS.items():
            if not name.startswith("dotfox-"):
                continue
            if name in LEGACY:
                self.assertEqual(flt["match"], LEGACY[name])
                continue
            self.assertTrue(flt["match"].startswith("x-dotfox."), name)
            # имя = категория с точками → дефисами (в самой категории дефисы тоже бывают: session-expiring)
            self.assertEqual(flt["match"][len("x-dotfox."):].replace(".", "-"), name[len("dotfox-"):], name)

    def test_dotfox_first_then_apps_then_everything_else(self):
        kinds = ["dotfox" if n.startswith("dotfox-") else "rest" for n in ORDER[:-1]]
        self.assertEqual(kinds, sorted(kinds), "свои категории — первыми")
        self.assertEqual(ORDER[-1], "everything-else")

    def test_everything_else_last_silent(self):
        e = FILTERS["everything-else"]
        self.assertNotIn("match", e)
        self.assertTrue(re.search(e["match_content"], ""), "пустой заголовок тоже ловится")
        self.assertIs(e["play_sound"], False)
        self.assertIs(e["show_toast"], True)
        self.assertIs(e["save_history"], True)
        self.assertFalse(e.get("bypass_dnd", False))

    def test_bypass_set(self):
        got = {n for n, f in FILTERS.items() if f.get("bypass_dnd") and enabled(n)}
        self.assertEqual(got, BYPASS)

    def test_sound_set(self):
        # play_sound по умолчанию true у Noctalia — значит, у каждого фильтра он обязан быть задан явно
        for n, f in FILTERS.items():
            self.assertIn("play_sound", f, n)
        got = {n for n, f in FILTERS.items() if f["play_sound"] and enabled(n)}
        self.assertEqual(got, SOUND)

    def test_no_allowed_urgencies(self):
        for n, f in FILTERS.items():
            self.assertNotIn("allowed_urgencies", f, f"{n}: allowed_urgencies глушит целиком (S2)")

    def test_calendar_disabled(self):
        self.assertIs(FILTERS["calendar"]["enabled"], False)

    def test_hermes_regex_matches_both_languages(self):
        w, o = FILTERS["hermes-waiting"], FILTERS["hermes-other"]
        self.assertEqual(w["match"], "hermes")
        self.assertEqual(o["match"], "hermes")
        self.assertLess(ORDER.index("hermes-waiting"), ORDER.index("hermes-other"))
        rx = re.compile(w["match_content"], re.I)
        for t in HERMES_WAITING:
            self.assertTrue(rx.search(t), t)
        for t in HERMES_OTHER:
            self.assertFalse(rx.search(t), t)
        self.assertIs(o["show_toast"], False)

    def test_claude_regex(self):
        w, o = FILTERS["claude-waiting"], FILTERS["claude-other"]
        for f in (w, o):
            self.assertEqual(f["match"], "com.mitchellh.ghostty")
        rw, ro = re.compile(w["match_content"], re.I), re.compile(o["match_content"], re.I)
        self.assertTrue(rw.search("Claude needs your permission to use Bash"))
        self.assertTrue(rw.search("Claude needs your approval for a review artifact"))
        self.assertFalse(rw.search("Claude is waiting for your input"))
        self.assertTrue(ro.search("Claude is waiting for your input"))
        self.assertFalse(ro.search("build finished"))
        self.assertIs(o["show_toast"], False)

    def test_no_notification_section_in_noctalia_config(self):
        with open(os.path.join(REPO_CONF, "noctalia", "config.toml"), "rb") as f:
            self.assertNotIn("notification", tomllib.load(f))

    def test_dotfox_notify_knows_all(self):
        self.assertTrue(SPEC_CATEGORIES <= dn.load_categories(POLICY))

    def test_sound_switch_on(self):
        self.assertIs(DATA["audio"]["enable_notification_sounds"], True)


if __name__ == "__main__":
    unittest.main()

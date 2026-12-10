"""Тесты dotfox-notify: python3 -I -m unittest discover -s config/conf.d/notify/tests -v"""
import importlib.machinery
import importlib.util
import os
import pathlib
import stat
import tempfile
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
_loader = importlib.machinery.SourceFileLoader("dotfox_notify", os.path.join(HERE, "..", "dotfox-notify"))
_spec = importlib.util.spec_from_loader("dotfox_notify", _loader)
dn = importlib.util.module_from_spec(_spec)
_loader.exec_module(dn)

POLICY = """
[notification]
filter_order = ["dotfox-vpn-attention", "dotfox-disk-critical", "everything-else"]

[notification.filter.dotfox-vpn-attention]
match = "x-dotfox.vpn.attention"
bypass_dnd = true

[notification.filter.dotfox-disk-critical]
match = "x-dotfox.disk.critical"

[notification.filter.hermes-waiting]
match = "hermes"
match_content = "^Approval needed"

[notification.filter.everything-else]
match_content = "^"
play_sound = false
"""

# Фейковый notify-send: пишет argv (по строке) в $FAKE_ARGV, печатает id из $FAKE_ID (и действие из $FAKE_ACTION).
FAKE = """#!/bin/sh
: > "$FAKE_ARGV"
for a in "$@"; do printf '%s\\n' "$a" >> "$FAKE_ARGV"; done
echo "${FAKE_ID:-7}"
[ -n "${FAKE_ACTION:-}" ] && echo "$FAKE_ACTION"
exit 0
"""


class Base(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        t = pathlib.Path(self.tmp.name)
        self.policy = t / "notify.toml"
        self.policy.write_text(POLICY, encoding="utf-8")
        fake = t / "notify-send"
        fake.write_text(FAKE, encoding="utf-8")
        fake.chmod(fake.stat().st_mode | stat.S_IEXEC)
        self.argv_file = t / "argv"
        self.run_dir = t / "run"
        self.state = t / "state"
        self.env = {
            "HOME": str(t / "home"),
            "DOTFOX_NOTIFY_POLICY": str(self.policy),
            "DOTFOX_NOTIFY_SEND": str(fake),
            "XDG_RUNTIME_DIR": str(self.run_dir),
            "XDG_STATE_HOME": str(self.state),
            "FAKE_ARGV": str(self.argv_file),
            "PATH": os.environ.get("PATH", "/usr/bin:/bin"),
        }

    def tearDown(self):
        self.tmp.cleanup()

    def sent(self):
        return self.argv_file.read_text(encoding="utf-8").splitlines()

    def run_main(self, *args, **env):
        e = dict(self.env, **env)
        return dn.main(list(args), e)


class TestPure(Base):
    def test_load_categories_only_dotfox(self):
        self.assertEqual(dn.load_categories(str(self.policy)), {"vpn.attention", "disk.critical"})

    def test_urgency_critical_suffix(self):
        self.assertEqual(dn.urgency_for("disk.critical"), "critical")
        self.assertEqual(dn.urgency_for("vpn.attention"), "normal")
        self.assertEqual(dn.urgency_for("critical.thing"), "normal")

    def test_argv_basic(self):
        argv = dn.build_argv("vpn.attention", "Трафик остановлен", "текст", "VPN", None, [], None)
        self.assertEqual(argv, ["-a", "VPN", "-u", "normal", "-c", "x-dotfox.vpn.attention", "-p",
                                "Трафик остановлен", "текст"])

    def test_argv_icon_and_actions(self):
        argv = dn.build_argv("vpn.attention", "T", "B", "VPN", "shield", ["open=Открыть панель VPN"], None)
        self.assertEqual(argv, ["-a", "VPN", "-u", "normal", "-c", "x-dotfox.vpn.attention", "-p",
                                "-i", "shield", "-A", "open=Открыть панель VPN", "T", "B"])

    def test_argv_replace(self):
        argv = dn.build_argv("vpn.attention", "T", "", "VPN", None, [], 42)
        self.assertEqual(argv, ["-a", "VPN", "-u", "normal", "-c", "x-dotfox.vpn.attention", "-p",
                                "-r", "42", "T"])

    def test_empty_body_omitted(self):
        argv = dn.build_argv("disk.critical", "T", "", "Диск", None, [], None)
        self.assertEqual(argv[-1], "T")
        self.assertIn("critical", argv)


class TestMain(Base):
    def test_sends(self):
        self.assertEqual(self.run_main("vpn.attention", "Трафик остановлен", "текст", "--app", "VPN"), 0)
        self.assertEqual(self.sent(), ["-a", "VPN", "-u", "normal", "-c", "x-dotfox.vpn.attention", "-p",
                                       "Трафик остановлен", "текст"])

    def test_unknown_category_exit_2(self):
        with self.assertLogs(dn.LOG, "ERROR") as cm:
            rc = self.run_main("vpn.atention", "T", "--app", "VPN")
        self.assertEqual(rc, 2)
        msg = "\n".join(cm.output)
        self.assertIn("vpn.atention", msg)
        self.assertIn(str(self.policy), msg)
        self.assertFalse(self.argv_file.exists())

    def test_missing_policy_exit_3(self):
        with self.assertLogs(dn.LOG, "ERROR") as cm:
            rc = self.run_main("vpn.attention", "T", "--app", "VPN", DOTFOX_NOTIFY_POLICY=self.tmp.name + "/nope.toml")
        self.assertEqual(rc, 3)
        self.assertIn("nope.toml", "\n".join(cm.output))

    def test_app_required(self):
        with self.assertRaises(SystemExit) as cm:
            self.run_main("vpn.attention", "T")
        self.assertEqual(cm.exception.code, 2)

    def test_title_with_quotes_newlines_passthrough(self):
        title = 'Сеть "дом"\nи \'кафе\' $HOME `x`'
        self.assertEqual(self.run_main("vpn.attention", title, "--app", "VPN"), 0)
        sent = self.argv_file.read_text(encoding="utf-8")
        self.assertIn(title + "\n", sent)

    def test_replace_saves_and_reuses_id(self):
        self.assertEqual(self.run_main("vpn.attention", "T", "--app", "VPN", "--replace", "shield", FAKE_ID="41"), 0)
        self.assertNotIn("-r", self.sent())
        self.assertEqual((self.run_dir / "dotfox-notify" / "shield").read_text().strip(), "41")
        self.assertEqual(self.run_main("vpn.attention", "T2", "--app", "VPN", "--replace", "shield", FAKE_ID="41"), 0)
        self.assertEqual(self.sent()[7:9], ["-r", "41"])

    def test_replace_stale_id_overwritten(self):
        d = self.run_dir / "dotfox-notify"
        d.mkdir(parents=True)
        (d / "shield").write_text("5\n")
        self.assertEqual(self.run_main("vpn.attention", "T", "--app", "VPN", "--replace", "shield", FAKE_ID="99"), 0)
        self.assertEqual(self.sent()[7:9], ["-r", "5"])
        self.assertEqual((d / "shield").read_text().strip(), "99")

    def test_replace_key_sanitized(self):
        self.assertEqual(self.run_main("vpn.attention", "T", "--app", "VPN", "--replace", "../../etc/x"), 0)
        files = list((self.run_dir / "dotfox-notify").iterdir())
        self.assertEqual(len(files), 1)
        self.assertEqual(files[0].parent, self.run_dir / "dotfox-notify")

    def test_action_printed(self):
        import contextlib
        import io
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            rc = self.run_main("vpn.attention", "T", "--app", "VPN", "--action", "open=Открыть", FAKE_ACTION="open")
        self.assertEqual(rc, 0)
        self.assertEqual(out.getvalue().strip(), "open")

    def test_log_has_no_body(self):
        self.run_main("vpn.attention", "Заголовок", "секретный текст", "--app", "VPN")
        log = (self.state / "dotfox" / "notify.log").read_text(encoding="utf-8")
        self.assertIn("vpn.attention\tVPN\tЗаголовок", log)
        self.assertNotIn("секретный", log)


class TestDoctor(Base):
    def test_doctor_ok(self):
        self.assertEqual(self.run_main("doctor"), 0)

    def test_doctor_flags_notification_in_settings(self):
        st = self.state / "noctalia"
        st.mkdir(parents=True)
        (st / "settings.toml").write_text("[notification]\nwidth = 400\n", encoding="utf-8")
        with self.assertLogs(dn.LOG, "WARNING") as cm:
            rc = self.run_main("doctor")
        self.assertEqual(rc, 1)
        self.assertIn(str(st / "settings.toml"), "\n".join(cm.output))

    def test_doctor_missing_policy(self):
        with self.assertLogs(dn.LOG, "WARNING"):
            rc = self.run_main("doctor", DOTFOX_NOTIFY_POLICY=self.tmp.name + "/nope.toml")
        self.assertEqual(rc, 1)


if __name__ == "__main__":
    unittest.main()

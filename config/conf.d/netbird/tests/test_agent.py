"""Тесты netbird-agent (без сети, root и демона): python3 -m unittest discover -s config/conf.d/netbird/tests -v
Адреса — выдуманные."""
import importlib.machinery
import importlib.util
import os
import unittest
from datetime import datetime, timezone

HERE = os.path.dirname(os.path.abspath(__file__))
_loader = importlib.machinery.SourceFileLoader("netbird_agent", os.path.join(HERE, "..", "netbird-agent"))
_spec = importlib.util.spec_from_loader("netbird_agent", _loader)
na = importlib.util.module_from_spec(_spec)
_loader.exec_module(na)

NOW = datetime(2026, 12, 11, 9, 0, tzinfo=timezone.utc)

INSTANCES = """
# комментарий
[work]
socket = "unix:///var/run/netbird.sock"
url_key = "NETBIRD_WORK_URL"

[home]
socket = "unix:///var/run/netbird-home.sock"
url_key = "NETBIRD_HOME_URL"
up_flags = ["--wireguard-port", "51821", "--disable-dns"]
"""


def status(daemon="Connected", expires=None, events=()):
    d = {"daemonStatus": daemon, "netbirdIp": "100.92.1.2/16" if daemon == "Connected" else "",
         "fqdn": "segfault.netbird.cloud", "management": {"url": "https://nb.example.org:443", "connected": True},
         "events": list(events)}
    if expires:
        d["sessionExpiresAt"] = expires
    return d


def warn_event(expires, final=False, lead=10):
    md = {"session_warning": "true", "session_expires_at": expires, "lead_minutes": str(lead)}
    if final:
        md["session_final_warning"] = "true"
    return {"id": "e1", "severity": "WARNING", "category": "AUTHENTICATION", "message": "session expires soon",
            "userMessage": "", "timestamp": "2026-12-11T08:50:00Z", "metadata": md}


class Instances(unittest.TestCase):
    def test_parse(self):
        inst = na.parse_instances(INSTANCES)
        self.assertEqual([i["id"] for i in inst], ["work", "home"])
        self.assertEqual(inst[0]["up_flags"], [])
        self.assertEqual(inst[1]["up_flags"], ["--wireguard-port", "51821", "--disable-dns"])

    def test_socket_required(self):
        with self.assertRaises(ValueError):
            na.parse_instances('[work]\nurl_key = "X"\n')

    def test_env_file(self):
        env = na.parse_env("NETBIRD_WORK_URL='https://nb.example.org:443'\nNETBIRD_HOME_URL=''\n# x\n")
        self.assertEqual(env, {"NETBIRD_WORK_URL": "https://nb.example.org:443", "NETBIRD_HOME_URL": ""})


class Summarize(unittest.TestCase):
    def test_states(self):
        self.assertEqual(na.summarize(status("Connected"), NOW)["state"], "up")
        self.assertEqual(na.summarize(status("Connecting"), NOW)["state"], "connecting")
        for s in ("NeedsLogin", "LoginFailed", "SessionExpired"):
            self.assertEqual(na.summarize(status(s), NOW)["state"], "login_required", s)
        self.assertEqual(na.summarize(status("Idle"), NOW)["state"], "down")
        self.assertEqual(na.summarize(None, NOW)["state"], "unknown")

    def test_expiry_and_warning_from_daemon_event(self):
        exp = "2026-12-11T09:08:00Z"
        s = na.summarize(status("Connected", exp, [warn_event(exp)]), NOW)
        self.assertEqual(s["session_expires_at"], exp)
        self.assertEqual(s["expiring"], exp)

    def test_stale_warning_ignored(self):
        # предупреждение о прошлом сроке (сессию уже продлили) — не «истекает»
        s = na.summarize(status("Connected", "2026-12-11T21:00:00Z", [warn_event("2026-12-11T08:58:00Z")]), NOW)
        self.assertIsNone(s["expiring"])

    def test_no_warning_without_daemon_event(self):
        # сроки предупреждений — дело демона NetBird (10 и 2 минуты), агент их не вписывает
        s = na.summarize(status("Connected", "2026-12-11T09:05:00Z"), NOW)
        self.assertIsNone(s["expiring"])


class Decide(unittest.TestCase):
    def test_login_required_once(self):
        prev = na.summarize(status("Connected"), NOW)
        cur = na.summarize(status("NeedsLogin"), NOW)
        self.assertEqual(na.decide(prev, cur), ["notify_login"])
        self.assertEqual(na.decide(cur, cur), [])               # не повторяем каждый опрос

    def test_first_poll_login_required(self):
        self.assertEqual(na.decide(None, na.summarize(status("NeedsLogin"), NOW)), ["notify_login"])

    def test_expiring_once_per_deadline(self):
        exp = "2026-12-11T09:08:00Z"
        prev = na.summarize(status("Connected", exp), NOW)
        cur = na.summarize(status("Connected", exp, [warn_event(exp)]), NOW)
        self.assertEqual(na.decide(prev, cur), ["notify_extend"])
        cur2 = na.summarize(status("Connected", exp, [warn_event(exp, final=True, lead=2), warn_event(exp)]), NOW)
        self.assertEqual(na.decide(cur, cur2), [])               # второе предупреждение того же срока — молчим

    def test_connected_closes(self):
        prev = na.summarize(status("NeedsLogin"), NOW)
        self.assertEqual(na.decide(prev, na.summarize(status("Connected"), NOW)), ["close"])

    def test_daemon_down_is_quiet(self):
        # демон перезапускается — не повод для уведомления (это щит, задача 3)
        self.assertEqual(na.decide(na.summarize(status("Connected"), NOW), na.summarize(None, NOW)), [])


class LoginCommand(unittest.TestCase):
    def setUp(self):
        self.inst = na.parse_instances(INSTANCES)

    def test_up_with_url_and_flags(self):
        cmd = na.login_command(self.inst[1], {"NETBIRD_HOME_URL": "https://nb.example.org:443"}, extend=False)
        self.assertEqual(cmd, ["netbird", "up", "--no-browser", "--daemon-addr", "unix:///var/run/netbird-home.sock",
                               "--management-url", "https://nb.example.org:443",
                               "--wireguard-port", "51821", "--disable-dns"])

    def test_extend(self):
        cmd = na.login_command(self.inst[0], {"NETBIRD_WORK_URL": "https://x"}, extend=True)
        self.assertEqual(cmd, ["netbird", "login", "--extend", "--no-browser",
                               "--daemon-addr", "unix:///var/run/netbird.sock"])

    def test_no_url_is_error(self):
        with self.assertRaises(ValueError):
            na.login_command(self.inst[0], {"NETBIRD_WORK_URL": ""}, extend=False)

    def test_url_from_output(self):
        out = "Use this URL to log in:\n\nhttps://sso.example.org/realms/r/device?user_code=ABCD-EFGH \n\n"
        self.assertEqual(na.find_url(out), "https://sso.example.org/realms/r/device?user_code=ABCD-EFGH")
        self.assertIsNone(na.find_url("Connected\n"))


class CliEnv(unittest.TestCase):
    def test_separate_config_per_instance(self):
        import tempfile
        with tempfile.TemporaryDirectory() as d:
            old = os.environ.get("XDG_STATE_HOME")
            os.environ["XDG_STATE_HOME"] = d
            try:
                inst = na.parse_instances(INSTANCES)
                a, b = na.cli_env(inst[0])["XDG_CONFIG_HOME"], na.cli_env(inst[1])["XDG_CONFIG_HOME"]
            finally:
                if old is None:
                    del os.environ["XDG_STATE_HOME"]
                else:
                    os.environ["XDG_STATE_HOME"] = old
            self.assertNotEqual(a, b)
            self.assertTrue(os.path.isdir(a) and os.path.isdir(b))


class Texts(unittest.TestCase):
    def test_lang(self):
        self.assertEqual(na.lang({"LANG": "ru_RU.UTF-8"}), "ru")
        self.assertEqual(na.lang({"LANGUAGE": "ru:en", "LANG": "en_US.UTF-8"}), "ru")
        self.assertEqual(na.lang({"LANG": "de_DE.UTF-8"}), "en")
        self.assertEqual(na.lang({}), "en")

    def test_every_key_in_both_languages(self):
        self.assertEqual(set(na.TEXT["ru"]), set(na.TEXT["en"]))

    def test_unknown_instance_name_falls_back_to_id(self):
        self.assertEqual(na.name("office", "ru"), "office")
        self.assertNotEqual(na.name("work", "ru"), "work")


if __name__ == "__main__":
    unittest.main()

"""Тесты sb-notify-expired: python3 -I -m unittest discover -s config/conf.d/secret-broker/tests -v"""
import importlib.machinery
import importlib.util
import json
import os
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
MOD = os.path.join(HERE, "..")

_loader = importlib.machinery.SourceFileLoader("sb_notify_expired", os.path.join(MOD, "sb-notify-expired"))
_spec = importlib.util.spec_from_loader("sb_notify_expired", _loader)
ne = importlib.util.module_from_spec(_spec)
_loader.exec_module(ne)


def summary(**kw):
    s = {
        "id": "ab12",
        "who": {"name": "claude-code", "title": "Claude Code", "kind": "agent", "known": True, "via_ssh": False,
                "terminal": "ghostty"},
        "items": [{"item": "kube-prod", "title": "Кластер prod", "backend": "Самопроверка", "backend_icon": "sb-selftest", "fields": ["password", "totp"]}],
        "command": "kubectl logs web",
    }
    s.update(kw)
    return s


class Lang(unittest.TestCase):
    def test_lang_from_env(self):
        self.assertEqual(ne.lang({"LANG": "ru_RU.UTF-8"}), "ru")
        self.assertEqual(ne.lang({"LC_ALL": "en_US.UTF-8", "LANG": "ru_RU.UTF-8"}), "en")
        self.assertEqual(ne.lang({"LANG": "de_DE.UTF-8"}), "en")
        self.assertEqual(ne.lang({}), "en")

    def test_both_translations_have_same_keys(self):
        ru, en = ne.load("ru"), ne.load("en")

        def keys(d, p=""):
            out = set()
            for k, v in d.items():
                if k in ("items",):  # формы множественного числа у языков разные
                    out.add(p + k)
                elif isinstance(v, dict):
                    out |= keys(v, p + k + ".")
                else:
                    out.add(p + k)
            return out

        self.assertEqual(keys(ru), keys(en))


class Message(unittest.TestCase):
    def setUp(self):
        self.ru = ne.Tr(ne.load("ru"))
        self.en = ne.Tr(ne.load("en"))

    def test_agent(self):
        self.assertEqual(ne.message(summary(), self.ru), ("Нет ответа — запрос отклонён", "«Кластер prod» · Claude Code"))
        self.assertEqual(ne.message(summary(), self.en)[1], "“Кластер prod” · Claude Code")

    def test_ssh_known_and_unknown(self):
        known = summary(ssh_from="ren")
        known["who"]["via_ssh"] = True
        self.assertEqual(ne.who(known, self.ru), "Claude Code с ren")
        anon = summary(ssh_from="ren", who={"name": "unknown", "title": "", "kind": "remote", "known": False,
                                            "via_ssh": True, "terminal": ""})
        self.assertEqual(ne.who(anon, self.ru), "ren")
        nohost = summary(who=anon["who"])
        self.assertEqual(ne.who(nohost, self.ru), "Удалённый компьютер")

    def test_terminal_and_unknown(self):
        term = summary(who={"name": "unknown", "title": "", "kind": "unknown", "known": False, "via_ssh": False,
                            "terminal": "ghostty"})
        self.assertEqual(ne.who(term, self.ru), "Ghostty")
        none = summary(who={"name": "unknown", "title": "", "kind": "unknown", "known": False, "via_ssh": False,
                            "terminal": ""})
        self.assertEqual(ne.who(none, self.ru), "Неизвестная программа")

    def test_many_items_plural(self):
        many = summary(items=[{"item": f"i{n}", "title": f"I{n}", "fields": ["notes"]} for n in range(5)])
        self.assertEqual(ne.message(many, self.ru)[1], "5 записей · Claude Code")
        two = summary(items=many["items"][:2])
        self.assertEqual(ne.message(two, self.ru)[1], "2 записи · Claude Code")
        self.assertEqual(ne.message(two, self.en)[1], "2 items · Claude Code")


class Main(unittest.TestCase):
    def test_sends_category(self):
        calls = []
        rc = ne.main(["sb-notify-expired", json.dumps(summary())], {"LANG": "ru_RU.UTF-8"}, calls.append)
        self.assertEqual(rc, 0)
        self.assertEqual(calls[0][:4], ["dotfox-notify", "secrets.request-expired", "Нет ответа — запрос отклонён",
                                        "«Кластер prod» · Claude Code"])
        # кто сообщает — менеджер паролей записи из сводки, а не зашитое имя
        self.assertEqual(calls[0][calls[0].index("--app") + 1], "Самопроверка")
        self.assertEqual(calls[0][calls[0].index("--icon") + 1], "sb-selftest")

    def test_no_backend_in_summary(self):
        calls = []
        s = summary(items=[{"item": "x", "title": "X", "fields": ["password"]}])
        ne.main(["sb-notify-expired", json.dumps(s)], {"LANG": "ru_RU.UTF-8"}, calls.append)
        self.assertEqual(calls[0][calls[0].index("--app") + 1], "Менеджер паролей")
        self.assertEqual(calls[0][calls[0].index("--icon") + 1], "dialog-password")

    def test_bad_input(self):
        self.assertEqual(ne.main(["sb-notify-expired", "{oops"], {}, lambda c: None), 2)
        self.assertEqual(ne.main(["sb-notify-expired"], {}, lambda c: None), 2)


if __name__ == "__main__":
    unittest.main()

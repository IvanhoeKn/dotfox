"""Тесты состояния щита netguard (чистая логика): python3 -m unittest discover -s config/conf.d/netguard/tests -v"""
import importlib.machinery
import importlib.util
import os
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
_loader = importlib.machinery.SourceFileLoader("netguard", os.path.join(HERE, "..", "netguard"))
_spec = importlib.util.spec_from_loader("netguard", _loader)
ng = importlib.util.module_from_spec(_spec)
_loader.exec_module(ng)


def mihomo(default="VPN", exits=(("awg-home", True, 111),), vpn_now="awg-home"):
    return {"default": default, "vpn_now": vpn_now,
            "exits": [{"name": n, "alive": a, "delay": d} for n, a, d in exits]}


def inp(**kw):
    base = {"mihomo": mihomo(), "exits_configured": 1, "killswitch": True, "dns": {"ok": True, "server": "172.29.172.254"},
            "conflicts": [], "netbird": [], "portal": False}
    base.update(kw)
    return base


def nb(iid, state="up", daemon="Connected", **extra):
    d = {"id": f"netbird:{iid}", "state": state, "daemon": daemon, "ip": "", "session_expires_at": None,
         "expiring": None}
    d.update(extra)
    return d


class Status(unittest.TestCase):
    def test_normal(self):
        s = ng.compute_status(inp())
        self.assertEqual(s["state"], "normal")
        self.assertIsNone(s["reason"])
        self.assertIsNone(s["action"])
        self.assertEqual(s["killswitch"], "hard")
        self.assertEqual(s["tunnels"], [{"id": "vpn:awg-home", "kind": "vpn-exit", "state": "up", "latency_ms": 111,
                                         "selected": True}])

    def test_off_by_choice(self):
        s = ng.compute_status(inp(mihomo=mihomo(default="DIRECT")))
        self.assertEqual(s["state"], "off")

    def test_mihomo_down_wins(self):
        s = ng.compute_status(inp(mihomo=None, dns={"ok": False, "server": "x"}))
        self.assertEqual((s["state"], s["reason"]["code"]), ("attention", "mihomo_down"))
        self.assertIn("dns_unreachable", [r["code"] for r in s["reasons"]])

    def test_killswitch_off(self):
        s = ng.compute_status(inp(killswitch=False))
        self.assertEqual((s["state"], s["reason"]["code"], s["killswitch"]), ("attention", "killswitch_off", "off"))

    def test_no_live_exit(self):
        s = ng.compute_status(inp(mihomo=mihomo(exits=(("awg-home", False, 0),))))
        self.assertEqual((s["state"], s["reason"]["code"]), ("attention", "no_exit"))
        self.assertEqual(s["tunnels"][0]["state"], "down")

    def test_exit_not_loaded(self):
        # в менеджере паролей выход есть, а mihomo его не принял (группа пустая) — не тишина, а причина
        s = ng.compute_status(inp(mihomo=mihomo(exits=(), vpn_now=""), exits_configured=1))
        self.assertEqual(s["reason"]["code"], "exit_not_loaded")
        self.assertEqual(s["action"], "open_settings")

    def test_no_exits_configured(self):
        s = ng.compute_status(inp(mihomo=mihomo(default="DIRECT", exits=(), vpn_now=""), exits_configured=0))
        self.assertEqual((s["state"], s["reason"]["code"]), ("attention", "no_exits_configured"))

    def test_dns(self):
        s = ng.compute_status(inp(dns={"ok": False, "server": "172.29.172.254"}))
        self.assertEqual(s["reason"], {"code": "dns_unreachable", "args": {"server": "172.29.172.254"}})
        self.assertEqual(s["dns"], {"ok": False})

    def test_dns_unknown_is_not_attention(self):
        self.assertEqual(ng.compute_status(inp(dns={"ok": None, "server": ""}))["state"], "normal")

    def test_conflict(self):
        c = {"a": "uplink:wlo1", "b": "vpn:awg-home", "cidr": "10.0.0.1/32", "disabled": "vpn:awg-home", "move": None}
        s = ng.compute_status(inp(conflicts=[c]))
        self.assertEqual(s["reason"]["code"], "conflict")
        self.assertEqual(s["reason"]["args"], {"a": "uplink:wlo1", "b": "vpn:awg-home", "cidr": "10.0.0.1/32"})
        self.assertEqual(s["conflicts"], [c])

    def test_docker_move_is_not_attention(self):
        c = {"a": "netbird:wt0", "b": "docker", "cidr": "172.17.0.0/16", "disabled": None, "move": "docker"}
        self.assertEqual(ng.compute_status(inp(conflicts=[c]))["state"], "normal")

    def test_portal(self):
        s = ng.compute_status(inp(portal=True, mihomo=mihomo(exits=(("awg-home", False, 0),))))
        self.assertEqual((s["reason"]["code"], s["action"], s["portal"]), ("portal", "portal_login", True))


class PortalPolicy(unittest.TestCase):
    """Когда проверять «сеть просит вход?» — только когда VPN не достучаться, и не чаще раза в PROBE_EVERY."""

    def test_probe_when_vpn_unreachable(self):
        s = ng.compute_status(inp(mihomo=mihomo(exits=(("awg-home", False, 0),))))
        self.assertTrue(ng.should_probe(s, uplink="wlo1", portal=False, last_probe=0, now=1000))
        self.assertFalse(ng.should_probe(s, uplink="wlo1", portal=False, last_probe=990, now=1000))
        self.assertFalse(ng.should_probe(s, uplink=None, portal=False, last_probe=0, now=1000))

    def test_probe_when_dns_dead(self):
        s = ng.compute_status(inp(dns={"ok": False, "server": "x"}))
        self.assertTrue(ng.should_probe(s, uplink="wlo1", portal=False, last_probe=0, now=1000))

    def test_no_probe_when_fine_or_mihomo_down(self):
        self.assertFalse(ng.should_probe(ng.compute_status(inp()), uplink="wlo1", portal=False, last_probe=0, now=1e6))
        s = ng.compute_status(inp(mihomo=None))
        self.assertFalse(ng.should_probe(s, uplink="wlo1", portal=False, last_probe=0, now=1e6))

    def test_portal_rechecked_often(self):
        s = ng.compute_status(inp(portal=True))
        self.assertTrue(ng.should_probe(s, uplink="wlo1", portal=True, last_probe=1000 - ng.PORTAL_RECHECK, now=1000))

    def test_netbird_never_logged_in_is_not_red(self):
        # NeedsLogin (ещё не входил) — строка туннеля с кнопкой, а щит не красный
        s = ng.compute_status(inp(netbird=[nb("work", "login_required", "NeedsLogin")]))
        self.assertEqual(s["state"], "normal")
        self.assertEqual(s["tunnels"][-1], {"id": "netbird:work", "kind": "netbird", "state": "login_required",
                                            "session_expires_at": None, "reason": None})

    def test_netbird_session_expired_is_red(self):
        s = ng.compute_status(inp(netbird=[nb("home", "login_required", "SessionExpired")]))
        self.assertEqual(s["reason"], {"code": "netbird_login", "args": {"id": "netbird:home"}})
        self.assertEqual(s["action"], "netbird_login")

    def test_unknown(self):
        self.assertEqual(ng.unknown_status("boom")["state"], "unknown")


class Notify(unittest.TestCase):
    RED = ng.compute_status(inp(killswitch=False))
    OK = ng.compute_status(inp())

    def test_once_after_hold(self):
        # красный держится HOLD секунд — одно уведомление (мигание на секунду — не повод)
        self.assertIsNone(ng.notify_decision(None, self.RED, red_since=100, now=105))
        self.assertEqual(ng.notify_decision(None, self.RED, red_since=100, now=100 + ng.HOLD), "killswitch_off")
        self.assertIsNone(ng.notify_decision("killswitch_off", self.RED, red_since=100, now=500))

    def test_green_is_quiet(self):
        self.assertIsNone(ng.notify_decision(None, self.OK, red_since=None, now=1))

    def test_portal_immediately_even_after_other_red(self):
        # нет связи с VPN → через секунды нашлась страница входа: её уведомление с кнопкой — сразу
        p = ng.compute_status(inp(portal=True, mihomo=mihomo(exits=(("awg-home", False, 0),))))
        self.assertEqual(ng.notify_decision(None, p, red_since=100, now=101), "portal")
        self.assertEqual(ng.notify_decision("no_exit", p, red_since=100, now=140), "portal")
        self.assertIsNone(ng.notify_decision("portal", p, red_since=100, now=150))

    def test_netbird_only_is_netbird_agents_job(self):
        red = ng.compute_status(inp(netbird=[nb("home", "login_required", "SessionExpired")]))
        self.assertIsNone(ng.notify_decision(None, red, red_since=0, now=1000))

    def test_unknown_is_quiet(self):
        self.assertIsNone(ng.notify_decision(None, ng.unknown_status("x"), red_since=0, now=1000))

    def test_texts_both_languages(self):
        self.assertEqual(set(ng.TEXT["ru"]), set(ng.TEXT["en"]))
        for code in ng.REASON_ORDER:
            if code != "netbird_login":
                self.assertIn(f"{code}.title", ng.TEXT["ru"], code)
        c = {"code": "conflict", "args": {"a": "uplink:wlo1", "b": "vpn:awg-home", "cidr": "10.0.0.1/32"}}
        title, body = ng.reason_text(c, "ru")
        self.assertIn("vpn:awg-home", body)


if __name__ == "__main__":
    unittest.main()

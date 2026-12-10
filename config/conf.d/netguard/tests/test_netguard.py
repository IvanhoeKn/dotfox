"""Тесты реестра сетей netguard (чистая логика, без root и без сети).

    python3 -m unittest discover -s config/conf.d/netguard/tests -v
"""
import importlib.machinery
import importlib.util
import ipaddress
import json
import os
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
FIX = os.path.join(HERE, "fixtures")
_loader = importlib.machinery.SourceFileLoader("netguard", os.path.join(HERE, "..", "netguard"))
_spec = importlib.util.spec_from_loader("netguard", _loader)
ng = importlib.util.module_from_spec(_spec)
_loader.exec_module(ng)

N = ipaddress.ip_network
DOCKER = N("172.17.0.0/16")


def load(name):
    with open(os.path.join(FIX, name), encoding="utf-8") as f:
        return json.load(f)


def addr(ifname, *cidrs):
    """Запись `ip -j addr` для интерфейса с глобальными адресами (cidr = адрес/префикс)."""
    info = []
    for c in cidrs:
        ip = ipaddress.ip_interface(c)
        info.append({"family": "inet" if ip.version == 4 else "inet6", "local": str(ip.ip),
                     "prefixlen": ip.network.prefixlen, "scope": "global"})
    return {"ifname": ifname, "addr_info": info}


def default(dev):
    return {"dst": "default", "gateway": "192.0.2.1", "dev": dev, "protocol": "dhcp", "flags": []}


def route(dst, dev, table=None):
    r = {"dst": dst, "dev": dev, "protocol": "static", "flags": []}
    if table:
        r["table"] = table
    return r


def by_id(elements):
    return {e.id: e for e in elements}


class CollectLive(unittest.TestCase):
    def test_uplink_from_default_route(self):
        # настоящий снимок segfault: донгл 192.168.0.111/24 и wlo1 192.168.0.207/24, у обоих default
        els = ng.collect_live(load("home-routes.json"), load("home-addrs.json"), DOCKER)
        ids = by_id(els)
        self.assertEqual(ids["uplink:wlo1"].nets, [N("192.168.0.0/24")])
        self.assertEqual(ids["uplink:wlx202351b41f82"].nets, [N("192.168.0.0/24")])
        self.assertEqual(ids["uplink:wlo1"].rank, 1)
        self.assertEqual(ids["docker"].nets, [DOCKER])
        self.assertIsNone(ids["docker"].rank)
        self.assertEqual(ng.find_conflicts(els), [])     # две карты в одной сети — не конфликт
        sets = ng.render_sets(els, [])
        self.assertEqual(sets.lan4, ["172.17.0.0/16", "192.168.0.0/24"])
        self.assertEqual(sets.tun_exclude, ["172.17.0.0/16", "192.168.0.0/24"])

    def test_uplink_changes_network(self):
        els = ng.collect_live([default("wlo1"), route("10.0.0.0/24", "wlo1")],
                              [addr("wlo1", "10.0.0.23/24")], DOCKER)
        sets = ng.render_sets(els, ng.find_conflicts(els))
        self.assertIn("10.0.0.0/24", sets.lan4)
        self.assertNotIn("192.168.0.0/24", sets.lan4)

    def test_own_and_tun_devices_ignored(self):
        routes = [default("Meta"), route("0.0.0.0/2", "Meta", "2022"), route("172.17.0.0/24", "docker0"),
                  route("172.18.0.0/24", "br-1a2b"), route("172.18.0.5/32", "veth9"), default("wlo1")]
        addrs = [addr("Meta", "198.18.0.1/30"), addr("docker0", "172.17.0.1/24"), addr("wlo1", "10.0.0.23/24"),
                 addr("lo", "127.0.0.1/8")]
        ids = set(by_id(ng.collect_live(routes, addrs, None)))
        self.assertEqual(ids, {"uplink:wlo1"})

    def test_netbird_routes_excluded_from_tun(self):
        els = ng.collect_live([default("wlo1"), route("10.20.0.0/16", "wt0", "7120"), route("0.0.0.0/0", "wt0", "7120")],
                              [addr("wlo1", "192.168.0.207/24"), addr("wt0", "100.92.1.5/16")], DOCKER)
        nb = by_id(els)["netbird:wt0"]
        self.assertEqual(nb.rank, 2)
        self.assertEqual(sorted(map(str, nb.nets)), ["10.20.0.0/16", "100.92.0.0/16"])   # exit node (0/0) — не подсеть
        sets = ng.render_sets(els, [])
        self.assertTrue({"100.92.0.0/16", "10.20.0.0/16"} <= set(sets.tun_exclude))
        self.assertNotIn("10.20.0.0/16", sets.lan4)
        self.assertNotIn("100.92.0.0/16", sets.lan4)

    def test_empty_state(self):
        els = ng.collect_live([], [], None)
        self.assertEqual(els, [])
        self.assertEqual(ng.render_sets(els, []), ng.Sets([], [], []))


class Conflicts(unittest.TestCase):
    def test_conflict_uplink_vs_netbird_route(self):
        # сеть кафе 10.20.0.0/24 попала внутрь рабочего маршрута 10.20.0.0/16
        els = ng.collect_live([default("wlo1"), route("10.20.0.0/16", "wt0", "7120")],
                              [addr("wlo1", "10.20.0.23/24"), addr("wt0", "100.92.1.5/16")], DOCKER)
        cs = ng.find_conflicts(els)
        self.assertEqual(cs, [ng.Conflict(a="uplink:wlo1", b="netbird:wt0", cidr="10.20.0.0/16",
                                          disabled="netbird:wt0", move=None)])
        sets = ng.render_sets(els, cs)
        self.assertNotIn("10.20.0.0/16", sets.tun_exclude)     # выключен только конфликтующий маршрут
        self.assertIn("100.92.0.0/16", sets.tun_exclude)       # остальная сеть NetBird живёт
        self.assertIn("10.20.0.0/24", sets.lan4)

    def test_docker_moves_never_disabled(self):
        els = ng.collect_live([default("wlo1"), route("172.17.5.0/24", "wt0")],
                              [addr("wlo1", "192.168.0.207/24"), addr("wt0", "100.92.1.5/16")], DOCKER)
        cs = ng.find_conflicts(els)
        self.assertEqual(cs, [ng.Conflict(a="netbird:wt0", b="docker", cidr="172.17.0.0/16",
                                          disabled=None, move="docker")])

    def test_vpn_exit_internal_address_not_conflict(self):
        # у выходов в реестре только адрес сервера /32; внутренние 10.8.1.0/24 туда не попадают
        exits = [ng.Element("vpn:awg-a", "vpn-exit", 4, [N("203.0.113.10/32")]),
                 ng.Element("vpn:awg-b", "vpn-exit", 4, [N("198.51.100.7/32")])]
        els = ng.collect_live([default("wlo1")], [addr("wlo1", "10.8.1.40/24")], DOCKER) + exits
        self.assertEqual(ng.find_conflicts(els), [])

    def test_vpn_exit_server_inside_netbird_route(self):
        exits = [ng.Element("vpn:awg-a", "vpn-exit", 4, [N("10.20.0.5/32")])]
        els = ng.collect_live([default("wlo1"), route("10.20.0.0/16", "wt0")],
                              [addr("wlo1", "192.168.0.207/24"), addr("wt0", "100.92.1.5/16")], None) + exits
        self.assertEqual(ng.find_conflicts(els), [ng.Conflict(a="netbird:wt0", b="vpn:awg-a", cidr="10.20.0.5/32",
                                                              disabled="vpn:awg-a", move=None)])

    def test_tie_is_deterministic(self):
        a = ng.Element("netbird:wt1", "netbird", 2, [N("10.30.0.0/16")])
        b = ng.Element("netbird:wt0", "netbird", 2, [N("10.30.0.0/24")])
        self.assertEqual(ng.find_conflicts([a, b]), ng.find_conflicts([b, a]))
        self.assertEqual(ng.find_conflicts([a, b])[0].disabled, "netbird:wt1")


class Secrets(unittest.TestCase):
    def test_exits_and_dns_from_secret_files(self):
        provider = {"proxies": [{"name": "awg-home", "server": "203.0.113.10", "port": 41234, "ip": "10.8.1.5"},
                                {"name": "awg-named", "server": "vpn.example.org", "port": 1}]}
        els = ng.secret_elements(provider, {"address": "172.29.172.254", "via": "awg-home"})
        ids = by_id(els)
        self.assertEqual(ids["vpn:awg-home"].nets, [N("203.0.113.10/32")])   # только сервер, не 10.8.1.5
        self.assertEqual(ids["vpn:awg-home"].rank, 4)
        self.assertNotIn("vpn:awg-named", ids)                               # имя, а не IP — адреса не знаем
        self.assertEqual(ids["dns"].nets, [N("172.29.172.254/32")])
        self.assertEqual(ng.secret_elements(None, None), [])
        self.assertEqual(ng.secret_elements({"proxies": []}, {"address": "https://dns.example/dns-query"}), [])

    def test_dns_inside_docker_pool_moves_docker(self):
        els = ng.collect_live([default("wlo1")], [addr("wlo1", "192.168.0.207/24")], N("172.29.0.0/16")) + \
              ng.secret_elements(None, {"address": "172.29.172.254", "via": "awg-home"})
        self.assertEqual(ng.find_conflicts(els), [ng.Conflict(a="dns", b="docker", cidr="172.29.0.0/16",
                                                              disabled=None, move="docker")])

    def test_dns_and_exit_not_conflict(self):
        els = ng.secret_elements({"proxies": [{"name": "a", "server": "172.29.172.254"}]},
                                 {"address": "172.29.172.254", "via": "a"})
        self.assertEqual(ng.find_conflicts(els), [])


class NetbirdHome(unittest.TestCase):
    """Домашний NetBird (netstack) — без интерфейса: сеть берём из его статуса."""

    def test_element_from_status(self):
        e = ng.netbird_home_element({"daemonStatus": "Connected", "netbirdIp": "100.98.41.57/16",
                                     "networks": ["192.168.50.0/24"]})
        self.assertEqual((e.id, e.kind, e.rank), ("netbird:home", "netbird-home", 3))
        self.assertEqual(e.nets, [N("100.98.0.0/16"), N("192.168.50.0/24")])

    def test_not_connected_no_element(self):
        self.assertIsNone(ng.netbird_home_element({"daemonStatus": "NeedsLogin", "netbirdIp": ""}))
        self.assertIsNone(ng.netbird_home_element(None))

    def test_routes_to_providers_not_exclusions(self):
        # дом идёт ЧЕРЕЗ mihomo (SOCKS 1081): не исключение TUN и не «локалка» kill switch, а свой список правил;
        # рабочий — его сети исключены из TUN и они же — список правил на всякий случай (work-wt0)
        home = ng.netbird_home_element({"daemonStatus": "Connected", "netbirdIp": "100.98.41.57/16"})
        work = ng.Element("netbird:wt0", "netbird", 2, [N("100.92.0.0/16")])
        sets = ng.render_sets([home, work], [])
        self.assertEqual(sets.home, ["100.98.0.0/16"])
        self.assertEqual(sets.work, ["100.92.0.0/16"])
        self.assertNotIn("100.98.0.0/16", sets.tun_exclude + sets.lan4)

    def test_home_overlapping_work_is_disabled(self):
        home = ng.netbird_home_element({"daemonStatus": "Connected", "netbirdIp": "100.92.5.5/16"})
        work = ng.Element("netbird:wt0", "netbird", 2, [N("100.92.0.0/16")])
        cs = ng.find_conflicts([home, work])
        self.assertEqual([(c.a, c.b, c.disabled) for c in cs], [("netbird:wt0", "netbird:home", "netbird:home")])
        self.assertEqual(ng.render_sets([home, work], cs).home, [])


class NetbirdHosts(unittest.TestCase):
    def test_hosts_from_status(self):
        st = {"management": {"url": "https://nb.example.org:443"}, "signal": {"url": "https://signal.example.org:443"},
              "relays": {"details": [{"uri": "stun:stun.example.org:3478"},
                                     {"uri": "turn:turn.example.org:3478?transport=udp"},
                                     {"uri": "rels://relay.example.net:443"},
                                     {"uri": "stun:192.0.2.10:3478"}]}}
        self.assertEqual(ng.netbird_hosts(st), ["nb.example.org", "relay.example.net", "signal.example.org",
                                                "stun.example.org", "turn.example.org"])

    def test_empty(self):
        self.assertEqual(ng.netbird_hosts(None), [])
        self.assertEqual(ng.netbird_hosts({"management": {"url": ""}}), [])


class Render(unittest.TestCase):
    def test_render_nft_empty(self):
        self.assertEqual(ng.render_nft(ng.Sets([], [], [])).strip().splitlines(),
                         ["flush set inet netguard lan4", "flush set inet netguard lan6"])

    def test_render_nft_overlap_merged(self):
        els = [ng.Element("uplink:a", "uplink", 1, [N("192.168.0.0/24")]),
               ng.Element("uplink:b", "uplink", 1, [N("192.168.0.0/24")]),
               ng.Element("uplink:c", "uplink", 1, [N("192.168.0.128/25"), N("fd00:1::/64")])]
        sets = ng.render_sets(els, [])
        self.assertEqual(sets.lan4, ["192.168.0.0/24"])
        self.assertEqual(sets.lan6, ["fd00:1::/64"])
        nft = ng.render_nft(sets)
        self.assertIn("add element inet netguard lan4 { 192.168.0.0/24 }", nft)
        self.assertIn("add element inet netguard lan6 { fd00:1::/64 }", nft)

    def test_state_json_roundtrip(self):
        els = ng.collect_live(load("home-routes.json"), load("home-addrs.json"), DOCKER)
        cs = ng.find_conflicts(els)
        doc = json.loads(ng.render_state(els, cs, ng.render_sets(els, cs)))
        self.assertEqual({e["id"] for e in doc["elements"]}, {"uplink:wlo1", "uplink:wlx202351b41f82", "docker"})
        self.assertEqual(doc["conflicts"], [])
        self.assertEqual(doc["sets"]["lan4"], ["172.17.0.0/16", "192.168.0.0/24"])
        self.assertIn("updated", doc)


if __name__ == "__main__":
    unittest.main()

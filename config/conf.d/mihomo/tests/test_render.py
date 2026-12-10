"""Тесты mihomo-render (без сети и root): python3 -m unittest discover -s config/conf.d/mihomo/tests -v
Ключи в примерах — выдуманные (не настоящие)."""
import importlib.machinery
import importlib.util
import json
import os
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
_loader = importlib.machinery.SourceFileLoader("mihomo_render", os.path.join(HERE, "..", "mihomo-render"))
_spec = importlib.util.spec_from_loader("mihomo_render", _loader)
mr = importlib.util.module_from_spec(_spec)
_loader.exec_module(mr)

AWG = """[Interface]
Address = 10.8.1.5/32
DNS = 172.29.172.254, 1.0.0.1
PrivateKey = cHJpdmF0ZS1rZXktZXhhbXBsZS1ub3QtcmVhbC0wMDA=
Jc = 4
Jmin = 10
Jmax = 50
S1 = 102
S2 = 37
H1 = 1234567
H2 = 7654321
H3 = 1111111
H4 = 2222222

[Peer]
PublicKey = cHVibGljLWtleS1leGFtcGxlLW5vdC1yZWFsLTAwMDA=
PresharedKey = cHNrLWV4YW1wbGUtbm90LXJlYWwtMDAwMDAwMDAwMDA=
AllowedIPs = 0.0.0.0/0, ::/0
Endpoint = 203.0.113.10:41234
PersistentKeepalive = 25
"""

BASE = """dns:
  nameserver: [https://1.1.1.1/dns-query, https://8.8.8.8/dns-query]   # @render:dns — DNS из Битвардена (vpn-dns)
proxy-groups:
  - name: VPN-only
    proxies: [REJECT, VPN]   # @render:vpn-only
  - name: Default
    proxies: [DIRECT, VPN]   # @render:default
"""


class ParseAwg(unittest.TestCase):
    def test_amnezia_conf(self):
        p = mr.parse_awg("awg-home", AWG)
        self.assertEqual(p["name"], "awg-home")
        self.assertEqual(p["type"], "wireguard")
        self.assertEqual((p["server"], p["port"]), ("203.0.113.10", 41234))
        self.assertEqual(p["ip"], "10.8.1.5")
        self.assertNotIn("ipv6", p)
        self.assertEqual(p["private-key"], "cHJpdmF0ZS1rZXktZXhhbXBsZS1ub3QtcmVhbC0wMDA=")
        self.assertEqual(p["public-key"], "cHVibGljLWtleS1leGFtcGxlLW5vdC1yZWFsLTAwMDA=")
        self.assertEqual(p["pre-shared-key"], "cHNrLWV4YW1wbGUtbm90LXJlYWwtMDAwMDAwMDAwMDA=")
        self.assertEqual(p["allowed-ips"], ["0.0.0.0/0"])
        self.assertEqual(p["persistent-keepalive"], 25)
        self.assertTrue(p["udp"])
        self.assertEqual(p["amnezia-wg-option"], {"jc": 4, "jmin": 10, "jmax": 50, "s1": 102, "s2": 37,
                                                  "h1": 1234567, "h2": 7654321, "h3": 1111111, "h4": 2222222})
        self.assertNotIn("dns", p)          # DNS задаётся отдельно (vpn-dns), строку DNS конфига не берём

    def test_v2_ranges_and_ipv6_endpoint(self):
        text = AWG.replace("H1 = 1234567", "H1 = 100-200").replace("203.0.113.10:41234", "[2001:db8::7]:51820") \
                  .replace("Address = 10.8.1.5/32", "Address = 10.8.1.5/32, fd00:8::5/128") + "I1 = <b 0xf6ab><r 10>\n"
        p = mr.parse_awg("awg-v6", text)
        self.assertEqual((p["server"], p["port"]), ("2001:db8::7", 51820))
        self.assertEqual(p["ipv6"], "fd00:8::5")
        self.assertEqual(p["amnezia-wg-option"]["h1"], "100-200")

    def test_keepalive_range_takes_lower_bound(self):
        # AmneziaWG 2.x пишет PersistentKeepalive диапазоном; mihomo ждёт целое (v1.19.34 падал на «25-35»)
        p = mr.parse_awg("awg-home", AWG.replace("PersistentKeepalive = 25", "PersistentKeepalive = 25-35"))
        self.assertEqual(p["persistent-keepalive"], 25)

    def test_dns_via_must_be_an_exit(self):
        exits = [mr.parse_awg("awg-home", AWG)]
        self.assertIsNone(mr.check_dns({"address": "172.29.172.254", "via": "awg-home"}, exits))
        err = mr.check_dns({"address": "172.29.172.254", "via": "amnezia-dns"}, exits)
        self.assertIn("amnezia-dns", err)
        self.assertIn("awg-home", err)
        self.assertIsNone(mr.check_dns({"address": "https://dns.example/dns-query", "via": ""}, exits))

    def test_plain_wireguard_has_no_amnezia_block(self):
        text = "\n".join(l for l in AWG.splitlines() if not l.split("=")[0].strip() in
                         {"Jc", "Jmin", "Jmax", "S1", "S2", "H1", "H2", "H3", "H4"})
        self.assertNotIn("amnezia-wg-option", mr.parse_awg("wg", text))

    def test_broken_conf_error_has_name_not_values(self):
        with self.assertRaises(ValueError) as cm:
            mr.parse_awg("awg-home", AWG.replace("Endpoint = 203.0.113.10:41234\n", ""))
        self.assertIn("awg-home", str(cm.exception))
        self.assertIn("Endpoint", str(cm.exception))
        self.assertNotIn("cHJp", str(cm.exception))

    def test_exit_name_from_env(self):
        self.assertEqual(mr.exits_from_env({"MIHOMO_EXIT_AWG_HOME": AWG, "PATH": "/bin"})[0]["name"], "awg-home")


class Notes(unittest.TestCase):
    def test_key_value_lines(self):
        self.assertEqual(mr.parse_kv("address: 172.29.172.254\nvia: awg-home\n"),
                         {"address": "172.29.172.254", "via": "awg-home"})

    def test_tolerant_format(self):
        self.assertEqual(mr.parse_kv("  Address = 172.29.172.254  \n\n VIA:awg-home"),
                         {"address": "172.29.172.254", "via": "awg-home"})
        self.assertEqual(mr.parse_kv("management_url: https://nb.example.org:443")["management_url"],
                         "https://nb.example.org:443")       # двоеточие в значении остаётся

    def test_dns_from_env_notes(self):
        self.assertEqual(mr.dns_from_env({"MIHOMO_DNS": "address: 172.29.172.254\nvia: awg-home"}),
                         {"address": "172.29.172.254", "via": "awg-home"})
        self.assertIsNone(mr.dns_from_env({"PATH": "/bin"}))
        with self.assertRaises(ValueError):
            mr.dns_from_env({"MIHOMO_DNS": "via: awg-home"})   # без address — ошибка, а не тихий публичный DNS


class Assemble(unittest.TestCase):
    def test_no_secrets_keeps_base(self):
        self.assertEqual(mr.assemble(BASE, None, False), BASE)

    def test_dns_via_exit(self):
        out = mr.assemble(BASE, {"address": "172.29.172.254", "via": "awg-home"}, False)
        self.assertIn('  nameserver: ["172.29.172.254#awg-home"]   # @render:dns', out)
        self.assertNotIn("1.1.1.1", out)

    def test_dns_without_via(self):
        out = mr.assemble(BASE, {"address": "https://dns.example/dns-query", "via": ""}, False)
        self.assertIn('nameserver: ["https://dns.example/dns-query"]', out)

    def test_always_on_when_exits_exist(self):
        out = mr.assemble(BASE, None, True)
        self.assertIn("    proxies: [VPN, DIRECT]   # @render:default", out)
        self.assertIn("    proxies: [VPN, REJECT]   # @render:vpn-only", out)

    def test_provider_text_is_valid_json(self):
        doc = json.loads(mr.render_provider([mr.parse_awg("awg-home", AWG)]))
        self.assertEqual([p["name"] for p in doc["proxies"]], ["awg-home"])


if __name__ == "__main__":
    unittest.main()

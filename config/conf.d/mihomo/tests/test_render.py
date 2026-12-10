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
  nameserver: [https://1.1.1.1/dns-query, https://8.8.8.8/dns-query]   # @render:dns — DNS из менеджера паролей (vpn-dns)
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

    def test_amneziawg_v3(self):
        v3 = AWG + "HeaderProtectionKey = aGVhZGVyLXByb3RlY3Rpb24ta2V5LWV4YW1wbGUtMDA=\nContentPaddingAddition = 10-100\n" \
                   "RekeyAfterTime = 100-120\nMaxHandshakeAttempts = 15-20\nRandomTrailers = true\nDisableCookies = 0\n" \
                   "S3 = 20\nS4 = 8\nI1 = <b 0xf6ab><r 10>\n"
        v3 = v3.replace("[Peer]", "[Peer]\nAdvancedSecurity = on")
        o = mr.parse_awg("awg-home", v3)["amnezia-wg-option"]
        self.assertEqual(o["version"], 3)
        self.assertEqual(o["header-protection-key"], "aGVhZGVyLXByb3RlY3Rpb24ta2V5LWV4YW1wbGUtMDA=")
        self.assertEqual((o["content-padding-addition"], o["rekey-after-time"], o["max-handshake-attempts"]),
                         ("10-100", "100-120", "15-20"))
        self.assertIs(o["random-trailers"], True)
        self.assertIs(o["disable-cookies"], False)
        self.assertEqual((o["s3"], o["s4"], o["i1"]), (20, 8, "<b 0xf6ab><r 10>"))

    def test_v1_conf_has_no_version_3(self):
        self.assertNotIn("version", mr.parse_awg("awg-home", AWG)["amnezia-wg-option"])

    def test_unknown_conf_keys_reported_by_name(self):
        p = mr.parse_awg("awg-home", AWG.replace("[Peer]", "FutureKnob = 7\n[Peer]"))
        self.assertEqual(mr.unknown_keys(AWG.replace("[Peer]", "FutureKnob = 7\n[Peer]")), ["FutureKnob"])
        self.assertNotIn("futureknob", str(p))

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

    def test_unknown_key_is_error(self):
        # Сёма: «утилита не должна принимать ошибочные» — опечатка в ключе = понятная ошибка, а не догадка
        with self.assertRaises(ValueError) as cm:
            mr.parse_kv("adress: 172.29.172.254", allowed={"address", "via"})
        self.assertIn("adress", str(cm.exception))
        with self.assertRaises(ValueError):
            mr.parse_kv("172.29.172.254", allowed={"address", "via"})     # строка без ключа
        self.assertEqual(mr.parse_kv("management_url: https://nb.example.org:443", allowed={"management_url"}),
                         {"management_url": "https://nb.example.org:443"})   # двоеточие в значении остаётся

    def test_dns_from_env_notes(self):
        self.assertEqual(mr.dns_from_env({"MIHOMO_DNS": "address: 172.29.172.254\nvia: awg-home"}),
                         {"address": "172.29.172.254", "via": "awg-home"})
        self.assertIsNone(mr.dns_from_env({"PATH": "/bin"}))
        self.assertEqual(mr.dns_from_env({"MIHOMO_DNS": "address: 172.29.172.254"}),
                         {"address": "172.29.172.254", "via": ""})
        with self.assertRaises(ValueError):
            mr.dns_from_env({"MIHOMO_DNS": "via: awg-home"})   # без address — ошибка, а не тихий публичный DNS


class Assemble(unittest.TestCase):
    def test_no_secrets_keeps_base(self):
        self.assertEqual(mr.assemble(BASE, None, False), BASE)

    def test_exclude_uid(self):
        base = "tun:\n  exclude-uid: []   # @render:exclude-uid\n"
        self.assertEqual(mr.assemble(base, None, False, [997]),
                         "tun:\n  exclude-uid: [997]   # @render:exclude-uid\n")
        self.assertEqual(mr.assemble(base, None, False, []), base)

    def test_dns_via_exit(self):
        out = mr.assemble(BASE, {"address": "172.29.172.254", "via": "awg-home"}, False)
        self.assertIn('  nameserver: ["172.29.172.254#awg-home"]   # @render:dns', out)
        self.assertNotIn("1.1.1.1", out)

    def test_dns_without_via_goes_through_vpn_group(self):
        # via не указан → через любой живой выход VPN (группа VPN), никогда не мимо туннеля
        out = mr.assemble(BASE, {"address": "172.29.172.254", "via": ""}, True)
        self.assertIn('nameserver: ["172.29.172.254#VPN"]', out)

    def test_always_on_when_exits_exist(self):
        out = mr.assemble(BASE, None, True)
        self.assertIn("    proxies: [VPN, DIRECT]   # @render:default", out)
        self.assertIn("    proxies: [VPN, REJECT]   # @render:vpn-only", out)

    def test_provider_text_is_valid_json(self):
        doc = json.loads(mr.render_provider([mr.parse_awg("awg-home", AWG)]))
        self.assertEqual([p["name"] for p in doc["proxies"]], ["awg-home"])


if __name__ == "__main__":
    unittest.main()

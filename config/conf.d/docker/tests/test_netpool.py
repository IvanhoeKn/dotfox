"""Тесты netpool (чистые функции): python3 -m unittest discover -s config/conf.d/docker/tests -v"""
import importlib.machinery
import importlib.util
import ipaddress
import json
import os
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
_loader = importlib.machinery.SourceFileLoader("netpool", os.path.join(HERE, "..", "netpool"))
_spec = importlib.util.spec_from_loader("netpool", _loader)
np = importlib.util.module_from_spec(_spec)
_loader.exec_module(np)

N = ipaddress.ip_network

STATE = {
    "elements": [
        {"id": "uplink:wlo1", "kind": "uplink", "rank": 1, "nets": ["192.168.0.0/24", "fd00:1::/64"]},
        {"id": "netbird:wt0", "kind": "netbird", "rank": 2, "nets": ["100.92.0.0/16", "172.20.0.0/16"]},
        {"id": "docker", "kind": "docker", "rank": None, "nets": ["172.17.0.0/16"]},
    ],
    "conflicts": [], "sets": {}, "updated": "2026-12-10T21:00:00+03:00",
}

MIHOMO_TUN = """
dns:
  listen: 127.0.0.1:1053
tun:
  enable: true
  device: Meta
  auto-route: true
"""


class Netpool(unittest.TestCase):
    def test_reserved_from_state_json(self):
        busy = np.reserved_from_state(STATE)
        self.assertEqual(sorted(str(n) for n, _ in busy), ["100.92.0.0/16", "172.20.0.0/16", "192.168.0.0/24"])
        self.assertIn("netbird:wt0", dict((str(n), s) for n, s in busy)["172.20.0.0/16"])
        # пул выбирается мимо занятых: 172.17 свободен (сам Docker не считается), 172.20 занят NetBird
        self.assertEqual(np.pick(busy, current=N("172.20.0.0/16")), N("172.17.0.0/16"))

    def test_render_with_dns(self):
        dns = np.mihomo_dns(MIHOMO_TUN)
        self.assertEqual(dns, "198.18.0.2")
        doc = json.loads(np.render(N("172.17.0.0/16"), dns))
        self.assertEqual(doc, {"default-address-pools": [{"base": "172.17.0.0/16", "size": 24}], "dns": ["198.18.0.2"]})

    def test_tun_address_from_config(self):
        self.assertEqual(np.mihomo_dns(MIHOMO_TUN + "  inet4-address: 198.19.0.1/30\n"), "198.19.0.2")

    def test_no_mihomo_no_dns(self):
        self.assertIsNone(np.mihomo_dns(None))
        self.assertIsNone(np.mihomo_dns(MIHOMO_TUN.replace("enable: true", "enable: false")))
        doc = json.loads(np.render(N("172.17.0.0/16"), None))
        self.assertNotIn("dns", doc)


if __name__ == "__main__":
    unittest.main()

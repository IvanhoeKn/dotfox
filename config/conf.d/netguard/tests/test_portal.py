"""Тесты netguard-portal (чистая логика): python3 -m unittest discover -s config/conf.d/netguard/tests -v"""
import importlib.machinery
import importlib.util
import os
import socket
import struct
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
_loader = importlib.machinery.SourceFileLoader("netguard_portal", os.path.join(HERE, "..", "netguard-portal"))
_spec = importlib.util.spec_from_loader("netguard_portal", _loader)
np = importlib.util.module_from_spec(_spec)
_loader.exec_module(np)


def answer(qid, query, ips, rcode=0, cname=False):
    """Ответ DNS на query: (CNAME) + A-записи со сжатием имени."""
    hdr = struct.pack(">HHHHHH", qid, 0x8180 | rcode, 1, len(ips) + (1 if cname else 0), 0, 0)
    body = query[12:]
    recs = b""
    if cname:
        target = b"\x05cdn01\xc0\x0c"
        recs += b"\xc0\x0c" + struct.pack(">HHIH", 5, 1, 60, len(target)) + target
    for ip in ips:
        recs += b"\xc0\x0c" + struct.pack(">HHIH", 1, 1, 60, 4) + socket.inet_aton(ip)
    return hdr + body + recs


class Dns(unittest.TestCase):
    def test_roundtrip(self):
        q = np.dns_query("detectportal.firefox.com", 4242)
        self.assertEqual(struct.unpack(">H", q[:2])[0], 4242)
        self.assertIn(b"\x0cdetectportal\x07firefox\x03com\x00", q)
        self.assertEqual(np.dns_answers(answer(4242, q, ["10.0.0.1", "10.0.0.2"]), 4242), ["10.0.0.1", "10.0.0.2"])

    def test_cname_skipped(self):
        q = np.dns_query("a.example", 7)
        self.assertEqual(np.dns_answers(answer(7, q, ["192.0.2.7"], cname=True), 7), ["192.0.2.7"])

    def test_nxdomain_and_foreign_id(self):
        q = np.dns_query("a.example", 7)
        self.assertEqual(np.dns_answers(answer(7, q, [], rcode=3), 7), [])
        with self.assertRaises(ValueError):
            np.dns_answers(answer(8, q, ["192.0.2.7"]), 7)


class Classify(unittest.TestCase):
    def test_ok(self):
        self.assertEqual(np.classify(200, {}, "success\n"), ("ok", None))

    def test_redirect(self):
        self.assertEqual(np.classify(302, {"location": "http://10.0.0.1/login?x=1"}, ""),
                         ("portal", "http://10.0.0.1/login?x=1"))
        self.assertEqual(np.classify(302, {"location": "/login"}, ""),
                         ("portal", "http://detectportal.firefox.com/login"))

    def test_intercepted_page(self):
        self.assertEqual(np.classify(200, {}, "<html>Wi-Fi login</html>"), ("portal", np.PROBE_URL))


class Rewrite(unittest.TestCase):
    def test_absolute_uri(self):
        head = ("GET http://10.0.0.1:8080/login?x=1 HTTP/1.1\r\nHost: 10.0.0.1:8080\r\n"
                "Proxy-Connection: keep-alive\r\nConnection: keep-alive\r\nAccept: */*")
        host, port, new = np.rewrite_request(head)
        self.assertEqual((host, port), ("10.0.0.1", 8080))
        self.assertTrue(new.startswith("GET /login?x=1 HTTP/1.1\r\n"))
        self.assertNotIn("Proxy-Connection", new)
        self.assertIn("Connection: close\r\n\r\n", new)
        self.assertIn("Accept: */*", new)

    def test_relative_uri_rejected(self):
        with self.assertRaises(ValueError):
            np.rewrite_request("GET /x HTTP/1.1\r\nHost: a")


if __name__ == "__main__":
    unittest.main()

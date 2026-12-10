#!/bin/sh
# Эмуляция Wi-Fi со страницей входа («кафе») для netguard-portal — на segfault, от root, реальную сеть не трогает.
#   sudo sh config/conf.d/netguard/tests/portal-emulation.sh [каталог-с-файлами-netguard]
# Два namespace: ngcafe — «кафе» (DNS отвечает адресом портала на любое имя, HTTP переадресует на /login, после
# POST /login пускает: detectportal.firefox.com/success.txt → «success»); ngcli — «ноутбук» с нашим kill switch
# (killswitch.nft из репо) и netguard-portal от пользователя netguard-portal. Проверяет по шагам:
#   1. без дыры в kill switch проверка не выходит (offline), 2. с дырой — «portal» и адрес страницы входа,
#   3. через прокси окна входа видна страница входа, вход проходит, 4. проверка → «ok», 5. дыра снята — снова
#   offline, 6. всё это время прочие программы наружу не вышли (счётчик «кафе» по чужим запросам = 0),
#   7. снимок страницы входа в Firefox через прокси (headless) → /tmp/portal-emulation.png.
set -eu
SRC=${1:-$(dirname "$0")/..}
W=$(mktemp -d /tmp/ngportal.XXXXXX)
cleanup() {
	[ -n "${PP:-}" ] && kill "$PP" 2>/dev/null || true
	[ -n "${CP:-}" ] && kill "$CP" 2>/dev/null || true
	ip netns del ngcli 2>/dev/null || true
	ip netns del ngcafe 2>/dev/null || true
	rm -rf "$W"
}
trap cleanup EXIT INT TERM
ok() { echo "  ✓ $*"; }
fail() { echo "  ✗ $*"; exit 1; }
getent passwd netguard-portal >/dev/null || fail "нет пользователя netguard-portal (make install)"

ip netns add ngcafe
ip netns add ngcli
ip link add cli0 type veth peer name cafe0
ip link set cli0 netns ngcli
ip link set cafe0 netns ngcafe
ip -n ngcafe addr add 10.77.0.1/24 dev cafe0
ip -n ngcli addr add 10.77.0.2/24 dev cli0
for ns in ngcafe ngcli; do ip -n $ns link set lo up; done
ip -n ngcafe link set cafe0 up
ip -n ngcli link set cli0 up
ip -n ngcli route add default via 10.77.0.1

cat > "$W/cafe.py" <<'EOF'
import http.server, socket, socketserver, struct, sys, threading
state = {"in": False, "foreign": 0}
def dns():
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM); s.bind(("10.77.0.1", 53))
    while True:
        q, a = s.recvfrom(512)
        end = q.index(b"\0", 12) + 5
        s.sendto(q[:2] + b"\x81\x80" + q[4:6] + b"\x00\x01\x00\x00\x00\x00" + q[12:end] +
                 b"\xc0\x0c\x00\x01\x00\x01\x00\x00\x00\x3c\x00\x04" + socket.inet_aton("10.77.0.1"), a)
class H(http.server.BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def send(self, code, body, loc=None):
        self.send_response(code)
        if loc: self.send_header("Location", loc)
        self.send_header("Content-Type", "text/html; charset=utf-8"); self.end_headers()
        self.wfile.write(body.encode())
    def do_GET(self):
        ua = self.headers.get("User-Agent", "")
        if "netguard-portal" not in ua and "Firefox" not in ua:
            state["foreign"] += 1                       # кто-то кроме окна входа и проверки
        if self.path == "/stats":
            return self.send(200, f"in={state['in']} foreign={state['foreign']}\n")
        if state["in"] and self.path == "/success.txt":
            return self.send(200, "success\n")
        if self.path.startswith("/login"):
            return self.send(200, "<html><body style='font:20px sans-serif;margin:40px'><h1>Кафе «Ромашка» — Wi-Fi</h1>"
                             "<form method=post action=/login><button>Войти в сеть</button></form></body></html>")
        return self.send(302, "", "http://10.77.0.1/login?from=" + self.headers.get("Host", ""))
    def do_POST(self):
        state["in"] = True
        return self.send(200, "<html><body><h1>Вы в сети</h1></body></html>")
threading.Thread(target=dns, daemon=True).start()
socketserver.ThreadingTCPServer.allow_reuse_address = True
socketserver.ThreadingTCPServer(("10.77.0.1", 80), H).serve_forever()
EOF
ip netns exec ngcafe python3 -I "$W/cafe.py" & CP=$!
# killswitch.nft — шаблон mise: подставить порт домашнего NetBird (vars.netbird_home_port) как при установке
sed 's/{{ *vars\.netbird_home_port *}}/51821/' "$SRC/killswitch.nft" > "$W/killswitch.nft"
ip netns exec ngcli nft -f "$W/killswitch.nft"
SOCK="$W/portal.sock"
chown netguard-portal "$W"
ip netns exec ngcli env NETGUARD_PORTAL_SOCK="$SOCK" setpriv --reuid netguard-portal --regid netguard-portal \
	--init-groups --inh-caps +net_raw --ambient-caps +net_raw python3 -I "$SRC/netguard-portal" serve & PP=$!
sleep 1.5
call() { printf '%s\n' "$1" | ip netns exec ngcli python3 -I -c '
import json, socket, sys
c = socket.socket(socket.AF_UNIX); c.settimeout(20); c.connect(sys.argv[1]); c.sendall(sys.stdin.read().encode())
print(c.makefile().readline().strip())' "$SOCK"; }
hole() { ip netns exec ngcli nft "$1" element inet netguard portal_if '{ "cli0" }'; }
P='{"cmd":"probe","iface":"cli0","dns":["10.77.0.1"]}'

echo "1. kill switch без дыры:"
r=$(call "$P"); echo "$r" | grep -q '"offline"' && ok "проверка не вышла: $r" || fail "$r"
echo "2. дыра на cli0 (только netguard-portal):"
hole add
r=$(call "$P"); echo "$r" | grep -q '"portal"' && ok "страница входа: $r" || fail "$r"
echo "3. окно входа через прокси:"
call '{"cmd":"proxy","iface":"cli0","dns":["10.77.0.1"]}' >/dev/null
ip netns exec ngcli runuser -u loom -- curl -s -m 5 -A Firefox -x 127.0.0.1:1091 -L http://example.org/ | grep -q "Ромашка" \
	&& ok "страница входа открылась (переадресация с example.org)" || fail "страницы входа нет"
ip netns exec ngcli runuser -u loom -- sh -c 'export HOME=$(mktemp -d); P=$HOME/p; mkdir $P
cat > $P/user.js <<E
user_pref("network.proxy.type", 1); user_pref("network.proxy.http", "127.0.0.1"); user_pref("network.proxy.http_port", 1091);
user_pref("network.proxy.ssl", "127.0.0.1"); user_pref("network.proxy.ssl_port", 1091); user_pref("network.trr.mode", 5);
user_pref("network.captive-portal-service.enabled", false); user_pref("browser.shell.checkDefaultBrowser", false);
E
timeout 60 firefox --headless --no-remote --profile $P --window-size=1100,600 --screenshot /tmp/portal-emulation.png http://detectportal.firefox.com/success.txt >/dev/null 2>&1; rm -rf $HOME' \
	&& ok "снимок Firefox: /tmp/portal-emulation.png" || echo "  (снимок не вышел)"
ip netns exec ngcli runuser -u loom -- curl -s -m 5 -A Firefox -x 127.0.0.1:1091 -X POST http://10.77.0.1/login | grep -q "в сети" \
	&& ok "вход прошёл" || fail "вход не прошёл"
echo "4. проверка после входа:"
r=$(call "$P"); echo "$r" | grep -q '"ok"' && ok "сеть пустила: $r" || fail "$r"
echo "5. дыра снята:"
call '{"cmd":"stop"}' >/dev/null
hole delete
r=$(call "$P"); echo "$r" | grep -q '"offline"' && ok "снова закрыто: $r" || fail "$r"
echo "6. прочие программы:"
ip netns exec ngcli runuser -u loom -- curl -s -m 3 -o /dev/null http://10.77.0.1/x && fail "loom вышел напрямую" || ok "loom напрямую — отказ"
ip netns exec ngcli curl -s -m 3 -o /dev/null http://10.77.0.1/x && fail "root вышел напрямую" || ok "root напрямую — отказ"
hole add
stats=$(ip netns exec ngcli setpriv --reuid netguard-portal --regid netguard-portal --init-groups curl -s -m 3 -A netguard-portal http://10.77.0.1/stats)
hole delete
echo "$stats" | grep -q "foreign=0" && ok "«кафе» не видело чужих запросов ($stats)" || fail "$stats"
echo "всё ок"

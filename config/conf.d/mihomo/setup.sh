#!/bin/sh
# mihomo + metacubexd: то, что mise не умеет декларативно (файлы не из apt-репо).
# Запускается хуком post-packages из mise.vpn.toml при КАЖДОМ `mise bootstrap` → идемпотентен:
# качает только то, чего нет, и сверяет sha256 с зафиксированным здесь.
#   1. mihomo — официальный .deb из GitHub-релиза (в Debian и в apt-репо его нет);
#   2. metacubexd — статика веб-панели в /usr/local/share/metacubexd (mihomo раздаёт её на :19090/ui);
#   3. /etc/mihomo/secret.env — пароль API: из менеджера паролей при `make secrets` (MIHOMO_API_SECRET,
#      ссылка sb://mihomo-api/password в config/refs/vpn.refs → посредник секретов → менеджер паролей),
#      иначе один раз случайный, чтобы API никогда не был открыт без пароля;
#   4. /etc/mihomo/lists/*.txt — личные списки доменов из lists/*.local.txt (не в git) или пустые заготовки;
#   5. выходы VPN и DNS из менеджера паролей (только при `make secrets`) → /etc/mihomo/secret/ (mihomo-render secrets).
# Обновить mihomo/metacubexd: поменять версию и sha256 ниже (digest из GitHub API releases), прогнать bootstrap.
set -eu

MIHOMO_VERSION=1.19.34
MIHOMO_SHA256=029c0ba0bb842b91a2ec1abc2803b9b7ba965388bdbfbb550f5af19644de3c29
MIHOMO_URL=https://github.com/MetaCubeX/mihomo/releases/download/v$MIHOMO_VERSION/mihomo-linux-amd64-v$MIHOMO_VERSION.deb

XD_VERSION=1.278.1
XD_SHA256=c99b71a5bf48898d14ed7fdb71866938abe66cb4b7950e18e3162557a1b40c53
XD_URL=https://github.com/MetaCubeX/metacubexd/releases/download/v$XD_VERSION/compressed-dist.tgz
XD_DIR=/usr/local/share/metacubexd

LISTS="vpn-only work-domains home-domains"
# Списки подсетей (work-cidr, home-cidr) больше не нужны: подсети берёт реестр netguard из живых маршрутов.
OLD_LISTS="work-cidr home-cidr"
HERE=$(dirname "$(readlink -f "$0")")
restart=0

tmp=$(mktemp -d)
chmod 0755 "$tmp"          # apt читает .deb от пользователя _apt
trap 'rm -rf "$tmp"' EXIT

# скачать и сверить sha256 (не совпало — ошибка, ничего не ставим)
fetch() {
	curl -fsSL --retry 5 --retry-all-errors -o "$2" "$1"
	echo "$3  $2" | sha256sum -c --quiet -
}

# 1. mihomo
if [ "$(dpkg-query -W -f='${Version}' mihomo 2>/dev/null || true)" != "$MIHOMO_VERSION" ]; then
	echo "mihomo: ставлю $MIHOMO_VERSION"
	fetch "$MIHOMO_URL" "$tmp/mihomo.deb" "$MIHOMO_SHA256"
	# confold: /etc/mihomo/config.yaml из пакета не трогаем (наш конфиг — dotfiles.yaml), без вопросов dpkg
	sudo DEBIAN_FRONTEND=noninteractive apt-get install -y -o Dpkg::Options::=--force-confold "$tmp/mihomo.deb"
	restart=1
fi

# 2. metacubexd
if [ "$(cat "$XD_DIR/.version" 2>/dev/null || true)" != "$XD_VERSION" ]; then
	echo "metacubexd: ставлю $XD_VERSION"
	fetch "$XD_URL" "$tmp/xd.tgz" "$XD_SHA256"
	mkdir "$tmp/xd"
	tar -xzf "$tmp/xd.tgz" -C "$tmp/xd" --no-same-owner --no-same-permissions
	test -f "$tmp/xd/index.html"
	echo "$XD_VERSION" > "$tmp/xd/.version"
	sudo rm -rf "$XD_DIR.new"
	sudo cp -r "$tmp/xd" "$XD_DIR.new"
	sudo chown -R root:root "$XD_DIR.new"
	sudo chmod -R u=rwX,go=rX "$XD_DIR.new"
	sudo rm -rf "$XD_DIR"
	sudo mv "$XD_DIR.new" "$XD_DIR"
fi

# 3. пароль API. Значение не попадает в argv (printf — встроенная команда sh), в файл — через stdin.
#    Пароль генерировать из букв и цифр: systemd читает EnvironmentFile со своими кавычками.
sudo install -d -m 0755 /etc/mihomo
write_secret() {
	sudo sh -c 'umask 077; cat > /etc/mihomo/secret.env.new && mv /etc/mihomo/secret.env.new /etc/mihomo/secret.env'
}
if [ -n "${MIHOMO_API_SECRET:-}" ]; then
	new=$(printf 'CLASH_OVERRIDE_SECRET=%s\n' "$MIHOMO_API_SECRET")
	if [ "$(sudo cat /etc/mihomo/secret.env 2>/dev/null || true)" != "$new" ]; then
		printf '%s\n' "$new" | write_secret
		echo "mihomo: пароль API обновлён (make secrets)"
		restart=1
	fi
elif ! sudo test -s /etc/mihomo/secret.env; then
	printf 'CLASH_OVERRIDE_SECRET=%s\n' "$(head -c 24 /dev/urandom | base64 | tr -dc 'A-Za-z0-9')" | write_secret
	echo "mihomo: временный случайный пароль API (sudo cat /etc/mihomo/secret.env); постоянный — make secrets"
fi

# 4. личные списки
sudo install -d -m 0755 /etc/mihomo/lists
for name in $LISTS; do
	dst=/etc/mihomo/lists/$name.txt
	if [ -f "$HERE/lists/$name.local.txt" ]; then
		src=$HERE/lists/$name.local.txt
	elif [ ! -e "$dst" ]; then
		src=$HERE/lists/$name.example.txt
	else
		continue        # локального файла нет, на машине уже что-то лежит — не трогаем
	fi
	if ! cmp -s "$src" "$dst"; then
		sudo install -m 0644 "$src" "$dst"
		echo "mihomo: список $name ← ${src##*/}"
		restart=1
	fi
done

for name in $OLD_LISTS; do
	if [ -e "/etc/mihomo/lists/$name.txt" ]; then
		sudo rm -f "/etc/mihomo/lists/$name.txt"
		echo "mihomo: список $name убран (подсети теперь из реестра netguard)"
	fi
done

# 5. выходы VPN и DNS (MIHOMO_EXIT_*, MIHOMO_DNS_* есть только при make secrets; без них — только пустой провайдер)
rc=0
python3 -I "$HERE/mihomo-render" secrets || rc=$?
case $rc in
0) ;;
10)
	restart=1
	# реестр сетей сразу видит новые выходы и DNS (конфликты, переезд Docker)
	if [ -x /usr/local/sbin/netguard ]; then sudo /usr/local/sbin/netguard sync || true; fi
	;;
*) exit "$rc" ;;
esac

# Запущенный mihomo подхватывает изменения только перезапуском. Не запущен — запустит шаг services.
if [ "$restart" = 1 ]; then
	sudo systemctl try-restart mihomo.service || true
fi

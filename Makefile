# Точка входа dotfiles. Решения — docs/plan.md, раздел 2.
#   make install MACHINE=vivobook   первая установка (ставит mise, запоминает машину, bootstrap)
#   make check                      что изменится (mise bootstrap --dry-run)
#   make update                     git pull + bootstrap
#   make secrets                    bootstrap с секретами из 1Password (op run)
#   make forget JOB=<слой>          план зачистки слоя работы; CONFIRM=yes — выполнить

MISE_VERSION := v2026.12.6
MISE         := $(HOME)/.local/bin/mise
REPO_DIR     := $(CURDIR)
REPO_URL     := $(shell git -C $(REPO_DIR) remote get-url origin)
# файлы, которые mise заменит симлинками: если это обычные файлы — уносим в бэкап
MANAGED      := .zshrc .config/niri/config.kdl .config/git/config .config/ghostty/config .config/noctalia/config.toml

.PHONY: install check update secrets forget guard-machine backup mise

install: guard-machine mise backup
	cd $(HOME) && $(MISE) bootstrap --from $(REPO_URL) --from-dir $(REPO_DIR) \
		--config-dir config -E $(MACHINE) --save-env --yes

check:
	cd $(HOME) && $(MISE) bootstrap --dry-run

update:
	git -C $(REPO_DIR) pull --ff-only
	cd $(HOME) && $(MISE) bootstrap --yes

secrets:
	@command -v op >/dev/null || { echo "1Password CLI (op) ещё не установлен"; exit 1; }
	@tmp=$$(mktemp) && cat $(REPO_DIR)/config/refs/*.refs > $$tmp && \
		cd $(HOME) && op run --env-file=$$tmp -- $(MISE) bootstrap --yes; rc=$$?; rm -f $$tmp; exit $$rc

forget:
	@sh $(REPO_DIR)/scripts/forget-job.sh "$(JOB)" "$(CONFIRM)"

guard-machine:
	@test -n "$(MACHINE)" || { echo "Укажи машину: make install MACHINE=<имя> (см. [env_sets] в config/miserc.toml)"; exit 1; }
	@grep -Eq '^$(MACHINE)[[:space:]]*=' $(REPO_DIR)/config/miserc.toml || \
		{ echo "Нет машины '$(MACHINE)' в config/miserc.toml. Есть:"; \
		  sed -n 's/^\([a-z0-9-]*\)[[:space:]]*=.*/  \1/p' $(REPO_DIR)/config/miserc.toml | grep -v -e auto_env -e env_conf_d; exit 1; }

mise:
	@if [ ! -x $(MISE) ]; then \
		sudo apt-get install -y curl gpg && \
		tmp=$$(mktemp) && curl -fsSL https://mise.run -o $$tmp && \
		MISE_VERSION=$(MISE_VERSION) MISE_INSTALL_FROM_GITHUB=1 sh $$tmp && rm -f $$tmp; \
	fi
	@$(MISE) --version

backup:
	@dir=$(HOME)/.dotfiles-backup/$$(date +%Y%m%d-%H%M%S); \
	for f in $(MANAGED); do \
		if [ -f $(HOME)/$$f ] && [ ! -L $(HOME)/$$f ]; then \
			mkdir -p $$dir/$$(dirname $$f) && mv $(HOME)/$$f $$dir/$$f && echo "бэкап: ~/$$f → $$dir/$$f"; \
		fi; \
	done

# Alvos usados localmente e por todos os pipelines (GitLab CI, Jenkins, GitHub Actions).
# Cada pipeline só chama estes alvos: a lógica de build e teste fica num lugar só.
SHELL := /bin/bash
.DEFAULT_GOAL := help

VERSION        ?= dev
IMAGE_PREFIX   ?= ghcr.io/gfaria0101/carteiro
SERVICES       := api dispatcher mailbox-worker
DOCKER_RUN      = docker run --rm -v "$(CURDIR):/src" -w /src
MYSQL_TEST_DSN ?=

.PHONY: help
help: ## Lista os alvos
	@grep -hE '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-22s\033[0m %s\n",$$1,$$2}'

## ---------- testes dos serviços ----------
.PHONY: test test-api test-dispatcher test-worker
test: test-api test-dispatcher test-worker ## Testes de todos os serviços

test-api: ## Java: unitários e integração (Testcontainers: PostgreSQL e Kafka reais)
	cd services/api && mvn -B -ntp verify

test-dispatcher: ## Go: vet, gofmt e testes (integração com MySQL quando MYSQL_TEST_DSN está definido)
	cd services/dispatcher && test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }
	cd services/dispatcher && go vet ./... && MYSQL_TEST_DSN='$(MYSQL_TEST_DSN)' go test -race -count=1 ./...

test-worker: ## Python: ruff e pytest
	cd services/mailbox-worker && ruff check src tests && ruff format --check src tests && pytest -q

## ---------- imagens e ambiente ----------
.PHONY: images up up-logs down e2e
images: ## Constrói as imagens com a tag VERSION
	@for s in $(SERVICES); do \
	  docker build -t $(IMAGE_PREFIX)-$$s:$(VERSION) --build-arg VERSION=$(VERSION) services/$$s || exit 1; \
	done

up: ## Sobe o ambiente completo (serviços, borda, portal, métricas)
	CARTEIRO_VERSION=$(VERSION) docker compose up -d --build --wait

up-logs: ## Sobe também Elasticsearch, Kibana e Filebeat
	CARTEIRO_VERSION=$(VERSION) docker compose --profile logs up -d --build --wait

down: ## Derruba o ambiente e apaga os volumes
	docker compose --profile logs down --volumes --remove-orphans

e2e: ## Teste de ponta a ponta contra o ambiente em execução
	PORTAL_URL=$${PORTAL_URL:-http://localhost:8090} ./scripts/e2e.sh

## ---------- infraestrutura ----------
.PHONY: lint-infra lint-shell lint-k8s lint-ansible lint-puppet lint-terraform test-terraform dashboard-check
lint-infra: lint-shell lint-k8s lint-ansible lint-puppet lint-terraform dashboard-check ## Todas as validações de infraestrutura

lint-shell: ## shellcheck em todos os scripts
	$(DOCKER_RUN) koalaman/shellcheck:stable -x $$(git ls-files '*.sh')

lint-k8s: ## Renderiza os overlays do Kustomize e valida contra os schemas do Kubernetes
	./scripts/validate-k8s.sh

lint-ansible: ## ansible-lint (perfil production) e verificação de sintaxe dos playbooks
	$(DOCKER_RUN) -w /src/infra/ansible -e ANSIBLE_CONFIG=/src/infra/ansible/ansible.cfg python:3.13-slim sh -c \
	  'pip install -q --root-user-action=ignore "ansible-core==2.20.*" "ansible-lint==25.*" && ansible-galaxy collection install -r requirements.yml -p collections >/dev/null && ansible-lint && ansible-playbook --syntax-check site.yml tests/portal-local.yml'

lint-puppet: ## puppet-lint, sintaxe e compilação do catálogo do papel ops em modo noop
	docker run --rm -v "$(CURDIR)/infra/puppet:/src:ro" ruby:3.3-slim sh -c \
	  'cp -r /src /w && cd /w && gem install -N -q puppet:8.10.0 puppet-lint:4.3.0 >/dev/null && \
	   puppet parser validate $$(find . -name "*.pp") && \
	   for f in $$(find . -name "*.epp"); do puppet epp validate $$f || exit 1; done && \
	   puppet-lint --fail-on-warnings --no-documentation-check manifests site-modules && \
	   puppet module install puppetlabs-stdlib --version 9.7.0 --target-dir modules >/dev/null && \
	   puppet apply --noop --modulepath=site-modules:modules --hiera_config=hiera.yaml --certname vm-carteiro-prod-ops -e "include role::ops"'

lint-terraform: ## terraform fmt e validate
	terraform -chdir=infra/terraform/azure fmt -check -recursive
	terraform -chdir=infra/terraform/azure init -backend=false -input=false >/dev/null && terraform -chdir=infra/terraform/azure validate
	terraform -chdir=infra/terraform/rancher fmt -check -recursive
	terraform -chdir=infra/terraform/rancher init -backend=false -input=false >/dev/null && terraform -chdir=infra/terraform/rancher validate

test-terraform: ## terraform test com provedor simulado (não cria nada na Azure)
	terraform -chdir=infra/terraform/azure init -backend=false -input=false >/dev/null && terraform -chdir=infra/terraform/azure test

dashboard-check: ## Falha se o dashboard ou as cópias geradas estiverem desatualizados
	python3 scripts/gen_dashboard.py --check
	python3 scripts/sync_assets.py --check

.PHONY: test-ansible-portal
test-ansible-portal: ## Aplica o papel apache_portal na máquina local e testa (só em VM/runner descartável)
	cd infra/ansible && ansible-galaxy collection install -r requirements.yml -p collections >/dev/null && \
	  ansible-playbook -i localhost, -c local -e ansible_python_interpreter=/usr/bin/python3 tests/portal-local.yml && \
	  ansible-playbook -i localhost, -c local -e ansible_python_interpreter=/usr/bin/python3 tests/portal-local.yml | tee /tmp/portal-2.log && \
	  grep -Eq 'changed=0 ' /tmp/portal-2.log

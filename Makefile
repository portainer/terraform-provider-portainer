.DEFAULT_GOAL := help

.PHONY: help
help:
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Available targets:"
	@echo "  build                  Compile the Terraform provider binary"
	@echo "  install-plugin         Install compiled provider binary to local Terraform plugin directory"
	@echo "  init                   Initialize Terraform in each examples/* project"
	@echo "  validate               Validate Terraform configuration in each project"
	@echo "  fmt-check              Check formatting of Terraform files"
	@echo "  fmt                    Format Terraform files"
	@echo "  examples-fmt-check     Check formatting of every file under examples/ (docs snippets included)"
	@echo "  examples-fmt           Format every file under examples/"
	@echo "  docs                   Generate terraform-docs in each project (if main.tf exists)"
	@echo "  docs-generate          Generate docs/ from templates/ and the provider schema (tfplugindocs)"
	@echo "  docs-validate          Validate docs/ against the Terraform Registry rules (tfplugindocs)"
	@echo "  docs-generate-check    Fail when docs/ differs from what docs-generate produces"
	@echo "  o-init                 Initialize OpenTofu in each examples/* project"
	@echo "  o-validate             Validate OpenTofu configuration"
	@echo "  o-fmt-check            Check formatting of OpenTofu files"
	@echo "  o-fmt                  Format OpenTofu files"
	@echo "  up                     Start Docker Compose services"
	@echo "  launch                 Open https://localhost:9000 in default browser"
	@echo "  down                   Stop Docker Compose services"
	@echo "  swarm-init             Initialize Docker Swarm (if not already active)"
	@echo "  swarm-leave            Leave Docker Swarm (forcefully, if active)"
	@echo "  up-agent               Start Portainer Agent via docker-compose.agent.yml"
	@echo "  down-agent             Stop Portainer Agent"
	@echo "  up-edge-agent          Start Portainer Edge Agent (requires EDGE_ID and EDGE_KEY env vars)"
	@echo "  down-edge-agent        Stop Portainer Edge Agent"
	@echo "  install-k3d            Install k3d CLI"
	@echo "  k3d-up                 Create local K3d cluster with 1 agent"
	@echo "  k3d-status             Show Kubernetes nodes"
	@echo "  k8s-deploy-agent       Deploy Portainer agent into K8s via LoadBalancer"
	@echo "  k3d-connect-portainer  Connect Portainer container to k3d network"
	@echo "  k3d-export-ip          Wait for the k3d agent; in CI export ACC_K8S_AGENT_ADDRESS"
	@echo "  install-kubectl        Install latest kubectl CLI (auto-detects OS/arch)"
	@echo "  go-fmt-check           Check formatting of Go source files"
	@echo "  go-fmt                 Format Go source files"
	@echo "  unit-test              Run the unit tests (real Terraform against a mock Portainer)"
	@echo "  testacc                Run the acceptance tests against a real Portainer (TF_ACC=1)"
	@echo ""
	@echo "Security targets:"
	@echo "  sec                    Run all security scans (trivy + govulncheck + golangci-lint)"
	@echo "  trivy                  Run Trivy vulnerability scan on dependencies"
	@echo "  trivy-iac              Run Trivy IaC misconfig scan on Terraform files"
	@echo "  govulncheck            Run Go vulnerability check (analyzes actual call graph)"
	@echo "  lint                   Run golangci-lint (includes gosec)"
	@echo ""
	@echo "Environment:"
	@echo "  TDIR                   Directory to run Terraform/OpenTofu in (set internally)"
	@echo "  TCMD                   Terraform/OpenTofu command (init, validate, fmt, etc.)"
	@echo ""

### Terraform
# The Terraform projects under examples/. examples/{resources,data-sources,
# ephemeral-resources,list-resources,provider} and examples/actions/portainer_*
# hold the snippets the docs embed (tfplugindocs layout), not projects:
# examples-fmt-check covers them.
EXAMPLE_PROJECTS = find examples -mindepth 1 -maxdepth 1 -type d -not -name resources -not -name data-sources -not -name ephemeral-resources -not -name list-resources -not -name provider

.PHONY: build
build:
	go build -o terraform-provider-portainer

.PHONY: install-plugin
install-plugin:
	mkdir -p ~/.terraform.d/plugins/localdomain/local/portainer/0.1.0/linux_amd64/
	cp terraform-provider-portainer ~/.terraform.d/plugins/localdomain/local/portainer/0.1.0/linux_amd64/

.PHONY: init
init:
	@for project in $$($(EXAMPLE_PROJECTS)); do \
		$(MAKE) _terraform TDIR=$$project TCMD="init -upgrade" ; \
	done
	@for project in $$(find e2e-tests -type d -mindepth 1 -maxdepth 1); do \
		$(MAKE) _terraform TDIR=$$project TCMD="init -upgrade" ; \
	done

.PHONY: validate
validate:
	@for project in $$($(EXAMPLE_PROJECTS)); do \
		$(MAKE) _terraform TDIR=$$project TCMD=validate ; \
	done
	@for project in $$(find e2e-tests -type d -mindepth 1 -maxdepth 1); do \
		$(MAKE) _terraform TDIR=$$project TCMD="validate" ; \
	done

.PHONY: fmt-check
fmt-check:
	@for project in $$($(EXAMPLE_PROJECTS)); do \
		$(MAKE) _terraform TDIR=$$project TCMD="fmt -check" ; \
	done
	@for project in $$(find e2e-tests -type d -mindepth 1 -maxdepth 1); do \
		$(MAKE) _terraform TDIR=$$project TCMD="fmt -check" ; \
	done

.PHONY: fmt
fmt:
	@for project in $$($(EXAMPLE_PROJECTS)); do \
		$(MAKE) _terraform TDIR=$$project TCMD="fmt" ; \
	done
	@for project in $$(find e2e-tests -type d -mindepth 1 -maxdepth 1); do \
		$(MAKE) _terraform TDIR=$$project TCMD="fmt" ; \
	done

# examples-fmt-check covers every example, also the snippets the docs embed
# with codefile/tffile (examples/resources/portainer_<name>/resource.tf, ...)
# and the *.tfquery.hcl files.
.PHONY: examples-fmt-check
examples-fmt-check:
	terraform fmt -check -recursive -diff examples/

.PHONY: examples-fmt
examples-fmt:
	terraform fmt -recursive examples/

_terraform:
	terraform -chdir=${TDIR} ${TCMD}

### DOCS
.PHONY: docs
docs:
	@for dir in $$($(EXAMPLE_PROJECTS)); do \
		if [ -f $$dir/main.tf ]; then \
			terraform-docs -c .terraform-docs.yml $$dir; \
		fi; \
	done
	@for dir in $$(find e2e-tests -type d -mindepth 1 -maxdepth 1); do \
		if [ -f $$dir/main.tf ]; then \
			terraform-docs -c .terraform-docs.yml $$dir; \
		fi; \
	done

### Opentofu
.PHONY: o-init
o-init:
	@for project in $$($(EXAMPLE_PROJECTS)); do \
		$(MAKE) _opentofu TDIR=$$project TCMD=init ; \
	done

.PHONY: o-validate
o-validate:
	@for project in $$($(EXAMPLE_PROJECTS)); do \
		$(MAKE) _opentofu TDIR=$$project TCMD=validate ; \
	done

.PHONY: o-fmt-check
o-fmt-check:
	@for project in $$($(EXAMPLE_PROJECTS)); do \
		$(MAKE) _opentofu TDIR=$$project TCMD="fmt -check" ; \
	done

.PHONY: o-fmt
o-fmt:
	@for project in $$($(EXAMPLE_PROJECTS)); do \
		$(MAKE) _opentofu TDIR=$$project TCMD="fmt" ; \
	done

_opentofu:
	tofu -chdir=${TDIR} ${TCMD}

### Docker
.PHONY: up
up:
	docker compose up -d

.PHONY: launch
launch:
	@PORTAINER_HOST=$${PORTAINER_HOST:-'localhost:9000'} ; \
	URL=$${URL:-http://$${PORTAINER_HOST}} ; \
	echo "Opening $${URL} ..." ; \
	OS=$$(uname | tr '[:upper:]' '[:lower:]') ; \
	if [ "$$OS" = "linux" ]; then \
		xdg-open "$${URL}" >/dev/null 2>&1 || echo "Could not open browser (xdg-open not found?)" ; \
	elif [ "$$OS" = "darwin" ]; then \
		open "$${URL}" ; \
	elif echo "$$OS" | grep -q "mingw\\|msys\\|cygwin"; then \
		start "$${URL}" ; \
	else \
		echo "Cannot open browser automatically on this OS: $$OS" ; \
	fi

.PHONY: down
down:
	docker compose down

.PHONY: up-agent
up-agent:
	docker compose -f docker-compose.agent.yml up -d

.PHONY: down-agent
down-agent:
	docker compose -f docker-compose.agent.yml down

.PHONY: up-edge-agent
up-edge-agent:
	docker compose -f docker-compose.edge-agent.yml up -d

.PHONY: down-edge-agent
down-edge-agent:
	docker compose -f docker-compose.edge-agent.yml down

.PHONY: swarm-init
swarm-init:
	@echo "🚀 Initializing Docker Swarm (if not already active)..."
	@docker info | grep -q "Swarm: active" || docker swarm init || true

.PHONY: swarm-leave
swarm-leave:
	@echo "🧹 Leaving Docker Swarm (if active)..."
	@docker info | grep -q "Swarm: active" && docker swarm leave --force || echo "No Swarm to leave."

### Kubernetes / k3d
.PHONY: install-k3d
install-k3d:
	curl -s https://raw.githubusercontent.com/k3d-io/k3d/main/install.sh | bash

.PHONY: k3d-up
k3d-up:
	k3d cluster create mycluster --agents 1 -p "9001:32194@agent:0"

.PHONY: k3d-status
k3d-status:
	kubectl get nodes

.PHONY: k8s-deploy-agent
k8s-deploy-agent:
	kubectl apply -f https://downloads.portainer.io/ce2-27/portainer-agent-k8s-lb.yaml
	kubectl -n portainer wait --for=condition=available deployment/portainer-agent --timeout=120s

.PHONY: k3d-connect-portainer
k3d-connect-portainer:
	docker network connect k3d-mycluster portainer || true

.PHONY: k3d-export-ip
k3d-export-ip:
	@IP=$$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' k3d-mycluster-server-0); \
	echo "💡 K3D Server IP: $$IP"; \
	echo "ACC_K8S_AGENT_ADDRESS=tcp://$$IP:9001" >> "$${GITHUB_ENV:-/dev/null}"; \
	echo "⏳ Waiting for the agent to answer on $$IP:9001 (it restarts once after it comes up)"; \
	OK=0; \
	for i in $$(seq 1 60); do \
		CODE=$$(docker run --rm --network k3d-mycluster curlimages/curl:8.11.1 -sk -m5 -o /dev/null -w '%{http_code}' "https://$$IP:9001/ping" || true); \
		if [ "$$CODE" = 204 ]; then OK=$$((OK + 1)); else OK=0; fi; \
		[ "$$OK" -ge 3 ] && echo "✅ Agent is answering" && exit 0; \
		sleep 3; \
	done; \
	echo "❌ The agent never answered on $$IP:9001"; exit 1

.PHONY: install-kubectl
install-kubectl:
	@echo "🔍 Detecting platform and architecture..."
	@ARCH=$$(uname -m); \
	case $$ARCH in \
	  x86_64) ARCH=amd64 ;; \
	  arm64|aarch64) ARCH=arm64 ;; \
	  *) echo "❌ Unsupported architecture: $$ARCH" && exit 1 ;; \
	esac; \
	OS=$$(uname | tr '[:upper:]' '[:lower:]'); \
	if [ "$$OS" != "linux" ] && [ "$$OS" != "darwin" ]; then \
		echo "❌ Unsupported OS: $$OS"; exit 1; \
	fi; \
	VERSION=$$(curl -L -s https://dl.k8s.io/release/stable.txt); \
	URL="https://dl.k8s.io/release/$$VERSION/bin/$$OS/$$ARCH/kubectl"; \
	echo "⬇️ Downloading kubectl $$VERSION for $$OS/$$ARCH..."; \
	curl -LO "$$URL"; \
	chmod +x kubectl; \
	install -o root -g root -m 0755 kubectl /usr/local/bin/kubectl; \
	rm -f kubectl; \
	echo "✅ kubectl installed to /usr/local/bin"

### Security
.PHONY: sec
sec: trivy trivy-iac govulncheck

.PHONY: trivy
trivy:
	@echo "Running Trivy dependency scan..."
	docker run --rm -v $(CURDIR):/workspace:ro aquasec/trivy:0.69.3 fs --scanners vuln --severity CRITICAL,HIGH --exit-code 1 /workspace

.PHONY: trivy-iac
trivy-iac:
	@echo "Running Trivy IaC scan..."
	docker run --rm -v $(CURDIR):/workspace:ro aquasec/trivy:0.69.3 fs --scanners misconfig --severity CRITICAL,HIGH --exit-code 1 --ignorefile /workspace/.trivyignore /workspace

GOBIN := $(shell go env GOPATH)/bin

.PHONY: govulncheck
govulncheck: build
	@echo "Install govulncheck..."
	go install golang.org/x/vuln/cmd/govulncheck@latest
	@echo "Running govulncheck..."
	$(GOBIN)/govulncheck -mode binary terraform-provider-portainer

.PHONY: lint
lint:
	@echo "Install golangci-lint..."
	# v2 module path, pinned: the v1 line cannot read Go 1.27 export data
	# ("export data version 4 is greater than maximum supported version 2"),
	# and @latest on the unversioned path resolves to the last v1 release.
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
	@echo "Running golangci-lint..."
	$(GOBIN)/golangci-lint run ./internal/ .

# The upgrade tests apply with the previous release first: they install it
# from a local mirror (scripts/tf-test-mirror.sh) instead of the registry.
TF_TEST_MIRROR_DIR ?= $(CURDIR)/.tfmirror
TEST_TIMEOUT ?= 45m

.PHONY: unit-test
unit-test:
	@echo "Running unit tests..."
	TF_CLI_CONFIG_FILE="$$(scripts/tf-test-mirror.sh "$(TF_TEST_MIRROR_DIR)")" \
		go test ./internal/ -v -count=1 -timeout $(TEST_TIMEOUT)

# Acceptance tests against a real Portainer: PORTAINER_ENDPOINT and
# PORTAINER_API_KEY, plus the PORTAINER_ACC_* variables of the tests to run
# (see "Acceptance tests" in README.md).
.PHONY: testacc
testacc:
	@echo "Running acceptance tests..."
	TF_ACC=1 TF_CLI_CONFIG_FILE="$$(scripts/tf-test-mirror.sh "$(TF_TEST_MIRROR_DIR)")" \
		go test ./internal/ -v -count=1 -timeout 90m -run '^TestAcc'

.PHONY: test-coverage
test-coverage:
	@echo "Running unit tests with coverage..."
	TF_CLI_CONFIG_FILE="$$(scripts/tf-test-mirror.sh "$(TF_TEST_MIRROR_DIR)")" \
		go test ./internal/ -count=1 -timeout $(TEST_TIMEOUT) -covermode=atomic -coverprofile=coverage.out
	@echo ""
	@go tool cover -func=coverage.out | tail -1
	@echo ""
	@echo "Generated coverage.out — open HTML report with: make coverage-html"

.PHONY: coverage-html
coverage-html: test-coverage
	go tool cover -html=coverage.out -o coverage.html
	@echo "Generated coverage.html"

.PHONY: schema-lint
schema-lint:
	@echo "Linting schema descriptions..."
	go run ./internal/tools/schemalint ./internal/

.PHONY: sensitive-lint
sensitive-lint:
	@echo "Linting sensitive fields..."
	go run ./internal/tools/sensitivelint ./internal/

.PHONY: docs-check
docs-check:
	@bash scripts/docs-presence-check.sh

.PHONY: examples-check
examples-check:
	@bash scripts/examples-presence-check.sh

.PHONY: import-doc-lint
import-doc-lint:
	@echo "Linting import documentation..."
	go run ./internal/tools/importdoclint .

# docs-drift-check checks the hand-written part of the templates: every
# registered type has a template that embeds {{ .SchemaMarkdown }}, and every
# field the templates name in their own tables and notes exists in the schema.
.PHONY: docs-drift-check
docs-drift-check:
	@echo "Checking templates against the schema..."
	go run ./internal/tools/docsdriftlint .

# docs/ is generated by terraform-plugin-docs from templates/ and the provider
# schema: edit templates/<kind>/<name>.md.tmpl (the prose around
# {{ .SchemaMarkdown }}), never docs/, then run make docs-generate.
TFPLUGINDOCS_VERSION ?= v0.25.0
TFPLUGINDOCS = go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs@$(TFPLUGINDOCS_VERSION)

.PHONY: docs-generate
docs-generate:
	$(TFPLUGINDOCS) generate --provider-name portainer --rendered-provider-name Portainer

.PHONY: docs-validate
docs-validate:
	$(TFPLUGINDOCS) validate --provider-name portainer

# docs-generate-check fails when docs/ is not exactly what the templates and the
# schema generate: a hand edit of docs/ or a schema change without regenerating.
.PHONY: docs-generate-check
docs-generate-check: docs-generate
	@if [ -n "$$(git status --porcelain -- docs/)" ]; then \
		git status --short -- docs/; git --no-pager diff --stat -- docs/; \
		echo ""; echo "docs/ is out of date: edit templates/ and run 'make docs-generate'."; \
		exit 1; \
	fi
	@echo "docs/ is up to date."

### Go
.PHONY: go-fmt-check
go-fmt-check:
	@echo "Checking Go code formatting..."
	@unformatted=$$(find . -type f -name '*.go' -not -path './portainer_data/*' 2>/dev/null | xargs gofmt -s -l); \
	if [ -n "$$unformatted" ]; then \
		echo "The following files are not properly formatted:"; \
		echo "$$unformatted"; \
		echo ""; \
		echo "Run 'make go-fmt' to format them."; \
		exit 1; \
	else \
		echo "All Go files are properly formatted."; \
	fi

.PHONY: go-fmt
go-fmt:
	@echo "Formatting Go code..."
	@find . -type f -name '*.go' -not -path './portainer_data/*' 2>/dev/null | xargs gofmt -s -w
	@echo "Done."

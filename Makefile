.PHONY: all build build-daemon build-tray build-cli clean install test help download-binary

VERSION ?= $(shell git describe --tags --abbrev=0 2>/dev/null || echo "dev")
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS := -X main.version=$(VERSION) -X main.commit=$(COMMIT) -s -w

DESTDIR ?=
PREFIX ?= /usr/local
BINDIR := $(DESTDIR)$(PREFIX)/bin
DATADIR := $(DESTDIR)$(PREFIX)/share/vibeconde
SYSTEMD_USER_DIR := $(DESTDIR)$(HOME)/.config/systemd/user
XDG_AUTOSTART_DIR := $(DESTDIR)$(HOME)/.config/autostart

help: ## Show this help message
	@echo "VibeConde - AI Service Proxy for Linux"
	@echo ""
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'
	@echo ""
	@echo "Build outputs:"
	@echo "  bin/vibeconded      - Background daemon"
	@echo "  bin/vibeconde       - CLI tool"
	@echo "  bin/vibeconde-tray  - System tray app"

all: build ## Build all components

build: build-daemon build-cli ## Build daemon and CLI

build-daemon: ## Build the background daemon
	@echo "Building vibeconded..."
	@mkdir -p bin
	CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o bin/vibeconded ./cmd/vibeconded

build-cli: ## Build the CLI tool
	@echo "Building vibeconde CLI..."
	@mkdir -p bin
	CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o bin/vibeconde ./cmd/vibeconde

build-tray: ## Build the system tray app (requires GTK dev libs)
	@echo "Building vibeconde-tray..."
	@echo "Note: Requires libayatana-appindicator3-dev (apt install libayatana-appindicator3-dev)"
	@mkdir -p bin
	go build -ldflags="$(LDFLAGS)" -o bin/vibeconde-tray ./cmd/vibeconde-tray

build-all: build build-tray ## Build all components including tray

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -rf dist/
	@echo "Clean complete"

test: ## Run tests
	@echo "Running tests..."
	CGO_ENABLED=0 go test -v $$(go list ./... | grep -v '/cmd/vibeconde-tray$$')

test-regression: ## Linux-server contract tests for version bumps
	@echo "Running VibeConde regression contracts..."
	CGO_ENABLED=0 go test -count=1 ./test/regression

download-binary: ## Download CLIProxyAPI binary for Linux
	@echo "Downloading CLIProxyAPI binary..."
	@./scripts/download-binary.sh

install: ## Install to $(PREFIX) (default: /usr/local)
	@if [ ! -f bin/vibeconded ] || [ ! -f bin/vibeconde ]; then \
		echo "Error: Binaries not found. Run 'make build' first."; \
		exit 1; \
	fi
	@echo "Installing to $(BINDIR)..."
	@mkdir -p $(BINDIR)
	@mkdir -p $(DATADIR)/bin
	install -m 755 bin/vibeconded $(BINDIR)/vibeconded
	install -m 755 bin/vibeconde $(BINDIR)/vibeconde
	@if [ -f assets/cli-proxy-api-plus/cli-proxy-api-plus ]; then \
		install -m 755 assets/cli-proxy-api-plus/cli-proxy-api-plus $(DATADIR)/bin/cli-proxy-api-plus; \
		echo "Installed cli-proxy-api-plus to $(DATADIR)/bin/"; \
	else \
		echo "WARNING: cli-proxy-api-plus binary not found. Run 'make download-binary' first."; \
	fi
	@if [ -f assets/cli-proxy-api-plus/config.yaml ]; then \
		install -m 644 assets/cli-proxy-api-plus/config.yaml $(DATADIR)/config.yaml; \
	fi
	@echo "Installed to $(BINDIR)"

install-systemd: ## Install systemd user service
	@echo "Installing systemd user service..."
	@mkdir -p $(SYSTEMD_USER_DIR)
	@sed 's|/usr/bin|$(PREFIX)/bin|g' configs/vibeconde.service > $(SYSTEMD_USER_DIR)/vibeconde.service
	@echo "Installed to $(SYSTEMD_USER_DIR)/vibeconde.service"
	@echo ""
	@echo "To enable and start the service:"
	@echo "  systemctl --user daemon-reload"
	@echo "  systemctl --user enable vibeconde"
	@echo "  systemctl --user start vibeconde"

install-autostart: ## Install XDG autostart entry for tray
	@echo "Installing autostart entry..."
	@mkdir -p $(XDG_AUTOSTART_DIR)
	@sed 's|/usr/bin|$(PREFIX)/bin|g' configs/vibeconde-tray.desktop > $(XDG_AUTOSTART_DIR)/vibeconde-tray.desktop
	@echo "Installed to $(XDG_AUTOSTART_DIR)/vibeconde-tray.desktop"

uninstall: ## Uninstall from $(PREFIX)/bin
	@echo "Uninstalling..."
	rm -f $(BINDIR)/vibeconded
	rm -f $(BINDIR)/vibeconde
	rm -f $(BINDIR)/vibeconde-tray
	rm -f $(SYSTEMD_USER_DIR)/vibeconde.service
	rm -f $(XDG_AUTOSTART_DIR)/vibeconde-tray.desktop
	@echo "Uninstalled"

deps: ## Download dependencies
	go mod download
	go mod tidy

fmt: ## Format code
	go fmt ./...

lint: ## Run linter
	@command -v golangci-lint >/dev/null 2>&1 || { echo "golangci-lint not installed"; exit 1; }
	golangci-lint run

# Development targets

run-daemon: build-daemon ## Build and run daemon in foreground
	./bin/vibeconded

run: build-cli ## Build CLI and show status
	./bin/vibeconde status

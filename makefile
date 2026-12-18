SHELL := /bin/bash

AS_OF ?= 2026-10-21
PORT ?= 8080
DLV_ADDR ?= :2345
DEBUG_BIN := backend/bin/device-portal-debug

.PHONY: help check-go check-fe dev backend frontend test debug clean

help:
	@echo "Available targets for GlobantDevicePortal:"
	@echo "  make dev       - Start backend and frontend when ready"
	@echo "  make backend   - Run Go server (AS_OF=$(AS_OF) PORT=$(PORT))"
	@echo "  make frontend  - Run Vite + Vanilla TS dev server"
	@echo "  make test      - Run Go backend tests"
	@echo "  make debug     - Start Go backend under Delve on $(DLV_ADDR) for remote debugging"
	@echo "  make clean     - Remove build artifacts"

check-go:
	@command -v go >/dev/null 2>&1 || { echo "Error: 'go' is not installed or not in PATH."; exit 1; }
	@go version | awk '{ \
		gsub(/^go/, "", $$3); \
		split($$3, v, "."); \
		major = v[1] + 0; \
		minor = v[2] + 0; \
		if (major < 1 || (major == 1 && minor < 22)) { \
			printf "Error: Go >= 1.22 is required, found %s\n", $$3; \
			exit 1; \
		} \
	}'

check-fe:
	@command -v npm >/dev/null 2>&1 || { echo "Error: 'npm' is not installed or not in PATH."; exit 1; }
	@test -f frontend/package.json || { echo "Error: frontend/package.json not found. Run 'npm create vite@latest frontend -- --template vanilla-ts'."; exit 1; }
	@test -d frontend/node_modules || { echo "Error: frontend/node_modules not found. Run 'cd frontend && npm install'."; exit 1; }
	@test -x frontend/node_modules/.bin/vite || { echo "Error: 'vite' is not executable in frontend/node_modules/.bin/vite."; exit 1; }
	@grep -q '"vite"' frontend/package.json || { echo "Error: 'vite' is missing in frontend/package.json."; exit 1; }
	@grep -q '"typescript"' frontend/package.json || { echo "Error: 'typescript' is missing in frontend/package.json (expected vanilla-ts template)."; exit 1; }

backend: check-go
	cd backend && AS_OF=$(AS_OF) PORT=$(PORT) go run ./cmd

frontend: check-fe
	cd frontend && npm run dev

test: check-go
	cd backend && AS_OF=$(AS_OF) go test -v ./...

debug: check-go
	@mkdir -p backend/bin
	cd backend && AS_OF=$(AS_OF) PORT=$(PORT) dlv debug ./cmd \
		--headless \
		--listen=$(DLV_ADDR) \
		--accept-multiclient \
		--api-version=2 \
		--log \
		--output=bin/device-portal-debug

dev: check-go check-fe
	@trap 'kill 0' EXIT; \
	$(MAKE) backend & \
	$(MAKE) frontend & \
	wait

clean:
	rm -rf backend/bin
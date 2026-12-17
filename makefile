SHELL := /bin/bash

AS_OF ?= 2026-10-21
PORT ?= 8080
DLV_ADDR ?= :2345
DEBUG_BIN := backend/bin/device-portal-debug

.PHONY: help dev backend frontend test debug clean

help:
	@echo "Available targets for GlobantDevicePortal:"
	@echo "  make dev       - Start backend and frontend (when frontend/package.json exists)"
	@echo "  make backend   - Run Go server (AS_OF=$(AS_OF) PORT=$(PORT))"
	@echo "  make frontend  - Run React/Vite dev server"
	@echo "  make test      - Run Go backend tests"
	@echo "  make debug     - Start Go backend under Delve on $(DLV_ADDR) for GoLand remote debug"
	@echo "  make clean     - Remove build artifacts"

backend:
	cd backend && AS_OF=$(AS_OF) PORT=$(PORT) go run ./cmd

frontend:
	@if [ -f frontend/package.json ]; then \
		cd frontend && npm run dev; \
	else \
		echo "Frontend not initialized yet (planned for FE-01)."; \
	fi

test:
	cd backend && AS_OF=$(AS_OF) go test -v ./...

debug:
	@mkdir -p backend/bin
	cd backend && AS_OF=$(AS_OF) PORT=$(PORT) dlv debug ./cmd \
		--headless \
		--listen=$(DLV_ADDR) \
		--accept-multiclient \
		--api-version=2 \
		--log \
		--output=bin/device-portal-debug

dev:
	@trap 'kill 0' EXIT; \
	$(MAKE) backend & \
	if [ -f frontend/package.json ]; then \
		$(MAKE) frontend & \
	fi; \
	wait

clean:
	rm -rf backend/bin
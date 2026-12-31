# Suzuka local development & build tasks
# Usage: make help

DEV_PORT ?= 23002
DEV_DATA_DIR ?= $(HOME)/.suzuka-dev

.DEFAULT_GOAL := help

.PHONY: help dev dev-isolated dev-server build build-server build-web package android android-build ios check test typecheck clean-dev-data

help: ## Show available make targets
	@awk 'BEGIN {FS = ":.*##"; printf "Usage:\n  make \033[36m<target>\033[0m\n\nTargets:\n"} /^[a-zA-Z0-9_-]+:.*?##/ { printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

dev: ## Start desktop app (Go + MyGo) with default env
	pnpm dev

dev-isolated: ## Start desktop app with isolated port & data dir (avoids conflict with Alma)
	ALMA_PORT=$(DEV_PORT) PORT=$(DEV_PORT) ALMA_DATA_DIR=$(DEV_DATA_DIR) pnpm dev

dev-server: ## Build and start backend server with isolated port & data dir
	pnpm build:server
	ALMA_PORT=$(DEV_PORT) PORT=$(DEV_PORT) ALMA_DATA_DIR=$(DEV_DATA_DIR) pnpm serve

build-server: ## Build backend server (bin/server.mjs)
	pnpm build:server

build-web: ## Build Web (WASM) UI
	pnpm build:web

build: ## Build backend server and desktop binary
	pnpm build

package: ## Build backend and package desktop app (.app)
	pnpm package

android: ## Build and install Android debug APK to emulator/device
	cd android-native && ./gradlew :app:installDebug

android-build: ## Assemble Android debug APK without installing
	cd android-native && ./gradlew :app:assembleDebug

ios: ## Open iOS Xcode project
	open ios-native/Alma.xcodeproj

typecheck: ## Run TypeScript typecheck
	pnpm typecheck

test: ## Run Go desktop tests
	cd desktop-native && go test ./...

check: typecheck test ## Run typecheck and Go tests

clean-dev-data: ## Remove isolated local dev data directory ($(DEV_DATA_DIR))
	rm -rf "$(DEV_DATA_DIR)"

#!/bin/sh
# Copies shared/locales into the native build (go:embed
# cannot reach outside the module). i18n_test.go fails while they differ.
set -eu
cd "$(dirname "$0")/.."
cp ../../packages/shared/src/locales/en.json ../../packages/shared/src/locales/ja.json ../../packages/shared/src/locales/zh.json ../../packages/shared/src/locales/ru.json internal/i18n/locales/

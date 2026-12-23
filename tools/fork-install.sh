#!/usr/bin/env bash
# Build the fork and install it as ~/.local/bin/micro (shadows brew's micro).
set -euo pipefail
cd "$(dirname "$0")/.."
make build
install -Dm755 micro "$HOME/.local/bin/micro"
"$HOME/.local/bin/micro" -version

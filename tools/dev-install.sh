#!/usr/bin/env bash
# Build this development worktree and install it as ~/.local/bin/micro-dev.
# Leaves the stable fork's ~/.local/bin/micro untouched.
set -euo pipefail
cd "$(dirname "$0")/.."
make build
install -Dm755 micro "$HOME/.local/bin/micro-dev"
"$HOME/.local/bin/micro-dev" -version

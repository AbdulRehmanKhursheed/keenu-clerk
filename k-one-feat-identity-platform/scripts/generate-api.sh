#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../backend"
goctl api go -api api/api.api -dir . --style goZero
echo "API code regenerated."

#!/usr/bin/env bash
set -euo pipefail

scenario="${1:-}"
if [ -z "$scenario" ]; then
  echo "usage: $0 <smoke|steady|capacity|spike|endurance> [extra k6 args]" >&2
  exit 2
fi
shift || true

case "$scenario" in
  smoke|steady|capacity|spike|endurance)
    script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
    script="$script_dir/$scenario.js"
    ;;
  *)
    echo "unknown stress scenario: $scenario" >&2
    exit 2
    ;;
esac

if ! command -v k6 >/dev/null 2>&1; then
  echo "k6 was not found in PATH" >&2
  exit 127
fi

base_url="${BASE_URL:-http://localhost:8080}"
results_dir="${RESULTS_DIR:-stress/results}"
mkdir -p "$results_dir"

timestamp="$(date +%Y%m%d-%H%M%S)"
summary="$results_dir/${scenario}-${timestamp}.json"

echo "scenario: $scenario"
echo "base_url: $base_url"
echo "summary:  $summary"

k6 run \
  --env "BASE_URL=$base_url" \
  --summary-export "$summary" \
  "$script" \
  "$@"

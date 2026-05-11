#!/bin/bash

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

cd "$PROJECT_ROOT"

echo "========================================"
echo "Checking migration and model consistency"
echo "========================================"
echo ""

SERVICE=${1:-all}

if [ ! -f "$SCRIPT_DIR/check-migration-consistency.go" ]; then
    echo "Error: check-migration-consistency.go not found in $SCRIPT_DIR"
    exit 1
fi

go run "$SCRIPT_DIR/check-migration-consistency.go" -service="$SERVICE" "${@:2}"

EXIT_CODE=$?

if [ $EXIT_CODE -eq 0 ]; then
    echo ""
    echo "========================================"
    echo "SUCCESS: All consistency checks passed!"
    echo "========================================"
else
    echo ""
    echo "========================================"
    echo "FAILED: Some consistency checks failed!"
    echo "========================================"
    echo ""
    echo "Please fix the issues before committing changes."
    exit $EXIT_CODE
fi

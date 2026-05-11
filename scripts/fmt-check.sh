#!/bin/bash

set -e

readonly service="$1"

if [ "$service" = "pkg" ]; then
    cd "./internal/pkg"
elif [ -n "$service" ]; then
    cd "./internal/services/$service"
fi

echo "Running gofmt check for $service..."

GOFMT_OUTPUT=$(gofmt -l .)

if [ -n "$GOFMT_OUTPUT" ]; then
    echo "ERROR: Following files need formatting (run 'make format' to fix):"
    echo "$GOFMT_OUTPUT"
    exit 1
fi

echo "gofmt check passed for $service."

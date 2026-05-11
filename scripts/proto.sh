#!/bin/bash

set -e

export PATH="$HOME/go/bin:$PATH"

readonly service="$1"
readonly catalogService="catalogwriteservice"
readonly orderService="orderservice"

readonly catalogProtoDir="api/protobuf/$catalogService"
readonly catalogOutDir="./internal/services/$catalogService/internal/shared/grpc/genproto"
readonly ordersOutDir="./internal/services/$orderService/internal/shared/grpc/genproto"
readonly catalogSyncDir="$ordersOutDir/products"

check_catalog_sync_exists() {
    if [ ! -d "$catalogSyncDir" ]; then
        echo "ERROR: Catalog proto sync directory not found: $catalogSyncDir"
        echo "Please run 'make proto' or './scripts/proto.sh catalogwriteservice' first to generate and sync catalog proto code."
        exit 1
    fi

    local fileCount
    fileCount=$(find "$catalogSyncDir" -name "*.go" -type f | wc -l)
    if [ "$fileCount" -eq 0 ]; then
        echo "ERROR: No .go files found in catalog proto sync directory: $catalogSyncDir"
        echo "Please run 'make proto' or './scripts/proto.sh catalogwriteservice' first to generate and sync catalog proto code."
        exit 1
    fi

    local hasContent=false
    for f in "$catalogSyncDir"/*.go; do
        if [ -s "$f" ]; then
            hasContent=true
            break
        fi
    done

    if [ "$hasContent" = false ]; then
        echo "ERROR: All .go files in catalog proto sync directory are empty: $catalogSyncDir"
        echo "Please run 'make proto' or './scripts/proto.sh catalogwriteservice' first to generate and sync catalog proto code."
        exit 1
    fi
}

generate_for_service() {
    local svc="$1"
    local outPath

    if [ "$svc" = "$catalogService" ]; then
        outPath="$catalogOutDir"
    elif [ "$svc" = "$orderService" ]; then
        outPath="$ordersOutDir"
    else
        echo "Unknown service: $svc"
        exit 1
    fi

    echo "Generating proto for $svc..."

    mkdir -p "$outPath"

    protoc \
      --proto_path="api/protobuf/$svc" \
      --proto_path="third_party/proto" \
      --go_out="$outPath" \
      --go_opt=paths=source_relative \
      --go-grpc_out="$outPath" \
      --go-grpc_opt=paths=source_relative \
      --go-grpc_opt=require_unimplemented_servers=false \
        "api/protobuf/$svc"/*.proto
}

sync_catalog_to_orders() {
    echo "Syncing catalog proto generated code to orderservice..."

    rm -rf "$catalogSyncDir"
    mkdir -p "$catalogSyncDir"

    cp "$catalogOutDir"/*.go "$catalogSyncDir/"

    echo "Catalog proto code synced to $catalogSyncDir"
}

if [ -z "$service" ]; then
    echo "Service name is required"
    exit 1
fi

if [ "$service" = "all" ]; then
    generate_for_service "$catalogService"
    sync_catalog_to_orders
    generate_for_service "$orderService"
elif [ "$service" = "$catalogService" ]; then
    generate_for_service "$catalogService"
    sync_catalog_to_orders
elif [ "$service" = "$orderService" ]; then
    check_catalog_sync_exists
    generate_for_service "$orderService"
else
    echo "Unknown service: $service"
    exit 1
fi

echo "Proto generation completed successfully for $service"

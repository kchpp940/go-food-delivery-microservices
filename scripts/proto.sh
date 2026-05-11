#!/bin/bash

# In a bash script, set -e is a command that enables the "exit immediately" option. When this option is set, the script will terminate immediately if any command within the script exits with a non-zero status (indicating an error).
set -e

readonly service="$1"
readonly outPath="./internal/services/$service/internal/shared/grpc/genproto"

check_dependencies() {
  if [ "$service" = "orderservice" ]; then
    local products_pb="./internal/services/catalogwriteservice/internal/shared/grpc/genproto/products.pb.go"
    local products_grpc_pb="./internal/services/catalogwriteservice/internal/shared/grpc/genproto/products_grpc.pb.go"

    if [ ! -f "$products_pb" ] || [ ! -f "$products_grpc_pb" ]; then
      echo "Error: catalogwriteservice proto files not found. Please run 'make proto' or generate catalogwriteservice first." >&2
      echo "Missing files:" >&2
      [ ! -f "$products_pb" ] && echo "  - $products_pb" >&2
      [ ! -f "$products_grpc_pb" ] && echo "  - $products_grpc_pb" >&2
      exit 1
    fi
  fi
}

sync_products_to_orderservice() {
  if [ "$service" = "catalogwriteservice" ]; then
    local source_path="./internal/services/catalogwriteservice/internal/shared/grpc/genproto"
    local target_path="./internal/services/orderservice/internal/shared/grpc/genproto/products"

    mkdir -p "$target_path"

    if [ -f "$source_path/products.pb.go" ]; then
      cp "$source_path/products.pb.go" "$target_path/products.pb.go"
      echo "Synced: $source_path/products.pb.go -> $target_path/products.pb.go"
    fi

    if [ -f "$source_path/products_grpc.pb.go" ]; then
      cp "$source_path/products_grpc.pb.go" "$target_path/products_grpc.pb.go"
      echo "Synced: $source_path/products_grpc.pb.go -> $target_path/products_grpc.pb.go"
    fi
  fi
}

check_dependencies

mkdir -p "$outPath"

# https://stackoverflow.com/questions/13616033/install-protocol-buffers-on-windows
# https://dev.to/techschoolguru/how-to-define-a-protobuf-message-and-generate-go-code-4g4e
protoc \
  --proto_path="api/protobuf/$service" \
  --go_out="$outPath" \
  --go-grpc_out="$outPath" \
  --go-grpc_opt=require_unimplemented_servers=false \
    api/protobuf/$service/*.proto

sync_products_to_orderservice

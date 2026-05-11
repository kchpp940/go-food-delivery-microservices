#!/bin/bash

set -e

readonly service="$1"
readonly protoDir="./api/protobuf/$service"
readonly genDir="./internal/services/$service/internal/shared/grpc/genproto"
readonly PROTOC_GEN_GO_VERSION="v1.31.0"
readonly PROTOC_GEN_GO_GRPC_VERSION="v1.2.0"

if command -v go &> /dev/null; then
    export PATH="$PATH:$(go env GOPATH)/bin"
fi

echo "Checking proto generation consistency for $service..."

if ! command -v protoc &> /dev/null; then
    echo "ERROR: protoc not found in PATH"
    echo "Please install protobuf-compiler first"
    exit 1
fi

check_protoc_plugin_version() {
    local plugin="$1"
    local expected_version="$2"
    local install_cmd="$3"
    
    if ! command -v "$plugin" &> /dev/null; then
        echo "ERROR: $plugin not found in PATH"
        echo "Run: $install_cmd"
        exit 1
    fi
    
    local version_output
    version_output=$("$plugin" --version 2>&1 || true)
    
    local expected_version_stripped="${expected_version#v}"
    local expected_version_with_v="v${expected_version_stripped}"
    
    if [[ "$version_output" == *"$expected_version_stripped"* ]] || [[ "$version_output" == *"$expected_version_with_v"* ]]; then
        return 0
    fi
    
    local version_line
    version_line=$(echo "$version_output" | head -1)
    
    echo "ERROR: $plugin version mismatch"
    echo "Expected: $expected_version"
    echo "Found: $version_line"
    echo ""
    echo "Please install the correct version:"
    echo "  $install_cmd"
    exit 1
}

check_protoc_plugin_version \
    "protoc-gen-go" \
    "$PROTOC_GEN_GO_VERSION" \
    "go install google.golang.org/protobuf/cmd/protoc-gen-go@$PROTOC_GEN_GO_VERSION"

check_protoc_plugin_version \
    "protoc-gen-go-grpc" \
    "$PROTOC_GEN_GO_GRPC_VERSION" \
    "go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@$PROTOC_GEN_GO_GRPC_VERSION"

if [ ! -d "$protoDir" ]; then
    echo "ERROR: Proto directory not found: $protoDir"
    exit 1
fi

if [ ! -d "$genDir" ]; then
    echo "ERROR: Generated proto directory not found: $genDir"
    echo "Run 'make proto' to generate proto files first."
    exit 1
fi

readonly tmpDir=$(mktemp -d)
readonly currentDir=$(pwd)

cleanup() {
    rm -rf "$tmpDir"
}
trap cleanup EXIT

cd "$currentDir"

echo "Regenerating proto files in temporary directory for comparison..."
if ! protoc \
  --proto_path="$protoDir" \
  --go_out="$tmpDir" \
  --go-grpc_out="$tmpDir" \
  --go-grpc_opt=require_unimplemented_servers=false \
  "$protoDir"/*.proto 2>&1; then
    echo "ERROR: Failed to regenerate proto files"
    exit 1
fi

echo "Comparing generated files with committed files..."

HAS_DIFF=false
for protoFile in "$protoDir"/*.proto; do
    if [ -f "$protoFile" ]; then
        baseName=$(basename "$protoFile" .proto)
        
        pbFile="${baseName}.pb.go"
        grpcFile="${baseName}_grpc.pb.go"
        
        for genFile in "$pbFile" "$grpcFile"; do
            committedFile="$genDir/$genFile"
            tempFile="$tmpDir/$genFile"
            
            if [ ! -f "$committedFile" ]; then
                echo "ERROR: Missing committed file: $committedFile"
                echo "Run 'make proto' to regenerate proto files."
                HAS_DIFF=true
                continue
            fi
            
            if [ ! -f "$tempFile" ]; then
                echo "ERROR: Missing generated file: $tempFile"
                HAS_DIFF=true
                continue
            fi
            
            if ! diff -q "$committedFile" "$tempFile" > /dev/null 2>&1; then
                echo "ERROR: Mismatch detected in $genFile"
                echo "Proto file: $protoFile"
                echo "Committed file differs from regenerated file."
                echo "Run 'make proto' to regenerate and commit the changes."
                echo ""
                echo "Diff:"
                diff "$committedFile" "$tempFile" || true
                HAS_DIFF=true
            fi
        done
    fi
done

if [ "$HAS_DIFF" = true ]; then
    echo ""
    echo "================================================"
    echo "PROTO GENERATION CHECK FAILED!"
    echo "Generated proto files are out of sync with"
    echo "proto definitions. Please run 'make proto' and"
    echo "commit the generated files."
    echo "================================================"
    exit 1
fi

echo "Proto generation check passed for $service."

#!/bin/bash

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

print_success() {
    echo -e "${GREEN}✓ $1${NC}"
}

print_error() {
    echo -e "${RED}✗ $1${NC}"
}

print_info() {
    echo -e "${YELLOW}$1${NC}"
}

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$PROJECT_ROOT"

CATALOG_PROTO_DIR="./internal/services/catalogwriteservice/internal/shared/grpc/genproto"
ORDER_PROTO_DIR="./internal/services/orderservice/internal/shared/grpc/genproto"
ORDER_PRODUCTS_DIR="$ORDER_PROTO_DIR/products"

backup_files() {
    print_info "Backing up existing proto files..."
    if [ -d "$CATALOG_PROTO_DIR" ]; then
        cp -r "$CATALOG_PROTO_DIR" "${CATALOG_PROTO_DIR}.bak"
    fi
    if [ -d "$ORDER_PROTO_DIR" ]; then
        cp -r "$ORDER_PROTO_DIR" "${ORDER_PROTO_DIR}.bak"
    fi
}

restore_files() {
    print_info "Restoring original proto files..."
    if [ -d "${CATALOG_PROTO_DIR}.bak" ]; then
        rm -rf "$CATALOG_PROTO_DIR"
        mv "${CATALOG_PROTO_DIR}.bak" "$CATALOG_PROTO_DIR"
    fi
    if [ -d "${ORDER_PROTO_DIR}.bak" ]; then
        rm -rf "$ORDER_PROTO_DIR"
        mv "${ORDER_PROTO_DIR}.bak" "$ORDER_PROTO_DIR"
    fi
}

cleanup_generated() {
    print_info "Cleaning up generated proto files..."
    rm -rf "$CATALOG_PROTO_DIR"
    rm -rf "$ORDER_PROTO_DIR"
}

test_scenario_1() {
    print_info "\n=== Test Scenario 1: make proto generates catalogwriteservice first, then syncs to orderservice ==="
    
    cleanup_generated
    
    print_info "Running 'make proto'..."
    if make proto; then
        print_success "'make proto' executed successfully"
    else
        print_error "'make proto' failed"
        return 1
    fi
    
    if [ -f "$CATALOG_PROTO_DIR/products.pb.go" ] && [ -f "$CATALOG_PROTO_DIR/products_grpc.pb.go" ]; then
        print_success "catalogwriteservice proto files generated"
    else
        print_error "catalogwriteservice proto files not found"
        return 1
    fi
    
    if [ -f "$ORDER_PRODUCTS_DIR/products.pb.go" ] && [ -f "$ORDER_PRODUCTS_DIR/products_grpc.pb.go" ]; then
        print_success "products pb.go files synced to orderservice"
    else
        print_error "products pb.go files not synced to orderservice"
        return 1
    fi
    
    if diff "$CATALOG_PROTO_DIR/products.pb.go" "$ORDER_PRODUCTS_DIR/products.pb.go" > /dev/null 2>&1; then
        print_success "Synced products.pb.go matches source"
    else
        print_error "Synced products.pb.go does not match source"
        return 1
    fi
    
    if diff "$CATALOG_PROTO_DIR/products_grpc.pb.go" "$ORDER_PRODUCTS_DIR/products_grpc.pb.go" > /dev/null 2>&1; then
        print_success "Synced products_grpc.pb.go matches source"
    else
        print_error "Synced products_grpc.pb.go does not match source"
        return 1
    fi
    
    print_success "Test Scenario 1: PASSED"
}

test_scenario_2() {
    print_info "\n=== Test Scenario 2: orderservice proto generation fails when products files are missing ==="
    
    cleanup_generated
    
    print_info "Attempting to generate orderservice proto without catalogwriteservice..."
    if ./scripts/proto.sh orderservice; then
        print_error "orderservice proto generation should have failed but succeeded"
        return 1
    else
        print_success "orderservice proto generation correctly failed when products files are missing"
    fi
    
    print_success "Test Scenario 2: PASSED"
}

test_scenario_3() {
    print_info "\n=== Test Scenario 3: All services compile successfully after proto generation ==="
    
    cleanup_generated
    
    print_info "Running 'make proto'..."
    make proto
    
    print_info "Building all services..."
    if make build; then
        print_success "All services compiled successfully"
    else
        print_error "Build failed"
        return 1
    fi
    
    print_success "Test Scenario 3: PASSED"
}

main() {
    print_info "Starting proto generation and cross-service reference tests..."
    print_info "Project root: $PROJECT_ROOT"
    
    backup_files
    
    local failed=0
    
    if ! test_scenario_1; then
        failed=1
    fi
    
    if ! test_scenario_2; then
        failed=1
    fi
    
    if ! test_scenario_3; then
        failed=1
    fi
    
    restore_files
    
    echo ""
    if [ $failed -eq 0 ]; then
        print_success "========================================"
        print_success "All tests passed!"
        print_success "========================================"
        exit 0
    else
        print_error "========================================"
        print_error "Some tests failed!"
        print_error "========================================"
        exit 1
    fi
}

trap 'restore_files' EXIT

main

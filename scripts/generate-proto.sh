#!/bin/bash

set -e

readonly SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
readonly ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

readonly PROTOC_GEN_GO_VERSION="v1.31.0"
readonly PROTOC_GEN_GO_GRPC_VERSION="v1.2.0"

readonly RED='\033[0;31m'
readonly GREEN='\033[0;32m'
readonly YELLOW='\033[1;33m'
readonly NC='\033[0m'

print_info() {
  echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
  echo -e "${YELLOW}[WARN]${NC} $1"
}

print_error() {
  echo -e "${RED}[ERROR]${NC} $1"
}

add_go_bin_to_path() {
  local go_bin
  go_bin=$(go env GOPATH)/bin
  if [[ ":$PATH:" != *":$go_bin:"* ]]; then
    export PATH="$go_bin:$PATH"
  fi
}

ensure_protoc_installed() {
  add_go_bin_to_path
  
  if ! command -v protoc &> /dev/null; then
    print_error "Protoc 未安装，请先安装 Protocol Buffers 编译器"
    print_info "安装指南: https://grpc.io/docs/protoc-installation/"
    exit 1
  fi
  
  if command -v protoc-gen-go &> /dev/null; then
    print_info "✓ protoc-gen-go 已安装"
  else
    print_warning "  protoc-gen-go 未安装，正在安装版本 ${PROTOC_GEN_GO_VERSION}..."
    go install google.golang.org/protobuf/cmd/protoc-gen-go@${PROTOC_GEN_GO_VERSION}
    add_go_bin_to_path
  fi
  
  if command -v protoc-gen-go-grpc &> /dev/null; then
    print_info "✓ protoc-gen-go-grpc 已安装"
  else
    print_warning "  protoc-gen-go-grpc 未安装，正在安装版本 ${PROTOC_GEN_GO_GRPC_VERSION}..."
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@${PROTOC_GEN_GO_GRPC_VERSION}
    add_go_bin_to_path
  fi
}

generate_service_proto() {
  local service="$1"
  
  print_info "生成 $service Proto 文件..."
  
  local proto_dir="${ROOT_DIR}/api/protobuf/${service}"
  local out_dir="${ROOT_DIR}/internal/services/${service}/internal/shared/grpc/genproto"
  
  if [ ! -d "$proto_dir" ]; then
    print_warning "  Proto 目录不存在: $proto_dir，跳过"
    return 0
  fi
  
  mkdir -p "$out_dir"
  
  print_info "  Proto 目录: $proto_dir"
  print_info "  输出目录: $out_dir"
  
  local proto_files=("$proto_dir"/*.proto)
  if [ ! -e "${proto_files[0]}" ]; then
    print_warning "  未找到 Proto 文件，跳过"
    return 0
  fi
  
  print_info "  找到 Proto 文件:"
  for file in "${proto_files[@]}"; do
    print_info "    - $(basename "$file")"
  done
  
  cd "$ROOT_DIR"
  protoc \
    --proto_path="$proto_dir" \
    --go_out="$out_dir" \
    --go-grpc_out="$out_dir" \
    --go-grpc_opt=require_unimplemented_servers=false \
    "$proto_dir"/*.proto
  
  print_info "✓ $service Proto 文件生成完成"
}

show_usage() {
  echo "用法: $0 [选项]"
  echo "选项:"
  echo "  -h, --help     显示帮助信息"
  echo "  -a, --all      生成所有服务 Proto（默认）"
  echo "  -w, --write    仅生成 catalogwriteservice"
  echo "  -o, --order    仅生成 orderservice"
}

main() {
  local generate_all=true
  local generate_write=false
  local generate_order=false
  
  while [[ $# -gt 0 ]]; do
    case "$1" in
      -h|--help)
        show_usage
        exit 0
        ;;
      -a|--all)
        generate_all=true
        shift
        ;;
      -w|--write)
        generate_all=false
        generate_write=true
        shift
        ;;
      -o|--order)
        generate_all=false
        generate_order=true
        shift
        ;;
      *)
        print_error "未知选项: $1"
        show_usage
        exit 1
        ;;
    esac
  done
  
  echo "========================================"
  echo "  Go Food Delivery - Proto 生成"
  echo "========================================"
  echo ""
  
  ensure_protoc_installed
  echo ""
  
  if [ "$generate_all" = true ] || [ "$generate_write" = true ]; then
    generate_service_proto "catalogwriteservice"
    echo ""
  fi
  
  if [ "$generate_all" = true ] || [ "$generate_order" = true ]; then
    generate_service_proto "orderservice"
    echo ""
  fi
  
  print_info "Proto 生成完成"
}

main "$@"

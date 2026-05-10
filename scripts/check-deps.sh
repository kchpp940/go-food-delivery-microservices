#!/bin/bash

set -e

readonly SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
readonly ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

readonly RED='\033[0;31m'
readonly GREEN='\033[0;32m'
readonly YELLOW='\033[1;33m'
readonly CYAN='\033[0;36m'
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

print_step() {
  echo -e "\n${CYAN}===== $1 =====${NC}"
}

check_command() {
  if command -v "$1" &> /dev/null; then
    return 0
  else
    return 1
  fi
}

check_port() {
  local port="$1"
  if nc -z localhost "$port" 2>/dev/null; then
    return 0
  else
    return 1
  fi
}

add_go_bin_to_path() {
  local go_bin
  go_bin=$(go env GOPATH)/bin
  if [[ ":$PATH:" != *":$go_bin:"* ]]; then
    export PATH="$go_bin:$PATH"
  fi
}

check_docker_available() {
  print_step "检查 Docker"
  
  if check_command docker; then
    print_info "✓ Docker 已安装"
    if docker info &> /dev/null; then
      print_info "✓ Docker 守护进程正在运行"
      return 0
    else
      print_error "✗ Docker 守护进程未运行"
      print_error ""
      print_error "请启动 Docker 后重试:"
      print_error "  - macOS: 打开 Docker Desktop"
      print_error "  - Linux: sudo systemctl start docker"
      return 1
    fi
  else
    print_error "✗ Docker 未安装"
    print_error ""
    print_error "请安装 Docker:"
    print_error "  - 下载地址: https://www.docker.com/get-started"
    return 1
  fi
}

check_docker_compose() {
  if check_command docker-compose; then
    print_info "✓ Docker Compose (V1) 已安装"
    return 0
  elif docker compose version &> /dev/null; then
    print_info "✓ Docker Compose (V2) 已安装"
    return 0
  else
    print_error "✗ Docker Compose 未安装"
    return 1
  fi
}

check_go() {
  print_step "检查 Go"
  
  if check_command go; then
    local go_version
    go_version=$(go version | awk '{print $3}')
    print_info "✓ Go 已安装: $go_version"
    return 0
  else
    print_error "✗ Go 未安装"
    print_error ""
    print_error "请安装 Go (1.21+):"
    print_error "  - 下载地址: https://go.dev/dl/"
    return 1
  fi
}

check_protoc() {
  print_step "检查 Protocol Buffers"
  
  if check_command protoc; then
    print_info "✓ protoc 已安装"
  else
    print_error "✗ protoc 未安装"
    print_error ""
    print_error "请安装 Protocol Buffers 编译器:"
    print_error "  - macOS: brew install protobuf"
    print_error "  - Linux: apt install protobuf-compiler 或 yum install protobuf-compiler"
    print_error "  - 下载地址: https://github.com/protocolbuffers/protobuf/releases"
    return 1
  fi
  
  add_go_bin_to_path
  
  if check_command protoc-gen-go; then
    print_info "✓ protoc-gen-go 已安装"
  else
    print_warning "  protoc-gen-go 未安装，将自动安装"
    go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.31.0
    add_go_bin_to_path
    if check_command protoc-gen-go; then
      print_info "✓ protoc-gen-go 安装成功"
    else
      print_error "✗ protoc-gen-go 安装失败"
      return 1
    fi
  fi
  
  if check_command protoc-gen-go-grpc; then
    print_info "✓ protoc-gen-go-grpc 已安装"
  else
    print_warning "  protoc-gen-go-grpc 未安装，将自动安装"
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.2.0
    add_go_bin_to_path
    if check_command protoc-gen-go-grpc; then
      print_info "✓ protoc-gen-go-grpc 安装成功"
    else
      print_error "✗ protoc-gen-go-grpc 安装失败"
      return 1
    fi
  fi
  
  return 0
}

check_goose() {
  print_step "检查 Goose 迁移工具"
  
  add_go_bin_to_path
  
  if check_command goose; then
    print_info "✓ Goose 已安装"
    return 0
  else
    print_warning "  Goose 未安装，将自动安装"
    go install github.com/pressly/goose/v3/cmd/goose@latest
    add_go_bin_to_path
    if check_command goose; then
      print_info "✓ Goose 安装成功"
      return 0
    else
      print_error "✗ Goose 安装失败"
      return 1
    fi
  fi
}

check_infrastructure_ports() {
  print_step "检查基础设施端口"
  
  local all_available=true
  local missing_services=()
  
  local services=(
    "PostgreSQL:5432"
    "MongoDB:27017"
    "Redis:6379"
    "RabbitMQ:5672"
    "EventStoreDB:2113"
    "Elasticsearch:9200"
  )
  
  for service_info in "${services[@]}"; do
    local name="${service_info%%:*}"
    local port="${service_info##*:}"
    
    if check_port "$port"; then
      print_info "✓ $name (端口 $port)"
    else
      print_warning "  $name (端口 $port) - 未运行"
      all_available=false
      missing_services+=("$name")
    fi
  done
  
  echo ""
  
  if [ "$all_available" = false ]; then
    print_warning "以下基础设施服务未运行:"
    for service in "${missing_services[@]}"; do
      print_warning "  - $service"
    done
    print_warning ""
    print_warning "请运行以下命令启动基础设施:"
    print_warning "  make start-infra"
    print_warning ""
    print_warning "或者手动启动对应服务"
    return 1
  fi
  
  return 0
}

check_service_ports() {
  print_step "检查服务端口可用性"
  
  local ports=(
    "7000:catalogwriteservice (HTTP)"
    "6003:catalogwriteservice (gRPC)"
    "7001:catalogreadservice (HTTP)"
    "6004:catalogreadservice (gRPC)"
    "8000:orderservice (HTTP)"
    "6005:orderservice (gRPC)"
  )
  
  local any_in_use=false
  
  for port_info in "${ports[@]}"; do
    local port="${port_info%%:*}"
    local name="${port_info##*:}"
    
    if check_port "$port"; then
      print_warning "  $name - 端口 $port 已被占用"
      any_in_use=true
    else
      print_info "✓ $name - 端口 $port 可用"
    fi
  done
  
  if [ "$any_in_use" = true ]; then
    print_warning ""
    print_warning "部分端口已被占用，可能会导致服务启动失败"
  fi
}

check_service_dependencies() {
  print_step "检查服务依赖"
  
  local services=(
    "catalogwriteservice:PostgreSQL RabbitMQ Jaeger Tempo"
    "catalogreadservice:MongoDB Redis RabbitMQ Jaeger Tempo Elasticsearch"
    "orderservice:MongoDB EventStoreDB RabbitMQ Jaeger"
  )
  
  for service_info in "${services[@]}"; do
    local service_name="${service_info%%:*}"
    local deps="${service_info##*:}"
    
    print_info ""
    print_info "$service_name 依赖:"
    
    for dep in $deps; do
      local port=""
      case "$dep" in
        PostgreSQL) port="5432" ;;
        MongoDB) port="27017" ;;
        Redis) port="6379" ;;
        RabbitMQ) port="5672" ;;
        EventStoreDB) port="2113" ;;
        Elasticsearch) port="9200" ;;
        Jaeger) port="4320" ;;
        Tempo) port="4322" ;;
        *) port="" ;;
      esac
      
      if [ -n "$port" ]; then
        if check_port "$port"; then
          print_info "  ✓ $dep"
        else
          print_warning "  ✗ $dep (未运行)"
        fi
      else
        print_info "  - $dep"
      fi
    done
  done
}

show_usage() {
  echo "用法: $0 [选项]"
  echo "选项:"
  echo "  -h, --help         显示帮助信息"
  echo "  -a, --all          检查所有依赖（默认）"
  echo "  -i, --infra        仅检查基础设施"
  echo "  -s, --services     仅检查服务端口"
  echo "  -d, --deps         检查服务依赖关系"
  echo "  -q, --quick        快速检查（不检查基础设施端口）"
}

main() {
  local check_all=true
  local check_infra=false
  local check_services=false
  local check_deps=false
  local quick_mode=false
  local exit_on_error=false
  
  while [[ $# -gt 0 ]]; do
    case "$1" in
      -h|--help)
        show_usage
        exit 0
        ;;
      -a|--all)
        check_all=true
        shift
        ;;
      -i|--infra)
        check_all=false
        check_infra=true
        shift
        ;;
      -s|--services)
        check_all=false
        check_services=true
        shift
        ;;
      -d|--deps)
        check_all=false
        check_deps=true
        shift
        ;;
      -q|--quick)
        quick_mode=true
        shift
        ;;
      *)
        print_error "未知选项: $1"
        show_usage
        exit 1
        ;;
    esac
  done
  
  echo "╔════════════════════════════════════════════════════════════╗"
  echo "║       Go Food Delivery - 依赖检查工具                     ║"
  echo "╚════════════════════════════════════════════════════════════╝"
  echo ""
  
  local error_count=0
  
  if [ "$check_all" = true ] || [ "$check_infra" = true ] || [ "$check_deps" = true ]; then
    if ! check_docker_available; then
      ((error_count++))
    fi
    
    if ! check_docker_compose; then
      ((error_count++))
    fi
    
    if ! check_go; then
      ((error_count++))
    fi
    
    if ! check_protoc; then
      ((error_count++))
    fi
    
    if ! check_goose; then
      ((error_count++))
    fi
    
    if [ "$quick_mode" = false ]; then
      check_infrastructure_ports || true
    fi
  fi
  
  if [ "$check_all" = true ] || [ "$check_services" = true ]; then
    check_service_ports
  fi
  
  if [ "$check_all" = true ] || [ "$check_deps" = true ]; then
    check_service_dependencies
  fi
  
  echo ""
  echo "╔════════════════════════════════════════════════════════════╗"
  
  if [ $error_count -eq 0 ]; then
    echo "║  ${GREEN}✓ 所有必需依赖检查通过${NC}                                 ║"
    echo "╚════════════════════════════════════════════════════════════╝"
    echo ""
    print_info "下一步操作:"
    print_info "  1. 启动基础设施: make start-infra"
    print_info "  2. 生成 Proto: make generate-proto"
    print_info "  3. 数据库迁移: make migrate"
    print_info "  4. 启动服务: make start-services"
    print_info ""
    print_info "或者一键启动: make start"
    exit 0
  else
    echo "║  ${RED}✗ 发现 $error_count 个依赖问题${NC}                           ║"
    echo "╚════════════════════════════════════════════════════════════╝"
    echo ""
    print_error "请先修复上述问题后再继续"
    exit 1
  fi
}

main "$@"

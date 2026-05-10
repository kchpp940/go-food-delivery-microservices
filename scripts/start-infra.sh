#!/bin/bash

set -e

readonly SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
readonly ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
readonly INFRA_COMPOSE_FILE="${ROOT_DIR}/deployments/docker-compose/docker-compose.infrastructure.yaml"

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

wait_for_service() {
  local service_name="$1"
  local host="$2"
  local port="$3"
  local max_attempts="${4:-60}"
  local sleep_time="${5:-2}"
  
  print_info "等待 $service_name 就绪 (端口: $port)..."
  
  for i in $(seq 1 "$max_attempts"); do
    if nc -z "$host" "$port" 2>/dev/null; then
      print_info "✓ $service_name 已就绪 (尝试次数: $i)"
      return 0
    fi
    sleep "$sleep_time"
  done
  
  print_error "✗ $service_name 启动超时 (端口: $port)"
  return 1
}

start_infrastructure() {
  print_info "启动基础设施服务..."
  print_info "使用 Docker Compose 文件: $INFRA_COMPOSE_FILE"
  
  if command -v docker-compose &> /dev/null; then
    docker-compose -f "$INFRA_COMPOSE_FILE" up --build -d
  else
    docker compose -f "$INFRA_COMPOSE_FILE" up --build -d
  fi
  
  print_info "基础设施服务正在启动..."
}

wait_for_infrastructure() {
  print_info "等待基础设施服务就绪..."
  echo ""
  
  local services=(
    "PostgreSQL:localhost:5432"
    "MongoDB:localhost:27017"
    "Redis:localhost:6379"
    "RabbitMQ:localhost:5672"
    "EventStoreDB:localhost:2113"
    "Jaeger:localhost:4320"
    "Tempo:localhost:4322"
  )
  
  for service_info in "${services[@]}"; do
    local name="${service_info%%:*}"
    local rest="${service_info#*:}"
    local host="${rest%%:*}"
    local port="${rest##*:}"
    
    if ! wait_for_service "$name" "$host" "$port"; then
      print_warning "  $name 未完全就绪，但继续执行..."
    fi
    echo ""
  done
  
  print_info "RabbitMQ Management UI: http://localhost:15672 (guest/guest)"
  print_info "Jaeger UI: http://localhost:16686"
  print_info "EventStoreDB UI: http://localhost:2113"
  print_info "MongoDB: mongodb://admin:admin@localhost:27017"
  print_info "PostgreSQL: postgresql://postgres:postgres@localhost:5432"
}

show_status() {
  print_info "基础设施服务状态:"
  
  if command -v docker-compose &> /dev/null; then
    docker-compose -f "$INFRA_COMPOSE_FILE" ps
  else
    docker compose -f "$INFRA_COMPOSE_FILE" ps
  fi
}

show_usage() {
  echo "用法: $0 [选项]"
  echo "选项:"
  echo "  -h, --help     显示帮助信息"
  echo "  -w, --wait     启动后等待所有服务就绪（默认）"
  echo "  -n, --no-wait  仅启动服务，不等待就绪"
  echo "  -s, --status   仅显示服务状态"
}

main() {
  local wait=true
  local status_only=false
  
  while [[ $# -gt 0 ]]; do
    case "$1" in
      -h|--help)
        show_usage
        exit 0
        ;;
      -w|--wait)
        wait=true
        shift
        ;;
      -n|--no-wait)
        wait=false
        shift
        ;;
      -s|--status)
        status_only=true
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
  echo "  Go Food Delivery - 基础设施启动"
  echo "========================================"
  echo ""
  
  if [ "$status_only" = true ]; then
    show_status
    exit 0
  fi
  
  start_infrastructure
  echo ""
  
  if [ "$wait" = true ]; then
    wait_for_infrastructure
    echo ""
  fi
  
  print_info "基础设施启动完成"
}

main "$@"

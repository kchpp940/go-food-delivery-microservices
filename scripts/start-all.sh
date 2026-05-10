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

check_port() {
  local port="$1"
  if nc -z localhost "$port" 2>/dev/null; then
    return 0
  else
    return 1
  fi
}

check_port_available() {
  local port="$1"
  if nc -z localhost "$port" 2>/dev/null; then
    return 1
  else
    return 0
  fi
}

validate_ports() {
  print_step "检查服务端口可用性"
  
  local services=(
    "catalogwriteservice:7000:HTTP"
    "catalogwriteservice:6003:gRPC"
    "catalogreadservice:7001:HTTP"
    "catalogreadservice:6004:gRPC"
    "orderservice:8000:HTTP"
    "orderservice:6005:gRPC"
  )
  
  local all_available=true
  
  for service_info in "${services[@]}"; do
    local name="${service_info%%:*}"
    local rest="${service_info#*:}"
    local port="${rest%%:*}"
    local type="${rest##*:}"
    
    if check_port_available "$port"; then
      print_info "✓ $name $type 端口 $port 可用"
    else
      print_warning "  $name $type 端口 $port 已被占用"
      all_available=false
    fi
  done
  
  if [ "$all_available" = false ]; then
    print_warning "部分端口已被占用，可能会导致服务启动失败"
  fi
}

check_infrastructure() {
  print_step "检查基础设施服务"
  
  local services=(
    "PostgreSQL:5432:catalogwriteservice"
    "RabbitMQ:5672:所有服务"
    "MongoDB:27017:catalogreadservice, orderservice"
    "Redis:6379:catalogreadservice"
    "EventStoreDB:2113:orderservice"
  )
  
  local all_running=true
  local missing_services=()
  
  for service_info in "${services[@]}"; do
    local name="${service_info%%:*}"
    local rest="${service_info#*:}"
    local port="${rest%%:*}"
    local used_by="${rest##*:}"
    
    if check_port "$port"; then
      print_info "✓ $name (端口 $port) - $used_by"
    else
      print_error "  ✗ $name (端口 $port) - 未运行"
      print_error "     需要的服务: $used_by"
      all_running=false
      missing_services+=("$name")
    fi
  done
  
  echo ""
  
  if [ "$all_running" = false ]; then
    print_error "========================================"
    print_error "基础设施检查失败！"
    print_error "========================================"
    print_error ""
    print_error "缺失的服务:"
    for service in "${missing_services[@]}"; do
      print_error "  - $service"
    done
    print_error ""
    print_error "解决方案:"
    print_error "  1. 使用 Docker 启动基础设施:"
    print_error "     make start-infra"
    print_error ""
    print_error "  2. 或手动启动这些服务"
    print_error ""
    print_error "当前状态:"
    print_error "  - Docker: $(command -v docker >/dev/null 2>&1 && echo "已安装" || echo "未安装")"
    print_error "  - PostgreSQL: $(check_port 5432 && echo "运行中" || echo "未运行")"
    print_error "  - RabbitMQ: $(check_port 5672 && echo "运行中" || echo "未运行")"
    print_error "  - MongoDB: $(check_port 27017 && echo "运行中" || echo "未运行")"
    print_error ""
    exit 1
  fi
  
  print_info "✓ 所有必需的基础设施服务已就绪"
}

run_step() {
  local step_name="$1"
  shift
  local command="$*"
  
  print_step "$step_name"
  print_info "执行: $command"
  
  if eval "$command"; then
    print_info "✓ $step_name 完成"
    return 0
  else
    print_error "✗ $step_name 失败"
    return 1
  fi
}

start_service() {
  local service_name="$1"
  local http_port="$2"
  local grpc_port="$3"
  
  print_step "启动 $service_name"
  
  local service_dir="${ROOT_DIR}/internal/services/${service_name}"
  local log_file="${ROOT_DIR}/logs/${service_name}.log"
  
  mkdir -p "${ROOT_DIR}/logs"
  
  print_info "服务目录: $service_dir"
  print_info "日志文件: $log_file"
  print_info "HTTP 端口: $http_port"
  print_info "gRPC 端口: $grpc_port"
  
  cd "$service_dir"
  
  nohup go run "./cmd/app/main.go" > "$log_file" 2>&1 &
  local pid=$!
  
  print_info "服务已启动 (PID: $pid)"
  echo "$pid" > "${ROOT_DIR}/logs/${service_name}.pid"
  
  print_info "等待服务就绪..."
  sleep 5
  
  if nc -z localhost "$http_port" 2>/dev/null; then
    print_info "✓ $service_name HTTP 服务已就绪 (端口: $http_port)"
  else
    print_warning "  $service_name HTTP 服务端口尚未开放，可能还在启动中..."
    print_info "  查看日志: tail -f $log_file"
  fi
  
  return 0
}

stop_services() {
  print_step "停止所有服务"
  
  local services=(
    "catalogwriteservice"
    "catalogreadservice"
    "orderservice"
  )
  
  for service in "${services[@]}"; do
    local pid_file="${ROOT_DIR}/logs/${service}.pid"
    if [ -f "$pid_file" ]; then
      local pid=$(cat "$pid_file")
      if kill -0 "$pid" 2>/dev/null; then
        print_info "停止 $service (PID: $pid)"
        kill "$pid" 2>/dev/null || true
        sleep 2
        if kill -0 "$pid" 2>/dev/null; then
          kill -9 "$pid" 2>/dev/null || true
        fi
      fi
      rm -f "$pid_file"
    else
      print_info "未找到 $service 运行记录"
    fi
  done
  
  print_info "所有服务已停止"
}

show_service_info() {
  print_step "服务访问信息"
  
  echo "
服务访问信息:
───────────────────────────────────────
📦 catalogwriteservice:
   HTTP: http://localhost:7000/api/v1
   gRPC: localhost:6003
   Swagger: http://localhost:7000/swagger/index.html
   
📚 catalogreadservice:
   HTTP: http://localhost:7001/api/v1
   gRPC: localhost:6004
   Swagger: http://localhost:7001/swagger/index.html
   
🛒 orderservice:
   HTTP: http://localhost:8000/api/v1
   gRPC: localhost:6005
   Swagger: http://localhost:8000/swagger/index.html
   
📊 监控工具:
   Prometheus: http://localhost:9090
   Grafana: http://localhost:3000 (admin/admin)
   Jaeger: http://localhost:16686/jaeger/ui
   RabbitMQ: http://localhost:15672 (guest/guest)
   EventStoreDB: http://localhost:2113

📝 日志:
   日志目录: ${ROOT_DIR}/logs/
   查看日志: tail -f logs/<service>.log
───────────────────────────────────────
"
}

show_usage() {
  echo "用法: $0 [选项]"
  echo "选项:"
  echo "  -h, --help         显示帮助信息"
  echo "  -f, --full         完整启动流程（默认）: 依赖检查 -> 启动基础设施 -> Proto 生成 -> 数据库迁移 -> 服务启动"
  echo "  -q, --quick        快速启动（跳过依赖检查和基础设施等待）"
  echo "  -s, --services     仅启动服务（假设基础设施已就绪）"
  echo "  -S, --stop         停止所有服务"
  echo "  -i, --info         显示服务访问信息"
}

main() {
  local full_start=true
  local quick_start=false
  local services_only=false
  local stop_only=false
  local info_only=false
  
  while [[ $# -gt 0 ]]; do
    case "$1" in
      -h|--help)
        show_usage
        exit 0
        ;;
      -f|--full)
        full_start=true
        shift
        ;;
      -q|--quick)
        full_start=false
        quick_start=true
        shift
        ;;
      -s|--services)
        full_start=false
        services_only=true
        shift
        ;;
      -S|--stop)
        stop_only=true
        shift
        ;;
      -i|--info)
        info_only=true
        shift
        ;;
      *)
        print_error "未知选项: $1"
        show_usage
        exit 1
        ;;
    esac
  done
  
  echo "
╔════════════════════════════════════════════════════════════╗
║     Go Food Delivery - 统一启动入口 (v1.0)                ║
╚════════════════════════════════════════════════════════════╝
"
  
  if [ "$info_only" = true ]; then
    show_service_info
    exit 0
  fi
  
  if [ "$stop_only" = true ]; then
    stop_services
    exit 0
  fi
  
  if [ "$full_start" = true ]; then
    run_step "1. 依赖检查" "${SCRIPT_DIR}/check-deps.sh -q"
    
    run_step "2. 启动基础设施" "${SCRIPT_DIR}/start-infra.sh"
    
    check_infrastructure
    
    run_step "3. 生成 Proto 文件" "${SCRIPT_DIR}/generate-proto.sh -a"
    
    run_step "4. 数据库迁移" "${SCRIPT_DIR}/migrate-all.sh -a"
    
    validate_ports
    
    run_step "5. 启动 catalogwriteservice" "start_service catalogwriteservice 7000 6003"
    
    run_step "6. 启动 catalogreadservice" "start_service catalogreadservice 7001 6004"
    
    run_step "7. 启动 orderservice" "start_service orderservice 8000 6005"
    
  elif [ "$quick_start" = true ]; then
    check_infrastructure
    
    run_step "1. 启动基础设施（不等待就绪）" "${SCRIPT_DIR}/start-infra.sh --no-wait"
    
    run_step "2. 生成 Proto 文件" "${SCRIPT_DIR}/generate-proto.sh -a"
    
    run_step "3. 数据库迁移" "${SCRIPT_DIR}/migrate-all.sh -a"
    
    validate_ports
    
    run_step "4. 启动 catalogwriteservice" "start_service catalogwriteservice 7000 6003"
    
    run_step "5. 启动 catalogreadservice" "start_service catalogreadservice 7001 6004"
    
    run_step "6. 启动 orderservice" "start_service orderservice 8000 6005"
    
  elif [ "$services_only" = true ]; then
    check_infrastructure
    
    validate_ports
    
    run_step "1. 生成 Proto 文件" "${SCRIPT_DIR}/generate-proto.sh -a"
    
    run_step "2. 启动 catalogwriteservice" "start_service catalogwriteservice 7000 6003"
    
    run_step "3. 启动 catalogreadservice" "start_service catalogreadservice 7001 6004"
    
    run_step "4. 启动 orderservice" "start_service orderservice 8000 6005"
  fi
  
  show_service_info
  
  print_info "
启动完成！服务正在后台运行。

常用命令:
  停止所有服务: $0 --stop
  查看服务信息: $0 --info
  查看日志: tail -f logs/<service>.log
  监控服务: tail -f logs/*.log
"
}

main "$@"

#!/bin/bash

set -e

readonly SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
readonly ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

readonly RED='\033[0;31m'
readonly GREEN='\033[0;32m'
readonly YELLOW='\033[1;33m'
readonly CYAN='\033[0;36m'
readonly NC='\033[0m'

readonly POSTGRES_HOST="localhost"
readonly POSTGRES_PORT="5432"
readonly POSTGRES_USER="postgres"
readonly POSTGRES_PASSWORD="postgres"
readonly CATALOG_DB_NAME="catalogs_write_service"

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

add_go_bin_to_path() {
  local go_bin
  go_bin=$(go env GOPATH)/bin
  if [[ ":$PATH:" != *":$go_bin:"* ]]; then
    export PATH="$go_bin:$PATH"
  fi
}

ensure_goose_installed() {
  add_go_bin_to_path
  
  if ! command -v goose &> /dev/null; then
    print_warning "Goose 未安装，正在安装..."
    go install github.com/pressly/goose/v3/cmd/goose@latest
    add_go_bin_to_path
    if ! command -v goose &> /dev/null; then
      print_error "Goose 安装失败，请手动安装: go install github.com/pressly/goose/v3/cmd/goose@latest"
      exit 1
    fi
    print_info "✓ Goose 安装完成"
  else
    print_info "✓ Goose 已安装"
  fi
}

check_postgres_available() {
  print_step "检查 PostgreSQL 连接"
  
  if ! command -v psql &> /dev/null; then
    print_warning "psql 未找到，尝试通过端口检查..."
    if ! nc -z "$POSTGRES_HOST" "$POSTGRES_PORT" 2>/dev/null; then
      print_error "PostgreSQL 未运行或端口 $POSTGRES_PORT 不可访问"
      print_error "请启动 PostgreSQL 或运行: make start-infra"
      exit 1
    fi
    print_info "✓ PostgreSQL 端口 $POSTGRES_PORT 可访问"
    return 0
  fi
  
  if ! PGPASSWORD="$POSTGRES_PASSWORD" psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d postgres -c "SELECT 1;" &> /dev/null 2>&1; then
    print_error "无法连接到 PostgreSQL"
    print_error "连接信息: host=$POSTGRES_HOST, port=$POSTGRES_PORT, user=$POSTGRES_USER"
    print_error ""
    print_error "可能的原因:"
    print_error "  1. PostgreSQL 未运行"
    print_error "  2. 用户名/密码不正确"
    print_error "  3. PostgreSQL 配置问题"
    print_error ""
    print_error "解决方案:"
    print_error "  - 使用 Docker: make start-infra"
    print_error "  - 或手动启动本地 PostgreSQL"
    exit 1
  fi
  
  print_info "✓ PostgreSQL 连接成功"
}

check_or_create_postgres_role() {
  print_step "检查 PostgreSQL 角色"
  
  if ! command -v psql &> /dev/null; then
    print_warning "psql 未找到，跳过角色检查（假设角色已存在）"
    return 0
  fi
  
  local role_exists
  role_exists=$(PGPASSWORD="$POSTGRES_PASSWORD" psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d postgres -t -c "SELECT 1 FROM pg_roles WHERE rolname = '$POSTGRES_USER';" 2>/dev/null | tr -d '[:space:]')
  
  if [ "$role_exists" = "1" ]; then
    print_info "✓ 角色 '$POSTGRES_USER' 已存在"
  else
    print_warning "角色 '$POSTGRES_USER' 不存在，正在创建..."
    
    if PGPASSWORD="$POSTGRES_PASSWORD" psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d postgres -c "CREATE ROLE $POSTGRES_USER LOGIN PASSWORD '$POSTGRES_PASSWORD';" 2>/dev/null; then
      print_info "✓ 角色 '$POSTGRES_USER' 创建成功"
    else
      print_warning "无法创建角色，可能需要用超级用户权限手动创建:"
      print_warning "  psql -c \"CREATE ROLE $POSTGRES_USER LOGIN PASSWORD '$POSTGRES_PASSWORD';\""
    fi
  fi
}

check_or_create_database() {
  print_step "检查数据库"
  
  if ! command -v psql &> /dev/null; then
    print_warning "psql 未找到，跳过数据库检查（假设数据库已存在）"
    return 0
  fi
  
  local db_exists
  db_exists=$(PGPASSWORD="$POSTGRES_PASSWORD" psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d postgres -t -c "SELECT 1 FROM pg_database WHERE datname = '$CATALOG_DB_NAME';" 2>/dev/null | tr -d '[:space:]')
  
  if [ "$db_exists" = "1" ]; then
    print_info "✓ 数据库 '$CATALOG_DB_NAME' 已存在"
  else
    print_info "数据库 '$CATALOG_DB_NAME' 不存在，正在创建..."
    
    if PGPASSWORD="$POSTGRES_PASSWORD" psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d postgres -c "CREATE DATABASE $CATALOG_DB_NAME OWNER $POSTGRES_USER;" 2>/dev/null; then
      print_info "✓ 数据库 '$CATALOG_DB_NAME' 创建成功"
    else
      print_error "无法创建数据库 '$CATALOG_DB_NAME'"
      print_error "请手动创建:"
      print_error "  psql -c \"CREATE DATABASE $CATALOG_DB_NAME OWNER $POSTGRES_USER;\""
      exit 1
    fi
  fi
}

migrate_catalog_write_service() {
  print_step "执行 catalogwriteservice 数据库迁移"
  
  local service_dir="${ROOT_DIR}/internal/services/catalogwriteservice"
  local migrations_dir="${service_dir}/db/migrations/goose-migrate"
  local connection="user=$POSTGRES_USER password=$POSTGRES_PASSWORD dbname=$CATALOG_DB_NAME sslmode=disable host=$POSTGRES_HOST port=$POSTGRES_PORT"
  
  if [ ! -d "$migrations_dir" ]; then
    print_error "迁移目录不存在: $migrations_dir"
    return 1
  fi
  
  print_info "服务目录: $service_dir"
  print_info "迁移目录: $migrations_dir"
  print_info "数据库: $CATALOG_DB_NAME"
  echo ""
  
  cd "$service_dir"
  
  print_info "可用的迁移文件:"
  local migration_files
  migration_files=("$migrations_dir"/*.sql)
  if [ ! -e "${migration_files[0]}" ]; then
    print_warning "  未找到迁移文件"
  else
    for file in "${migration_files[@]}"; do
      print_info "  - $(basename "$file")"
    done
  fi
  echo ""
  
  print_info "执行数据库迁移 (up):"
  if ! goose -s -v -dir "$migrations_dir" postgres "$connection" up; then
    print_error "数据库迁移失败"
    exit 1
  fi
  echo ""
  
  print_info "迁移状态:"
  goose -s -v -dir "$migrations_dir" postgres "$connection" status
  echo ""
  
  print_info "✓ catalogwriteservice 数据库迁移完成"
}

show_usage() {
  echo "用法: $0 [选项]"
  echo "选项:"
  echo "  -h, --help     显示帮助信息"
  echo "  -a, --all      迁移所有服务数据库（默认）"
  echo "  -w, --write    仅迁移 catalogwriteservice"
  echo "  -c, --check    仅检查数据库状态"
}

main() {
  local migrate_all=true
  local migrate_write=false
  local check_only=false
  
  while [[ $# -gt 0 ]]; do
    case "$1" in
      -h|--help)
        show_usage
        exit 0
        ;;
      -a|--all)
        migrate_all=true
        shift
        ;;
      -w|--write)
        migrate_all=false
        migrate_write=true
        shift
        ;;
      -c|--check)
        check_only=true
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
  echo "  Go Food Delivery - 数据库迁移"
  echo "========================================"
  echo ""
  
  ensure_goose_installed
  echo ""
  
  check_postgres_available
  check_or_create_postgres_role
  check_or_create_database
  echo ""
  
  if [ "$check_only" = true ]; then
    print_info "数据库检查完成"
    print_info "角色: $POSTGRES_USER"
    print_info "数据库: $CATALOG_DB_NAME"
    exit 0
  fi
  
  if [ "$migrate_all" = true ] || [ "$migrate_write" = true ]; then
    migrate_catalog_write_service
  fi
  
  echo "========================================"
  print_info "✓ 数据库迁移完成"
  echo "========================================"
}

main "$@"

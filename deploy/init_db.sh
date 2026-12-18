#!/usr/bin/env bash
# 手动初始化控制面系统表（partition_admin）。
# 用法示例：
#   TIDB_HOST=192.168.2.1 TIDB_PORT=4704 TIDB_ROOT_USER=root TIDB_ROOT_PASSWORD=root ./init_db.sh schema.sql
# 说明：平台启动时也会自动执行同样的建表逻辑（CREATE DATABASE/TABLE IF NOT EXISTS）。
set -euo pipefail

SCHEMA_FILE="${1:-$(cd "$(dirname "$0")" && pwd)/schema.sql}"
TIDB_HOST="${TIDB_HOST:-192.168.2.1}"
TIDB_PORT="${TIDB_PORT:-4704}"
TIDB_ROOT_USER="${TIDB_ROOT_USER:-root}"
TIDB_ROOT_PASSWORD="${TIDB_ROOT_PASSWORD:-root}"

if ! command -v mysql >/dev/null 2>&1; then
  echo "未找到 mysql 客户端，请先安装 mysql-client 或使用支持 MySQL 协议的客户端执行 $SCHEMA_FILE" >&2
  exit 1
fi

export MYSQL_PWD="$TIDB_ROOT_PASSWORD"
echo "Initializing control schema on ${TIDB_HOST}:${TIDB_PORT} with file ${SCHEMA_FILE} ..."
mysql -h "$TIDB_HOST" -P "$TIDB_PORT" -u "$TIDB_ROOT_USER" < "$SCHEMA_FILE"
echo "Control schema initialized successfully."

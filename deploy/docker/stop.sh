#!/bin/bash

# 停止开放平台服务。
#
# 用法：
#   ./stop.sh              # 停止全部服务
#   ./stop.sh open_api     # 只停止指定服务

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
COMPOSE_FILE="$SCRIPT_DIR/docker-compose.yaml"

if [ ! -f "$COMPOSE_FILE" ]; then
    echo "❌ 缺少 $COMPOSE_FILE"
    exit 1
fi

cd "$SCRIPT_DIR"

if [ "$#" -eq 0 ]; then
    echo "=== Stopping all open services ==="
    docker compose down --remove-orphans
else
    echo "=== Stopping services: $* ==="
    docker compose stop "$@"
    docker compose rm -f "$@"
fi

# 清理停止的容器（服务均用 host 网络，无需清理 docker 网络）
echo "Cleaning up stopped containers"
docker container prune -f

echo "Open services stopped and cleaned up."

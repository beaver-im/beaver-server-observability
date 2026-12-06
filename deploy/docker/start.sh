#!/bin/bash

# 启动开放平台服务。
#
# 用法：
#   ./start.sh              # 启动根 compose 里的全部服务
#   ./start.sh open_api     # 只启动指定服务
#
# 服务名与 deploy/docker/docker-compose.yaml 的 services 一致。

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
COMPOSE_FILE="$SCRIPT_DIR/docker-compose.yaml"

if [ ! -f "$COMPOSE_FILE" ]; then
    echo "❌ 缺少 $COMPOSE_FILE"
    exit 1
fi

cd "$SCRIPT_DIR"

if [ "$#" -eq 0 ]; then
    echo "=== Stopping existing open services ==="
    docker compose down --remove-orphans || true

    echo "=== Pulling open images ==="
    docker compose pull

    echo "=== Starting all open services ==="
    docker compose up -d
else
    echo "=== Services: $* ==="

    echo "=== Removing selected services ==="
    docker compose rm -f -s "$@" || true

    echo "=== Pulling selected images ==="
    docker compose pull "$@"

    echo "=== Starting selected services ==="
    docker compose up -d "$@"
fi

echo "Pruning unused Docker images"
docker image prune -f

echo "Open services started."

#!/bin/bash

# 把根 docker-compose.yaml 里的所有镜像 tag 更新为指定版本。
#
# 用法：
#   ./update.sh 20241201-143052
#   ./update.sh 3.0.5

set -euo pipefail

# 检查是否传入了版本号参数
if [ -z "${1:-}" ]; then
    echo "Usage: $0 <version>"
    echo "Example: $0 20241201-143052"
    exit 1
fi

VERSION="$1"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
COMPOSE_FILE="$SCRIPT_DIR/docker-compose.yaml"

if [ ! -f "$COMPOSE_FILE" ]; then
    echo "❌ 缺少 $COMPOSE_FILE"
    exit 1
fi

echo "Updating root docker-compose.yaml to version: $VERSION"
echo "Working directory: $SCRIPT_DIR"

# 替换三类常见版本：latest、x.y.z、yyyyMMdd-HHmmss
sed -i "s|:latest|:$VERSION|g" "$COMPOSE_FILE"
sed -i "s|:[0-9]\+\.[0-9]\+\.[0-9]\+|:$VERSION|g" "$COMPOSE_FILE"
sed -i "s|:[0-9]\{8\}-[0-9]\{6\}|:$VERSION|g" "$COMPOSE_FILE"

if grep -q ":$VERSION" "$COMPOSE_FILE"; then
    echo "  ✅ Updated: docker-compose.yaml"
else
    echo "  ❌ Failed to update: docker-compose.yaml"
    exit 1
fi

echo ""
echo "Summary:"
echo "  Updated file: docker-compose.yaml"
echo "  Version set to: $VERSION"

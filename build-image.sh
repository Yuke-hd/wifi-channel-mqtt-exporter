#!/bin/sh

set -eu

image_ref="${1:-wifi-channel-mqtt-exporter:latest}"
project_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)

if ! command -v docker >/dev/null 2>&1; then
    echo "错误: 未找到 docker 命令" >&2
    exit 127
fi

echo "正在构建 ${image_ref} ..."
DOCKER_BUILDKIT=1 docker build --tag "${image_ref}" "${project_dir}"
echo "构建完成: ${image_ref}"

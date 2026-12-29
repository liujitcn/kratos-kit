#!/bin/sh
set -eu

data_directory="${KRATOS_DATA_DIRECTORY:-/app/data}"
web_seed_directory="${KRATOS_WEB_SEED_DIRECTORY:-/opt/kratos/web}"
web_directory="${KRATOS_WEB_DIRECTORY:-/app/web}"
config_seed_directory="${KRATOS_CONFIG_SEED_DIRECTORY:-/opt/kratos/configs}"
config_directory="${KRATOS_CONFIG_DIRECTORY:-/app/configs}"

mkdir -p "$data_directory" "$web_directory"
# 挂载空目录时也能加载三端资源，升级后以新镜像的入口为准。
if [ -d "$web_seed_directory" ]; then
  cp -R "$web_seed_directory"/. "$web_directory"/
fi

mkdir -p "$config_directory"
# 宿主机配置可能只读，已有文件和符号链接都由部署方维护。
if [ -d "$config_seed_directory" ] && [ -w "$config_directory" ]; then
  # 部分平台的 cp -n 跳过已有文件时也会返回失败。
  for config in "$config_seed_directory"/*.yaml; do
    [ -f "$config" ] || continue
    target="$config_directory/${config##*/}"
    if [ ! -e "$target" ] && [ ! -L "$target" ]; then
      cp -n "$config" "$target"
    fi
  done
fi

exec "$@"

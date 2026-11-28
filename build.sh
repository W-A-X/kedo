#!/usr/bin/env bash
# build.bash - 交叉编译 + 打包，支持只构建指定平台
set -euo pipefail

APP="kedo"
OUT_DIR="dist"
BUILD_DIR="build"
ZSTD_LEVEL="${ZSTD_LEVEL:-19}"

# 支持: ./build.bash linux/amd64 darwin/arm64
PLATFORMS=(
  linux/amd64   linux/arm64
  darwin/amd64  darwin/arm64
  windows/amd64 windows/arm64
  freebsd/amd64 freebsd/arm64
  openbsd/amd64 openbsd/arm64
  netbsd/amd64  netbsd/arm64
)
if [ "$#" -gt 0 ]; then
  PLATFORMS=("$@")
fi

need() { command -v "$1" >/dev/null 2>&1 || { echo "错误: 未找到 $1" >&2; exit 1; }; }
need go
need zstd
need tar

bin_name() { [ "$1" = "windows" ] && echo "$APP.exe" || echo "$APP"; }

rm -rf "$BUILD_DIR"
mkdir -p "$BUILD_DIR" "$OUT_DIR"

for p in "${PLATFORMS[@]}"; do
  os="${p%%/*}"
  arch="${p##*/}"
  plat="${os}-${arch}"
  bin="$(bin_name "$os")"

  echo "==> 构建 $plat"
  mkdir -p "$BUILD_DIR/$plat"
  GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 \
    go build -trimpath -ldflags "-s -w" -o "$BUILD_DIR/$plat/$bin" .

  echo "==> 打包 $plat"
  tar -C "$BUILD_DIR/$plat" -cf - "$bin" \
    | zstd -"$ZSTD_LEVEL" -q -o "$OUT_DIR/$APP-$plat.tar.zst"

  # 校验压缩包可正常解出
  zstd -dc "$OUT_DIR/$APP-$plat.tar.zst" | tar -tf - >/dev/null
done

echo "完成，产物在 $OUT_DIR/"
ls -lh "$OUT_DIR"

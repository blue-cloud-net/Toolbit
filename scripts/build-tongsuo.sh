#!/usr/bin/env bash
# 构建并安装铜锁（Tongsuo）。
#
# 用途：本地开发与 CI 共用同一条安装路径，避免「本地能编、CI 编不过」。
# 版本与校验值由调用方传入，脚本本身**不允许**跳过 sha256 校验。
#
# 用法：
#   TONGSUO_VERSION=8.5.0 \
#   TONGSUO_SHA256=<源码包 sha256> \
#   bash scripts/build-tongsuo.sh
#
# 环境变量：
#   TONGSUO_VERSION     版本号（默认 8.5.0）
#   TONGSUO_URL         源码包地址（默认 GitHub 源码归档）
#   TONGSUO_SHA256      源码包 sha256（默认取下方钉住的 8.5.0 值）
#   TONGSUO_HOME        安装前缀（默认 /opt/tongsuo）
#   TONGSUO_LIBDIR_NAME 库目录名（默认 lib64）
#   TONGSUO_BUILD_JOBS  并行编译度（默认 nproc）
#   TONGSUO_BUILD_DIR   编译目录（默认临时目录，退出时清理）
#
# 注意：
#   1. 安装前缀必须是 /opt/tongsuo、库目录必须是 lib64 —— tongsuo-go 的 cgo
#      指令把这两处路径写死了（-I/opt/tongsuo/include、-L/opt/tongsuo/lib64）。
#   2. 需要对 TONGSUO_HOME 的写权限：本地用 sudo 运行，CI runner 有免密 sudo。
#   3. config 显式传 -Wl,-rpath，让 bin/openssl 自带 RUNPATH，
#      不依赖宿主机的系统 OpenSSL（见 deployments/Dockerfile 的同名说明）。
set -euo pipefail

TONGSUO_VERSION=${TONGSUO_VERSION:-8.5.0}
TONGSUO_URL=${TONGSUO_URL:-https://github.com/Tongsuo-Project/Tongsuo/archive/refs/tags/${TONGSUO_VERSION}.tar.gz}
# 换版本时**必须**同步替换这里的校验值（与 deployments/Dockerfile 一致）。
TONGSUO_SHA256=${TONGSUO_SHA256:-505085d457214e5662ea7109c3919fb75f695edf74c91ec6f690da0e58c07dea}
TONGSUO_HOME=${TONGSUO_HOME:-/opt/tongsuo}
TONGSUO_LIBDIR_NAME=${TONGSUO_LIBDIR_NAME:-lib64}
TONGSUO_BUILD_JOBS=${TONGSUO_BUILD_JOBS:-$(nproc 2>/dev/null || echo 4)}
TONGSUO_BUILD_DIR=${TONGSUO_BUILD_DIR:-}

if [ -z "${TONGSUO_SHA256}" ]; then
  echo "错误：TONGSUO_SHA256 为空，不允许跳过校验。" >&2
  exit 1
fi

WORK=""
cleanup() {
  if [ -n "${WORK}" ] && [ -d "${WORK}" ]; then
    rm -rf "${WORK}"
  fi
}
trap cleanup EXIT

if [ -n "${TONGSUO_BUILD_DIR}" ]; then
  WORK="${TONGSUO_BUILD_DIR}"
  mkdir -p "${WORK}/src"
else
  WORK=$(mktemp -d)
  mkdir -p "${WORK}/src"
fi

echo "==> 下载铜锁源码：${TONGSUO_URL}"
curl -fsSL --retry 3 -o "${WORK}/tongsuo.tar.gz" "${TONGSUO_URL}"

if ! echo "${TONGSUO_SHA256}  ${WORK}/tongsuo.tar.gz" | sha256sum -c - >/dev/null 2>&1; then
  echo "错误：源码包 sha256 校验失败（期望 ${TONGSUO_SHA256}）。" >&2
  echo "      请确认 TONGSUO_VERSION 与 TONGSUO_SHA256 是否匹配。" >&2
  exit 1
fi
echo "==> 校验通过（sha256 ${TONGSUO_SHA256}）"

tar -xzf "${WORK}/tongsuo.tar.gz" -C "${WORK}/src" --strip-components=1
rm -f "${WORK}/tongsuo.tar.gz"

cd "${WORK}/src"
echo "==> 配置（prefix=${TONGSUO_HOME} libdir=${TONGSUO_LIBDIR_NAME}）"
./config --prefix="${TONGSUO_HOME}" --libdir="${TONGSUO_LIBDIR_NAME}" shared enable-ntls \
  "-Wl,-rpath,${TONGSUO_HOME}/${TONGSUO_LIBDIR_NAME}"

echo "==> 编译（-j${TONGSUO_BUILD_JOBS}）"
make -j"${TONGSUO_BUILD_JOBS}"

if ! mkdir -p "${TONGSUO_HOME}" 2>/dev/null; then
  echo "错误：无法创建 ${TONGSUO_HOME}，请用 sudo 运行本脚本。" >&2
  exit 1
fi

echo "==> 安装到 ${TONGSUO_HOME}"
make install_sw
# install_ssldirs 拷入 /opt/tongsuo/ssl（含 openssl.cnf）：缺了 OPENSSLDIR 会让部分
# 算法 / Provider 初始化失败。
make install_ssldirs

# 自查：库、头文件与命令行工具必须在位，且命令行工具解析到本仓库的铜锁库。
LIBDIR="${TONGSUO_HOME}/${TONGSUO_LIBDIR_NAME}"
test -f "${TONGSUO_HOME}/include/openssl/opensslv.h"
test -x "${TONGSUO_HOME}/bin/openssl"
test -f "${LIBDIR}/libcrypto.so"

BANNER=$("${TONGSUO_HOME}/bin/openssl" version)
echo "${BANNER}"
case "${BANNER}" in
  *"Tongsuo ${TONGSUO_VERSION}"*) ;;
  *)
    echo "错误：命令行工具报告的版本不是 ${TONGSUO_VERSION}。" >&2
    exit 1
    ;;
esac

echo "==> 铜锁 ${TONGSUO_VERSION} 安装完成：${TONGSUO_HOME}"

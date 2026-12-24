#!/usr/bin/env bash
#
# 一键打包 gocron / gocron-node（多平台）
#
# 用法:
#   ./build-all.sh                          # 默认: linux/darwin/windows + amd64/arm64
#   ./build-all.sh -p "linux darwin"        # 只打包指定系统
#   ./build-all.sh -a amd64                 # 只打包指定架构
#   ./build-all.sh -v 1.5.3                 # 指定版本号
#   ./build-all.sh --no-vue                 # 跳过前端构建
#   ./build-all.sh --no-statik              # 跳过 statik 生成（前端未改时可省时间）
#   ./build-all.sh --with-conf              # 压缩包内附带 conf 目录
#   ./build-all.sh --single                 # 将 gocron 与 gocron-node 打进同一个包
#   ./build-all.sh --skip-deps              # 前端构建跳过 yarn install
#
# 产物:
#   dist/
#     gocron-v1.5-linux-amd64.tar.gz
#     gocron-node-v1.5-linux-amd64.tar.gz
#     gocron-v1.5-windows-amd64.zip
#     ...
#     gocron-v1.5-linux-amd64.tar.gz.sha256sum

set -o errexit
set -o nounset
set -o pipefail

# 切到脚本所在目录（项目根目录）
cd "$(dirname "$0")"

# ---------------- 默认参数 ----------------
INPUT_OS=()
INPUT_ARCH=()
VERSION=""
DEFAULT_OS="${GOHOSTOS:-$(go env GOHOSTOS)}"
DEFAULT_ARCH="${GOHOSTARCH:-$(go env GOHOSTARCH)}"
SUPPORT_OS=(linux darwin windows)
SUPPORT_ARCH=(amd64 arm64 386)

BUILD_VUE=1
BUILD_STATIK=1
WITH_CONF=0
SINGLE_PACKAGE=0
SKIP_DEPS=0
CLEAN=0

OUT_DIR="dist"
WORK_DIR="build/.pack"

GOCRON_MAIN="./cmd/gocron"
NODE_MAIN="./cmd/node"
GOCRON_BIN="gocron"
NODE_BIN="gocron-node"

# ---------------- 工具函数 ----------------
info() {
    echo -e "\033[32m[INFO]\033[0m $*"
}

warn() {
    echo -e "\033[33m[WARN]\033[0m $*"
}

die() {
    echo -e "\033[31m[ERROR]\033[0m $*" >&2
    exit 1
}

usage() {
    sed -n '2,22p' "$0" | sed 's/^# \{0,1\}//'
    exit 0
}

check_cmd() {
    command -v "$1" >/dev/null 2>&1 || die "缺少命令: $1"
}

# Windows 风格路径转 POSIX，避免 Git Bash 下 tar 把盘符(E:)误判为远程主机
win_to_posix() {
    if command -v cygpath >/dev/null 2>&1; then
        cygpath -u "$1" 2>/dev/null || printf '%s\n' "$1"
    else
        printf '%s\n' "$1"
    fi
}

# 判断是否支持 zip/tar；Windows Git Bash 默认没有 zip 时用 jar 或 powershell 兜底
archive_cmd() {
    local src="$1"      # 待打包目录
    local name="$2"     # 包内顶级目录名
    local out="$3"      # 产物路径
    local os="$4"

    # 转成 POSIX 绝对路径，后续会 cd 到 src 目录
    case "$out" in
        /*) ;;
        [A-Za-z]:[\\/]*) out=$(win_to_posix "$out") ;;
        *) out="$(win_to_posix "$PWD")/$out" ;;
    esac
    [ "$os" = "windows" ] && os="windows"
    if [ "$os" = "windows" ]; then
        if command -v zip >/dev/null 2>&1; then
            (cd "$src" && zip -rq "$out" "$name")
        elif command -v jar >/dev/null 2>&1; then
            (cd "$src" && jar -cfM "$out" "$name")
        elif command -v powershell >/dev/null 2>&1; then
            local win_src win_out
            win_src=$(cygpath -w "$src/$name" 2>/dev/null || echo "$src/$name")
            win_out=$(cygpath -w "$out" 2>/dev/null || echo "$out")
            powershell -NoProfile -Command "Compress-Archive -Path '$win_src' -DestinationPath '$win_out' -Force" >/dev/null
        else
            die "打包 windows zip 需要 zip / jar / powershell 之一"
        fi
    else
        (cd "$src" && tar czf "$out" "$name")
    fi
}

sha256_of() {
    local file="$1"
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$file" | awk '{print $1}'
    elif command -v shasum >/dev/null 2>&1; then
        shasum -a 256 "$file" | awk '{print $1}'
    else
        echo ""
    fi
}

# ---------------- 解析参数 ----------------
parse_args() {
    while [ $# -gt 0 ]; do
        case "$1" in
            -p|--platform)
                read -r -a INPUT_OS <<< "${2:-}"
                shift 2
                ;;
            -a|--arch)
                read -r -a INPUT_ARCH <<< "${2:-}"
                shift 2
                ;;
            -v|--version)
                VERSION="${2:-}"
                shift 2
                ;;
            --no-vue)
                BUILD_VUE=0
                shift
                ;;
            --no-statik)
                BUILD_STATIK=0
                shift
                ;;
            --with-conf)
                WITH_CONF=1
                shift
                ;;
            --single)
                SINGLE_PACKAGE=1
                shift
                ;;
            --skip-deps)
                SKIP_DEPS=1
                shift
                ;;
            --clean)
                CLEAN=1
                shift
                ;;
            -h|--help)
                usage
                ;;
            *)
                die "未知参数: $1（使用 -h 查看帮助）"
                ;;
        esac
    done
}

validate_args() {
    [ "${#INPUT_OS[@]}" -eq 0 ] && INPUT_OS=("${DEFAULT_OS}")
    [ "${#INPUT_ARCH[@]}" -eq 0 ] && INPUT_ARCH=("${DEFAULT_ARCH}")

    for os in "${INPUT_OS[@]}"; do
        local found=0
        for s in "${SUPPORT_OS[@]}"; do
            [ "$os" = "$s" ] && found=1 && break
        done
        [ "$found" -eq 1 ] || die "不支持的系统: $os（支持: ${SUPPORT_OS[*]}）"
    done

    for arch in "${INPUT_ARCH[@]}"; do
        local found=0
        for a in "${SUPPORT_ARCH[@]}"; do
            [ "$arch" = "$a" ] && found=1 && break
        done
        [ "$found" -eq 1 ] || die "不支持的架构: $arch（支持: ${SUPPORT_ARCH[*]}）"
    done

    if [ -z "$VERSION" ]; then
        VERSION=$(git describe --tags --abbrev=0 2>/dev/null | sed 's/^v//' || true)
        [ -z "$VERSION" ] && VERSION="1.5.3"
    fi
}

# ---------------- 构建前端 ----------------
build_vue() {
    [ "$BUILD_VUE" -eq 1 ] || { info "跳过前端构建"; return 0; }

    check_cmd node
    if [ "$SKIP_DEPS" -eq 0 ]; then
        if [ ! -d web/vue/node_modules ]; then
            info "安装前端依赖..."
            (cd web/vue && { command -v yarn >/dev/null 2>&1 && yarn install || npm install; })
        fi
    fi

    info "构建前端..."
    (cd web/vue && { command -v yarn >/dev/null 2>&1 && yarn run build || npm run build; })
    [ -f web/vue/dist/index.html ] || die "前端构建失败，未生成 web/vue/dist/index.html"

    info "复制前端产物到 web/public..."
    mkdir -p web/public
    # 清理旧的静态资源，保留 index.html/robots.txt 由新产物覆盖
    rm -rf web/public/static
    cp -r web/vue/dist/. web/public/
}

# ---------------- 生成 statik 资源 ----------------
build_statik() {
    [ "$BUILD_STATIK" -eq 1 ] || { info "跳过 statik 生成"; return 0; }
    check_cmd go

    local statik_bin=""
    if command -v statik >/dev/null 2>&1; then
        statik_bin="statik"
    elif [ -x "$(go env GOPATH 2>/dev/null)/bin/statik.exe" ]; then
        statik_bin="$(go env GOPATH)/bin/statik.exe"
    elif [ -x "$(go env GOPATH 2>/dev/null)/bin/statik" ]; then
        statik_bin="$(go env GOPATH)/bin/statik"
    else
        info "安装 statik..."
        GO111MODULE=on go install github.com/rakyll/statik@v0.1.8
        local gopath
        gopath=$(go env GOPATH)
        if [ -x "$gopath/bin/statik.exe" ]; then
            statik_bin="$gopath/bin/statik.exe"
        else
            statik_bin="$gopath/bin/statik"
        fi
    fi

    info "生成嵌入式前端资源 internal/statik/statik.go ..."
    "$statik_bin" -src=web/public -dest=internal -f
    [ -f internal/statik/statik.go ] || die "statik 生成失败"
}

# ---------------- 编译 & 打包 ----------------
LDFLAGS=""
prepare_ldflags() {
    local build_date git_commit
    build_date=$(date '+%Y-%m-%d %H:%M:%S')
    git_commit=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")
    LDFLAGS="-w -s -X 'main.AppVersion=${VERSION}' -X 'main.BuildDate=${build_date}' -X 'main.GitCommit=${git_commit}'"
}

prepare_workdir() {
    if [ "$CLEAN" -eq 1 ]; then
        rm -rf "$OUT_DIR" "$WORK_DIR"
    fi
    rm -rf "$WORK_DIR"
    mkdir -p "$WORK_DIR" "$OUT_DIR"
}

build_one() {
    local pkg="$1" main="$2" os="$3" arch="$4"
    local ext=""
    [ "$os" = "windows" ] && ext=".exe"

    local target_dir="${WORK_DIR}/${pkg}-${os}-${arch}"
    mkdir -p "$target_dir"

    info "编译 ${pkg} -> ${os}/${arch} ..."
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" \
        go build -trimpath -ldflags "$LDFLAGS" -o "${target_dir}/${pkg}${ext}" "$main" \
        || die "编译失败: ${pkg} ${os}/${arch}"
    [ -f "${target_dir}/${pkg}${ext}" ] || die "编译失败（无产物）: ${pkg} ${os}/${arch}"
}

package_one() {
    local pkg="$1" os="$2" arch="$3"
    local staging="${WORK_DIR}/${pkg}-${os}-${arch}"
    local name="${pkg}-${os}-${arch}"
    local ext="tar.gz"
    [ "$os" = "windows" ] && ext="zip"

    local out="${OUT_DIR}/${pkg}-${VERSION}-${os}-${arch}.${ext}"

    if [ "$WITH_CONF" -eq 1 ]; then
        cp -r conf "$staging/conf"
        # 清除本机安装锁与版本文件，避免新环境误判已安装
        rm -f "$staging/conf/install.lock" "$staging/conf/.version"
    fi

    rm -f "$out"
    archive_cmd "$WORK_DIR" "$name" "$out" "$os" || die "打包失败: $out"
    ls -lh "$out" | awk '{print "  生成:", $NF, "(" $5 ")"}'
    record_checksum "$out"
}

package_single() {
    local os="$1" arch="$2"
    local name="gocron-${VERSION}-${os}-${arch}"
    local staging="${WORK_DIR}/${name}"
    local ext="tar.gz"
    [ "$os" = "windows" ] && ext="zip"
    local out="${OUT_DIR}/${name}.${ext}"

    local g_ext=""
    [ "$os" = "windows" ] && g_ext=".exe"
    mkdir -p "$staging"
    cp "${WORK_DIR}/gocron-${os}-${arch}/gocron${g_ext}" "$staging/" || die "缺少 gocron 编译产物"
    cp "${WORK_DIR}/gocron-node-${os}-${arch}/gocron-node${g_ext}" "$staging/" || die "缺少 gocron-node 编译产物"
    if [ "$WITH_CONF" -eq 1 ]; then
        cp -r conf "$staging/conf"
        rm -f "$staging/conf/install.lock" "$staging/conf/.version"
    fi

    rm -f "$out"
    archive_cmd "$WORK_DIR" "$name" "$out" "$os" || die "打包失败: $out"
    ls -lh "$out" | awk '{print "  生成:", $NF, "(" $5 ")"}'
    record_checksum "$out"
}

CHECKSUM_FILE=""
record_checksum() {
    local file="$1" sum base
    sum=$(sha256_of "$file")
    [ -z "$sum" ] && return 0
    [ -z "$CHECKSUM_FILE" ] && CHECKSUM_FILE="${OUT_DIR}/SHA256SUMS"
    base=$(basename "$file")
    # 同名产物重新打包后替换旧记录，避免校验文件出现重复条目
    if [ -f "$CHECKSUM_FILE" ]; then
        awk -v b="$base" '$2 != b' "$CHECKSUM_FILE" > "${CHECKSUM_FILE}.tmp"
        mv "${CHECKSUM_FILE}.tmp" "$CHECKSUM_FILE"
    fi
    echo "${sum}  ${base}" >> "$CHECKSUM_FILE"
}

# ---------------- 主流程 ----------------
parse_args "$@"
validate_args
check_cmd go
prepare_ldflags
prepare_workdir

info "目标: 系统[${INPUT_OS[*]}] 架构[${INPUT_ARCH[*]}] 版本[${VERSION}]"

build_vue
build_statik

for os in "${INPUT_OS[@]}"; do
    for arch in "${INPUT_ARCH[@]}"; do
        if [ "$SINGLE_PACKAGE" -eq 1 ]; then
            build_one "$GOCRON_BIN" "$GOCRON_MAIN" "$os" "$arch"
            build_one "$NODE_BIN" "$NODE_MAIN" "$os" "$arch"
            package_single "$os" "$arch"
        else
            build_one "$GOCRON_BIN" "$GOCRON_MAIN" "$os" "$arch"
            package_one "$GOCRON_BIN" "$os" "$arch"

            build_one "$NODE_BIN" "$NODE_MAIN" "$os" "$arch"
            package_one "$NODE_BIN" "$os" "$arch"
        fi
    done
done

rm -rf "$WORK_DIR"

if [ -n "$CHECKSUM_FILE" ] && [ -f "$CHECKSUM_FILE" ]; then
    sort -u "$CHECKSUM_FILE" -o "$CHECKSUM_FILE"
    info "校验文件: ${CHECKSUM_FILE}"
fi

info "打包完成，产物位于 ${OUT_DIR}/"

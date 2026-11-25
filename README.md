# kedo

> curl 兼容的多线程下载器 —— Go 编写，支持 HTTP/HTTPS/FTP，彩色输出、实时进度条、文件类型自动识别与图标显示。

```
kedo [options] <url> [url...]
```

## 核心卖点

- **curl 兼容**：参数、选项、用法与 curl 对齐，可作为 curl 的直接替代品，现有脚本几乎零改动迁移。
- **多线程加速**：默认 6 线程、最高 10 线程，基于 HTTP Range / FTP REST 分块并行下载，充分利用带宽。
- **FTP 支持**：`ftp://` 直接下载，被动模式（EPSV 优先、PASV 回退），`SIZE` 获取大小、`REST` 断点续传；默认匿名登录，`-u user:pass` 或 URL userinfo 指定账号。
- **彩色输出 + 进度条**：实时显示进度、速度、ETA，下载完成给出彩色状态提示。
- **文件类型自动捕获**：根据扩展名与 `Content-Type` 自动识别文件类型，并显示对应图标（📦 🖼️ 🎬 🎵 📕 💻 …）。
- **单二进制、零依赖**：Go 静态编译，无运行时依赖。

## 特性

- curl 兼容的选项：`-o/-O/-J/-L/-X/-H/-u/-d/-s/-S/-v/-k/-C/-r/-A/-e/-x/-m/-I/-i/-D/-f` 等。
- 自动跟随/不跟随重定向（curl 语义，默认不跟随，`-L` 开启）。
- 断点续传：`-C -` 自动从已有文件大小继续；也支持 `-C <offset>`。
- 多 URL 批量下载；无 `-o` 时写入 stdout（与 curl 一致）。
- 自动识别远程文件名（`-O`）与 `Content-Disposition` 文件名（`-J`）。
- 限线程数 1–10，支持环境变量 `KEDO_JOBS`（优先）或 `KEDO_THREADS`。
- `NO_COLOR` / `--no-color` / `FORCE_COLOR` 环境变量控制彩色输出。
- HEAD 模式（`-I`）、包含响应头（`-i`）、转储响应头到文件（`-D`）。
- FTP 协议：被动模式（EPSV/PASV 回退）、`SIZE` 探测大小、`REST` 断点续传与多线程分块（服务器支持时自动启用）。

## 安装

### 从源码构建

```bash
git clone https://atomgit.com/opcode/kedo
cd kedo
go build -o kedo .
# 可选：安装到 PATH
mv kedo /usr/local/bin/
```

要求 Go 1.21+（本项目在 Go 1.27 验证）。

## 使用示例

```bash
# 基本下载
kedo -O https://example.com/file.zip

# 指定输出文件名
kedo -o out.zip https://example.com/file.zip

# 10 线程加速
kedo --jobs 10 -O https://example.com/big.iso

# 用环境变量设置默认线程数（--jobs 未指定时生效）
export KEDO_JOBS=8
kedo -O https://example.com/big.iso

# 环境变量可被 --jobs 临时覆盖（本次按 3 线程下载）
KEDO_JOBS=8 kedo --jobs 3 -O https://example.com/big.iso

# 断点续传
kedo -C - -o big.iso https://example.com/big.iso

# 跟随重定向
kedo -L -O https://example.com/redirect

# 自定义请求头 / 认证
kedo -H "Authorization: Bearer TOKEN" https://api.example.com/data
kedo -u user:pass https://example.com/protected

# POST 数据
kedo -d "name=value" https://httpbin.org/post

# HEAD 请求（仅显示响应头）
kedo -I https://example.com

# 静默模式
kedo -s -O https://example.com/file.zip

# FTP 下载（默认匿名登录）
kedo -O ftp://ftp.example.com/pub/file.tar.gz

# FTP 带认证（-u 或 URL userinfo）
kedo -u user:pass ftp://ftp.example.com/file.iso
kedo -O ftp://user:pass@ftp.example.com/file.iso

# FTP 指定起始偏移（REST）与范围
kedo -C 1048576 -o part.bin ftp://ftp.example.com/big.iso
kedo -r 0-1048575 -o head.bin ftp://ftp.example.com/big.iso

# 禁用彩色
kedo --no-color -O https://example.com/file.zip
```

## 选项一览

| 选项 | 说明 |
|------|------|
| `-o, --output <file>` | 写入指定文件 |
| `-O, --remote-name` | 使用远程文件名保存 |
| `-J, --remote-header-name` | 使用 `Content-Disposition` 文件名 |
| `-L, --location` | 跟随重定向 |
| `-X, --request <method>` | 指定请求方法 |
| `-H, --header <header>` | 自定义请求头（可重复） |
| `-u, --user <user:pass>` | HTTP 基本认证 |
| `-d, --data <data>` | POST 数据 |
| `-s, --silent` | 静默模式 |
| `-S, --show-error` | 静默模式下仍显示错误 |
| `-v, --verbose` | 详细输出 |
| `-k, --insecure` | 跳过 TLS 证书校验 |
| `-C, --continue-at <off>` | 断点续传（`-` 自动） |
| `-r, --range <range>` | Range 请求 |
| `-A, --user-agent <name>` | User-Agent |
| `-e, --referer <URL>` | Referer |
| `-x, --proxy <proxy>` | 代理 |
| `-m, --max-time <secs>` | 最大耗时 |
| `-I, --head` | 仅 HEAD |
| `-i, --include` | 输出包含响应头 |
| `-D, --dump-header <file>` | 转储响应头到文件 |
| `-f, --fail` | HTTP 错误时失败 |
| `--compressed` | 请求压缩响应 |
| `--retry <num>` | 重试次数 |
| `--retry-delay <secs>` | 重试间隔 |
| `--connect-timeout <secs>` | 连接超时 |
| `--jobs <n>` | 下载线程数（1–10，默认 6） |
| `--no-color` | 禁用彩色输出 |
| `-h, --help` | 帮助 |
| `-V, --version` | 版本 |

## 与 curl / wget / aria2 的区别

| 维度 | kedo | curl | wget | aria2 |
|------|------|------|------|-------|
| 定位 | curl 兼容的多线程下载器 | 通用传输工具 | 递归/站点镜像下载器 | 多协议多源下载器 |
| 多线程下载 | ✅ 默认 6，最高 10 | ❌ 单连接（需外部拆分） | ❌ 单连接 | ✅ 多连接/多源 |
| curl 选项兼容 | ✅ 高度兼容 | ✅ 原生 | ⚠️ 部分（`--continue` 等） | ⚠️ 不同参数体系 |
| 彩色输出 | ✅ 内置 | ❌ 无（需配合） | ❌ 无 | ⚠️ 有限 |
| 实时进度条 | ✅ 内置（速度/ETA） | ⚠️ `-#` 简单进度 | ⚠️ 基础 | ✅ |
| 文件类型/图标 | ✅ 自动识别并显示图标 | ❌ | ❌ | ❌ |
| 协议支持 | HTTP/HTTPS/FTP（被动模式） | HTTP/FTP/SCP/SFTP/… | HTTP/HTTPS/FTP | HTTP/FTP/BitTorrent/Metalink |
| 断点续传 | ✅ `-C` | ✅ `-C` | ✅ `-c` | ✅ |
| 递归下载/镜像 | ❌ | ❌ | ✅ | ❌ |
| BitTorrent/Metalink | ❌ | ❌ | ❌ | ✅ |
| 依赖 | 单二进制，零依赖 | 系统库 | 系统库 | 系统库 |
| 典型场景 | 替代 curl 加速大文件下载 | 脚本/调试/API 调用 | 站点镜像/递归抓取 | 多源/种子下载 |

**一句话选型**：
- 需要 **curl 兼容 + 多线程加速 + 好看的进度** → 选 **kedo**。
- 需要 **脚本/API/多协议传输** → 选 **curl**。
- 需要 **整站镜像/递归下载** → 选 **wget**。
- 需要 **BitTorrent/Metalink/多源** → 选 **aria2**。

## 开发

```bash
go build ./...
go vet ./...
```

项目结构：

```
kedo/
├── main.go
├── internal/
│   ├── cli/        # curl 兼容参数解析
│   ├── download/   # 多线程下载引擎（HTTP + FTP）
│   ├── ftp/        # 最小 FTP 客户端（标准库实现）
│   ├── progress/   # 进度条
│   ├── color/      # 彩色输出
│   ├── fileinfo/   # 文件类型与图标
│   └── httpclient/ # HTTP 客户端封装
└── go.mod
```

## 许可

MIT

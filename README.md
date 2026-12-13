<div align="center">
**本项目已经迁移到 GitHub**
# 🚀 kedo

**curl 兼容的多线程下载器 —— Go 编写，速度与优雅并存**

[![Go Version](https://img.shields.io/badge/Go-%3E%3D1.21-00ADD8?style=flat&logo=go)](https://golang.org/)
[![Version](https://img.shields.io/badge/version-1.1.0-blue.svg)](https://atomgit.com/opcode/kedo)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![Platform](https://img.shields.io/badge/platform-Linux%2FmacOS%2FWindows-lightgrey.svg)]()

`kedo [options] <url> [url...]`

<p>
  <img src="https://img.shields.io/badge/⚡%20多线程加速-6线程默认%20%7C%2010线程上限-brightgreen" alt="多线程加速">
  <img src="https://img.shields.io/badge/🔄%20curl兼容-高度兼容-orange" alt="curl兼容">
  <img src="https://img.shields.io/badge/🎨%20彩色输出-进度条%20%7C%20图标-blue" alt="彩色输出">
  <img src="https://img.shields.io/badge/📦%20零依赖-单二进制-important" alt="零依赖">
</p>

**[English](#english) | [中文](#中文)**

---

</div>

## 📌 为什么需要 kedo？

| 痛点 | kedo 解决方案 |
|------|--------------|
| curl 单线程下载慢 | ✅ **多线程并行**，充分利用带宽 |
| 进度条枯燥无味 | ✅ **彩色输出 + 实时进度 + 文件图标** |
| 脚本迁移成本高 | ✅ **curl 选项高度兼容**，几乎零改动 |
| 依赖复杂环境 | ✅ **单二进制，零依赖**，即下即用 |

---

## ✨ 核心特性

| 特性 | 说明 |
|------|------|
| **⚡ 多线程加速** | 默认 6 线程，最高 10 线程，基于 HTTP Range / FTP REST 分块并行下载 |
| **🔄 curl 兼容** | 参数、选项、用法与 curl 对齐，现有脚本几乎零改动迁移 |
| **🌐 FTP 支持** | `ftp://` 直接下载，被动模式（EPSV 优先、PASV 回退），断点续传 |
| **🎨 彩色输出** | 实时显示进度、速度、ETA，下载完成给出彩色状态提示 |
| **📁 文件类型识别** | 根据扩展名与 `Content-Type` 自动识别，显示对应图标 📦 🖼️ 🎬 🎵 📕 💻 |
| **🧩 零依赖** | Go 静态编译，单二进制，无运行时依赖 |

---

## 🚀 快速开始

### 安装

```bash
# 从源码构建
git clone https://atomgit.com/opcode/kedo
cd kedo
go build -o kedo .

# 可选：安装到 PATH
mv kedo /usr/local/bin/
```

> 要求 Go 1.21+（本项目在 Go 1.27 验证）

### 基本使用

```bash
# 基本下载
kedo -O https://example.com/file.zip

# 10 线程加速
kedo --jobs 10 -O https://example.com/big.iso

# 断点续传
kedo -C - -o big.iso https://example.com/big.iso

# FTP 下载
kedo -O ftp://ftp.example.com/pub/file.tar.gz
```

---

## 📖 详细文档

### 使用示例

```bash
# 指定输出文件名
kedo -o out.zip https://example.com/file.zip

# 用环境变量设置默认线程数
export KEDO_JOBS=8
kedo -O https://example.com/big.iso

# 可选：在 ~/.kedorc.json 中保存默认配置
# {"jobs":8,"user_agent":"kedo","proxy":"","headers":[],"no_color":false}

# 自定义请求头 / 认证
kedo -H "Authorization: Bearer TOKEN" https://api.example.com/data
kedo -u user:pass https://example.com/protected

# POST 数据
kedo -d "name=value" https://httpbin.org/post

# HEAD 请求（仅显示响应头）
kedo -I https://example.com

# 静默模式
kedo -s -O https://example.com/file.zip

# 禁用彩色
kedo --no-color -O https://example.com/file.zip
```

### 选项一览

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
| `--jobs <n>` | 下载线程数（1–10，默认 6） |
| `--no-color` | 禁用彩色输出 |
| `-h, --help` | 帮助 |
| `-V, --version` | 版本 |

---

## 🆚 与同类工具对比

| 维度 | kedo | curl | wget | aria2 |
|------|------|------|------|-------|
| **定位** | curl 兼容的多线程下载器 | 通用传输工具 | 递归/站点镜像下载器 | 多协议多源下载器 |
| **多线程下载** | ✅ 默认 6，最高 10 | ❌ 单连接 | ❌ 单连接 | ✅ 多连接/多源 |
| **curl 选项兼容** | ✅ 高度兼容 | ✅ 原生 | ⚠️ 部分 | ⚠️ 不同参数体系 |
| **彩色输出** | ✅ 内置 | ❌ 无 | ❌ 无 | ⚠️ 有限 |
| **实时进度条** | ✅ 内置（速度/ETA） | ⚠️ `-#` 简单进度 | ⚠️ 基础 | ✅ |
| **文件类型/图标** | ✅ 自动识别并显示图标 | ❌ | ❌ | ❌ |
| **协议支持** | HTTP/HTTPS/FTP | HTTP/FTP/SCP/SFTP/… | HTTP/HTTPS/FTP | HTTP/FTP/BitTorrent/Metalink |
| **断点续传** | ✅ `-C` | ✅ `-C` | ✅ `-c` | ✅ |
| **依赖** | 单二进制，零依赖 | 系统库 | 系统库 | 系统库 |

### 🎯 选型建议

- 需要 **curl 兼容 + 多线程加速 + 好看的进度** → 选 **kedo** 🏆
- 需要 **脚本/API/多协议传输** → 选 **curl**
- 需要 **整站镜像/递归下载** → 选 **wget**
- 需要 **BitTorrent/Metalink/多源** → 选 **aria2**

---

## 🏗️ 开发

```bash
go build ./...
go vet ./...
```

### 项目结构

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

---

## 📄 许可

[MIT](LICENSE) © opcode

---

<div align="center">

**⭐ 如果这个项目对你有帮助，请给个 Star！**

</div>

---

# 🇨🇳 中文

<div align="center">

# 🚀 kedo

**curl 兼容的多线程下载器 —— Go 编写，速度与优雅并存**

[![Go Version](https://img.shields.io/badge/Go-%3E%3D1.21-00ADD8?style=flat&logo=go)](https://golang.org/)
[![Version](https://img.shields.io/badge/version-1.1.0-blue.svg)](https://atomgit.com/opcode/kedo)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

`kedo [options] <url> [url...]`

<p>
  <img src="https://img.shields.io/badge/⚡%20多线程加速-6线程默认%20%7C%2010线程上限-brightgreen" alt="多线程加速">
  <img src="https://img.shields.io/badge/🔄%20curl兼容-高度兼容-orange" alt="curl兼容">
  <img src="https://img.shields.io/badge/🎨%20彩色输出-进度条%20%7C%20图标-blue" alt="彩色输出">
  <img src="https://img.shields.io/badge/📦%20零依赖-单二进制-important" alt="零依赖">
</p>

---

</div>

## 📌 为什么需要 kedo？

| 痛点 | kedo 解决方案 |
|------|--------------|
| curl 单线程下载慢 | ✅ **多线程并行**，充分利用带宽 |
| 进度条枯燥无味 | ✅ **彩色输出 + 实时进度 + 文件图标** |
| 脚本迁移成本高 | ✅ **curl 选项高度兼容**，几乎零改动 |
| 依赖复杂环境 | ✅ **单二进制，零依赖**，即下即用 |

---

## ✨ 核心特性

| 特性 | 说明 |
|------|------|
| **⚡ 多线程加速** | 默认 6 线程，最高 10 线程，基于 HTTP Range / FTP REST 分块并行下载 |
| **🔄 curl 兼容** | 参数、选项、用法与 curl 对齐，现有脚本几乎零改动迁移 |
| **🌐 FTP 支持** | `ftp://` 直接下载，被动模式（EPSV 优先、PASV 回退），断点续传 |
| **🎨 彩色输出** | 实时显示进度、速度、ETA，下载完成给出彩色状态提示 |
| **📁 文件类型识别** | 根据扩展名与 `Content-Type` 自动识别，显示对应图标 📦 🖼️ 🎬 🎵 📕 💻 |
| **🧩 零依赖** | Go 静态编译，单二进制，无运行时依赖 |

---

## 🚀 快速开始

### 安装

```bash
# 从源码构建
git clone https://atomgit.com/opcode/kedo
cd kedo
go build -o kedo .

# 可选：安装到 PATH
mv kedo /usr/local/bin/
```

> 要求 Go 1.21+（本项目在 Go 1.27 验证）

### 基本使用

```bash
# 基本下载
kedo -O https://example.com/file.zip

# 10 线程加速
kedo --jobs 10 -O https://example.com/big.iso

# 断点续传
kedo -C - -o big.iso https://example.com/big.iso

# FTP 下载
kedo -O ftp://ftp.example.com/pub/file.tar.gz
```

---

## 📖 详细文档

### 使用示例

```bash
# 指定输出文件名
kedo -o out.zip https://example.com/file.zip

# 用环境变量设置默认线程数
export KEDO_JOBS=8
kedo -O https://example.com/big.iso

# 自定义请求头 / 认证
kedo -H "Authorization: Bearer TOKEN" https://api.example.com/data
kedo -u user:pass https://example.com/protected

# POST 数据
kedo -d "name=value" https://httpbin.org/post

# HEAD 请求（仅显示响应头）
kedo -I https://example.com

# 静默模式
kedo -s -O https://example.com/file.zip

# 禁用彩色
kedo --no-color -O https://example.com/file.zip
```

### 选项一览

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
| `--jobs <n>` | 下载线程数（1–10，默认 6） |
| `--no-color` | 禁用彩色输出 |
| `-h, --help` | 帮助 |
| `-V, --version` | 版本 |

---

## 🆚 与同类工具对比

| 维度 | kedo | curl | wget | aria2 |
|------|------|------|------|-------|
| **定位** | curl 兼容的多线程下载器 | 通用传输工具 | 递归/站点镜像下载器 | 多协议多源下载器 |
| **多线程下载** | ✅ 默认 6，最高 10 | ❌ 单连接 | ❌ 单连接 | ✅ 多连接/多源 |
| **curl 选项兼容** | ✅ 高度兼容 | ✅ 原生 | ⚠️ 部分 | ⚠️ 不同参数体系 |
| **彩色输出** | ✅ 内置 | ❌ 无 | ❌ 无 | ⚠️ 有限 |
| **实时进度条** | ✅ 内置（速度/ETA） | ⚠️ `-#` 简单进度 | ⚠️ 基础 | ✅ |
| **文件类型/图标** | ✅ 自动识别并显示图标 | ❌ | ❌ | ❌ |
| **协议支持** | HTTP/HTTPS/FTP | HTTP/FTP/SCP/SFTP/… | HTTP/HTTPS/FTP | HTTP/FTP/BitTorrent/Metalink |
| **断点续传** | ✅ `-C` | ✅ `-C` | ✅ `-c` | ✅ |
| **依赖** | 单二进制，零依赖 | 系统库 | 系统库 | 系统库 |

### 🎯 选型建议

- 需要 **curl 兼容 + 多线程加速 + 好看的进度** → 选 **kedo** 🏆
- 需要 **脚本/API/多协议传输** → 选 **curl**
- 需要 **整站镜像/递归下载** → 选 **wget**
- 需要 **BitTorrent/Metalink/多源** → 选 **aria2**

---

## 🏗️ 开发

```bash
go build ./...
go vet ./...
```

### 项目结构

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

---

## 📄 许可

[MIT](LICENSE) © opcode

---

<div align="center">

**⭐ 如果这个项目对你有帮助，请给个 Star！**

</div>

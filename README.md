# qxti

腾讯安全威胁情报 CLI 工具 — 基于 [腾讯安全威胁情报 API](https://tix.qq.com/apinterface/overview) (xti.qq.com) 的命令行查询工具。

## 安装

```bash
go build -o qxti .
```

或交叉编译：

```bash
make cross
```

## 快速配置

```bash
# 方式一：交互式初始化（推荐）
qxti config init

# 方式二：手动创建配置文件
cp config.example.toml ~/.qxti/config.toml
# 编辑 ~/.qxti/config.toml，填入你的 AppKey

# 方式三：环境变量
export TIX_APPKEY="your-appkey-here"

# 方式四：命令行参数（每次指定）
qxti --appkey "your-appkey-here" ip 8.8.8.8
```

凭证优先级：`--appkey` flag > `TIX_APPKEY` 环境变量 > `~/.qxti/config.toml`

## 命令一览

### 高级查询

| 命令 | 说明 |
|------|------|
| `qxti ip <IP>` | IP 威胁情报分析 |
| `qxti domain <domain>` | 域名威胁情报 |
| `qxti subdomain <domain>` | 子域名查询（最多 500 条） |
| `qxti url <URL>` | URL 威胁分析 |
| `qxti vuln --key <CVE>` | 漏洞情报查询（支持分页） |

### 基础查询

| 命令 | 说明 |
|------|------|
| `qxti ioc <ip,domain>` | IOC 失陷情报批量查询（最多 100 个） |
| `qxti ingress <IP>` | IP 活跃攻击来源情报 |
| `qxti profile <IP>` | IP 画像（IDC/CDN/住宅/基站等） |

### 文件分析

| 命令 | 说明 |
|------|------|
| `qxti file query --type md5 --key <hash>` | 文件信誉查询 |
| `qxti file scan <file>` | 文件上传鉴定 |
| `qxti sandbox upload <file>` | 文件沙箱动态分析 |
| `qxti sandbox report --md5 <hash>` | 获取沙箱分析报告 |

### Skill 分析

| 命令 | 说明 |
|------|------|
| `qxti skill upload <file>` | Skill 文件安全检测 |
| `qxti skill query --key <hash>` | Skill 分析结果查询 |

## 使用示例

```bash
# 查询 IP 威胁情报（默认人类可读格式）
qxti ip 8.8.8.8

# 输出 JSON 到终端
qxti ip 8.8.8.8 --json

# 输出 JSON 到文件
qxti ip 8.8.8.8 -o result.json

# 批量 IOC 查询
qxti ioc "8.8.8.8,1.1.1.1,example.com"

# 漏洞查询
qxti vuln --key CVE-2025-2783
qxti vuln --key "chrome #poc" --severity high --json

# 漏洞分页
qxti vuln --key "sql注入" --cursor 3

# 域名分析
qxti domain example.com

# 子域名枚举
qxti subdomain example.com

# URL 分析
qxti url "https://example.com/path"

# 文件信誉（MD5）
qxti file query --type md5 --key a5a4046989fa0f99c2076aec3ea0ab2a

# 文件上传沙箱
qxti sandbox upload sample.exe --env 110

# 获取沙箱报告
qxti sandbox report --md5 bd5818a8eb45efa6dbf3f16890bcd636

# Skill 安全检测
qxti skill upload skill-package.zip
qxti skill query --key b754acd5398a78620522935a16f7d641

# 查看当前配置
qxti config show
```

## 全局参数

| 参数 | 说明 |
|------|------|
| `--appkey <key>` | 指定 API AppKey |
| `--json` | 输出原始 JSON（默认为人类可读格式） |
| `-o, --output <file>` | 输出 JSON 到文件 |
| `-h, --help` | 显示帮助 |

## 错误码

| 码 | 含义 |
|----|------|
| 0 | 成功 |
| 1 | 成功，无数据 |
| 1001 | 参数错误 |
| 1003 | 鉴权失败（AppKey 无效） |
| 1004 | 套餐配额用尽 |
| 1005 | 单日频率超限 |
| 1108 | 文件超 300MB |
| 1110 | 分析中（重试） |

完整错误码见 [API 文档](https://tix.qq.com/apinterface/overview#return-code)。

## License

MIT

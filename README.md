# BanDao Backend

办到后端服务，基于 Go + Gin + SQLite，提供工具管理、用户认证、文件转换等 API。

**API 地址**: `https://bandao.it0731.cn/api`

## 技术栈

| 组件 | 技术 |
|------|------|
| 框架 | Gin |
| 数据库 | SQLite (modernc.org/sqlite, 纯 Go 无 CGo) |
| 配置 | go-toml/v2 |
| 文件转换 | LibreOffice headless |

## 快速开始

```bash
# 构建
go build -o bandao-backend ./cmd/bandao

# 运行（首次自动创建数据库和种子数据）
./bandao-backend
```

默认监听 `:8080`，配置文件为 `config.toml`（首次运行自动生成）。

## API 接口

### 公开接口（无认证）

| Method | Path | 说明 |
|--------|------|------|
| GET | `/api/tools` | 工具列表 |
| GET | `/api/tools/:slug` | 单个工具 |
| GET | `/api/categories` | 分类列表 |
| GET | `/api/settings` | 站点设置 |
| POST | `/api/usage/track` | 记录使用 |
| POST | `/api/unlock-codes/verify` | 验证解锁码 |

### 内部接口（需 X-Internal-Secret）

| Method | Path | 说明 |
|--------|------|------|
| GET/PUT | `/internal/tools` | 工具管理 |
| CRUD | `/internal/categories` | 分类管理 |
| GET/PUT | `/internal/settings` | 设置管理 |
| GET/PUT | `/internal/users` | 用户管理 |
| GET/POST | `/internal/unlock-codes` | 解锁码管理 |
| GET | `/internal/stats` | 使用统计 |
| POST | `/internal/convert/*` | 文件转换 |

## 配置

`config.toml` 示例：

```toml
[server]
address = ":8080"

[database]
path = "/var/lib/bandao/data/bandao.db"

[security]
internal_secret = "你的随机密钥"
allowed_origins = ["https://bandao.it0731.cn"]

[convert]
libreoffice_path = "/usr/bin/libreoffice"
libreoffice_api_url = ""            # 留空=本地调用，填地址=远程 HTTP 服务
libreoffice_secret = ""             # 远程服务访问密钥
temp_dir = "/var/lib/bandao/convert"
max_concurrent = 3
cleanup_age_hours = 24

[log]
dir = "/var/lib/bandao/log"
level = "info"
```

## 架构

```
cmd/bandao/main.go        # 入口
internal/
├── config/               # 配置加载
├── db/                   # SQLite + 迁移 + 种子数据
├── handlers/             # API handlers
├── middleware/            # CORS + 认证
├── services/             # 任务队列 + 文件转换 + 清理
└── utils/                # 响应工具函数
tools/
└── libreoffice-service/  # Debian 端 LibreOffice HTTP 包装服务
```

## 部署

### 直接运行

```bash
go build -o bandao-backend ./cmd/bandao
./bandao-backend
```

### systemd 服务

```ini
[Unit]
Description=BanDao Backend
After=network.target

[Service]
Type=simple
ExecStart=/opt/BanDao-Backend/bandao-backend
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

### Docker

```bash
docker build -t bandao-backend .
docker run -p 8080:8080 -v /var/lib/bandao:/data bandao-backend
```

### GitHub Actions 自动构建

推送到 tag 时自动构建多平台二进制：

```bash
git tag v0.0.1
git push origin v0.0.1
```

详见 [.github/workflows/release.yml](.github/workflows/release.yml)。

## 远程 LibreOffice 服务 (`tools/libreoffice-service/`)

当 Go 后端运行在 Windows（不支持 LibreOffice）时，通过 HTTP 调用远程 Debian VM 上的 LibreOffice。

### 工作原理

```
Go 后端 (Windows)
  → HTTP POST 文件到 Debian:9090/convert
    → Debian 调用 LibreOffice headless 转换
    → 返回转换后文件
```

`config.toml` 中 `libreoffice_api_url` **留空**为本地模式（直接调 soffice），**填地址**为远程模式。

### 部署到 Debian 12

```bash
# 1. 上传 tools/libreoffice-service/ 下的 server.py 和 setup.sh 到 Debian
scp server.py setup.sh root@<debian-ip>:/tmp/

# 2. 安装（密钥自定义，传空则不限制）
ssh root@<debian-ip>
sudo bash setup.sh my-secret-key

# 3. 验证
curl http://localhost:9090/health
# 返回 {"status":"ok"}
```

安装脚本自动完成：安装 LibreOffice（writer/calc/impress）、创建 systemd 服务、开机自启。

### Go 后端配置

编辑 `config.toml`：

```toml
[convert]
libreoffice_path = ""
libreoffice_api_url = "http://<debian-ip>:9090"
libreoffice_secret = "my-secret-key"
```

重新编译运行即可。

### 文件说明

| 文件 | 说明 |
|------|------|
| `server.py` | Python HTTP 服务，接收文件并调用 LibreOffice 转换，仅依赖标准库 |
| `setup.sh` | 一键安装脚本：安装 LibreOffice、部署服务、创建 systemd 单元 |
| `libreoffice-service.service` | systemd 服务文件模板 |

### 支持的转换格式

PDF、DOC/DOCX、XLS/XLSX、PPT/PPTX、ODT/ODS/ODP、HTML、RTF、TXT、CSV

## 许可

MIT

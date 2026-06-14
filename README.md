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

## 许可

MIT

# 租房需求调研

面向房产中介的轻量 Web 应用：中介生成调研链接发到微信，租客在手机端点选完成租房需求调研。

## 技术栈

- **后端**：Go + Gin + SQLite + JWT
- **前端**：Vue 3 + Vite + Vue Router

## 目录结构

```
rent-house/
├── server/          # API 服务
├── web/             # 前端源码
└── README.md
```

## 环境变量（服务端）

| 变量 | 说明 | 默认 |
|------|------|------|
| `DB_PATH` | SQLite 文件路径 | `./rent-house.db` |
| `SERVER_ADDR` | 监听地址 | `:8080` |
| `JWT_SECRET` | JWT 密钥 | 开发用默认值（生产务必修改） |
| `ADMIN_USER` | 首个中介用户名 | `admin` |
| `ADMIN_PASS` | 首个中介密码 | `admin123` |
| `ADMIN_NAME` | 中介显示名 | `默认中介` |
| `PUBLIC_BASE_URL` | 生成链接时的公网域名，如 `https://your.domain` | 空则按请求 Host 自动拼接 |

调研选项可在 [server/config/survey_options.json](server/config/survey_options.json) 中修改（区域、预算区间等）。

## 本地开发

**1. 启动后端**

```bash
cd server
go run .
```

**2. 启动前端（另开终端）**

```bash
cd web
npm install
npm run dev
```

浏览器访问：

- 中介端：http://localhost:5173/agent/login
- 租客端：生成链接后访问 `/s/{token}`

开发时 Vite 将 `/api` 代理到 `http://localhost:8080`。

## 生产部署

### Docker（推荐）

**1. 准备配置**

```bash
cp .env.example .env
# 编辑 .env：修改 JWT_SECRET、ADMIN_PASS、PUBLIC_BASE_URL 等
```

**2. 构建并启动**

```bash
docker compose up -d --build
```

**3. 访问**

- 应用：http://localhost:8080（端口由 `.env` 中 `HTTP_PORT` 控制）
- 中介登录：http://localhost:8080/agent/login
- 健康检查：http://localhost:8080/health

**常用命令**

```bash
docker compose logs -f          # 查看日志
docker compose down             # 停止
docker compose down -v          # 停止并删除数据卷（会清空数据库）
docker compose up -d --build    # 更新代码后重新构建
```

数据持久化在 Docker 卷 `rent-house-data`，SQLite 文件路径为容器内 `/data/rent-house.db`。

生产环境请在 `.env` 中设置 `PUBLIC_BASE_URL=https://你的域名`，并在前面加 Nginx/Caddy 做 HTTPS 反向代理。

### 手动部署

```bash
cd web && npm install --include=dev && npm run build
cd ../server && go build -o rent-house .
./rent-house
```

存在 `web/dist` 时，后端会自动托管前端静态资源。

建议配置 **HTTPS 域名**，并在环境变量中设置 `PUBLIC_BASE_URL`，以便复制到微信的链接正确。

## 使用流程（微信）

1. 中介登录工作台 → **生成调研链接**（可填客户备注如「张先生-5月」）
2. **复制链接**，粘贴到微信发给租客
3. 租客在微信中打开链接，按步骤点选提交
4. 中介在 **需求列表** 中查看、标记跟进状态并写备注

## 默认账号

首次启动自动创建：`admin` / `admin123`（可通过环境变量修改）。

## API 概览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/auth/login` | 中介登录 |
| GET | `/api/agent/me` | 当前中介（需登录） |
| POST | `/api/survey-links` | 生成调研链接 |
| GET | `/api/submissions` | 需求列表 |
| GET | `/api/public/survey/:token` | 校验链接并获取选项 |
| POST | `/api/public/survey/:token` | 租客提交 |

## 后续扩展

数据表已预留 `agent_id`，便于扩展多中介 SaaS、链接过期、消息通知等能力。

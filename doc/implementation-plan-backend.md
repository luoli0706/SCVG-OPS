# SCVG-OPS 后端实施计划

> 阶段 1：OPS 后端 (Go Echo + GORM + SQLite)
> 路径：`E:/scvg/SCVG-OPS/backend/`

## 目标

搭建 OPS 后端骨架，完成数据模型、核心服务和 REST API，为前端和视小姬提供可联调的基础。本阶段不实现 Git/CI-CD 写回（样式通道的部署环节），仅完成"读取 → 草稿 → 审核 → 应用（知识库直接写 Volume）"链路。

## 与主站后端的对齐约定

| 约定项 | 主站做法 | OPS 沿用 |
|--------|---------|----------|
| Web 框架 | `github.com/labstack/echo/v4` | 一致 |
| ORM | `gorm.io/driver/sqlite` + `gorm.io/gorm` | 一致 |
| .env 加载 | `github.com/joho/godotenv`，多路径 fallback | 一致 |
| JWT | HS256，claims `{cn, is_member}`，24h 过期 | 一致，secret 从 .env 读取（主站为硬编码 `seventhcentury-secret-key`，OPS 需兼容此值以验主站 token） |
| 中间件 | Logger + Recover + CORS | 一致 |
| 路径安全 | `sanitizePath` 防穿越 | 一致 |
| 目录风格 | `config/ models/ controllers/ routes/ services/ middleware/` | 一致（OPS 用 `handlers/` 替代 `controllers/`，语义更清晰） |
| go module 名 | `seventhcenturyvideogroup/...` | `scvg-ops/...` |

## 阶段拆分

### Step 1: 项目骨架与依赖

**交付物**：
- `backend/go.mod`（module 名 `scvg-ops`）
- `backend/main.go`（Echo 启动，多路径 .env 加载，端口 7779）
- `backend/config/database.go`（GORM 初始化 ops.db，AutoMigrate 全部模型）
- `backend/config/config.go`（读取 .env，导出 MainFrontendPath / MainKBPath / JWTSecret / OPSAPIKey）

**验收**：`go run main.go` 启动无报错，打印"Database connected successfully"，监听 7779。

### Step 2: 数据模型

**文件**：`backend/models/`

| 文件 | 模型 | 关键字段 |
|------|------|----------|
| `pending_change.go` | PendingChange | id, type(style/kb), target_path, original, modified, status(draft/pending_review/approved/rejected/applied), author, reviewer, created_at, updated_at, applied_at, metadata |
| `change_review.go` | ChangeReview | id, change_id(FK), reviewer, action(approved/rejected), comment, created_at |
| `kb_metadata.go` | KBMetadata | id, path(unique), title, heading_level, parent_path, references(JSON), tags(JSON), updated_at |
| `component_metadata.go` | ComponentMetadata | id, path(unique), name, props(JSON), css_variables(JSON), category(component/view), updated_at |

**验收**：启动后 ops.db 自动创建对应表。

### Step 3: 鉴权中间件

**文件**：`backend/middleware/auth.go`

- `VerifyToken`：解析主站签发的 JWT（HS256 + 主站 secret），注入 `user_cn`、`is_member` 到 echo context
- `RequireMember`：VerifyToken + 校验 `is_member`
- `RequireAdmin`：VerifyToken + 校验管理员名单（白名单 cn，从 .env 读取）
- `VerifyAPIKey`：校验 `X-OPS-API-Key` header == .env 的 OPS_API_KEY（视小姬专用）

**验收**：无 token 访问受保护路由返回 401；错误 token 返回 401；正确 token 放行。

### Step 4: 文件服务（读取主项目）

**文件**：`backend/services/file_service.go`

- 复用主站 `sanitizePath` 模式
- `ReadFile(basePath, relPath)` — 读 Vue 组件或 Markdown
- `ListComponents(frontendPath)` — 扫描 `frontend/src/components/` 和 `frontend/src/views/`，解析 .vue 文件名
- `ListKBTree(kbPath)` — 复用主站 buildTree 逻辑，返回文件树

**验收**：API 能正确读取主站组件源码和知识库 Markdown，路径穿越攻击被拦截。

### Step 5: 组件服务

**文件**：`backend/services/component_service.go`、`backend/handlers/component_handler.go`

**API**：
```
GET    /api/components                     # 列出组件及元数据
GET    /api/components/:name               # 读取组件源码
POST   /api/components/:name/draft         # 保存样式草稿到 pending_changes
POST   /api/components/:name/submit        # 草稿→pending_review
```

**要点**：
- `:name` 为组件名（如 HomeMenu），后端维护 name→filepath 映射
- 草稿写入时记录 original（当前磁盘内容）+ modified
- 提交审核后 status 锁定，不可再编辑

### Step 6: 知识库服务

**文件**：`backend/services/kb_service.go`、`backend/handlers/kb_handler.go`

**API**：
```
GET    /api/kb/tree                        # 目录树
GET    /api/kb/graph                       # 图谱数据（节点 + 关联）
GET    /api/kb/nodes/:path                 # 读取节点内容
POST   /api/kb/nodes/:path/draft           # 保存草稿
POST   /api/kb/nodes/:path/submit          # 提交审核
POST   /api/kb/nodes                       # 创建节点（提交审核）
DELETE /api/kb/nodes/:path                 # 删除节点（提交审核）
```

**图谱数据构建**：
- 扫描 AI-data-source/，解析每个 .md 首个 `#` 标题作为节点名
- 解析 Markdown 内 `[[内部链接]]` 和 `[文本](路径)` 提取关联
- 缓存到 kb_metadata 表

### Step 7: 审核与应用服务

**文件**：`backend/services/review_service.go`、`backend/handlers/review_handler.go`

**API**：
```
GET    /api/changes                        # 变更列表（筛选）
GET    /api/changes/:id                    # 变更详情（含 diff）
GET    /api/changes/:id/preview            # 预览数据
POST   /api/changes/:id/review             # 审核（approve/reject，管理员）
POST   /api/changes/:id/apply              # 应用已批准变更
```

**应用逻辑（按 type 分流）**：
- `kb`：直接写回 `AI-data-source/`（Volume 挂载），status→applied
- `style`：本阶段仅写回 .vue 源码 + 标记 applied，**Git push + CI/CD 留待后续阶段**（git_service.go 预留接口）

### Step 8: AI API（视小姬专用）

**文件**：`backend/handlers/ai_handler.go`

**API**（全部走 `VerifyAPIKey` 中间件）：
```
POST   /api/ai/tools/list_components
POST   /api/ai/tools/read_component
POST   /api/ai/tools/update_component      # 创建草稿
POST   /api/ai/tools/list_kb_nodes
POST   /api/ai/tools/read_kb_node
POST   /api/ai/tools/update_kb_node        # 创建草稿
POST   /api/ai/tools/list_pending
POST   /api/ai/tools/review_change         # 仅当 AI 携带管理员 cn 时可用
```

**要点**：AI API 是人类 API 的子集封装，author 字段记为 `ai-视小姬`。

### Step 9: 路由组装与启动验证

**文件**：`backend/routes/routes.go`

组装全部路由，应用对应中间件。

**验收**：
- `go build ./...` 通过
- `go run main.go` 启动
- 用 curl 测试：登录态读取组件、创建草稿、提交审核、管理员审核通过、应用变更
- 知识库变更应用后，AI-data-source/ 文件确实被修改

## 依赖清单

```
github.com/labstack/echo/v4
github.com/labstack/echo/v4/middleware
github.com/joho/godotenv
gorm.io/driver/sqlite
gorm.io/gorm
github.com/golang-jwt/jwt/v5
github.com/yuin/goldmark  # Markdown 解析（提取标题、链接、关联）
```

## 范围边界（本阶段不做）

- ❌ Git commit/push 与 CI/CD 触发（git_service.go 仅预留接口签名）
- ❌ 前端（阶段 2）
- ❌ 视小姬 OPS Tools 集成（阶段 3）
- ❌ 容器化部署（阶段 4）
- ❌ 单组件渲染器（前端阶段）

## 风险点

| 风险 | 应对 |
|------|------|
| JWT secret 主站硬编码，OPS 需兼容 | .env 的 JWT_SECRET 默认填 `seventhcentury-secret-key`，与主站一致 |
| Markdown 关联解析复杂度 | 用 goldmark 解析 AST，仅提取 link 节点，不处理复杂语义 |
| 并发写入 pending_changes | SQLite 单写，GORM 事务足够（数十人规模） |

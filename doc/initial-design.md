# SCVG-OPS 运维工具平台设计文档

> 初版设计 · 2026-06-15

## 1. 项目概述

SCVG-OPS 是柒世纪视频组（Seventh Century Video Group）的运维工具平台，用于维护主站项目的页面组件样式和知识库内容。平台提供人类操作界面和 AI（视小姬）操作接口，所有变更经审批后生效。

### 1.1 核心目标

- **组件样式预览与编辑**：读取主站 Vue 组件，在沙箱中实时预览样式变更，审批后部署
- **知识库内容预览与编辑**：以知识图谱方式浏览和编辑 B+ Tree 结构的知识库，审批后实时写入
- **AI 运维能力**：视小姬通过 REST API 操作上述两项服务，简化使用者维护流程

### 1.2 用户角色

| 角色 | 说明 |
|------|------|
| 管理员 | 全部权限：编辑、审核、部署 |
| 成员 | 编辑权限：可提交变更，需审核后生效 |
| 视小姬 (AI) | 通过 OPS API 操作，同等遵循审核流程 |

---

## 2. 整体架构

```
┌─────────────────────────────────────────────────────────┐
│                    nginx 反向代理                         │
│  7thcv.cn → 主站服务                                      │
│  ops.7thcv.cn → OPS 服务 (新增)                           │
└──────────────┬──────────────────────┬────────────────────┘
               │                      │
    ┌──────────▼──────────┐  ┌───────▼────────────────┐
    │   主站前端 SPA       │  │   OPS 前端 SPA (Vue3)   │
    │   (现有, 不变)       │  │   - 组件样式编辑器       │
    │   /ai-assistant      │  │   - 知识图谱编辑器       │
    │     → [进入运维→]    │  │   - 审核面板            │
    └──────────┬──────────┘  │   - 运维对话(视小姬)     │
               │              └───────┬────────────────┘
               │                      │
    ┌──────────▼──────────┐  ┌───────▼────────────────┐
    │   主站后端           │  │   OPS 后端 (Go Echo)     │
    │   Go Echo :7777     │  │   :7779                  │
    │   (现有, 不变)       │  │   - 人类 REST API        │
    └──────────┬──────────┘  │   - AI REST API          │
               │              │   - SQLite (ops.db)      │
               │              │   - 文件读写 + Git 操作   │
               │              └───────┬────────────────┘
    ┌──────────▼──────────┐          │
    │   AI 后端            │  ┌───────▼────────────────┐
    │   TS Express :7778  │  │   视小姬 (OPS 版)        │
    │   (现有, 不变)       │  │   TS Express :7780      │
    │                     │  │   ReACT Agent            │
    │                     │  │   + OPS Tools (新增)     │
    └─────────────────────┘  └─────────────────────────┘
```

### 2.1 服务清单

| 服务 | 技术栈 | 端口 | 说明 |
|------|--------|------|------|
| 主站前端 | Vue 3 + Arco Design | 静态 | 现有，仅加跳转链接 |
| 主站后端 | Go Echo + GORM + SQLite | 7777 | 现有，不变 |
| AI 后端 | TS Express + ReACT | 7778 | 现有，不变 |
| **OPS 前端** | **Vue 3 + Arco Design** | **静态** | **新增** |
| **OPS 后端** | **Go Echo + GORM + SQLite** | **7779** | **新增** |
| **视小姬 (OPS)** | **TS Express + ReACT + OPS Tools** | **7780** | **从 ai-backend 拷贝并扩展** |

### 2.2 设计原则

- **零侵入主站**：主站仅新增一个跳转按钮，不修改现有逻辑
- **服务独立部署**：OPS 各服务独立运行，OPS 故障不影响主站
- **与现有架构一致**：沿用 Go Echo + SQLite + Vue3 技术栈
- **审批优先**：所有变更（人类或 AI）均需人工审批后才生效

---

## 3. 双通道数据流

### 3.1 样式通道（CI/CD，分钟级生效）

适用于 Vue 组件样式变更，需编译后部署。

```
用户/视小姬 → 读取 .vue → 拷贝到 SQLite 草稿
                ↓
单组件预览渲染器（iframe 沙箱）
  - @vue/compiler-sfc 解析 template + style
  - mock props 数据填充
  - 注入主站 CSS 变量上下文
  - 编辑样式 → 仅替换 <style> 节点热重载
                ↓
保存草稿 ──或── 提交审核
                ↓
人工审核（diff 预览 + 渲染效果对比）
                ↓
批准 → 写回 .vue 源码 → git commit & push
                ↓
CI/CD → npm build → 构建镜像 → 部署
```

### 3.2 知识库通道（Volume 实时写入，秒级生效）

适用于 Markdown 知识库变更，AI 后端即时可读。

```
用户/视小姬 → 读取 Markdown → 拷贝到 SQLite 草稿
                ↓
知识图谱 + Markdown 编辑器
  - 树形/脑图可视化 B+ Tree 结构
  - 词条关联图（引用、跨章节链接、标签关系）
  - 变更影响分析（修改影响哪些关联内容）
  - 自动维护索引.md 一致性
                ↓
保存草稿 ──or── 提交审核
                ↓
人工审核（diff 预览 + 关联影响提示）
                ↓
批准 → 直接写入 Volume 挂载的 AI-data-source/
→ AI 后端即时可读，无需构建
```

---

## 4. 数据模型

### 4.1 SQLite 中转表 (ops.db)

#### pending_changes — 变更草稿与审批

| 字段 | 类型 | 说明 |
|------|------|------|
| id | INTEGER PK | 自增主键 |
| type | TEXT | 变更类型：`style` 或 `kb` |
| target_path | TEXT | 文件路径：`frontend/src/components/xxx.vue` 或 `AI-data-source/xxx.md` |
| original | TEXT | 原始内容 |
| modified | TEXT | 修改后内容 |
| status | TEXT | 状态：`draft` → `pending_review` → `approved` / `rejected` → `applied` |
| author | TEXT | 操作者：用户 cn 或 `ai-视小姬` |
| reviewer | TEXT | 审核人（可空） |
| created_at | DATETIME | 创建时间 |
| updated_at | DATETIME | 更新时间 |
| applied_at | DATETIME | 应用时间（可空） |
| metadata | TEXT | JSON：关联影响、变更说明等 |

#### change_reviews — 审核记录

| 字段 | 类型 | 说明 |
|------|------|------|
| id | INTEGER PK | 自增主键 |
| change_id | INTEGER FK | 关联 pending_changes.id |
| reviewer | TEXT | 审核人 cn |
| action | TEXT | `approved` 或 `rejected` |
| comment | TEXT | 审核意见（可空） |
| created_at | DATETIME | 审核时间 |

#### kb_metadata — 知识库元数据缓存

| 字段 | 类型 | 说明 |
|------|------|------|
| id | INTEGER PK | 自增主键 |
| path | TEXT UNIQUE | 文件路径 |
| title | TEXT | 标题（从 Markdown 首个 # 提取） |
| heading_level | INTEGER | 标题层级 |
| parent_path | TEXT | 父节点路径 |
| references | TEXT | 引用关系 JSON |
| tags | TEXT | 标签 JSON |
| updated_at | DATETIME | 缓存更新时间 |

#### component_metadata — 组件元数据缓存

| 字段 | 类型 | 说明 |
|------|------|------|
| id | INTEGER PK | 自增主键 |
| path | TEXT UNIQUE | 组件文件路径 |
| name | TEXT | 组件名称 |
| props | TEXT | Props 定义 JSON |
| css_variables | TEXT | 使用的 CSS 变量列表 JSON |
| category | TEXT | 分类：`component` / `view` |
| updated_at | DATETIME | 缓存更新时间 |

---

## 5. 视小姬 OPS 集成

### 5.1 集成方式

视小姬从主站 `backend/ai-backend/` 拷贝至 `SCVG-OPS/shixiaoji/`，在 ReACT Agent 中新增 OPS Tools，通过 REST API 调用 OPS 后端。

### 5.2 OPS Tools 定义

```
ops_list_components()
  → 列出可编辑的 Vue 组件及其元数据

ops_read_component(path)
  → 读取组件源码

ops_update_component(path, modified, description)
  → 提交样式修改草稿（status: draft）

ops_list_kb_nodes(parent_path?)
  → 列出知识库节点树

ops_read_kb_node(path)
  → 读取知识库内容

ops_update_kb_node(path, modified, description)
  → 提交知识库修改草稿（status: draft）

ops_list_pending(status?)
  → 列出待审核变更

ops_review_change(id, action, comment?)
  → 审核变更（仅管理员，action: approved/rejected）
```

### 5.3 视小姬工作流

```
用户: "把 FAQ 里关于入社流程的内容更新一下"
  ↓
视小姬 ReACT:
  1. ops_list_kb_nodes() → 找到 FAQ 节点
  2. ops_read_kb_node("AI-data-source/常见问答FAQ/入社流程.md") → 读取现有内容
  3. 生成修改方案 → ops_update_kb_node(path, modified, "更新入社流程") → 草稿
  4. 返回用户: "已生成修改方案，请在审核面板确认"
```

---

## 6. 前端页面设计

### 6.1 OPS 前端路由

| 路由 | 页面 | 权限 |
|------|------|------|
| `/` | 仪表盘概览 | 成员 |
| `/components` | 组件列表 | 成员 |
| `/components/:name/edit` | 组件样式编辑器 | 成员 |
| `/knowledge` | 知识图谱浏览 | 成员 |
| `/knowledge/:path/edit` | 知识库内容编辑器 | 成员 |
| `/review` | 审核面板 | 管理员 |
| `/chat` | 视小姬运维对话 | 成员 |

### 6.2 组件样式编辑器

**布局**：三栏式

- **左栏**：组件树导航（组件分类 + 文件列表）
- **中栏**：单组件实时预览（iframe 沙箱渲染器）
- **右栏**：样式编辑面板（CSS 变量编辑 / 源码编辑，可切换）

**单组件渲染器实现**：

1. `@vue/compiler-sfc` 解析 .vue 文件的 `<template>` + `<style>` 段
2. Mock 数据填充 props（组件元数据中的 props 定义生成默认值）
3. 注入主站 CSS 变量上下文（颜色、字号、间距等 design tokens）
4. `createApp` 动态渲染到 iframe 沙箱
5. 样式编辑时仅替换 `<style>` 节点，无需重建组件，实现热重载

### 6.3 知识图谱编辑器

**布局**：双栏式

- **左栏**：知识图谱可视化
  - 默认视图：树形目录（B+ Tree 层级）
  - 切换视图：脑图模式 / 关联图模式
  - 节点着色按类型（H1-H4 不同颜色）
- **右栏**：Markdown 编辑器 + 预览
  - 富文本编辑 + 实时预览
  - 关联影响面板（修改当前节点会影响哪些内容）
  - 索引一致性状态指示器

### 6.4 审核面板

**布局**：列表 + 详情

- 变更列表：状态筛选、作者筛选、类型筛选
- 变更详情：
  - Diff 视图（行级变更高亮）
  - 渲染预览（样式变更：新旧对比；KB 变更：Markdown 预览）
  - 关联影响提示
  - 审核操作：批准 / 驳回 + 意见

### 6.5 运维对话页面

**布局**：聊天 + 侧边面板

- 左侧：视小姬对话界面（与主站 AIAssistant 一致的体验）
- 右侧（自动展开）：变更预览面板
  - 当视小姬生成变更草稿时自动展开
  - 显示 diff + 预览效果
  - 确认 / 拒绝按钮

---

## 7. API 设计

### 7.1 认证

复用主站 JWT 认证体系。OPS 后端验证主站签发的 JWT token，共享相同的 HS256 密钥。

权限级别：
- `member`：读取、编辑、提交审核
- `admin`：读取、编辑、提交审核、审核批准、部署

### 7.2 人类 REST API

#### 组件样式

> 路径参数 `:path` 为组件名称（如 `HomeMenu`），非文件系统路径。OPS 后端维护组件名→文件路径的映射。

```
GET    /api/components                    # 列出组件列表及元数据
GET    /api/components/:path              # 读取组件源码（:path 为组件名）
POST   /api/components/:path/draft        # 保存样式修改草稿
POST   /api/components/:path/submit       # 提交样式修改审核
```

#### 知识库

> 路径参数 `:path` 为知识库节点的相对路径（如 `常见问答FAQ/入社流程`），不含 `AI-data-source/` 前缀和 `.md` 后缀。OPS 后端自动补全。

```
GET    /api/kb/tree                       # 获取知识库目录树
GET    /api/kb/graph                      # 获取知识图谱数据（节点+关联）
GET    /api/kb/nodes/:path                # 读取知识库节点内容
POST   /api/kb/nodes/:path/draft          # 保存知识库修改草稿
POST   /api/kb/nodes/:path/submit         # 提交知识库修改审核
POST   /api/kb/nodes                      # 创建新知识库节点
DELETE /api/kb/nodes/:path                # 删除知识库节点（需审核）
```

#### 审核管理

```
GET    /api/changes                       # 列出变更列表（支持筛选）
GET    /api/changes/:id                   # 获取变更详情（含 diff）
GET    /api/changes/:id/preview           # 获取变更预览数据
POST   /api/changes/:id/review            # 审核变更（approve/reject）
POST   /api/changes/:id/apply            # 应用已批准的变更
```

### 7.3 AI REST API（视小姬专用）

```
POST   /api/ai/tools/list_components      # ops_list_components
POST   /api/ai/tools/read_component       # ops_read_component
POST   /api/ai/tools/update_component     # ops_update_component
POST   /api/ai/tools/list_kb_nodes        # ops_list_kb_nodes
POST   /api/ai/tools/read_kb_node         # ops_read_kb_node
POST   /api/ai/tools/update_kb_node       # ops_update_kb_node
POST   /api/ai/tools/list_pending         # ops_list_pending
POST   /api/ai/tools/review_change        # ops_review_change
```

AI API 使用 API Key 鉴权（与 JWT 分离），视小姬配置文件中存储 API Key。

---

## 8. 部署架构（容器化）

### 8.1 容器规划

| 容器 | 镜像 | 挂载 |
|------|------|------|
| ops-frontend | nginx:alpine | OPS 前端静态文件 |
| ops-backend | golang:alpine | ops.db Volume |
| shixiaoji | node:alpine | AI-data-source Volume（共享） |
| 主站后端 | golang:alpine | AI-data-source Volume（共享）、pics/ Volume |

### 8.2 Volume 挂载

- **AI-data-source**：主站后端容器与视小姬容器共享读写，OPS 后端审批后写入
- **项目源码**：OPS 后端容器挂载主站源码 Volume（Git 操作用）
- **ops.db**：OPS 后端独占

### 8.3 CI/CD 流程（样式通道）

```
OPS 审核批准 → OPS 后端写回 .vue 源码
  → git add & commit & push
  → 触发 CI/CD Pipeline
    → npm install & npm run build
    → docker build 主站前端镜像
    → docker push → k8s rollout / docker-compose up
```

---

## 9. 项目目录结构

```
SCVG-OPS/
├── doc/                          # 设计文档
│   └── initial-design.md         # 本文档
├── frontend/                     # OPS 前端 (Vue3)
│   ├── src/
│   │   ├── components/           # 公共组件
│   │   ├── views/
│   │   │   ├── Dashboard.vue     # 仪表盘
│   │   │   ├── ComponentList.vue # 组件列表
│   │   │   ├── ComponentEditor.vue # 组件样式编辑器
│   │   │   ├── KnowledgeGraph.vue # 知识图谱
│   │   │   ├── KnowledgeEditor.vue # 知识库编辑器
│   │   │   ├── ReviewPanel.vue   # 审核面板
│   │   │   └── OpsChat.vue       # 运维对话
│   │   ├── router/
│   │   ├── stores/               # Pinia stores
│   │   ├── utils/
│   │   └── App.vue
│   ├── package.json
│   └── vite.config.js
├── backend/                      # OPS 后端 (Go Echo)
│   ├── main.go
│   ├── config/
│   │   └── database.go           # SQLite 初始化
│   ├── models/
│   │   ├── pending_change.go
│   │   ├── change_review.go
│   │   ├── kb_metadata.go
│   │   └── component_metadata.go
│   ├── routes/
│   ├── handlers/
│   ├── services/
│   │   ├── component_service.go  # 组件读写 + 渲染
│   │   ├── kb_service.go         # 知识库读写 + 图谱
│   │   ├── review_service.go     # 审核流程
│   │   └── git_service.go        # Git 操作
│   ├── middleware/
│   │   └── auth.go               # JWT + API Key 鉴权
│   ├── go.mod
│   └── go.sum
├── shixiaoji/                    # 视小姬 (从 ai-backend 拷贝)
│   ├── src/
│   │   ├── index.ts
│   │   ├── services/
│   │   │   ├── agent-graph.ts    # ReACT Agent (扩展)
│   │   │   ├── kb-navigator.ts   # KB 导航 (保留)
│   │   │   ├── chat-history.ts   # 聊天历史 (保留)
│   │   │   └── ops-tools.ts      # OPS Tools (新增)
│   │   ├── routes/
│   │   └── config/
│   ├── package.json
│   └── tsconfig.json
├── deploy/                       # 部署配置
│   ├── docker-compose.yml
│   ├── Dockerfile.frontend
│   ├── Dockerfile.backend
│   └── Dockerfile.shixiaoji
├── .gitignore
└── README.md
```

---

## 10. 待后续决策

| 项目 | 说明 |
|------|------|
| OPS 域名 | `ops.7thcv.cn` 或其他 |
| CI/CD 工具选型 | GitHub Actions / GitLab CI / 其他 |
| 容器编排 | Docker Compose（初期）→ K8s（后期） |
| 视小姬 API Key 管理方案 | 环境变量 / 配置文件 / 密钥管理服务 |
| 知识图谱可视化库选型 | D3.js / ECharts / AntV G6 |
| 单组件渲染器细节 | mock 数据策略、Arco Design 主题注入方式 |

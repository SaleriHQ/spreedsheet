# 在线协作多维表格 - 项目说明

> 本文档是项目的完整技术说明，供 AI 辅助开发时快速理解项目上下文。

---

## 一、项目概述

### 1.1 项目定位

- **类型**：在线协作多维表格（类飞书表格 / Notion Database）
- **目标**：技术练手 + 简历亮点
- **规模**：单人开发（MVP 优先，后期可扩展团队）

### 1.2 核心功能

- 网格视图（类 Excel）
- 看板视图
- 表单视图（数据收集）
- 实时协同编辑（多人同时编辑）
- 公式计算
- 字段类型丰富

### 1.3 技术选型

| 模块 | 技术 | 说明 |
|------|------|------|
| 前端框架 | Vue 3 + TypeScript | Composition API + `<script setup>` |
| 构建工具 | Vite | 快速启动 + HMR |
| 路由 | Vue Router | 支持文档 URL 分享 |
| 状态管理 | Pinia | 轻量、Vue 3 原生 |
| 样式 | SCSS | 全局变量注入，无需手动 import |
| 表格渲染 | 自研 DOM | 虚拟滚动、选区模型、简历亮点 |
| 公式引擎 | 手写 Parser | 递归下降，简历亮点 |
| 实时协同 | Yjs | CRDT 协议，冲突自动合并 |
| 后端 | Go + Gin + GORM | 合一架构（HTTP + WebSocket 同进程） |
| 数据库 | PostgreSQL | JSONB 存储行数据 |
| 协同服务 | ghodss/ywebsocket-go | Go 版 y-websocket |
| 认证 | JWT | Access Token + Refresh Token |
| 迁移 | GORM AutoMigrate | 启动时自动同步 |
| 开发 | 本地 | Vite + air，不走 Docker |
| 部署 | Docker | 仅生产环境 |

---

## 二、目录结构

### 2.1 整体结构

```
spreadsheet/
├── frontend/               # Vue 3 前端
├── backend/                # Go 后端
├── docker-compose.yml      # 生产部署
└── README.md
```

### 2.2 前端结构

```
frontend/
├── src/
│   ├── core/               # 核心层（纯 TS，不依赖 Vue）
│   │   ├── TableModel.ts
│   │   ├── SelectionModel.ts
│   │   ├── ClipboardModel.ts
│   │   ├── HistoryModel.ts
│   │   └── FormulaEngine.ts
│   │
│   ├── renderer/            # DOM 渲染层
│   │   ├── TableGrid.vue
│   │   ├── TableHeader.vue
│   │   ├── TableBody.vue
│   │   ├── SelectionOverlay.vue
│   │   ├── FormulaBar.vue
│   │   ├── cellTypes/
│   │   └── components/
│   │
│   ├── composables/         # Vue 组合式函数
│   │   ├── useTable.ts
│   │   ├── useSelection.ts
│   │   ├── useHistory.ts
│   │   ├── useVirtualScroll.ts
│   │   ├── useFormula.ts
│   │   └── useCollaboration.ts
│   │
│   ├── stores/              # Pinia
│   │   ├── tableStore.ts
│   │   ├── uiStore.ts
│   │   ├── authStore.ts
│   │   └── collabStore.ts
│   │
│   ├── views/               # 路由页面
│   ├── components/           # 通用 UI 组件
│   ├── router/
│   ├── api/                 # HTTP 请求（Axios）
│   ├── types/               # TypeScript 类型
│   ├── styles/              # SCSS
│   └── main.ts
├── package.json
├── vite.config.ts          # SCSS additionalData 配置
└── Dockerfile
```

### 2.3 后端结构

```
backend/
├── cmd/
│   └── main.go              # 入口（初始化 + 启动）
│
├── internal/
│   ├── config/              # 配置加载
│   ├── model/               # 数据模型（GORM 结构体）
│   ├── handler/             # 按功能分（直连 GORM，无 Repository 层）
│   │   ├── auth.go
│   │   ├── doc.go
│   │   ├── table.go
│   │   ├── row.go
│   │   └── upload.go
│   ├── middleware/          # JWT / CORS / Logger
│   ├── collab/               # WebSocket 连接管理 + Yjs 持久化
│   └── pkg/                  # 工具（response / errors / jwt）
│
├── .air.toml
├── go.mod
└── Dockerfile
```

### 2.4 样式结构

```
frontend/src/styles/
├── _variables.scss    # 主题变量（颜色/间距/字号/行高）
├── _mixins.scss       # 工具混合器
├── _reset.scss        # CSS 重置
└── index.scss         # 全局样式入口
```

Vite 配置了 `additionalData`，全局注入变量，组件内无需手动 import。

---

## 三、数据库设计

### 3.1 表结构

| 表名 | 说明 | 关键字段 |
|------|------|----------|
| `users` | 用户 | id, email, password, name, avatar |
| `documents` | 文档 | id, owner_id, name, icon |
| `doc_members` | 文档成员 | doc_id, user_id, role |
| `tables` | 子表格 | id, doc_id, name, columns(JSONB), frozen_rows, frozen_cols |
| `rows` | 行数据 | id, table_id, data(JSONB), created_by |
| `operations` | 操作历史 | table_id, user_id, type, payload(JSONB) |
| `doc_collab_states` | Yjs 快照 | doc_id, state(BYTEA) |

### 3.2 设计要点

- **行数据存储**：`data` 字段为 JSONB，格式为 `{"colId": value}`，灵活应对列增删
- **列定义存储**：`columns` 字段为 JSONB，每列为 `{ id, name, type, width }`
- **Yjs 状态**：用 BYTEA 存储二进制状态
- **迁移方式**：GORM AutoMigrate，启动时自动同步模型到数据库

---

## 四、API 设计

### 4.1 认证

| 端点 | 方法 | 说明 |
|------|------|------|
| `/api/auth/register` | POST | 注册 |
| `/api/auth/login` | POST | 登录，返回 access + refresh token |
| `/api/auth/refresh` | POST | 刷新 access token |
| `/api/auth/me` | GET | 获取当前用户信息 |

### 4.2 文档

| 端点 | 方法 | 说明 |
|------|------|------|
| `/api/docs` | GET | 文档列表（分页） |
| `/api/docs` | POST | 创建文档 |
| `/api/docs/:id` | GET | 获取文档详情（含子表格列表） |
| `/api/docs/:id` | PUT | 更新文档（重命名） |
| `/api/docs/:id` | DELETE | 删除文档 |

### 4.3 表格

| 端点 | 方法 | 说明 |
|------|------|------|
| `/api/docs/:id/tables` | GET | 获取文档内所有子表格 |
| `/api/docs/:id/tables` | POST | 创建子表格 |
| `/api/docs/:id/tables/:tid` | PUT | 更新子表格（列定义/冻结设置） |
| `/api/docs/:id/tables/:tid` | DELETE | 删除子表格 |

### 4.4 行

| 端点 | 方法 | 说明 |
|------|------|------|
| `/api/tables/:tid/rows` | GET | 获取行数据（分页/排序/筛选） |
| `/api/tables/:tid/rows` | POST | 新增行 |
| `/api/tables/:tid/rows/:rid` | PUT | 更新行 |
| `/api/tables/:tid/rows/:rid` | DELETE | 删除行 |
| `/api/tables/:tid/rows/batch` | POST | 批量新增 |
| `/api/tables/:tid/rows/batch` | DELETE | 批量删除 |

### 4.5 其他

| 端点 | 方法 | 说明 |
|------|------|------|
| `POST /api/upload` | POST | 文件上传（本地存储） |
| `GET /api/tables/:tid/columns/:cid/options` | GET | 获取选项列表（单选/多选） |
| `GET /api/users/search` | GET | 搜索用户（人员字段选择器） |

### 4.6 协同

```
WebSocket: ws://host/collab/:docId
```

- Yjs 通过 WebSocket 连接，传输二进制 update
- 前端初始化时先 HTTP 拉数据，再 Yjs 连接同步

### 4.7 统一响应格式

```json
{
  "code": 0,
  "message": "",
  "data": {}
}
```

- `code = 0` 表示成功，非 0 表示错误
- 错误时 `message` 字段包含错误描述

---

## 五、路由设计

| URL | 页面 | 说明 |
|-----|------|------|
| `/login` | 登录页 | 未登录时重定向 |
| `/register` | 注册页 | 新用户注册 |
| `/docs` | 文档列表 | 我的文档 |
| `/doc/:id` | 表格编辑器 | 网格视图（默认） |
| `/doc/:id/kanban` | 看板视图 | 同一文档不同视图 |
| `/settings` | 设置页 | 用户设置 |

---

## 六、数据流设计

### 6.1 页面加载

```
1. HTTP GET /api/docs/:id         → 文档元数据 + 列定义
2. HTTP GET /api/tables/:tid/rows → 分页行数据（首屏）
3. WebSocket ws://host/collab/:docId → Yjs 连接（同步协同状态）
```

### 6.2 实时编辑

```
1. 前端编辑 → Yjs doc 更新（本地毫秒级响应）
2. Yjs 自动发送 update（二进制）到 Collab 服务
3. Collab 服务广播给其他人
4. Yjs 触发持久化 → 定时写入 PostgreSQL
```

### 6.3 崩溃恢复

```
应用重启 → 从 PostgreSQL 读取 Yjs 快照 → 恢复内存 → 继续服务
```

---

## 七、公式引擎架构

### 7.1 三阶段流程

```
输入：=SUM(A1:A10) + B2 * 2

第一阶段：词法分析（Lexer）
  → Token 流 [FUNCTION:SUM, LPAREN, RANGE:A1:A10, ...]

第二阶段：语法分析（Parser）
  → AST（抽象语法树）

第三阶段：求值（Evaluator）
  → 计算结果
```

### 7.2 关键设计

- **Parser**：递归下降，150-200 行代码
- **依赖分析**：获取 AST 依赖的单元格列表，检测循环引用
- **求值上下文**：提供 getCell 和 getRange 接口
- **支持范围引用**：`A1:B10` 展开为所有单元格

### 7.3 内置函数

| 类别 | 函数 |
|------|------|
| 数学 | SUM, COUNT, COUNTA, AVG, MAX, MIN |
| 逻辑 | IF, AND, OR, NOT |
| 文本 | CONCATENATE, CONCAT, LEFT, RIGHT, MID, LEN, UPPER, LOWER, TRIM |
| 日期 | TODAY, NOW, YEAR, MONTH, DAY |

---

## 八、开发环境

### 8.1 启动方式

```bash
# 终端 1：前端
cd frontend && pnpm dev

# 终端 2：后端
cd backend && air -c .air.toml
```

### 8.2 依赖

- Node.js 20（前端）
- Go 1.21（后端）
- PostgreSQL 16（数据库）

### 8.3 热更新

- 前端：Vite HMR
- 后端：air 监听文件变化，自动编译重启

### 8.4 数据库

- 后端启动时执行 GORM AutoMigrate，自动同步模型
- 不需要手动运行迁移

---

## 九、Docker 生产部署

### 9.1 架构

```
docker compose up
├── frontend    # Vue 打包 + Nginx
├── api         # Go 服务（HTTP + WebSocket 合一）
└── postgres    # PostgreSQL 16
```

### 9.2 说明

- 仅生产环境使用 Docker
- 开发环境用本地启动，不用 Docker
- Redis 不需要（MVP 阶段）

---

## 十、功能阶段

### 10.1 P0（核心功能）

| 模块 | 功能 |
|------|------|
| 视图 | 网格视图 |
| 字段 | 文本、数字、单选、多选、日期、复选框 |
| 操作 | 行列增删改、冻结行/列、行高列宽调整 |
| 交互 | 单元格选中/编辑、键盘导航、区域选择、复制粘贴 |
| 工具 | 撤销重做、排序、筛选、公式栏、右键菜单 |

### 10.2 P1（进阶功能）

| 模块 | 功能 |
|------|------|
| 视图 | 看板视图、表单视图 |
| 字段 | 人员、手机、邮箱、URL、附件、自动编号、公式 |
| 交互 | 单元格样式、评论、批量填充 |
| 协作 | Yjs 实时协同、虚拟滚动、版本快照、操作历史 |

### 10.3 P2（高级功能）

| 模块 | 功能 |
|------|------|
| 字段 | 关联、查找引用 |
| 视图 | 日历视图 |
| 协作 | 行/列权限、分享链接、多表格文档 |

---

## 十一、重要约定

### 11.1 代码风格

- **前端**：Vue 3 Composition API，全部用 `<script setup>`
- **后端**：Go 标准风格，按功能分文件，不分层（无 Repository 层）

### 11.2 开发原则

- MVP 优先，不做过度设计
- 一个人开发，不需要共享包（类型直接写在各自项目里）
- 本地开发，Docker 仅用于生产
- 简单直接，不过度抽象

### 11.3 文件命名

- **前端 Vue 文件**：PascalCase（如 `TableGrid.vue`）
- **前端 TS/JS 文件**：PascalCase 或 camelCase
- **后端 Go 文件**：snake_case 或 camelCase（统一即可）

### 11.4 枚举值约定

- **前端**：TypeScript string literal type
- **后端**：Go string + 常量定义
- 字段类型统一为字符串：`'text'`, `'number'`, `'select'` 等

---

## 十二、已确认的技术决策

| 决策 | 结论 |
|------|------|
| 前端样式 | SCSS + 全局变量注入 |
| 后端结构 | 按功能分文件，无 Repository 层 |
| 数据库迁移 | GORM AutoMigrate |
| 开发环境 | 本地，不走 Docker |
| 共享包 | 不需要 |
| CI/CD | 不需要 |
| Yjs 服务 | ghodss/ywebsocket-go（Go 合一） |
| Redis | 不需要（MVP） |

---

## 十三、简历亮点（供参考）

```
- 基于 Vue 3 + Go 构建多维表格编辑器，模拟飞书表格核心交互
- 实现虚拟滚动引擎，支持万行数据流畅渲染
- 设计选区模型，支持单元格/区域/多选操作与复制粘贴链
- 实现递归下降 Parser 构建公式引擎，支持 SUM/COUNT/IF 等常用函数与单元格引用
- 集成 Yjs CRDT 实现多人实时协同编辑，冲突自动合并
- 合一架构：HTTP API + WebSocket 协同服务共用 Go 服务
- Docker 容器化生产部署
```

---

## 十四、遇到问题时的参考顺序

1. **功能规划** → 本文档「十、功能阶段」
2. **技术选型** → 本文档「一、项目概述」
3. **API 设计** → 本文档「四、API 设计」
4. **目录结构** → 本文档「二、目录结构」
5. **数据流** → 本文档「六、数据流设计」
6. **开发环境** → 本文档「八、开发环境」

---

最后更新：2026-05-21
---

## API Alignment Notes (2026-05-21)

- Collaboration websocket:
  - `GET /api/collab/:docId` (primary)
  - `GET /collab/:docId` (compatibility route)
- Added endpoint:
  - `GET /api/tables/:tid/columns/:cid/options`
- Batch delete row operation log:
  - uses `row.batch_delete`
  - payload contains `row_ids`, `deleted_count`, `rows_snapshot`

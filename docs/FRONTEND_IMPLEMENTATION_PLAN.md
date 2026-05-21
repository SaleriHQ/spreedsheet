# 前端架构与开发实施计划

最后更新：2026-05-21  
适用项目：在线协作多维表格  
当前前端技术栈：Vue 3 + Vite + TypeScript  
后端状态：核心 API 已实现，Postman 全流程已通过

---

## 1. 这份文档的用途

这份文档是前端开发的“施工图”。它不是单纯列 API，而是告诉你：

- 先开发什么，后开发什么。
- 每个页面需要哪些组件。
- 每个组件负责什么，不负责什么。
- 每个功能依赖哪些后端 API。
- 每一步做到什么程度算完成。
- 初学阶段容易踩哪些坑，以及该如何避免。

建议配合以下文档一起使用：

- `docs/FRONTEND_API_DOC_CN.md`：前端 API 对接细节。
- `docs/CHECKLIST.md`：原始功能清单。
- `docs/FUNCTION.md`：业务流程说明。
- `docs/SPEC.md`：整体系统设计。
- `tests/postman/spreadsheet-api.postman_collection.json`：已通过的接口测试集合。

---

## 2. 项目目标与前端范围

项目目标是做一个在线协作多维表格，类似轻量版 Airtable / 飞书多维表格。

前端第一阶段不追求一次性做完所有高级功能，优先实现“可登录、可管理文档、可进入表格、可增删改查数据”的完整闭环。

### 2.1 P0 必做功能

P0 是前端第一版必须完成的内容。

| 模块 | 功能 | 说明 |
|---|---|---|
| 认证 | 注册、登录、刷新 token、获取当前用户 | 没有登录不能进入业务页面 |
| 文档 | 文档列表、创建文档、查看文档、重命名、删除 | 进入表格编辑器前的入口 |
| 表格 | 加载子表、切换子表、创建子表、删除子表 | 一个文档可以有多个子表 |
| 列 | 添加列、修改列、删除列、调整列宽 | 表格结构来自 columns |
| 行 | 获取行、新增行、修改单元格、删除行、批量操作 | 核心数据编辑能力 |
| 上传 | 通用文件上传、头像上传 | P0 可以先完成 API 封装和基础入口 |
| 错误处理 | 401/403/404/400 提示 | 防止用户不知道发生了什么 |

### 2.2 P1 建议功能

P1 可以在 P0 稳定后继续做。

| 模块 | 功能 | 说明 |
|---|---|---|
| 排序筛选 | 按列排序、按条件筛选 | 后端已支持基础查询参数 |
| 分组 | groupBy 展示 | 可用于看板视图 |
| 协作 | WebSocket 连接、在线状态 | 后端已有路由，前端可逐步接入 |
| 表格体验 | 单元格键盘导航、复制粘贴、多选区域 | 提升可用性 |
| 权限体验 | viewer 只读态、无权限提示 | 后端有权限控制，前端要配合 |

### 2.3 P2 可延期功能

| 模块 | 功能 | 说明 |
|---|---|---|
| 公式 | 公式输入、公式求值、依赖重算 | 后端目前不是完整公式引擎 |
| Lookup | 跨表引用 | 可后置 |
| 高级协作 | 光标、选区、冲突提示、断线恢复 | 需要更细设计 |
| 看板视图 | 按 select 字段分组拖拽 | 可基于 rows + groupBy 实现 |

---

## 3. 推荐开发顺序

这是最重要的一节。按这个顺序做，能减少返工。

### 阶段 0：整理基础工程

目标：把 Vite 默认项目改造成可开发业务系统的基础结构。

要做：

1. 清理默认 `HelloWorld.vue` 示例。
2. 建立目录结构。
3. 安装必要依赖。
4. 配置环境变量。
5. 封装 HTTP 请求。
6. 定义 TypeScript 数据类型。

验收标准：

- `pnpm dev:web` 能正常启动。
- 页面不再显示 Vite 默认内容。
- 能调用 `/health` 或 mock 一个简单 API 请求。

### 阶段 1：认证闭环

目标：用户能注册、登录，并保持登录状态。

开发顺序：

1. 定义 `User/AuthResponse` 类型。
2. 实现 `api/auth.ts`。
3. 实现 `authStore`。
4. 实现登录页。
5. 实现注册页。
6. 实现路由守卫。
7. 实现 token 过期后的 refresh 逻辑。

验收标准：

- 注册成功后能拿到 token。
- 登录成功后进入 `/docs`。
- 刷新页面后仍保持登录。
- token 无效时回到登录页。

### 阶段 2：文档列表

目标：用户登录后看到自己的文档，并能创建/删除文档。

开发顺序：

1. 实现 `api/docs.ts`。
2. 实现 `docStore`。
3. 实现 `DocumentListView.vue`。
4. 实现创建文档弹窗。
5. 实现删除确认弹窗。
6. 点击文档进入 `/docs/:docId` 或 `/doc/:docId`。

验收标准：

- 能显示文档列表。
- 能创建文档。
- 能删除文档。
- 点击文档能进入表格编辑页。

### 阶段 3：表格编辑器骨架

目标：进入文档后，能看到表格页面结构。

开发顺序：

1. 实现 `TableEditorView.vue` 页面布局。
2. 调用 `GET /api/docs/:id` 获取 document + tables。
3. 设置当前表 `activeTableId`。
4. 实现子表 tab 区域。
5. 实现空表格占位。

验收标准：

- 进入 `/doc/:id` 能加载文档详情。
- 能看到文档名和子表 tabs。
- 默认选中第一个 table。

### 阶段 4：表格数据加载与展示

目标：能展示 columns 和 rows。

开发顺序：

1. 实现 `api/tables.ts`。
2. 实现 `api/rows.ts`。
3. 实现 `tableStore`。
4. 实现 `TableGrid.vue`。
5. 实现 `TableHeader.vue`。
6. 实现 `TableBody.vue`。
7. 实现基础 `CellRenderer.vue`。

验收标准：

- columns 能显示成表头。
- rows 能显示成表格行。
- 没有数据时能显示空状态。

### 阶段 5：列操作

目标：用户能添加列、修改列、删除列。

开发顺序：

1. 实现 `ColumnConfigDialog.vue`。
2. 支持选择字段类型。
3. 支持填写字段名、宽度、options。
4. 调用 `PUT /api/docs/:id/tables/:tid` 的 action 模式。
5. 操作成功后更新本地 columns。

验收标准：

- 能添加 text/number/checkbox/select 字段。
- 添加列后表头立即更新。
- select 字段能保存 options。

### 阶段 6：行与单元格编辑

目标：表格真正可编辑。

开发顺序：

1. 新增行按钮。
2. 单元格点击进入编辑态。
3. 根据列类型渲染不同编辑器。
4. 失焦或回车时调用 `PUT /api/tables/:tid/rows/:rid`。
5. 删除行。
6. 批量新增/批量更新/批量删除。

验收标准：

- 能新增一行。
- 能修改文本/数字/布尔值。
- 修改后刷新页面仍存在。
- 能删除单行。

### 阶段 7：上传与用户信息

目标：封装上传 API，并接入需要上传的字段或头像。

开发顺序：

1. 实现 `api/upload.ts`。
2. 实现通用上传函数。
3. 实现头像上传入口。
4. 对 attachment 字段预留 UI。

验收标准：

- 能上传普通文件。
- 能上传头像。
- 返回的 `url` 能展示或保存到单元格。

### 阶段 8：排序、筛选、分页

目标：提升表格查询能力。

开发顺序：

1. 表头添加排序按钮。
2. 调用 rows API 时带上 `sort/order`。
3. 实现筛选面板。
4. filter 序列化为 JSON 字符串。
5. 增加分页或无限加载。

验收标准：

- 点击列头能排序。
- 输入筛选条件后 rows 刷新。
- 页面能正确展示 total/page/pageSize。

### 阶段 9：协作能力

目标：先接入连接状态，再逐步做实时同步。

开发顺序：

1. 实现 `collabStore`。
2. 进入文档时连接 `/api/collab/:docId` 或 `/collab/:docId`。
3. 离开页面时断开连接。
4. 展示连接状态。
5. 后续再接 Yjs 数据同步与 awareness。

验收标准：

- 登录用户能建立协作连接。
- 无权限用户连接失败。
- 页面能显示 connected/disconnected。

---

## 4. 推荐前端目录结构

当前 `apps/web` 是 Vite 默认结构，建议调整为：

```txt
apps/web/src/
  api/
    client.ts
    auth.ts
    docs.ts
    tables.ts
    rows.ts
    upload.ts
    users.ts
    collab.ts

  assets/

  components/
    common/
      AppButton.vue
      AppDialog.vue
      AppInput.vue
      AppSelect.vue
      AppToast.vue
      EmptyState.vue
      LoadingState.vue

    layout/
      AppLayout.vue
      TopBar.vue
      SideNav.vue

    documents/
      DocumentCard.vue
      CreateDocDialog.vue
      DeleteDocDialog.vue

    table/
      TableToolbar.vue
      TableTabs.vue
      TableGrid.vue
      TableHeader.vue
      TableBody.vue
      TableRow.vue
      TableCell.vue
      ColumnConfigDialog.vue
      RowContextMenu.vue

    cells/
      TextCell.vue
      NumberCell.vue
      CheckboxCell.vue
      SelectCell.vue
      DateCell.vue
      AttachmentCell.vue
      FormulaCell.vue
      ReadonlyCell.vue

  composables/
    useAuthGuard.ts
    useTableSelection.ts
    useCellEditing.ts
    useDebounce.ts
    useToast.ts
    useUpload.ts

  router/
    index.ts

  stores/
    authStore.ts
    docStore.ts
    tableStore.ts
    uiStore.ts
    collabStore.ts

  types/
    api.ts
    auth.ts
    document.ts
    table.ts
    row.ts
    upload.ts

  views/
    LoginView.vue
    RegisterView.vue
    DocumentListView.vue
    TableEditorView.vue
    NotFoundView.vue

  App.vue
  main.ts
  style.css
```

---

## 5. 建议安装的前端依赖

当前项目只有 Vue 基础依赖。建议逐步添加：

```bash
pnpm --filter web add vue-router pinia axios
```

可选但很有帮助：

```bash
pnpm --filter web add @vueuse/core
```

如果做图标：

```bash
pnpm --filter web add lucide-vue-next
```

如果后续做协作：

```bash
pnpm --filter web add yjs y-websocket
```

每个依赖的作用：

| 依赖 | 用途 | 是否 P0 必需 |
|---|---|---|
| `vue-router` | 页面路由 | 是 |
| `pinia` | 全局状态管理 | 是 |
| `axios` | HTTP 请求封装 | 是 |
| `@vueuse/core` | 常用组合函数 | 否，但推荐 |
| `lucide-vue-next` | 图标 | 否，但推荐 |
| `yjs` / `y-websocket` | 实时协作 | P1/P2 |

---

## 6. 路由设计

建议路由：

| 路径 | 页面 | 是否需要登录 | 说明 |
|---|---|---|---|
| `/login` | `LoginView` | 否 | 登录 |
| `/register` | `RegisterView` | 否 | 注册 |
| `/docs` | `DocumentListView` | 是 | 文档列表 |
| `/doc/:docId` | `TableEditorView` | 是 | 表格编辑器 |
| `/:pathMatch(.*)*` | `NotFoundView` | 否 | 404 |

路由守卫规则：

1. 没有 token 访问受保护页面，跳转 `/login`。
2. 已登录访问 `/login` 或 `/register`，跳转 `/docs`。
3. 接口返回 `401` 时，先尝试 refresh；refresh 失败再跳登录。

---

## 7. API 封装设计

不要在组件里直接写 `fetch('/api/...')`。建议统一封装。

### 7.1 统一响应类型

```ts
export interface ApiResponse<T> {
  code: number
  message: string
  data: T
}
```

### 7.2 HTTP 客户端职责

`api/client.ts` 应负责：

- 统一 `baseURL`。
- 自动加 `Authorization`。
- 自动解析 `{ code, message, data }`。
- 处理 `401` refresh。
- 把后端错误转成前端可展示的错误。

### 7.3 API 文件划分

| 文件 | 负责接口 |
|---|---|
| `api/auth.ts` | register/login/refresh/me |
| `api/docs.ts` | docs CRUD |
| `api/tables.ts` | tables + columns |
| `api/rows.ts` | rows CRUD + batch |
| `api/upload.ts` | upload/avatar |
| `api/users.ts` | users/search |
| `api/collab.ts` | WebSocket URL 构造 |

---

## 8. TypeScript 数据模型

建议前端严格定义类型，不要全用 `any`。

### 8.1 基础类型

```ts
export type ID = string

export interface User {
  id: ID
  email: string
  name: string
  avatar: string
}
```

### 8.2 文档类型

```ts
export interface Document {
  id: ID
  owner_id: ID
  name: string
  icon: string
  created_at: string
  updated_at: string
}

export interface DocumentWithTables {
  document: Document
  tables: Table[]
}
```

### 8.3 表和列类型

```ts
export type ColumnType =
  | 'text'
  | 'number'
  | 'select'
  | 'multiSelect'
  | 'date'
  | 'checkbox'
  | 'user'
  | 'phone'
  | 'email'
  | 'url'
  | 'attachment'
  | 'autoNumber'
  | 'formula'
  | 'lookup'

export interface Column {
  id: string
  name: string
  type: ColumnType
  width: number
  frozen: boolean
  formula?: string
  options?: string[]
  defaultValue?: unknown
}

export interface Table {
  id: ID
  doc_id: ID
  name: string
  columns: Column[]
  frozen_rows: number
  frozen_cols: number
  created_at: string
  updated_at: string
}
```

### 8.4 行类型

```ts
export type CellValue = string | number | boolean | null | string[] | Record<string, unknown>

export interface Row {
  id: ID
  table_id: ID
  data: Record<string, CellValue>
  created_by: ID
  created_at: string
  updated_at: string
}
```

---

## 9. Store 设计

### 9.1 authStore

职责：

- 保存 `user`。
- 保存 `accessToken` / `refreshToken`。
- 登录、注册、退出。
- 刷新 token。
- 初始化登录状态。

状态建议：

```ts
interface AuthState {
  user: User | null
  accessToken: string
  refreshToken: string
  loading: boolean
}
```

方法建议：

| 方法 | 作用 |
|---|---|
| `register(payload)` | 注册并保存 token |
| `login(payload)` | 登录并保存 token |
| `refresh()` | 刷新 access token |
| `fetchMe()` | 获取当前用户 |
| `logout()` | 清空 token 并跳登录 |

### 9.2 docStore

职责：

- 管理文档列表。
- 创建/更新/删除文档。
- 缓存当前文档。

状态建议：

```ts
interface DocState {
  docs: Document[]
  currentDoc: Document | null
  loading: boolean
  total: number
}
```

### 9.3 tableStore

职责：

- 管理当前文档下的 tables。
- 管理当前 table 的 columns 和 rows。
- 提供行列操作方法。

状态建议：

```ts
interface TableState {
  tables: Table[]
  activeTableId: string
  rows: Row[]
  total: number
  page: number
  pageSize: number
  loading: boolean
  selectedRowIds: string[]
  editingCell: { rowId: string; columnId: string } | null
}
```

核心 getter：

| Getter | 作用 |
|---|---|
| `activeTable` | 当前子表 |
| `columns` | 当前子表 columns |
| `rowMap` | 通过 rowId 快速查 row |

核心 actions：

| Action | 依赖 API | 说明 |
|---|---|---|
| `loadDoc(docId)` | `GET /api/docs/:id` | 加载文档和 tables |
| `loadRows(tableId)` | `GET /api/tables/:tid/rows` | 加载行 |
| `createTable(docId)` | `POST /api/docs/:id/tables` | 创建子表 |
| `deleteTable(docId, tableId)` | `DELETE /api/docs/:id/tables/:tid` | 删除子表 |
| `addColumn(...)` | `PUT /api/docs/:id/tables/:tid` | 添加列 |
| `updateColumn(...)` | `PUT /api/docs/:id/tables/:tid` | 更新列 |
| `deleteColumn(...)` | `PUT /api/docs/:id/tables/:tid` | 删除列 |
| `createRow(tableId, data)` | `POST /api/tables/:tid/rows` | 新增行 |
| `updateRow(tableId, rowId, data)` | `PUT /api/tables/:tid/rows/:rid` | 更新行 |
| `deleteRow(tableId, rowId)` | `DELETE /api/tables/:tid/rows/:rid` | 删除行 |

### 9.4 uiStore

职责：

- 全局 toast。
- 全局弹窗状态。
- 页面 loading。
- 错误提示。

### 9.5 collabStore

P1 再做。职责：

- 连接状态。
- 在线用户。
- WebSocket 连接和断开。
- 后续接 Yjs。

---

## 10. 页面与组件设计

## 10.1 LoginView

职责：

- 输入 email/password。
- 调用 `authStore.login`。
- 登录成功跳转 `/docs`。

依赖：

- `api/auth.login`
- `authStore`
- `vue-router`

验收：

- 输入错误时展示 message。
- 登录成功保存 token。

## 10.2 RegisterView

职责：

- 输入 email/password/name。
- 调用 `authStore.register`。
- 注册成功跳转 `/docs`。

依赖：

- `api/auth.register`
- `authStore`

## 10.3 DocumentListView

职责：

- 展示文档列表。
- 创建文档。
- 删除文档。
- 点击进入文档。

组件拆分：

| 组件 | 作用 |
|---|---|
| `DocumentCard` | 单个文档卡片 |
| `CreateDocDialog` | 创建文档弹窗 |
| `DeleteDocDialog` | 删除确认 |

依赖 API：

- `GET /api/docs`
- `POST /api/docs`
- `DELETE /api/docs/:id`

## 10.4 TableEditorView

职责：

- 表格编辑器主页面。
- 加载文档详情。
- 管理当前 table。
- 承载工具栏、tabs、grid。

组件拆分：

| 组件 | 作用 |
|---|---|
| `TableToolbar` | 顶部操作区，文档名、保存状态、视图切换 |
| `TableTabs` | 子表切换、创建、删除 |
| `TableGrid` | 表格主体 |
| `ColumnConfigDialog` | 字段配置 |

依赖 API：

- `GET /api/docs/:id`
- `GET /api/tables/:tid/rows`
- `POST /api/docs/:id/tables`
- `DELETE /api/docs/:id/tables/:tid`

## 10.5 TableGrid

职责：

- 管理表格布局。
- 协调 header 和 body。
- 接收 columns/rows。
- 处理滚动区域。

不建议做的事：

- 不直接调用 API。
- 不直接处理登录状态。

## 10.6 TableHeader

职责：

- 渲染列头。
- 添加列按钮。
- 列菜单。
- 排序按钮。
- 筛选按钮。
- 拖拽列宽。

依赖：

- `tableStore.addColumn`
- `tableStore.updateColumn`
- `tableStore.deleteColumn`
- `tableStore.loadRows`（排序/筛选后重新加载）

## 10.7 TableBody

职责：

- 渲染行。
- 新增行。
- 删除行。
- 单元格编辑入口。

依赖：

- `tableStore.createRow`
- `tableStore.updateRow`
- `tableStore.deleteRow`

## 10.8 TableCell

职责：

- 根据 column.type 选择具体 cell 组件。
- 管理只读态/编辑态切换。
- 提交编辑结果。

不同类型对应组件：

| 类型 | 组件 | 编辑方式 |
|---|---|---|
| `text` | `TextCell` | input |
| `number` | `NumberCell` | number input |
| `checkbox` | `CheckboxCell` | checkbox |
| `select` | `SelectCell` | select/menu |
| `multiSelect` | `SelectCell` | 多选 |
| `date` | `DateCell` | date input |
| `attachment` | `AttachmentCell` | upload |
| `formula` | `FormulaCell` | text input + 只读结果 |
| `autoNumber` | `ReadonlyCell` | 只读 |

---

## 11. 后端 API 依赖总表

| 前端功能 | API | 调用时机 |
|---|---|---|
| 注册 | `POST /api/auth/register` | 注册提交 |
| 登录 | `POST /api/auth/login` | 登录提交 |
| 刷新 token | `POST /api/auth/refresh` | access token 失效 |
| 当前用户 | `GET /api/auth/me` | 应用初始化 |
| 文档列表 | `GET /api/docs` | 打开 `/docs` |
| 创建文档 | `POST /api/docs` | 点击新建 |
| 文档详情 | `GET /api/docs/:id` | 打开编辑器 |
| 更新文档 | `PUT /api/docs/:id` | 重命名 |
| 删除文档 | `DELETE /api/docs/:id` | 删除确认 |
| 子表列表 | `GET /api/docs/:id/tables` | 需要刷新 tabs |
| 创建子表 | `POST /api/docs/:id/tables` | 新建 tab |
| 更新子表/列 | `PUT /api/docs/:id/tables/:tid` | 列配置变化 |
| 删除子表 | `DELETE /api/docs/:id/tables/:tid` | 删除 tab |
| 行列表 | `GET /api/tables/:tid/rows` | 切换 table/刷新 |
| 新增行 | `POST /api/tables/:tid/rows` | 点击新增行 |
| 更新行 | `PUT /api/tables/:tid/rows/:rid` | 单元格提交 |
| 删除行 | `DELETE /api/tables/:tid/rows/:rid` | 删除单行 |
| 批量新增 | `POST /api/tables/:tid/rows/batch` | 粘贴/导入 |
| 批量更新 | `PUT /api/tables/:tid/rows/batch` | 批量编辑 |
| 批量删除 | `DELETE /api/tables/:tid/rows/batch` | 多选删除 |
| 选项列 | `GET /api/tables/:tid/columns/:cid/options` | select 编辑器打开 |
| 上传文件 | `POST /api/upload` | attachment cell |
| 上传头像 | `POST /api/upload/avatar` | 用户头像 |
| 搜索用户 | `GET /api/users/search` | user 字段/邀请成员预留 |
| 协作连接 | `/api/collab/:docId` | 进入编辑器 |

---

## 12. 单元格编辑流程

以更新文本单元格为例：

1. 用户点击单元格。
2. `tableStore.editingCell = { rowId, columnId }`。
3. `TableCell` 切换为编辑组件。
4. 用户输入新值。
5. 用户按 Enter 或失焦。
6. 前端组装请求：

```ts
updateRow(tableId, rowId, {
  data: {
    [columnId]: value,
  },
})
```

7. 后端返回更新后的 row。
8. 前端替换本地 rows 中对应 row。
9. 退出编辑态。

失败处理：

- 如果返回 `400`，说明类型不匹配或字段不存在，显示后端 message。
- 如果返回 `403`，说明无编辑权限，切换为只读并提示。
- 如果返回 `404`，说明行或表不存在，重新加载数据。

---

## 13. 字段类型与前端校验

前端应该在提交前做基础校验，减少无效请求。

| 类型 | 前端值类型 | 校验建议 |
|---|---|---|
| `text` | string | 允许空字符串 |
| `number` | number | 输入框转 number，空值用 null |
| `checkbox` | boolean | checkbox |
| `select` | string | 必须在 options 内 |
| `multiSelect` | string[] | 每项必须在 options 内 |
| `date` | string | `YYYY-MM-DD` |
| `email` | string | 基础邮箱格式 |
| `url` | string | 基础 URL 格式 |
| `attachment` | array | 上传后保存文件对象或 url |
| `autoNumber` | 不允许写入 | 只读 |
| `formula` | string | 通常以 `=` 开头 |
| `lookup` | 暂缓 | 只读或隐藏 |

---

## 14. 错误处理规范

统一处理响应：

```ts
if (response.code !== 0) {
  throw new Error(response.message || '请求失败')
}
```

建议 UI 行为：

| HTTP 状态 | 前端行为 |
|---|---|
| `400` | 展示具体 message |
| `401` | 尝试 refresh，失败后跳登录 |
| `403` | 展示“没有权限” |
| `404` | 展示“资源不存在”，必要时返回列表页 |
| `500` | 展示“服务异常，请稍后重试” |

---

## 15. 样式与交互建议

这是一个生产力工具，界面应该克制、清晰、密度适中。

建议：

- 不做大面积营销式 hero。
- `/docs` 是工作台，不是官网。
- `/doc/:id` 第一屏就是表格编辑器。
- 按钮用清晰图标 + 简短文字。
- 表格行高固定，建议 36px 或 40px。
- 表头高度固定，建议 40px。
- 单元格内容溢出使用省略号。
- 编辑态要有明显边框。
- loading、empty、error 三种状态必须都有。

---

## 16. 新手开发注意事项

### 16.1 不要一开始就做复杂表格

先做一个普通 HTML table 也可以。等 CRUD 跑通后，再优化虚拟滚动、键盘导航、区域选择。

### 16.2 不要让组件直接操作很多全局状态

建议：

- 页面负责加载数据。
- store 负责 API 和状态。
- 组件负责展示和触发事件。

### 16.3 不要同时做协作和基础 CRUD

先把 HTTP CRUD 做稳。协作是下一层复杂度。

### 16.4 每做完一个阶段就跑 Postman

后端已经有通过基线。当前端报错时，先用 Postman 判断是前端请求问题还是后端问题。

### 16.5 遇到 400 先看 message

后端会返回类似：

```json
{
  "code": 40005,
  "message": "column col_text does not exist",
  "data": null
}
```

这通常说明：

- 没有先创建列。
- row.data 的 key 写错了。
- 值类型和 column.type 不匹配。

---

## 17. 分阶段任务清单

### P0-1 基础工程

- [ ] 删除默认 HelloWorld。
- [ ] 添加 router。
- [ ] 添加 pinia。
- [ ] 添加 axios。
- [ ] 建立 `api/`。
- [ ] 建立 `types/`。
- [ ] 建立 `stores/`。
- [ ] 配置 `.env`。

### P0-2 认证

- [ ] 注册页面。
- [ ] 登录页面。
- [ ] authStore。
- [ ] token 持久化。
- [ ] refresh token。
- [ ] 路由守卫。

### P0-3 文档

- [ ] 文档列表页面。
- [ ] 创建文档弹窗。
- [ ] 删除文档确认。
- [ ] 进入编辑器。

### P0-4 表格编辑器

- [ ] 编辑器页面布局。
- [ ] 加载 document + tables。
- [ ] 子表 tabs。
- [ ] 加载 rows。
- [ ] 展示 columns + rows。

### P0-5 行列操作

- [ ] 添加列。
- [ ] 修改列。
- [ ] 删除列。
- [ ] 新增行。
- [ ] 更新单元格。
- [ ] 删除行。
- [ ] 批量操作。

### P0-6 上传与收尾

- [ ] 通用上传 API 封装。
- [ ] 头像上传 API 封装。
- [ ] 全局错误提示。
- [ ] loading/empty/error 状态。
- [ ] 前端 build 通过。

### P1

- [ ] 排序。
- [ ] 筛选。
- [ ] 分组。
- [ ] 协作连接状态。
- [ ] viewer 只读态。

---

## 18. 每个阶段的验收方式

| 阶段 | 验收方式 |
|---|---|
| 基础工程 | `pnpm --filter web build` 通过 |
| 认证 | 注册/登录/刷新页面仍登录 |
| 文档 | 创建/删除文档后列表正确 |
| 编辑器 | 进入文档能看到表格结构 |
| 行列 | 添加列后能新增和编辑行 |
| 上传 | Postman 和页面上传都成功 |
| 错误处理 | 断 token、无权限、404 都有提示 |

---

## 19. 建议的第一周开发安排

如果你每天开发 2 到 4 小时，可以按这个节奏：

| 天数 | 目标 |
|---|---|
| Day 1 | 装依赖、建目录、封装 API client、建类型 |
| Day 2 | 登录/注册/authStore/路由守卫 |
| Day 3 | 文档列表/创建/删除 |
| Day 4 | 编辑器页面骨架/tabs/加载 rows |
| Day 5 | 表格展示/TableHeader/TableBody/TableCell |
| Day 6 | 新增列/新增行/编辑单元格 |
| Day 7 | 删除行/批量操作/错误处理/build 修复 |

---

## 20. 最推荐的开工顺序

真正开始写代码时，按这个顺序最稳：

1. `types/api.ts`
2. `api/client.ts`
3. `api/auth.ts`
4. `stores/authStore.ts`
5. `router/index.ts`
6. `views/LoginView.vue`
7. `views/RegisterView.vue`
8. `api/docs.ts`
9. `stores/docStore.ts`
10. `views/DocumentListView.vue`
11. `api/tables.ts`
12. `api/rows.ts`
13. `stores/tableStore.ts`
14. `views/TableEditorView.vue`
15. `components/table/TableGrid.vue`

先让主流程跑起来，再慢慢把 UI 做漂亮、把交互做细。对于这个项目，第一目标不是一次写出完美表格，而是先跑通“登录 -> 文档 -> 表格 -> 行列编辑”的闭环。


# 在线协作多维表格 - 功能清单

> 本文档是功能开发清单，包含每个功能点的详细描述、输入输出、后端实现要求，用于指导开发和测试。

---

## 一、认证模块

### 1.1 用户注册

**前端页面**：`/register` → `RegisterView.vue`

**前端调用**：
```typescript
// api/auth.ts
register(data: { email: string; password: string; name: string })
→ POST /api/auth/register
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `Register` | POST `/api/auth/register` | `{ email, password, name }` | `{ code, data: { access_token, refresh_token, expires_in, user } }` | 创建用户，返回 JWT |

**测试要点**：
- [ ] 邮箱格式校验（错误格式返回 400）
- [ ] 邮箱重复检测（已存在返回 400）
- [ ] 密码长度校验（最小 6 位）
- [ ] 注册成功后自动登录
- [ ] 重复提交防抖

---

### 1.2 用户登录

**前端页面**：`/login` → `LoginView.vue`

**前端调用**：
```typescript
login(data: { email: string; password: string })
→ POST /api/auth/login
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `Login` | POST `/api/auth/login` | `{ email, password }` | `{ code, data: { access_token, refresh_token, expires_in, user } }` | 验证密码，返回 JWT |

**测试要点**：
- [ ] 密码错误返回 401
- [ ] 用户不存在返回 401
- [ ] 登录成功跳转到 /docs
- [ ] Token 正确存储到 localStorage

---

### 1.3 Token 刷新

**前端调用**：
```typescript
refresh(data: { refresh_token: string })
→ POST /api/auth/refresh
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `Refresh` | POST `/api/auth/refresh` | `{ refresh_token }` | `{ code, data: { access_token, expires_in } }` | 生成新的 Access Token |

**测试要点**：
- [ ] Refresh Token 过期返回 401
- [ ] 伪造的 Refresh Token 返回 401
- [ ] 刷新后旧 Access Token 仍然有效（短暂窗口期）

---

### 1.4 获取当前用户

**前端调用**：
```typescript
getMe()
→ GET /api/auth/me
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `GetMe` | GET `/api/auth/me` | Header: `Authorization: Bearer <token>` | `{ code, data: { id, email, name, avatar } }` | 返回当前登录用户信息 |

**测试要点**：
- [ ] 无 Token 返回 401
- [ ] Token 过期返回 401
- [ ] 返回正确的用户信息

---

### 1.5 JWT 中间件

**后端实现**：

| 函数 | 说明 | 实现要点 |
|------|------|----------|
| `AuthMiddleware` | Gin 中间件 | 1. 从 Header 提取 Authorization<br>2. 验证 JWT 签名<br>3. 检查过期时间<br>4. 提取 userId 存入 context<br>5. 验证失败返回 401 |

**测试要点**：
- [ ] 无 Header 返回 401
- [ ] Bearer 格式错误返回 401
- [ ] 非法签名返回 401
- [ ] 过期 Token 返回 401
- [ ] 正常 Token 放行，context 可获取 userId

---

## 二、文档管理

### 2.1 获取文档列表

**前端页面**：`/docs` → `DocumentListView.vue`

**前端调用**：
```typescript
// api/docs.ts
getDocs(params?: { page?: number; pageSize?: number })
→ GET /api/docs
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `ListDocs` | GET `/api/docs` | Query: `page`, `pageSize` | `{ code, data: { items: Document[], total, page, pageSize } }` | 获取当前用户的文档列表 |

**测试要点**：
- [ ] 返回该用户创建的文档
- [ ] 返回该用户有权限的文档（doc_members）
- [ ] 分页正确
- [ ] 排序（按 updated_at 倒序）

**数据结构**：
```typescript
interface Document {
  id: string
  name: string
  icon: string
  createdAt: string
  updatedAt: string
}
```

---

### 2.2 创建文档

**前端页面**：`/docs` → `DocumentListView.vue`（新建按钮）

**前端调用**：
```typescript
createDoc(data: { name?: string; icon?: string })
→ POST /api/docs
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `CreateDoc` | POST `/api/docs` | `{ name?, icon? }` | `{ code, data: DocumentWithTables }` | 创建文档 + 默认子表格 |

**测试要点**：
- [ ] 生成唯一 ID（UUID）
- [ ] 默认名称「未命名文档」
- [ ] 默认图标「📄」
- [ ] 自动创建第一个子表格「表1」
- [ ] 自动创建 owner 成员记录
- [ ] 返回完整文档结构

**返回数据结构**：
```typescript
interface DocumentWithTables {
  id: string
  name: string
  icon: string
  createdAt: string
  updatedAt: string
  tables: Table[]  // 默认有一个空表格
}

interface Table {
  id: string
  name: string
  columns: Column[]
  frozenRows: number
  frozenCols: number
}
```

---

### 2.3 获取文档详情

**前端页面**：`/doc/:id` → `TableEditorView.vue`

**前端调用**：
```typescript
getDoc(id: string)
→ GET /api/docs/:id
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `GetDoc` | GET `/api/docs/:id` | Path: `id` | `{ code, data: DocumentWithTables }` | 获取文档详情 + 所有子表格 |

**测试要点**：
- [ ] 返回文档及所有子表格
- [ ] 不返回行数据（行数据单独请求）
- [ ] 文档不存在返回 404
- [ ] 无权限返回 403

---

### 2.4 更新文档

**前端组件**：`TopBar.vue`（文档名称编辑）

**前端调用**：
```typescript
updateDoc(id: string, data: { name?: string; icon?: string })
→ PUT /api/docs/:id
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `UpdateDoc` | PUT `/api/docs/:id` | Path: `id`, Body: `{ name?, icon? }` | `{ code, data: Document }` | 更新文档信息 |

**测试要点**：
- [ ] 仅 owner 可修改
- [ ] 只更新传入的字段
- [ ] 更新 updated_at

---

### 2.5 删除文档

**前端组件**：`DocContextMenu.vue`（更多操作 → 删除）

**前端调用**：
```typescript
deleteDoc(id: string)
→ DELETE /api/docs/:id
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `DeleteDoc` | DELETE `/api/docs/:id` | Path: `id` | `{ code, data: null }` | 删除文档及所有关联数据 |

**测试要点**：
- [ ] 仅 owner 可删除
- [ ] 级联删除：子表格、行数据、成员记录、Yjs 状态
- [ ] 删除后不可恢复

---

## 三、表格操作

### 3.1 获取子表格列表

**前端组件**：`Sidebar.vue`（文档内子表格切换）

**前端调用**：
```typescript
getTables(docId: string)
→ GET /api/docs/:id/tables
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `ListTables` | GET `/api/docs/:id/tables` | Path: `id` | `{ code, data: Table[] }` | 获取文档内所有子表格 |

**测试要点**：
- [ ] 返回所有子表格基本信息
- [ ] 不返回行数据

---

### 3.2 创建子表格

**前端组件**：`Sidebar.vue`（添加子表格按钮）

**前端调用**：
```typescript
createTable(docId: string, data: { name?: string })
→ POST /api/docs/:id/tables
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|
| `CreateTable` | POST `/api/docs/:id/tables` | Path: `id`, Body: `{ name? }` | `{ code, data: Table }` | 创建新子表格 |

**测试要点**：
- [ ] 默认名称「表N」（自动递增）
- [ ] 默认空列数组

---

### 3.3 更新子表格

**前端组件**：`ColumnConfig.vue` / `TableHeader.vue`（列配置、冻结设置）

**前端调用**：
```typescript
updateTable(docId: string, tableId: string, data: {
  name?: string
  columns?: Column[]
  frozenRows?: number
  frozenCols?: number
})
→ PUT /api/docs/:id/tables/:tid
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `UpdateTable` | PUT `/api/docs/:id/tables/:tid` | Path: `id`, `tid`, Body: `{ name?, columns?, frozenRows?, frozenCols? }` | `{ code, data: Table }` | 更新子表格配置 |

**测试要点**：
- [ ] 列配置以 JSONB 形式存储
- [ ] 冻结行/列设置
- [ ] 列顺序调整

**Column 数据结构**：
```typescript
interface Column {
  id: string
  name: string
  type: CellType
  width: number
  frozen?: boolean
  formula?: string
  options?: string[]
  defaultValue?: unknown
}

type CellType =
  | 'text' | 'number' | 'select' | 'multiSelect'
  | 'date' | 'checkbox' | 'user'
  | 'phone' | 'email' | 'url'
  | 'attachment' | 'autoNumber' | 'formula'
  | 'lookup'
```

---

### 3.4 删除子表格

**前端组件**：`Sidebar.vue`（子表格 → 删除）

**前端调用**：
```typescript
deleteTable(docId: string, tableId: string)
→ DELETE /api/docs/:id/tables/:tid
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `DeleteTable` | DELETE `/api/docs/:id/tables/:tid` | Path: `id`, `tid` | `{ code, data: null }` | 删除子表格及所有行数据 |

**测试要点**：
- [ ] 级联删除所有行数据
- [ ] 文档无子表格时不可删除最后一个

---

## 四、行操作

### 4.1 获取行数据

**前端组件**：`TableGrid.vue` / `DataArea.vue`

**前端调用**：
```typescript
getRows(tableId: string, params?: {
  page?: number
  pageSize?: number
  sort?: string        // 列 ID
  order?: 'asc' | 'desc'
  filter?: Record<string, string>  // { colId: value }
})
→ GET /api/tables/:tid/rows
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `ListRows` | GET `/api/tables/:tid/rows` | Path: `tid`, Query: `page, pageSize, sort, order, filter` | `{ code, data: { rows: Row[], total, page, pageSize } }` | 获取行数据（分页） |

**测试要点**：
- [ ] 分页正确
- [ ] 排序正确（数字按数值，文本按字典序）
- [ ] 筛选正确（JSONB 查询）
- [ ] 返回字段完整

**Row 数据结构**：
```typescript
interface Row {
  id: string
  tableId: string
  data: Record<string, unknown>  // { colId: value }
  createdBy?: string
  createdAt: string
  updatedAt: string
}
```

---

### 4.2 新增行

**前端组件**：`TableBody.vue`（底部 + 按钮）/ 右键菜单（插入行）

**前端调用**：
```typescript
createRow(tableId: string, data: { data: Record<string, unknown> })
→ POST /api/tables/:tid/rows
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `CreateRow` | POST `/api/tables/:tid/rows` | Path: `tid`, Body: `{ data }` | `{ code, data: Row }` | 创建新行 |

**测试要点**：
- [ ] 生成唯一 ID
- [ ] 数据校验（类型匹配列定义）
- [ ] 记录 created_by
- [ ] 记录操作历史
- [ ] Yjs 广播

---

### 4.3 更新行

**前端组件**：`CellEditor.vue`（单元格编辑确认）

**前端调用**：
```typescript
updateRow(tableId: string, rowId: string, data: { data: Record<string, unknown> })
→ PUT /api/tables/:tid/rows/:rid
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `UpdateRow` | PUT `/api/tables/:tid/rows/:rid` | Path: `tid`, `rid`, Body: `{ data }` | `{ code, data: Row }` | 更新行数据 |

**测试要点**：
- [ ] 部分更新（只更新传入的字段）
- [ ] 数据类型校验
- [ ] 公式列重新计算
- [ ] 更新 updated_at
- [ ] 记录操作历史
- [ ] Yjs 广播

---

### 4.4 删除行

**前端组件**：`ContextMenu.vue`（右键 → 删除行）/ 选中行 + Delete 键

**前端调用**：
```typescript
deleteRow(tableId: string, rowId: string)
→ DELETE /api/tables/:tid/rows/:rid
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `DeleteRow` | DELETE `/api/tables/:tid/rows/:rid` | Path: `tid`, `rid` | `{ code, data: null }` | 删除行 |

**测试要点**：
- [ ] 记录操作历史
- [ ] Yjs 广播
- [ ] 删除后刷新页面数据

---

### 4.5 批量新增行

**前端组件**：`TableBody.vue`（多行粘贴导入）

**前端调用**：
```typescript
createRowsBatch(tableId: string, data: { rows: { data: Record<string, unknown> }[] })
→ POST /api/tables/:tid/rows/batch
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `CreateRowsBatch` | POST `/api/tables/:tid/rows/batch` | Path: `tid`, Body: `{ rows }` | `{ code, data: { rows: Row[] } }` | 批量创建行 |

**测试要点**：
- [ ] 逐条校验
- [ ] 遇到错误回滚全部
- [ ] 返回成功创建的行

---

### 4.6 批量更新行

**前端组件**：`TableBody.vue`（区域选择后批量修改）

**前端调用**：
```typescript
updateRowsBatch(tableId: string, data: {
  rowIds: string[]
  data: Record<string, unknown>
})
→ PUT /api/tables/:tid/rows/batch
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `UpdateRowsBatch` | PUT `/api/tables/:tid/rows/batch` | Path: `tid`, Body: `{ rowIds, data }` | `{ code, data: { updated: number } }` | 批量更新行 |

**测试要点**：
- [ ] 批量更新指定行
- [ ] 部分更新

---

### 4.7 批量删除行

**前端组件**：`TableBody.vue`（选中多行 → 删除）

**前端调用**：
```typescript
deleteRowsBatch(tableId: string, data: { rowIds: string[] })
→ DELETE /api/tables/:tid/rows/batch
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `DeleteRowsBatch` | DELETE `/api/tables/:tid/rows/batch` | Path: `tid`, Body: `{ rowIds }` | `{ code, data: { deleted: number } }` | 批量删除行 |

---

## 五、列操作

### 5.1 新增列

**前端组件**：`TableHeader.vue`（最右侧 + 按钮）/ `ColumnConfig.vue`（添加列）

**前端调用**：
```typescript
addColumn(docId: string, tableId: string, column: Column)
→ PUT /api/docs/:id/tables/:tid
Body: { action: 'addColumn', column }
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `UpdateTable` | PUT `/api/docs/:id/tables/:tid` | Path: `id`, `tid`, Body: `{ action: 'addColumn', column }` | `{ code, data: Table }` | 添加新列到 columns 数组 |

**测试要点**：
- [ ] 生成唯一列 ID
- [ ] 默认宽度 200
- [ ] 新列出现在最右侧

---

### 5.2 更新列

**前端组件**：`ColumnConfig.vue`（列配置面板 → 保存）

**前端调用**：
```typescript
updateColumn(docId: string, tableId: string, column: Column)
→ PUT /api/docs/:id/tables/:tid
Body: { action: 'updateColumn', column }
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `UpdateTable` | PUT `/api/docs/:id/tables/:tid` | 同上 | 同上 | 更新指定列配置 |

**测试要点**：
- [ ] 列名修改
- [ ] 列宽修改
- [ ] 列类型修改（带数据转换风险提示）
- [ ] 选项列表修改

---

### 5.3 删除列

**前端组件**：`ColumnConfig.vue`（删除列按钮）

**前端调用**：
```typescript
deleteColumn(docId: string, tableId: string, columnId: string)
→ PUT /api/docs/:id/tables/:tid
Body: { action: 'deleteColumn', columnId }
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `UpdateTable` | PUT `/api/docs/:id/tables/:tid` | 同上 | 同上 | 从 columns 数组移除指定列 |

---

### 5.4 调整列宽

**前端组件**：`TableHeader.vue`（拖拽调整宽度）

**前端调用**：
```typescript
updateColumnWidth(docId: string, tableId: string, columnId: string, width: number)
→ PUT /api/docs/:id/tables/:tid
Body: { action: 'updateColumnWidth', columnId, width }
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `UpdateTable` | PUT `/api/docs/:id/tables/:tid` | 同上 | 同上 | 更新列宽度 |

**测试要点**：
- [ ] 宽度最小 60px，最大 500px
- [ ] 防抖延迟调用

---

## 六、排序与筛选

### 6.1 排序

**前端组件**：`TableHeader.vue`（排序图标点击）

**前端调用**：
```typescript
sortRows(tableId: string, params: { sort: string; order: 'asc' | 'desc' })
→ GET /api/tables/:tid/rows?sort=xxx&order=asc
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `ListRows` | GET `/api/tables/:tid/rows` | Query: `sort, order` | `{ code, data: { rows, total } }` | 按指定列排序 |

**测试要点**：
- [ ] 数字列按数值排序
- [ ] 文本列按字典序
- [ ] 复选框列按布尔值
- [ ] 无 sort 参数时按 created_at 排序

---

### 6.2 筛选

**前端组件**：`TableHeader.vue`（筛选图标）/ 筛选面板

**前端调用**：
```typescript
filterRows(tableId: string, filter: Record<string, string>)
→ GET /api/tables/:tid/rows?filter={"colId":"value"}
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `ListRows` | GET `/api/tables/:tid/rows` | Query: `filter`（JSON 字符串） | `{ code, data: { rows, total } }` | 按条件筛选 |

**测试要点**：
- [ ] JSONB 查询：data->>'colId' = 'value'
- [ ] 支持多条件（多次 filter 参数）
- [ ] 返回筛选后总数

---

## 七、实时协同（Yjs）

### 7.1 WebSocket 连接

**前端组件**：`TableEditorView.vue`（初始化时建立连接）

**前端实现**：
```typescript
// composables/useCollaboration.ts
connectToDoc(docId: string) {
  // 1. 初始化 Yjs Doc
  const ydoc = new Y.Doc()

  // 2. 建立 WebSocket 连接
  const provider = new WebsocketProvider(
    WS_BASE_URL + '/collab/' + docId,
    docId,
    ydoc,
    { params: { token: authStore.accessToken } }
  )

  // 3. 监听同步完成
  provider.on('sync', (isSynced) => {
    if (isSynced) {
      // Yjs 状态同步完成
    }
  })

  // 4. 监听远程更新
  ydoc.on('update', (update, origin) => {
    if (origin !== 'remote') return
    // 处理远程更新
  })

  // 5. 监听在线用户（awareness）
  provider.awareness.on('change', () => {
    const states = provider.awareness.getStates()
    // 更新在线用户列表
  })
}
```

**后端实现**：

| 函数 | 说明 | 实现要点 |
|------|------|----------|
| `WebSocketHandler` | 处理 WebSocket 连接 | 1. 验证 JWT<br>2. 加入 docId 对应的 Hub 房间<br>3. 恢复 Yjs 内存状态<br>4. 广播用户加入消息 |
| `Hub` | 连接管理器 | 1. 维护 docId → Clients[] 映射<br>2. 广播消息<br>3. 处理连接/断开 |
| `Persistence` | Yjs 持久化 | 1. 定时（30秒）从内存写入 PostgreSQL<br>2. 应用启动时从 PostgreSQL 恢复 |

**测试要点**：
- [ ] 无 Token 连接失败
- [ ] Token 过期连接失败
- [ ] 连接成功进入对应房间
- [ ] 断线自动重连
- [ ] 重连后状态恢复

---

### 7.2 数据同步

**前端处理**：

| 场景 | 触发 | 处理 |
|------|------|------|
| 本地编辑 | 用户输入 | Yjs 本地更新 + HTTP 持久化 |
| 远程更新 | Yjs update 到达 | 合并到本地 DOM |
| 新用户加入 | sync 事件 | 合并 Yjs 状态到本地 |
| 断线重连 | provider sync | 合并最新状态 |

**后端处理**：

| 函数 | 说明 | 实现要点 |
|------|------|----------|
| `HandleMessage` | 处理 Yjs 消息 | 1. 解析消息类型（update/sync）<br>2. 合并到内存 Doc<br>3. 广播给同房间其他客户端<br>4. 触发持久化 |

**测试要点**：
- [ ] 编辑延迟 < 100ms
- [ ] 跨用户同步延迟 < 500ms
- [ ] 大量更新不卡顿

---

### 7.3 在线状态

**前端组件**：`TopBar.vue`（在线用户头像显示）

**前端实现**：
```typescript
getOnlineUsers() {
  const states = provider.awareness.getStates()
  return Array.from(states.values()).map(state => ({
    userId: state.userId,
    name: state.name,
    avatar: state.avatar,
    cursor: state.cursor,
    color: state.color
  }))
}
```

**后端实现**：

| 函数 | 说明 | 实现要点 |
|------|------|----------|
| `BroadcastAwareness` | 广播在线状态 | 1. 收到用户状态变更<br>2. 广播给同房间其他用户 |

**测试要点**：
- [ ] 显示当前在线用户列表
- [ ] 用户加入/离开实时更新
- [ ] 显示其他用户正在编辑的单元格

---

## 八、公式引擎

### 8.1 公式输入

**前端组件**：`FormulaBar.vue`

**前端实现**：
```typescript
// composables/useFormula.ts
inputFormula(formula: string) {
  // 1. 实时预览（可选）
  // 2. 解析
  const { ast, error } = formulaEngine.parse(formula)
  // 3. 错误提示
  if (error) showError(error)
  // 4. 确认保存
  confirmFormula(ast)
}
```

**核心函数**：

| 函数 | 输入 | 输出 | 说明 |
|------|------|------|------|
| `FormulaEngine.parse` | 公式字符串 | `{ ast: AST, error?: string }` | 词法分析 + 语法分析 |
| `FormulaEngine.evaluate` | AST + EvalContext | `{ value: CellValue, error?: string }` | 求值 |
| `FormulaEngine.getDependencies` | 公式字符串 | `CellReference[]` | 获取依赖单元格 |

**测试要点**：
- [ ] 正确解析简单公式 `=A1+B1`
- [ ] 正确解析函数 `=SUM(A1:A10)`
- [ ] 正确解析嵌套 `=IF(A1>0, B1, C1)`
- [ ] 错误公式显示友好错误信息
- [ ] 循环引用检测并报错

---

### 8.2 公式求值

**公式引擎内部**：

| 函数 | 输入 | 输出 | 说明 |
|------|------|------|------|
| `Lexer.tokenize` | 公式字符串 | `Token[]` | 词法分析 |
| `Parser.parse` | Token 流 | `AST` | 语法分析 |
| `Evaluator.evaluate` | AST + Context | `CellValue` | 求值 |

**内置函数支持**：

| 函数 | 语法 | 示例 |
|------|------|------|
| SUM | `SUM(range)` | `SUM(A1:A10)` |
| COUNT | `COUNT(range)` | `COUNT(A1:A10)` |
| AVG | `AVG(range)` | `AVG(A1:A10)` |
| MAX | `MAX(range)` | `MAX(A1:A10)` |
| MIN | `MIN(range)` | `MIN(A1:A10)` |
| IF | `IF(cond, true_val, false_val)` | `IF(A1>0, "正", "负")` |
| AND | `AND(bool, bool, ...)` | `AND(A1>0, B1<100)` |
| OR | `OR(bool, bool, ...)` | `OR(A1>0, A2>0)` |
| CONCATENATE | `CONCAT(str, str, ...)` | `CONCAT(A1, B1)` |
| LEFT | `LEFT(str, len)` | `LEFT(A1, 5)` |
| RIGHT | `RIGHT(str, len)` | `RIGHT(A1, 3)` |
| LEN | `LEN(str)` | `LEN(A1)` |
| TODAY | `TODAY()` | `TODAY()` |
| NOW | `NOW()` | `NOW()` |

**测试要点**：
- [ ] 算术运算正确
- [ ] 范围引用正确展开
- [ ] 函数计算正确
- [ ] 错误值显示（#REF!, #DIV/0!, #NAME?）

---

### 8.3 依赖追踪

**公式引擎内部**：

| 函数 | 输入 | 输出 | 说明 |
|------|------|------|------|
| `getDependencies` | AST | `CellReference[]` | 提取依赖的单元格 |
| `detectCircularReference` | 单元格 + 依赖图 | `boolean` | 检测循环引用 |

**测试要点**：
- [ ] 依赖单元格变化时自动重算
- [ ] 循环引用报错
- [ ] 跨行/跨列引用正确

---

## 九、看板视图

### 9.1 看板数据加载

**前端页面**：`/doc/:id/kanban` → `KanbanView.vue`

**前端调用**：
```typescript
getKanbanData(tableId: string, groupByColumnId: string)
→ GET /api/tables/:tid/rows?groupBy=col_003
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `ListRows` | GET `/api/tables/:tid/rows` | Query: `groupBy` | `{ code, data: { rows, grouped: { [groupValue]: Row[] } } }` | 返回按分组的数据 |

**测试要点**：
- [ ] 按指定列分组
- [ ] 每组包含该组所有行
- [ ] 空值归为一组

---

### 9.2 卡片拖拽

**前端组件**：`KanbanCard.vue` / `KanbanColumn.vue`

**前端实现**（拖拽库：Vue Draggable）：
```typescript
onDragEnd(evt) {
  // 1. 获取拖拽目标列
  const targetColumn = evt.to.dataset.columnId

  // 2. API 更新行的分组字段
  updateRow(tableId, rowId, {
    data: { [groupByColumnId]: targetColumn }
  })
}
```

**后端实现**：

| 函数 | 说明 | 测试要点 |
|------|------|----------|
| `UpdateRow` | 复用行更新接口 | 分组字段值正确更新 |

**测试要点**：
- [ ] 拖拽后数据更新
- [ ] Yjs 同步
- [ ] 拖拽动画流畅

---

## 十、文件上传

### 10.1 上传文件

**前端组件**：`AttachmentCell.vue`（附件列上传按钮）

**前端调用**：
```typescript
// api/upload.ts
uploadFile(file: File)
→ POST /api/upload
Body: FormData { file }
```

**后端实现**：

| 函数 | 路由 | 输入 | 输出 | 说明 |
|------|------|------|------|------|
| `UploadFile` | POST `/api/upload` | `multipart/form-data` | `{ code, data: { fileId, filename, url, size, mimeType } }` | 上传文件到本地目录 |

**测试要点**：
- [ ] 文件大小限制（10MB）
- [ ] 文件类型限制（图片/文档）
- [ ] 生成唯一文件名
- [ ] 存储到 uploads/{year}/{month}/

---

### 10.2 访问文件

**前端组件**：`AttachmentCell.vue`（附件显示/下载）

**前端实现**：
```html
<a :href="'/api' + file.url" target="_blank">
  {{ file.filename }}
</a>
```

**后端实现**：

| 函数 | 说明 | 测试要点 |
|------|------|----------|
| `StaticFileHandler` | Nginx 直接 Serve | 1. /uploads/* 路径映射<br>2. 文件不存在返回 404 |

---

## 十一、前端核心组件清单

### 11.1 页面组件

| 页面 | 路由 | 主要功能 | 依赖的 API |
|------|------|----------|-----------|
| `LoginView` | `/login` | 登录表单 | `login` |
| `RegisterView` | `/register` | 注册表单 | `register` |
| `DocumentListView` | `/docs` | 文档列表、创建文档 | `getDocs`, `createDoc`, `deleteDoc` |
| `TableEditorView` | `/doc/:id` | 表格编辑器主页面 | `getDoc`, `getRows`, Yjs 连接 |
| `KanbanView` | `/doc/:id/kanban` | 看板视图 | `getKanbanData` |
| `SettingsView` | `/settings` | 用户设置 | `getMe`, `updateUser` |

### 11.2 表格核心组件

| 组件 | 文件 | 功能 | 依赖 |
|------|------|------|------|
| `TableGrid` | `renderer/TableGrid.vue` | 表格整体布局、滚动管理 | `useTable`, `useSelection` |
| `TableHeader` | `renderer/TableHeader.vue` | 列头渲染、排序/筛选按钮 | `useTable` |
| `TableBody` | `renderer/TableBody.vue` | 数据区域容器 | `useVirtualScroll`, `useTable` |
| `CellRow` | `renderer/CellRow.vue` | 单行渲染 | `tableStore` |
| `SelectionOverlay` | `renderer/SelectionOverlay.vue` | 选区边框、填充手柄 | `useSelection` |
| `FormulaBar` | `renderer/FormulaBar.vue` | 公式输入栏 | `useFormula` |
| `ContextMenu` | `renderer/components/ContextMenu.vue` | 右键菜单 | `useTable` |

### 11.3 单元格渲染器

| 组件 | 文件 | 功能 |
|------|------|------|
| `TextCell` | `renderer/cellTypes/TextCell.vue` | 文本显示/编辑 |
| `NumberCell` | `renderer/cellTypes/NumberCell.vue` | 数字显示/编辑 |
| `SelectCell` | `renderer/cellTypes/SelectCell.vue` | 单选下拉 |
| `MultiSelectCell` | `renderer/cellTypes/MultiSelectCell.vue` | 多选下拉 |
| `DateCell` | `renderer/cellTypes/DateCell.vue` | 日期选择 |
| `CheckboxCell` | `renderer/cellTypes/CheckboxCell.vue` | 复选框 |
| `UserCell` | `renderer/cellTypes/UserCell.vue` | 人员选择 |
| `FormulaCell` | `renderer/cellTypes/FormulaCell.vue` | 公式显示 |

### 11.4 Pinia Store

| Store | 文件 | 核心状态 | 核心方法 |
|-------|------|----------|----------|
| `authStore` | `stores/authStore.ts` | `user`, `token`, `isLoggedIn` | `login`, `register`, `logout`, `refresh` |
| `tableStore` | `stores/tableStore.ts` | `columns`, `rows`, `rowOrder` | `loadRows`, `addRow`, `updateCell`, `deleteRow` |
| `uiStore` | `stores/uiStore.ts` | `selection`, `editingCell`, `contextMenu` | `select`, `setEditing`, `showContextMenu` |
| `collabStore` | `stores/collabStore.ts` | `onlineUsers`, `connectionStatus` | `connect`, `disconnect` |

### 11.5 Composables

| Composable | 文件 | 功能 |
|-----------|------|------|
| `useTable` | `composables/useTable.ts` | 表格数据操作 |
| `useSelection` | `composables/useSelection.ts` | 选区逻辑、键盘导航 |
| `useHistory` | `composables/useHistory.ts` | Undo/Redo |
| `useVirtualScroll` | `composables/useVirtualScroll.ts` | 虚拟滚动计算 |
| `useFormula` | `composables/useFormula.ts` | 公式输入/解析 |
| `useCollaboration` | `composables/useCollaboration.ts` | Yjs 连接管理 |
| `useKeyboard` | `composables/useKeyboard.ts` | 全局快捷键 |

---

## 十二、后端函数清单

### 12.1 Auth Handler

| 函数 | 路由 | 认证 | 说明 |
|------|------|------|------|
| `Register` | POST `/api/auth/register` | 否 | 创建用户 |
| `Login` | POST `/api/auth/login` | 否 | 用户登录 |
| `Refresh` | POST `/api/auth/refresh` | 否 | 刷新 Token |
| `GetMe` | GET `/api/auth/me` | 是 | 获取当前用户 |

### 12.2 Doc Handler

| 函数 | 路由 | 认证 | 说明 |
|------|------|------|------|
| `ListDocs` | GET `/api/docs` | 是 | 获取文档列表 |
| `CreateDoc` | POST `/api/docs` | 是 | 创建文档 |
| `GetDoc` | GET `/api/docs/:id` | 是 | 获取文档详情 |
| `UpdateDoc` | PUT `/api/docs/:id` | 是 | 更新文档 |
| `DeleteDoc` | DELETE `/api/docs/:id` | 是 | 删除文档 |
| `ListTables` | GET `/api/docs/:id/tables` | 是 | 获取子表格列表 |
| `CreateTable` | POST `/api/docs/:id/tables` | 是 | 创建子表格 |
| `UpdateTable` | PUT `/api/docs/:id/tables/:tid` | 是 | 更新子表格 |
| `DeleteTable` | DELETE `/api/docs/:id/tables/:tid` | 是 | 删除子表格 |

### 12.3 Row Handler

| 函数 | 路由 | 认证 | 说明 |
|------|------|------|------|
| `ListRows` | GET `/api/tables/:tid/rows` | 是 | 获取行数据 |
| `CreateRow` | POST `/api/tables/:tid/rows` | 是 | 创建行 |
| `UpdateRow` | PUT `/api/tables/:tid/rows/:rid` | 是 | 更新行 |
| `DeleteRow` | DELETE `/api/tables/:tid/rows/:rid` | 是 | 删除行 |
| `CreateRowsBatch` | POST `/api/tables/:tid/rows/batch` | 是 | 批量创建 |
| `UpdateRowsBatch` | PUT `/api/tables/:tid/rows/batch` | 是 | 批量更新 |
| `DeleteRowsBatch` | DELETE `/api/tables/:tid/rows/batch` | 是 | 批量删除 |

### 12.4 Upload Handler

| 函数 | 路由 | 认证 | 说明 |
|------|------|------|------|
| `UploadFile` | POST `/api/upload` | 是 | 上传文件 |

### 12.5 Collab 模块

| 函数 | 说明 | 实现要点 |
|------|------|----------|
| `WebSocketHandler` | WebSocket 连接处理 | 验证 JWT、加入房间 |
| `Hub.Run` | 连接管理器主循环 | 广播消息、管理状态 |
| `Hub.Join` | 用户加入房间 | 恢复状态、广播加入 |
| `Hub.Leave` | 用户离开房间 | 清理状态、广播离开 |
| `Persistence.Save` | 持久化 | 定时写入 PostgreSQL |
| `Persistence.Restore` | 恢复 | 应用启动时从 DB 恢复 |

---

## 十三、错误码规范

### 13.1 HTTP 状态码

| 状态码 | 含义 | 使用场景 |
|--------|------|----------|
| 200 | 成功 | 正常返回 |
| 400 | 参数错误 | 校验失败 |
| 401 | 未认证 | Token 无效/过期 |
| 403 | 无权限 | 无文档访问权限 |
| 404 | 资源不存在 | 文档/表格/行不存在 |
| 500 | 服务器错误 | 未知异常 |

### 13.2 业务错误码

| code | 含义 | 说明 |
|------|------|------|
| 0 | 成功 | - |
| 40001 | 参数错误 | 请求参数校验失败 |
| 40002 | 邮箱格式错误 | - |
| 40003 | 密码格式错误 | 长度不足 |
| 40101 | Token 无效 | 签名验证失败 |
| 40102 | Token 过期 | Access Token 过期 |
| 40103 | Refresh Token 无效 | - |
| 40301 | 无文档权限 | 不是文档成员 |
| 40302 | 无编辑权限 | viewer 角色尝试编辑 |
| 40401 | 文档不存在 | - |
| 40402 | 表格不存在 | - |
| 40403 | 行不存在 | - |
| 40404 | 用户不存在 | - |
| 50001 | 服务器错误 | 未知异常 |

---

最后更新：2026-05-21
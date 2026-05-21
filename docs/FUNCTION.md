# 在线协作多维表格 - 功能业务流程

> 本文档描述项目中各个功能的业务流程和 API 调用顺序，供 AI 辅助开发时理解业务逻辑。

---

## 一、认证模块

### 1.1 用户注册

```
用户操作：
  1. 访问 /register 页面
  2. 填写用户名、邮箱、密码、确认密码
  3. 点击「注册」按钮

前端流程：
  POST /api/auth/register
  Body: { "email": "xxx", "password": "xxx", "name": "xxx" }

后端处理：
  1. 参数校验（邮箱格式、密码长度）
  2. 检查邮箱是否已存在
  3. bcrypt 加密密码
  4. 创建用户记录到 users 表
  5. 生成 JWT（access_token + refresh_token）
  6. 返回用户信息和 Token

返回数据：
  {
    "code": 0,
    "data": {
      "access_token": "eyJ...",
      "refresh_token": "eyJ...",
      "expires_in": 7200,
      "user": { "id": "xxx", "email": "xxx", "name": "xxx", "avatar": "xxx" }
    }
  }

前端处理：
  1. 存储 Token 到 localStorage
  2. 跳转到 /docs 页面
  3. 显示欢迎提示
```

### 1.2 用户登录

```
用户操作：
  1. 访问 /login 页面
  2. 填写邮箱、密码
  3. 点击「登录」按钮

前端流程：
  POST /api/auth/login
  Body: { "email": "xxx", "password": "xxx" }

后端处理：
  1. 参数校验
  2. 查询用户（按邮箱）
  3. bcrypt 比对密码
  4. 生成 JWT
  5. 返回用户信息

返回数据：
  同注册流程

前端处理：
  1. 存储 Token
  2. 跳转到 /docs
```

### 1.3 Token 刷新

```
触发时机：
  - Access Token 即将过期（提前 5 分钟刷新）
  - 接口返回 401 时自动刷新

前端流程：
  POST /api/auth/refresh
  Body: { "refresh_token": "eyJ..." }

后端处理：
  1. 验证 Refresh Token
  2. 生成新的 Access Token
  3. 返回新 Token

返回数据：
  {
    "code": 0,
    "data": {
      "access_token": "新的 token",
      "expires_in": 7200
    }
  }

前端处理：
  1. 替换本地存储的 Access Token
  2. 重试之前的请求
```

### 1.4 JWT 认证流程

```
每次请求时：

前端请求头：
  Authorization: Bearer <access_token>

后端中间件：
  1. 从 Header 提取 Token
  2. 验证 Token 签名
  3. 检查是否过期
  4. 提取 userId 存入 context
  5. 继续处理或返回 401
```

---

## 二、文档管理

### 2.1 获取文档列表

```
用户操作：
  访问 /docs 页面（或点击侧边栏「我的文档」）

前端流程：
  GET /api/docs
  Query: ?page=1&pageSize=20

后端处理：
  1. 从 JWT 提取 userId
  2. 查询该用户创建的文档（owner_id = userId）
  3. 同时查询该用户有权限的文档（doc_members）
  4. 合并去重
  5. 分页返回

返回数据：
  {
    "code": 0,
    "data": {
      "items": [
        {
          "id": "doc_001",
          "name": "销售数据表",
          "icon": "📊",
          "createdAt": "2026-05-21T10:00:00Z",
          "updatedAt": "2026-05-21T12:00:00Z"
        }
      ],
      "total": 15,
      "page": 1,
      "pageSize": 20
    }
  }

前端处理：
  1. 存储到 Pinia documentStore
  2. 渲染文档卡片列表
  3. 显示空状态（无文档时）
```

### 2.2 创建文档

```
用户操作：
  1. 在文档列表页点击「新建文档」按钮
  2. 输入文档名称（可选，默认「未命名文档」）
  3. 点击确认

前端流程：
  POST /api/docs
  Body: { "name": "新文档", "icon": "📄" }

后端处理：
  1. 生成 UUID 作为 docId
  2. 创建文档记录（owner_id = 当前用户）
  3. 创建默认子表格（名称「表1」）
  4. 创建文档成员记录（role = owner）
  5. 返回完整文档信息

返回数据：
  {
    "code": 0,
    "data": {
      "id": "doc_xxx",
      "name": "新文档",
      "icon": "📄",
      "tables": [
        {
          "id": "table_xxx",
          "name": "表1",
          "columns": []
        }
      ]
    }
  }

前端处理：
  1. 跳转到 /doc/doc_xxx
```

### 2.3 获取文档详情

```
用户操作：
  访问 /doc/:id 页面

前端流程：
  GET /api/docs/:id

后端处理：
  1. 查询文档基本信息
  2. 检查用户权限（owner / editor / viewer）
  3. 查询所有子表格列表（不含行数据）
  4. 返回完整结构

返回数据：
  {
    "code": 0,
    "data": {
      "id": "doc_001",
      "name": "销售数据表",
      "icon": "📊",
      "ownerId": "user_xxx",
      "tables": [
        {
          "id": "table_001",
          "name": "Q1 销售",
          "columns": [
            { "id": "col_001", "name": "产品", "type": "text", "width": 200 },
            { "id": "col_002", "name": "销量", "type": "number", "width": 120 }
          ],
          "frozenRows": 1,
          "frozenCols": 0
        }
      ]
    }
  }

前端处理：
  1. 存储到 tableStore
  2. 默认打开第一个子表格
  3. 加载行数据
```

### 2.4 删除文档

```
用户操作：
  1. 在文档卡片上点击「...」更多按钮
  2. 选择「删除」
  3. 确认二次弹窗

前端流程：
  DELETE /api/docs/:id

后端处理：
  1. 检查是否为 owner
  2. 级联删除所有子表、行数据、成员记录
  3. 级联删除 Yjs 状态记录

返回数据：
  { "code": 0, "data": null }

前端处理：
  1. 从列表移除该文档
  2. 跳转到 /docs
```

---

## 三、表格与行操作

### 3.1 获取行数据

```
用户操作：
  进入文档后，加载表格行数据

前端流程：
  GET /api/tables/:tid/rows
  Query: ?page=1&pageSize=100&sort=created_at&order=desc

后端处理：
  1. 查询行数据
  2. 支持排序（按某列值排序）
  3. 支持筛选（JSONB 字段查询）
  4. 返回分页结果

返回数据：
  {
    "code": 0,
    "data": {
      "rows": [
        {
          "id": "row_001",
          "data": {
            "col_001": "苹果",
            "col_002": 1000,
            "col_003": "已完成"
          },
          "createdBy": "user_xxx",
          "createdAt": "2026-05-21T10:00:00Z",
          "updatedAt": "2026-05-21T10:00:00Z"
        }
      ],
      "total": 500,
      "page": 1,
      "pageSize": 100
    }
  }

前端处理：
  1. 存储到 tableStore.rows（Map 结构）
  2. 渲染前 100 行
  3. 注册 Yjs 同步（后续流程）
```

### 3.2 新增行

```
用户操作：
  1. 在最后一行底部点击「+」按钮
  2. 或右键菜单选择「插入行」

前端流程：
  POST /api/tables/:tid/rows
  Body: { "data": { "col_001": "香蕉", "col_002": 800 } }

后端处理：
  1. 根据列定义校验数据类型
  2. 生成 UUID
  3. 插入行数据（JSONB）
  4. 记录操作历史
  5. Yjs 同步（广播给其他人）

返回数据：
  {
    "code": 0,
    "data": {
      "id": "row_new",
      "data": { ... },
      "createdAt": "...",
      "updatedAt": "..."
    }
  }

前端处理：
  1. 添加到 tableStore.rows
  2. DOM 渲染新行
  3. Yjs 同步更新（其他人看到新行）
```

### 3.3 更新单元格

```
用户操作：
  1. 双击单元格进入编辑
  2. 输入内容
  3. 按 Enter 确认（或点击其他单元格）

前端流程：
  PUT /api/tables/:tid/rows/:rid
  Body: { "data": { "col_001": "苹果手机" } }

后端处理：
  1. 类型校验（数字列不能输入文字）
  2. 更新 JSONB 中对应字段
  3. 如果是公式列，重新计算
  4. 更新 updated_at
  5. 记录操作历史
  6. Yjs 同步

返回数据：
  { "code": 0, "data": { "id": "row_001", "data": { ... } } }

前端处理：
  1. 更新 tableStore.rows 中对应单元格
  2. 公式结果重新渲染
  3. Yjs 同步
```

### 3.4 删除行

```
用户操作：
  1. 选中一行
  2. 右键菜单选择「删除行」

前端流程：
  DELETE /api/tables/:tid/rows/:rid

后端处理：
  1. 删除行记录
  2. 记录操作历史
  3. Yjs 同步

返回数据：
  { "code": 0 }

前端处理：
  1. 从 tableStore.rows 删除
  2. DOM 移除该行
  3. Yjs 同步
```

### 3.5 批量操作

```
批量新增：
  POST /api/tables/:tid/rows/batch
  Body: { "rows": [{ "data": {...} }, { "data": {...} }] }

批量更新：
  PUT /api/tables/:tid/rows/batch
  Body: { "rowIds": ["id1", "id2"], "data": { "col_003": "已完成" } }

批量删除：
  DELETE /api/tables/:tid/rows/batch
  Body: { "rowIds": ["id1", "id2"] }
```

---

## 四、列操作

### 4.1 新增列

```
用户操作：
  1. 点击表格最右侧的「+」按钮
  2. 输入列名称
  3. 选择列类型

前端流程：
  PUT /api/docs/:id/tables/:tid
  Body: {
    "columns": [
      { "id": "col_new", "name": "新列", "type": "text", "width": 200 }
    ]
  }

后端处理：
  1. 更新 tables.columns JSONB 字段
  2. 新增列不需要修改 rows 表（JSONB 动态字段）

返回数据：
  { "code": 0, "data": { "columns": [...] } }

前端处理：
  1. 更新 tableStore.columns
  2. 渲染新列头
  3. 新增列默认出现在最后
```

### 4.2 更新列配置

```
用户操作：
  1. 点击列头右侧「...」或双击列头
  2. 弹出列配置面板
  3. 修改列名/类型/宽度等
  4. 点击保存

前端流程：
  PUT /api/docs/:id/tables/:tid
  Body: { "columns": [{ "id": "col_001", "name": "产品名", "width": 250 }] }

后端处理：
  1. 更新 tables.columns 中对应列的配置
  2. 如果类型变更，尝试转换已有数据（可能丢失）

返回数据：
  同上
```

### 4.3 删除列

```
用户操作：
  1. 列配置面板中点击「删除列」
  2. 确认二次弹窗

前端流程：
  PUT /api/docs/:id/tables/:tid
  Body: { "columns": [排除要删除的列] }

后端处理：
  1. 从 columns 数组移除该列定义
  2. rows 表中该列数据保留（JSONB 不会自动删除 key）

前端处理：
  1. 更新 columns
  2. DOM 移除该列
```

### 4.4 调整列宽

```
用户操作：
  鼠标拖拽列头右侧边框

前端流程：
  不调 API，直接更新本地状态
  PUT /api/docs/:id/tables/:tid（延迟 500ms 防抖）

前端处理：
  1. 立即更新 DOM 宽度
  2. 更新 tableStore.columns
  3. 延迟调用 API 保存
```

---

## 五、排序与筛选

### 5.1 排序

```
用户操作：
  点击列头右侧排序图标

前端流程（服务端排序）：
  GET /api/tables/:tid/rows?sort=col_001&order=asc

后端处理：
  1. 按指定列的值排序
  2. 数字列按数值排序
  3. 文本列按字典序排序

前端流程（前端排序，P0 阶段实现）：
  1. tableStore.sort(key, order)
  2. 本地排序 rows Map
  3. DOM 重新渲染

返回数据：
  同获取行数据格式
```

### 5.2 筛选

```
用户操作：
  1. 点击列头右侧筛选图标
  2. 选择筛选条件（等于/包含/大于等）
  3. 输入筛选值
  4. 生效

前端流程：
  GET /api/tables/:tid/rows?filter={"col_001":"苹果"}

后端处理：
  1. 解析 filter JSON
  2. JSONB 查询：data->>'col_001' = '苹果'
  3. 支持多条件 AND

返回数据：
  {
    "rows": [符合条件的行],
    "total": 符合条件总数
  }

前端处理：
  1. tableStore.setFilter(filter)
  2. 本地筛选或重新请求
  3. DOM 显示筛选结果
  4. 顶部显示筛选标签，可一键清除
```

---

## 六、实时协同（Yjs）

### 6.1 建立协同连接

```
用户操作：
  进入 /doc/:id 页面后

前端流程（并行执行）：
  ┌─────────────────────────────────────┐
  │  HTTP 请求（获取初始数据）            │
  │  GET /api/docs/:id                  │
  │  GET /api/tables/:tid/rows          │
  └─────────────────────────────────────┘
                    │
                    ↓
  ┌─────────────────────────────────────┐
  │  WebSocket 连接                      │
  │  ws://host/collab/:docId            │
  │  参数：Authorization: Bearer token │
  └─────────────────────────────────────┘
                    │
                    ↓
  ┌─────────────────────────────────────┐
  │  Yjs Doc 初始化                      │
  │  const ydoc = new Y.Doc()            │
  │  const provider = new WebsocketPro.. │
  │  ydoc.getMap('rows')                │
  └─────────────────────────────────────┘
                    │
                    ↓
  ┌─────────────────────────────────────┐
  │  Yjs Sync 完成                       │
  │  provider.on('sync', (synced) => {  │
  │    // 合并 Yjs 状态到本地            │
  │  })                                 │
  └─────────────────────────────────────┘

后端处理（WebSocket）：
  1. 验证 JWT Token
  2. 提取 userId
  3. 加入该 docId 的 Hub 房间
  4. 查询 doc_collab_states 恢复 Yjs 内存状态
  5. 推送完整状态给新连接用户
  6. 广播「用户加入」消息（awareness）
```

### 6.2 编辑同步

```
用户 A 编辑单元格：

前端：
  1. Yjs 本地更新（毫秒级）
     ydoc.getMap('rows').set('row_001::col_001', '新值')

  2. HTTP 请求（持久化到数据库）
     PUT /api/tables/:tid/rows/:rid
     Body: { "data": { "col_001": "新值" } }

  3. Yjs 自动发送 update（二进制）到服务器
     provider.emit('update', update)

后端（Collab 服务）：
  1. 接收 Yjs update
  2. 合并到内存中的 Yjs Doc
  3. 广播给同一 docId 的其他连接（用户 B、C）
  4. 异步写入 Redis 缓冲
  5. 定时（30秒）从 Redis 刷到 PostgreSQL
```

### 6.3 协同冲突处理

```
场景：用户 A 和 B 同时编辑同一单元格

CRDT 处理机制：
  - Yjs 使用 Last-Write-Wins（LWW）策略
  - 两个 update 都会接受，时间戳决定最终值
  - 用户感知：无感知，数据自动合并

具体流程：
  1. 用户 A 本地更新：A 的值为最终值
  2. 用户 B 本地更新：B 的值为最终值
  3. 两个 update 都发送到服务器
  4. Collab 服务按时间戳合并
  5. 所有客户端收到相同的最终状态
```

### 6.4 断线重连

```
用户 A 断线：
  1. WebSocket 检测到 close
  2. 前端标记 connectionStatus = 'disconnected'
  3. 页面显示「连接中断」提示
  4. 本地编辑仍然可用（Yjs 本地缓存）

用户 A 重连：
  1. WebSocket 自动重连
  2. Collab 服务识别为重连（同 userId + docId）
  3. 推送最新 Yjs 状态
  4. Yjs 本地状态与服务器合并
  5. connectionStatus = 'connected'
  6. 页面提示消失
```

### 6.5 在线状态（Awareness）

```
Yjs Awareness 协议：
  - 每个用户上报自己的状态（userId、用户名、光标位置）
  - 服务广播给所有连接用户
  - 前端渲染「在线用户」头像列表

数据结构：
  {
    "userId": "user_xxx",
    "name": "张三",
    "avatar": "https://...",
    "cursor": { "rowId": "row_001", "colId": "col_002" },
    "color": "#409EFF"  // 随机分配的颜色
  }

前端渲染：
  - 右上角显示在线用户头像
  - 单元格被编辑时，显示该用户的颜色边框
  - 用户离开时，头像消失
```

---

## 七、公式引擎

### 7.1 公式输入流程

```
用户操作：
  1. 选中单元格
  2. 点击公式栏或直接输入 =
  3. 输入公式，如 =SUM(A1:A10)
  4. 按 Enter 确认

前端处理：
  1. 输入时实时显示在公式栏
  2. 预览计算结果（可选）
  3. 确认时解析并求值
  4. 保存到单元格
```

### 7.2 公式解析

```
Parser 解析流程：
  输入：=SUM(A1:A10) + B2 * 2

  第一步：词法分析
    "=" → 忽略
    "SUM" → FUNCTION
    "(" → LPAREN
    "A1" → CELL_REF
    ":" → COLON
    "A10" → CELL_REF
    ")" → RPAREN
    "+" → OPERATOR
    "B2" → CELL_REF
    "*" → OPERATOR
    "2" → NUMBER

  第二步：语法分析（递归下降）
    生成 AST：
    BinaryOpNode(
      operator: '+',
      left: FunctionCallNode(name: 'SUM', args: [RangeNode(A1, A10)]),
      right: BinaryOpNode(operator: '*', left: CellRef(B2), right: Number(2))
    )
```

### 7.3 公式求值

```
Evaluator 求值流程：
  输入：AST + EvalContext

  1. 求值 SUM(A1:A10)：
     - 展开范围 A1:A10 为 [A1, A2, ..., A10]
     - 获取每个单元格的值
     - 求和

  2. 求值 B2 * 2：
     - 获取 B2 单元格的值
     - 乘以 2

  3. 求值两者相加

  4. 返回结果
```

### 7.4 依赖追踪与重算

```
依赖追踪：
  公式 =A1 + B1 依赖 A1 和 B1

  依赖图：
    [公式单元格] → [A1]
    [公式单元格] → [B1]

重算触发：
  当 A1 或 B1 值变化时：
  1. 找到所有依赖它们的公式单元格
  2. 重新计算这些公式
  3. 如果重算后值变化，继续传播

循环引用检测：
  A1 = B1 + 1
  B1 = A1 + 1  ← 循环引用，检测并报错
```

### 7.5 公式与协同

```
公式单元格的特殊性：
  - 公式结果由前端公式引擎计算
  - Yjs 同步的是原始公式字符串（如 =SUM(A1:A10)）
  - 每个人的公式引擎独立计算，结果应该一致

一致性保证：
  - 公式引用的是单元格位置（A1），不是具体值
  - 基础数据同步后，每个人的公式引擎得到相同的输入
  - 计算结果一致
```

---

## 八、看板视图

### 8.1 看板数据来源

```
看板本质：
  - 基于同一个表格的不同展示方式
  - 按某个「单选」或「多选」列分组
  - 每组对应一个看板列

数据请求：
  GET /api/tables/:tid/rows
  + 看板配置：{ "groupBy": "col_003" }  // col_003 是状态列

返回数据处理：
  {
    "rows": [...],
    "grouped": {
      "已完成": [row_001, row_003],
      "进行中": [row_002],
      "未开始": [row_004]
    }
  }
```

### 8.2 看板卡片拖拽

```
用户操作：
  1. 鼠标拖动卡片
  2. 拖到其他列
  3. 释放

前端处理（拖拽开始）：
  1. 卡片样式变为 dragging（旋转+阴影）
  2. 原位置显示虚线占位

前端处理（拖拽中）：
  1. 跟随鼠标移动
  2. 检测目标列
  3. 目标列高亮显示

前端处理（拖拽结束）：
  1. 移除 dragging 样式
  2. API 调用更新行的分组字段值
     PUT /api/tables/:tid/rows/:rid
     Body: { "data": { "col_003": "已完成" } }
  3. Yjs 同步

前端处理（取消拖拽）：
  1. 卡片回到原位置
  2. 无 API 调用
```

---

## 九、文件上传

### 9.1 上传流程

```
用户操作：
  1. 在附件列点击上传按钮
  2. 选择文件

前端流程：
  POST /api/upload
  Content-Type: multipart/form-data
  Body: FormData { file: [File] }

后端处理：
  1. 接收文件流
  2. 生成 UUID 文件名
  3. 保存到服务器本地目录
     /app/uploads/{year}/{month}/{uuid}.{ext}
  4. 返回文件信息

返回数据：
  {
    "code": 0,
    "data": {
      "fileId": "uuid",
      "filename": "report.pdf",
      "url": "/uploads/2025/05/uuid.pdf",
      "size": 1024000,
      "mimeType": "application/pdf"
    }
  }

前端处理：
  1. 更新单元格值
  2. 显示文件图标/下载链接
```

### 9.2 文件访问

```
前端显示附件：
  <a :href="'/api' + file.url" target="_blank">
    {{ file.filename }}
  </a>

Nginx 静态文件服务：
  location /uploads {
    alias /app/uploads;
    add_header Content-Disposition "attachment";
  }
```

---

## 十、常见错误处理

### 10.1 401 未授权

```
触发：
  Token 过期或无效

前端处理：
  1. 尝试刷新 Token
  2. 刷新失败则跳转 /login
  3. 清除本地存储
```

### 10.2 403 无权限

```
触发：
  用户对文档无编辑权限

前端处理：
  1. 弹出提示「您没有编辑权限」
  2. 切换为只读模式
  3. 隐藏编辑相关按钮
```

### 10.3 404 资源不存在

```
触发：
  文档/表格/行被删除

前端处理：
  1. 弹出提示
  2. 跳转回文档列表
```

### 10.4 500 服务器错误

```
触发：
  后端代码异常

前端处理：
  1. 弹出通用提示「服务器错误，请稍后重试」
  2. 控制台输出详细错误
  3. 记录日志
```

---

最后更新：2026-05-21
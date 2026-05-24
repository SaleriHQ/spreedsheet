# Notes 知识库

最后更新：2026-05-22

## 使用规则

- 一条知识点 = 一个独立条目。
- 每个条目都按固定模板写，便于检索和复习。
- 有项目实践时，必须附带代码位置。
- 每次新增条目时，同步更新“索引目录”。

## 索引目录

| ID | 主题 | 分类 | 难度 | 状态 | 最后更新 |
|---|---|---|---|---|---|
| N-001 | Axios 拦截器（request.use / response.use） | 前端 / 网络层 | 中级 | 已沉淀 | 2026-05-22 |

## 条目模板（复制本节）

```md
## [N-XXX] 标题

- 分类：
- 关键词：
- 难度：入门 / 中级 / 高级
- 状态：草稿 / 已沉淀 / 待复核
- 最后更新：

### 1. 知识点介绍

### 2. 代码实际使用点解析
- 核心代码：
- 文件位置：
- 关键逻辑说明：

### 3. 拓展推广可能用法

### 4. 常见坑与排查

### 5. 自测问题（可选）
```

---

## [N-001] Axios 拦截器（request.use / response.use）

- 分类：前端 / 网络层
- 关键词：axios、interceptor、token、401、refresh
- 难度：中级
- 状态：已沉淀
- 最后更新：2026-05-22

### 1. 知识点介绍

Axios 拦截器是请求生命周期中的“中间层”。

- `request.use`：请求发出前执行，可统一改写请求配置。
- `response.use`：响应返回后执行，可统一处理成功结果和错误结果。

基础示例：

```ts
client.interceptors.request.use(
  config => {
    return config
  },
  error => Promise.reject(error)
)

client.interceptors.response.use(
  response => response,
  error => Promise.reject(error)
)
```

关键认知：

- `request.use` 的成功回调必须返回 `config`。
- `response.use` 的失败回调通常要 `Promise.reject(error)`，否则可能吞掉错误。
- 执行顺序：请求拦截器后注册先执行，响应拦截器先注册先执行。

### 2. 代码实际使用点解析

- 核心代码：请求拦截器自动注入 `Authorization`，响应拦截器处理 `401` 自动 refresh。
- 文件位置：[client.ts](E:\workSpace\spreadsheet\apps\web\src\api\client.ts)、[auth.ts](E:\workSpace\spreadsheet\apps\web\src\api\auth.ts)
- 关键逻辑说明：
  - `client.ts` 负责通用通信能力（拦截器、重试、错误处理）。
  - `auth.ts` 负责业务 API 封装（`login/register/getMe` 等）。
  - 遇到 `401` 时尝试 refresh，成功后重放原请求，失败后清 token 并跳登录页。

### 3. 拓展推广可能用法

1. 请求链路追踪：统一注入 `x-request-id`。
2. 重试策略：对 GET 做指数退避重试。
3. 错误码映射：统一将后端错误码转为前端错误类型。
4. 多环境路由：按租户或环境动态设置 header 与 baseURL。
5. 上传专用 client：单独设置超时和进度处理。

### 4. 常见坑与排查

1. 忘记 `return config`：请求链中断。
2. 错误分支不 `reject`：错误被吞掉。
3. `BASE_URL` 与 API 地址混用：路径解析异常。
4. 并发 `401` 多次 refresh：需要单飞机制（已记录在 `docs/FRONTEND_API_TODO.md`）。

### 5. 自测问题（可选）

1. 为什么 `request.use` 必须返回 `config`？
2. 为什么 `response.use` 错误分支建议 `Promise.reject(error)`？
3. 并发 `401` 的竞态如何通过“单飞”解决？

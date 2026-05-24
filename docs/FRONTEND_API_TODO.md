# 前端 API 待办

最后更新：2026-05-22

## [P1] 401 刷新单飞机制（避免并发刷新竞态）

- 状态：`TODO`
- 负责人：`frontend`
- 相关文件：`apps/web/src/api/client.ts`

### 问题描述

当前响应拦截器在遇到 `401` 时会各自独立执行 refresh。
当多个请求同时返回 `401` 时，前端会并发发送多个
`/api/auth/refresh` 请求，可能导致：

- 重复的 refresh 请求流量
- token 覆盖竞态（新旧 token 写入顺序不确定）
- 等待重试请求的行为不一致

### 目标

实现 refresh 的单飞机制，保证同一时刻最多只有一个 refresh 请求在进行。
其他 `401` 请求等待该 refresh 结果，再统一重试。

### 建议实现方案

1. 在 `client.ts` 增加共享状态：
   - `isRefreshing: boolean`
   - `refreshPromise: Promise<string> | null`
   - 待重试请求队列（包含 resolve/reject 回调）
2. 第一个 `401` 到来时，发起 refresh 并保存 promise。
3. refresh 进行期间，后续 `401` 请求进入队列等待。
4. refresh 成功后：
   - 更新本地 token 存储
   - 使用新 token 依次重放队列中的请求
5. refresh 失败后：
   - 清理本地 token
   - 统一 reject 队列中的请求
   - 跳转登录页
6. 在 `finally` 中确保刷新状态被正确清理。

### 验收标准

- 并发 `401` 场景下，`/api/auth/refresh` 最多只发送一次。
- 队列中的请求在 refresh 成功后都且仅重试一次。
- refresh 失败时，队列中的请求都能得到一致失败结果。
- 不出现无限 refresh / retry 循环。
- `pnpm --filter web lint` 与 `pnpm --filter web build` 均通过。

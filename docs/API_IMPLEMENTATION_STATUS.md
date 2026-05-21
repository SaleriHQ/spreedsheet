# API Implementation Status

Last Updated: 2026-05-21

| Area | Item | Status | Notes |
|---|---|---|---|
| Auth | register/login/refresh/me | Done | Stable |
| Docs | list/create/get/update/delete | Done | Owner/member permission enforced |
| Tables | list/create/update/delete | Done | Last-table delete blocked |
| Rows | list/create/update/delete | Done | Type validation + permission checks |
| Rows Batch | create/update/delete | Done | `row.batch_delete` unified |
| Upload | file/avatar | Done | Type and size checks implemented |
| Users | search | Done | Auth required |
| Column Options | `GET /api/tables/:tid/columns/:cid/options` | Done | 400 for non select/multiSelect |
| Collab WS | `/api/collab/:docId` | Done | Primary route |
| Collab WS | `/collab/:docId` | Done | Compatibility route |
| Health | `/health` | Done | Service liveness |
| CI Gate | `go test ./...` | Done | GitHub Action added |

## Verification Snapshot

- `go test ./...` in `apps/api`: Passed
- Postman full collection (`tests/postman/spreadsheet-api.postman_collection.json`): Passed (all requests)
- Cleanup path verified: `DELETE /api/docs/{{docId}}` returns 200 after full flow

## Known Gaps (non-blocking for current frontend)

1. Full y-websocket protocol parity (advanced sync semantics).
2. Advanced lookup/formula backend strategy.
3. Split health checks for app-only vs DB-ready (`/health` + `/ready` style).

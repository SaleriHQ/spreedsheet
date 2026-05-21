# Frontend API Handoff

Last Updated: 2026-05-21

## Base

- Base URL: `{{baseUrl}}`
- Protected APIs require: `Authorization: Bearer <access_token>`
- Unified payload shape: `{ code, message, data }`

## Core Endpoints

### Auth
- `POST /api/auth/register`
- `POST /api/auth/login`
- `POST /api/auth/refresh`
- `GET /api/auth/me`

### Documents
- `GET /api/docs?page=1&pageSize=20`
- `POST /api/docs`
- `GET /api/docs/:id`
- `PUT /api/docs/:id`
- `DELETE /api/docs/:id`

### Tables
- `GET /api/docs/:id/tables`
- `POST /api/docs/:id/tables`
- `PUT /api/docs/:id/tables/:tid`
- `DELETE /api/docs/:id/tables/:tid`

### Rows
- `GET /api/tables/:tid/rows?page=1&pageSize=20`
- `POST /api/tables/:tid/rows`
- `PUT /api/tables/:tid/rows/:rid`
- `DELETE /api/tables/:tid/rows/:rid`
- `POST /api/tables/:tid/rows/batch`
- `PUT /api/tables/:tid/rows/batch`
- `DELETE /api/tables/:tid/rows/batch`

### Column Options
- `GET /api/tables/:tid/columns/:cid/options`
  - `400` when column type is not `select` / `multiSelect`
  - `404` when table/column does not exist

### Upload & Users
- `POST /api/upload`
- `POST /api/upload/avatar`
- `GET /api/users/search?q=xxx&limit=10`

### Collaboration WebSocket
- Primary: `GET /api/collab/:docId`
- Compatibility: `GET /collab/:docId`
- Both enforce same auth behavior.

## Error Semantics (important)

- `401`: invalid/missing token
- `403`: authenticated but no document permission
- `404`: resource not found (doc/table/row/column)
- `400`: invalid request shape or invalid business input


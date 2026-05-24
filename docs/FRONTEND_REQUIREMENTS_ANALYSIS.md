# Frontend Requirements Analysis (Docs-Aligned)

Last Updated: 2026-05-22

## 1. Current Status

Based on current code in `apps/web/src`:

- Router exists with routes: `/login`, `/register`, `/docs`, `/doc/:docId`.
- Pinia is installed and initialized.
- Only one store exists: `authStore`.
- Auth API wrappers exist: `register/login/refresh/me`.
- `DocumentListView` and `TableEditorView` are placeholders.
- Generic table/domain stores and editor components are not implemented yet.

Conclusion: frontend has a bootstrap skeleton, but not a complete feature architecture implementation.

## 2. Scope and Milestones

### P0 (must have)

- Authentication flow:
  - Register / login / keep session / logout.
  - Route guard and token refresh flow.
- Document workspace:
  - List docs, create doc, delete doc, open doc editor route.
- Table editor baseline:
  - Load doc + tables.
  - Load rows for active table.
  - Basic row CRUD.
  - Basic column operations (add/update/delete through table update API).
- Error and loading states:
  - Unified API error handling and user-friendly feedback.

### P1 (next)

- Sort / filter / grouped query integration.
- Batch row operations (create/update/delete).
- File and avatar upload UX integration.
- User search integration for user-type fields.
- WebSocket connection status for collaboration.

### P2 (later)

- Rich spreadsheet interactions (keyboard nav, range select, clipboard).
- Full collaboration behavior (awareness/cursor/detail sync).
- Formula/lookup advanced frontend UX.
- View modes (kanban/form) with deeper interaction.

## 3. Frontend Layer Design

### Layer A: Application Shell

- `main.ts`: mount app, install router/pinia.
- `App.vue`: app frame, top-level lifecycle (rehydrate session by `fetchMe`).

### Layer B: Routing and Access Control

- `router/index.ts`: route table and auth guard.
- Guard strategy:
  - Protected routes require token.
  - Auth pages redirect to `/docs` when already logged in.

### Layer C: State Management (Pinia)

Required stores:

- `authStore` (exists):
  - user/session state, login/register/fetchMe/logout.
- `docStore` (new):
  - docs list, create/delete/update, loading/empty states.
- `tableStore` (new):
  - current doc tables, active table, rows, query state, row/column actions.
- `uiStore` (new):
  - global toast/dialog/loading flags.
- `collabStore` (new, P1):
  - WebSocket lifecycle and collaboration status/users.

### Layer D: API Access

Keep API calls inside `src/api/*`, not in view components.

- Existing: `client.ts`, `auth.ts`.
- To add:
  - `docs.ts`
  - `tables.ts`
  - `rows.ts`
  - `upload.ts`
  - `users.ts`
  - `collab.ts`

### Layer E: Views and Components

- Views (route-level orchestration):
  - `LoginView`
  - `RegisterView`
  - `DocumentListView`
  - `TableEditorView`
- Components (presentation/interaction):
  - `documents/*` for docs list operations.
  - `table/*` for tabs/grid/header/body/menus.
  - `cells/*` for type-specific cell editors.
  - `common/*` shared primitives.

## 4. API Dependency Mapping

### Auth

- `POST /api/auth/register`
- `POST /api/auth/login`
- `POST /api/auth/refresh`
- `GET /api/auth/me`

### Docs

- `GET /api/docs`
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

- `GET /api/tables/:tid/rows`
- `POST /api/tables/:tid/rows`
- `PUT /api/tables/:tid/rows/:rid`
- `DELETE /api/tables/:tid/rows/:rid`
- `POST /api/tables/:tid/rows/batch`
- `PUT /api/tables/:tid/rows/batch`
- `DELETE /api/tables/:tid/rows/batch`

### Other

- `GET /api/tables/:tid/columns/:cid/options`
- `POST /api/upload`
- `POST /api/upload/avatar`
- `GET /api/users/search`
- WebSocket: `/api/collab/:docId` (primary), `/collab/:docId` (compatibility)

## 5. Data Ownership Rules

- View components:
  - Orchestrate page lifecycle.
  - Trigger store actions.
  - Avoid direct low-level API call logic.
- Stores:
  - Own mutable domain state.
  - Own async actions that mutate state.
- API modules:
  - Own HTTP request/response typing and endpoint binding.
- Presentational components:
  - Receive props/emit events.
  - Avoid business persistence logic.

## 6. Suggested Implementation Sequence

1. Add typed API modules: `docs/tables/rows/upload/users/collab`.
2. Build `docStore`.
3. Build `tableStore` with active table + row load.
4. Replace `DocumentListView` placeholder with docs list + create/delete.
5. Replace `TableEditorView` placeholder with doc/tables/rows skeleton.
6. Add basic row CRUD actions and UI bindings.
7. Add basic column actions through `PUT /api/docs/:id/tables/:tid`.
8. Add global `uiStore` and normalized error UX.
9. Add P1 features (query, batch, upload, collab status).

## 7. Risks and Decisions to Keep Stable

- Keep backend response envelope assumptions stable: `{ code, message, data }`.
- Keep route contract stable: `/doc/:docId`.
- Keep row data keyed by column id only.
- Do not start with complex spreadsheet UX before CRUD path is stable.

## 8. Deliverables Added in This Step

- This analysis doc: `docs/FRONTEND_REQUIREMENTS_ANALYSIS.md`
- Draw.io diagrams:
  - `drawio/前端架构分层设计.drawio`
  - `drawio/前端组件依赖设计.drawio`


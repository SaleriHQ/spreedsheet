# Postman Regression Baseline

Last Updated: 2026-05-21
Collection: `tests/postman/spreadsheet-api.postman_collection.json`
Environment: `tests/postman/local.postman_environment.json`

## Run Scope

Flow:
1. Health
2. Register/Login/Refresh/Me
3. Create/Get/Update/List Doc
4. Tables CRUD (create second table + delete second table)
5. Add columns (text/number/checkbox)
6. Get column options (non-option column expects 400)
7. Row CRUD + batch create/update/delete
8. Upload file + upload avatar
9. Search users
10. Cleanup delete doc

## Latest Baseline (Passed)

- Result: ALL PASSED
- Failed: 0
- Scope: Full collection run (functional + cleanup)
- Critical variables captured:
  - `accessToken`
  - `refreshToken`
  - `docId`
  - `tableId`
  - `rowId`
  - `secondTableId`
  - `deleteRowId`

## Notes

- Upload requests require real local file selection in Postman (`form-data` + key `file` + type `File`).
- If upload paths/files are not configured correctly, upload cases may fail with `file is required`.
- Cleanup must succeed (`DELETE /api/docs/{{docId}}` returns 200).

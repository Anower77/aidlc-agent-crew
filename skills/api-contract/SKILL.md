---
name: api-contract
description: Format for contracts/api.md, the single source of truth between frontend and backend. Architect writes it; others read it.
---

# api-contract

Output: `contracts/api.md`.

## Header
```markdown
# API Contract
- Base URL: <from architecture>
- Auth: <e.g. Bearer token in Authorization header>
- Content type: application/json
- Naming: <snake_case | camelCase>
- Version: v1

## Error format (all errors)
{ "error": { "code": "STRING_CODE", "message": "human text", "details": [] } }

## Common error codes
| HTTP | code | When |
|------|------|------|
| 400 | VALIDATION_ERROR | request violates contract |
| 401 | UNAUTHENTICATED | missing/invalid token |
| 403 | FORBIDDEN | not allowed |
| 404 | NOT_FOUND | |
| 500 | INTERNAL_ERROR | |
```

## Endpoint block (repeat per endpoint)
```markdown
### POST /v1/auth/signup
- R-IDs: R-01
- Auth: none
- Request body:
  | field | type | required | rules |
  |-------|------|----------|-------|
  | email | string | yes | valid email |
  | password | string | yes | min 8 chars |
- Success: 201
  { "id": "string", "email": "string", "token": "string" }
- Errors:
  | status | code | when |
  |--------|------|------|
  | 409 | EMAIL_TAKEN | email exists |
  | 400 | VALIDATION_ERROR | invalid field |
```

## Rules
- Every endpoint lists R-IDs. Every `APPROVED` requirement that needs an API has at least one endpoint.
- If none need an API, do not write this file. The architecture sets the backend root to none.
- No endpoint without an approved requirement. Skip `[DEPRECATED]` ones.
- Specify for each field: type, required, rules. For each response: exact JSON shape and status code.
- List error cases per endpoint using the common error format.
- Use the naming style stated in the header everywhere.
- Contract changes: only architect edits. When changing an existing endpoint, note `Changed: <date> <reason>` under it. If it is already being built or is built, create a handoff to each affected engineer.
- Keep it as plain markdown. No OpenAPI unless architecture explicitly chooses it.

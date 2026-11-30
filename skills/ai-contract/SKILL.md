---
name: ai-contract
description: Format for contracts/ai.md, the single source of truth for AI/LLM integration between the backend, the AI engineer, and the frontend. The architect writes it. Everyone else reads it.
---

# ai-contract

Output: `contracts/ai.md`. Used by the architect.

## Steps
### 1. Check AI is needed
- If no approved requirement needs AI or LLM features, do not write the file.

### 2. Write the header
- Use the Header format below.

### 3. Write the tool definitions
- One block per tool, in the Tool format below.
- Every approved requirement that needs AI has at least one tool.

### 4. Write the query generation rules (if applicable)
- Only when the AI must generate database queries.
- Use the Query generation format below.

### 5. Check it
- Every tool lists its R-IDs.
- Every parameter has a type, required or optional, and rules.
- Every tool return has the exact JSON shape.
- The system prompt template is written.
- Error cases are listed.

## Format: header
```
# AI Contract
- Provider: <from architecture, e.g. OpenAI, Anthropic, Google>
- Model: <from architecture, e.g. gpt-4o, claude-sonnet-4-20250514>
- Backend module: <ai folder path, e.g. api/app/ai/>
- Chat endpoint: <the API endpoint that receives user messages, e.g. POST /v1/chat>
- Auth: <same as API contract auth>

## System prompt
<The exact system prompt template. Use {placeholders} for dynamic parts like schema.>

## Error format (AI errors)
- Provider timeout: return 503 AI_PROVIDER_TIMEOUT
- Provider error: return 502 AI_PROVIDER_ERROR
- Unsafe query: return 422 UNSAFE_QUERY
- Unknown tool: return 400 UNKNOWN_TOOL
```

## Format: tool
```
### Tool: get_low_stock_products
- R-IDs: R-05
- Description: Returns products with stock below the given threshold
- Parameters:
  - threshold: integer, required, min 0
- Returns:
  { "products": [{ "id": "string", "name": "string", "stock": 0 }] }
- Errors:
  - VALIDATION_ERROR: threshold is negative
```

## Format: query generation
```
## Query generation
- Allowed verbs: SELECT only
- Schema source: <database introspection | checked-in file>
- Tables exposed: <list, or "all" with exclusions>
- Tables excluded: <list of sensitive tables, e.g. users, sessions, tokens>
- Row limit: <default 100>
- Validation: every table and column name checked against schema before execution
- Parameters: all dynamic values parameterized, never interpolated
```

## Changing the AI contract
- Only the architect edits it.
- Under a changed tool add `Changed: <date> <reason>`.
- If the tool is built or being built, write a handoff to ai-engineer.

## MUST
- List every tool the LLM can call.
- Write the system prompt template.
- Specify which tables are excluded from query generation.

## NEVER
- Add a tool without an approved requirement.
- Allow write queries in the query generation section.
- Expose sensitive tables (users, sessions, tokens) to query generation.

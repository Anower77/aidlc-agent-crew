---
name: ai-impl
description: Step-by-step rules for AI/LLM integration tasks, including tool definitions, schema introspection, prompt templates, and safe query generation. Used by ai-engineer only.
---

# ai-impl

Examples use the default stack (FastAPI). If `docs/architecture.md` names another stack, use its folders and commands and keep the same rules.

## Steps
### 1. Read
- Set your task `in-progress`.
- Read `docs/architecture.md`: AI provider, model, layout, commands, error format, logging.
- Read `contracts/ai.md`: tool definitions, parameter schemas, response shapes, system prompt rules.
- Read `contracts/api.md` for endpoints that call your AI module.

### 2. Plan the files
- Task title has `Foundation`: build the provider client, config, schema loader, and the tool registry.
- Every task: one file per concern inside the `ai/` folder.

### 3. Build in this order
- Provider client: one place for the API key, model name, timeout, and retry logic.
- Schema loader: reads the database schema at startup or on demand. Caches it.
- Tool definitions: one function per tool listed in `contracts/ai.md`. Each returns structured data, not free text.
- Prompt templates: system prompt and tool descriptions exactly as `contracts/ai.md` specifies.
- Query generator (when the AI contract requires it): takes the LLM output, validates it against the loaded schema, and returns a parameterized `SELECT` query.
- Orchestrator function: receives a user message, calls the LLM with tools, executes returned tool calls, and returns the final response.

### 4. Test
- Per tool: one test with a mocked LLM response that returns a tool call, and one test that the tool executes correctly.
- Query generator: one test with a valid query, one with a disallowed verb (`INSERT`, `DELETE`), and one with a table not in the schema.
- Provider errors: one test that a timeout or provider error returns the contract error format.

### 5. Check
- Run the lint and test commands from `docs/architecture.md`.
- Start the server and confirm the AI endpoint responds.
- Tick the Done checklist.

## Tool definition rules
- Each tool has a name, description, and a JSON Schema for its parameters, matching `contracts/ai.md`.
- Tool functions receive validated parameters and return structured data.
- Tool functions do not call the LLM. They call the database or a service.
- Tool functions use the ORM or parameterized queries. Never string-built SQL.

## Query generation rules
- Only `SELECT` statements. Reject anything else before execution.
- Parse the LLM output and validate every table and column name against the loaded schema.
- Parameterize all dynamic values. Never interpolate user input.
- Set a row limit (default 100) on every generated query.
- Log the validated query at `info` level (without parameter values that may contain PII).

## Schema introspection rules
- Load table names, column names, and column types from the database or from a checked-in schema file.
- Never expose the schema to the frontend or to chat responses.
- Cache the schema in memory. Reload on explicit request or on server restart.

## When something is wrong
- The backend endpoint shape does not match `contracts/api.md`: send a handoff to backend-engineer.
- The AI contract is wrong or incomplete: send a handoff to architect. If it stops you, set the task `blocked`.
- The database schema does not match what the architecture says: send a handoff to architect.

## Done checklist
- Tools match the AI contract.
- Query generation is read-only and parameterized.
- Schema validation rejects unknown tables and columns.
- Provider errors return the contract error format.
- Config and logger are used through `core/`.
- `.env.example` is updated with AI provider variables.
- Lint and tests pass. The server starts.
- Task is `built`.

## MUST
- Keep the orchestrator function thin: parse, call LLM, dispatch tool calls, format response.
- All provider config comes from env through `core/config.py` (or the stack equivalent).
- Mock the LLM in tests. Never call the real provider in automated tests.

## NEVER
- Change the contract or invent tools.
- Execute write queries from LLM output.
- Return raw LLM output without validation.
- Log prompts, completions, or user messages that may contain PII.
- Import feature folders. Use only `core/` and `db/`.
- Read env vars outside `core/config.py`.

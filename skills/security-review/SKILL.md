---
name: security-review
description: Minimal security and ship-readiness checklist producing docs/ship-report.md. Used by architect in Ship Check mode.
---

# security-review

Run only after `docs/test-report.md` says PASS. Output: `docs/ship-report.md`.

## Checklist
Mark each `PASS`, `FAIL`, or `N/A` with one line of evidence (file or command). The letter after each item is the severity if it fails: H high, M medium.

### Secrets and config
- [ ] (H) No secrets in repo (grep for keys, tokens, passwords, private keys)
- [ ] (H) `.env` is gitignored; `.env.example` has no real values
- [ ] (M) `.env.example` has all required vars
- [ ] (M) Only `internal/config` reads env vars

### Auth
- [ ] (H) Passwords hashed with a standard algorithm (bcrypt, argon2, scrypt)
- [ ] (H) Protected endpoints in the contract reject missing/invalid tokens
- [ ] (H) Token expiry set
- [ ] (H) Users can access only their own data (check one endpoint in MVP, every such endpoint in PROD)

### Input and output
- [ ] (H) All request bodies validated per contract
- [ ] (H) No string-concatenated SQL; parameterized queries or ORM
- [ ] (H) Error responses leak no stack traces or internals

### Logging
- [ ] (M) Logs are structured and have request_id
- [ ] (H) No passwords, tokens, or PII in logs

### Transport and dependencies
- [ ] (M) HTTPS expected in production (documented)
- [ ] (H) CORS not set to wildcard in production config
- [ ] (H) Dependency audit run, no critical/high known vulnerabilities (e.g. `npm audit`, `pip-audit`)

### Readiness
- [ ] (M) README explains how to run locally and in production
- [ ] (H) Every task that covers an approved requirement is `done` in `docs/tasks.md`
- [ ] (H) `docs/test-report.md` verdict PASS

## Report format
```markdown
# Ship Report
Verdict: SHIP | BLOCK
Stage: MVP | PROD
Date: <date>

| Check | Result | Evidence |
|-------|--------|----------|

## Findings (if BLOCK)
| ID | Severity (high/med) | Issue | Fix owner | Handoff |
|----|---------------------|-------|-----------|---------|

## Accepted risks
| Check | Issue | Approved by user (PROD) |
|-------|-------|-------------------------|
```

## Rules
- Any high `FAIL` -> `BLOCK`.
- Medium only, MVP: `SHIP` allowed if each is listed under "Accepted risks".
- Medium only, PROD: ask the user before accepting each risk (see `flow`). If refused, `BLOCK`.
- For each blocking finding, create a `handoff-report` to the agent who must fix it.
- Do not fix code yourself.

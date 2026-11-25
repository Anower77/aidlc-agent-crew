---
name: security-review
description: Minimal MVP security and ship-readiness checklist producing docs/ship-report.md. Used by architect in Ship Check mode.
---

# security-review

Run only after `docs/test-report.md` says PASS. Output: `docs/ship-report.md`.

## Checklist
Mark each `PASS`, `FAIL`, or `N/A` with one line of evidence (file or command).

### Secrets and config
- [ ] No secrets in repo (grep for keys, tokens, passwords, private keys)
- [ ] `.env` is gitignored; `.env.example` has all required vars, no real values
- [ ] Only `internal/config` reads env vars

### Auth
- [ ] Passwords hashed with a standard algorithm (bcrypt, argon2, scrypt)
- [ ] Protected endpoints in the contract reject missing/invalid tokens
- [ ] Token expiry set
- [ ] Users can access only their own data (check one endpoint)

### Input and output
- [ ] All request bodies validated per contract
- [ ] No string-concatenated SQL; parameterized queries or ORM
- [ ] Error responses leak no stack traces or internals

### Logging
- [ ] Logs are structured and have request_id
- [ ] No passwords, tokens, or PII in logs

### Transport and dependencies
- [ ] HTTPS expected in production (documented)
- [ ] CORS not set to wildcard in production config
- [ ] Dependency audit run, no critical/high known vulnerabilities (e.g. `npm audit`, `pip-audit`)

### Readiness
- [ ] README explains how to run locally and in production
- [ ] Every task that covers a MUST requirement is `done` in `docs/tasks.md`
- [ ] `docs/test-report.md` verdict PASS

## Report format
```markdown
# Ship Report
Verdict: SHIP | BLOCK
Date: <date>

| Check | Result | Evidence |
|-------|--------|----------|

## Findings (if BLOCK)
| ID | Severity (high/med/low) | Issue | Fix owner | Handoff |
|----|-------------------------|-------|-----------|---------|
```

## Rules
- Any `FAIL` with severity high -> `BLOCK`.
- Medium/low findings: `SHIP` allowed if listed under "Accepted risks".
- For each blocking finding, create a `handoff-report` to the agent who must fix it.
- Do not fix code yourself.

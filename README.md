# agent-army-framework

Six agents and ten skills that take an MVP from a one-line idea to a ship decision. This repo is the kit: role files, skill files, and shared rules. It does not contain a product.

You run one agent at a time. Agents do not call each other. When work is blocked, the agent writes `handoffs/H-NNN.md` and tells you who to run next. Output lands in the project you point the agent at.

Shared rules: `AGENTS.md`.

## Call flow

### Agent run order

Who to invoke after whom (agents only). You run each step; agents do not call each other.

```mermaid
flowchart LR
  po[product-owner] --> ux[ui-ux-designer]
  ux --> ad[architect · design]
  ad --> be[backend-engineer]
  ad --> fe[frontend-engineer]
  be --> qa[qa-tester]
  fe --> qa
  qa --> as[architect · ship / security-review]
```

Shorthand: **PO → UX → architect → backend & frontend → QA → architect (ship)**.

Skip **ui-ux-designer** when there is no UI. **backend-engineer** and **frontend-engineer** can run in either order or in parallel once **architect** has set Owner and Depends on in `docs/tasks.md`. On a handoff, run the agent named there, then **qa-tester** again before another ship check.

### Layers (orchestrator, skills)

Layer 1 is the orchestrator. Layer 2 is agents in run order. Layer 3 is skills, one box per skill. Solid arrows are orchestrator to agent. Dotted arrows are agent to its skill. `handoff-report` is on every agent, so it is not wired. `task-breakdown` is also on architect.

```mermaid
flowchart TD
  subgraph L1["Layer 1 · Orchestrator"]
    orch["Human or agent orchestrator"]
  end

  subgraph L2["Layer 2 · Agents"]
    po["product-owner"]
    ux["ui-ux-designer"]
    arch["architect"]
    be["backend-engineer"]
    fe["frontend-engineer"]
    qa["qa-tester"]
  end

  subgraph L3["Layer 3 · Skills"]
    write_prd["write-prd"]
    task_breakdown["task-breakdown"]
    wireframe_html["wireframe-html"]
    architecture_spec["architecture-spec"]
    api_contract["api-contract"]
    security_review["security-review"]
    backend_impl["backend-impl"]
    frontend_impl["frontend-impl"]
    e2e_test["e2e-test"]
    handoff_report["handoff-report"]
  end

  orch --> po
  orch --> ux
  orch --> arch
  orch --> be
  orch --> fe
  orch --> qa

  po -.-> write_prd
  po -.-> task_breakdown
  ux -.-> wireframe_html
  arch -.-> architecture_spec
  arch -.-> api_contract
  arch -.-> security_review
  be -.-> backend_impl
  fe -.-> frontend_impl
  qa -.-> e2e_test
```

Architect runs twice: Design after the PRD (and wireframes, if any), then Ship Check after QA passes. On FAIL or BLOCK, run the agent named in the handoff, then QA again, then Ship Check again.

## Where output goes

| Agent | Input | Output location |
|-------|--------|-----------------|
| product-owner | your MVP idea | `docs/prd.md`, `docs/prd/R-NN.md`, `docs/tasks.md` (rows only, Owner empty, status `todo`) |
| ui-ux-designer | `docs/prd.md`, `docs/prd/R-NN.md` | `design/` |
| architect (Design) | PRD, `design/screens.md` if it exists, `docs/tasks.md` | `docs/architecture.md`, `contracts/api.md`, project skeleton, Owner and Depends on in `docs/tasks.md` |
| backend-engineer | assigned task, `docs/architecture.md`, `contracts/api.md` | backend root named in `docs/architecture.md`; task status `in-progress` or `done-backend` |
| frontend-engineer | assigned task, `docs/architecture.md`, `design/screens/`, `contracts/api.md` | frontend root named in `docs/architecture.md`; task status `in-progress` or `done-frontend` |
| qa-tester | PRD, tasks at `done-backend` and `done-frontend`, `contracts/api.md`, running app | `tests/e2e/`, `docs/test-report.md`; sets those tasks to `done` on PASS |
| architect (Ship Check) | `docs/test-report.md` PASS, ship-check handoff | `docs/ship-report.md` (`SHIP` or `BLOCK`) |

Any agent may also write `handoffs/H-NNN.md`.

Requirement status (`TODO` / `DONE` in `docs/prd/`) means you approved the spec. Task status `done` means QA passed. Different fields.

## Example project

The project you point the agents at, after every agent has written their part. `api/` and `web/` are stand-ins; the architect names those roots. One feature and one screen shown.

```
docs/
  prd.md                         product brief and requirement index
  prd/R-01.md                    one file per requirement
  tasks.md
  architecture.md
  test-report.md                 PASS or FAIL
  ship-report.md                 SHIP or BLOCK
design/
  index.html                     screen map
  styles.css
  app.js
  screens.md
  screens/login.html
contracts/api.md
handoffs/H-001.md
tests/e2e/j01-login.test.<ext>
api/                             backend root
  cmd/                           entrypoint only
  internal/
    config/                      only place that reads env
    logger/                      only place that creates a logger
    auth/
    httpx/
    db/
    items/                       one folder per feature
  tests/
  .env.example
  README.md
web/                             frontend root
  src/
    screens/                     one per design screen
    components/
    navigation/
    api/                         one function per contract endpoint
    config/
    logger/
    auth/
    utils/
  .env.example
```

## This repo

```
AGENTS.md                          rules every agent reads
agents/<role>.agent.md             one role: inputs, outputs, boundaries
skills/<name>/SKILL.md             how that role does the work
```

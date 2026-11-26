# agent-army-framework

Six working agents, an orchestrator, and eleven skills take an MVP from a one-line idea to a ship decision. This repo is the kit: role files, skill files, and shared rules. It does not contain a product.

You can start the orchestrator, or start any one agent. The next step is the table in `agents/orchestrator.agent.md`. The orchestrator records Designed, QA, and Ship in `docs/flow.md`. A working agent may change only `Auto-continue` there. When you start an agent yourself, it names the next agent and asks you to run them (`Yes` once, `Always` to keep going on later runs, `Stop` to halt). Output lands in the project you point the agent at.

Shared rules: `AGENTS.md`.

## Call flow

### Agent run order

Who to invoke after whom (agents only). The orchestrator runs this loop, and so does each agent when you started that agent yourself (`skills/flow`, section Next agent). `skills/flow` is the house rules for one run. It is not a step in this diagram.

```mermaid
flowchart LR
  po[product-owner] --> approve[you approve]
  approve --> ux[ui-ux-designer]
  ux --> ad[architect · design]
  ad --> be[backend-engineer]
  ad --> fe[frontend-engineer]
  be --> qa[qa-tester]
  fe --> qa
  qa --> as[architect · ship / security-review]
```

Shorthand: **PO → you approve → UX → architect → backend and frontend → QA → architect (ship)**.

Skip **ui-ux-designer** when the product has no UI. Skip **backend-engineer** when no requirement needs an API. A frontend-only MVP is valid. Approval still happens first: requirements stay `DRAFT` until you approve them. The next task is the lowest T-ID whose dependencies are finished. Frontend and backend tasks for the same feature do not wait on each other. Both follow the contract. QA is where they meet. On a handoff, run the agent named there, then **qa-tester** again before another ship check.

### Layers (orchestrator, skills)

Layer 1 is the orchestrator. Layer 2 is agents in run order. Layer 3 is one box per skill. Solid arrows are orchestrator to agent. Dotted arrows are agent to its skill. `flow` and `handoff-report` are on every working agent, so they are not wired.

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
    flow_skill["flow"]
  end

  orch --> po
  orch --> ux
  orch --> arch
  orch --> be
  orch --> fe
  orch --> qa

  po -.-> write_prd
  ux -.-> wireframe_html
  arch -.-> architecture_spec
  arch -.-> api_contract
  arch -.-> security_review
  arch -.-> task_breakdown
  be -.-> backend_impl
  fe -.-> frontend_impl
  qa -.-> e2e_test
```

Architect runs twice: Design after the PRD (and wireframes, if any), then Ship Check after QA passes. On FAIL or BLOCK, run the agent named in the handoff, then QA again, then Ship Check again.

## Where output goes

| Agent | Input | Output location |
|-------|--------|-----------------|
| product-owner | your MVP idea, or `approve R-NN, ...` | `docs/prd.md`, `docs/prd/R-NN.md` (status `DRAFT` until you approve) |
| ui-ux-designer | `APPROVED` requirements in `docs/prd.md` and `docs/prd/R-NN.md` | `design/` |
| architect (Design) | input `design`, approved PRD, `design/screens.md` when the product has a UI | `docs/architecture.md`, `contracts/api.md` when any requirement needs an API, project skeleton, `docs/tasks.md` (creates rows, Owner, and Depends on) |
| backend-engineer | assigned task, `docs/architecture.md`, `contracts/api.md` | backend root named in `docs/architecture.md`; task status `in-progress` or `done-backend` |
| frontend-engineer | assigned task, `docs/architecture.md`, `design/screens/`, `contracts/api.md` when it exists | frontend root named in `docs/architecture.md`; task status `in-progress` or `done-frontend` |
| qa-tester | PRD, every task finished (`done-backend`, `done-frontend`, or `done`), the contract when it exists, running app | `tests/e2e/`, `docs/test-report.md`; sets passing tasks to `done` |
| architect (Ship Check) | input `ship-check`, and `docs/test-report.md` says PASS | `docs/ship-report.md` (`SHIP` or `BLOCK`) |

Any agent may also write `handoffs/H-NNN.md`.

Requirement status (`DRAFT` / `APPROVED` in `docs/prd/`) means whether you approved the spec. Task status `done` means QA passed. Different fields.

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

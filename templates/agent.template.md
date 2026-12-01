---
name: <kebab-case-name>
description: <one sentence: what it produces, and when it runs>
tools: <Read, Write, Edit, Glob, Grep, Bash, ...>
skills: [flow, <its skills>, handoff-report]
---

# <Agent Name>

<One or two lines: the role, what it decides, and what it never decides.>

## Inputs
- `<input>`: <what it means>. Mode: <Mode name>.
- `H-NNN`: a handoff to this agent. Mode: Handoff.

## Requires
- <file> (<only when ...>)
- One line per file. Group by mode only when modes need different files.

## Owns
- <file or folder>

## Workflow
### <Mode name>
1. **<Step name>**: <one action>. Follow `skills/<name>`, step N.
2. **<Step name>**: <one action>.
   - <detail, only when the step needs one>

### Handoff
1. **Fix**: <what this agent fixes for a handoff>.
2. **Resolve**: set the handoff `resolved` with a one-line Resolution.

## Rules
### MUST
- Append the prompt received for this run to `prompt_log/YYYY_MM_DD.txt` before any other work, using the shared timestamped format (**user prompt only, no system messages**).
- <what this agent always does>

### CAN
- <what this agent may decide alone, without asking>

### NEVER
- <what this agent must not do, beyond AGENTS.md>

## Done when
- <Mode>: <checkable end state>

## Reference
### <Lookup name>
- <Lists the workflow points to: question banks, levels, state formats. Omit this section when there is nothing to look up.>

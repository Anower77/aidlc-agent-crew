# PRD: Planning Poker Demo

## 1. Overview
- Problem: The client needs three people, on three localhost tabs, to each submit one choice, and a scrum master to see all three. The tabs share one localStorage key. There is no server.
- Target user: A person voting on their own tab, and a scrum master reading every submission.
- Platform: web
- Pitch: Three tabs vote, and the scrum master sees who picked what.

## 2. Goals / Non-Goals
- Goals (max 3):
  - A person can pick who they are and submit one of three choices.
  - That tab shows the choice they just submitted.
  - The scrum master can see all three people, including who has not submitted.
- Non-Goals:
  - A server, database, API, accounts, or rooms.

## 3. Roles
| Role | Description |
|------|-------------|
| Participant | A person who opens a tab, picks Person 1, 2, or 3, picks a choice, and submits. |
| Scrum master | A person who opens a tab and reads every submission. |

## 4. Requirements
| ID | Title | Stage | Priority | Status |
|----|-------|-------|----------|--------|
| R-01 | Submit who you are and one choice | MVP | MUST | APPROVED |
| R-02 | Scrum master sees every choice | MVP | MUST | APPROVED |

## 5. Key Journeys
| ID | Name | Requirements in order |
|----|------|------------------------|
| J-01 | Vote, then the scrum master reads everyone | R-01, R-02 |

## 6. Out of Scope
- A server, database, or API
- Accounts and registration
- Rooms, invite links, and room codes
- Choices other than 1, 2, and 3
- Hidden votes and a separate reveal action
- Average or other calculated results
- User stories, task queues, skip, and re-estimate rounds
- Jira import, CSV export, and spectator mode
- A separate phone app

## 7. Open Questions
- None

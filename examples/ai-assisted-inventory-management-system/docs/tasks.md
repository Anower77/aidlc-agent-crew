# Tasks

## T-01 Foundation + auth API
- R-IDs: -
- Owner: backend-engineer
- Depends on: -
- Status: built

## T-02 Products and stock API
- R-IDs: R-01, R-02, R-03, R-04, R-05, R-06, R-07, R-08
- Owner: backend-engineer
- Depends on: T-01
- Status: built

## T-03 Chat API
- R-IDs: R-09, R-10
- Owner: backend-engineer
- Depends on: T-02
- Status: built

## T-04 Foundation + PWA and auth screens (web)
- R-IDs: -
- Owner: frontend-engineer
- Depends on: -
- Status: blocked

## T-05 Shop screens (web)
- R-IDs: R-01, R-02, R-03, R-04, R-05, R-06, R-07, R-08
- Owner: frontend-engineer
- Depends on: T-04
- Status: todo

## T-06 Chat screen (web)
- R-IDs: R-09, R-10
- Owner: frontend-engineer
- Depends on: T-05
- Status: todo

## T-10 Docker and deploy
- R-IDs: -
- Owner: devops-engineer
- Depends on: T-01, T-02, T-03, T-04, T-05, T-06
- Status: todo

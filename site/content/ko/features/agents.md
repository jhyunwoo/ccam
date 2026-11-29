---
title: 모든 계정의 백그라운드 세션
description: "ccam agents는 모든 계정의 Claude Code 백그라운드 에이전트와 열린 세션을 표 하나로 보여 주고, ccam attach는 ID로 세션 하나를 엽니다."
updated: 2026-11-29
order: 14
translation: machine
sourceHash: "804c10481902"
---

Claude Code는 백그라운드 세션(`claude --bg`, 에이전트 보기)을 계정별로 관리하므로, `claude agents`는 자신이 실행된 계정의 세션만 보여 줍니다. `ccam agents`는 모든 계정에 한꺼번에 물어 세션을 한데 모아 보여 주고, `ccam attach <id|name>`은 백그라운드 세션을 시작한 계정이 어디든 그 계정으로 세션을 엽니다.

## 사용법

```sh
ccam work --bg "fix the flaky test"   # start one in the background, as work
ccam agents                           # every account's sessions
ccam agents --all                     # also finished background sessions
ccam agents --json                    # for scripts
ccam attach 49ec0028                  # open it, as the account that started it
ccam attach 49ec                      # a unique prefix of the ID is enough
ccam attach probe                     # or part of the session's name
```

```console
$ ccam agents
Account   ID        Name   State           Folder      Started
work      -         -      open (busy)     ~/code/web  just now
personal  49ec0028  probe  blocked, idle   ~/code/app  12m ago
Open a background session with `ccam attach <id>`.
```

`State`에는 백그라운드 세션의 상태(`working`, `blocked`, `done`, `failed`, `stopped`)와 프로세스가 하는 일(`busy`, `waiting`, `idle`)이 나오며, 열려 있는 대화형 세션은 `open`으로 표시됩니다.

## 옵션

| 옵션 | 동작 | 기본값 |
| --- | --- | --- |
| `--all` | 끝났거나 실패했거나 멈춘 백그라운드 세션도 보여 줍니다 | 꺼짐 |
| `--json` | 세션을 JSON으로 출력하며, 세션마다 속한 계정을 `account`로 넣습니다 | 꺼짐 |

`ccam attach <id|name> [claude args]`는 ID 뒤의 모든 것을 옵션까지 그대로 `claude attach`에 넘깁니다. 그래서 `ccam attach 49ec --dry-run`은 `--dry-run`을 Claude Code에 넘깁니다. 명령을 출력만 하려면 `--dry-run`을 ID 앞에 두세요(`ccam --dry-run attach 49ec`나 `ccam attach --dry-run 49ec`).

## 동작 방식

1. ccam은 계정마다 그 계정의 `CLAUDE_CONFIG_DIR`로 `claude agents --json`(`--all`을 주면 함께)을 병렬로 실행하며, 각각 15초 제한을 둡니다. 계정 자신의 세션 목록만 읽으며 Claude Code의 백그라운드 서비스를 띄우지는 않습니다.
2. 항목마다 계정 이름을 붙이고 시작 시각 기준으로 최신순 정렬합니다. 답하지 않는 계정은 표준 오류로 알리고 목록에서 빼며, 이때 ccam은 종료 코드 1로 끝납니다. 스크립트가 실패를 빈 목록으로 착각하지 않게 하기 위해서입니다.
3. `ccam attach`는 Claude Code가 백그라운드 세션을 두는 `jobs/<id>`를 계정 폴더마다 찾고, 그 계정으로 `claude attach <id>`를 실행합니다. 실행 방식은 `ccam <name>`이 Claude Code를 시작할 때와 같습니다. ID 앞부분이 아닌 단어는 대소문자를 구분하지 않고 세션 이름과 맞춰 보며, ID처럼 보이는 단어는 이름으로 보지 않습니다.

## 안전장치와 예외 상황

- 백그라운드 세션 ID는 한 계정에만 속하므로 다른 계정으로 실행한 `claude attach`는 세션을 찾지 못합니다. `ccam attach`가 이 문제를 해결합니다.
- 두 계정의 세션이 같은 ID 앞부분이나 같은 이름 단어를 쓰면 `ccam attach`가 후보를 보여 주고 더 긴 ID나 이름을 달라고 합니다.
- ccam은 공유 MCP 서버를 `--mcp-config=<file>` 인자 하나로 Claude Code에 넘기는데, `claude agents`와 `claude attach`도 이 형식을 받습니다. 백그라운드 세션은 다시 시작할 때도 그 파일을 계속 씁니다.
- API 키 계정의 백그라운드 서비스는 자신을 시작한 셸에서 키를 가져옵니다. 그런 계정의 첫 백그라운드 세션은 ccam으로 시작해야(`ccam gw --bg …`) 서비스가 키를 받습니다.

## 관련 문서

- [계정 전환](/features/launch)
- [스크립트용 계정 고르기](/features/pick)
- [대시보드](/features/dashboard)

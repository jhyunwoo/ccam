---
title: 다른 계정에 작업 맡기기 (ccam agent)
description: "ccam agent는 Claude Code 작업의 일부를 내 다른 계정으로 실행하고 Claude의 답을 돌려줍니다. 긴 작업 하나가 여러 계정의 사용량을 나눠 쓸 수 있습니다."
updated: 2026-11-30
order: 6
translation: reviewed
sourceHash: "889c7793c9ba"
---

Claude Code의 서브에이전트는 자신을 시작한 세션의 계정으로 실행되므로 그 계정의 사용량을 씁니다. `ccam agent "<task>"`는 같은 폴더에서 내 다른 계정으로 `claude -p`를 실행해 작업을 처리하고, Claude의 마지막 답을 출력합니다. Claude Code 세션에서 부르면 다른 계정의 사용량을 쓰는 서브에이전트처럼 동작하므로, 세션 계정의 사용량이 바닥날 시점이 지나도 긴 작업을 계속할 수 있습니다.

## 사용법

Claude Code는 이 명령을 Bash 도구로 실행합니다. [ccam 플러그인](/docs/install#claude-code-plugin)을 설치했다면 "이 작업의 일부는 내 다른 계정으로 처리해 줘"처럼 평소 말로 요청하거나, 같은 내용을 CLAUDE.md에 적어 두면 됩니다. 플러그인의 스킬이 Claude Code에게 에이전트를 백그라운드에서 시작하고, 따로 읽어도 이해되는 작업을 주고, 파일을 고치는 에이전트에게는 각자 맡을 부분이나 git worktree를 따로 주라고 알려 줍니다.

### 에이전트에게 작업 맡기기

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

`ccam agent "<task>"`는 이 폴더에서 다른 계정으로 `claude -p`를 실행해 작업을 맡기고, 끝날 때까지 기다립니다. 옵션 뒤의 단어들은 하나의 작업으로 합쳐지고, 단어가 없으면 두 번째 줄처럼 표준 입력에서 작업을 읽습니다. Claude의 마지막 답은 표준 출력으로 나오고, `ccam:`으로 시작하는 줄은 표준 오류로 나와 계정과 세션을 알려 줍니다.

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

`--json`을 주면 대신 `{account, session_id, result, is_error, accounts}`를 출력하며, `accounts`에는 작업을 실행한 계정이 모두 들어 있습니다.

종료 코드는 claude의 종료 코드(에이전트가 끝나면 `0`), 부른 계정 말고는 여유 있는 계정이 없을 때 `75`(`EX_TEMPFAIL`), 에이전트가 다른 에이전트를 시작하려 할 때 같은 그 밖의 오류에 `1`입니다.

**Team·Enterprise 시트.** `ccam agent`는 계정을 스스로 고릅니다. 같은 Claude Team이나 Enterprise 조직 안에서는 다른 사람의 시트로 작업을 실행하게 되며, 이는 Anthropic의 약관 위반일 수 있습니다. 이 기능에 기대기 전에 [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)를 읽고 소속 조직과 Anthropic에 확인하세요.

### 모델 고르기

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

`--model`은 에이전트가 쓸 모델을 정하며, 계정을 고를 때 그 모델의 주간 한도도 함께 따집니다. 이 옵션이 없으면 계정의 기본 모델을 씁니다. 작업이 `-`로 시작하면 ccam이 옵션으로 읽지 않도록 `--` 뒤에 쓰세요.

### 후속 작업 맡기기

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

`--resume <id>`는 이전 에이전트의 대화에 후속 작업을 이어서 줍니다. ID는 에이전트가 출력한 처음과 마지막 `ccam:` 줄에 나오는 세션입니다. ccam은 후속 작업을 에이전트가 실행됐던 폴더에서 실행하며, 그 계정에 아직 여유가 있으면 그 계정으로, 없으면 다른 계정으로 실행합니다([동작 방식](#how-it-works)의 5단계).

### 실행할 계정 고르는 방식 바꾸기

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

`ccam agent`는 [`ccam pick`](/features/pick)과 같은 방식으로 계정을 고르고, 같은 옵션을 받습니다.

- `--max-usage <1-100>`: 사용량이 이 값보다 낮은 계정을 먼저 고릅니다. 옵션이 없으면 `auto_max_usage` 설정값을, 설정도 없으면 100을 씁니다.
- `--strategy headroom|expiring|balance`: [고르는 기준](/docs/account-selection#choosing-by-usage)입니다. 옵션이 없으면 `auto_strategy` 설정값을, 설정도 없으면 `headroom`을 씁니다.
- `--cross-org`: 다른 조직의 계정으로도 실행합니다. 옵션이 없으면 `cross_org`를 따르며, 따로 켜지 않았다면 꺼져 있습니다.
- `--wait[=<duration>]`: 여유 있는 계정이 없으면 종료 코드 75로 끝내지 않고 첫 계정이 초기화될 때까지 기다립니다. 최대 5시간, 또는 두 번째 줄처럼 `=` 뒤에 쓴 시간만큼 기다립니다.

### 선택 미리 보기

```sh
ccam --dry-run agent "…"
```

`--dry-run`은 고를 계정과 실행할 명령을 출력만 하고 실행하지는 않습니다.

## 동작 방식

1. **부른 계정은 제외합니다.** `ccam agent`를 부른 계정(ccam이 시작한 세션의 계정, 없으면 `CLAUDE_CONFIG_DIR`이 가리키는 폴더의 계정, 둘 다 없으면 이 폴더에서 시작되는 계정)은 에이전트를 실행하지 않습니다. 같은 Claude 계정에 로그인된 다른 폴더도 한도를 함께 쓰므로 제외합니다. `--cross-org`를 주지 않으면 에이전트는 부른 계정과 같은 [조직](/docs/account-selection#staying-in-one-organization) 안에서만 실행합니다.
2. **`ccam pick`처럼 고릅니다.** 사용량은 [`ccam pick`](/features/pick)과 같은 방식으로 조회하고, 2분 안에 잇따라 시작한 에이전트는 여유 있는 계정이 충분하면 서로 다른 계정을 받습니다.
3. **세션의 권한을 넘지 않습니다.** `claude -p`에서는 도구 사용을 허락해 줄 사람이 없으므로, 에이전트는 자신을 부른 세션의 권한 모드와 effort를 그대로 받습니다. 터미널에서 직접 실행하면 Claude Code의 기본 모드와 설정의 권한 규칙이 적용됩니다. `ccam agent`에는 권한을 더 주는 옵션이 없습니다.
4. **한도에 걸리면 대화를 다른 계정으로 넘깁니다.** 에이전트의 계정이 한도에 걸리면 ccam은 [플러그인 훅](/features/usage#the-limit-record)처럼 한도를 기록하고, 여유가 가장 많은 계정에서 같은 대화를 이어 갑니다. Claude Code가 대화를 그 계정으로 복사하고(`--resume <file> --fork-session`) 첫 메시지로 "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete."를 보냅니다. 계정마다 한 번씩만 시도합니다.
5. **에이전트 대화는 모두 기록합니다.** 기록은 `~/.local/state/ccam/agent/<session id>.json`에 30일 동안 남습니다. `--resume <id>`는 그 대화를 원래 폴더에서 이어 가며, 처음 실행한 계정에 여유가 있으면 그 계정으로, 없으면 다른 계정으로 실행합니다. [`ccam next --continue`](/features/next)는 에이전트 대화를 건너뛰므로 내 대화를 계속 이어 갑니다.

## 안전장치와 예외 상황

- 에이전트는 자기 에이전트를 시작할 수 없습니다. ccam이 에이전트에 `CCAM_AGENT=1`을 붙이고, 그 안에서는 `ccam agent`가 실행을 거부합니다.
- `ccam agent`를 멈추면(Ctrl+C, 시그널, Claude Code가 명령을 중단할 때) 에이전트도 함께 멈춥니다.
- 에이전트는 자신을 부른 대화를 보지 못하고 받은 작업만 압니다.
- 같은 파일을 동시에 고치는 에이전트들은 서로의 작업을 덮어씁니다. 각자 맡을 부분이나 git worktree를 따로 주세요.
- 부른 세션이 다른 계정으로 옮겨 가면([`auto_switch`](/features/auto-switch)) 그 세션이 시작한 에이전트도 함께 멈춥니다. 대화는 남아 있으므로 `--resume <id>`로 이어 갈 수 있습니다.
- `agent`는 명령 이름이라 새 계정의 이름을 `agent`로 지을 수 없습니다. 이미 그 이름인 계정은 `ccam run agent`로 시작합니다.

## 관련 문서

- [계정 선택 방식](/docs/account-selection)
- [스크립트용 계정 고르기](/features/pick)
- [한도에 걸렸을 때 이어 가기](/features/next)
- [모든 계정의 백그라운드 세션](/features/agents)

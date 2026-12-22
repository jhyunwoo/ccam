---
title: 다른 계정에 작업 맡기기 (ccam agent)
description: "ccam agent는 Claude Code 작업의 일부를 내 다른 계정으로 실행하고 Claude의 답을 돌려줍니다. 긴 작업 하나가 여러 계정의 사용량을 나눠 쓸 수 있습니다."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "9e994d2f3275"
---

Claude Code의 서브에이전트는 자신을 시작한 세션의 계정으로 실행되므로 그 계정의 사용량을 씁니다. `ccam agent "<task>"`는 같은 폴더에서 내 다른 계정으로 `claude -p`를 실행해 작업을 처리하고, Claude의 마지막 답을 출력합니다. Claude Code 세션에서 부르면 다른 계정의 사용량을 쓰는 서브에이전트처럼 동작하므로, 세션 계정의 사용량이 바닥날 시점이 지나도 긴 작업을 계속할 수 있습니다. [herdr나 Herdr 앱](/guides/herdr) 안에서는 대신 전용 패널이나 터미널에서 에이전트를 실행해, 작업하는 모습을 지켜보고 권한 프롬프트에 직접 답할 수도 있습니다([herdr에서](#in-herdr)).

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

종료 코드는 claude의 종료 코드(에이전트가 끝나면 `0`), 부른 계정 말고는 여유 있는 계정이 없을 때(`--pane`에서는 여유 있는 계정이 아예 없을 때) `75`(`EX_TEMPFAIL`), 에이전트가 다른 에이전트를 시작하려 할 때 같은 그 밖의 오류에 `1`입니다.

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
- `--strategy headroom|expiring|expiring-weekly|balance`: [고르는 기준](/docs/account-selection#choosing-by-usage)입니다. 옵션이 없으면 `auto_strategy` 설정값을, 설정도 없으면 `headroom`을 씁니다.
- `--cross-org`: 다른 조직의 계정으로도 실행합니다. 옵션이 없으면 `cross_org`를 따르며, 따로 켜지 않았다면 꺼져 있습니다.
- `--wait[=<duration>]`: 여유 있는 계정이 없으면 종료 코드 75로 끝내지 않고 첫 계정이 초기화될 때까지 기다립니다. 최대 5시간, 또는 두 번째 줄처럼 `=` 뒤에 쓴 시간만큼 기다립니다.

### 선택 미리 보기

```sh
ccam --dry-run agent "…"
```

`--dry-run`은 고를 계정과 실행할 명령을 출력만 하고 실행하지는 않습니다.

### 계획 전체를 다른 계정에서 실행하기

ccam 플러그인의 스킬 `/ccam:agent-driven-development`는 superpowers의 서브에이전트 기반 개발처럼 구현 계획을 실행합니다. 작업마다 구현자를 두고, 작업이 끝날 때마다 리뷰하고, 마지막에 전체 리뷰를 합니다. 다만 이 모두를 `ccam agent`로 시작하므로 계획의 사용량이 세션 계정이 아니라 내 다른 계정에 나뉩니다. 리뷰에서 나온 문제를 고칠 때는 같은 에이전트에 `--resume`으로 후속 작업을 맡겨 에이전트가 대화를 그대로 유지합니다. 여유 있는 계정이 없으면(종료 코드 75) 그 작업만 세션 자신의 서브에이전트가 처리합니다. 플러그인은 [Claude Code 플러그인](/docs/install#claude-code-plugin)에 나온 대로 설치하고, 이미 있다면 [업데이트](/docs/skills#3-update-or-remove)하세요.

### 에이전트 확인하기

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list`는 최근 24시간 동안의 에이전트와, 시작한 지 오래됐어도 아직 실행 중인 에이전트를 최신순으로 보여 줍니다. 계정, 상태, 시작 시각, 작업이 나오며, 작업은 맡긴 작업의 첫 줄을 80자까지 자른 것입니다.

```console
$ ccam agent --list
Account  State               Started  Task
work     running pane w1:p4  3m ago   Task 4: add the --list flag to ccam agent
work     running             8m ago   Review task 3: spec compliance and code quality
side     moved               12m ago  Review task 3: spec compliance and code quality → work
side     done                42m ago  Task 3: record the title and the caller session
work     failed              1h ago   Task 2: print the agent state in a table
```

상태는 다음과 같습니다.

- `starting`: `--pane`으로 시작한 에이전트가 패널에서 Claude Code를 여는 중이며 아직 작업을 받지 않았습니다.
- `running`: 에이전트가 작업 중입니다. herdr 패널이나 Herdr 앱 터미널에서 도는 에이전트는 위 첫 번째 행처럼 상태 뒤에 `pane <id>`가 붙습니다.
- `waiting`: 에이전트의 계정이 사용량 한도에 걸렸고 여유 있는 다른 계정도 없어서, 계정 하나가 초기화되기를 기다립니다(`--wait`).
- `done`: 끝났습니다.
- `failed`: 오류로 끝났거나, 이어서 실행할 계정이 남지 않았습니다.
- `moved`: 에이전트의 계정이 사용량 한도에 걸려 대화가 다른 계정으로 이어졌습니다. 작업 열이 `→ <account>`로 끝나고, 이어지는 실행은 위 표의 두 번째 `work` 행처럼 별도의 행입니다.
- `stopped`: 실행이 중단됐거나, 그 `ccam agent`가 강제로 종료됐습니다.

`--session <id>`는 목록을 그 Claude Code 세션이 시작한 에이전트로 좁히며, 얼마나 오래됐든 모두 보여 줍니다. 여러 번 줄 수 있고, `$CLAUDE_CODE_SESSION_ID`는 명령을 실행하는 세션의 ID입니다. 에이전트가 없으면 `No agents for this session.`을, `--session` 없이 실행했다면 `No agents in the last 24 hours.`를 출력합니다. `--json`은 객체 목록(없으면 `[]`)을 출력하며, 키는 `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `pane`, `started_at`, `ended_at`입니다. 마지막 키는 에이전트가 실행 중이거나 기다리는 동안, 또는 강제로 종료됐을 때 비어 있습니다. `follows`는 이 실행이 이어 가는 실행의 세션 ID입니다. 사용량 한도에서 넘어온 앞선 실행이거나 `--resume`이 가리킨 실행이며, 첫 실행이면 비어 있습니다. `pane`은 `--pane`으로 시작한 에이전트의 herdr 패널이나 Herdr 앱 터미널이고, 그 밖의 에이전트는 비어 있습니다.

```json
[
  {
    "session_id": "7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f",
    "account": "work",
    "caller": "main",
    "caller_session": "c0ffee00-1111-4222-8333-444455556666",
    "title": "Task 4: add the --list flag to ccam agent",
    "cwd": "/home/me/project",
    "state": "running",
    "moved_to": "",
    "follows": "",
    "pane": "",
    "started_at": "2026-12-05T00:27:10Z",
    "ended_at": ""
  }
]
```

Claude Code 안에서는 `ccam-agents` 플러그인이 이 세션의 목록을 대화 옆 패널에, 실행 중인 에이전트 수를 상태 표시줄에 보여 줍니다. 패널에서는 Claude Code 자체 서브에이전트와 함께 트리로 나오고, 다른 실행을 이어 가는 실행은 그 아래에 붙습니다. [에이전트 패널](/docs/install#agents-pane)을 참고하세요.

## herdr에서

[herdr](https://github.com/ogulcancelik/herdr)는 코딩 에이전트용 터미널 멀티플렉서이고, Herdr 앱은 코딩 에이전트를 실행하는 데스크톱 앱입니다([ccam으로 herdr와 Herdr 앱 쓰기](/guides/herdr)). herdr 패널이나 Herdr 앱 터미널의 Claude Code 세션에서 `--pane`을 주면 에이전트를 내 패널 옆의 새 패널(Herdr 앱에서는 내 세션 아래의 도우미 터미널)에서 대화형 Claude Code로 실행하므로, 작업하는 모습을 지켜보고 권한 프롬프트에 직접 답할 수 있습니다.

```sh
ccam agent --pane "review the parser change; reply with what is wrong"
ccam agent --pane --json < task.md
```

패널은 포커스를 가져오지 않고 열리며, herdr 사이드바에는 `claude · <account> · agent`로 표시됩니다. 이 표시에는 [ccam-herdr 플러그인](/guides/herdr)이 필요하지 않습니다. 같은 세션의 에이전트가 더 있으면 가장 최근에 연 에이전트 패널 아래에 쌓이므로, 내 패널은 한 번만 좁아집니다. Herdr 앱에서는 사이드바에 에이전트가 계정 이름을 딴 도우미 행으로 표시되며, 그 행을 클릭해 작업하는 모습을 봅니다. 표준 오류 줄에 패널이 나옵니다.

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as side in herdr pane w1:p4; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in pane w1:p4 is waiting for you
The change drops the last token of every line …
ccam: agent finished as side; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

두 번째 줄은 에이전트가 권한 프롬프트 때문에 멈췄을 때 나오고, 세 번째 줄은 에이전트의 마지막 답입니다. Herdr 앱에서는 처음 두 줄에 패널 대신 터미널이 나옵니다.

- **계정.** ccam은 [`ccam pick`](/features/pick)처럼, 위와 같은 옵션으로 계정을 고르며 부른 세션의 계정도 후보에 들어갑니다. 그 계정이 선택되면 표준 오류에 `(this session's account)`가 나옵니다. 같은 Claude 계정에 로그인된 다른 폴더는 여전히 제외하고, `--cross-org`를 주지 않으면 다른 조직도 제외합니다. `--pane`이 없으면 `ccam agent`는 여전히 부른 계정으로 실행하지 않습니다. 에이전트는 [아래](#how-it-works)에 나오듯 부른 세션의 권한 모드와 effort만 받고 그 이상은 받지 않습니다.
- **권한 프롬프트.** 권한 프롬프트에는 패널에서 직접 답합니다. 에이전트가 권한 프롬프트 때문에 멈추면 herdr가 `ccam: agent on <account> needs you` 알림을 띄우고, ccam이 `ccam: the agent in pane <pane> is waiting for you`를 출력합니다. Herdr 앱은 알림을 띄우는 대신 그 터미널의 탭에 사용자의 확인이 필요하다고 표시합니다. 에이전트를 부른 Claude Code 세션이 대신 답하지는 않습니다.
- **작업에 관한 질문.** 에이전트는 AskUserQuestion 도구 없이 실행되므로 그런 질문을 답에 적고, 그 답이 결과로 부른 세션에 돌아갑니다. 그 세션은 `--resume`으로 답합니다.
- **끝나는 방식.** ccam은 에이전트의 턴이 끝나기를 기다렸다가 에이전트의 Claude Code를 끝냅니다. 패널에서 Esc를 눌러 에이전트를 중단하는 것은 끝난 것으로 보지 않으므로 ccam은 다음 답을 계속 기다립니다. 패널은 열린 채로 남아 에이전트가 어떻게 끝났는지 알리는 ccam의 한 줄과 에이전트의 마지막 답을 보여 줍니다. 출력은 `--pane`이 없을 때와 같고, `--json`에는 패널이 더해져 `{account, session_id, result, is_error, accounts, pane}` 형태가 됩니다. Herdr 앱에서는 에이전트가 답했거나 사용량 한도에서 다른 계정으로 넘어가면 ccam이 터미널을 지우고, 실행이 실패했거나 멈췄다면 이유를 터미널에서 읽을 수 있도록 남겨 둡니다.
- **후속 작업.** `ccam agent --pane --resume <id> "<follow-up>"`은 같은 패널이 아직 열려 있고 그 셸이 프롬프트 상태이면 그 패널에서 대화를 다시 엽니다. 패널을 닫았거나 그 안에서 다른 프로그램을 시작했다면 ccam이 새 패널을 엽니다. 에이전트가 끝나도 ccam은 herdr 패널을 닫지 않습니다. 다 쓴 패널은 `herdr pane close <pane>`으로 닫으세요. ccam은 자기가 연 패널만 다룹니다. Herdr 앱은 후속 작업마다 항상 새 터미널을 엽니다.
- **사용량 한도에 걸리면** 대화가 다른 계정으로 이어집니다. `--pane`이 없을 때와 같습니다. 패널의 셸이 프롬프트로 돌아와 있으면 같은 패널에서, 아니면 새 패널(Herdr 앱에서는 항상 새 터미널)에서 이어 갑니다. `--wait`으로 계정이 초기화되기를 기다린 뒤에는 그동안 이전 패널을 썼을 수 있으므로 항상 새 패널에서 이어 갑니다.
- **패널이 ccam을 시작하지 못할 때(herdr).** ccam은 패널의 셸에 짧은 `ccam` 명령을 입력해 에이전트를 시작하므로, 그 셸의 `PATH`에 `ccam`이 있어야 합니다. 패널이 시작하지 못하면 ccam은 이번 실행을 위해 연 패널을 닫고(`--resume`이 다시 쓴 패널은 열어 둡니다) 이유를 표준 오류에 출력한 뒤 작업을 대신 백그라운드에서 실행합니다. 패널에서 ccam은 시작됐는데 herdr가 에이전트의 Claude Code를 인식하지 못하면 ccam은 에이전트를 멈추고 패널을 닫은 다음 `1`로 끝납니다. 패널 안의 ccam이 Claude Code를 실행하기 전에 실패하면(예: `claude`를 찾지 못한 경우) 패널은 그 오류를 보여 준 채 열려 있고, ccam은 `1`로 끝납니다. Herdr 앱은 셸을 거치지 않고 ccam을 전체 경로로 시작하므로, 거기서는 ccam이 어떤 PATH에도 있을 필요가 없습니다. 실패했을 때 끝나는 방식은 같습니다. ccam을 시작하지 못한 터미널은 지우고 작업을 백그라운드에서 실행하며, ccam이나 Claude Code가 실패한 터미널은 읽을 수 있도록 남겨 둡니다.
- **herdr 밖과 Windows.** herdr 패널과 Herdr 앱 터미널 밖에서 `--pane`을 쓰면 `2`로 끝납니다. Windows에서는 에이전트를 백그라운드에서 실행하고 표준 오류에 그렇게 알립니다. Windows의 Claude Code는 강제로 종료하는 방법으로만 끝낼 수 있기 때문입니다.

[ccam 플러그인](/docs/install#claude-code-plugin)을 설치했다면 플러그인의 스킬과 `/ccam:agent-driven-development`는 Claude Code가 herdr나 Herdr 앱 안에서 실행될 때마다 자기가 시작하는 에이전트에 `--pane`을 붙이고, 일을 마친 뒤에는 자기가 연 herdr 패널을 닫습니다(Herdr 앱 터미널은 ccam이 직접 지웁니다). 이미 플러그인이 있다면 [업데이트](/docs/skills#3-update-or-remove)하세요.

## 동작 방식

1. **부른 계정은 제외합니다.** `ccam agent`를 부른 계정(ccam이 시작한 세션의 계정, 없으면 `CLAUDE_CONFIG_DIR`이 가리키는 폴더의 계정, 둘 다 없으면 이 폴더에서 시작되는 계정)은 [`--pane`](#in-herdr)이 아니면 에이전트를 실행하지 않습니다. 같은 Claude 계정에 로그인된 다른 폴더도 한도를 함께 쓰므로 제외합니다. `--cross-org`를 주지 않으면 에이전트는 부른 계정과 같은 [조직](/docs/account-selection#staying-in-one-organization) 안에서만 실행합니다.
2. **`ccam pick`처럼 고릅니다.** 사용량은 [`ccam pick`](/features/pick)과 같은 방식으로 조회하고, 2분 안에 잇따라 시작한 에이전트는 여유 있는 계정이 충분하면 서로 다른 계정을 받습니다.
3. **세션의 권한을 넘지 않습니다.** `claude -p`에서는 도구 사용을 허락해 줄 사람이 없으므로, 에이전트는 자신을 부른 세션의 권한 모드와 effort를 그대로 받습니다. 터미널에서 직접 실행하면 Claude Code의 기본 모드와 설정의 권한 규칙이 적용됩니다. `ccam agent`에는 권한을 더 주는 옵션이 없습니다.
4. **한도에 걸리면 대화를 다른 계정으로 넘깁니다.** 에이전트의 계정이 한도에 걸리면 ccam은 [플러그인 훅](/features/usage#the-limit-record)처럼 한도를 기록하고, 여유가 가장 많은 계정에서 같은 대화를 이어 갑니다. Claude Code가 대화를 그 계정으로 복사하고(`--resume <file> --fork-session`) 첫 메시지로 "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete."를 보냅니다. 계정마다 한 번씩만 시도합니다.
5. **에이전트 대화는 모두 기록합니다.** 기록은 `~/.local/state/ccam/agent/<session id>.json`에 30일 동안 남으며, 계정, 폴더, 작업 제목, 부른 계정과 Claude Code 세션, 상태, 이어 가는 세션(다른 실행에서 이어진 경우의 `follows`), 실행 중인 herdr 패널이나 Herdr 앱 터미널(`--pane`), 시작·종료 시각이 들어 있습니다. 에이전트가 실행되는 동안 그 `ccam agent`는 기록 옆에 잠금 파일 `<session id>.lock`을 잡고 있습니다. `--list`는 이 파일로 실행 중인 에이전트와 강제로 종료된 에이전트를 구분하며, 에이전트의 출력은 읽지 않습니다. `--resume <id>`는 그 대화를 원래 폴더에서 이어 가며, 처음 실행한 계정에 여유가 있으면 그 계정으로, 없으면 다른 계정으로 실행합니다. [`ccam next --continue`](/features/next)는 에이전트 대화를 건너뛰므로 내 대화를 계속 이어 갑니다.

## 안전장치와 예외 상황

- 에이전트는 자기 에이전트를 시작할 수 없습니다. ccam이 에이전트에 `CCAM_AGENT=1`을 붙이고, 그 안에서는 `ccam agent`가 실행을 거부합니다.
- `ccam agent`를 멈추면(Ctrl+C, 시그널, Claude Code가 명령을 중단할 때) 에이전트도 함께 멈춥니다. `--pane`에서는 에이전트의 Claude Code가 끝나고 패널이나 터미널은 열린 채로 남습니다.
- 에이전트는 자신을 부른 대화를 보지 못하고 받은 작업만 압니다.
- 같은 파일을 동시에 고치는 에이전트들은 서로의 작업을 덮어씁니다. 각자 맡을 부분이나 git worktree를 따로 주세요.
- 부른 세션이 다른 계정으로 옮겨 가면([`auto_switch`](/features/auto-switch)) 그 세션이 시작한 에이전트도 함께 멈춥니다. 대화는 남아 있으므로 `--resume <id>`로 이어 갈 수 있습니다.
- `agent`는 명령 이름이라 새 계정의 이름을 `agent`로 지을 수 없습니다. 이미 그 이름인 계정은 `ccam run agent`로 시작합니다.

## 관련 문서

- [계정 선택 방식](/docs/account-selection)
- [스크립트용 계정 고르기](/features/pick)
- [한도에 걸렸을 때 이어 가기](/features/next)
- [모든 계정의 백그라운드 세션](/features/agents)

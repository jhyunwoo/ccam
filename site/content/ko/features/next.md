---
title: 한도에 걸렸을 때 이어 가기
description: "계정이 사용량 한도에 걸리면 ccam next --continue로 대화를 다른 계정에서 이어 가고, /ccam:switch로 대화를 넘기고, --fallback으로 -p 작업을 다시 실행합니다."
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

사용량 한도 때문에 Claude Code가 멈추면 초기화를 기다려도 되고, 내 다른 계정으로 바로 이어 가도 됩니다. ccam으로 이어 가는 방법은 네 가지입니다.

- `ccam next --continue`는 두 계정이 대화 기록을 공유하든 안 하든 이 폴더의 마지막 대화를 다른 계정에서 엽니다([아래](#continue)). 옵션 없는 `ccam next`는 다음 계정으로 새 세션을 엽니다.
- Claude Code 안에서는 [ccam 플러그인](#inside-claude-code)이 세션이 한도에 걸렸을 때 알려 주고, `/ccam:switch`로 대화를 넘길 수 있습니다.
- [계정 자동 전환](/features/auto-switch)을 켜 두면(Linux와 macOS) Claude Code가 한도에서 멈춘 대화형 세션을 ccam이 알아서 옮깁니다.
- `claude -p`를 실행하는 스크립트에서는 `ccam --fallback`이 다른 계정으로 명령을 다시 실행합니다([아래](#run-again-at-the-limit)).

## 사용법

### 다음 계정으로 바꾸기

```sh
ccam next
```

`ccam next`는 다음 계정으로 새 Claude Code 세션을 시작합니다. 다음 계정은 마지막으로 쓴 계정 다음 번호의 로그인된 계정입니다. `use_priority = true`이면 번호 대신 [우선순위](/docs/account-selection#priority) 순서를 따릅니다. ccam은 전환 내용을 표준 오류에 `→ <from> → <to>`로 출력한 뒤 `ccam <name>`과 같은 방식으로 새 계정의 Claude Code를 시작합니다. `<from>`은 마지막으로 쓴 계정이고, `--continue`를 쓰면 대화가 있는 계정입니다.

**Team·Enterprise 시트.** 자동 계정 선택(`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, 대시보드의 `n`, 그리고 켜 두었을 때의 [`auto_switch`](/features/auto-switch))은 같은 Claude Team이나 Enterprise 조직의 시트 사이에서도 계정을 바꾸며, 이는 Anthropic의 약관 위반일 수 있습니다. 이 기능에 기대기 전에 [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)를 읽고 소속 조직과 Anthropic에 확인하세요.

### 여유가 가장 많은 계정 고르기

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

`--auto`는 `ccam usage`처럼 모든 계정의 사용량을 한꺼번에 조회하고, 로그인된 계정 중 여유가 가장 많은 계정을 고릅니다. 100%인 계정은 건너뜁니다([고르는 방식](/docs/account-selection#choosing-by-usage)). 이때 `→` 줄에 고른 이유가 함께 나옵니다. 계정의 순위를 정하는 방식은 두 옵션으로 바꿀 수 있습니다.

- `--max-usage <1-100>`: 사용량이 이 값보다 낮은 계정을 먼저 고르고, 그런 계정이 하나도 없을 때만 나머지에서 고릅니다. 옵션이 없으면 `config.toml`의 `auto_max_usage` 설정값을, 설정도 없으면 100을 씁니다.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom`은 5시간 사용량이 가장 낮은 계정과 3%p 안쪽인 계정 중 주간 사용량이 가장 적은 계정을, `expiring`은 5시간 한도가 가장 먼저 초기화되는 계정을, `expiring-weekly`는 주간 한도가 가장 먼저 초기화되는 계정을, `balance`는 하루당 남은 주간 사용량이 가장 많은 계정을 고릅니다([전략](/docs/account-selection#choosing-by-usage)). 옵션이 없으면 `auto_strategy` 설정값을, 설정도 없으면 `headroom`을 씁니다.

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org`: 다른 조직의 계정도 고릅니다. 이 옵션이 없으면 `cross_org = true`가 아닌 한, 전환하기 전 계정의 조직 안에서만 고릅니다([조직](/docs/account-selection#staying-in-one-organization)).
- `--wait[=<duration>]`: 여유 있는 계정이 없으면 종료 코드 75로 끝내지 않고, 첫 계정이 초기화될 때까지 기다립니다. 최대 5시간, 또는 지정한 시간(`--wait=2h`)만큼 기다립니다. 값은 `=` 뒤에 써야 하며, `--wait 2h`는 `--wait takes its value after '=': --wait=2h`라는 안내와 함께 거부합니다([자세히](/docs/account-selection#when-no-account-has-room)).

이 네 옵션은 `--auto`와 함께 쓸 때만 동작합니다.

### 대화 이어 가기

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

`--continue`(`-c`)는 새 세션 대신 이 폴더의 마지막 대화를 새 계정에서 엽니다. 두 계정이 대화 기록을 공유하는지와 상관없습니다. `--auto`와 함께 쓰면 여유가 가장 많은 계정으로 대화가 넘어갑니다. ccam이 대화를 찾아 넘기는 방식은 아래 [`--continue`](#continue)에서 설명합니다.

`--brief`는 `--continue`와 함께 쓸 때만 동작합니다. 대화 전체를 다시 여는 대신, ccam이 이전 대화를 정리한 요약으로 새 계정에서 새 대화를 시작하므로 새 계정이 대화 전체를 다시 읽지 않습니다([`--brief`](#brief)).

### Claude Code에 옵션 넘기기

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

`--dsp`는 `--dangerously-skip-permissions`를 `--` 뒤에 쓴 것처럼 Claude Code를 시작합니다. 이름 뒤의 모든 것을 넘기는 `ccam <name>`과 달리 `ccam next`는 인자를 직접 읽습니다. 그래서 `--model` 같은 Claude Code의 다른 옵션은 `--` 뒤에 쓰며, ccam은 그 인자를 그대로 `claude`에 넘깁니다. `--continue`를 쓰면 `--resume` 인자가 그 앞에 놓입니다. `--`가 없으면 `ccam: unknown flag: --model`로 멈춥니다.

### 선택 미리 보기

```sh
ccam --dry-run next --auto
```

`--dry-run`은 Claude Code를 시작하거나 실행을 기록하지 않고 `→ <from> → <to>`와 실행할 명령줄만 출력하므로, 차례도 넘어가지 않습니다. `--continue`도 함께 쓰면 어떤 대화를 이어 갈지도 알려 줍니다.

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## 동작 방식

ccam으로 실행할 때마다 그 시각을 `~/.local/state/ccam/last-used/<name>`에 적어 두고, `ccam next`는 이 파일들을 읽어 마지막으로 쓴 계정을 압니다.

1. 쓸 수 있는 로그인이 있는 계정을 모읍니다. `.credentials.json`(macOS에서는 키체인)에 있는 Claude 로그인으로, 완전히 만료되지 않았고 Claude Code가 지우지도 않은 것이어야 합니다. API 키를 쓰는 계정은 요금제 한도가 없으므로 고르지 않습니다.
2. `--auto`가 없으면 순서대로 돕니다. 마지막으로 쓴 계정 다음부터 번호 순서로 다음 로그인된 계정을 고릅니다. `use_priority = true`이면 우선순위 순서로, 우선순위가 같으면 번호 순서로 고릅니다. `--continue`를 주면 대화가 있는 계정에서 출발하고, `cross_org = true`가 아니면 그 계정의 조직 안에 머뭅니다.
3. `--auto`를 주면 `ccam usage`처럼 모든 계정의 사용량을 한꺼번에 조회해 여유가 가장 많은 계정을 고릅니다. `use_priority = true`이면 여유가 남은 계정 중 우선순위 번호가 가장 낮은 계정만 후보가 됩니다. 100%인 계정, 다른 조직의 계정(`--cross-org`가 없을 때), 같은 Claude 계정에 로그인된 폴더는 뺍니다.
4. 그다음 `ccam <name>`과 똑같이 고른 계정을 시작합니다. 계정의 링크를 확인하고, MCP 공유를 적용하고, 세션을 기록한 뒤, 자신을 Claude Code로 바꿉니다([계정 전환](/features/launch)).

두 규칙의 자세한 단계와 이를 바꾸는 설정(`auto_max_usage`, `auto_strategy`, `cross_org`, `use_priority`), 여유 있는 계정이 없을 때 어떻게 되는지는 [계정 선택 방식](/docs/account-selection)에 있습니다. 여유 있는 계정이 없으면 ccam은 코드 75로 끝나며, `--wait`을 주면 첫 초기화까지 기다립니다.

### --continue

1. 모든 계정에서 이 폴더의 마지막 대화를 찾습니다. `projects/<folder>/`의 `<session>.jsonl` 파일 중 가장 최근의 프롬프트나 답이 있는 것입니다. 폴더 이름은 Claude Code가 정하는 방식대로, 작업 폴더의 링크를 따라간 경로에서 영문자와 숫자가 아닌 글자를 모두 `-`로 바꾼 것입니다. `/mcp`, `/usage`, `/status`만 실행한 세션이나 빈 파일처럼 프롬프트도 답도 없는 세션은 건너뜁니다. 어떤 세션이 메모(사용량 한도나 `/ccam:switch`, 아래 참고)를 남겼고 그 뒤 2분보다 늦게 프롬프트나 답이 있는 대화가 없으면 바로 그 세션을 씁니다. `/exit` 때 Claude Code가 쓰는 줄은 세지 않습니다.
2. 대화가 속한 계정이 떠나는 계정이 되고, 새 계정은 위와 같이 고르되 `cross_org = true`(또는 `--auto`와 함께 쓴 `--cross-org`)가 아니면 같은 조직 안에서 고릅니다. 여러 계정이 그 대화 기록을 공유하면, `.claude.json`에서 그 대화를 마지막으로 실행했다고 나오는 계정(`lastSessionId`)이, 없으면 마지막으로 쓴 계정이 대화의 주인입니다.
3. 새 계정이 그 대화 기록을 공유하면(같은 그룹 폴더) `claude --resume <session id>`로 바로 그 대화를 엽니다(`--continue`는 폴더에서 가장 최근 대화를 여는 것이라 다를 수 있습니다).
4. 공유하지 않으면 `claude --resume <the conversation's file> --fork-session`을 실행합니다. Claude Code가 대화 전체를 새 세션 ID로 새 계정의 대화 기록에 복사하고, 원래 대화는 그대로 둡니다. 그 뒤로는 새 계정의 `--continue`가 이 대화를 찾습니다.
5. `--` 뒤에 `--agent`를 주지 않았다면, 대화가 쓰던 에이전트도 넘깁니다. 폴더의 `.claude/settings.local.json`이나 `.claude/settings.json`, 또는 계정의 `settings.json`에 있는 `agent` 설정을, 없으면 대화의 마지막 `agent-setting` 줄에 적힌 에이전트를 씁니다. Claude Code는 대화를 복사할 때(4단계) 에이전트를 되살리지 않아 모든 도구를 쓰는 기본 에이전트로 이어 가게 되기 때문입니다. 새 계정이 이전 계정의 에이전트, 플러그인, 설정(그룹으로 공유하는 같은 `agents`와 `plugins` 폴더, `settings.json`)을 공유하지 않으면, 전환을 알리는 줄 다음에 한 줄을 덧붙입니다. `work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`

새 계정은 첫 답에서 대화 전체를 다시 읽으므로, ccam이 대화 크기를 알려 줍니다. 프롬프트 캐시는 조직 사이에 공유되지 않고 개인 요금제는 저마다 하나의 조직이므로, 두 계정의 조직이 다르면 `prompt caches are not shared between organizations, so the first reply reads it all again`도 덧붙입니다. 이전 계정은 로그인했는데 새 계정은 로그인하지 않은 MCP 서버가 있으면 그 서버를 알려 줍니다. `work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)` 그룹으로 `history`를 공유하면 복사할 필요가 없어 대화가 하나로 유지되고, `/rewind`가 코드를 되돌릴 때 쓰는 체크포인트(`file-history/`)도 함께 공유됩니다.

### --brief

`--continue`는 대화 전체를 다시 열기 때문에 새 계정이 첫 답에서 대화를 모두 다시 읽습니다. `ccam next --continue --brief`는 대신 새 대화를 시작하며, 모델에 묻지 않고 ccam이 직접 쓴 이전 대화의 요약에서 출발합니다.

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

요약에는 다음 내용이 이 순서로, 쓸 것이 있을 때만 들어갑니다.

1. 대화 제목
2. 대화 기록 파일의 경로(Claude가 세부 내용이 필요할 때 찾아볼 수 있게)
3. 요청이 네 개보다 많았다면 첫 요청
4. Claude Code가 마지막으로 대화를 압축할 때 쓴 요약
5. 마지막 네 요청(`!` 명령과 슬래시 명령은 입력한 그대로)
6. Claude의 마지막 답
7. 할 일 목록
8. Claude가 마지막으로 고친 파일 10개
9. 폴더의 `git status --short --branch`(800자까지)

할 일 목록은 최대 10개까지 남깁니다. 끝난 항목부터 빼고, 그다음 가장 먼 단계를 빼서 지금 단계와 바로 다음 단계가 남게 합니다. 긴 부분은 가운데를 잘라 내며, 요약 전체는 16,000자를 넘지 않습니다.

요약은 나만 읽을 수 있는 `~/.local/state/ccam/brief/<session>.md`로 저장하며, 다음 `--brief` 때 7일이 지난 요약을 지웁니다. Claude Code는 프롬프트 하나로 시작하고, 프롬프트가 언급한 파일을 첨부합니다. `Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.` `--` 뒤에 프롬프트를 주면 마지막 문장 대신 들어가고(`Then: <your prompt>`), `--` 뒤의 다른 옵션은 그 뒤에 붙습니다.

Claude Code는 파일 언급을 `"`에서 끝내고 `#`에서 자르므로, 요약 경로에 둘 중 하나가 있으면 작업 폴더 기준의 상대 경로로 언급합니다. 그 경로에도 있으면 프롬프트에 파일 이름만 적고, Claude가 Read 도구로 읽습니다. 이 파일은 작업 폴더 밖에 있으므로 Read 도구가 먼저 묻습니다(Manual 모드의 `-p` 실행에서는 Claude Code가 읽기를 거부하고, Claude는 요약 없이 이어 갑니다).

`ccam --dry-run next --continue --brief`는 요약을 출력만 하고 저장하지 않습니다. 이전 대화는 그대로 남고 새 대화는 요약에 있는 것만 알기 때문에, 지금까지의 모든 과정보다 작업 자체가 중요할 때 `--brief`를 쓰세요. `--continue` 없이 쓰면 `--brief works with --continue`로 멈춥니다. 대화를 읽을 수 없거나 요약할 내용이 없으면 멈추고, `--brief` 없는 `ccam next --continue`가 대화 전체를 연다고 알려 줍니다. [릴레이](#relay)와 [`auto_switch`](#auto-switch)는 항상 대화 전체를 엽니다. Claude Code 자체의 `--brief` 옵션은 다른 옵션처럼 `--` 뒤에 씁니다.

## Claude Code 안에서

[ccam 플러그인](/docs/install#claude-code-plugin)은 훅 두 개를 추가합니다(Claude Code 2.1.78 이상).

- 턴이 사용량 한도에서 멈추면 대화를 메모하고, 알림을 지원하는 터미널(iTerm2, WezTerm, Windows 터미널, kitty, Ghostty)이라면 데스크톱 알림을 띄웁니다. ``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``

  Claude Code가 사용량 한도로 치는 메시지는 모두 알아봅니다. 5시간, 주간, 일반, 모델별 한도(`You've hit your session limit`, `You've hit your limit`, 모델 허용량의 `You've reached your …`), 사용량 크레딧과 지출 한도, 그리고 조직이 계정을 멈춘 경우입니다.

  Claude Code가 거부된 요청을 대화에 기록했다면, 훅은 초기화 시각까지 그 한도 전체를 가득 찬 것으로 기록합니다([한도 기록](/features/usage#the-limit-record)). 조직이 건 중지는 관리자가 언제든 풀 수 있으므로 예외입니다. 짧은 서버 쪽 일시 제한이나 API 키의 요청 한도는 사용량 한도가 아니므로 그대로 두며, 무인 세션(`-p` 실행과 백그라운드 세션)도 마찬가지입니다. 서브에이전트나 워크플로 에이전트가 사용량 한도에서 멈추면, 메인 대화가 그 에이전트를 기다리기만 하는 중이어도 세션이 멈춘 것으로 칩니다. Claude Code가 그 거부된 요청을 세션의 `subagents` 폴더에 있는 에이전트 자신의 파일에 기록하므로 훅이 거기서 읽습니다. 여러 에이전트가 한꺼번에 멈춰도 세션에는 메모 하나와 알림 하나만 남깁니다.

  Claude Code 2.1.234 이상은 세션에서 기다렸다가 5시간 한도가 초기화되면 스스로 이어 가기도 합니다. 알림은 대신 전환할 수 있다고 알려 주며, [`auto_switch`](/features/auto-switch)를 켜 두었다면(Linux와 macOS) 여유 있는 다른 계정이 있을 때 ccam이 알아서 전환합니다. 같은 Team이나 Enterprise 조직의 다른 계정이 없거나 다른 개인 요금제가 없어서 넘겨받을 계정이 없으면(`cross_org`를 켜면 다른 Claude 계정 누구나 넘겨받을 수 있음), 알림이 대신 `You have no other personal plans, so ccam cannot move this conversation.`이나 `You have no other accounts in Acme, so ccam cannot move this conversation.`로 끝납니다.
- `/ccam:switch [account]`는 요청을 보내기 전에 대화를 메모하고 턴을 끝냅니다. `/exit`를 입력한 뒤 `ccam next --continue`를 실행하면 지정한 계정(또는 다음 계정)에서 대화를 이어 갑니다. 아직 대화가 없는 세션에서는 이어 갈 것이 없다고 알려 줍니다. 이 명령은 사용자가 입력할 때만 실행됩니다. 플러그인 0.3.2부터 Claude는 `/ccam:switch`를 실행할 수 없고, Claude가 예약한 작업(CronCreate, ScheduleWakeup, `.claude/scheduled_tasks.json`)은 이 명령을 그냥 글자로 Claude에게 넘깁니다.

  지정한 계정이 대화의 조직 밖에 있으면(다른 Team이나 Enterprise 조직의 시트, 시트에서 개인 요금제로 또는 그 반대, 어느 쪽이든 API 키 계정), `cross_org`가 어떻든 `ccam next --continue`가 먼저 묻습니다. `ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]` 계정을 지정하지 않아 ccam이 고른 계정이 다른 조직이어도(`cross_org = true`일 때 그럴 수 있습니다) 똑같이 묻습니다. `ccam: the account picked for /ccam:switch is home, a personal plan, …` `y`나 `yes`라고 답해야만 옮기며, Linux와 macOS에서는 질문 전에 입력된 키를 먼저 버립니다. 다른 답을 하거나 물어볼 터미널이 없으면 대화와 메모를 그대로 둡니다. ``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work``(ccam이 고른 경우라면 `ccam next --continue`가 다시 고릅니다). 자동 선택과 마찬가지로 조직을 알 수 없는 계정은 어디와도 짝이 됩니다.

메모는 세션마다 한 파일인 `~/.local/state/ccam/handoff/<account>/<session>.json`에 있으므로, 한 계정의 두 세션이 서로의 메모를 덮어쓰지 않습니다. 메모는 12시간 동안 보관하고, 다음 세션이 시작될 때 한 번만 씁니다. 실행에 실패하면 다음 시도를 위해 남겨 둡니다. 메모는 Claude Code의 셸에서 `cd`로 이동했더라도 세션이 시작된 폴더에 속합니다. `ccam rename`은 메모 속 이름도 고치며, 메모가 가리키는 계정이 그사이 삭제됐다면 그 사실을 알리고 평소처럼 고릅니다.

### 릴레이

`config.toml` 맨 위에 `relay = true`를 두면 ccam은 자신을 Claude Code로 바꾸지 않고 대화형 세션 옆에서 계속 실행되며, `/ccam:switch` 뒤에 그 세션의 대화를 알아서 이어 갑니다(다른 세션이 남긴 메모에는 반응하지 않습니다). 훅이 Claude Code를 끝내면 ccam이 그 세션의 메모로 `ccam next --continue`를 실행합니다. 계정을 지정하지 않으면 대화가 쓰는 모델까지 따져 여유가 가장 많은 계정을 고르며, `cross_org = true`라서 그 계정이 다른 조직이라면 옮기기 전에 위의 질문을 합니다. Windows에서는 훅이 Claude Code를 끝낼 수 없으니 `/exit`를 입력하세요. 그러면 ccam이 이어 갑니다. 대화의 조직 밖 계정으로 옮길 때도 훅은 Claude Code를 끝내지 않고 `ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).`라고 알리며, `/exit`를 입력하면 ccam이 위의 질문을 합니다. 세션마다 기다리는 ccam 프로세스가 하나씩 생기므로 기본값은 꺼짐입니다.

릴레이로 이어 간 세션은 대화를 다시 열 때 되살아나지 않는 것들을 그대로 유지합니다. `--add-dir`, `--mcp-config`, 도구 목록, `--settings`, `--plugin-dir`, 시스템 프롬프트 옵션 같은 옵션과, 대화의 권한 모드, 세션의 effort, 대화가 쓰는 에이전트입니다([`--continue`](#continue) 참고). `--model`과 `--name`은 Claude Code가 대화에서 직접 되살립니다. 그 밖의 것(`--worktree`, `--debug`, `--remote-control`, ccam이 모르는 옵션)은 `ccam: not carried over: …`로 알려 줍니다. 이 전환은 대화 기록 공유에 관한 질문을 하지 않으며, 전환 중에 입력한 내용은 버립니다. 묻는 것은 다른 조직의 계정으로 옮기기 전의 질문 하나뿐입니다.

릴레이는 Claude Code가 `/ccam:switch`의 요청대로 끝났을 때만 대화를 이어 갑니다. `/exit`를 먼저 입력했거나, 끝나는 동안 Ctrl+C를 눌렀거나, ccam이 행업이나 다른 시그널을 받았거나, 터미널이 사라졌다면 이어 가지 않습니다. 이때 메모는 남아 있으므로 나중에 `ccam next --continue`로 이어 갈 수 있습니다. 이전 버전 ccam의 릴레이로 시작한 세션이나 무인 세션(`-p` 실행과 백그라운드 세션)은 훅이 끝내지 않고 `/exit` 안내만 보냅니다. `claude remote-control`은 릴레이 없이 실행됩니다.

### `auto_switch`

`config.toml` 맨 위에 `auto_switch = true`를 두면(Linux와 macOS), Claude Code가 대화형 세션을 사용량 한도에서 멈추고 같은 종류의 다른 계정에 여유가 있을 때 ccam이 알아서 옮깁니다. 플러그인 훅이 Claude Code를 끝내고, ccam이 `/ccam:switch` 뒤의 [릴레이](#relay)처럼 그 계정에서 대화를 이어 갑니다. 기본값은 꺼짐이고 실험 기능이며, 켜면 [요금제 약관](/features/auto-switch#anthropic-s-terms)을 어길 수 있습니다. 켜는 방법, 세션을 옮기는 조건, 옮길 때 드는 비용, 절대 하지 않는 일, Anthropic 약관의 내용은 [한도 도달 시 계정 자동 전환](/features/auto-switch)에서 설명합니다.

## 한도에서 다시 실행

`ccam next`는 멈춘 대화형 세션을 위한 명령입니다. 스크립트나 예약 작업의 `claude -p` 같은 비대화형 실행은 사용자를 기다릴 수 없으므로, 계정 이름 앞에 `--fallback`을 붙이면 ccam이 대신 전환합니다.

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

두 번째 줄처럼 계정 이름 없이 쓰면 첫 시도는 폴더 계정이나 기본 계정으로 실행합니다. `ccam run --fallback work`는 `ccam --fallback work`를 길게 쓴 형태입니다.

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. `--fallback`은 `-p`나 `--print`와 함께 쓸 때만 동작하며, 그렇지 않으면 멈추고 `ccam next --auto --continue`를 안내합니다.
2. 파이프로 들어온 표준 입력은 10 MiB까지 한 번 읽어 모든 시도에 똑같이 줍니다. Claude Code처럼 입력이 시작되기를 최대 3초까지 기다리며(`--input-format stream-json`은 예외), 파이프가 열려 있는데 아무것도 오지 않으면 입력 없이 실행하고 그 사실을 표준 오류에 적습니다.
3. `claude`를 `exec` 대신 자식 프로세스로 시작해 표준 출력은 붙잡아 두고, 표준 오류는 나오는 대로 넘깁니다.
4. `claude`가 0으로 끝나거나 다른 이유로 실패하면, 붙잡아 둔 출력과 종료 코드를 그대로 넘깁니다. 시그널로 끝난 실행(128보다 큰 종료 코드)도 마찬가지입니다. 멈추라는 요청을 받은 것이므로 다시 실행하지 않습니다.
5. Claude Code의 메시지가 한도라고 말할 때 실패를 사용량 한도로 봅니다. [훅](#inside-claude-code)이 아는 사용량 한도 메시지라면 무엇이든 해당하며, `--output-format json`이나 `stream-json` 출력 안에 있어도 됩니다. 계정의 사용량에서 5시간, 주간, `--model` 한도가 100%로 보일 때(한도 기록 포함)도 마찬가지입니다.
6. 그러면 그 시도의 출력을 버리고, 로그인된 다른 계정으로 같은 명령을 실행합니다. `--auto`가 고를 계정을 먼저([고르는 방식](/docs/account-selection#choosing-by-usage)), 그다음 사용량을 조회할 수 없는 계정을 번호순으로(`use_priority = true`이면 우선순위 순서가 먼저) 시도합니다. 100%인 계정은 건너뛰고, API 키 로그인 계정은 시도하지 않으며, 계정마다 한 번만 시도합니다.
7. 인자에 `-c`, `--continue`, `-r`, `--resume`이 있으면 대화를 찾을 수 있도록 같은 대화 기록 그룹의 계정만 시도합니다.
8. `--auto`처럼 같은 조직의 계정만 시도합니다(`cross_org = true`면 이 제한이 없어집니다).

다음 계정은 `--auto`와 같은 규칙(`auto_max_usage`, `auto_strategy`, `--model` 한도)으로 고릅니다. 남은 계정이 없으면 마지막 시도의 출력을 내보내고, 여유가 남은 로그인된 계정이 없다고 알린 뒤 코드 75로 끝납니다. 계정 이름 앞에 `--wait`을 주면(`ccam --fallback --wait=2h work -p …`) 대신 첫 계정이 초기화될 때까지 기다렸다가 모든 계정을 다시 시도할 수 있습니다. 방금 한도에 걸린 계정을 곧바로 다시 실행하지 않도록 항상 한 번은 먼저 기다립니다. 시간은 기다릴 때마다가 아니라 실행 전체의 대기 시간을 제한합니다. `--wait 30m`처럼 띄어 쓰면 `ccam next`와 같은 안내와 함께 거부합니다. Claude Code 인자 앞의 `--`는 다른 실행과 똑같이 동작합니다(`ccam --fallback work -- -p …`). `ccam --dry-run --fallback work -p …`는 첫 시도의 명령을 출력합니다.

대화형 세션은 [`auto_switch`](/features/auto-switch)를 켜지 않는 한 저절로 전환되지 않습니다. `ccam statusline install`을 해 두면 5시간이나 주간 사용량이 90%에 이를 때 상태 표시줄에 `→ ccam next --auto --continue`가 붙습니다. 직접 쓰던 상태 표시줄 명령을 감싸고 있다면 붙지 않습니다([모든 계정 사용량 보기](/features/usage)).

## 안전장치와 예외 상황

- 로그인이 없는 계정은 고르지 않습니다. 로그인된 다른 계정이 없으면 옵션 없는 `ccam next`는 `no logged-in account other than <name>`로 멈춥니다.
- `--continue`인데 폴더에 대화가 없으면 `no account has a conversation in <folder> to continue`.
- `--auto`에서 조직 규칙 때문에 남는 계정이 없으면 `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.
- `--auto`에서 로그인된 계정이 없으면 `no logged-in account to pick`. 모든 계정이 가득 찼거나 사용량을 알 수 없으면 `` no account with known usage and headroom (see `ccam usage`) ``. 둘 다 종료 코드 75로 끝납니다.
- `--max-usage`, `--strategy`, `--wait`, `--cross-org`는 `--auto`와 함께만 쓸 수 있으며, 1-100 밖의 값이나 모르는 전략은 거부합니다.
- 포크는 대화만 복사하고 계정의 다른 상태는 복사하지 않습니다. 대화 기록을 공유하지 않으면 원래 계정의 `file-history/` 체크포인트는 따라오지 않습니다.
- `--auto`는 `--dry-run`이어도 네트워크 요청을 보냅니다. 읽기만 하며, 토큰 파일에는 절대 쓰지 않습니다.
- 고른 계정은 `ccam <name>`과 같은 경로로 시작하므로 같은 확인을 거칩니다. 같은 대화 기록을 공유하는 다른 Claude Code 세션이 이 폴더에서 실행 중일 때의 경고도 포함됩니다.
- `last-used`는 Claude Code가 실제로 시작될 때만 기록합니다. `--dry-run`은 이 파일을 건드리지 않으므로 미리 보기로는 순서가 넘어가지 않습니다.
- `--fallback`은 시도가 끝날 때까지 표준 출력을 붙잡아 두므로, `--output-format stream-json` 같은 스트리밍 출력도 끝에 한꺼번에 나옵니다. `stream-json` 입력을 흘려보내며 답을 기다렸다가 다음 입력을 보내는 클라이언트는 `--fallback`을 쓸 수 없습니다. 첫 시도가 한도에 걸리기 전에 바꾼 파일은 바뀐 채로 남고, 다음 시도는 프롬프트를 처음부터 다시 실행합니다.

## 관련 문서

- [계정 선택 방식](/docs/account-selection)
- [한도 도달 시 계정 자동 전환](/features/auto-switch)
- [모든 계정 사용량 보기](/features/usage)
- [계정 간 공유](/features/share)
- [Claude Code 사용량 한도에 걸렸을 때 할 일](/guides/usage-limit-workflow)

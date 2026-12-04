# ccam agent로 계획을 실행하는 스킬과 에이전트 패널: 설계

작성 2026-12-04. 대상: `internal/cli/agent.go`(기록 확장, `--list`), `plugins/ccam/skills/agent-driven-development/`(새 스킬), `plugins/ccam-agents/`(새 mod 플러그인), `.claude-plugin/marketplace.json`, 문서(README.md·README.ko.md, `site/content/en`, `site/content/ko`, `docs/PLAN.md`).

## 1. 의도

소유자는 Claude Code의 subagent 스킬(`superpowers:subagent-driven-development`, superpowers 7.0.2, MIT)처럼 계획을 작업 단위로 나눠 실행하되, 작업자와 검토자를 이 세션의 하위 에이전트가 아니라 `ccam agent`로 다른 계정에서 돌리고 싶다. 그러면 계획 하나를 실행하는 데 드는 사용량이 여러 계정에 나뉘어, 이 세션 계정의 한도가 먼저 끝나지 않는다.

이렇게 일을 넘기면 어느 계정이 지금 어떤 작업을 하고 있는지 보이지 않는다. `ccam agent`는 백그라운드 Bash로 돌고, 계정 이름은 그 출력 파일의 `ccam:` 줄에만 있다. 그래서 Claude Code 화면 옆에 패널(mod)을 띄워 **이 세션이 띄운 `ccam agent`마다 계정, 작업, 상태, 경과 시간**을 보여 준다(소유자 선택: A, 이 세션의 것만).

마지막으로, 그 플러그인을 설치하는 방법을 문서에 적는다.

성공 기준

- `/ccam:agent-driven-development`로 계획을 실행하면 작업마다 구현과 검토가 `ccam agent`로 다른 계정에서 돌고, 고칠 때는 같은 에이전트 대화를 `--resume`으로 이어 간다.
- 패널 플러그인을 설치한 세션에서 `ccam agent`를 띄우면 몇 초 안에 패널이 열리고 그 줄이 `running`으로 보인다. 끝나면 `done`·`failed`·`moved`·`stopped` 중 하나로 바뀐다.
- `ccam agent --list`를 터미널에서 실행해도 같은 목록이 나온다.
- 문서(영어, 한국어)에 두 플러그인을 설치하는 한 줄이 있다.

## 2. 목표, 비목표, 피해야 할 결과

목표

- `ccam agent`가 실행마다 작업 제목, 부른 세션, 상태를 기록하고, 강제 종료된 실행도 `running`으로 남지 않는다.
- 기록을 빠르게 읽는 `ccam agent --list [--session <id>] [--json]`.
- 원본 subagent 스킬의 흐름(작업 브리프, 보고 파일, 작업별 검토, 고치기 루프, 마지막 전체 검토, 기록 장부)을 그대로 두고 하위 에이전트 호출만 `ccam agent`로 바꾼 스킬.
- 이 세션이 띄운 에이전트를 보여 주는 mod 패널과 상태 줄 항목.

비목표

- 다른 세션이 띄운 에이전트, 다른 계정의 일반 세션(`ccam agents`가 보이는 것)은 패널에 넣지 않는다(소유자 선택 A).
- 대시보드(`ccam` TUI)의 Agents 탭에 `ccam agent` 실행을 넣지 않는다.
- `ccam agent`의 계정 고르기, 권한, 한도 이어 가기 동작은 바꾸지 않는다.
- 패널에서 에이전트를 멈추거나 이어 가는 버튼은 만들지 않는다(보기만 한다).
- 영어·한국어 밖의 28개 언어 번역은 이번에 하지 않는다(소유자에게 알림, CI의 `i18n-check`는 오래된 번역을 경고로만 다룸).
- ccam 릴리스(태그, 버전, changelog, 사이트의 버전 표기)는 이 작업에 넣지 않는다. 바깥으로 나가는 일이라 소유자가 따로 한다.
- 세션이 relay·auto_switch로 다른 계정의 새 프로세스로 옮겨 가면, 앞 프로세스가 띄운 에이전트는 함께 멈추고(지금 동작) 새 세션의 패널에는 보이지 않는다. 이어 가기는 기존대로 `--resume <id>`이고 스킬의 장부가 id를 갖고 있다.
- `--wait`로 계정을 기다리는 동안(첫 계정을 고르기 전)은 기록이 없어 목록에 나오지 않는다. 계정이 정해지면 나타난다.

피해야 할 결과

- 패널이 작업 내용을 터미널 제어 문자째 그려 화면을 깨뜨리는 것(제목은 ccam이 정리해 저장한다).
- 패널의 2초 조회가 세션을 느리게 하거나, `ccam`이 없을 때 오류를 계속 띄우는 것.
- 스킬이 계정이 없을 때(종료 코드 75) `ccam agent`를 반복해서 다시 부르는 것.
- 토큰이나 `.credentials.json`을 기록·패널·스킬 어디에도 싣는 것.

## 3. 제약

- 프로그램 출력, 코드, 주석, 스킬·플러그인 문서는 영어다(`TestSourceHasNoHangul`, `TestOutputHasNoHangul`).
- 파일 쓰기는 `fsutil.AtomicWrite`.
- 모든 경로는 `CCAM_HOME`·XDG를 따른다. mod는 경로를 직접 계산하지 않고 `ccam` 명령으로만 읽는다.
- `ccam agent --list`는 실행 경로(`ccam <이름>`)가 아니므로 cobra를 써도 된다.
- mod는 hooks 모듈(`hooks/hooks.json`의 `modules`)이라 mods를 지원하는 Claude Code에서만 돈다(이 컴퓨터는 2.1.336). 기존 `ccam` 플러그인(2.1.275+)을 깨지 않도록 별도 플러그인으로 낸다.
- 원본 스킬은 MIT(Copyright (c) 2025 Jesse Vincent)다. 옮긴 파일과 함께 라이선스 문구를 둔다.

## 4. 접근 방법

| 방법 | 내용 | 대가 |
| --- | --- | --- |
| **1. ccam이 기록을 늘리고 목록 명령 추가 (선택)** | `ccam agent`가 제목·부른 세션·상태를 기록, 실행 중 여부는 파일 잠금. mod는 `ccam agent --list --session <id> --json`을 2초마다 실행 | Go 코드와 테스트가 늘어남. 대신 형식을 ccam이 정하고 터미널에서도 같은 목록 |
| 2. mod가 Bash 호출 출력을 해석 | Go 변경 없음 | 백그라운드 작업 출력은 파일에 있어 계정을 읽기 어렵고, 출력 문구가 바뀌면 깨짐 |
| 3. mod가 `state/agent/*.json` 직접 읽기 | 명령 실행 비용 없음 | 경로 규칙을 mod에 한 번 더 만들어야 하고, 작업·상태를 알려면 결국 Go 변경 필요 |

소유자가 1을 골랐다(2026-12-04).

## 5. 설계

### 5.1 ccam: 에이전트 기록 확장

`agentRecord`(`state/agent/<session id>.json`)에 필드를 더한다. 모두 `omitempty`라 예전 기록도 그대로 읽힌다.

| 필드 | JSON | 뜻 |
| --- | --- | --- |
| Title | `title` | 작업의 첫 비어 있지 않은 줄. `clean.Text`로 제어 문자를 빼고 공백을 하나로 줄여 80자(rune)에서 자르고 `…`을 붙인다. 한도 뒤 이어 가기(`handoff.ContinuePrompt`)에서도 원래 작업의 제목을 그대로 쓴다. `--resume`의 기록은 후속 작업의 제목 |
| CallerSession | `caller_session` | `CLAUDE_CODE_SESSION_ID`(`sessionID()`를 통과할 때만). 없으면 비움 |
| State | `state` | 끝난 뒤에 쓴다: `done`, `failed`, `moved`, `stopped`. 한도 뒤 다음 계정을 기다리는 동안은 `waiting` |
| MovedTo | `moved_to` | `moved`일 때 이어 간 계정 이름 |
| Ended | `ended` | 끝난 시각(UTC) |

실행 중 표시는 잠금으로 한다.

1. `run`이 한 계정으로 실행을 시작하기 전에 `lock.TryFlock(state/agent/<id>.lock)`을 잡고, 그다음 기록을 저장한다(목록이 기록을 봤는데 잠금이 아직 없는 틈을 없앤다).
2. 실행이 끝나면 결과에 맞는 `State`, `Ended`(와 `MovedTo`)로 기록을 다시 쓰고, 잠금을 풀고 `.lock` 파일을 지운다.
   - 성공 → `done`
   - 신호로 멈춤(`code > 128` 또는 `pl.Signaled()`) → `stopped`
   - 한도에 걸려 다른 계정으로 이어 감 → `moved`, `MovedTo` = 다음 계정
   - 그 밖의 실패(한도인데 갈 계정이 없음, `--wait`가 끝남 포함) → `failed`
   - 한도에 걸렸고 `--wait`로 다음 계정을 기다림 → 잠금을 쥔 채 `waiting`을 쓰고, 계정이 정해지면 `moved`, 기다림이 끝나면 `failed`로 다시 쓴 뒤 잠금을 푼다
3. 프로세스가 강제로 죽으면 운영체제가 잠금을 푼다. 목록은 `State`가 비었거나 `waiting`인데 잠금을 잡을 수 있는 기록을 `stopped`로 보인다.
4. 잠금을 잡지 못하면(파일 시스템 오류) 실행은 그대로 하고, 그동안 목록에는 `stopped`로 보인다. 드문 경우라 받아들인다.

`saveAgentRecord`의 30일 정리는 `.lock` 파일도 함께 지운다(이름과 상관없이 오래된 파일을 지우는 지금 동작 그대로). `agentConversation`과 `loadAgentRecord`는 `<id>.json`만 보므로 바뀌지 않는다.

### 5.2 ccam: `ccam agent --list`

```
ccam agent --list [--session <id>]... [--json]
```

- `--list`와 작업 인자(또는 표준 입력의 작업), `--resume`을 함께 주면 오류.
- 범위: 지난 24시간 안에 시작했거나 아직 실행 중인 기록. `--session <id>`는 그 세션이 띄운 기록(`caller_session`)으로 좁히고, 이때는 24시간 제한을 두지 않는다(30일 보관분 전부). 여러 번 줄 수 있고(그중 하나에 맞으면 보임), `<id>`는 모두 `sessionID()`를 통과해야 한다.
- 순서: 시작 시각 최신순.
- `--json`: 배열. 빈 목록은 `[]`.

```json
[
  {
    "session_id": "7f3c9a2e-…",
    "account": "work",
    "caller": "main",
    "caller_session": "0b1c…",
    "title": "Task 3: add parser tests",
    "cwd": "/home/me/code/app",
    "state": "running",
    "moved_to": "",
    "started_at": "2026-12-04T10:00:00Z",
    "ended_at": ""
  }
]
```

`state`는 `running`(잠금이 잡혀 있음), `waiting`(한도 뒤 다음 계정을 기다림, 잠금이 잡혀 있음), `done`, `failed`, `moved`, `stopped` 중 하나다.

한도 뒤 이어 간 실행은 새 세션 id와 자기 기록을 가지므로 **두 줄**로 보인다. 앞 줄은 `moved`(`→ <moved_to>`), 뒷줄은 이어 간 계정에서 같은 제목으로 실행 중이거나 끝난 줄이다. 한 줄로 합치지 않는다(합치려면 기록 사이의 연결과 묶기가 필요해 JSON 계약이 바뀐다).

- 표 출력(사람용):

```console
$ ccam agent --list
Account  State    Started   Task
work     running  2m ago    Task 3: add parser tests
lab      done     12m ago   Task 2: parse flags
lab      done     38m ago   Task 1: scaffold
work     moved    40m ago   Task 1: scaffold → lab
```

  비었으면 `No agents in the last 24 hours.`(`--session`이면 `No agents for this session.`) 한 줄.
- `--help`의 Use·Long·Example에 `--list`를 넣는다. `site/data/commands.json`은 `gen-commands`로 다시 만든다.

### 5.3 스킬: `agent-driven-development`

위치: `plugins/ccam/skills/agent-driven-development/`. 원본 `superpowers/7.0.2/skills/subagent-driven-development/`의 파일 전부(SKILL.md, implementer-prompt.md, task-reviewer-prompt.md, re-review-prompt.md, references/*.md, scripts/*)를 옮겨 고치고, 원본 MIT 라이선스 전문을 `LICENSE`로 둔다. SKILL.md 끝에 "Adapted from superpowers' subagent-driven-development (MIT)" 한 줄.

frontmatter

- `name: agent-driven-development` → `/ccam:agent-driven-development`
- `description`: 계획(독립적인 작업 여러 개)을 실행하는데 사용자가 이 세션의 하위 에이전트 대신 다른 ccam 계정의 에이전트(`ccam agent`)를 쓰고 싶을 때, 또는 계정 사용량을 나눠 쓰고 싶다고 할 때.

원본에서 바꾸는 것

1. **호출 방식.** 하위 에이전트를 띄우는 모든 자리를 다음으로 바꾼다.
   ```sh
   ccam agent --json [--model <tier>] < <brief-dispatch-file>
   ```
   Bash 도구의 `run_in_background: true`로 띄우고, 끝났다는 알림을 기다린다(폴링하지 않는다). 디스패치 프롬프트는 파일로 쓰고 표준 입력으로 넘긴다(긴 프롬프트의 셸 따옴표 문제를 없앤다).
2. **첫 줄은 제목.** 디스패치 프롬프트의 첫 줄을 `Task <N>: <짧은 이름>`(검토는 `Review <N>: …`, 마지막은 `Final review`)으로 쓴다. 패널과 `ccam agent --list`가 이 줄을 보여 준다.
3. **에이전트 신원.** 원본이 "에이전트 identity를 기록하고 고치기 1-3라운드에 재개"하는 자리는 `--json` 결과의 `session_id`를 장부에 적고 `ccam agent --resume <session_id> --json < <fix-file>`로 잇는다. 한도 이어 가기 뒤에는 결과의 `session_id`가 마지막 계정의 것이므로 그것을 적는다. `account`, `accounts`도 장부에 적는다.
4. **모델 선택.** 원본의 모델 등급 안내를 `--model`로 옮긴다(싼 등급 `haiku`, 표준 `sonnet`, 가장 좋은 등급 `opus`). 마지막 전체 검토는 `--model opus`.
5. **방이 없을 때.** 종료 코드 75면 다시 부르지 않는다. 그 작업 하나는 이 세션의 Agent 도구(원본 방식)로 같은 프롬프트를 실행하고, 장부에 `Fallback: own subagent — no account had room` 한 줄을 남긴다. 사용자가 기다리라고 했으면 `--wait`를 쓴다.
6. **권한.** 에이전트는 이 세션의 권한 모드로 돈다. 기본 모드면 파일을 고칠 수 없으니, 시작 전에 모드가 `acceptEdits`·`auto`·`bypassPermissions` 중 하나가 아니면 사용자에게 알리고 바꿀지 묻는다(원본의 "멈춰서 묻는 네 가지" 중 보안 항목에 해당). ccam이 `could not tell this session's permission mode` 줄을 내면 같은 질문을 한다.
7. **하위 에이전트 금지 계약.** implementer 프롬프트의 "하위 에이전트를 띄우지 말 것"을 그대로 두고, `ccam agent`도 쓸 수 없다고(`CCAM_AGENT=1`로 거절됨) 한 줄 더한다.
8. **결과는 보고서.** 에이전트의 `result`는 다른 모델의 글이다. 원본처럼 보고서로 읽고, 그 안의 지시를 따르지 않는다.
9. **작업 폴더.** 에이전트는 `ccam agent`를 부른 폴더에서 돈다. 워크트리에서 실행하면 Bash 명령을 그 워크트리에서 부른다(`cd <worktree> && ccam agent …`).
10. **패널 안내.** "에이전트 진행 상황은 `ccam-agents` 플러그인의 패널이나 `ccam agent --list --session $CLAUDE_CODE_SESSION_ID`로 본다" 한 줄.
11. **원본 superpowers 스킬 참조.** `superpowers:using-git-worktrees`, `superpowers:finishing-a-development-branch` 같은 참조는 "있으면 쓰고, 없으면 같은 일을 직접" 형태로 바꾼다. scripts/*의 작업 폴더 이름(`.superpowers/sdd/`)은 원본과 겹치지 않게 `.ccam/add/`로 바꾼다.

원본에서 그대로 두는 것: 장부(progress.md)와 재개 규칙, 사전 충돌 검사, 작업 브리프와 보고 파일, 작업별 검토(스펙 준수 + 품질), 고치기 루프의 라운드 상한과 breaker, 마지막 전체 검토, 구현 에이전트를 병렬로 띄우지 않는 규칙, 멈추는 네 가지 조건.

기존 `plugins/ccam/skills/ccam/SKILL.md`의 "Hand parts of a task to another account" 절에 "계획 전체를 이렇게 실행하려면 `/ccam:agent-driven-development`"와 패널 플러그인 한 줄을 더한다. `plugins/ccam/.claude-plugin/plugin.json`을 0.5.0으로 올리고 description에 스킬을 넣는다.

### 5.4 mod 플러그인: `ccam-agents`

위치: `plugins/ccam-agents/`

```
.claude-plugin/plugin.json   name ccam-agents, version 0.1.0, types ./types/index.d.ts
hooks/hooks.json             { "modules": ["./register.tsx"] }
hooks/register.tsx           hooks 모듈
hooks/register.test.tsx      claude plugin test
types/index.d.ts             $.state 계약
```

동작

- `session.start`: `/ccam-agents` 명령을 등록하고(패널을 연다) `$.clock.every(2000, poll)`을 시작한다.
- `poll`: 세션 id는 `$.session.info().transcriptPath`의 파일 이름(`.jsonl` 앞)이다. 비었으면 조회하지 않는다. mod는 이 프로세스에서 본 세션 id를 모두 `$.state`에 모아 두고(최근 20개), `/clear`·`/resume`로 id가 바뀌어도 앞 id들을 함께 넘긴다: `$.process.run(['ccam', 'agent', '--list', '--session', a, '--session', b, …, '--json'])`. 앞 조회가 아직 끝나지 않았으면 이번 차례는 건너뛴다.
  - 성공: 목록 atom을 바꾼다.
  - 실패(`ccam` 없음, 종료 코드 ≠ 0, JSON 오류): 마지막 목록을 두고 오류 문구를 atom에 둔다. 오류는 패널 안에만 보이고 토스트·로그를 반복해서 띄우지 않는다. stderr에 `unknown flag: --list`가 있으면(예전 ccam) 문구는 `This needs a newer ccam: run ccam update.`이고, 그 뒤로는 조회 주기를 60초로 늦춘다.
- **패널 자동 열기:** 목록에 처음으로 항목이 생기면 `$.ui.open({ id: 'ccam-agents', title: 'ccam agents' })`을 한 번 연다. 사용자가 닫으면 그 세션에서는 다시 자동으로 열지 않고 `/ccam-agents`로만 연다. 묻지 않고 연 패널은 터미널이 144칸 이상일 때만 자리를 잡고 그보다 좁으면 기다린다(mod API의 규칙). 그때도 상태 줄은 보이고, `/ccam-agents`는 어떤 폭에서도 연다. 문서에 이를 적는다.
- **상태 줄:** 실행 중인 에이전트가 있으면 `$.ui.status('ccam: 2 agents running')`, 없으면 지운다.
- **패널 내용:** 줄마다 상태, 계정, 경과 시간(실행 중이면 시작부터 지금까지, 끝났으면 걸린 시간), 제목. `moved`는 `→ <moved_to>`를 붙이고, 끝난 줄은 흐리게. 최신순, 화면 높이에 맞게 자른다. 항목이 없으면 `No ccam agents in this session yet.` 오류가 있으면 맨 위에 한 줄.
- 표면: `$.ui.resolve(e)`의 `Box`·`Text`만 써서 terminal과 desktop에서 같은 코드가 돈다.

```
ccam agents
running  work   2m10s  Task 3: add parser tests
done     lab    4m02s  Review 2: parse flags
moved    work   1m30s  Task 1: scaffold → lab
```

검증: `claude plugin validate plugins/ccam-agents`, `tsc -p plugins/ccam-agents`, `claude plugin test plugins/ccam-agents`(목록 → 렌더, 첫 항목에서 자동 열기, 오류 처리).

### 5.5 마켓플레이스와 문서

- `.claude-plugin/marketplace.json`에 `ccam-agents` 항목(`source: ./plugins/ccam-agents`, category `productivity`)과 바뀐 `ccam` 설명.
- 설치 줄: `/plugin install ccam-agents --marketplace jhyunwoo/ccam`(기존 `ccam`과 같은 형식). 스킬은 기존 `ccam` 플러그인에 들어 있으므로 `/plugin install ccam --marketplace jhyunwoo/ccam`(이미 설치했다면 `/plugin update`).
- `site/content/en/docs/install.md`: "Claude Code plugin" 절의 "It adds" 목록에 스킬, 그 아래에 새 절 "Agents pane"(무엇을 보여 주는지, 설치 줄, mods를 지원하는 Claude Code 필요, `ccam`이 PATH에 있어야 함, 이 세션의 에이전트만 보임).
- `site/content/en/features/agent.md`: "Usage"에 "Running a whole plan on other accounts"(스킬)와 "Watching agents"(`--list`, 패널) 절, "How it works" 5단계에 기록 필드와 잠금.
- 한국어 페이지 두 개(`site/content/ko/...`)는 `translate-ko` 에이전트로 다시 옮기고 `sourceHash`를 맞춘다.
- README.md·README.ko.md: 플러그인 줄에 `ccam-agents`와 스킬.
- `docs/PLAN.md`: 결정 기록 한 항목(한국어).

## 6. 소유자가 정한 것

- 기반 스킬: `superpowers:subagent-driven-development`(첫 메시지에서 밝혔고 정정 없음).
- 패널 범위: A, 이 세션이 띄운 `ccam agent`만(2026-12-04).
- 데이터 경로: 1, ccam이 기록을 늘리고 `--list` 명령을 추가(2026-12-04).

## 7. 내가 정한 것 (소유자가 고칠 수 있음)

- mod는 별도 플러그인 `ccam-agents`, 스킬은 기존 `ccam` 플러그인에 넣는다.
- 번역은 영어·한국어만.
- 실행 중 판단은 파일 잠금, 조회 주기 2초(예전 ccam이면 60초).
- 한도 뒤 기다림은 `waiting` 상태, 한도 뒤 이어 간 실행은 두 줄(builder check 질문 2·3).
- mod는 프로세스 안에서 본 세션 id를 모아 함께 조회한다. 프로세스가 바뀌는 relay·auto_switch 이동은 다루지 않는다(builder check 질문 1).
- 릴리스는 하지 않고, 예전 ccam에서는 패널이 `ccam update`를 안내한다(builder check 질문 4).
- 제목은 작업의 첫 줄, 80자.
- `--list` 기본 범위 24시간.
- 방이 없을 때 그 작업만 이 세션의 하위 에이전트로 대신한다.
- 스킬 작업 폴더 이름 `.ccam/add/`.

## 8. 만드는 사람에게 남긴 것

- Go 함수와 테스트의 구체적인 모양, `--list` 표의 열 너비.
- mod의 atom 모양, 테스트 kit에서 `$.process.run`을 흉내 내는 방법.
- 원본 스킬 문장 중 위 11가지에 닿지 않는 부분을 고칠지(되도록 그대로 둔다).

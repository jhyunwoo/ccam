# herdr pane에서 도는 ccam agent: 설계

작성 2026-12-14.

대상:
- `internal/cli/agent.go`(새 `--pane`과 pane 안에서 claude를 띄우는 내부 입구)
- 새 파일 `internal/cli/agentpane.go`(herdr 호출과 기다리기)
- `internal/launcher`(새 대화를 여는 작업자의 이력 질문 건너뛰기)
- 스킬: `plugins/ccam/skills/ccam/SKILL.md`, `plugins/ccam/skills/agent-driven-development/SKILL.md`, ccam 플러그인 버전
- 테스트(`internal/cli`, `internal/e2e`, `testdata/`의 가짜 herdr)
- 문서(사이트, README, `docs/PLAN.md`, `CLAUDE.md`)

관련 설계: `docs/superpowers/specs/2026-12-13-herdr-restore-and-account-label-design.md`(herdr 복원과 사이드바 계정 표시). 이 설계는 그것에 기대지 않는다.

## 1. 의도

소유자는 herdr(코딩 에이전트용 터미널 멀티플렉서) 안에서 Claude Code를 쓰고, ccam 스킬로 작업의 일부를 다른 계정에 맡긴다(`ccam agent`, `/ccam:agent-driven-development`). 지금 그 작업자는 보이지 않는 백그라운드 `claude -p`라서, 무엇을 하는지 볼 수도 없고 권한 질문에 답할 수도 없다.

이 설계는 Claude Code가 herdr 안에서 돌 때 작업자를 **지금 pane 옆의 새 pane에서 대화형 Claude Code로** 띄운다. 사용자는 사이드바와 pane에서 작업자를 보고, 권한 질문에 답하고, 필요하면 끼어든다. 작업자를 띄우는 것은 ccam이 직접 한다. 그래서 `ccam agent`가 지금 작업자에게 지키는 규칙(계정 고르기, 권한 상한, 작업자 표시, 기록, 한도 처리)이 pane 작업자에게도 그대로 적용된다(소유자 선택).

성공 기준

- herdr pane 안의 Claude Code에서 `/ccam:agent-driven-development`로 계획을 실행하면, 구현자와 리뷰어가 차례로 옆 pane에서 다른 계정의 대화형 Claude Code로 뜬다. 부르는 쪽 Claude는 지금과 같은 JSON(`account`, `session_id`, `result` 등)을 받고, 계획은 지금처럼 이어진다.
- pane 작업자의 계정은 부른 계정까지 포함한 같은 pool의 계정 중에서 `ccam pick`과 같은 기준(전략, 상한, 우선순위)으로 가장 알맞은 것이 골린다. 부른 계정의 여유가 가장 많으면 부른 계정으로 뜬다(소유자 요청).
- pane 작업자는 지금 `ccam agent`의 작업자와 같은 권한 모드와 effort 상한, 같은 `CCAM_AGENT=1`을 받는다. `ccam agent --list`와 ccam-agents 창에 보이고, `ccam next --continue`는 그 대화를 건너뛴다.
- herdr 안에서 Claude가 다른 Claude Code를 pane으로 띄울 때는(사용자가 "herdr로 리뷰어 띄워줘"처럼 말해도) herdr의 `agent start --kind claude`가 아니라 ccam을 거친다(소유자 요청, 5.7).
- 작업자가 권한 질문에서 멈추면 herdr 알림으로 사용자에게 알린다. 부르는 쪽 Claude는 대신 답하지 않는다. 사용자가 pane에서 답하면 작업이 이어진다.
- 작업자는 일에 관한 질문을 사용자에게 하지 않고 답(보고)에 담는다. 부르는 쪽 Claude가 지금처럼 스펙과 계획으로 답한다(소유자 선택).
- 작업자가 답하면 ccam이 그 Claude Code를 끝낸다. pane은 작업자가 한 일을 보여 주며 남고, 후속 지시는 같은 pane에서 같은 대화를 다시 열어 보낸다. 부르는 쪽이 리뷰를 시작한 뒤에는 작업자가 파일을 바꾸지 않는다(소유자 선택).
- 작업자 계정이 작업 중 한도에 걸리면, 지금처럼 다른 계정으로 대화를 이어 간다. 같은 pane에서 이어진다.
- 사이드바에서 작업자 pane이 `claude · <계정> · agent`로 보인다. `ccam-herdr` 플러그인 없이도 보인다.
- herdr 밖에서는 아무것도 바뀌지 않는다.

## 2. 목표, 비목표, 피해야 할 결과

목표

- `ccam agent --pane`: herdr pane 안의 대화형 Claude Code로 작업자를 띄우고, 그 턴이 끝날 때까지 기다린 뒤 지금과 같은 형식으로 결과를 출력한다.
- `ccam agent --pane --resume <id>`: 앞 작업자의 pane이 아직 열려 있으면 그 pane에서, 아니면 새 pane에서 대화를 다시 열어 후속 지시를 보낸다.
- 두 스킬이 herdr 안(`HERDR_ENV=1`)에서 `--pane`을 쓰게 한다.
- `--pane`은 부른 계정도 후보로 둔다.
- ccam 스킬이 herdr 안에서 Claude Code를 pane으로 띄우는 모든 경우를 ccam으로 보낸다.

비목표

- 백그라운드 `ccam agent`(`--pane` 없음)의 계정 규칙을 바꾸는 것. 부른 계정은 지금처럼 빠진다. 같은 계정의 백그라운드 작업자는 Claude Code 자체 하위 에이전트와 다를 것이 없기 때문이다(9절).
- 스킬 규칙을 강제하는 것. herdr의 `agent start --kind claude`는 ccam이 막을 수 없다. 스킬의 지시로만 막는다.

- `ccam "$(ccam pick)" -p …`로 사람이 직접 짜는 작업(ccam 스킬의 "Run work on other accounts")을 pane으로 옮기는 것. 그 길은 스크립트용 `-p`로 그대로 둔다. 스킬은 "herdr 안에서 사용자가 지켜볼 일이면 `ccam agent --pane`을 쓰라"는 한 줄만 더한다.
- herdr의 `agent start`를 쓰는 것. 실행할 명령이 `claude`로 고정돼 있어 ccam을 거칠 수 없다(herdr `src/app/agents.rs`의 `interactive_agent_executable`).
- herdr 원격 machine(`--machine`)에서 띄우기, 새 tab·workspace·worktree에 띄우기.
- 켜고 끄는 설정. 스킬이 herdr 안에서 `--pane`을 붙이는 것이 켜는 것이다.

피해야 할 결과

- pane 작업자가 지금 `ccam agent` 작업자보다 큰 권한이나 다른 계정 규칙을 얻는 것. 특히 부르는 쪽 Claude가 작업자에게 인자나 권한 플래그를 넘길 길이 생기는 것.
- 부르는 쪽 Claude가 herdr(`agent send-keys`, `agent prompt`)로 작업자의 권한 질문에 답하는 것. 스킬이 금지하고, ccam은 그런 명령을 만들지 않는다.
- 같은 작업이 pane과 백그라운드에서 두 번 도는 것.
- 사용자의 pane을 닫거나, 사용자가 연 pane에 무언가를 입력하는 것. ccam은 자기가 연 pane만 다룬다.
- 작업 내용(task)이 셸을 거치는 것. 따옴표 처리, 셸마다 다른 문법(PowerShell), macOS 터미널의 한 줄 길이 제한에 걸린다.

## 3. 제약 (확인한 사실)

herdr는 GitHub main `fc0f99a`(2026-12-05, 문서 0.9.5)의 소스와 문서를 읽어 확인했다. 실제로 돌려 보지는 않았다.

herdr

- pane 안의 프로세스는 `HERDR_ENV=1`, `HERDR_PANE_ID`, `HERDR_BIN_PATH`, `HERDR_SOCKET_PATH`를 물려받는다. Claude Code의 Bash 도구로 돈 `ccam agent`도 부른 pane의 값을 받는다.
- `herdr pane split [<pane_id>|--current] --direction right|down [--cwd PATH] [--env KEY=VALUE] [--no-focus]`: 새 pane id는 JSON의 `.result.pane.pane_id`. 새 pane의 셸은 따로 뜬다.
- `herdr pane run <pane> "<명령>"`: 셸에 명령과 Enter를 넣는다. 성공은 받아들였다는 뜻일 뿐 실행됐다는 뜻이 아니다. macOS에서는 터미널의 한 줄 입력 제한을 넘는 명령을 거절한다.
- `herdr pane close <pane>`, `herdr pane process-info`, `herdr pane layout`.
- 직접 띄운 에이전트도 herdr가 프로세스 이름(`claude`)으로 알아보고, pane id로 지정할 수 있다(`agent get/wait/prompt/read <pane>`). 알아보기까지 0.5~8초가 걸린다. 그 전에는 에이전트 명령이 "에이전트 아님"으로 실패한다.
- `herdr agent wait <대상> [--until STATUS]… [--timeout MS]`: 기본은 `idle`, `done`, `blocked` 중 하나가 될 때까지. 지금 상태가 맞으면 바로 돌아온다. 턴 단위가 아니라 상태 단위다.
- `herdr agent prompt <대상> <글> [--wait]`: bracketed paste로 넣고 Enter. 에이전트가 `blocked`면 아무것도 보내지 않고 `agent_blocked`로 실패한다.
- `herdr notification show <제목> [--body 글] [--sound none|done|request]`: herdr 앱의 알림.
- `herdr pane report-metadata <pane> --source ID --agent claude --display-agent TEXT [--seq N]`: 사이드바 표시 이름. 자세한 규칙과 예외는 관련 설계의 3절과 같다(Claude 종료가 기록된 pane에서는 새 Claude를 알아본 뒤에 보내야 받아들여진다).
- herdr의 에이전트 스킬은 "에이전트가 권한 질문에서 멈추면 사용자에게 묻고, 대신 답하지 말라"고 한다.

Claude Code

- `claude --session-id <uuid> [플래그] -- "<글>"`은 대화형으로 뜨고 그 글을 첫 프롬프트로 보낸다. 대화형 claude는 처음 보는 폴더에서 "이 폴더를 믿는가" 질문을 먼저 띄운다(`-p`는 묻지 않음). 그 계정이 그 폴더를 처음 열면 작업자가 이 질문에서 멈춘다.
- 대화 파일(`projects/<프로젝트>/<세션 id>.jsonl`)에 프롬프트와 답이 쌓인다. ccam은 이미 마지막 답과 "답 뒤에 프롬프트가 또 왔는가"를 읽는다(`transcript.ReadDigest`의 `Answer`, `Unanswered`). 한도 행도 읽는다(`transcript.LastLimit`).

ccam

- `ccam agent`(`internal/cli/agent.go`)의 흐름:
  - 부른 계정(`callerProfile`)과 부른 세션의 권한 모드(`callerMode`), `CLAUDE_EFFORT`로 `-p --output-format json`에 `launcher.WithState`를 적용한다.
  - 계정은 부른 계정을 빼고 같은 pool 안에서 고른다(`agentRun.candidates`, `orgs.fits`). 같은 Claude 계정의 다른 폴더도 뺀다. 함께 시작한 작업자는 다른 계정을 받는다.
  - `ccam pick`은 부른 계정을 빼지 않는다. 2분 안에 골린 계정을 뒤로 미뤄 함께 시작한 작업자를 흩는다(`pick.go`의 `recentPick`, `spread`).
  - 매 실행마다 새 세션 id(`--session-id`)를 쓰고, 이어 갈 때는 `--resume <파일> --fork-session`.
  - `CCAM_AGENT=1`을 환경에 넣고, `state/agent/<세션 id>.json`(`agentRecord`)과 잠금 파일(`agentLockPath`)을 쓴다. 상태는 `running`, `waiting`, `done`, `failed`, `moved`, `stopped`.
  - 한도에 걸리면 한도를 기록하고(`recordAgentLimit`) 다음 계정으로 대화를 잇는다. 계정마다 한 번까지. 방이 없으면 75로 끝나고, `--wait`이면 기다린다.
  - 신호를 받으면 작업자에게 넘기고(`PassInterrupt`) `stopped`로 기록한다.
  - `--json` 출력은 `{account, session_id, result, is_error, accounts}`.
  - `CCAM_AGENT`가 있으면 `ccam agent`를 거절한다.
- `ccam run <계정>`이 대화를 여는 실행은 같은 history 그룹의 다른 Claude Code가 같은 폴더에서 돌고 있으면 TTY에서 "Run anyway?"를 묻는다(`launcher.historyCheck`). 새 `-p` 대화와 `launcher.Unattended`(relay의 자기 대화 잇기)는 묻지 않는다. pane 작업자는 대화형이므로 지금대로라면 이 질문에서 멈춘다.
- 실행 경로(`ccam <이름>`)의 10 ms 규칙은 이 변경과 상관없다. `ccam agent`는 실행 경로가 아니다.
- 프로그램 출력과 도움말은 영어만 쓴다(`english_test.go`). 스킬은 ccam 플러그인에 들어 있고 ccam 바이너리와 따로 업데이트된다.

## 4. 접근 방법

소유자가 골랐다.

1. **ccam이 pane을 직접 연다 (선택).** `ccam agent --pane`이 계정 고르기, 권한 상한, 작업자 표시, 기록, 한도 처리를 지금처럼 하고, 실행만 herdr pane 안의 대화형 Claude Code로 한다. 대가: ccam 코드와, 가짜 herdr를 쓰는 테스트가 는다.
2. 스킬 문서만 바꾼다. Claude가 herdr 명령과 `ccam "$(ccam pick)"`로 직접 띄운다. 빠르지만 부른 계정이 골릴 수 있고, 권한 상한·작업자 표시·기록·한도 처리가 모두 빠진다. `ccam agent` 규칙(작업자에게 더 큰 권한을 주는 길을 두지 않는다)과 어긋난다.
3. 버린 방법: herdr `agent start --kind claude`(명령이 `claude`로 고정), 셸 별칭으로 `claude`를 ccam으로 바꾸기(사용자 셸 설정을 건드림).

`--pane`이 돌아오는 시점

1. **턴이 끝날 때까지 기다린다 (내가 정함).** 지금 `ccam agent`와 같은 모양이다. 스킬의 흐름(백그라운드로 시작, 끝나면 JSON 읽기, `--resume`으로 후속)이 그대로고, 한도 처리도 ccam 안에서 끝난다. 답은 화면이 아니라 대화 파일에서 읽어 정확하다.
2. pane을 열고 바로 돌아온다(처음 제안). 스킬이 herdr로 기다리고 결과를 파일로 받아야 해서, 리뷰어 템플릿과 한도 처리가 스킬로 넘어간다. 1이 같은 일을 더 적은 변경으로 한다.

## 5. 설계

### 5.1 사람이 보는 것

```
herdr (one tab)
┌──────────────────────────────┬───────────────────────────────┐
│ claude · main                │ claude · side · agent         │
│ (the session running the     │ Task 3: parser fix            │
│  plan; waits in background)  │ ... working ...               │
│                              │                               │
└──────────────────────────────┴───────────────────────────────┘
```

- 작업자가 권한 질문에서 멈추면 herdr 알림 "ccam: agent on side needs you"(본문에 pane id, 소리 `request`)이 뜨고, 사이드바에 `blocked`로 보인다.
- 부르는 쪽 Claude의 Bash 출력(ccam의 stderr 줄):

```
ccam: agent runs as side in herdr pane w1:p4; session 3f2c…
ccam: the agent in pane w1:p4 is waiting for you
```

### 5.2 명령

```
ccam agent --pane [--model <m>] [--wait] [--cross-org] [--json] [--] <task>
ccam agent --pane --resume <session id> [--json] [--] <follow-up>
```

- 작업 내용은 지금처럼 인자나 표준 입력으로 받는다.
- `--pane`은 `--list`와 함께 쓸 수 없다.
- herdr 밖(`HERDR_ENV`가 1이 아니거나 `HERDR_PANE_ID`·`HERDR_BIN_PATH`가 비어 있음)이면 2로 끝나고 "--pane needs herdr: run ccam agent from a Claude Code session inside a herdr pane"류의 영어 오류를 낸다.
- `--json` 출력에 `pane`(pane id)을 더한다. `{account, session_id, result, is_error, accounts, pane}`.
- 끝나는 코드는 지금과 같다(성공 0, 실패 1, 방 없음 75).
- **Windows:** `--pane`은 백그라운드 `ccam agent`로 돌고 "--pane is not supported on Windows; the agent runs in the background"류의 한 줄을 낸다. Windows에서는 대화형 claude를 끝낼 방법이 강제 종료뿐이고, 이 저장소는 그것을 피해 왔다(auto_switch는 Windows에서 무시, relay는 `/exit`를 기다림). herdr의 Windows 지원도 베타다.

### 5.3 pane 열기와 작업자 띄우기

1. 권한 모드, effort, 세션 id를 지금 `run`과 같게 정한다. claude에 넘길 인자도 같다. 다만 `-p --output-format json`을 빼고, 작업은 `--` 뒤의 첫 프롬프트로 둔다.
   - **질문 막기:** claude 인자에 `--disallowedTools=AskUserQuestion`을 더한다(한 인자 형식. 이 플래그는 여러 값을 받으므로 띄어 쓰면 뒤 인자를 먹는다). 권한을 줄이는 쪽이라 "작업자에게 더 큰 권한을 주는 길을 두지 않는다" 규칙과 맞는다. 작업자가 글로 묻고 턴을 끝내면 그 글이 `result`로 부르는 쪽에 간다.
   - **계정:** 후보는 지금 `candidates`에 부른 계정을 더한 것이다. 같은 Claude 계정의 다른 폴더는 지금처럼 뺀다(부른 계정이 그 사용량을 이미 대표한다). 고르는 기준(전략, 상한, 우선순위, 함께 시작한 작업자 흩기)은 지금과 같다.
   - 부른 계정이 골리면 stderr 줄이 그렇다고 말한다("agent runs as main (this session's account) in herdr pane …").
   - 작업자가 부른 계정으로 돌다 한도에 걸리면 5.5대로 다른 계정으로 옮긴다. 부른 세션도 같은 한도에 걸린 상태이므로, 그 뒤는 부른 세션의 relay·auto_switch 설정을 따른다.
2. 기록(`agentRecord`)을 상태 `starting`으로 쓴다. 더하는 필드: `pane`(pane id), `pid`(내부 입구의 PID), `claude_pid`(작업자 claude의 PID). 둘 다 5.3의 4가 채운다. 작업 내용은 기록 옆 파일(`state/agent/<세션 id>.task`, 0600)에 둔다.
3. **pane 열기.** `herdr pane split`으로 부른 pane 옆을 연다. `--no-focus`, `--cwd`는 작업 폴더.
   - 방향: 부른 세션(`CallerSession`)의 작업자 pane 중 아직 열린 것이 없으면 부른 pane(`HERDR_PANE_ID`)을 `right`로 나눈다. 있으면 가장 최근 것을 `down`으로 나눈다. 그래서 작업자들이 오른쪽 한 열에 쌓이고 부른 pane은 한 번만 좁아진다.
4. **내부 입구.** 새 pane에 `herdr pane run <pane> "ccam agent --in-pane <세션 id>"`를 보낸다. 이 짧은 명령만 셸을 거친다.
   - `--in-pane`은 도움말에 나오지 않는 내부 플래그다. 기록이 `starting`이고, 만든 지 60초 안이고, `CCAM_AGENT`가 없을 때만 돈다. 한 번 돌면 기록을 `running`으로 바꾸고 자기 PID를 적는다. 그래서 같은 기록으로 두 번 돌 수 없다.
   - 기록과 작업 파일을 읽어(작업 파일은 읽은 뒤 지움) 그 계정으로 claude를 **자식 프로세스로** 띄운다(`launcher.Plan.Run`). `CCAM_AGENT=1`, 부모가 정한 인자 그대로. exec하지 않는 까닭은 아래 감시 때문이다. herdr는 pane 전경 프로세스 그룹의 모든 프로세스를 보고 claude를 알아보므로(relay 세션과 같음) 자식이어도 알아본다.
   - **감시:** 내부 입구는 claude가 끝날 때까지 pane에 남아, 자기 PID와 claude의 PID를 기록에 적고 부모(pane을 연 `ccam agent`)를 지켜본다. 부모는 지금처럼 기다리는 동안 그 작업자의 잠금 파일(`agentLockPath`)을 쥐고 있다. 기록이 아직 끝난 상태(`done`, `failed`, `stopped`, `moved`)가 아닌데 잠금이 풀리면 부모가 사라진 것이다(Claude Code가 부른 세션을 SIGKILL로 끝낸 경우 등). 그러면 claude에 TERM을 보내고 기록을 `stopped`로 한다. 그래서 잡을 수 없는 신호로 부모가 죽어도 작업자가 혼자 일을 이어 가지 않는다.
   - 이것은 `CLAUDE.md`의 "claude 실행은 항상 syscall.Exec" 규칙의 새 예외다(8절).
   - 이력 질문(`historyCheck`)은 묻지 않는다. 새 세션 id의 새 대화이거나, ccam이 복사한 대화(`--fork-session`)다.
   - 셸이 `ccam`을 PATH에서 찾아야 한다. 부모가 돈 ccam과 같은 파일인지는 확인하지 않는다(9절).
5. **알아보기 기다리기.** 부모는 기록이 `running`이 되기를(최대 30초), 그다음 herdr가 그 pane에서 claude를 알아보기를(`herdr agent get <pane>`이 성공, 최대 15초) 기다린다.
   - 알아보면 표시 이름을 알린다: `report-metadata <pane> --source ccam-agent --agent claude --display-agent "claude · <계정> · agent" --seq <ns>`.
   - 기록이 `running`이 되지 않으면(셸이 안 뜸, `ccam`이 PATH에 없음): pane을 닫고, 기록을 지우고, 경고 한 줄을 낸 뒤 **지금처럼 백그라운드로** 같은 작업을 돌린다. 작업자 claude가 아직 뜨지 않았으므로 두 번 돌지 않는다.
   - `running`인데 herdr가 알아보지 못하면: 작업자 claude를 멈추고(TERM), pane을 닫고, 기록을 `failed`로 하고 1로 끝난다. 이미 일을 시작했을 수 있으므로 백그라운드로 다시 돌리지 않는다. 스킬은 이를 실패 보고로 다룬다.

### 5.4 턴이 끝나기를 기다리기

- `herdr agent wait <pane>`(제한 시간 없이, 다시 연결은 몇 분 단위로)으로 기다린다.
  - `blocked`: 처음 그 상태를 볼 때마다 herdr 알림과 stderr 줄을 한 번 낸다. 그리고 `--until idle --until done`으로 다시 기다린다.
  - `idle`·`done`: 대화 파일을 읽는다. 시작(또는 후속 프롬프트) 뒤에 답이 있고 그 답 뒤에 프롬프트가 없으면(`Answer`가 있고 `Unanswered`가 아님) 턴이 끝난 것이다. 아니면 다시 기다린다. 이렇게 하면 herdr가 일을 시작하기 전의 `idle`을 끝으로 잘못 보지 않는다.
  - **사용자가 끊은 경우:** 마지막 답 뒤에 Claude Code의 끊김 행(`[Request interrupted by user`로 시작하는 사용자 행. `transcript.personText`는 이를 프롬프트로 치지 않는다)이 있으면 턴이 끝난 것이 아니다. 사용자가 작업자를 바로잡는 중이므로 다음 답(또는 claude 종료)까지 기다린다. `transcript`에 이 판단을 더한다(`Digest`의 새 필드 등, 모양은 빌더).
  - 작업자 claude가 끝났으면(PID가 없음, 사용자가 `/exit`): 그때까지의 마지막 답으로 끝낸다. 상태는 답이 있으면 `done`, 없으면 `stopped`.
- 사용자가 턴 중에 pane에서 작업자를 바로잡아도(끊고 다시 말함) 같은 규칙으로 마지막 답을 돌려준다.
- **턴이 끝나면 작업자를 끝낸다.** 마지막 답을 읽은 뒤 claude에 TERM을 보내고 끝나기를 기다린다(내부 입구가 claude의 끝을 보고 기록을 마치고 나간다). pane에는 작업자가 한 일이 화면에 남고 셸 프롬프트로 돌아온다. 그래서 작업자가 남긴 백그라운드 일(셸, 하위 에이전트, 예약)이 부르는 쪽이 넘어간 뒤 파일을 바꾸지 않는다.
- `result`는 마지막 답(`Digest.Answer`)이다. 답이 없으면 `is_error: true`.
- 부모가 신호(INT, TERM, HUP)를 받으면 작업자 claude에 TERM을 보내고 기록을 `stopped`로 한다. pane은 열어 둔다. 지금 `ccam agent`의 "부른 세션이 다른 계정으로 옮기면 작업자도 멈춘다"와 같다. 부모가 신호를 잡지 못하고 죽으면 5.3의 감시가 같은 일을 한다.
- pane은 닫지 않는다. 후속 지시(5.6)가 같은 pane에서 대화를 다시 열기 위해서다. 닫는 것은 스킬이 한다(5.7).

### 5.5 한도

- 턴이 끝났는데 그 턴에 한도 행이 있으면(`transcript.LastLimit(path, 시작)`), 지금 `run`과 같이 한도를 기록하고 다음 계정을 고른다.
- 다음 계정이 있으면 **같은 pane에서** 잇는다. 작업자 claude를 끝내고(5.4와 같음), 새 세션 id로 `--resume <앞 대화 파일> --fork-session`과 지금의 이어 가기 프롬프트를 담은 새 기록을 `starting`으로 쓴 뒤, 같은 pane에 내부 입구를 다시 보낸다. 앞 기록은 `moved`. 표시 이름은 새 claude를 알아본 뒤 새 계정으로 알린다.
- 방이 없으면 지금처럼 75(`--wait`이면 기다린 뒤 같은 pane에서 잇는다).

### 5.6 후속 지시 (`--pane --resume <id>`)

- 작업자는 답할 때마다 끝나 있으므로(5.4), 후속 지시는 늘 대화를 다시 여는 것이다. 계정과 대화 복사는 지금 `--resume`과 같다. 앞 계정에 여유가 있으면 그 계정, 없으면 새로 고르고(`--pane`이면 부른 계정도 후보), 새 세션 id로 `--resume <앞 대화 파일> --fork-session`에 후속 지시를 첫 프롬프트로 둔다.
- 기록의 `pane`이 아직 있고(herdr가 그 pane을 알고) 앞 작업자의 내부 입구가 끝났으면 **그 pane에** 내부 입구를 다시 보낸다. 아니면(사용자나 스킬이 닫음) 5.3처럼 새 pane을 연다.
- `herdr agent prompt`는 쓰지 않는다. 그래서 살아 있는 작업자의 PID를 확인하거나 `blocked` 작업자에 입력을 넣는 경로가 없다.
- 지금의 `--resume` 규칙(다른 조직의 계정이 돈 대화는 `--cross-org` 없이 잇지 않음)은 그대로다.

### 5.7 스킬

ccam 스킬, "Hand parts of a task to another account":
- herdr 안(`HERDR_ENV=1`)이면 `ccam agent`에 `--pane`을 붙인다. 작업자는 옆 pane의 대화형 Claude Code로 뜨고, 사용자가 보고 답할 수 있다.
- 작업자의 권한 질문에 herdr(`agent send-keys`, `agent prompt`, `pane run`)로 답하지 않는다. 사용자가 그 pane에서 답한다. 오래 걸리면 사용자에게 어느 pane이 기다리는지 말한다.
- 작업자는 일에 관한 질문을 답에 담아 돌려준다. 부르는 쪽 Claude가 답하고 `ccam agent --pane --resume <id>`로 보낸다(지금과 같음).
- 작업자는 답한 뒤 끝나 있다. 사용자가 작업자와 더 이야기하고 싶어 하면, 부르는 쪽 Claude에게 말하면 `--resume`으로 이어 준다고 안내한다.
- 작업자와의 일이 끝나면 JSON의 `pane`을 `herdr pane close <pane>`으로 닫는다. 자기가 연 pane만 닫는다.
- ccam이 `--pane`을 모르면(옛 ccam, "unknown flag") `--pane` 없이 다시 돌린다.
- "Run work on other accounts": herdr 안에서 사용자가 지켜볼 일이면 `ccam agent --pane`을 쓰라는 한 줄.

ccam 스킬, 새 절 "Claude Code in a herdr pane" (herdr 방식으로 띄우면 ccam을 거치지 않는 문제를 막는 규칙):
- herdr 안에서 다른 Claude Code를 pane으로 띄울 때는, 사용자가 herdr를 말했거나 herdr 스킬이 `herdr agent start --kind claude`나 `pane run claude`를 권하더라도, 그 명령 대신 다음을 쓴다.
  - **맡길 일이 있으면**(리뷰어, 조사, 구현 등): `ccam agent --pane "<일>"`. 계정은 ccam이 고른다(지금 계정 포함).
  - **일 없이 빈 Claude Code를 열어 달라면**(사용자가 그 pane에서 직접 쓸 것): herdr 스킬의 방식대로 pane을 나누고(`--no-focus`, `--cwd "$PWD"`), 그 pane에 `herdr pane run <pane> "ccam $(ccam pick)"`을 보낸다. `ccam pick`은 지금 계정도 고르고, 함께 띄운 pane은 다른 계정을 받는다. 이것은 작업자가 아니라 사용자의 세션이므로 `CCAM_AGENT`를 붙이지 않는다.
  - 사용자가 빈 pane의 계정을 지정하면 `ccam pick` 대신 그 계정을 쓴다(`ccam <계정>`). 일을 맡길 때 계정을 지정하면, `ccam agent`는 계정을 스스로 고른다고 사용자에게 말한다.
- Claude가 아닌 에이전트(codex 등)는 이 규칙과 상관없다. herdr 스킬대로 띄운다.
- 스킬 설명(frontmatter `description`)에 "starting another Claude Code in a herdr pane"을 트리거로 더한다. 그래야 "herdr로 리뷰어 띄워줘" 같은 요청에서 herdr 스킬과 함께 ccam 스킬이 불린다. 본문에는 이 규칙이 herdr 스킬의 Claude 띄우기 방식보다 앞선다고 적는다.

`/ccam:agent-driven-development`:
- 설정 단계에서 `HERDR_ENV=1`이면 모든 dispatch(구현자, 리뷰어, 최종 리뷰)에 `--pane`을 붙인다. `--resume`(질문 답, 수정 라운드)에도 붙인다. 그 외 흐름은 그대로다.
- 원장(ledger)에 pane을 함께 적는다(`Task 3: implementer <id> as side in pane w1:p4`).
- 구현자 pane은 그 작업이 끝날 때(수정 루프까지) 닫고, 리뷰어 pane은 리뷰를 읽은 뒤 닫는다.
- 작업자가 권한 질문에서 사용자를 기다리는 동안 계획은 멈춰 있다. 이것은 멈춤 사유(계획을 멈추는 네 가지)가 아니라 기다림이다. 기존의 "기다리는 동안 몇 분마다 한 줄 상태" 규칙대로, 그 줄에 "pane w1:p4 waits for you"를 쓴다.
- 작업자의 권한 질문에 대신 답하지 않는다는 규칙을 dispatch 절에 둔다.
- 구현자·리뷰어·재리뷰 템플릿(`implementer-prompt.md`, `task-reviewer-prompt.md`, `re-review-prompt.md`)에 한 줄을 더한다: "Do not ask the user; put any question in your report." `-p` 작업자에게도 해가 없으므로 pane 여부와 상관없이 넣는다. 지금의 "Rulings, not stalls"와 질문 처리(`--resume`으로 답)는 그대로다.
- ccam 플러그인 버전을 올린다(0.5.0 → 0.6.0).

### 5.8 기록과 목록

- `agentRecord`에 `pane`(string), `pid`·`claude_pid`(int)를 더한다. 상태에 `starting`을 더한다.
- `ccam agent --list`는 pane이 있으면 표시한다(사람이 읽는 출력과 `--json`). ccam-agents 플러그인은 `--list --json`을 읽으므로 필드가 하나 늘 뿐이다.
- `ccam next --continue`는 지금처럼 기록이 있는 대화를 건너뛴다.

## 6. 테스트

- 단위(`internal/cli`):
  - `--pane` 인자 검사(herdr 밖 오류, `--list`와 함께 쓰면 오류).
  - pane 방향 고르기(열린 작업자 pane 없음 → 부른 pane `right`, 있음 → 최근 작업자 pane `down`).
  - 후보: `--pane`이면 부른 계정이 들어가고 같은 Claude 계정의 다른 폴더는 빠짐. `--pane`이 없으면 지금과 같음(부른 계정 빠짐). 부른 계정의 여유가 가장 많으면 부른 계정이 골림.
  - 턴 끝 판단: herdr `idle`인데 `Unanswered` → 계속 기다림, `blocked` → 알림 한 번, PID 없음 → 마지막 답으로 끝.
  - `--in-pane`의 한 번만 도는 규칙(`starting`이 아님, 60초 지남, `CCAM_AGENT` 있음 → 거절).
- e2e(`internal/e2e`):
  - 가짜 herdr(testdata)를 만든다. `pane split`은 pane id를 JSON으로 돌려주고, `pane run`은 그 명령을 새 pane id의 `HERDR_PANE_ID`로 백그라운드에서 실행하며, `agent get/wait`은 가짜 claude가 남긴 상태 파일로 답하고, `pane close`, `notification show`, `report-metadata`는 받은 인자를 파일에 덧붙인다.
  - 가짜 claude(`testdata/fakeclaude`)에 대화형 작업자 흉내를 더한다. 첫 프롬프트를 대화 파일에 쓰고, 답을 쓰고, 상태 파일을 `working` → `idle`로(설정하면 중간에 `blocked`) 바꾼다.
  - 확인할 것:
    - `--pane --json`의 출력(`pane` 포함)과 작업자가 받은 인자와 환경(`CCAM_AGENT=1`, 부른 세션의 모드·effort, 부른 계정이 아님).
    - `blocked` → 알림 인자.
    - 한도 → 같은 pane에서 다음 계정으로(`moved` 기록, 새 표시 이름).
    - 내부 입구가 안 뜸 → pane 닫기와 백그라운드 실행.
    - 턴이 끝나면 작업자 claude가 TERM으로 끝나고 내부 입구도 나감. 작업자 인자에 `--disallowedTools=AskUserQuestion`이 있음.
    - `--resume`이 같은 pane에서 대화를 다시 엶(새 세션 id, 후속 지시가 첫 프롬프트). pane이 닫혔으면 새 pane.
    - 부모에 TERM → 작업자에 TERM, `stopped`. 부모에 SIGKILL → 감시가 작업자에 TERM, `stopped`.
    - 사용자가 끊은 행(`[Request interrupted by user]`)이 마지막 답 뒤에 있으면 끝내지 않고 다음 답을 기다림.
    - herdr 밖 → 오류 2.
    - 작업 내용(작은따옴표, 여러 줄, 긴 글)이 셸을 거치지 않고 그대로 첫 프롬프트가 됨.
- `english_test.go`가 그대로 통과해야 한다.
- 스킬: 두 SKILL.md의 바뀐 절을 사람이 읽어 검토한다. 자동 테스트는 없다.

## 7. 정해지지 않은 사실과 대신 쓸 값

- herdr가 대화형 Claude Code의 `idle`·`blocked`를 화면으로 얼마나 정확히 가르는지: herdr의 Claude 연동 훅 없이도 상태를 내지만, 실제로 돌려 보지 않았다. 턴 끝은 대화 파일로 한 번 더 확인하므로(5.4) `idle`이 일찍 와도 잘못 끝나지 않는다. `blocked`를 놓치면 알림만 빠진다.
- "이 폴더를 믿는가" 질문: herdr에서 `blocked`로 보이는지 확인이 필요하다. 보이면 알림이 간다. 안 보이면 작업자가 첫 턴을 시작하지 않은 채 머문다. 이 경우를 가려낼 규칙(예: 일정 시간 첫 프롬프트가 대화 파일에 없으면 stderr로 알림)은 빌더가 정한다.
- 실제 herdr로 확인하는 일은 `docs/manual-qa.md`에 항목으로 남긴다. herdr에서 `/ccam:agent-driven-development`로 작은 계획 하나를 돌려 pane 열림, 알림, 한도 이동, pane 닫기를 본다.

## 8. 문서

- 사이트: `ccam agent` 기능 페이지에 "In herdr" 절(`--pane`, 사용자가 답하는 질문, pane 닫기)을 더하고, 관련 설계의 herdr 안내 페이지가 있으면 거기서 이 절로 잇는다. 같은 변경에서 다른 언어 페이지도 고친다(translate-* 에이전트).
- README.md·README.ko.md: `ccam agent` 설명에 `--pane` 한 줄.
- `docs/PLAN.md`: 2026-12-14 항목(소유자 선택, 내가 정한 것).
- `CLAUDE.md`의 성능 규칙 중 exec 줄에 예외를 더한다: "`ccam agent --in-pane`(herdr pane 작업자, Linux·macOS)도 claude를 자식으로 띄우고 부른 `ccam agent`가 사라지면 끝낸다."
- `CLAUDE.md`의 ccam agent 규칙 줄을 고친다. 지금 "부른 계정 … 로는 돌지 않고"에 예외를 단다: "`--pane`은 부른 계정도 후보로 둔다(같은 Claude 계정의 다른 폴더는 여전히 뺀다). `--pane` 작업자도 같은 권한 규칙을 따르고, 작업 내용은 셸을 거치지 않으며(`--in-pane`이 기록에서 읽음), ccam은 자기가 연 pane만 다룬다."

## 9. 결정 기록

소유자가 정한 것

- ccam 스킬이 herdr 안에서 작업자를 보이는 대화형 pane으로 띄운다(백그라운드 `-p` 대신).
- pane은 ccam이 직접 연다. pane 작업자도 `ccam agent`의 권한·표시·기록·한도 규칙을 그대로 받는다.
- pane 작업자의 계정 후보에 지금 계정도 넣는다.
- 작업자가 답하면 ccam이 그 Claude Code를 끝내고 pane은 남긴다. 후속 지시는 같은 pane에서 대화를 다시 연다.
- 작업자의 일에 관한 질문은 사용자가 아니라 부르는 쪽 Claude가 답한다. 사용자는 권한 질문에만 답한다.
- herdr 안에서 Claude Code를 pane으로 띄우는 요청은 스킬 규칙으로 ccam을 거치게 한다.

내가 정한 것(소유자가 고칠 수 있음)

- 동작 방식
  - `--pane`은 턴이 끝날 때까지 기다리고 지금과 같은 JSON을 낸다(4절). 처음 제안(바로 돌아옴)에서 바꿨다. 리뷰어 템플릿과 한도 처리를 스킬로 옮기지 않아도 된다.
  - 답은 대화 파일에서 읽고, 턴 끝은 herdr 상태와 대화 파일을 함께 보고 정한다.
  - 작업 내용은 기록 옆 파일로 넘기고, 셸에는 `ccam agent --in-pane <id>`만 넣는다. 이 입구는 한 번만, 60초 안에, 작업자 밖에서만 돈다.
- pane 다루기
  - 작업자 pane은 오른쪽 한 열에 쌓는다(5.3). 작업이 끝나도 ccam은 닫지 않고 스킬이 닫는다.
  - 한도 이동은 같은 pane에서 한다.
  - 부모가 멈추면 작업자도 멈추고 pane은 남긴다.
- 감시와 Windows
  - 내부 입구는 exec하지 않고 claude를 자식으로 띄워 부모를 지켜본다. 부모가 잡을 수 없는 신호로 죽어도 작업자가 남지 않게 하려는 것이다. `CLAUDE.md`의 exec 규칙에 예외를 하나 더한다.
  - 사용자가 작업자를 끊으면(Esc, Ctrl+C) 턴이 끝난 것으로 보지 않고 다음 답을 기다린다.
  - Windows에서 `--pane`은 백그라운드로 돈다.
- 실패
  - 작업자가 뜨기 전에 실패하면 백그라운드로 돌리고, 뜬 뒤에 herdr가 알아보지 못하면 실패로 끝낸다.
  - 셸이 PATH의 `ccam`을 찾는다고 가정한다. 부모와 같은 바이너리인지는 보지 않는다. 부모의 절대 경로를 넣으면 셸마다 따옴표 규칙이 달라진다.
- 표시와 범위
  - 표시 이름은 `claude · <계정> · agent`, source는 `ccam-agent`다. 관련 설계의 `ccam-herdr` 훅은 `CCAM_AGENT`가 있으면 아무것도 알리지 않으므로 겹치지 않는다. 작업자 pane은 herdr 복원 대상이 아니다.
  - ccam 스킬의 `ccam pick` 절은 바꾸지 않고 한 줄만 더한다.
- 지금 계정 포함의 범위
  - `--pane`에만 적용한다. 백그라운드 `ccam agent`는 지금처럼 부른 계정을 뺀다. 같은 계정의 백그라운드 작업자는 Claude Code 자체 하위 에이전트와 다를 것이 없고, `/ccam:agent-driven-development`가 herdr 밖에서 "다른 계정에 사용량을 나눈다"는 목적을 지킨다.
  - 같은 Claude 계정의 다른 폴더는 계속 뺀다. 부른 계정이 그 사용량을 이미 대표한다.
- 일 없이 빈 Claude Code pane을 열 때는 `ccam pick`으로 고른 계정의 사용자 세션으로 연다. 작업자가 아니므로 작업자 규칙(`CCAM_AGENT`, 권한 상한, 기록)은 붙이지 않는다.
  - 켜고 끄는 설정은 두지 않는다.

## 10. 빌더에게 맡기는 것

- `agent.go`와 새 `agentpane.go`의 나눔, 기다리기의 다시 연결 간격, herdr JSON 읽기.
- 내부 입구 플래그의 정확한 이름(도움말에 숨김).
- 가짜 herdr와 가짜 claude 대화형 흉내의 모양.
- "이 폴더를 믿는가"에서 멈춘 작업자를 가려내는 규칙(7절).
- 두 SKILL.md와 사이트 문장.

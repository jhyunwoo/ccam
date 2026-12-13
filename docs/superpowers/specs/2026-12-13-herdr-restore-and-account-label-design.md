# herdr 세션 복원과 사이드바 계정 표시: 설계

작성 2026-12-13, 검토 반영 2026-12-14.

대상:
- `internal/cli/hook.go`(새 `ccam hook herdr`)
- `internal/session`(프로세스 시작 인자 읽기)
- 새 플러그인 `plugins/ccam-herdr/`, `.claude-plugin/marketplace.json`
- 테스트(`internal/cli`, `internal/session`, `internal/e2e`)
- 문서(README.md·README.ko.md, `site/content/<언어>/guides/`, `docs/PLAN.md`, `CLAUDE.md`)

기존 `ccam` 플러그인은 바꾸지 않는다.

## 1. 의도

소유자는 [herdr](https://github.com/ogulcancelik/herdr)(코딩 에이전트용 터미널 멀티플렉서) 안에서 여러 ccam 계정의 Claude Code를 pane마다 나란히 돌린다. 지금은 두 가지가 어긋난다.

1. **복원.** herdr 서버가 재시작되면 herdr는 Claude pane을 `claude --resume <id>`로 다시 연다(herdr의 Claude 연동이 설치돼 있을 때). 이 명령에는 `CLAUDE_CONFIG_DIR`이 없어 `~/.claude`로 열리고, 대화는 ccam 계정 폴더에 있으므로 찾지 못하거나 엉뚱한 계정으로 열린다.
2. **어느 pane이 어느 계정인지.** herdr 사이드바에는 에이전트 이름이 `claude`로만 보여서, pane마다 어느 계정으로 도는지 알 수 없다.

이 설계는 새 플러그인 `ccam-herdr`의 훅이 herdr에 두 가지를 알려서 이를 고친다.

1. 복원 명령: ccam을 거쳐 같은 계정의 같은 대화를, 세션이 시작될 때와 같은 설정으로 다시 여는 명령. relay·auto_switch가 계정을 옮길 때와 같은 규칙을 쓴다.
2. 표시 이름: `claude · <계정>`.

성공 기준

- 새 pane에서 `ccam work`를 실행하면 몇 초 안에 사이드바의 에이전트 이름이 `claude · work`로 보인다. herdr 설정은 바꾸지 않아도 된다. Claude가 이미 한 번 끝난 pane에서 다시 띄우면 첫 턴이 끝난 뒤에 보인다(3절, 5.7).
- 그 세션에서 턴이 한 번 끝난 뒤 herdr 서버를 재시작하면, 그 pane이 `ccam run work --resume <id> …`로 다시 열려 같은 대화가 `work` 계정으로 이어진다. 다음이 그대로 돌아온다.
  - 권한 모드와 effort.
  - 세션을 시작할 때 준 플래그 중 resume이 되살리지 않는 것(`--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir`, 도구·시스템 프롬프트 플래그 등).
- bypass 모드는 그 세션이 bypass로 시작했거나 bypass를 허락받고 시작했을 때만 복원된다(Linux·macOS). 세션 안에서 돈 명령이 훅 입력을 꾸며도 바뀌지 않는다.
- `ccam-herdr` 플러그인을 설치하지 않은 사람은 아무것도 달라지지 않는다. 설치했어도 herdr 밖에서는 출력이 없고 체감할 만한 지연도 없다.
- 그 pane 안에서 띄운 `ccam agent` 작업자나 `-p` 실행은 pane의 표시 이름과 복원 명령을 바꾸지 않는다.

## 2. 목표, 비목표, 피해야 할 결과

목표

- 새 플러그인 `ccam-herdr`가 Claude Code의 `SessionStart`·`Stop` 훅으로 `ccam hook herdr`를 부른다.
- `ccam hook herdr`는 herdr pane 안의, ccam이 띄운, 사람이 쓰는 세션에서만 herdr에 복원 명령과 표시 이름을 알린다.
- 복원 명령은 relay hop과 같은 규칙으로 만든다(`launcher.hopArgs`: 시작 인자 이어 가기, 권한 모드·effort, bypass 제한). 소유자 선택: "그대로 복원", "relay 이동과 같게".

비목표

- 사이드바의 사용량 표시. 소유자가 이번 범위를 계정 표시로 정했다.
- herdr의 에이전트 상태(`working`·`idle`·`blocked`) 판단을 ccam이 가져오는 것. 상태는 herdr의 화면 감지 그대로 둔다(`pane report-agent`는 쓰지 않는다).
- ccam이 띄우지 않은 세션(`CCAM_PROFILE`이 없는 `claude`). 기존 `hook stop-failure`와 같은 기준이다.
- Windows에서 시작 인자 이어 가기. 다른 프로세스의 시작 인자를 읽는 코드가 없다. Windows의 복원 명령은 모드와 effort만 싣고 bypass는 싣지 않는다.
- herdr의 Claude 연동(`herdr integration install claude`)을 고치거나 자동으로 지우는 것. 문서에서 "ccam과 함께라면 필요 없다"고만 알린다.
- 알림이 거절됐을 때 배경에서 다시 시도하는 것. 다음 턴 끝의 `Stop`이 다시 알린다(5.6).
- herdr의 `agent start --kind claude`로 띄운 pane. 그 명령은 셸에 `claude`를 그대로 입력하므로 ccam을 거치지 않는다.
- `ccam doctor`가 herdr의 훅 폴더(`hooks/`)를 아는 것, ccam 릴리스(태그, 버전 표기, changelog).

피해야 할 결과

- pane 안에서 띄운 작업자·`-p` 세션이 pane의 복원 명령이나 표시 이름을 덮어쓰는 것.
- `ccam-herdr`를 설치하지 않은 사람의 Claude Code에 무엇이든 영향을 주는 것.
- 훅이 무엇이든 출력하거나 0이 아닌 코드로 끝나 Claude Code 화면에 훅 오류가 뜨는 것. herdr가 없거나 느리거나 거절해도 그렇다.
- 복원이 세션이 시작될 때보다 큰 권한을 주는 것. 세션이 쓸 수 있는 파일(대화 파일)이나 세션이 꾸밀 수 있는 입력(훅 JSON, 환경 변수)만 보고 bypass를 붙이면 안 된다.
- herdr의 화면 기반 상태 감지를 망가뜨리는 것.

## 3. 제약 (확인한 사실)

herdr는 GitHub main `fc0f99a`(2026-12-05, 문서 0.9.5)의 소스와 문서를 읽어 확인했다. herdr를 실제로 돌려 보지는 않았다.

herdr

- pane 안의 모든 프로세스는 `HERDR_ENV=1`, `HERDR_PANE_ID`, `HERDR_BIN_PATH`, `HERDR_SOCKET_PATH`를 물려받는다. Claude Code의 Bash 도구가 띄운 프로세스(작업자 포함)도 마찬가지다.
- 복원 명령 알림: `herdr pane report-agent-session <pane> --source ID --agent LABEL [--seq N] -- <명령…>`.
  - herdr는 서버 재시작 때 이 명령을 herdr 자신의 `claude --resume`보다 먼저 쓴다(`src/persist/restore.rs`의 `pane_restore_startup`).
  - 명령 규칙: 첫 단어는 PATH에 있는 명령 이름(경로 아님), 작은따옴표·제어 문자 금지, 최대 64개·8 KiB.
  - herdr 0.9.2 이상이 필요하고, 그 전 버전은 무시한다.
- **문서와 코드의 차이.** 문서(socket-api)는 "custom agent는 `pane.report_agent`로 pane을 먼저 잡아야 한다"고 한다. 코드(`src/terminal/state.rs`의 `can_record_reported_resume`)는 세 조건을 모두 만족하면 상태를 보고하지 않는 보고자의 명령도 받는다.
  - 그 pane의 상태를 가진 다른 보고자가 없다.
  - herdr가 화면 감지로 이미 그 pane에서 `claude`를 보고 있다.
  - 기록된 Claude 종료가 없다.

  herdr 자신의 Claude 연동이 바로 이 경로를 쓴다(테스트 `api_resume_argv_is_ignored_when_its_session_report_is_refused`). ccam은 이 경로에 기댄다. herdr가 막으면 복원만 조용히 빠지고 표시 이름은 그대로 동작한다.
- herdr는 새로 뜬 Claude를 시작 뒤 0.5~2초 안에 알아본다(`src/pane.rs`의 `PROCESS_ACQUISITION_*`: 1.5초 동안 0.5초마다, 그 뒤 8초까지 2초마다). 그 전에 온 복원 명령은 `resume_not_accepted`로 거절된다.
- herdr는 Claude 프로세스가 끝났거나 다른 에이전트가 pane을 차지했다고 보면 보고된 복원 명령을 버린다(`state.rs`의 프로세스 종료 처리와 `reconcile_reported_resume`). 이미 알아본 에이전트는 5초마다만 다시 확인한다.
- 표시 이름 알림: `herdr pane report-metadata <pane> --source ID --agent claude --display-agent TEXT [--seq N]`. 상태 판단 권한에는 영향이 없다.
  - `--agent claude` 조건은 표시할 때 검사된다(`src/terminal/metadata.rs`의 `agent_metadata_matches_guards`). 그래서 herdr가 Claude를 알아보기 전에 보낸 이름도 저장됐다가 알아본 뒤 보인다.
  - herdr가 Claude의 종료를 보면 그 이름을 지운다.
  - **예외:** herdr가 그 pane에서 Claude의 종료를 기록한 뒤 새 Claude를 아직 알아보지 못했으면, `--agent claude`가 붙은 표시 이름 알림은 받기만 하고 버린다(`metadata.rs`의 `metadata_report_blocked_by_process_exit`, 테스트 `pane_metadata_ignored_after_process_exit_does_not_poison_sequence`). 이 기록은 herdr가 다음 Claude를 알아볼 때 풀린다(`state.rs` 612행 근처). 그래서 Claude가 끝났던 pane에서 다시 띄우거나 herdr가 알아챈 계정 이동 뒤에는, 세션 시작 때의 알림이 버려지고 첫 턴 끝의 알림부터 보인다.
- herdr 기본 사이드바의 에이전트 줄은 `agent` 토큰(감지되거나 보고된 표시 이름)을 보여 준다. 그래서 `display_agent`는 설정 없이 보인다. 표시 문자열은 80자에서 잘린다.
- source 이름은 ASCII 문자·숫자·`:`·`.`·`_`·`-`, 80자 이하이고, `herdr:`로 시작하면 안 된다. `--seq`는 같은 source에서 늘어나야 하며, 시간(나노초)을 쓰면 된다(herdr 자신의 훅이 그렇게 한다).
- herdr는 복원 명령을 pane의 작업 폴더에서 실행한다. 그 폴더는 `ccam`을 실행한 셸의 폴더, 곧 대화의 프로젝트 폴더다.

Claude Code

- 대화 파일(`projects/<프로젝트>/<세션 id>.jsonl`)은 첫 프롬프트 뒤에야 생긴다. 파일이 없는 세션의 `--resume <id>`는 실패한다.
- 훅 입력에는 `session_id`, `transcript_path`, `cwd`, `permission_mode`(StopFailure 제외), `agent_id`(하위 에이전트의 루프), `effort.level`이 있다(docs/claude-layout.md "The StopFailure hook"). `SessionStart`와 `Stop`의 입력에 `permission_mode`와 `effort`가 있는지는 확인이 필요하다. 그래서 7절에 대신 쓸 값을 정해 둔다.
- 훅의 환경에는 `CLAUDE_PID`(그 Claude Code 프로세스)가 있다(같은 절).
- 무인 세션: `CLAUDE_CODE_SESSION_ATTENDED=0`(`-p`, 백그라운드, 데몬, 팀원) 또는 `sdk-`로 시작하는 `CLAUDE_CODE_ENTRYPOINT`. ccam에는 이미 `unattended()`가 있다(`internal/cli/hook.go`).
- `--resume`은 모델·이름·에이전트를 되살리지만 권한 모드, effort, 그 밖의 시작 플래그(`--add-dir`, `--mcp-config` 등)는 되살리지 않는다(docs/PLAN.md, `launcher.CarryArgs` 항목).
- Claude Code는 bypass로 시작했거나(`--dangerously-skip-permissions`, `--permission-mode bypassPermissions`) bypass를 허락받은(`--allow-dangerously-skip-permissions`) 세션만 bypass 모드에 들어갈 수 있다. 설정 `permissions.defaultMode`로 bypass인 계정은 복원된 세션도 같은 설정으로 bypass가 된다.

ccam

- relay hop의 인자는 `launcher.hopArgs(userArgs, mode, effort)`가 만든다(`internal/launcher/carry.go:198`).
  - `CarryArgs`로 resume이 되살리지 않는 시작 플래그를 고르고, 프롬프트, `--` 뒤, 대화를 고르는 플래그는 뺀다.
  - `WithState`로 권한 모드와 effort를 붙인다.
  - 세션이 bypass로 시작했거나 허락받지 않았으면(`allowsBypass(userArgs)`가 거짓) bypass 모드를 싣지 않는다. 대화 파일은 세션 안의 무엇이든 쓸 수 있기 때문이다.
- ccam이 claude를 띄울 때 사용자 인자 앞에 넣는 것은 공유 MCP 서버의 `--mcp-config <그룹 폴더의 파일>`뿐이다(`mcp.FlagArgs(gdir)`, `Plan.InsertArgs`, `internal/launcher/launch.go:418`).
  - 실제 claude 프로세스의 인자는 `[claude, (ccam의 --mcp-config…), 사용자 인자…]`다.
  - relay hop 뒤의 프로세스는 여기에 `--resume <파일> --fork-session --session-id …`, 모드·effort, 이어 가기 프롬프트가 더해진다. `CarryArgs`가 이것들을 뺀다.
- ccam은 이미 다른 프로세스의 부모와 실행 파일을 커널에서 읽는다. `internal/session`의 `Parent`(darwin `kern.proc.pid`, linux `/proc/<pid>/stat`, windows), `Exe`(darwin `kern.procargs2`, linux `/proc/<pid>/exe`)가 있고, relay가 `RelayChild`에서 이것으로 훅이 말하는 claude를 확인한다. 시작 인자(argv) 읽기는 없다. darwin은 같은 `kern.procargs2`의 뒷부분, linux는 `/proc/<pid>/cmdline`이다.
- 계정 이름은 `[a-z0-9_-]{1,32}`이고 숫자만으로 된 이름은 없다(`config.ValidateName`).
- 이름이 하위 명령과 겹치는 옛 계정(예: `agent`)은 `ccam <이름>`으로 열리지 않고 `ccam run <이름>`으로만 열린다. `ccam --dry-run run work --resume abc --permission-mode auto --effort high`와 `ccam --dry-run run agent --resume abc`가 인자를 그대로 claude에 넘기는 것을 확인했다(scratch `CCAM_HOME`).
- 플러그인은 마켓플레이스(`.claude-plugin/marketplace.json`, 이 저장소의 main)에서 ccam 바이너리와 따로 업데이트된다. 옛 ccam(v0.19.0까지)은 `ccam hook herdr`를 모르므로 `unknown hook` 오류로 1을 돌려준다(`hook.go`의 `RunE`). Windows의 Claude Code는 훅을 Git Bash나 PowerShell로 돌리므로, 훅 명령에 셸 조건문을 쓸 수 없다.
- 실행 경로(`ccam <이름>`)의 10 ms 규칙과 benchstat 규칙은 이 변경과 상관이 없다. 바뀌는 것은 훅뿐이다.
- 프로그램 출력과 도움말은 영어만 쓴다(`english_test.go`).

## 4. 접근 방법

소유자가 세 번 골랐다.

**알리는 방법**
1. **Claude Code 훅 (선택).** 훅 입력에 세션 id, 대화 파일, 권한 모드, effort가 다 있다. 기존 훅과 같은 거름망(계정 확인, 무인 세션 제외, 자기 대화 확인)을 쓴다.
2. ccam 상태 줄에서 알리기. `ccam statusline install`을 한 사람만 받는다. 권한 모드가 입력에 없고, 몇백 ms마다 도는 경로라 같은 값을 다시 보내지 않게 막아야 한다.
3. 버린 방법:
   - ccam이 띄울 때 알리기: 그때는 세션 id도 대화 파일도 없고, herdr가 아직 Claude를 알아보지 못한다. 실행 경로 규칙에도 걸린다.
   - herdr 쪽 플러그인: 다른 프로세스의 환경을 읽어 계정과 세션을 찾아야 해서 깨지기 쉽다.

**훅을 둘 곳**
1. **별도 플러그인 `ccam-herdr` (선택).** herdr를 쓰는 사람만 설치한다. 다른 사람은 턴마다 프로세스가 더 뜨지 않고, 옛 ccam의 훅 오류도 이 플러그인을 설치하고 ccam을 올리지 않은 사람에게만 생긴다. 대가: herdr 사용자는 플러그인 하나를 더 설치한다.
2. 기존 `ccam` 플러그인에 넣고 릴리스와 함께 내기. 모든 사용자의 세션에서 턴마다 ccam이 한 번 더 뜨고, 플러그인이 바이너리보다 먼저 업데이트된 사람은 `ccam update` 전까지 매 턴 훅 오류를 본다.
3. 기존 플러그인에 셸 조건문(`[ "$HERDR_ENV" = 1 ] && …`). Windows에서 Claude Code가 PowerShell로 훅을 돌리면 명령이 깨진다.

**복원의 충실도**
1. **relay 이동과 같게 (선택).** 훅이 실제 Claude 프로세스의 시작 인자를 커널에서 읽어 `hopArgs`로 복원 명령을 만든다. bypass는 그렇게 시작했거나 허락받은 세션만 복원되고, 시작 플래그도 돌아온다. 대가: 시작 인자를 읽는 플랫폼별 코드, ccam이 넣은 `--mcp-config`를 빼는 처리, 테스트가 는다. Windows는 모드·effort만 싣고 bypass는 싣지 않는다.
2. 훅 입력만. 모드와 effort만 복원하고, bypass는 훅 입력이 bypass라고 할 때만 싣는다. 시작 플래그는 빠진다. 세션 안에서 돈 명령이 훅 입력을 꾸며 다음 복원 때 bypass를 얻을 수 있다.

## 5. 설계

### 5.1 사람이 보는 것

```
herdr sidebar (before)            herdr sidebar (after)
● api · main                      ● api · main
  claude                            claude · work
● api · review                    ● api · review
  claude                            claude · side
```

`ccam work --add-dir ../lib --dangerously-skip-permissions`로 시작한 세션은 herdr 서버를 재시작하면 다음 명령으로 다시 열린다.

```
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

설치는 기존 ccam 플러그인과 같은 마켓플레이스에서 한다.

```
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

### 5.2 새 플러그인

```
plugins/ccam-herdr/
  .claude-plugin/plugin.json   name "ccam-herdr", version 0.1.0, description, keywords
  hooks/hooks.json             SessionStart and Stop -> ccam hook herdr
```

`hooks.json`은 다음과 같다.

```json
{
  "description": "ccam-herdr: tell herdr which ccam account a Claude Code pane runs as, and how to reopen it after a herdr restart",
  "hooks": {
    "SessionStart": [{ "hooks": [{ "type": "command", "command": "ccam hook herdr", "timeout": 10 }] }],
    "Stop":         [{ "hooks": [{ "type": "command", "command": "ccam hook herdr", "timeout": 10 }] }]
  }
}
```

- `SessionStart`에는 matcher를 두지 않는다. 모든 source에서 돈다.
- `.claude-plugin/marketplace.json`에 항목을 더한다.
- plugin.json의 description은 이 기능이 담긴 첫 ccam 릴리스 버전 이상이 필요하다고 적는다. 정확한 버전 숫자는 릴리스 때 소유자가 채운다.
- 기존 `ccam` 플러그인(0.5.0)은 그대로 둔다.

### 5.3 `ccam hook herdr`의 흐름

`hookCmd`의 `ValidArgs`에 `herdr`를 더하고, 도움말 `Long`(영어)에 한 단락을 적는다. 순서는 다음과 같다. 어느 단계에서 멈추든 출력 없이 0으로 끝난다.

1. **herdr 안인지 확인.** `HERDR_ENV == "1"`이고 `HERDR_PANE_ID`·`HERDR_BIN_PATH`가 비어 있지 않아야 한다. 이 확인은 표준 입력을 읽거나 config를 열기 전에 한다. 지금의 `RunE`는 표준 입력을 읽고 config를 연 뒤에 하위 명령으로 나뉘므로, `herdr`는 그보다 앞에서 거른다.
2. **사람이 쓰는 세션인지 확인.** `unattended()`가 참이거나 `CCAM_AGENT`가 있으면 멈춘다.
3. 훅 입력(최대 1 MiB)을 읽는다. `agent_id`가 있으면(하위 에이전트) 멈춘다.
4. **계정 확인.** `CCAM_PROFILE`이 등록된 계정이어야 한다(`cfg.Find`). 세션 id는 `sessionID()` 검사를 통과해야 한다. 아니면 멈춘다.
5. **표시 이름을 알린다.** 늘 알린다(5.5).
6. **복원 명령을 알린다.** 대화 파일이 이 계정의 이 세션 것일 때만 알린다(`ownTranscript`가 참). 파일이 아직 없으면(첫 프롬프트 전) 거짓이다. 명령은 5.4대로 만든다.

5와 6은 동시에 실행하고, 둘 다 끝나거나 제한 시간이 지나면 끝낸다.

### 5.4 복원 명령

**(1) 시작 인자 찾기.**
- 훅 환경의 `CLAUDE_PID`가 훅 프로세스의 조상(`session.Parent`를 거슬러 올라감)일 때만 그 프로세스의 argv를 읽는다(새 `session.Args(pid)`: darwin `kern.procargs2`, linux `/proc/<pid>/cmdline`, 그 밖은 없음).
- 조상이 아니거나, 읽지 못하거나, Windows면 시작 인자는 "없음"이다.
- 조상 확인이 필요한 이유: `CLAUDE_PID`는 환경 변수라 꾸밀 수 있다. 세션 안에서 돈 명령도 같은 Claude의 자손이지만, 그 Claude의 argv는 바꿀 수 없다.
- Claude Code가 자기 자신을 다시 띄운 경우(gateway·Bedrock·Vertex 설정, `RelayChild`가 다루는 경우)에 어느 프로세스의 argv를 쓸지는 빌더가 `RelayChild`의 규칙에 맞춰 정한다.

**(2) 사용자 인자.**
- argv[0]을 뺀다.
- 맨 앞이 ccam이 이 계정에 넣는 `--mcp-config`(지금 config로 `mcp.FlagArgs`를 다시 계산한 것)와 같으면 그것도 뺀다.
- 나머지가 `userArgs`다. 시작 인자가 "없음"이면 `userArgs`는 비어 있다.

**(3) 모드와 effort.**
- 모드: 훅 입력의 `permission_mode`. 비어 있으면 `transcript.LastPermissionMode(<대화 파일>)`.
- effort: 훅 입력의 `effort.level`. 비어 있으면 `CLAUDE_EFFORT`.

**(4) 인자 만들기.**
- `args, _ := launcher.hopArgs(userArgs, mode, effort)`. 이 함수를 훅에서 쓸 수 있게 내보내거나 감싼다.
- bypass는 `allowsBypass(userArgs)`일 때만 실린다. 시작 인자가 "없음"이면 bypass는 실리지 않는다. 버려진 플래그의 알림 줄은 출력하지 않는다.

**(5) 명령.**

```
["ccam", "run", <계정 이름>, "--resume", <세션 id>] + args
```

- `ccam <이름>`이 아니라 `ccam run <이름>`을 쓴다. 이름이 하위 명령과 겹치는 옛 계정도 열린다.
- `default` 모드도 명시된다. 그래야 복원된 세션이 계정 설정의 `permissions.defaultMode`로 다른 모드를 얻지 않는다.

**(6) herdr 규칙 검사.**
- 작은따옴표·제어 문자 없음, 64개·8 KiB 이하를 검사한다.
- 어기면 `args`에서 이어 온 시작 플래그를 모두 빼고, 모드·effort만 붙인 명령으로 다시 만든다. bypass 판단은 원래 `userArgs`로 한 것을 그대로 쓴다.
- 그래도 어기면 복원 명령을 알리지 않는다.
- 예: `--append-system-prompt "don't …"`나 `--add-dir`가 아주 많은 세션.

### 5.5 표시 이름

- 형식은 `claude · <계정 이름>`이다. ccam이 터미널 제목에 쓰는 형식(`launcher.setTitle`의 `claude · %s`)과 같다.
- `--agent claude`로 알리므로 Claude가 pane에 있을 때만 보이고, Claude가 끝나면 herdr가 지운다.
- 만료 시간(TTL)은 두지 않는다. 사용자 정의 토큰(`$ccam_account` 등)은 만들지 않는다.

### 5.6 herdr 호출

herdr CLI를 `HERDR_BIN_PATH`로 부른다. 소켓에 직접 쓰지 않는다. herdr 문서가 CLI를 이식성 있는 방법으로 권하고(Unix 소켓과 Windows named pipe의 차이를 감춤), CLI 인자가 공개된 계약이기 때문이다.

```
$HERDR_BIN_PATH pane report-agent-session $HERDR_PANE_ID --source ccam --agent claude --seq <ns> -- <5.4의 명령>
$HERDR_BIN_PATH pane report-metadata $HERDR_PANE_ID --source ccam --agent claude --display-agent "claude · <이름>" --seq <ns>
```

- `--seq`는 `time.Now().UnixNano()`다.
- source는 `ccam`이다.
- 각 호출의 제한 시간은 2초다. 자식의 stdout·stderr는 버리고, 실패(종료 코드 1, `resume_not_accepted`, 옛 herdr의 모르는 인자, 시간 초과)는 모두 무시한다.
- 환경은 그대로 물려준다(`HERDR_SOCKET_PATH` 필요).

알림이 거절되는 경우와 그 뒤:

- 세션이 막 시작돼 herdr가 아직 Claude를 알아보지 못하면 복원 명령은 거절된다. 표시 이름은 저장됐다가 보인다(3절의 예외는 빼고).
- 새 세션은 어차피 대화 파일이 없어 복원 명령을 보내지 않는다.
- `--resume`으로 연 세션은 시작할 때 보내 보지만 거절될 수 있다. 첫 턴이 끝날 때 `Stop`이 다시 알린다.
- herdr는 같은 명령이 다시 오면 아무것도 바꾸지 않는다. 그래서 턴마다 알려도 된다.

### 5.7 흐름별 동작

- **처음 시작:** `SessionStart`(startup)가 표시 이름만 알리고, 첫 턴이 끝난 뒤 `Stop`이 복원 명령을 알린다. 첫 턴 전에 herdr가 재시작되면 이 pane은 복원되지 않는다. 열 대화가 없기 때문이다.
- **Claude가 끝났던 pane에서 다시 시작:** herdr가 앞 Claude의 종료를 기록해 두었으면 `SessionStart`의 표시 이름 알림이 버려진다(3절의 예외). 첫 턴이 끝날 때 `Stop`이 다시 알려 그때부터 보인다. 재시도는 두지 않는다(9절).
- **`--resume`·`--continue`로 시작:** `SessionStart`(resume)가 둘 다 알려 본다. 복원 명령은 거절될 수 있다(5.6). 거절된 채 턴 없이 herdr가 재시작되면 이 pane은 복원되지 않는다.
- **`/clear`:** 새 세션 id는 대화 파일이 아직 없으므로, 다음 턴이 끝날 때까지 herdr에는 앞 대화의 복원 명령이 남는다. 그 사이 재시작되면 `/clear` 전의 대화가 열린다.
- **relay·auto_switch로 다른 계정으로 옮김:** 새 claude는 새 `CCAM_PROFILE`, 새 세션 id(fork), hop의 인자로 뜬다. `SessionStart`가 새 표시 이름을 알리고, 이어 가기 턴이 끝나면 `Stop`이 새 계정의 복원 명령을 알린다.
  - 새 claude의 argv는 앞 세션의 이어 온 플래그를 담고 있고, `CarryArgs`가 hop이 더한 대화 선택 인자와 프롬프트를 뺀다. 그래서 hop을 여러 번 거쳐도 같은 시작 플래그가 이어진다.
  - 같은 source의 더 큰 seq라 앞 명령을 대신한다.
- **`claude -w`(worktree) 세션:** 대화가 worktree 폴더의 프로젝트에 저장되는데 herdr는 pane의 폴더에서 복원 명령을 실행하므로, `--resume <id>`가 대화를 찾지 못할 수 있다. `--worktree`는 `CarryArgs`가 이어 가지 않는다. 막지 않고 문서에 한계로 적는다.
- **pane 안의 작업자:** `ccam agent` 작업자와 Bash 도구의 `claude -p`는 2단계에서 걸러진다. pane 안에서 사람이 띄운 다른 대화형 claude(예: `! ccam side`)는 전경 프로세스가 아니므로 herdr가 그 pane의 에이전트로 보지 않는다. 다만 이 claude도 같은 `HERDR_PANE_ID`로 알린다. 이 드문 경우는 막지 않는다.
- **종료:** herdr가 claude 종료를 보면 복원 명령과 표시 이름을 스스로 지운다. ccam은 `SessionEnd` 훅을 두지 않는다.
- **herdr의 Claude 연동이 함께 설치된 경우:** 둘이 같이 동작한다. ccam의 명령이 herdr의 `claude --resume`보다 먼저다. ccam이 아직 알리지 못한 pane(첫 턴 전 등)은 herdr가 자기 명령으로 열어 엉뚱한 계정으로 열릴 수 있다. 그래서 문서는 herdr의 Claude 연동을 설치하지 말라고 안내한다.
- **옛 ccam:** `ccam-herdr`를 설치했는데 ccam이 이 기능 이전 버전이면, 세션 시작과 턴 끝마다 훅 오류가 뜬다. plugin.json description과 안내 페이지에 필요한 ccam 버전을 적고, `ccam update`로 고친다고 안내한다.

## 6. 테스트

- 단위(`internal/session`): `Args(pid)`가 지금 프로세스(`os.Getpid()`)의 argv를 돌려준다(darwin·linux). 다른 OS에서는 "없음".
- 단위(`internal/cli`), 표로 확인한다.
  - 복원 명령 만들기:
    - 시작 인자 없음(bypass 모드여도 실리지 않음)
    - `--dangerously-skip-permissions`로 시작한 bypass(실림)
    - `--allow-dangerously-skip-permissions`로 시작해 acceptEdits인 세션
    - ccam의 `--mcp-config` 빼기, 사용자의 `--mcp-config` 남기기
    - `--add-dir`, `--settings` 이어 가기
    - hop 뒤 argv(`--resume <파일> --fork-session --session-id … <프롬프트>`)에서 대화 선택 인자와 프롬프트 빠짐
    - 모르는 모드(빠짐), effort 유무, 옛 예약어 이름 `agent`
    - 작은따옴표가 든 `--append-system-prompt`(시작 플래그 없이 다시 만듦)
    - 규칙 위반 effort(알림 없음)
  - 조상 확인: `CLAUDE_PID`가 조상이 아니면 시작 인자 없음.
  - 거르기: herdr 변수 없음, 무인 세션, `CCAM_AGENT`, `agent_id`, 모르는 계정, 대화 파일 없음(표시 이름만).
- e2e(`internal/e2e`):
  - 가짜 herdr 바이너리(testdata)가 받은 인자를 파일에 덧붙이게 한다.
  - `ccam hook herdr`를 가짜 claude 프로세스 아래에서 돌린다. 테스트가 정한 argv로 실행되고, `CLAUDE_PID`를 자기 PID로 두고 훅 명령을 자식으로 띄우는 프로세스다(`testdata/fakeclaude`를 넓히거나 작은 도우미를 둔다).
  - scratch `CCAM_HOME`에 계정과 `projects/` 아래 대화 파일을 두고, `HERDR_*` 변수와 훅 JSON(표준 입력)으로 두 호출의 인자를 정확히 확인한다.
  - herdr 변수가 없으면 호출이 없다. 가짜 herdr가 실패하거나 멈춰도 훅은 출력 없이 0으로, 제한 시간 안에 끝난다.
  - 작업자 환경(`CLAUDE_CODE_ENTRYPOINT=sdk-cli`, `CCAM_AGENT=1`)이면 호출이 없다.
  - 꾸민 훅 JSON이 bypass를 말해도, bypass 없이 시작한 가짜 claude 아래에서는 bypass가 실리지 않는다.
- `english_test.go`가 그대로 통과해야 한다(새 도움말 단락은 영어).
- 플러그인 검사(`internal/e2e/plugin_test.go`가 플러그인 목록이나 hooks.json을 다루면 새 플러그인을 더함)와 `claude plugin validate plugins/ccam-herdr`.
- herdr 안에서의 비용: `ccam hook herdr`(herdr 변수 있음, 가짜 herdr)를 hyperfine으로 한 번 재서 커밋 메시지에 적는다.

## 7. 정해지지 않은 사실과 대신 쓸 값

- `SessionStart`·`Stop` 훅 입력에 `permission_mode`·`effort`가 있는지, 훅 환경에 `CLAUDE_PID`가 있는지: 지금 Claude Code 바이너리(또는 실제 훅 입력)로 확인해 docs/claude-layout.md의 훅 절에 적는다.
  - `permission_mode`·`effort`가 없으면 5.4의 대신 쓸 값을 쓴다.
  - `CLAUDE_PID`가 없으면 훅 프로세스의 조상 중 실행 파일이 claude인 가장 가까운 프로세스를 찾는다. 구체적인 규칙은 빌더가 `RelayChild`와 맞춘다.
- herdr의 문서와 코드가 다른 점(3절): herdr가 막으면 복원은 빠지고 표시 이름은 남는다.
- 실제 herdr로 확인하는 일은 docs/manual-qa.md에 항목으로 남긴다. herdr 설치, `ccam-herdr` 설치, `ccam work --add-dir …`, 사이드바 확인, 한 턴 뒤 `herdr session stop`과 다시 열기, 복원된 명령 확인.

## 8. 문서

- 사이트: 새 안내 페이지 `site/content/en/guides/herdr.md`("Using herdr with ccam")를 만든다(Remote Control 안내 페이지와 같은 모양). 내용:
  - `ccam-herdr` 설치와 필요한 ccam 버전
  - herdr pane에서 `ccam <이름>`으로 띄우기와 `ccam pick`으로 pane마다 계정 나누기
  - 사이드바 표시 이름
  - 복원(무엇이 돌아오는지, bypass 규칙, Windows)과 그 한계(첫 턴 전, `/clear` 직후, Claude가 끝났던 pane의 표시 이름, `-w`)
  - herdr의 Claude 연동이 필요 없음
  - herdr의 `agent start --kind claude`는 ccam을 거치지 않는다는 점

  저장소 관례대로 같은 변경에서 다른 언어 페이지도 만든다(translate-* 에이전트).
- README.md·README.ko.md: 플러그인 목록에 `ccam-herdr` 한 줄.
- docs/PLAN.md: 2026-12-13 항목(소유자 선택, 내가 정한 것, 남긴 것).
- CLAUDE.md 규칙 한 줄: "herdr 연동(ccam-herdr 플러그인)은 `report-agent-session`·`report-metadata`로만 알리고 herdr의 상태 판단 권한(`report-agent`)은 잡지 않는다. 무인 세션과 작업자는 알리지 않고, 복원 명령의 bypass는 조상 claude 프로세스의 시작 인자로만 정한다."

## 9. 결정 기록

소유자가 정한 것

- 범위: 세션 복원과 사이드바 계정 표시. 사용량 표시는 넣지 않는다.
- 복원된 세션의 권한 모드와 effort: 세션이 쓰던 그대로.
- 알리는 방법: Claude Code 훅.
- 훅을 둘 곳: 별도 플러그인 `ccam-herdr`.
- 복원의 충실도: relay 이동과 같게(시작 인자를 읽어 `hopArgs`).

내가 정한 것(소유자가 고칠 수 있음)

- 알리는 시점과 재시도
  - 훅 이벤트는 `SessionStart`(모든 source)와 `Stop`이다. 턴마다 다시 알리는 것이 재시도 장치다. 배경 재시도는 두지 않는다.
  - Claude가 끝났던 pane에서 다시 띄우면 표시 이름이 첫 턴 뒤에 보이는 것도 받아들인다. 고치려면 훅이 배경 프로세스를 남겨 몇 초 동안 다시 알려야 하는데, 이득에 비해 장치가 크다. `--agent` 조건 없이 알리면 버려지지 않지만, 그러면 그 pane에서 나중에 뜬 다른 에이전트(예: codex)에 `claude · work`가 남는다.
- 복원 명령
  - `ccam run <이름> --resume <id>`에 `hopArgs`의 인자를 붙인다.
  - 시작 인자는 `CLAUDE_PID`가 훅의 조상일 때만 읽는다.
  - herdr 규칙에 걸리면 시작 플래그를 빼고 다시 만든다.
- 표시와 호출
  - 표시 이름은 `claude · <이름>`, source는 `ccam`이다. 사용자 정의 토큰은 두지 않는다.
  - herdr와는 소켓이 아니라 CLI(`HERDR_BIN_PATH`)로 말한다. 호출마다 제한 시간 2초, 실패는 무시한다.
  - 켜고 끄는 설정은 두지 않는다. 플러그인을 설치하는 것이 켜는 것이다.
- 감수하는 한계
  - Windows는 빼지 않는다. 다만 시작 인자를 읽지 못해 모드·effort만 싣고 bypass는 싣지 않는다. herdr의 Windows 지원도 베타다.
  - `/clear` 직후, `--resume`으로 연 뒤 첫 턴 전, `claude -w` 세션의 한계는 받아들이고 문서에 적는다.
- 문서와 버전
  - 사이트 안내 페이지를 새로 만들고 모든 언어로 옮긴다.
  - `ccam-herdr`는 0.1.0으로 시작한다.

## 10. 빌더에게 맡기는 것

- `hook.go` 안의 코드 배치, 두 herdr 호출을 동시에 돌리는 방법, 테스트용 가짜 herdr와 가짜 claude 부모 프로세스의 모양.
- `hopArgs`를 훅에서 쓰는 방법(내보내기 또는 감싸기)과 훅 입력 구조체(`hookInput`)에 `permission_mode`를 더하는 방법.
- `session.Args`의 darwin `kern.procargs2` 파싱(argc, 실행 경로, 빈 칸, argv)과 linux `cmdline`의 NUL 처리.
- Claude Code가 자기 자신을 다시 띄운 경우에 argv를 읽을 프로세스(`RelayChild`의 규칙과 맞춤).
- 사이트 페이지의 문장과 절 구성.

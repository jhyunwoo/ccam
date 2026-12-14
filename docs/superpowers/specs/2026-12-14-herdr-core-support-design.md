# herdr-core(Herdr 앱) 지원: 설계

작성 2026-12-14.

대상:
- `internal/cli/herdr.go`(훅 `ccam hook herdr`), `internal/cli/agentpane.go`(pane 작업자), 새 파일(herdr-core 호출과 도우미 터미널 작업자, 이름은 빌더가 정함)
- `internal/session`(프로세스의 제어 터미널 장치 찾기)
- 스킬: `plugins/ccam/skills/ccam/SKILL.md`, `plugins/ccam/skills/agent-driven-development/SKILL.md`, ccam·ccam-herdr 플러그인 버전과 설명, `.claude-plugin/marketplace.json`
- 테스트(`internal/cli`, `internal/e2e`, `testdata/fakeclaude`의 가짜 herdr-core)
- 문서(사이트 `guides/herdr` 다시 쓰기와 번역, `features/agent`, `docs/commands`, README, `docs/PLAN.md`, `docs/manual-qa.md`, `CLAUDE.md`)

관련 설계(이 설계는 둘을 바꾸지 않고 herdr-core 쪽을 더한다):
- `docs/superpowers/specs/2026-12-13-herdr-restore-and-account-label-design.md`(herdr 복원과 사이드바 계정 표시)
- `docs/superpowers/specs/2026-12-14-ccam-agent-herdr-pane-design.md`(herdr pane 작업자)

## 1. 의도

소유자는 Herdr 데스크톱 앱 안에서 Claude Code를 쓴다. Herdr 앱의 터미널을 돌리는 엔진은 herdr-core(명령 `hc`, 실행 파일 `herdr-core`)이고, ccam 0.20.0이 아는 herdr(터미널 멀티플렉서, 명령 `herdr`)와는 다른 프로그램이다. 그래서 Herdr 앱 안에서는 ccam의 herdr 연동이 하나도 동작하지 않는다.
- `ccam agent --pane`은 "`--pane needs herdr`"로 끝난다(종료 코드 2).
- ccam-herdr 훅은 아무것도 하지 않는다. herdr-core가 재시작되거나 컴퓨터가 재부팅되면 Claude 터미널은 빈 셸로 돌아오고, 대화는 사라진다.
- 어느 터미널이 어느 계정인지 알 방법이 없다.

소유자는 herdr에서 되는 세 가지(재시작 뒤 같은 계정으로 복원, 계정 구분, 다른 계정의 작업자를 보이는 곳에서 돌리기)가 Herdr 앱에서도 되기를 원한다. 그리고 herdr·Herdr 앱과 ccam을 함께 쓰는 법을 쉽게 설명하는 문서 페이지를 원한다.

성공 기준
- ccam-herdr 플러그인을 설치한 계정에서 `ccam <계정>`으로 시작한 Claude Code 세션은, 보존(keep)이 켜진 Herdr 앱 터미널에서 herdr-core가 재시작되거나 재부팅된 뒤 같은 계정의 같은 대화로 돌아온다. 시작 플래그, 권한 모드, effort, bypass를 다루는 규칙은 herdr 복원과 같다.
- 그 터미널에는 hc 라벨 `ccam.account=<계정>`이 붙고 `hc get`에서 보인다. 세션이 다른 계정으로 옮겨 가면 라벨도 바뀐다.
- Herdr 앱 터미널 안의 Claude Code에서 `ccam agent --pane "<작업>"`을 부르면, 작업자가 부른 세션의 도우미 터미널로 뜬다. 사이드바에는 부른 세션 아래 줄에 계정 이름(예: `c3`)으로 보이고, 누르면 화면을 엿보며 권한 질문에 답할 수 있다. 부른 쪽이 받는 JSON과 작업자 보호(계정 고르기, 권한 상한, 작업자 표시, 기록, 한도 이동, 부른 쪽이 죽으면 함께 끝남)는 herdr pane 작업자와 같다.
- Herdr 앱 안에서 `/ccam:agent-driven-development`를 실행하면 구현자와 리뷰어가 차례로 이런 도우미 터미널로 뜬다.
- Herdr 앱 안의 Claude에게 다른 Claude Code를 띄우라고 하면 herdr-core 스킬의 `hc run … claude`가 아니라 ccam을 거친다(스킬 규칙).
- 사이트에 herdr와 Herdr 앱을 함께 다루는, 처음 쓰는 사람도 따라 할 수 있는 페이지가 하나 있다.

## 2. 목표, 비목표, 피해야 할 결과

목표: 위 성공 기준.

비목표
- 본 세션의 사이드바 줄에 계정을 보이는 것. Herdr 앱 사이드바는 탭 이름이나 프로그램의 제목만 보여 주고, 프로그램이 이름을 알릴 방법이 없다. 소유자는 작업자 줄에만 계정을 보이고 본 세션은 hc 라벨로만 남기는 쪽을 골랐다. 탭 이름을 바꾸거나 Herdr 앱 mod를 만들지 않는다.
- 다른 기계(`hc --on`)에서 도는 터미널.
- Windows에서의 herdr-core 복원(5.3). 라벨은 Windows에서도 붙는다.
- hc 템플릿(접근 B)과 Herdr 앱의 분할 pane 작업자.

피해야 할 결과
- ccam이 herdr-core에 상태(OSC 7501)를 보내는 것. 상태는 Claude Code가 스스로 알린다. herdr에서 `report-agent`를 잡지 않는 규칙과 같다.
- hc가 작업자 소식을 부른 Claude의 입력창에 타이핑하는 것(hc의 기본 동작). 작업자 터미널은 항상 `--no-notify`로 연다.
- ccam이 자기가 열지 않은 터미널을 건드리거나, 사용자의 herdr-core를 멈추거나 재시작하는 것.
- 탭·공간의 이름을 바꾸는 것.
- 복원 명령이나 작업자에게 지금 규칙보다 큰 권한을 주는 것. bypass는 herdr 복원과 같은 규칙으로만 이어진다.
- `ccam <이름>` 실행 경로가 느려지는 것. 이 설계의 코드는 훅과 `ccam agent`에만 있다.

## 3. 제약 (확인한 사실)

2026-12-14에 이 컴퓨터의 herdr-core 0.1.23(`hc`), Herdr 앱 0.1.21, 공개 소스 `herdrdev/herdr-core`(커밋 2df14d7)와 이슈 #510을 읽고 확인했다.

환경
- herdr-core 터미널 안의 프로그램은 `HC_TERMINAL_ID`(예: `t1w`), `HC_TERMINAL_SOCKET`, `HC_SCOPE`, `OSC7577_TOKEN`을 받는다. 토큰은 터미널마다 다르고, 토큰이 생기기 전에 만든 터미널에는 없다. `HERDR_*` 변수는 없다.
- `TERM_PROGRAM`은 herdr-core의 터미널 신원(기본 `ghostty`, 모바일에서 연 터미널은 `herdr-mobile`)이다.
- 실행 파일은 `~/.local/bin/herdr-core`와 `~/.local/bin/hc`(링크, `HC_INSTALL_DIR`로 바뀜)다. 실행 파일 경로를 알려 주는 환경 변수는 없다.
- herdr 안에서 도는 herdr pane은 `HERDR_*`를 받고, herdr가 Herdr 앱 터미널 안에서 돌면 바깥 터미널의 `HC_*`도 물려받는다.

상태
- Claude Code가 스스로 OSC 7501로 상태를 알린다(`state`=idle·working·done·blocked·error, `app=claude-code`, `msg`, blocked일 때 `kind`=permission·question·auth). 이 세션의 `hc get t1w`에서 `status.app=claude-code`를 확인했다.
- `hc get <t>`(JSON)에는 `state`(live·finished), `status`, `exit_code`, `labels`, `keep`, `parent`, `name`이 있다.
- `hc wait <t>`는 작업이 멈추거나(idle·done), blocked·error가 되거나, 끝날 때 돌아온다. `--timeout`(기본 180초)이 지나면 `reason: timeout`으로 돌아온다.
- 종료 코드: 3 not_found, 9 blocked, 10 status_mismatch, 11 finished.

복원 프로토콜 (OSC 7577; `crates/herdr-core/src/resume/protocol.rs`, `resume.rs`)
- 틀: `ESC ] 7577 ; <본문>:mac=<64자 hex> ESC \`(BEL로 끝나도 됨). 틀 전체 8192바이트 이하.
- 본문: `pid=<소유 프로세스 pid>:time=<유닉스 초>:argv=<b64>,<b64>,…`에 선택으로 `:cwd=<b64>`. b64는 패딩이 있는 표준 base64다.
- mac은 `<본문>:<OSC7577_TOKEN>`의 SHA-256을 소문자 hex로 쓴 값이다. herdr-core가 공개한 시험 값(토큰 `dummy-token-replace-me`, 본문 `pid=74877:time=1795543200:argv=bnZpbQ==,LVM=,L2hvbWUvdXNlci8ubG9jYWwvc3RhdGUvbnZpbS9zZXNzaW9ucy84ZjJjMWQudmlt`, mac `9dbb99bfb856749a87563839d7ce9062818d78cf25909db93f309e0cd3b1909b`)으로 이 공식을 확인했다.
- argv는 1~64개이고 제어 문자가 없어야 한다. argv[0]은 절대 경로이거나 `-`로 시작하지 않고 경로 구분자가 없는 이름이다. cwd는 절대 경로다. time은 herdr-core 시계와 60초 이내여야 한다.
- 소유 pid는 살아 있고, 같은 사용자이고, 그 터미널의 첫 프로세스의 자손이어야 한다. 소유 프로세스가 끝나면 약 2초 뒤 기록이 지워진다(컴퓨터를 끄는 중은 예외). 같은 pid의 더 늦은 보고가 앞선 것을 대신한다.
- 보존(keep)이 켜진 터미널이 사라지면(herdr-core 비정상 종료, 재부팅, 로그아웃, `hc server stop` 뒤 `start`) herdr-core가 그 argv를 로그인 대화형 셸로 실행한다(macOS는 `zsh -lic`). 기록이 없으면 그 폴더의 셸을 연다.
- Claude Code 훅에는 제어 터미널이 없어서 `/dev/tty`에 쓰면 실패한다(ENXIO). claude 프로세스의 터미널 장치(예: `ps -o tty= -p <pid>`가 알려 주는 `/dev/ttys012`)에 써야 한다(이슈 #510에서 확인됨).
- 이슈 #510의 사용자 훅은 시작할 때 이 보고를 보내 실제 복원을 확인했다. Claude Code 자체와 herdr의 Claude 연동은 아직 이 보고를 보내지 않는다.
- 보존: 데스크톱 앱에서 연 pane(t1c, t4c)은 켜져 있다. `herdr-mobile`로 열린 터미널(t1w, t2, t4)은 꺼져 있다. `hc keep <t>`로 켠다.

사이드바 (`~/.config/herdr-app/mods/sheet-side/agents.js`)
- 에이전트 줄은 탭 이름이나 프로그램의 실시간 제목을 보여 준다. 라벨은 보여 주지 않는다(`herdr.pinned`만 예외).
- 도우미 줄(에이전트가 `hc run`으로 연 자식)은 `name || template || program.name || address`를 보여 준다. 누르면 화면을 엿볼 수 있다(`terminal.peek`).

`hc run`
- 인자를 셸 없이 그대로 실행한다. 쓰는 옵션: `--bg`, `--name`(살아 있는 터미널 사이에서 유일, a-z 0-9 - _ 1~32자), `--cwd`, `--label k=v`, `--no-notify`, `--rm`, `--keep`, `--no-parent`, `--outlive-parent`.
- 부모는 부른 터미널이다. 자식은 부모의 프로그램이 끝나면 함께 끝난다.
- 명령줄에서는 환경 변수를 정할 수 없다. 새 터미널은 부른 쪽이 아니라 herdr-core의 환경을 받는다. API(`terminal.run`)에는 `env`가 있다.
- 기본으로 hc는 자식 소식("blocked", "exited" 등)을 부모 터미널의 입력에 타이핑한다. `--no-notify`가 이것을 끈다.

ccam
- 계정 이름 규칙(a-z 0-9 - _ 1~32자)은 hc 터미널 이름 규칙과 같다.
- pane 작업자 코드는 herdr 호출(`herdrWorker`)과 공통 규칙(`waitTurn`, `paneWatch` 인터페이스, 계정 고르기, 기록, 한도 이동)으로 나뉘어 있다.
- Herdr 앱의 + 메뉴가 여는 Claude 탭은 그냥 `claude`라서 ccam을 거치지 않는다. 계정으로 쓰려면 탭에서 `ccam <계정>`으로 시작해야 한다.

## 4. 접근 방법

소유자가 A를 골랐다.

- **A. herdr 옆에 herdr-core를 두 번째 연결 대상으로 추가 (선택).** 같은 플러그인의 같은 훅과 같은 `--pane`이, 어느 쪽 안에 있는지 보고 알맞게 동작한다. 계정 고르기, 권한, 기록, 한도 이동은 지금 코드를 그대로 쓴다. 대가는 작업자 코드에 두 번째 구현이 생기는 것과, herdr-core 복원이 Linux·macOS만 되는 것이다.
- **B. hc 템플릿으로 계정마다 실행 명령 제공 (뺌).** 코드는 거의 없다. 하지만 `ccam agent`의 보호가 모두 빠져서, 앞서 정한 "작업자도 같은 보호를 받는다"와 어긋난다.
- 작업자를 Herdr 앱 분할 pane으로 열기(뺌): 작업자를 사이드바 도우미 줄로 보이자는 선택과 맞지 않고, 앱 창이 떠 있어야 한다.
- herdr-core용 플러그인을 따로 두기(뺌): 같은 훅이라 설치만 번거롭다.

## 5. 설계

### 5.1 사람이 보는 것

본 세션
- 사이드바는 지금과 같다(Claude 세션 제목). `hc get $HC_TERMINAL_ID`나 `hc ls --json`의 라벨에 `ccam.account=c2`가 보인다.
- 보존이 켜진 터미널은 재부팅이나 herdr-core 재시작 뒤 `ccam run c2 --resume <id> …`로 같은 대화가 다시 열린다.

작업자 (`ccam agent --pane`)
- 부른 세션 아래 도우미 줄에 `c3`(같은 이름의 살아 있는 터미널이 있으면 `c3-2`)가 생긴다. 누르면 화면을 엿보고 권한 질문에 답할 수 있다. 작업자가 권한 질문에서 멈추면 Herdr 앱이 그 탭과 공간을 "사람이 필요함"으로 표시한다(Claude의 상태 보고).
- 작업자가 답하면 ccam이 그 Claude Code를 끝내고 도우미 터미널을 지운다. 답은 부른 세션이 받는다.
- 부른 쪽의 출력(stderr)은 herdr의 줄과 같은 꼴이고 장소만 다르다: `ccam: agent runs as c3 in Herdr terminal t5k; session <id>`, `ccam: the agent in Herdr terminal t5k is waiting for you`.

### 5.2 어느 쪽 안인지 정하기

- herdr: 지금처럼 `HERDR_ENV=1`과 `HERDR_PANE_ID`. 이것이 있으면 언제나 herdr를 쓴다(안쪽이 herdr이고, 바깥 터미널의 `HC_*`는 물려받은 것일 뿐이다).
- herdr-core: 그렇지 않고 `HC_TERMINAL_ID`가 있고 실행 파일을 찾으면. 찾는 순서는 PATH의 `herdr-core`, 그다음 `hc`다(`hc`는 흔한 이름이라 뒤에 둔다).
- 둘 다 아니면 지금과 같다.

### 5.3 훅 (`ccam hook herdr`) — herdr-core 안에서

거르는 조건은 herdr 때와 같다(작업자, 무인 세션, 하위 에이전트, 세션 id, 계정을 찾을 수 없음).

라벨
- 훅이 돌 때마다(SessionStart, Stop) `hc label <HC_TERMINAL_ID> ccam.account=<계정>`을 부른다. 제한 시간 2초(`herdrTimeout`), 실패는 무시한다.

복원 보고 — Linux·macOS에서, `OSC7577_TOKEN`이 있고, herdr 때와 같은 조건(`ownTranscript`)일 때
- argv: herdr 복원과 같은 규칙으로 만든 `ccam run <계정> --resume <id> …`. 시작 플래그(`CLAUDE_PID`가 이 훅의 조상일 때 그 프로세스의 시작 인자), 권한 모드, effort, bypass 규칙이 모두 같다.
- 3장의 OSC 7577 한도(64개, 8192바이트, 제어 문자 없음)를 지킨다. 다 들어가지 않으면 herdr 때처럼 시작 플래그 없이 다시 만들고, 그래도 안 되면 보내지 않는다.
- pid: `CLAUDE_PID`가 이 훅의 조상일 때 그 값. 조상이 아니면 소유자를 정할 수 없으므로 보내지 않는다.
- cwd: 세션의 시작 폴더인 `CLAUDE_PROJECT_DIR`이 절대 경로이면 넣고, 아니면 뺀다(그러면 herdr-core가 소유 프로세스의 폴더를 쓴다). 훅 입력의 `cwd`는 쓰지 않는다. Bash 도구의 `cd`를 따라가므로, 하위 폴더에서 `--resume <id>`가 대화를 찾지 못한다(`continueArgs`와 같은 전제). 내 판단.
- time은 지금 시각, mac은 3장의 공식이다.
- 쓸 곳: claude 프로세스의 제어 터미널 장치. 없거나 쓸 수 없으면 조용히 건너뛴다.
- 지우는 보고(`clear=1`)는 보내지 않는다. 컴퓨터를 끄는 중에 기록을 지울 수 있고, 소유 프로세스가 끝나면 herdr-core가 스스로 지운다.
- 언제: herdr와 같다. 대화 파일이 생긴 뒤의 첫 턴 끝부터 매 턴 끝마다, 그리고 이어 연 세션의 시작 때. 첫 턴이 끝나기 전에 재시작되면 복원되지 않는다(herdr와 같은 한계).
- Windows에서는 보내지 않는다. 다른 프로세스의 콘솔에 쓸 수 없고, herdr-core의 Windows 복원은 PowerShell을 요구한다.

### 5.4 작업자 (`ccam agent --pane`) — herdr-core 안에서

명령, 옵션, 계정 고르기(부른 계정 포함), 권한 상한, `CCAM_AGENT=1`, 기록, 한도 이동, JSON 출력은 herdr pane 작업자와 같다. JSON의 `pane`에는 hc 주소(예: `t5k`)가 들어간다.

열기
- 지금처럼 기록 옆에 실행 파일(`<id>.launch.json`)을 쓴 뒤, 다음을 부른다:
  `hc run --bg --no-notify --name <이름> --cwd <폴더> --label ccam.account=<계정> -- <환경 지정> <ccam 절대 경로> agent --in-pane <id>`
- 이름은 계정 이름이다. 같은 이름의 살아 있는 터미널이 있으면 `-2`, `-3`…을 붙이고, 32자를 넘으면 계정 부분을 줄인다.
- 환경: `hc run`은 부른 쪽이 아니라 herdr-core의 환경(비대화형 로그인 셸의 export)을 준다. 작업자는 백그라운드 `ccam agent`처럼 부른 쪽의 환경으로 돌아야 한다. 그렇지 않으면 `.zshrc`에만 있는 PATH(그러면 `claude`를 못 찾아 실패), `ANTHROPIC_BASE_URL`, 프록시, `NODE_EXTRA_CA_CERTS` 같은 값이 사라진다. 그래서 두 단계로 넘긴다(내 판단).
  - 경로 변수(`CCAM_HOME`, `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME`, `XDG_CACHE_HOME`)는 작업자 ccam이 설정과 실행 파일을 찾는 데 필요하므로 argv 앞의 `env`로 넘긴다. 부른 쪽에 설정된 것은 `K=V`로, 설정되지 않은 것은 `-u K`로 넘겨 herdr-core의 값이 끼어들지 않게 한다. 비밀이 아니고, 셸을 거치지 않는다.
  - 나머지 환경은 실행 파일(`<id>.launch.json`, 0600, 한 번 읽고 지움)에 담는다. argv나 herdr-core의 상태 파일에 남지 않게 하려는 것이다(API 키가 들어 있을 수 있음). hc API의 `env`도 herdr-core 상태에 저장되므로 쓰지 않는다.
  - pane 안의 ccam은 claude를 그 환경으로 띄운다. 단, 부른 쪽의 터미널·세션 신원 변수는 버리고 작업자 터미널 자신의 것을 쓴다. 버리는 것: `HC_*`, `OSC7577_TOKEN`, `TERM`, `TERM_PROGRAM`, `TERM_PROGRAM_VERSION`, `COLORTERM`, `CLAUDECODE`, `CLAUDE_CODE_SESSION_ID`, `CLAUDE_CODE_ENTRYPOINT`, `CLAUDE_PID`, `CCAM_PROFILE`, `CCAM_RELAY`, `CCAM_AGENT`(작업자 표시는 ccam이 다시 붙임). 목록의 최종 모양은 빌더가 정하되, 이 원칙(부른 쪽 환경, 신원은 작업자 것)은 지킨다.
  - herdr pane 작업자의 환경(pane 셸의 것)은 이 설계에서 바꾸지 않는다.
- ccam 경로: 지금 도는 ccam 실행 파일의 절대 경로.
- 부모는 부른 터미널이다(기본값). 보존은 켜지 않는다.
- `hc run`이 실패하면(실행 파일이 없음, 소켓 오류) herdr 때처럼 백그라운드 작업자로 돌린다(`paneNotStarted`).

기다리기
- `waitTurn`의 규칙(대화 파일이 마지막 말을 함, 끼어들기, 한도, blocked 알림)은 그대로다.
- `paneWatch`의 herdr-core 구현은 상태를 `hc get <t>`의 `status`(Claude 자신의 보고)에서, 기다리기를 `hc wait <t> --timeout <n>`으로, 살아 있음을 `state`가 `live`인지로 본다.
- blocked일 때 ccam은 "waiting for you" 줄만 출력한다. 따로 알림을 띄우지 않는다(Herdr 앱이 표시한다).

끝내기
- pane 안의 ccam(`--in-pane`)이 답을 받은 뒤 Claude Code를 끝내는 것은 지금과 같다. argv가 ccam이므로 ccam이 끝나면 터미널도 끝난다.
- 부른 쪽은 결과를 얻은 뒤 끝난 도우미 터미널을 `hc rm`으로 지운다(hc 스킬의 "결과를 받으면 지운다"와 같음). 실패로 끝났으면 사람이 `hc read`로 볼 수 있게 남긴다.
- 부른 쪽이 죽으면 pane 안의 ccam이 그것을 보고 작업자를 끝낸다(지금과 같음). 부른 터미널이 끝나면 hc가 자식을 끝내는 것도 함께 막아 준다.

후속 지시와 한도 이동
- `--pane --resume <id>`와 한도 이동은 언제나 새 도우미 터미널을 연다. 이름은 그 계정이다. 끝난 터미널을 다시 쓰는 herdr의 pane 재사용 규칙은 herdr-core에는 두지 않는다.

Windows: `--pane`은 herdr 때처럼 백그라운드로 돌고 한 줄로 알린다.

`--dry-run`: `ccam: the agent would run as <계정> in a Herdr terminal; …`.

### 5.5 스킬과 플러그인

ccam 스킬
- herdr 절을 "herdr나 Herdr 앱(herdr-core, `HC_TERMINAL_ID`가 있음)"으로 넓힌다.
- Herdr 앱 안에서 다른 Claude Code를 띄울 때는 `ccam agent --pane`을 쓴다. `hc run … claude`, Claude를 띄우는 hc 템플릿, `herdr-app do … --argv '["claude"]'`는 쓰지 않는다(herdr-core 스킬이 권해도).
- ccam의 작업자에게 `hc send`나 `hc wait`를 쓰지 않는다. `ccam agent --pane`이 답을 돌려주고, 후속은 `--pane --resume`이다.
- 사람이 직접 쓸 빈 Claude는 `herdr-app do tab.new --name <계정> --folder "$PWD" --argv '["ccam","<계정>"]'`로 연다. 계정은 사람이 말한 것이거나 `ccam pick`의 결과다.
- 설명(트리거)에 "Herdr app", "hc"를 더한다.

agent-driven-development: herdr를 말하는 곳이 Herdr 앱도 포함하게 한다.

플러그인
- ccam 0.6.0 → 0.7.0(스킬 변경).
- ccam-herdr 0.1.0 → 0.2.0. 설명은 "herdr와 Herdr 앱"이고, 필요한 ccam 버전은 릴리스 때 정한다(지금 문서에는 "newer than 0.20.0").
- `.claude-plugin/marketplace.json`의 설명도 같이 바꾼다.

### 5.6 CLAUDE.md 규칙

herdr 연동 규칙에 다음을 더한다.

> herdr-core(Herdr 앱)에는 서명한 복원 보고(OSC 7577)와 `hc label`의 `ccam.account`로만 알리고 상태(OSC 7501)는 보내지 않는다. `--pane` 작업자는 `hc run --bg --no-notify`로 연 도우미 터미널이며, ccam은 자기가 연 터미널만 다루고 사용자의 herdr-core를 멈추거나 재시작하지 않는다.

`--in-pane` 예외(exec이 아닌 자식 실행)는 herdr-core에도 그대로 적용된다고 적는다.

## 6. 테스트

단위
- 복원 보고 만들기: 3장의 herdr-core 공개 시험 값과 바이트 단위로 같다. argv 64개·8192바이트 한도, 시작 플래그를 뺀 대체, 상대 cwd는 빠짐.
- 어느 쪽 안인지 정하기: herdr가 이김. herdr-core는 `HC_TERMINAL_ID`와 실행 파일이 필요함. `herdr-core`가 `hc`보다 먼저.
- 작업자 이름: 이름이 겹칠 때 `-2`, `-3`; 32자 자르기.
- 복원 보고의 cwd: `CLAUDE_PROJECT_DIR`을 쓰고, 훅 입력의 `cwd`가 하위 폴더여도 따르지 않는다.
- 작업자 환경: 부른 쪽 환경이 실행 파일로 넘어가고, 신원 변수는 버려지고, 설정되지 않은 경로 변수는 `-u`로 넘어간다.
- 터미널 장치 찾기: 가능한 환경에서 확인하고, 터미널이 없으면 "없음".

가짜 herdr-core
- `testdata/fakeclaude`를 `herdr-core`(또는 `hc`)라는 이름으로 복사하면 가짜 herdr-core로 동작한다(가짜 herdr와 같은 방식).
- 부른 인자를 기록한다.
- `run --bg`는 argv를 분리된 자식으로 실행하고 주소를 JSON으로 출력한다.
- `get`은 가짜 Claude가 쓴 상태 파일로 `status`와 `state`를 답한다.
- `wait`, `label`, `rm`, `kill`을 흉내 낸다.

e2e
- herdr-core 환경의 훅이 `label`을 부른다. 터미널 장치가 없으면 복원 보고 없이 정상 종료한다.
- herdr-core 환경의 `ccam agent --pane --json`:
  - `pane`에 주소가 담긴다.
  - `run` 인자에 `--no-notify`, 이름, 라벨, 경로 변수의 `env`가 있고, 셸을 거치지 않으며, 그 밖의 환경 값(시험용 비밀 값)은 argv에 없다.
  - 작업자 claude가 부른 쪽의 환경 값(예: 시험용 `ANTHROPIC_BASE_URL`)을 받고, 부른 쪽의 `HC_TERMINAL_ID`는 받지 않는다.
  - 작업자 안에 `CCAM_AGENT=1`이 있다.
  - blocked 줄이 나온다.
  - 끝난 뒤 `rm`을 부른다.
  - 한도 이동은 새 계정 이름의 두 번째 터미널을 연다.
  - 부른 쪽을 죽이면 작업자가 끝난다.
- herdr와 herdr-core 환경이 함께 있으면 herdr를 쓴다.
- `TestSourceHasNoHangul`, `TestOutputHasNoHangul`, `TestPackageInitIsCheap`을 통과한다.

수동 확인 (`docs/manual-qa.md`)
- 사용자의 herdr-core가 아니라 따로 띄운 것(`HC_SESSION`과 임시 XDG 경로)으로 한다.
- 실제 Claude Code로 복원(`hc server stop`/`start`).
- 라벨.
- 실제 Herdr 앱에서의 작업자: 도우미 줄, 엿보기, 권한 질문, 끝난 뒤 지워짐.

## 7. 정해지지 않은 사실과 대신 쓸 값

- 아무도 보지 않는 도우미에서 Claude가 턴 끝을 `done`으로 알리는지 `idle`로 알리는지: 어느 쪽이든 턴 끝은 대화 파일이 정한다(지금 규칙).
- 끝난 도우미 줄이 사이드바에서 바로 사라지는지: 부른 쪽이 `hc rm`으로 지우므로 결과는 같다.
- Claude Code나 herdr의 Claude 연동이 나중에 자기 OSC 7577 보고(`claude --resume`)를 보내게 되는 경우: 같은 pid의 더 늦은 보고가 이긴다. ccam은 매 턴 끝에 보내므로 대개 ccam의 것이 남는다. 문서에 적는다.
- 처음 대화형으로 이 폴더를 여는 계정의 폴더 신뢰 질문: herdr에서처럼 blocked로 보일 것으로 본다. 수동 확인 항목에 넣는다.

## 8. 문서

사이트 페이지 하나: `site/content/en/guides/herdr.md`를 다시 쓴다.
- 주소는 그대로 둔다. 제목은 "Using herdr and the Herdr app with ccam"이다.
- `site/lib/nav.ts`에서 가이드 묶음의 첫 자리로 옮긴다.
- 처음 쓰는 사람이 따라 하도록 하려는 일 순서로 쓴다: 무엇이 되는지 → 설치(플러그인, 각 pane·탭에서 `ccam <계정>`으로 시작) → 어느 계정인지 보기 → 재시작 뒤 복원 → 다른 계정에 일 맡기기(`--pane`, 스킬) → 한계 → 문제 해결 → 관련 문서.
- herdr와 Herdr 앱이 다른 곳만 그 자리에서 나눠 적는다.
- 문장은 짧게 쓰고, 사람이 보게 되는 것을 예로 든다.
- 29개 언어 번역을 다시 한다(번역 에이전트).

그 밖의 문서
- `features/agent.md`의 `--pane` 절: "herdr pane 또는 Herdr 앱 도우미 터미널". 바뀐 문장만 번역한다.
- `docs/commands.md`의 `ccam agent` 줄, README 두 개의 herdr 언급, 플러그인 설명.
- `docs/PLAN.md` 결정 기록, `docs/manual-qa.md` 항목, `CLAUDE.md` 규칙(5.6).

## 9. 결정 기록

소유자
- herdr-core를 지원한다. 접근 A.
- 계정은 작업자 도우미 줄과 hc 라벨로만 보인다(선택지 1). 본 세션의 사이드바 줄은 바꾸지 않는다.
- 문서는 herdr 페이지를 따로 둔다. 기존 가이드를 다시 써서 그 페이지로 삼는 것은 내 판단이다.

내 판단(빌더가 따르되 틀렸다면 바꿀 수 있음)
- 두 환경이 다 있으면 herdr. 실행 파일은 `herdr-core` 다음 `hc`.
- 라벨은 훅이 돌 때마다 붙인다. 복원 보고는 herdr와 같은 때에 보낸다.
- 소유 pid를 정할 수 없으면 보고하지 않는다. 지우는 보고는 보내지 않는다.
- 작업자 터미널은 결과를 받은 뒤 지우고, 실패하면 남긴다.
- 후속 지시와 한도 이동은 언제나 새 터미널을 연다.
- 복원 보고의 cwd는 `CLAUDE_PROJECT_DIR`(빌더 확인에서 나옴).
- 작업자는 부른 쪽의 환경으로 돈다. 경로 변수는 `env`로, 나머지는 실행 파일로 넘기고, 신원 변수는 작업자 터미널의 것을 쓴다(빌더 확인에서 나옴).
- Windows는 복원 없이 라벨만, `--pane`은 백그라운드.
- 플러그인 버전: ccam 0.7.0, ccam-herdr 0.2.0.
- 사이트 페이지의 주소를 유지하고 가이드 첫 자리로 옮긴다.

## 10. 빌더에게 맡기는 것

- 두 연결 대상을 나누는 Go 구조(인터페이스의 모양, 파일 이름).
- 터미널 장치를 찾는 방법(`ps -o tty=`, macOS sysctl, Linux `/proc`).
- hc JSON의 파싱 세부, 기다리기 간격과 제한 시간.
- 가짜 herdr-core의 세부.
- 사이트 페이지의 문장과 예시.

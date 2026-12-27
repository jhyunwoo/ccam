# 수동 점검표

실제 계정 2개로 Phase마다 확인합니다. 자동 테스트가 대신할 수 없는 부분(브라우저 로그인, 실제 Claude Code 화면)만 남겼습니다. 확인 날짜와 Claude Code 버전을 함께 적습니다.

## 설치와 추가

- [ ] 새 사용자(빈 HOME)에서 `install.sh` 한 줄로 설치, `ccam version` 출력
- [ ] `ccam add` 마법사: 이름 → 공유 항목 → `Create a shortcut command for <name>? [y/N]` → (y) `Shortcut name [cc<name>]:` (예: `ccwork`) → 브라우저 로그인 → `✓ <name> (<email>) added`와 `  shortcut: <cmd>` (N이면 `  no shortcut …`)
- [ ] 마법사에서 PATH의 다른 프로그램 이름(예: `ls`)이나 `list`를 단축 명령으로 주면 이유와 함께 다시 물음
- [ ] `ccam shortcut <name> <cmd>`로 만들기·이름 바꾸기, `--remove`로 지우기 → `~/.local/bin`의 링크가 따라 바뀌고 새 이름으로 실행됨
- [ ] 두 번째 계정도 같은 방식으로 추가, `ccam list`에 서로 다른 이메일
- [ ] `ccam import`로 기존 `~/.claude` 등록 후 `ccam main`과 그냥 `claude`가 같은 계정

## 업데이트

- [ ] 이전 릴리스를 `install.sh`로 설치(`CCAM_VERSION=v<이전>`)한 뒤 `ccam update --check` → ``ccam <새 버전> is available (you have <이전>). Run `ccam update`.``
- [ ] `ccam --dry-run update`가 받을 주소와 바꿀 경로만 보여주고 `ccam version`은 그대로
- [ ] `ccam update` → `✓ Updated ccam <이전> → <새 버전> (~/.local/bin/ccam)`, `ccam version`과 단축 명령 모두 새 버전, 다시 실행하면 `is up to date.`
- [ ] `.deb`로 설치한 `/usr/bin/ccam`에서 `ccam update` → 바꾸지 않고 `sudo apt install ./ccam_<버전>_linux_<아키텍처>.deb` 안내
- [ ] 네트워크를 끊고 `ccam update` → `could not reach github.com …` 오류, 바이너리 그대로

## 전환

- [ ] 단축 명령을 만든 두 계정이 각자의 단축 명령으로 서로 다른 이메일로 열림 (`/status`)
- [ ] `ccam work --resume`, `ccam 2 -p "hi"` 인자 전달
- [ ] `ccam` 선택 화면: 화살표·Enter, 숫자 키, 80열 터미널에서 줄바꿈 없음
- [ ] 터미널 제목이 `claude · <이름>`

## relay(`relay = true`)

- [ ] Linux·macOS: `ccam p1 --permission-mode plan --add-dir /tmp`로 연 세션에서 Shift+Tab으로 acceptEdits로 바꾸고 `/ccam:switch p2` → Claude Code가 끝나고 `ccam: carrying the conversation on (ccam next --continue)` 뒤 p2로 같은 대화가 열림. 권한 모드는 acceptEdits, `/tmp`가 추가 폴더로 보이고, 끝나는 동안 친 글자는 입력란에 없음(`ccam: what you typed during the switch was discarded.`)
- [ ] 한 계정으로 두 터미널(서로 다른 폴더)에서 대화를 열고 둘 다 `/ccam:switch` → 각 터미널이 자기 대화를 자기 폴더에서 이어 감
- [ ] 대화 내역을 공유하는 다른 계정이 같은 폴더에서 열려 있어도 hop은 `Run anyway?`를 묻지 않음
- [ ] `/ccam:switch` 직후 Claude Code가 끝나는 동안 Ctrl+C → `ccam: switch cancelled. …`로 끝나고 `ccam next --continue`가 그 대화를 이어 감. 그 사이 창을 닫으면 남는 ccam·claude 프로세스 없음(`ps`)
- [ ] 업데이트 전에 시작한 relay 세션(옛 ccam)에서 `/ccam:switch` → 세션이 닫히지 않고 /exit 안내
- [ ] Windows 11 호스트: `/ccam:switch p2` → `type /exit; ccam then carries this conversation on as p2.` → `/exit` → p2로 이어 감
- [ ] Windows 11 호스트: 위 hop 뒤 p2의 Claude Code에서 Ctrl+C(입력 지우기) → 셸 프롬프트가 돌아오지 않고 Claude Code가 그대로 받음. `/exit` 뒤 셸이 claude의 종료 코드를 받음(`$LASTEXITCODE`)
- [ ] Windows 11 호스트: 바로가기(`ccwork`, 심볼릭 링크와 `mklink /H` 하드 링크 둘 다)로 연 세션에서 `/ccam:switch` → `/exit` → 다른 계정으로 같은 대화가 이어 감
- [ ] Windows: npm으로 설치한 Claude Code(`claude.cmd`)로 `ccam p1 -p "a & echo X> x.txt"` → claude가 그 문장을 그대로 받고 `x.txt`가 생기지 않음. 작업 폴더의 `claude.bat`은 실행되지 않음

## 한도에서 자동 전환(`auto_switch = true`)

출시 관문으로 정한 확인입니다(계획 6장 Phase 4, D1). 소유자는 2026-10-25에 이 확인이 모두 열린 채로 v0.12.0을 내기로 정했습니다(auto_switch는 기본 끔, experimental). 아래 항목은 출시 뒤의 확인으로 남습니다. 실제 계정으로 하되 지금 쓰는 세션과 실제 프로필 폴더는 쓰지 않고 `HOME`·`CCAM_HOME`을 scratch 폴더로 둡니다. 시작 전후로 실제 파일의 sha256을 비교하고, 검증하려고 계정을 새로 만들지 않습니다.

출시 관문:

- [ ] Q1·Q3·Q4가 모두 "예"(아래 1·3·4. 결과는 날짜와 Claude Code 버전과 함께 docs/claude-layout.md에). 하나라도 "아니오"면 auto_switch를 내지 않고 계획 8장의 대체 동작을 검토
- [ ] 계정 사이 hop QA(아래 3 후반·6·9·11·13): 같은 pool의 실제 계정 둘 이상(개인 요금제 둘, 또는 한 Team·Enterprise 조직의 좌석 둘)으로, 검증하는 사람이 함. 좌석으로 할지는 소유자가 Anthropic 좌석 규칙(계획 9.2)을 보고 정함
- [ ] 실제 파일 sha256 전후 같음: `~/.config/ccam/config.toml`, `~/.local/state/ccam/handoff/` 목록, `~/.local/state/ccam/usage/*.limit.json`, 각 프로필의 `.credentials.json`·`settings.json`
- [ ] 2026-11-12 이후 재확인: https://www.anthropic.com/legal/aup(11-12 시행본에 문서가 인용한 "Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products"가 그대로인지), https://www.anthropic.com/legal/consumer-terms(§3에서 문서가 인용한 "through automated or non-human means, whether through a bot, script, or otherwise"가 그대로인지), 좌석 도움말 셋(12004354, 9266767, 13393991), Pro·Max 도움말(8325606, 11049741)에 새 문장이 생겼는지. 결과와 날짜는 docs/PLAN.md에, 문구가 바뀌었으면 features/next.md의 약관 문단, docs/faq.md의 자동 전환 답과 30개 언어를 고침
- [ ] (선택, 계획 D2) Anthropic 지원 창구의 서면 답: "May one person's own Pro/Max accounts be switched automatically at a usage limit by a local tool that runs the unmodified Claude Code with each account's own login?"
- [x] 소유자의 출시 결정: 2026-10-25, 위 확인 전에 v0.12.0으로 내고 사이트 문서를 그 릴리스와 함께 올림. "experimental"을 뺄지는 위가 끝난 뒤 정함

점검 항목:

- [ ] 1 (Q1) 한 계정의 실제 5시간 한도, subagent 셋이 도는 중: StopFailure 호출 수와 `agent_id`, `effort`, `last_assistant_message` 끝의 ` (Asia/Seoul)`, 훅 시작 뒤 0/200/500/1000 ms에 대화 기록의 한도 행 유무. Claude Code를 업데이트할 때마다 다시
- [ ] 2 (Q2) 화면 녹화: StopFailure와 Claude Code 자체 대기·메뉴의 순서. 훅이 판단하는 동안 Esc로 대기를 취소하면 대화 기록 행이나 Notification `quota_auto_resume_disabled`가 남는지
- [ ] 3 (Q3) 같은 계정의 세션에 TERM: 종료 코드 143, `stty -a` 전후 같음, "Resume this session with" 뒤의 ccam 줄, SessionEnd reason other, `ps`에 앞 세션 프로세스 없음, TERM 뒤 훅의 terminalSequence가 보이는지(참고). hop 검증: 한도부터 새 프롬프트까지 걸린 시간(목표 10초 이하)
- [ ] 4 (Q4) 같은 계정으로 `--resume <id> "Reply with OK only."`와 fork 형식(`--resume <파일> --fork-session "…"`)이 Enter 없이 바로 시작하는지, 이어 가기 프롬프트 뒤 끝낸 단계를 되풀이하지 않는지. "아니오"면 D3에 따라 프롬프트 상수(`handoff.ContinuePrompt`)와 문서(features/next.md의 `text` 블록, SKILL.md)에서 뺌
- [ ] 5 (Q5) acceptEdits, plan, auto, bypassPermissions 세션의 resume 뒤 권한 모드(공유·fork 둘 다), effort 유지, 한도 행의 `perTurnEffort`가 훅 입력의 `effort`와 같은지, 게이트 없는 계정의 `--permission-mode auto`, `--effort max`
- [ ] 6 (Q6) 그 폴더를 연 적 없는 대상(신뢰 대화상자)과 상위 폴더 신뢰, 공유 settings 없는 bypass 수락, 주간 한도(메뉴가 열린 상태)에서 hop, 긴 대기 뒤 "Resume this conversation?" 대화상자, Fable 허용량에서는 옮기지 않음
- [ ] 7 (Q7) `run_in_background`로 띄운 `sleep 600`과 `python3 -m http.server`가 TERM 뒤 남는지(문서는 멈춘다고 씀)
- [ ] 8 Claude Code가 끝나는 동안 Ctrl+C → `ccam: switch cancelled. …`, 그때 창 닫기 → 남는 ccam·claude 프로세스 없음, hop 뒤 Ctrl+Z와 fg, 한 계정의 두 터미널이 같은 폴더에서 동시에 한도
- [ ] 9 (Q9) 대상의 첫 assistant 행의 `cache_read_input_tokens`·`cache_creation_input_tokens`와 ccam이 알린 크기: 개인 요금제 사이 hop, 한 조직의 좌석 사이 hop(좌석끼리 캐시가 남는지), 비교로 같은 계정 `--resume`. 모두 파일을 고친 뒤
- [ ] 10 macOS(Terminal.app, iTerm2, 계정 셋 이상): 훅 시간, Keychain 질문, Ctrl+Z
- [ ] 11 사슬 qa1 → qa2 → qa3: 마지막 계정은 세션을 그대로 두고, 알림이 가장 먼저 풀리는 계정과 시각을 알리며, reset 전에 앞 계정으로 돌아가지 않음
- [ ] 12 (Q10) 같은 organizationUuid·결제 수단의 개인 계정이 첫 계정의 한도 뒤 100%인지(가능할 때). (Q11) Remote Control에 연결된 세션은 옮기지 않고 알림이 그렇게 말함(실제 세션의 `CLAUDE_CODE_BRIDGE_SESSION_ID`로도, 대화 기록의 bridge-session 행으로도). 손으로 다른 계정에서 resume한 뒤 휴대폰 앱 표시와 `bridge-session.ownerAccountUuid`. (Q8, Windows 단계 전) Windows 11 호스트에서 가짜 자식으로 `CTRL_C_EVENT` 방송
- [ ] 13 D7 (b): 한 조직의 좌석 사이에는 hop, 다른 조직의 좌석이나 좌석과 개인 요금제 사이에는 hop 없음(가짜 claude로는 e2e가 지킴). auto_switch가 켜져 있고 좌석일 때 `ccam doctor`가 Anthropic 좌석 규칙 문장과 링크를 보임
- [ ] 14 Windows 11 호스트: `auto_switch = true`여도 세션을 끝내지 않고 `ccam doctor`가 무시된다고 알림. `relay = true`면 `/ccam:switch` 뒤 `/exit`로 이어 감
- [ ] 15 `auto_switch = true`에서 `ccam doctor`: ccam 플러그인이 없거나 꺼진 계정의 경고 줄(그 계정 상자), 좌석이면 Health 탭 80열에서 좌석 인용 줄이 잘리지 않음, 2.1.214보다 낮은 Claude Code가 있으면 그 경고. 다른 계정이 없는 계정(조직에 혼자인 좌석, 좌석들 사이의 개인 요금제 하나)의 실제 한도에서 알림이 `You have no other … to carry it on as.`로 끝남
- [ ] 16 2.1.310에서 한도 뒤 `!` 명령을 치면(기본 `respondToBashCommands`로 모델이 답함) ccam이 세션을 옮기지 않음. Remote Control에 연결된 Claude Code의 셸에서 시작한 ccam(물려받은 `CLAUDE_CODE_BRIDGE_SESSION_ID`)의 세션은 연결되지 않았으면 옮김

## 요약으로 이어 가기(`ccam next --continue --brief`)

- [ ] 실제 계정으로 `ccam next --continue --brief` → 첫 메시지에 요약 파일이 첨부되어 보이고(`Read @"…"`), Claude가 어디까지 왔는지 한두 문장으로 말한 뒤 기다림. `-- "<요청>"`을 주면 그 요청을 따름
- [ ] 새 대화를 `claude --resume`으로 다시 열어도 요약을 앎(첨부 행이 대화 기록에 남음)
- [ ] 공백이 든 state 경로(`@"…"`로 첨부), Windows에서 npm으로 설치한 `claude.cmd`
- [ ] 경로의 `#`: 작업 폴더와 공유하는 폴더에 `#`가 있으면(Windows 사용자 `C#dev`, 또는 `XDG_STATE_HOME=/tmp/c#dev/state`와 `/tmp/c#dev/proj`의 대화) 첫 메시지에 요약이 첨부되어 보임(`@"../state/ccam/brief/…"`). 공유하지 않는 `#`(`XDG_STATE_HOME=/tmp/c#dev`, 대화는 다른 곳)면 메시지가 파일 이름만 대고 Claude Code가 읽기 전에 물음(Manual 모드는 매번, auto 모드는 계정마다 한 번: "Allow this read outside the working directories?"). Manual 모드에서 `-- -p "<요청>"`이면 읽기가 거부되고 Claude는 요약 없이 진행
- [ ] `--restricted`나 `permissions.blockReadsOutsideWorkingDirectories`에서는 Claude가 파일을 읽을 수 없다고 말함(첫 프롬프트의 언급 첨부는 코드로 읽었을 뿐 실행해 보지 않음)

## 대시보드 Agents 탭

- [ ] 실제 계정으로 `ccam work --bg "…"` → Agents 탭에 보임. Enter로 붙고, Ctrl+Z로 셸로 돌아감(대시보드로 돌아오지 않음)
- [ ] `x` → No면 그대로, Yes면 실제 `claude stop`으로 멈추고 행이 사라짐(탭은 `--all` 없이 보여 줌). `ccam attach <id>`로 다시 열림
- [ ] agent view가 꺼진 계정은 `✘ <계정>: could not list its sessions: …` 줄로 보임. job id 없는 `bg` 기록이 얼마나 자주 보이는지

## 다른 계정의 작업자(`ccam agent`)

- [ ] 플러그인 0.6.0을 설치한 계정의 세션에서 "이 작업의 일부는 내 다른 계정들로 처리해 줘" → herdr 밖에서는 Claude Code가 `ccam agent "…"`를 Bash의 `run_in_background`로 띄우고, 끝난 뒤 출력의 답을 읽어 이어 감(herdr 안에서는 아래 "herdr에서 `ccam agent --pane`" 항목)
- [ ] 부른 세션이 bypassPermissions·acceptEdits·기본 모드일 때 작업자가 각각 같은 모드로 돎(기본 모드면 편집이 거절되고 답에 그렇게 나옴). 긴 턴 중간(대화 파일 끝 1 MB에 모드 행이 없음)에서도 같음
- [ ] 작업자 계정이 실제로 한도에 걸릴 때: `-p --output-format json`의 결과 줄이 한도 문장이고, 작업자 대화에 한도 행이 남아 `state/usage/<이름>.limit.json`이 기록되며, `ccam: <이름> reached its usage limit; the agent goes on as <다음>` 뒤 다음 계정에서 같은 대화가 이어짐
- [ ] `ccam agent --resume <id> "…"`가 같은 계정에서(여유가 있으면) 앞 대화를 기억한 채 이어 감
- [ ] 백그라운드 작업자가 도는 동안 Bash 작업을 멈추면(Claude Code에서 그 작업 중지) 작업자 claude도 끝남(`ccam agents`에서 사라짐)
- [ ] 작업자가 돈 폴더에서 `ccam next --continue`가 사람의 대화를 이어 감
- [ ] `claude --plugin-dir plugins/ccam-agents`로 띄운 실제 세션에서 패널(0.2.1): Claude Code 하위 에이전트(Agent 도구)와 `ccam agent` 실행이 한 트리에 시작 순서대로 나타나고, 끝난 실행은 어둡게 보이며, 실행 중인 것이 없으면 다시 그리기가 멈춤(`ccam agent`가 한도에서 옮겨 가면 `↪` 아래에 `after limit` 행이 이어지고, `/clear` 뒤에도 하위 에이전트 행이 남음)

## herdr(`ccam-herdr` 플러그인)

herdr 0.9.2 이상(`report-agent-session`을 아는 버전)과 이 기능이 든 ccam이 필요합니다. 설계는 docs/superpowers/specs/2026-12-13-herdr-restore-and-account-label-design.md, 훅 입력에 대한 사실은 docs/claude-layout.md "The SessionStart and Stop hooks".

2026-12-14 macOS에서 실제 herdr 0.9.5(설정·상태 폴더를 따로 둔 headless 서버)와 가짜 Claude Code로 확인한 것: `claude` 프로세스가 도는 pane에서 그 자식으로 돈 훅이 보낸 표시 이름 `claude · work`를 herdr가 받고, 복원 명령 `ccam run work --resume <id> --add-dir /tmp --permission-mode acceptEdits --allow-dangerously-skip-permissions --effort high`를 세션 파일(`session.json`의 `agent_resume`)에 저장함. 훅이 claude의 자손이 아니면 시작 플래그와 bypass 없이 모드와 effort만 감. 실제 Claude Code의 훅 입력과 재시작 뒤 실제 복원을 포함한 아래 항목은 아직 미확인.

- [ ] herdr pane에서 `/plugin install ccam-herdr --marketplace jhyunwoo/ccam` 뒤 `ccam work --add-dir ../lib --dangerously-skip-permissions`를 새로 열면 몇 초 안에 사이드바의 에이전트 이름이 `claude · work`로 바뀜. 다른 pane에서 다른 계정(`ccam side`)은 `claude · side`
- [ ] 한 턴(프롬프트 하나)이 끝난 뒤 herdr 서버를 재시작(`herdr session stop` 뒤 다시 열기) → 그 pane이 `ccam run work --resume <id> --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort <레벨>`로 다시 열리고(herdr가 입력한 줄이나 `ps`로 확인) 같은 대화가 `work` 계정으로 이어짐
- [ ] bypass 없이 시작한 세션은 Shift+Tab으로 모드를 바꾸지 못하므로 복원 명령에 `bypassPermissions`가 없음. `--permission-mode plan`으로 시작해 acceptEdits로 바꾼 세션은 `acceptEdits`로 돌아옴
- [ ] herdr 문서와 코드의 차이(spec 3절): 위 복원에서 `report-agent-session`이 거절되지 않고 ccam의 명령이 쓰이는지. 거절된다면 복원만 빠지고 표시 이름은 남아야 함 (herdr의 `claude --resume`이 엉뚱한 계정으로 열면 이 경우)
- [ ] 한계: 첫 턴이 끝나기 전에 재시작하면 복원되지 않음 / `/clear` 직후 재시작하면 `/clear` 전 대화가 열림 / Claude가 끝났던 pane에서 다시 띄우면 표시 이름이 첫 턴이 끝난 뒤에 보임 / `claude -w`로 연 세션은 복원 때 대화를 못 찾을 수 있음
- [ ] 같은 pane의 Claude 안에서 `ccam agent "…"`나 Bash의 `claude -p`를 돌려도 pane의 표시 이름과 복원 명령이 그대로
- [ ] herdr 밖(HERDR_ENV 없음)의 세션에서는 훅이 아무것도 출력하지 않고 턴 끝이 느려지지 않음. `ccam-herdr`를 설치하고 ccam을 올리지 않은 쪽은 세션 시작과 턴 끝마다 훅 오류(`unknown hook`)가 뜨므로 `ccam update`로 고침
- [ ] 훅 입력(미확인, docs/claude-layout.md): `claude --settings <스크래치 파일>`로 열고 그 파일의 `SessionStart`·`Stop` 훅이 표준 입력과 `env | grep -E '^CLAUDE_(PID|EFFORT)='`를 스크래치 파일에 덧붙이게 함(계정 자신의 settings는 건드리지 않음). `permission_mode`와 `effort.level`이 SessionStart와 Stop 입력에 있는지, `CLAUDE_PID`가 두 훅 환경에 있고 Claude Code 프로세스의 pid인지 확인해 claude-layout.md의 표를 고침. `permission_mode`·`effort`가 SessionStart에 없으면 복원 명령은 대화 파일의 모드와 `CLAUDE_EFFORT`를 씀(`--resume`으로 연 세션). `CLAUDE_PID`가 없으면 복원 명령에 시작 플래그와 bypass가 빠지는 것을 확인
- [ ] Linux(미확인): `ccam work --add-dir /tmp`로 띄운 뒤 `tr '\0' ' ' < /proc/<claude pid>/cmdline`이 원래 인자(`--add-dir /tmp` 포함)를 보여 주는지. 바뀌어 있으면 복원 명령에 `--add-dir`와 bypass가 빠지는 것을 확인(대화는 같은 계정으로 열림). macOS는 `ps`에서 전체 인자가 보이는 것을 2.1.346에서 확인함
- [ ] Windows: 복원 명령에 모드와 effort만 있고 시작 플래그와 bypass는 없음

## herdr에서 `ccam agent --pane`

herdr 0.9.5 이상, ccam 플러그인 0.6.0(`/plugin update`), ccam-agents 0.2.1과 이 기능이 든 ccam이 필요합니다. 설계는 docs/superpowers/specs/2026-12-14-ccam-agent-herdr-pane-design.md(7절의 확인 못 한 사실이 아래 항목).

2026-12-14 macOS에서 실제 herdr 0.9.5와 가짜 Claude Code로 확인한 것: 부른 pane 오른쪽에 포커스 없이 pane이 나뉘고 사이드바에 `claude · work · agent`가 보이며, herdr가 작업자를 `claude`로 알아보고 `idle`이 되면 ccam이 대화 파일에서 답을 읽어 끝내고 pane에 ccam 줄과 답이 남음. 셸이 프롬프트에 있으면 `--resume`이 같은 pane을 다시 쓰고, 다른 프로그램(`sleep`)이 앞에 있으면 새 pane을 엶(`pane process-info`의 실제 출력과 맞음). 실제 Claude Code 화면으로 herdr가 `working`·`blocked`를 가르는 것을 포함한 아래 항목은 아직 미확인.

- [ ] herdr pane의 Claude Code에서 작업 두 개짜리 작은 계획을 `/ccam:agent-driven-development`로 실행: 구현자와 리뷰어가 차례로 부른 pane 오른쪽 한 열에 쌓이는 새 pane에서 다른 계정의 대화형 Claude Code로 뜨고(포커스는 그대로), 사이드바에 `claude · <계정> · agent`로 보이며(ccam-herdr 없이도), 부르는 쪽이 지금처럼 JSON(`pane` 포함)을 받아 계획이 이어짐. 구현자 pane은 수정 루프 뒤, 리뷰어 pane은 리뷰를 읽은 뒤 스킬이 `herdr pane close`로 닫음
- [ ] 권한 질문(spec 7, herdr가 대화형 Claude Code의 `idle`·`blocked`를 화면으로 얼마나 정확히 가르는지): 부른 세션이 기본 모드일 때 작업자가 편집 권한을 물으면 사이드바가 `blocked`가 되고, herdr 알림 `ccam: agent on <계정> needs you`(소리 `request`)와 stderr의 `the agent in pane <pane> is waiting for you`가 한 번씩만 나옴. pane에서 답하면 일이 이어지고 부르는 쪽 Claude는 대신 답하지 않음. `blocked`를 놓치면 알림만 빠지고, `idle`이 일찍 와도 턴이 끝난 것으로 치지 않아야 함(답은 대화 파일에서 읽음)
- [ ] 한 턴에 권한 질문이 여러 번(예: 파일 두 개를 차례로 고치며 편집 권한을 두 번 물음): 질문마다 사이드바가 `blocked` → 답한 뒤 `working` → 다시 `blocked`로 바뀌고, herdr 알림과 stderr의 `the agent in pane <pane> is waiting for you`가 질문마다 한 번씩 나옴(두 번째 질문이 조용히 묻히지 않음)
- [ ] "이 폴더를 믿는가"(spec 7): 그 계정이 처음 여는 폴더에서 `ccam agent --pane`을 돌려 이 질문 동안 herdr 사이드바의 상태(`blocked`, `idle` 등)를 적어 둠. `blocked`면 곧바로 알림이 가고, `idle`이면 작업 프롬프트가 아직 대화에 없는 채로 20초쯤 지난 뒤 ccam이 같은 알림과 stderr 줄을 한 번 냄. bypass 모드 작업자가 처음 받는 bypass 확인 질문도 같은지 확인
- [ ] 턴이 끝난 뒤 pane에 무엇이 남는지: ccam이 작업자 Claude Code를 끝내면 Claude의 화면이 그대로 남는지, 아니면 ccam의 줄(`ccam: agent done as <계정>; session <id>`)과 작업자의 마지막 답만 보이는지(Claude Code는 alternate screen에 그려서 화면이 사라질 수 있음). 어느 쪽이든 마지막 답이 pane에서 읽히는지
- [ ] 작업자를 Esc로 끊고 바로잡는 말을 하면 ccam이 끝내지 않고 다음 답까지 기다림. 끊기만 하고 두면 계속 기다림
- [ ] `ccam agent --pane --resume <id> "…"`: pane이 열려 있고 그 셸이 프롬프트에 있으면 같은 pane에서 새 세션 id로 대화가 다시 열리고 후속 지시가 첫 프롬프트. `herdr pane close <pane>` 뒤, 또는 그 pane에서 다른 프로그램(vim 등)을 띄워 둔 동안에는 새 pane이 열리고 그 프로그램에는 아무것도 입력되지 않음
- [ ] 작업자 계정이 실제로 한도에 걸릴 때: 셸이 프롬프트로 돌아오면 같은 pane에서 다음 계정으로 이어지고(앞 기록은 `moved`, 사이드바 이름이 새 계정으로 바뀜), 방이 없으면 종료 코드 75. `--wait`로 계정이 풀리기를 기다린 뒤에는 새 pane에서 이어짐
- [ ] 부른 계정이 후보: 부른 계정의 여유가 가장 많을 때 stderr에 `(this session's account)`가 붙고 같은 계정의 작업자가 뜸. `--pane` 없는 `ccam agent`는 여전히 부른 계정으로 돌지 않음. 함께 시작한 pane 작업자는 서로 다른 계정을 받음
- [ ] `ccam`이 pane 셸의 PATH에 없을 때(셸 설정이 PATH를 덮어쓰는 환경): 30초쯤 뒤 pane이 닫히고 경고 한 줄과 함께 같은 작업이 백그라운드로 돎(두 번 돌지 않음)
- [ ] 부른 Claude Code의 Bash 작업을 멈추거나 부른 `ccam agent`를 `kill -9`하면 작업자 Claude가 끝나고 기록이 `stopped`, pane은 남음. 작업자 pane에서 ccam-herdr 훅이 사이드바 이름이나 복원 명령을 덮지 않음(`CCAM_AGENT`)
- [ ] 작은따옴표·여러 줄·수 KB의 작업 내용이 그대로 작업자의 첫 프롬프트가 됨(macOS 터미널의 한 줄 길이 제한에 걸리지 않음). `ccam agent --list`에 `running pane <id>`가 보이고 ccam-agents 패널이 시작 중인 pane 작업자를 실행 중으로 셈
- [ ] herdr 밖에서 `ccam agent --pane`은 종료 코드 2. Windows(herdr 베타)에서는 백그라운드로 돌고 `--pane is not supported on Windows` 한 줄이 나옴

## Herdr 앱(herdr-core)

Herdr 앱 0.1.21과 herdr-core 0.1.23 이상, ccam 플러그인 0.7.0과 ccam-herdr 0.2.0(`/plugin update`), 이 기능이 든 ccam이 필요합니다. 설계는 docs/superpowers/specs/2026-12-14-herdr-core-support-design.md(6절이 아래 항목, 7절의 확인 못 한 사실이 맨 아래 항목), 사용자에게 보이는 설명은 사이트의 guides/herdr.

2026-12-14 현재 아래 항목은 모두 미확인입니다. 자동 테스트는 가짜 `herdr-core`(`testdata/fakeclaude`)로만 돌았고 실제 `hc`와 앱은 부르지 않았습니다. 설치된 앱에서 확인한 것은 `herdr-app commands`에 `tab.new`가 `name`·`argv`·`folder`를 받는다는 것뿐입니다.

격리: 사용자의 herdr-core를 멈추거나 재시작하지 않습니다(복원 확인은 `hc server stop` 뒤 `start`가 필요하므로 반드시 따로 띄운 것으로). 따로 띄운 herdr-core는 사용자의 세션과 다른 이름의 `HC_SESSION`(예: `ccam-qa`)과 임시 폴더로 정한 `XDG_CONFIG_HOME`·`XDG_DATA_HOME`·`XDG_STATE_HOME`·`XDG_CACHE_HOME`을 준 셸에서 띄우고(정확한 쓰는 법은 `hc --help`와 `hc server --help`로 확인), 그 서버의 터미널 안에서만 `hc server stop`을 돌립니다. ccam 쪽은 "로그인 보존 (테스트 계정으로만)"의 테스트 계정으로 하고, 사용자의 `~/.claude`와 `~/.local/share/ccam`은 건드리지 않습니다. 작업자의 사이드바 줄과 엿보기는 앱 창이 필요하므로 사용자의 앱에서 보되, 그때는 ccam이 연 도우미 터미널 하나만 다룹니다(`hc server …`는 돌리지 않음).

복원
- [ ] 격리한 서버의 터미널에서 `hc keep <t>` 뒤 `ccam c2 --add-dir ../lib --dangerously-skip-permissions`로 연 세션에서 한 턴(프롬프트 하나)을 끝내고 `hc server stop` 뒤 `hc server start` → 그 터미널이 `ccam run c2 --resume <id> --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort <레벨>`로 다시 열리고(화면이나 `ps`로 확인) 같은 대화가 `c2` 계정으로 이어짐. 복원은 로그인 대화형 셸(macOS는 `zsh -lic`)이 하므로 그 셸의 PATH에 `ccam`이 있어 `command not found`가 아닌지도 확인
- [ ] 보존이 꺼진 터미널(`hc keep` 하지 않은 것, 모바일 앱으로 연 것)은 같은 재시작 뒤 돌아오지 않음. 보존이 켜졌지만 ccam의 기록이 없는 터미널(한 턴이 끝나기 전, 또는 `claude`로 직접 연 세션)은 그 폴더의 빈 셸로 돌아옴. 앱을 올리기 전에 만든 터미널(`OSC7577_TOKEN`이 없음)은 라벨만 붙고 기록은 없으며 훅 오류도 없음
- [ ] 한계: `/clear` 직후 재시작하면 `/clear` 전 대화가 열림, `claude -w`로 연 세션은 복원 때 대화를 못 찾을 수 있음. 시작 플래그·권한 모드·effort·bypass는 herdr 복원과 같은 규칙으로 따라옴(bypass 없이 시작한 세션의 복원 명령에는 `bypassPermissions`가 없음)
- [ ] 기록이 claude의 제어 터미널 장치(`ps -o tty= -p <claude pid>`가 알려 주는 `/dev/ttysNNN` 등)로 가고(`/dev/tty`는 ENXIO), Claude의 화면에는 글자로 보이지 않음. Linux에서도 같은 복원이 됨(2026-12-14 linux-server에서 `session.TTY`의 `TestTTY*`가 통과해 `/proc/<pid>/stat`의 `tty_nr`로 `/dev/pts/N`을 찾는 것은 확인함. 실제 Herdr 앱에서의 Linux 복원은 미확인)

라벨과 훅
- [ ] `hc get <t>`와 `hc ls --json`에 `ccam.account=c2`가 보이고, 다른 터미널의 `ccam c3`은 `c3`. 세션이 다른 계정으로 옮겨 가면(`ccam next --continue`, `/ccam:switch`) 라벨도 바뀜. Herdr 앱의 Claude 탭(+ 메뉴)은 ccam을 거치지 않아 라벨이 없음. `herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'`로 연 탭은 그 폴더에서 `ccam c2`로 시작함
- [ ] `HC_TERMINAL_ID`는 있고 PATH에 `herdr-core`·`hc`가 없는 셸(앱 터미널에서 ssh로 들어간 곳)에서는 훅이 아무것도 출력하지 않고 `ccam agent --pane`은 종료 코드 2와 `--pane needs herdr or the Herdr app: …` 줄. 앱 터미널 안에서 herdr를 돌리면(`HERDR_ENV=1`) 지금의 herdr 동작이고 `HC_*`는 무시됨
- [ ] 작업자 터미널의 Claude 안에서 훅이 라벨이나 복원 기록을 덮지 않음(`CCAM_AGENT`). 같은 터미널의 Claude 안에서 `ccam agent "…"`나 Bash의 `claude -p`를 돌려도 라벨과 복원 명령이 그대로

`ccam agent --pane`
- [ ] Herdr 앱의 Claude Code에서 작업 두 개짜리 작은 계획을 `/ccam:agent-driven-development`로 실행: 구현자와 리뷰어가 차례로 부른 세션 아래 도우미 줄(계정 이름, 같은 이름의 터미널이 있으면 `c3-2`)로 뜨고, 누르면 화면을 엿보고 권한 질문에 답할 수 있음. 부르는 쪽은 지금처럼 JSON(`pane`에 `t5k` 같은 hc 주소)을 받고, 끝난 터미널은 사라짐(`hc ls`에도 없음)
- [ ] 권한 질문: 부른 세션이 기본 모드일 때 작업자가 편집 권한을 물으면 Herdr 앱이 그 탭과 공간을 "사람이 필요함"으로 표시하고, stderr의 `the agent in Herdr terminal <t> is waiting for you`가 질문마다 한 번씩 나옴(따로 알림은 없음). 한 턴에 질문이 여러 번이어도 질문마다 한 번씩. 답하면 일이 이어지고 부르는 쪽 Claude는 대신 답하지 않음(`hc send`를 쓰지 않음)
- [ ] 실패한 작업자(예: PATH에 `claude`가 없음)의 터미널은 남고 `hc read <t>`에 오류가 보이며 stderr에 `the agent's ccam in Herdr terminal <t> failed; see it with: hc read <t>`, 종료 코드 1. 사람이 `hc rm <t>`로 지움. 부른 `ccam agent`를 `kill -9`하면 작업자 Claude가 끝나고 기록이 `stopped`, 터미널은 남음. 부른 세션의 터미널을 닫으면 도우미도 함께 끝남
- [ ] 작업자 계정이 실제로 한도에 걸릴 때: 새 계정 이름의 두 번째 터미널이 열려 이어지고(앞 기록 `moved`, 앞 터미널은 지워짐), 방이 없으면 종료 코드 75. `ccam agent --pane --resume <id> "…"`는 언제나 새 터미널을 엶
- [ ] 환경(리뷰 초점 1, 2): 작업자 Claude가 부른 쪽의 `.zshrc`에만 있는 `PATH`와 `ANTHROPIC_BASE_URL`을 받고, 부른 쪽의 `HC_TERMINAL_ID`와 `OSC7577_TOKEN`은 받지 않음(작업자 터미널 자신의 것). `hc get --json <t>`나 herdr-core의 상태에 남은 argv는 `/usr/bin/env … ccam agent --in-pane <id>`뿐이고 환경의 비밀 값이 없음. `hc run`이 `--` 뒤의 `-u`·`K=V` 인자를 `env`에 그대로 넘기는지(소스로만 확인함)
- [ ] 작업자의 소식(`blocked`, `exited`)이 부른 Claude의 입력창에 타이핑되지 않음(`--no-notify`). 작업자 터미널의 이름이 사용자의 터미널과 겹치면 `c3-2`로 열리고 사용자의 터미널은 건드리지 않음. `hc rm`이 아직 살아 있는 터미널에 불리는 일이 없는지(끝나기를 `paneEndWait`만큼 기다린 뒤 지움)
- [ ] 작은따옴표·여러 줄·수 KB의 작업 내용이 그대로 작업자의 첫 프롬프트가 됨. `ccam agent --list`에 `running pane <t>`. Windows에서는 백그라운드로 돌고 `--pane is not supported on Windows` 한 줄(라벨은 붙고 복원은 없음)

확인 못 한 사실과 대신 쓴 값(spec 7)
- [ ] 아무도 보지 않는 도우미에서 Claude가 턴 끝을 `done`으로 알리는지 `idle`로 알리는지: 작업자가 한 턴을 끝낸 직후 `hc get <t>`의 `status.state`를 적어 둠. 어느 쪽이든 턴 끝은 대화 파일이 정하므로 답과 종료는 같아야 함
- [ ] 끝난 도우미 줄이 사이드바에서 바로 사라지는지, `hc rm` 전까지 얼마나 남는지: 부른 쪽이 `hc rm`으로 지우므로 결과는 같아야 함
- [ ] Claude Code나 herdr의 Claude 연동이 나중에 자기 OSC 7577 보고(`claude --resume`)를 보내게 되면 같은 pid의 더 늦은 보고가 이김: ccam은 매 턴 끝에 보내므로 대개 ccam의 것이 남아야 함. 재시작 뒤 열린 명령이 `ccam run …`인지 그냥 `claude --resume`인지 확인(사이트 가이드의 Limits에 적어 둠)
- [x] **릴리스 전에 꼭 확인(막는 항목)**: 그 계정이 처음 여는 폴더의 "이 폴더를 믿는가" 질문(작업자). 위의 격리된 `HC_SESSION`·임시 XDG 설정에서, 작업자 계정이 한 번도 열지 않은 폴더로 Herdr 앱의 Claude Code에서 `ccam agent --pane "…"`을 돌려 Claude Code가 폴더 신뢰 질문(또는 처음 bypass 확인)을 띄우게 함. 질문 동안 `hc get <t>`의 `status`(`app`이 `claude-code`인지)와 앱의 표시를 적어 둠. herdr에서처럼 `blocked`로 보일 것으로 봄: 곧바로 stderr 줄, `idle`이면 작업 프롬프트가 아직 대화에 없는 채로 20초쯤 지난 뒤 한 번 나옴. bypass 모드 작업자의 첫 확인 질문도 같은지 확인. **`claude-code` 상태가 없으면** ccam은 `paneSeeWait`(15초) 뒤 작업자를 멈추고 `herdr-core did not see the agent's Claude Code start in Herdr terminal <t>, so ccam stopped it`와 종료 코드 1로 끝남. 이 결과는 `hcHost`가 작업자를 보는 방식(`seen`, `status`)을 바꾸는 후속 변경이 끝나기 전까지 릴리스를 막음
  - 2026-12-14 확인(통과, 사용자의 Herdr 앱 0.1.21·herdr-core 0.1.23, Claude Code 2.1.346, 작업자 c4, 아무 계정도 연 적 없는 새 폴더): 질문이 뜬 2초 뒤부터 `hc get <t>`의 `status`가 `{"app":"claude-code","state":"blocked","kind":"permission","msg":"trust this folder"}`였고, ccam은 `the agent in Herdr terminal <t> is waiting for you`를 한 번 내고 계속 기다림(15초에 멈추지 않음). 작업자 터미널은 부른 세션 아래(`parent`)에 이름 `c4`, 라벨 `ccam.account=c4`로 열림. 질문에는 답하지 않고 부른 `ccam agent`를 TERM으로 끝내자 작업자가 끝나고 기록이 `stopped`, 터미널은 `finished`로 남았고 launch 파일은 없었음. 처음 bypass 확인 질문은 아직 미확인
  - 같은 확인에서 찾은 결함(고침): 실제 `hc ls --json`의 행은 `status`가 낱말(`"working"`)이고 `agent`가 따로 있어(`hc get --json`만 `{app, state}`), `hcLive`가 상태가 있는 터미널이 하나라도 있으면 해석에 실패해 `--pane`이 늘 백그라운드로 돌았음. `hcLive`는 이름만 읽고, 가짜 herdr-core의 `ls`도 실제 모양을 냄

## 공유

- [ ] settings 공유: 한 계정에서 `/config` 변경 → 다른 계정에 반영, 링크 유지
- [ ] `ccam mcp add …` 후 두 계정 모두 `/mcp`에 보임
- [ ] 세션 안 `claude mcp add` → 다음 실행 때 안내 → `ccam mcp import`
- [ ] 대화 내역 공유 켜기 → 1번에서 대화 → 종료 → `ccam next --continue`가 2번에서 이어감
- [ ] 같은 폴더에서 두 계정 동시 실행 시 경고
- [ ] 기존 `~/.claude`(설정·CLAUDE.md·스킬·`~/.claude.json`의 MCP)가 있는 상태에서 첫 `ccam add` → `ccam migrate` 안내 한 줄. `ccam --dry-run migrate`로 계획 확인 → `ccam migrate` → 두 계정의 `/config`·`/mcp`·스킬 목록에 기존 설정이 보이고, `~/.claude`와 그냥 `claude`는 그대로

## 사용량

- [ ] `ccam usage`가 claude.ai 설정 화면의 사용률과 일치
- [ ] `ccam statusline install` 후 상태줄에 `[account] model  5h <막대> N% ↻남은시간  7d …  Fable …`: 8칸 막대가 퍼센트와 맞고(70% 미만 초록, 70% 이상 90% 미만 노랑, 90% 이상 빨강), `↻`가 claude.ai 설정 화면의 리셋 시각과 맞고, Fable은 `ccam usage`로 저장된 값이 1시간 넘게 오래되면 어둡게 보임. `NO_COLOR=1`이면 색은 없고 오래된 Fable의 어둡게만 남음
- [ ] 5시간이나 주간 사용률이 90% 이상이고 다른 계정이 있으면 상태줄 행 아래 둘째 줄에 `→ ccam next --auto --continue`가 보이고, 행이 잘리는 좁은 터미널에서도 이 줄은 보임
- [ ] 네트워크를 끊고 `ccam usage` → 캐시 값과 "(cached)" 표시

## Claude Desktop 창(`ccam desktop`, macOS·Windows)

2026-12-27 현재 모두 미확인입니다. 자동 테스트는 가짜 앱으로만 돌았습니다.

- [ ] `ccam desktop <계정>` → 평소 쓰는 앱 옆에 창이 따로 열리고 `~/.local/share/ccam/desktop/<계정>`에 파일이 생김. 안 되면 폴더가 비었다는 오류가 나옴
- [ ] 다시 실행하면 `already open`과 함께 그 창(평소 앱이 아니라)이 앞으로 옴. 권한 질문이 없음
- [ ] 로그인 → 종료 → `ccam desktop <계정>`에서 로그인이 남음. 종료 → `ccam rename` 뒤에도 남음
- [ ] 창이 열린 동안 `ccam remove`·`rename`·`uninstall`·`desktop --delete`가 거절하고, Cmd-Q(Windows는 File > Exit) 뒤에는 됨
- [ ] 창의 Code 탭 터미널에서 `env`에 `CLAUDE_CONFIG_DIR`·`CCAM_*`·`ANTHROPIC_*`가 없음
- [ ] `find ~/.local/share/ccam/desktop/<계정> -type s`에 소켓이 있으면 경로가 104바이트보다 짧은지 확인

## 메뉴 막대(`ccam menubar`, SwiftBar)

2026-12-27 현재 미확인입니다. 형식은 SwiftBar 소스와 대조했습니다.

- [ ] `brew install swiftbar` → 앱을 열어 폴더를 고름 → `ccam menubar install` → 메뉴 막대에 `<기본 계정> <5시간 %>`가 보임
- [ ] 계정 하위 메뉴의 Open Claude Code, Make default, Leave out of automatic choice가 동작하고 메뉴가 새로 고쳐짐
- [ ] `ccam menubar uninstall` → 메뉴에서 사라짐

## setup-token 계정

- [ ] `claude setup-token`으로 만든 토큰으로 `ccam add ci --token-from env:NAME` → `ccam ci`가 로그인 없이 열림
- [ ] `ccam statusline install` 뒤 한 턴 → `ccam usage`에 그 계정의 사용량이 보임(보이지 않으면 자동 선택의 후보가 되지 않음)

## 점검

- [ ] 공유 항목 자리에 실제 파일을 만들고 실행 → 멈춤 → `ccam doctor --fix` → 백업 후 정상
- [ ] `ccam remove`가 폴더를 휴지통으로 옮기고 단축 명령 정리
- [ ] `ccam remove <계정>` → `logged out first`, 휴지통 폴더에 `.credentials.json` 없음, 그 계정의 refresh token이 폐기됨(다른 계정은 그대로)

## 로그인 보존 (테스트 계정으로만)

- [ ] `ccam usage --refresh`(만료된 테스트 계정): 갱신 뒤 `.credentials.json`의 mcpOAuth가 그대로, 바로 `ccam <계정>`이 로그인 없이 열림. 갱신 중 Ctrl+C도 같음
- [ ] `ccam logout <계정>`: MCP 로그인이 있으면 서버 이름과 함께 묻고, n이면 그대로
- [ ] macOS: `ccam add t1` → 로그인 → `ccam rename t1 t2` → `its folder stays …` 출력, `ccam t2`가 로그인된 채 열리고 MCP 로그인도 남음
- [ ] macOS: `ccam remove t2` → 키체인에서 `Claude Code-credentials-<해시>` 항목이 사라짐(`security find-generic-password -s …`가 44로 끝남), `ccam add t1 --no-login`이 로그아웃 상태
- [ ] macOS: 예전 ccam으로 지운 계정의 항목이 남은 상태에서 `ccam add <그 이름>` → `security delete-generic-password …` 안내로 멈춤
- [ ] macOS: `USER`를 지운 셸(`env -u USER`)에서 로그인한 계정을 `ccam usage`가 같은 셸에서 읽음
- [ ] Windows(Developer Mode 꺼짐): `ccam shortcut p1 ccp1` → install.ps1을 다시 실행 → `OK 1 shortcuts now run the new ccam`, `ccam doctor`의 Shortcuts가 OK. 세션이 열린 채로 install.ps1을 두 번 더 실행해도 성공(`ccam.exe.old-<숫자>`)
- [ ] Windows: `CLAUDE_CODE_FORCE_WINDOWS_CREDMAN=1`로 로그인한 계정이 `ccam doctor`에서 Info(Credential Manager), `ccam next`의 후보에 남고 `ccam login --expired`에 들지 않음

## 기록

| 날짜 | Claude Code | 결과 | 메모 |
| --- | --- | --- | --- |
| 2026-10-18 | 2.1.302 | 부분 | 실제 Claude Code로 MCP 공유(flag·sync), `next --continue`, 상태줄 수집, 사용량 조회, tmux에서 선택 화면·마법사 확인. 브라우저 로그인과 두 번째 실제 계정은 미확인 |

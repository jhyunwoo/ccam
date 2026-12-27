# ccam — Claude Code 다중 계정 관리 도구

전체 계획과 결정 기록은 docs/PLAN.md, Claude Code 폴더 조사 결과는 docs/claude-layout.md를 먼저 읽는다.

## 규칙
- 실행 파일과 모든 명령은 ccam 하나다
- ccam <이름|번호>는 run의 줄임이다. 프로필 이름은 하위 명령 이름(config.Reserved)과 겹칠 수 없다
- 프로필 이름 뒤의 인자는 파싱하지 않고 배열 그대로 claude에 넘긴다 (internal/app이 cobra 이전에 os.Args 처리)
- Go 1.26 (Charm v2 요구), 모듈 경로 github.com/jhyunwoo/ccam
- 코드는 internal/ 아래 패키지로 나누고 cmd/ccam/main.go는 얇게 유지
- 모든 경로는 CCAM_HOME(테스트용)과 XDG 변수를 따른다
- 사용자의 실제 ~/.claude, ~/.local/share/ccam은 절대 수정하지 않는다
- 파일 쓰기는 fsutil.AtomicWrite, 데이터 이전은 share.Build → Apply 순서
- 토큰 파일(.credentials.json)은 어떤 경우에도 공유 그룹에 링크하지 않는다 (share.Layout 허용 목록)
- 메모(state/handoff)는 세션마다 한 파일(`<계정>/<세션 id>.json`)이다. relay는 자기 `CCAM_RELAY`(`2:<pid>`)와 자식이 맞는 메모로만 hop하고, 훅은 이 형식의 relay 자식에게만 TERM을 보낸다
- 한도 표시(state/usage/<이름>.limit.json)는 Claude Code가 기록한 한도 행에서만 쓰고, 모든 사용량 출처 위에 reset까지 100%로 덮는다. 예외는 한도 5분(usage.liftDelay) 뒤에 잰 사용량 엔드포인트 값(live·claude 저장값, 상태 줄은 아님)이 그 창을 100% 아래로 보일 때뿐이다(리셋권 /limit-reset 등으로 일찍 풀림). Fable 허용량(seven_day_overage_included)은 Fable 모델 창으로 기록한다
- auto_switch(기본 끔, Windows는 무시)는 Claude Code가 한도 행을 기록한 뒤에만, 한 pool 안에서만(같은 Team·Enterprise 조직의 좌석끼리, 또는 개인 요금제끼리) 세션을 옮긴다. 다른 조직으로는 옮기지 않고(cross_org는 적용하지 않음), 같은 Claude 계정의 다른 폴더로도 옮기지 않는다. `ccam --no-auto-switch`로 시작한 세션은 `CCAM_NO_AUTO_SWITCH`로 표시해 옮기지 않으며, relay의 hop과 ccam-herdr의 복원 명령은 이 플래그를 이어 간다
- ccam agent는 부른 계정(`CCAM_PROFILE`, 없으면 폴더의 계정)과 그 Claude 계정의 다른 폴더로는 돌지 않고, 부른 계정의 pool 안에서만(`--cross-org` 제외) 고른다. 예외로 `--pane`(herdr pane이나 Herdr 앱 도우미 터미널의 대화형 작업자)은 부른 계정도 후보로 둔다(같은 Claude 계정의 다른 폴더는 여전히 뺀다). 작업자에게는 부른 세션의 권한 모드·effort만 넘기고 그보다 큰 권한을 주는 길(권한 플래그, claude 인자 전달)은 두지 않는다. 작업자는 `CCAM_AGENT=1`을 받고 그 안에서 `ccam agent`는 거절한다. 작업자 대화는 `state/agent/<세션 id>.json`에 기록하고 `next --continue`는 그 대화를 건너뛴다. `--pane` 작업자도 같은 권한 규칙을 따르고, 작업 내용은 셸을 거치지 않으며(`--in-pane`이 기록 옆 파일에서 읽음), ccam은 자기가 연 pane만 다룬다
- herdr 연동(ccam-herdr 플러그인)은 `report-agent-session`·`report-metadata`로만 알리고 herdr의 상태 판단 권한(`report-agent`)은 잡지 않는다. 무인 세션과 작업자는 알리지 않고, 복원 명령의 bypass는 조상 claude 프로세스의 시작 인자로만 정한다. herdr-core(Herdr 앱)에는 서명한 복원 보고(OSC 7577)와 `hc label`의 `ccam.account`로만 알리고 상태(OSC 7501)는 보내지 않는다. `--pane` 작업자는 `hc run --bg --no-notify`로 연 도우미 터미널이며, ccam은 자기가 연 터미널만 다루고 사용자의 herdr-core를 멈추거나 재시작하지 않는다
- `auto = false`(config.toml의 `skip_auto`)는 계정을 모든 자동 선택(next, pick, agent, --fallback, auto_switch가 옮길 곳, 대시보드 `n`)에서 뺀다. 이름으로 여는 것과 `/ccam:switch <이름>`은 되고, 그 계정의 세션이 한도에서 옮겨 가는 것도 막지 않는다
- `ccam desktop`은 설치된 Claude Desktop을 `<data>/desktop/<계정>`(`--user-data-dir`)으로 띄운다. 앱의 원래 데이터 폴더와 로그인은 읽지도 쓰지도 않고, 세션 변수를 넘기지 않으며, 창이 열렸는지 알 수 없으면 아무것도 시작·삭제·이동하지 않는다. 테스트는 `desktop.Host`를 바꿔 실제 앱을 띄우지 않는다
- 다른 컴퓨터의 사용량(`ccam usage import`)은 `<이름>.import.json`에 따로 두고, 한도 표시를 풀거나 더 새로운 이 컴퓨터의 값을 덮지 않는다. 파일 이름은 이 컴퓨터의 계정 이름으로만 만든다
- setup-token 계정(`auth = "setup-token"`)의 토큰은 저장하지 않고 실행할 때 `CLAUDE_CODE_OAUTH_TOKEN`으로만 넘긴다. 사용량을 조회하지 않으며(상태 줄과 한도 행만), 누구의 구독인지 알 수 없어 다른 조직처럼 다루고(`--cross-org`), 5시간 사용량을 알 때만 자동 선택의 후보가 된다. API 키·setup-token 세션은 `CCAM_API_ACCOUNT`로 표시하고, 그 안에서 띄우는 다른 계정과 launch 파일에는 그 키·토큰을 넘기지 않는다
- ccam이 다른 계정으로 이어 가는 대화는 옮긴 시각과 계정을 `state/moves/<세션 id>`에 적는다(`next --continue`, relay의 hop, `ccam agent`). `ccam tokens`는 이 기록으로 센다. Claude Code의 `session-owner` 행은 옮긴 뒤에도 처음 계정을 적기 때문이다
- 로그인을 복사하거나 내보내는 기능과 한도 전에 옮기는 기능은 넣지 않는다(소유자 결정, 2026-12-27)
- 대시보드는 ~/.claude·~/.claude.json에서 바뀐 것(internal/homesync, 기록 state/claude-home.json)을 물어본 뒤에만 모든 계정(항목을 공유하는 그룹, 그룹 밖 계정의 폴더)에 넣는다. ~/.claude는 읽기만 하고, 계정 쪽에서 바꾼 파일은 덮어쓰지 않으며, 실행 중인 계정의 .claude.json에는 쓰지 않는다
- 프로그램 출력(도움말, 메시지, 오류, 질문, TUI, install.sh·install.ps1)은 모두 영어다. 한글은 절대 출력하지 않는다. 코드·주석·커밋도 영어. internal/e2e/english_test.go의 TestSourceHasNoHangul(cmd/·internal/의 테스트 외 Go 소스와 install.sh·install.ps1·scripts/*.sh에 한글 금지, 이스케이프 포함)과 TestOutputHasNoHangul(빌드한 바이너리의 모든 도움말과 주요 명령 출력 검사)이 강제한다

## 명령
- 빌드: go build ./cmd/ccam
- 테스트: go test ./...  (internal/e2e는 실제 바이너리를 빌드해 fake claude로 돌린다)
- Windows·Linux 테스트와 설치 확인: 이 Mac이 아니라 herdr-core에 연결된 `windows-server`·`linux-server`에서 한다(`hc exec --on <머신>`, 목록은 `hc ls --json`의 machines). 경로·파일 링크·권한·/proc처럼 운영체제마다 다른 코드를 바꾸면 그 머신에서 해당 패키지 테스트를 돌린다
  - 두 머신에는 Go가 없다. 테스트를 교차 컴파일해(`GOOS=windows GOARCH=amd64 go test -c`, Linux는 `GOOS=linux`) `hc file write --on <머신> <경로> < 파일`로 보낸다. 한 번에 8 MB까지라 넘으면 `split -b 7m`으로 나눠 보내고 `copy /b`(Windows)·`cat`(Linux)으로 이은 뒤 sha256을 비교한다
  - 테스트는 패키지 폴더 기준으로 testdata/를 읽는다. 패키지의 testdata/를 함께 보내 그 폴더에서 실행한다(빠뜨리면 usage 테스트가 HTTP 404로 실패한다). e2e는 scripts/windows-test.sh처럼 ccam·fakeclaude·releases와 저장소 사본을 `CCAM_E2E_BIN`·`CCAM_E2E_FAKE`·`CCAM_E2E_ROOT`·`CCAM_E2E_RELEASES`로 넘긴다
  - windows-server는 cmd(cp949)이고 관리자가 아니다. 테스트 실행 파일은 전체 경로로 `cmd /c "<경로>\x.test.exe -test.timeout=9m"`처럼 부른다(PowerShell은 `-test.timeout`을 점에서 자른다). `hc exec --timeout`은 600초까지, 더 걸리면 `hc run --on <머신> --bg`와 `hc wait`. 끝나면 보낸 폴더를 지운다
- WSL이 있는 컴퓨터에서는 scripts/windows-test.sh  (교차 컴파일한 테스트를 Windows 호스트에서 실행)
- 린트: golangci-lint run
- 벤치마크: go test -bench=. -benchmem ./...
- 실행 경로 측정: scripts/perf-check.sh (hyperfine), 회귀 비교: scripts/bench-compare.sh <base>
- GitHub Actions는 쓰지 않는다(2026-12-14 삭제). 검사·릴리스·배포는 모두 이 컴퓨터에서 한다
  - push 전: scripts/ci.sh (vet, Linux·Windows용 vet, go test -race, golangci-lint, perf-check)
  - 릴리스: scripts/release.sh vX.Y.Z [노트.md]  (main이 origin/main과 같을 때. ci.sh → 태그 push → goreleaser → install.sh로 설치 확인 → scripts/homebrew.sh로 Homebrew 탭(jhyunwoo/homebrew-tap) 갱신. 노트 파일은 커밋 목록 위에 붙는다)
  - 사이트: scripts/site.sh  (빌드, pnpm check, 단위 테스트, wrangler 배포. --full은 브라우저 테스트와 Lighthouse, --no-deploy는 검사만). 사이트 버전 표시는 릴리스 뒤 site/lib/jsonld.ts의 VERSION을 올리고 커밋·push한 다음 배포한다(changelog는 빌드가 GitHub Releases에서 만든다)

## 성능 규칙 (docs/PLAN.md의 성능 설계)
- ccam <이름> 실행 경로는 10 ms 이하. 이 경로에서는 cobra·bubbletea·lipgloss·net/http를 쓰지 않는다
- 패키지 init()에서 파일·터미널·네트워크에 접근하지 않는다. 의존성 추가 후 TestPackageInitIsCheap 확인 (huh는 이 이유로 뺐다)
- 실행 경로에서 읽는 파일은 config.toml 하나, 링크 확인은 lstat만
- claude 실행은 항상 syscall.Exec, 후처리는 다음 실행 때. 예외는 exec이 없는 Windows, --fallback(-p 재시도), relay = true이거나 auto_switch = true(Linux·macOS, relay를 함께 켬)인 대화형 세션, 그리고 `ccam agent --in-pane`(herdr pane·Herdr 앱 도우미 터미널 작업자, Linux·macOS)뿐이다. 앞의 셋은 launcher.Plan.Run으로 자식 프로세스를 띄우고 종료 코드를 그대로 돌려주며, relay의 hop(`ccam next --continue --note <메모>`)은 Linux·macOS에서는 같은 PID의 exec 사슬, Windows에서는 기다리는 자식 프로세스다. `--in-pane`도 claude를 자식으로 띄우고(Plan.Run) 부른 `ccam agent`가 사라지면 끝낸다
- .claude.json은 통째로 파싱하지 않는다 (profile.TopLevelValue 스캐너)
- 네트워크 호출은 병렬 + 제한 시간 + 캐시
- 실행 경로나 사용량 조회를 바꾸면 benchstat 결과를 커밋 메시지에 남긴다

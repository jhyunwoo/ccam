# 대시보드 MCP 로그인 탭 구현 계획

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 대시보드에 `Sign-ins` 탭을 추가한다. 모든 계정에서 로그인이 필요한 MCP 서버를 찾고, 그 로그인 링크를 한꺼번에 띄우고, 만료되면 자동으로 새로 만들고, 원격에서는 붙여넣은 콜백 URL로 끝낸다.

**Architecture:**
- 새 패키지 `internal/signin`이 실제 일을 한다.
  - Claude Code 출력 파싱(`mcp list`, `mcp login`)
  - 콜백 URL 확인과 전달(`internal/cli/login.go`에서 옮김)
  - PTY로 `claude mcp login --no-browser` 띄우기
  - 동시 실행 수, 자동 갱신, 완료 감지를 맡는 `Manager`
- `internal/tui`는 `Backend`를 통해서만 이를 쓰고, 탭 화면과 키만 다룬다.
- `internal/cli`의 `backend`가 계정 폴더, claude 경로, 환경을 연결한다. `runHome`이 대시보드마다 `Manager`를 만들고, 끝나면 닫는다.

**Tech Stack:** Go 1.26, Bubble Tea v2(`charm.land/bubbletea/v2`), `github.com/charmbracelet/x/xpty` v0.1.4(Unix pty + Windows ConPTY), 기존 `testdata/fakeclaude`.

**Spec:** `docs/superpowers/specs/2026-12-01-mcp-signins-design.md`

## Global Constraints

- 브랜치 `feat/mcp-signins`(이미 있음, 설계 문서 커밋됨). 태스크마다 커밋한다. 푸시와 PR은 마지막에 소유자에게 묻는다.
- 코드, 주석, 커밋, 프로그램 출력은 모두 영어다. `internal/e2e/english_test.go`가 강제한다.
- `ccam <이름>` 실행 경로에는 아무것도 추가하지 않는다. `internal/signin`은 `internal/cli`의 대시보드 코드와 `internal/tui`에서만 쓴다. 의존성을 추가하면 `go test ./internal/e2e -run TestPackageInitIsCheap`를 통과시킨다.
- 패키지 `init()`에서 파일·터미널·네트워크에 접근하지 않는다.
- 개발과 테스트 중에 사용자의 실제 계정 폴더(`~/.local/share/ccam`, `~/.claude`)로 `claude mcp list`나 `claude mcp login`을 실행하지 않는다. 이 명령들은 needs-auth 캐시와 `mcpOAuth`에 쓰고, `login`은 기존 토큰을 폐기한다. 실제 확인은 Task 10에서 소유자가 직접 한다.
- 스펙에서 정한 값:
  - 한 번에 띄우는 로그인 수 `6`
  - Claude Code의 로그인 대기 `5 * time.Minute`
  - 계정당 확인 제한 `60 * time.Second`
  - 탭 이름 `Sign-ins`, 탭 위치는 Extensions 다음·Health 앞
  - 탭 설명 `MCP servers each account still has to sign in to; open the links to sign in.`
- 실행하는 명령은 정확히 `claude mcp list`와 `claude mcp login <server> --no-browser`다. 환경은 `launcher.ProfileEnv`, 작업 폴더는 대시보드를 시작한 폴더다. `--mcp-config`는 넘기지 않는다.
- 로그인이 필요하다고 확인되지 않은 서버나, 이미 토큰이 있는 서버(`mcp.SignedIn`)에는 `mcp login`을 절대 실행하지 않는다. `mcp login`이 기존 토큰을 먼저 폐기하기 때문이다.
- 검증 명령: `go build ./cmd/ccam`, `go test ./...`, `golangci-lint run`. Windows는 `scripts/windows-test.sh`.

## Review Focus

1. **이미 로그인된 서버에 로그인을 띄움.** `Want`에 넣은 서버가 그사이 다른 경로로 로그인됐을 때(확인 후 사용자가 `/mcp`로 로그인) 로그인을 띄우면 그 토큰이 사라진다. 시작 직전에 `SignedIn`을 다시 확인해야 한다. 테스트: Task 4 `TestManagerSkipsSignedIn`.
2. **잘못된 붙여넣기.** 다른 줄의 URL이나 갱신 전 링크의 URL을 붙여넣으면, 아무것도 전달하지 않고 이유를 알려줘야 한다. 테스트: Task 2 `TestMatchesLink`, Task 4 `TestManagerPasteChecksRow`.
3. **대시보드를 끝낸 뒤 남는 프로세스.** `q`, `Ctrl+C`, 계정 추가로 대시보드를 떠날 때 기다리던 `claude`가 모두 끝나야 한다. 테스트: Task 4 `TestManagerCloseKillsAll`, Task 8 e2e의 프로세스 확인.
4. **한 계정의 확인 실패.** claude가 없거나, 로그아웃됐거나, 60초를 넘긴 계정은 그 계정 줄에만 오류를 보여주고, 다른 계정은 그대로 나와야 한다. 테스트: Task 6 `TestSignInsCheckErrorPerAccount`.
5. **긴 URL과 좁은 터미널.** 화면에서는 URL을 잘라도, 링크 대상(OSC 8)과 `enter`로 여는 주소는 전체 URL이어야 한다. 테스트: Task 6 `TestSignInsLongURL`.

---

### Task 1: `mcp list`와 `mcp login` 출력 파싱

**Files:**
- Create: `internal/signin/parse.go`, `internal/signin/parse_test.go`, `internal/signin/testdata/list.txt`, `internal/signin/testdata/login-wait.txt`

**Interfaces:**
- Produces:
  - `func NeedsAuth(out []byte) []string`: `mcp list` 출력에서 로그인이 필요한 서버 이름들을 나온 순서로 돌려준다.
  - `func AuthURL(out []byte) string`: `mcp login` 출력의 첫 인증 URL. 없으면 `""`.
  - `func TimedOut(out []byte) bool`
  - `func IsConnector(out []byte) bool`
  - `func ErrorLine(out []byte) string`
  - `func IsConnectorName(server string) bool`

- [ ] **Step 1: testdata를 만든다**

`internal/signin/testdata/list.txt`는 2.1.333의 실제 출력(임시 HOME에서 받음)에 합성 줄 둘을 더한 것이다. 줄 끝은 LF이고, `✗`·`✓`·`—`·`…`는 UTF-8 그대로 둔다.

```
Checking MCP server health…

sentry: https://mcp.sentry.dev/mcp (HTTP) - ! Needs authentication
linear: https://mcp.linear.app/mcp (HTTP) - ! Needs authentication
broken: /nonexistent/bin  - ✗ Failed to connect — ENOENT: no such file or directory, posix_spawn '/nonexistent/bin'
open-docs: https://mcp.context7.com/mcp (HTTP) - ✓ Connected
plugin:sentry:sentry: https://mcp.sentry.dev/mcp (HTTP) - ! Needs authentication
claude.ai ElevenLabs (2): https://mcp.elevenlabs.io/mcp - ! Needs authentication
```

마지막 두 줄은 합성이다. 파일 맨 위에 두지 말고 `parse_test.go`의 주석에 "plugin and claude.ai rows are synthetic: name, `: `, target, ` - ` status, as the real rows"라고 적는다.

`login-wait.txt`는 실제 `--no-browser` 출력이다. OSC 8 링크를 포함한다(`ESC ] 8 ; ; URL BEL` 또는 `ESC \`, 텍스트, 닫는 `ESC ] 8 ; ; BEL`).

```
Starting authentication for "sentry"…
Visit this URL to authorize:
  \x1b]8;;https://mcp.sentry.dev/oauth/authorize?response_type=code&client_id=x&redirect_uri=http%3A%2F%2Flocalhost%3A59860%2Fcallback&state=S1\x07https://mcp.sentry.dev/oauth/authorize?response_type=code&client_id=x&redirect_uri=http%3A%2F%2Flocalhost%3A59860%2Fcallback&state=S1\x1b]8;;\x07

Waiting for authorization… (^C to cancel)
```

(`\x1b`, `\x07`는 실제 바이트로 쓴다. 테스트에서 문자열로 만들어도 된다.)

- [ ] **Step 2: 실패하는 테스트를 쓴다**

```go
func TestNeedsAuth(t *testing.T) {
	got := NeedsAuth(readTestdata(t, "list.txt"))
	want := []string{"sentry", "linear", "plugin:sentry:sentry", "claude.ai ElevenLabs (2)"}
	// slices.Equal(got, want)
}
func TestNeedsAuthIgnoresNoise(t *testing.T) {
	// "No MCP servers configured. Use `claude mcp add` to add a server." → nil
	// a line "a: b - ! Needs authentication" inside CRLF output → ["a"]
}
func TestAuthURL(t *testing.T) {
	// login-wait.txt → the OSC 8 target, starting "https://mcp.sentry.dev/oauth/authorize?" and ending "state=S1"
	// the same text with every escape sequence removed and the URL wrapped by the
	// ConPTY as "\r\n" inside it is NOT required; plain "Visit this URL to authorize:\n  https://x/y?a=1\n" → "https://x/y?a=1"
	// "Starting authentication…\n" → ""
}
func TestTimedOut(t *testing.T) {
	// `Couldn't complete authentication for "sentry": Authentication timeout` → true
	// `Couldn't complete authentication for "sentry": this isn't an interactive terminal.` → false
}
func TestIsConnector(t *testing.T) {
	// "...Once authorized on claude.ai, the connector will be available the next time you start Claude Code." → true
	// IsConnectorName("claude.ai ElevenLabs (2)") → true; IsConnectorName("plugin:sentry:sentry") → false
}
func TestErrorLine(t *testing.T) {
	// output with ANSI colour around `No MCP server named "x". Run ...` → that line without escapes
	// prefers the line starting "Couldn't complete authentication"; else the last non-empty line
}
```

- [ ] **Step 3: 실패를 확인한다.** `go test ./internal/signin/` → 정의되지 않은 이름으로 FAIL.

- [ ] **Step 4: 구현한다**
  - `NeedsAuth`
    - `\r`를 지운 줄마다 ` - ! Needs authentication`으로 끝나는지 본다.
    - 이름은 첫 `": "` 앞의 문자열이다. 플러그인 이름에는 `:`가 있지만 `": "`는 없다.
  - `AuthURL`
    - 먼저 OSC 8 대상 중 `http`로 시작하는 첫 값을 쓴다.
    - 없으면 `ansi.Strip`(`github.com/charmbracelet/x/ansi`)한 텍스트에서 `http://`나 `https://`로 시작하는 첫 공백 구분 토큰을 쓴다.
  - `TimedOut`: `Authentication timeout`을 포함하는지.
  - `IsConnector`: `Once authorized on claude.ai`를 포함하는지.
  - `IsConnectorName`: 이름이 `claude.ai `로 시작하는지.

- [ ] **Step 5: 통과를 확인한다.** `go test ./internal/signin/` → PASS.

- [ ] **Step 6: 커밋한다.** `feat(signin): parse claude mcp list and mcp login output`

### Task 2: 콜백 URL 확인과 전달을 `signin`으로 옮기기

**Files:**
- Create: `internal/signin/callback.go`, `internal/signin/callback_test.go`
- Modify: `internal/cli/login.go`(`callbackURL`, `deliverCallback`를 지우고 새 함수를 부른다), 이 둘을 쓰는 `internal/cli` 테스트

**Interfaces:**
- Produces:
  - `func CallbackURL(line string) (*url.URL, bool)`: 지금의 `callbackURL`과 같다.
  - `func Deliver(u *url.URL) error`: 지금의 `deliverCallback`과 같고, 오류 문구도 그대로다.
  - `func MatchesLink(cb *url.URL, authURL string) bool`: `authURL`의 `redirect_uri` 쿼리를 파싱해, 그 포트와 `cb`의 포트가 같고, `authURL`의 `state`와 `cb`의 `state`가 같을 때 true.

- [ ] **Step 1: 실패하는 테스트를 쓴다.** 기존 `internal/cli`의 `callbackURL`·`deliverCallback` 테스트를 `callback_test.go`로 옮기고, 이름을 새 함수로 바꾼다. 그리고 다음을 더한다.

```go
func TestMatchesLink(t *testing.T) {
	link := "https://a/authorize?redirect_uri=http%3A%2F%2Flocalhost%3A59860%2Fcallback&state=S1"
	// http://localhost:59860/callback?code=c&state=S1 → true
	// http://localhost:59861/callback?code=c&state=S1 → false (another sign-in's port)
	// http://localhost:59860/callback?code=c&state=S0 → false (the link before renewal)
	// link without redirect_uri → false
}
```

- [ ] **Step 2: 실패를 확인한다.** `go test ./internal/signin/ -run 'Callback|Deliver|Matches'` → FAIL.
- [ ] **Step 3: 옮기고 `MatchesLink`를 구현한다.** `internal/cli/login.go`는 `signin.CallbackURL`과 `signin.Deliver`를 부른다.
- [ ] **Step 4: 통과를 확인한다.** `go test ./internal/signin/ ./internal/cli/` → PASS.
- [ ] **Step 5: 커밋한다.** `refactor: move the callback paste of ccam login to internal/signin`

### Task 3: PTY로 띄우기

**Files:**
- Create: `internal/signin/pty.go`, `internal/signin/pty_unix.go`(`//go:build !windows`), `internal/signin/pty_windows.go`, `internal/signin/pty_test.go`
- Modify: `go.mod`, `go.sum`(`github.com/charmbracelet/x/xpty v0.1.4`)

**Interfaces:**
- Produces:
  - `type Proc interface { Output() io.Reader; Wait() error }`
    - `Output`은 프로세스의 stdout과 stderr를 섞어 내보낸다(Windows는 ConPTY 출력). 프로세스가 끝나면 EOF가 된다.
    - `Wait`는 종료 코드를 `*exec.ExitError`로 돌려준다.
  - `func StartPTY(ctx context.Context, c *exec.Cmd) (Proc, error)`: `c`는 `launcher.ClaudeCommand`가 만든 것이다. `ctx`가 끝나면 프로세스를 죽이고 회수한다.

- [ ] **Step 1: 실패하는 테스트를 쓴다.** 테스트 바이너리 자신을 도우미 프로세스로 쓴다(`os.Args[0]` + `-test.run=TestHelperProcess` + 환경 변수 `SIGNIN_HELPER=1`). 도우미는 `term.IsTerminal(os.Stdin.Fd())`(`github.com/charmbracelet/x/term`) 결과를 `stdin-tty=true|false`로 출력하고, `SIGNIN_HELPER_SLEEP`이 있으면 그만큼 잔 뒤 종료 코드 3으로 끝난다.

```go
func TestStartPTYGivesTerminalStdin(t *testing.T) // Output contains "stdin-tty=true"; Wait → ExitError code 3
func TestStartPTYCancelKills(t *testing.T)        // SIGNIN_HELPER_SLEEP=1m; cancel ctx; Wait returns within 5s
```

- [ ] **Step 2: 실패를 확인한다.** `go test ./internal/signin/ -run StartPTY` → FAIL.
- [ ] **Step 3: 구현한다.**
  - Unix: `xpty.NewUnixPty(4096, 24)`.
    - `c.Stdin = pty.Slave()`. stdout과 stderr는 `os.Pipe()`의 쓰기 끝 하나에 묶는다. stdout을 TTY로 두지 않아야 붙여넣기 프롬프트가 뜨지 않는다(스펙 3절).
    - `c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Setctty: true, Setsid: true}`. `Setpgid`와 `Setsid`를 함께 쓸 수 없으면 `Setsid`와 `Setctty`만 둔다. 종료는 `syscall.Kill(-pid, SIGKILL)`로 그룹 전체를 끝낸다.
    - 시작한 뒤 slave와 쓰기 끝을 닫는다. master는 `Wait`가 끝난 뒤 닫는다.
  - Windows: `xpty.NewConPty(4096, 24)`, `pty.Start(c)`. 출력은 pty에서 읽고, 기다리기는 `xpty.WaitProcess(ctx, c)`로 한다. 폭 4096은 URL이 줄바꿈되지 않게 하려는 것이다.
- [ ] **Step 4: 통과를 확인한다.** `go test ./internal/signin/` → PASS. 그다음 `go test ./internal/e2e -run TestPackageInitIsCheap` → PASS.
- [ ] **Step 5: 커밋한다.** `feat(signin): start claude with its stdin on a pseudo-terminal`

### Task 4: `Manager`(동시 실행 수, 자동 갱신, 완료, 붙여넣기)

**Files:**
- Create: `internal/signin/manager.go`, `internal/signin/manager_test.go`

**Interfaces:**
- Consumes: Task 1의 파싱 함수, Task 2의 `CallbackURL`/`MatchesLink`/`Deliver`, Task 3의 `Proc`.
- Produces:

```go
const (
	MaxRunning = 6
	LoginWait  = 5 * time.Minute // how long claude mcp login waits for the browser
)

type Key struct{ Account, Server string }

type Kind int
const (
	Queued    Kind = iota // waits for one of the MaxRunning places
	Starting              // claude started, no link yet
	Waiting               // URL set; Expires is when claude gives up and the link is renewed
	Connector             // a claude.ai connector's link; ccam cannot see it finish
	SignedIn
	Failed                // Err is the first error line
	Skipped
)

type Event struct {
	Key
	Kind    Kind
	URL     string
	Expires time.Time
	Err     string
}

// Launch starts `claude mcp login <k.Server> --no-browser` as k.Account.
type Launch func(ctx context.Context, k Key) (Proc, error)

func NewManager(launch Launch, signedIn func(account string) map[string]bool) *Manager
func (m *Manager) Want(keys []Key)                // start what is missing (queued past MaxRunning); stop the rest
func (m *Manager) Skip(k Key)                     // stop k, free its place, emit Skipped
func (m *Manager) Paste(k Key, line string) error // check and deliver a pasted redirect URL to k's login
func (m *Manager) Events() <-chan Event           // closed by Close
func (m *Manager) Close()                         // kill every login, wait for them, close Events
```

- [ ] **Step 1: 실패하는 테스트를 쓴다.** 가짜 `Launch`는 `io.Pipe`로 출력을 흉내 내는 `Proc`를 돌려준다. 테스트가 그 출력에 쓰고, 언제 끝날지와 종료 코드를 정한다. 시계는 `m.now`(기본 `time.Now`) 필드로 바꾼다. 테스트마다 이벤트를 모아 확인한다.

```go
func TestManagerLimitsRunning(t *testing.T)      // Want 8 keys → 6 launches; 2 Queued; one exits signed in → 7th launches
func TestManagerWaitingHasURLAndExpiry(t *testing.T) // output login-wait.txt → Waiting with URL ...state=S1, Expires = start + LoginWait
func TestManagerRenewsOnTimeout(t *testing.T)    // exit 1 with "Authentication timeout" → launched again for the same key, new Waiting, no Failed
func TestManagerNoRenewOnOtherError(t *testing.T) // exit 1 with "No MCP server named" → Failed with that line, not launched again
func TestManagerSignedInByToken(t *testing.T)    // exit 0 and signedIn says yes → SignedIn; exit 0 and signedIn says no → Failed
func TestManagerSkipsSignedIn(t *testing.T)      // signedIn says yes before start → SignedIn, Launch never called
func TestManagerConnector(t *testing.T)          // output with "Once authorized on claude.ai" + URL, exit 0 → Connector with URL; its place is free at once; no renewal
func TestManagerWantStopsOthers(t *testing.T)    // Want{a,b} then Want{a} → b's ctx cancelled; a not launched twice
func TestManagerPasteChecksRow(t *testing.T)     // Paste for a Waiting key with a URL of another port → error, nothing delivered; not a callback URL → error; key not Waiting → error
func TestManagerCloseKillsAll(t *testing.T)      // Close cancels every launch ctx, returns after all Waits, Events closed
func TestManagerEventsNeverBlock(t *testing.T)   // nobody reads Events; 20 keys finish; Close returns
```

`Paste`가 실제로 전달하는 경로는 `httptest.Server`를 `127.0.0.1`에 띄워서 시험한다. 그 서버의 포트를 `redirect_uri`에 넣은 가짜 출력을 쓰고, 요청이 그 서버에 도착하는지 본다.

- [ ] **Step 2: 실패를 확인한다.** `go test ./internal/signin/ -run Manager` → FAIL.
- [ ] **Step 3: 구현한다.**
  - 키마다 고루틴이 하나 돈다.
    1. 출력을 읽는다.
    2. `AuthURL`이 처음 나오면 `Waiting` 또는 `Connector`를 보낸다.
    3. 끝나면 판정한다(스펙 5.3). 순서는 다음과 같다.
       - `signedIn`에서 토큰이 있으면 `SignedIn`
       - 커넥터면 이미 보낸 `Connector`로 끝
       - `TimedOut`이면 같은 자리에서 다시 시작
       - 그 밖에는 `Failed`(`ErrorLine`)
  - 시작 직전마다 `signedIn`을 확인한다. 자동 갱신 때도 확인한다.
  - 이벤트는 내부 무제한 큐를 거쳐 보낸다. 받는 쪽이 없어도 Manager가 막히지 않아야 한다.
- [ ] **Step 4: 통과를 확인한다.** `go test -race ./internal/signin/` → PASS.
- [ ] **Step 5: 커밋한다.** `feat(signin): run every sign-in at once, renew expired links`

### Task 5: fakeclaude에 `mcp list`와 `mcp login` 흉내 넣기

**Files:**
- Modify: `testdata/fakeclaude/main.go`

**Interfaces:**
- Produces(e2e에서 쓰는 환경 변수):
  - `FAKE_MCP_DIR/<계정>.list`: `mcp list`가 그대로 출력할 내용. 없으면 `No MCP servers configured. Use \`claude mcp add\` to add a server.`를 출력한다.
  - `mcp login <server> --no-browser`
    - stdin이 터미널이 아니면 실제처럼 `Couldn't complete authentication for "<server>": this isn't an interactive terminal. ...`를 stderr에 쓰고 1로 끝난다.
    - 터미널이면 `127.0.0.1:0`에서 듣는 HTTP 서버를 띄우고, `login-wait.txt` 형식으로 출력한다. `redirect_uri`는 그 포트, `state`는 무작위 값이다.
    - 서버가 `/callback?code=…&state=<같은 값>`을 받으면, 그 계정 `.credentials.json`의 `mcpOAuth`에 `"<server>|0000000000000000": {"accessToken":"t"}`를 더하고 0으로 끝난다.
    - `FAKE_MCP_LOGIN_WAIT`(기본 `5m`)이 지나면 `Couldn't complete authentication for "<server>": Authentication timeout`을 쓰고 1로 끝난다.
    - 이름이 `claude.ai `로 시작하면 `https://claude.ai/fake-connector` 링크와 `Once authorized on claude.ai, the connector will be available the next time you start Claude Code.`를 출력하고 0으로 끝난다.

- [ ] **Step 1: 구현한다.** stdin이 터미널인지는 `golang.org/x/term`이 아니라 이미 쓰는 `github.com/charmbracelet/x/term`으로 확인한다.
- [ ] **Step 2: 빌드를 확인한다.** `go build ./testdata/fakeclaude && go vet ./testdata/fakeclaude` → 성공.
- [ ] **Step 3: 커밋한다.** `test: fake claude answers mcp list and mcp login`

(이 동작은 Task 8의 e2e가 시험한다.)

### Task 6: `Sign-ins` 탭(tui)

**Files:**
- Create: `internal/tui/signinstab.go`, `internal/tui/signinstab_test.go`
- Modify:
  - `internal/tui/dash.go`: 탭 상수, `tabNames`, `tabAbout`, `cursor`·`loaded`를 `[7]`로, `openTab`, `rowCount`, `loading`, `key`, `body`, `keysLine`, `helpView`, `Update`
  - `internal/tui/dash_test.go`: 가짜 Backend에 새 메서드를 더한다

**Interfaces:**
- Consumes: `signin.Key`, `signin.Event`, `signin.Kind`, `signin.IsConnectorName`
- Produces(`Backend`에 추가):

```go
// SignInCheck runs `claude mcp list` as account (60 s at most).
SignInCheck(account string) SignInFound
// SignInWant, SignInSkip, SignInPaste and SignInEvents are signin.Manager's.
SignInWant(keys []signin.Key)
SignInSkip(k signin.Key)
SignInPaste(k signin.Key, line string) error
SignInEvents() <-chan signin.Event
// OpenURL opens url in the browser.
OpenURL(url string) error
// Remote reports an SSH session (SSH_CONNECTION is set).
Remote() bool
```

```go
type SignInFound struct {
	Account, Email, UUID string // UUID: oauthAccount.accountUuid, "" when unknown
	Servers              []string
	Err                  error
}
```

- [ ] **Step 1: 실패하는 테스트를 쓴다.** 가짜 Backend의 `SignInEvents`는 테스트가 쓰는 채널을 돌려준다.

```go
func TestSignInsTabPlace(t *testing.T)         // tabNames == {"Accounts","Agents","Groups","Folders","Extensions","Sign-ins","Health"}
func TestSignInsChecksEveryAccount(t *testing.T) // opening the tab calls SignInCheck once per account, then SignInWant with every (account, server)
func TestSignInsMergesConnectors(t *testing.T) // c1 and c2 share UUID "u1", both list "claude.ai X" → one key {c1,"claude.ai X"}; c3 with UUID "u2" keeps its own
func TestSignInsRowsFollowEvents(t *testing.T) // Waiting → row shows the URL and "waiting 4:59" (clock 1 s after start); SignedIn → "✓ signed in"; Failed → "✗ <err>"; Queued → "queued"
func TestSignInsCheckErrorPerAccount(t *testing.T) // c2's check has Err → a row "c2  could not check: <err>"; c1's servers still listed
func TestSignInsLongURL(t *testing.T)          // width 60, a 400-char URL: the line fits in 60 cells (ansi.StringWidth) and the OSC 8 target is the full URL; enter → OpenURL(full URL)
func TestSignInsOpenAll(t *testing.T)          // o → a confirm dialog "Open 2 sign-in links in the browser?"; yes → OpenURL for each Waiting row, none for Connector rows
func TestSignInsPaste(t *testing.T)            // p on a Waiting row → input dialog; enter → SignInPaste(key, text); its error shows as an error notice
func TestSignInsSkip(t *testing.T)             // x → SignInSkip(key)
func TestSignInsRecheck(t *testing.T)          // r → SignInCheck again for each account, then SignInWant with the new set
func TestSignInsNothingToDo(t *testing.T)      // every check returns no servers → "Every account is signed in to every MCP server it loads."
func TestSignInsRemoteHint(t *testing.T)       // Remote() true → "On a remote machine, press p and paste the address from the browser after approving."
func TestSignInsConnectorRow(t *testing.T)     // a Connector row shows "sign in to claude.ai as <email> first"
```

- [ ] **Step 2: 실패를 확인한다.** `go test ./internal/tui/ -run SignIns` → FAIL.
- [ ] **Step 3: 구현한다.**
  - 탭 상태는 `signinsTab` 구조체에 둔다. 계정별 확인 결과와 `map[signin.Key]signin.Event`를 담는다.
  - 탭을 처음 열 때 다음을 한다.
    - 계정마다 `SignInCheck`를 `tea.Cmd`로 동시에 부른다.
    - 이벤트 수신 cmd 하나를 시작한다. 채널에서 하나 받으면 `signInEventMsg`로 돌려주고, 처리한 뒤 다시 기다린다. 채널이 닫히면 멈춘다.
  - 모든 확인이 끝나면 키를 모아 `SignInWant`를 부른다. 이때 커넥터는 UUID별로 합친다.
  - 줄은 계정 이름 순, 그다음 서버 이름 순이다.
  - 남은 시간은 `Expires - now`를 `m:ss`로 보여준다. 1초마다 다시 그려야 하므로, `Waiting` 줄이 있는 동안만 1초 tick을 돈다.
  - 링크는 `ansi.SetHyperlink(url)` + 잘린 텍스트 + `ansi.ResetHyperlink()`로 그린다.
  - 키
    - `enter`: 링크 열기
    - `o`: 모두 열기(확인 대화)
    - `p`: 붙여넣기(`newInputDialog`, 제목 `Paste the address from the browser`)
    - `x`: 건너뛰기
    - `↑`/`↓`: 이동
  - 전역 `r`은 이 탭의 `loaded`도 지워 다시 확인하게 한다.
  - `keysLine`: `enter open link · o open all · p paste redirect URL · x skip · r check again`
  - `helpView`에도 같은 키를 넣는다.
- [ ] **Step 4: 통과를 확인한다.** `go test ./internal/tui/` → PASS(기존 탭 테스트 포함).
- [ ] **Step 5: 커밋한다.** `feat(tui): Sign-ins tab lists every account's MCP sign-ins with their links`

### Task 7: cli 연결(Backend 구현, 브라우저 열기, Manager 수명)

**Files:**
- Create: `internal/signin/open.go`(`func OpenURL(url string) error`), `internal/cli/signins.go`, `internal/cli/signins_test.go`
- Modify: `internal/cli/home.go`(`backend`에 필드 `signins *signin.Manager`; `runHome`에서 대시보드마다 만들고 `prog.Run` 뒤에 `Close`)

**Interfaces:**
- Consumes: Task 4의 `Manager`, Task 3의 `StartPTY`, Task 6의 `Backend` 메서드와 `SignInFound`
- Produces: `backend`가 Task 6의 메서드를 모두 구현한다.

- [ ] **Step 1: 실패하는 테스트를 쓴다.** `cli` 테스트는 기존처럼 `CCAM_HOME` 임시 폴더를 쓴다. claude 대신 `internal/cli/fallback_test.go`의 `scriptClaude` 방식(셸 스크립트를 `claude_bin`으로 지정, Windows에서는 건너뜀)을 쓴다. 스크립트는 받은 인자와 `CLAUDE_CONFIG_DIR`를 파일에 적고, 정해 둔 `mcp list` 출력을 낸다.

```go
func TestSignInCheckRunsMcpList(t *testing.T)  // account "work" with FAKE_MCP_DIR/work.list → Servers == NeedsAuth of it; the fake claude saw args "mcp list" and CLAUDE_CONFIG_DIR of work; Email and UUID read from .claude.json
func TestSignInCheckTimeout(t *testing.T)      // a claude that sleeps → Err after the limit (limit is a package var so the test sets 200 ms)
func TestOpenURLCommand(t *testing.T)          // openCommand("https://x") per GOOS/WSL/BROWSER (pure function), see below
```

- [ ] **Step 2: 실패를 확인한다.** `go test ./internal/cli/ -run SignIn` → FAIL.
- [ ] **Step 3: 구현한다.**
  - `SignInCheck`
    - `launcher.ResolveClaude`로 claude를 찾는다.
    - `launcher.ClaudeCommand(ctx, bin, "mcp", "list")`, 환경은 `launcher.ProfileEnv(..., profile.Dir(...), name)`, 작업 폴더는 `os.Getwd()`다.
    - `WaitDelay`는 `asAccount`와 같다.
    - 출력을 `signin.NeedsAuth`로 파싱한다.
    - 이메일과 UUID는 `profile.ReadIdentity`에서 읽는다.
  - `Launch`
    - `ClaudeCommand(context.Background(), bin, "mcp", "login", server, "--no-browser")`를 쓴다. 죽이기는 `StartPTY`의 ctx가 한다.
    - 환경은 위와 같다.
  - `signedIn`은 `mcp.SignedIn(profile.Dir(...), e.paths.Home)`이다.
  - `OpenURL`: 순수 함수 `openCommand(goos, url string, getenv func(string) string, wsl bool) []string`로 명령을 고른 뒤 실행한다.
    - `$BROWSER`가 있으면 그것을 쓴다.
    - macOS는 `open`
    - Windows는 `rundll32 url.dll,FileProtocolHandler`
    - WSL(`/proc/sys/kernel/osrelease`에 `microsoft`)은 `wslview`가 있으면 그것, 없으면 `rundll32.exe url.dll,FileProtocolHandler`
    - 그 밖은 `xdg-open`
    - 기다리지 않고 시작만 한다(`Start`, 고루틴에서 `Wait`).
  - `Remote`: `os.Getenv("SSH_CONNECTION") != ""`.
  - `runHome`: `renew`처럼 반복마다 `signin.NewManager(...)`를 만들어 `backend`에 넣는다. `prog.Run()` 뒤 `renew.end()` 옆에서 `Close()`한다.
- [ ] **Step 4: 통과를 확인한다.** `go test ./internal/cli/ ./internal/signin/` → PASS. `go build ./cmd/ccam` → 성공.
- [ ] **Step 5: 커밋한다.** `feat: dashboard backend runs the sign-ins of every account`

### Task 8: e2e(대시보드에서 끝까지)

**Files:**
- Create: `internal/e2e/signins_test.go`

- [ ] **Step 1: 테스트를 쓴다.** `dashboard_test.go`의 `h.startTerminal` 방식을 따른다. Linux·macOS만 돌고 Windows는 건너뛴다(터미널 도우미가 없다).

```go
// TestSignInsTabEndToEnd:
//  1. accounts work and personal; FAKE_MCP_DIR/work.list has "linear: https://x (HTTP) - ! Needs authentication",
//     personal.list has none
//  2. start the dashboard, press → until "Sign-ins" is the current tab
//  3. wait for a row "work  linear" with a link; read the redirect_uri port and state from the screen's OSC 8 target
//  4. press p, type "http://localhost:<port>/callback?code=c&state=<state>", enter
//  5. the row shows "✓ signed in"; work's .credentials.json has "linear|0000000000000000"
//  6. press q; within 5 s no fakeclaude process with "mcp login" remains (pgrep -f on Linux, ps on macOS)
// TestSignInsRenewsLink: FAKE_MCP_LOGIN_WAIT=1s → the row's link changes (another state) and no "✗" shows
```

- [ ] **Step 2: 실행한다.** `go test ./internal/e2e/ -run SignIns -v` → PASS. 실패하면 Task 4~7로 돌아가 고친다.
- [ ] **Step 3: 영어 검사를 확인한다.** `go test ./internal/e2e/ -run 'Hangul|English'` → PASS.
- [ ] **Step 4: 전체를 확인한다.** `go test ./... && golangci-lint run` → PASS, 경고 0. `scripts/windows-test.sh` → PASS(Windows 호스트가 없으면 그 사실을 기록한다).
- [ ] **Step 5: 커밋한다.** `test(e2e): sign in from the dashboard's Sign-ins tab`

### Task 9: 문서

**Files:**
- Modify:
  - `docs/claude-layout.md`(MCP 절 "Scopes, subcommands and sign-ins" 끝)
  - `site/content/en/features/dashboard.md`
  - README의 대시보드 탭 목록(`README.md`, 그리고 탭을 나열하는 다른 언어 README가 있으면 함께)
  - `site/content/<29개 언어>/features/dashboard.md`(번역 에이전트)

- [ ] **Step 1: `docs/claude-layout.md`에 스펙 3절의 확인 결과를 영어로 적는다.** 다음을 넣는다.
  - `mcp list`의 상태 줄 형식
  - `mcp login`의 출력과 5분 대기
  - stdin TTY 요구
  - `--no-browser`
  - 콜백 포트 선택과 동시 실행
  - 시작할 때 기존 토큰을 폐기한다는 것
  - 커넥터 동작
  - `--mcp-config` 서버를 보지 못한다는 것

  날짜는 2.1.333, 2026-12-01이다.
- [ ] **Step 2: 영어 사이트 문서를 고친다.**
  - `dashboard.md`의 탭 줄 예시(14행, 102행)에 `Sign-ins`를 넣는다.
  - 탭 표에 한 줄을 더한다.
  - `## The Sign-ins tab` 절을 새로 쓴다. 다음을 다룬다.
    - 무엇을 찾는지(`claude mcp list` 기준; `mcp_strategy = "flag"`의 그룹 서버는 빠짐)
    - 링크와 자동 갱신(5분)
    - 원격에서 `p`로 붙여넣기
    - 커넥터 줄
    - 한 번에 6개
    - 이미 로그인된 서버는 건드리지 않음
  - `updated:`를 고친다. 그리고 `site/` 규칙(`scripts/i18n-check.ts`, 문체 규칙, 메모리의 번역 절차)을 따른다.
- [ ] **Step 3: 번역한다.** 29개 언어는 `translate-<locale>` 에이전트로 옮긴다. 언어마다 임시 폴더를 따로 쓰고, `node scripts/i18n-check.ts --strict`가 통과해야 한다.
- [ ] **Step 4: 사이트를 확인한다.** `cd site && pnpm build && pnpm check` → PASS.
- [ ] **Step 5: 커밋한다.** `docs: the dashboard's Sign-ins tab` (번역은 `docs(site): Sign-ins tab in every language`로 따로 커밋해도 된다)

### Task 10: 소유자와 실제 확인

- [ ] **Step 1: 빌드하고 소유자에게 확인을 부탁한다.** `go build -o /tmp/ccam-signins ./cmd/ccam`로 빌드한 뒤, 소유자에게 다음을 부탁한다.
  - 이 바이너리로 대시보드를 열고 `Sign-ins` 탭을 본다.
  - 실제 링크 하나를 승인한다. 로컬 하나, 가능하면 SSH 원격에서 `p`로 하나.
- [ ] **Step 2: 확인할 것.**
  - 성공한 `claude mcp login`이 어떻게 끝나는지(종료 코드와 출력)
  - 줄이 `✓ signed in`으로 바뀌는지
  - 그 계정의 세션에서 `/mcp`가 그 서버를 connected로 보여주는지

  결과를 `docs/claude-layout.md`에 한 줄로 더한다.
- [ ] **Step 3: 마무리한다.** 소유자에게 푸시와 PR 여부를 묻는다.

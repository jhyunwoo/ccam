# 대시보드에서 모든 계정의 MCP 로그인을 한 번에: 설계

작성 2026-12-01. 대상: `internal/tui`(새 탭), `internal/mcp` 또는 새 패키지(확인·로그인 실행), `internal/cli`(Backend 구현), `docs/claude-layout.md`, `site/content/en/features/dashboard.md`와 번역.

## 1. 의도

MCP 서버의 OAuth 로그인은 계정마다 따로 저장된다(`.credentials.json`의 `mcpOAuth`). 그래서 계정이 다섯 개면 서버 하나에 다섯 번 로그인해야 한다. 지금은 계정마다 세션을 열고 `/mcp`에서 서버를 하나씩 골라 로그인한다. 소유자는 이게 귀찮다고 했다.

원하는 것: ccam 대시보드 한 화면에서 **모든 계정의 로그인 안 된 MCP 서버**를 보고, **로그인 링크를 한꺼번에** 받아 차례로 눌러 끝낸다. 링크가 만료되면 ccam이 **자동으로 새 링크**로 바꾼다(2026-12-01 소유자 추가 요청).

성공 기준: 대시보드에서 새 탭을 열면 몇 초 안에 (계정, 서버) 목록과 링크가 나온다. 같은 컴퓨터에서는 링크를 브라우저에서 승인하기만 하면 그 줄이 완료로 바뀐다. 원격에서는 승인 뒤 주소창 URL을 한 번 붙여넣으면 완료된다. 5분 넘게 두어도 링크는 계속 유효하다.

## 2. 목표, 비목표, 피해야 할 결과

목표

- 로그인이 필요한 서버를 **전부** 찾는다. 다른 계정이 로그인했는지와 상관없다(소유자 선택: 2번, `claude mcp list` 수준의 실제 확인).
- 찾은 (계정, 서버)마다 로그인 링크를 동시에 만들어 한 화면에 보여준다(소유자 선택: A).
- 링크를 승인하면 ccam이 자동으로 완료를 알아챈다.
- 링크가 만료되면 새 링크로 자동 교체한다.
- SSH로 접속한 원격 서버에서도 쓸 수 있다(2026-12-01 소유자 답변). 브라우저가 ccam과 다른 컴퓨터에 있을 때는 브라우저 주소창의 URL을 붙여넣어 끝낸다.

비목표

- ccam이 OAuth를 직접 구현하지 않는다. 로그인은 Claude Code의 `claude mcp login`이 하고, 토큰도 Claude Code가 저장한다.
- 이미 로그인된 서버의 재로그인이나 로그아웃은 하지 않는다.
- 같은 기능의 CLI 명령(`ccam mcp login` 등)은 이번에 만들지 않는다. 대시보드만 만든다.
- **그룹이 공유한 서버(`mcp_strategy = "flag"`로 `--mcp-config`에만 있는 서버)는 이번에 다루지 않는다.** `claude mcp list`와 `mcp login` 모두 이 서버를 보지 못한다. 다루려면 401 요청으로 직접 확인하고, 로그인하는 동안 `.claude.json`에 임시 항목을 넣어야 한다. 이는 "flag는 `.claude.json`을 건드리지 않는다"는 결정과 어긋나고 검증되지 않은 가정에 기대므로 뺀다. 2026-12-01 기준으로 소유자의 그룹 서버(`context7`은 헤더 인증, `dokploy-mcp`는 stdio)는 해당 사항이 없다. `mcp_strategy = "sync"`이면 그룹 서버가 `.claude.json`에 있으므로 이 기능이 다룬다.
- 다른 계정의 로그인 토큰을 복사하지 않는다(refresh token이 회전해서 한 곳에서만 쓸 수 있다. `docs/claude-layout.md`).

피해야 할 결과

- **로그인된 서버의 토큰을 지우는 것.** `claude mcp login`은 시작할 때 그 서버의 기존 토큰을 먼저 폐기한다(`revokeServerTokens`, 2.1.333). 그래서 "로그인 필요"로 확인된 줄에만 실행해야 한다.
- 브라우저 탭 수십 개가 저절로 열리는 것.
- 대시보드를 닫은 뒤에도 `claude` 프로세스가 남는 것.
- `ccam <이름>` 실행 경로가 느려지는 것. 이 기능은 대시보드에만 있다.

## 3. 확인한 Claude Code 동작 (2.1.333, 2026-12-01)

임시 `HOME`/`CLAUDE_CONFIG_DIR`에서 `https://mcp.sentry.dev/mcp`로 실행해 보고, 바이너리의 `mcp login` 코드를 읽어 확인했다. `docs/claude-layout.md`의 MCP 절에 옮겨 적는다.

- `claude mcp list`는 서버마다 상태 줄을 출력한다. 로그인이 필요하면 `sentry: https://mcp.sentry.dev/mcp (HTTP) - ! Needs authentication` 형식이다. 이 출력은 `.claude.json`(user·local 범위), 승인된 프로젝트 `.mcp.json`, 플러그인, claude.ai 커넥터를 다룬다. `--mcp-config`로 넘긴 서버는 앞에 둬도 보지 않는다.
- `claude mcp login <이름> [--no-browser]`
  - OAuth 서버
    - "Starting authentication for …"를 출력한 뒤 인증 URL을 OSC 8 하이퍼링크로 감싸 출력한다. URL 앞 줄은 `--no-browser`이면 `Visit this URL to authorize:`, 아니면 `If the browser didn't open, visit:`다. 이어서 `Waiting for authorization… (^C to cancel)`를 출력하고 기다린다.
    - `127.0.0.1`의 콜백 포트에서 기다린다. 포트는 저장된 것을 먼저 쓰고, 사용 중이면 49152–65535(Windows는 39152–49151) 중 빈 포트를 고른다. 고정하는 환경 변수는 `MCP_OAUTH_CALLBACK_PORT`다.
    - **동시 실행 확인함**: 한 계정의 서버 둘과, 두 계정의 같은 서버를 모두 동시에 4개 띄웠다. 4개 모두 링크를 출력하고 서로 다른 포트에서 기다렸다.
      - 확인한 두 서버(Sentry, Linear)는 `client_id`가 클라이언트 메타데이터 URL(`https://claude.ai/oauth/claude-code-client-metadata`)이라서, 포트가 등록에 묶이지 않는다.
      - 동적 클라이언트 등록만 받는 서버는 등록한 `redirect_uri`의 포트가 고정될 수 있다. 그런 서버라면 한 계정의 두 서버가 같은 저장 포트를 원할 때 한쪽이 다른 포트로 바뀌어 `redirect_uri_mismatch`가 날 수 있다. 저장 포트는 서버마다 무작위라 드문 경우로 보고, 오류로 표시한 뒤 `r`로 다시 시도하게 한다(5.3).
    - `--no-browser`이면 브라우저만 열지 않고 콜백 대기는 그대로 한다(확인함).
    - **stdin만 PTY**이고 stdout·stderr는 파이프여도 정상 동작한다(확인함). stdout이 TTY가 아니면 붙여넣기 프롬프트도 뜨지 않는다.
    - **stdin이 TTY가 아니면** URL만 출력하고 곧바로 실패한다("this isn't an interactive terminal", 종료 코드 1). stdout은 TTY가 아니어도 된다.
    - stdin이 TTY이면 `Or paste the redirect URL here:` 프롬프트도 띄운다. 무시하면 된다.
    - 5분(300000 ms) 동안 콜백이 없으면 "Authentication timeout"으로 끝난다.
  - claude.ai 커넥터: claude.ai 인증 링크를 출력하고 기다리지 않고 바로 끝난다. 다음 Claude Code 시작부터 커넥터를 쓸 수 있다.
  - `Authorization` 헤더가 있는 서버: 로그인할 것이 없다고 실패한다.
  - 시작할 때 그 서버의 기존 토큰을 폐기한다.
- `--mcp-config`로만 아는 서버는 `mcp login`도 "No MCP server named …"로 거절한다. 플래그를 `mcp` 앞에 둬도 마찬가지다.
- 성공한 로그인의 종료는 직접 보지 못했다(실제 승인을 하지 않았다). 그래서 완료는 종료 코드가 아니라 토큰으로 판단한다(5.3).

## 4. 방식 (Approaches)

1. **A. 한꺼번에 띄우기(채택).** 로그인이 필요한 (계정, 서버)마다 ccam이 보이지 않는 PTY 안에서 `claude mcp login --no-browser`를 동시에 실행한다. 출력된 링크를 목록에 모으고, 콜백을 받으면 완료로 바꾼다.
   - 대가: PTY 의존성 하나, 기다리는 자식 프로세스를 관리하는 코드.
   - 소유자가 원한 "여러 링크를 한꺼번에"를 그대로 만족한다.
2. **B. 하나씩 차례로.** 목록에서 Enter를 누르면 대시보드가 비키고(`tea.ExecProcess`) 그 계정으로 `claude mcp login`을 앞에서 실행한다.
   - 의존성이 없고 단순하지만 한 번에 하나씩이다. 소유자가 A를 골랐다.
3. **C. ccam이 OAuth를 직접 구현.** 뺐다. Claude Code의 저장 형식(`mcpOAuth` 키 해시, macOS 키체인, Windows Credential Manager), 클라이언트 등록, refresh 회전까지 따라 해야 해서, 깨지면 사용자의 로그인을 망친다.

## 5. 설계

### 5.1 화면

대시보드에 탭 **`Sign-ins`**를 Extensions 다음, Health 앞에 추가한다(내 판단: Extensions는 이미 길고, 로그인은 따로 반복해서 들어오는 작업이다). `tabAbout`의 한 줄 설명은 "MCP servers each account still has to sign in to; open the links to sign in."이다.

```
 Accounts  Agents  Groups  Folders  Extensions [Sign-ins] Health
 MCP servers each account still has to sign in to; open the links to sign in.

 Checking 5 accounts…  (c3 done, c1 done)

 ACCOUNT  SERVER                     LINK
 c1       claude.ai ElevenLabs       https://claude.ai/…            opened
 c2       plugin:sentry:sentry       https://mcp.sentry.dev/oau…    waiting 3:41
 c4       plugin:sentry:sentry       https://mcp.sentry.dev/oau…    ✓ signed in
 c4       linear                     (renewing link…)
 cj       plugin:sentry:sentry       ✗ <first line of the error>

 enter open link · o open all · p paste redirect URL · r check again · esc back
```

- 링크는 OSC 8 하이퍼링크로 그린다. 대부분의 터미널에서 Ctrl/Cmd+클릭으로 열린다.
- `enter`: 선택한 줄의 링크를 브라우저로 연다(ccam에 이미 있는 브라우저 열기 방식을 쓰고, 없으면 그 방식을 추가한다).
- `o`: 기다리는 줄의 링크를 전부 연다. 열기 전에 몇 개를 열지 알려준다(내 판단: 탭이 한꺼번에 열리는 것은 사용자가 고를 때만).
- `p`: 선택한 줄에 붙여넣기 칸을 연다(원격용, 5.3의 "원격 로그인").
- `r`: 모든 계정을 다시 확인한다.
- 남은 시간(`waiting 3:41`)은 링크가 언제 바뀌는지 알려준다.
- 로그인할 것이 없으면 "Every account is signed in to every MCP server it loads."를 보여준다.
- 출력은 모두 영어다(CLAUDE.md 규칙).

### 5.2 로그인이 필요한 서버 찾기

탭을 처음 열 때와 `r`을 누를 때 계정마다 동시에 확인한다. 계정당 제한 시간을 둔다(내 판단: 60초. stdio 서버도 실행하기 때문). 끝난 계정부터 목록에 나타난다.

- `CLAUDE_CONFIG_DIR=<계정 폴더>`로 `claude mcp list`를 실행한다.
- 작업 폴더는 ccam을 시작한 폴더다. 그래서 그 폴더의 승인된 프로젝트 서버도 포함된다.
- `- ! Needs authentication`으로 끝나는 줄의 서버 이름을 모은다.
- 이름에 `:`(예: `plugin:sentry:sentry`)나 공백·괄호(예: `claude.ai ElevenLabs (2)`)가 들어갈 수 있다. 그래서 줄을 나누는 규칙은 실제 출력으로 테스트해서 고정한다.
  - testdata는 임시 `HOME`/`CLAUDE_CONFIG_DIR`에서 만든다.
  - 개발 중에 실제 계정 폴더로 `mcp list`를 돌리지 않는다. 이 명령이 needs-auth 캐시와 빈 `mcpOAuth` 항목을 쓰기 때문이다.

### 5.3 링크 만들기와 완료 감지

- 확인이 끝나면 로그인이 필요한 줄마다 바로 로그인을 시작한다. 소유자가 원한 것이 "탭을 열면 링크가 한꺼번에 보이는 것"이기 때문이다. 이미 로그인된 서버에는 실행하지 않는다.
- 실행: `claude mcp login <이름> --no-browser`, 환경은 `CLAUDE_CONFIG_DIR=<계정 폴더>`(launcher의 환경 구성과 같은 방식). stdin은 PTY에, stdout·stderr는 ccam이 읽는다.
  - 브라우저는 ccam이 사용자가 고를 때만 연다.
  - PTY 라이브러리는 `github.com/charmbracelet/x/xpty`를 쓴다(Linux·macOS의 pty와 Windows ConPTY를 함께 지원하고, 이미 쓰는 Charm 계열이다). 추가한 뒤 `TestPackageInitIsCheap`을 확인한다.
- 출력에서 인증 URL을 꺼낸다. 앞 줄 문구에 기대지 말고 OSC 8 링크 대상이나 `http(s)://`로 시작하는 첫 토큰을 쓴다. ANSI 색과 커서 이동도 벗겨 낸다.
  - Windows ConPTY는 세 스트림을 모두 PTY에 붙인다. 그래서 출력에 붙여넣기 프롬프트와 커서 제어 코드가 섞여도 파싱해야 한다.
- 프로세스가 끝나면 그 계정의 로그인에 이 서버의 토큰이 생겼는지 확인한다(`mcp.SignedIn`, 토큰이 있는 `mcpOAuth` 항목). 생겼으면 그 줄을 `✓ signed in`으로 바꾼다.
  - 종료 코드는 참고만 한다. 성공한 로그인의 종료는 직접 확인하지 못했기 때문이다.
  - 구현할 때 소유자의 실제 승인으로 한 번 확인한다.
  - claude.ai 커넥터는 링크를 출력하고 바로 0으로 끝나므로 완료가 아니다. 이 줄은 "opened/open link"로 남기고, `r`로 다시 확인할 때 사라진다(내 판단: 커넥터는 claude.ai 쪽에서 끝나서 ccam이 완료를 알 길이 없다).
  - 커넥터인지는 이름이 `claude.ai `로 시작하는지, 또는 "Once authorized on claude.ai" 문구로 구분한다.
- **링크 만료 시 자동 갱신**: 프로세스가 "Authentication timeout"으로 끝나면 같은 줄의 로그인을 다시 시작하고 새 링크로 바꾼다. 남은 시간 표시는 시작 시각 + 5분으로 계산한다.
  - 대시보드가 열려 있는 동안 계속 갱신한다.
  - 다른 오류로 끝나면 갱신하지 않고 오류 첫 줄을 보여준다(같은 오류가 5분마다 반복되지 않게). `redirect_uri_mismatch`나 포트 오류도 여기에 속한다. `r`로 다시 시도한다.
- **정리**: 대시보드를 끝낼 때 기다리는 로그인 프로세스를 모두 끝낸다(Unix는 프로세스 그룹, Windows는 프로세스).
- **원격 로그인(붙여넣기)**: 원격에서는 승인 뒤 브라우저가 `http://localhost:<포트>/callback?code=…&state=…`로 돌아가지만, 그 포트는 서버에 있어서 페이지가 열리지 않는다. 주소창의 URL은 그대로 쓸 수 있다.
  - 사용자가 `p`로 그 URL을 붙여넣으면 ccam이 서버 안에서 그 주소를 요청해 Claude Code의 콜백 대기에 전달한다. `ccam login`의 `callbackURL`(형식 확인)과 `deliverCallback`(10초 제한, 리다이렉트 따르지 않음)을 함께 쓴다. 지금은 `internal/cli/login.go`에 있으니, 두 곳에서 쓰도록 옮긴다.
  - 붙여넣은 URL의 포트와 `state`가 그 줄의 현재 링크(`redirect_uri`의 포트, `state` 값)와 맞는지 먼저 확인한다. 다른 줄의 URL이나 갱신 전 링크의 URL이면 전달하지 않고 "This redirect URL belongs to another sign-in or an expired link" 식으로 알려준다. 다른 계정의 대기에 잘못 전달되지 않게 하기 위해서다.
  - 전달한 뒤에는 로컬과 같이 토큰으로 완료를 확인한다.
  - claude.ai 커넥터 줄은 콜백이 없으니 붙여넣기를 받지 않는다.
  - 원격인지 자동으로 판단하지 않는다(내 판단). 같은 컴퓨터에서는 붙여넣기가 필요 없을 뿐이니, `p`는 언제나 쓸 수 있게 둔다. `SSH_CONNECTION`이 있으면 안내 줄에 "On a remote machine, press p and paste the address from the browser after approving."를 보여준다.
- **동시 실행 수 제한**(내 판단): 기다리는 `claude mcp login`은 하나에 약 140 MB를 쓴다(2.1.333에서 잼). 그래서 한 번에 6개까지만 띄운다.
  - 나머지 줄은 `queued`로 보이다가, 앞 줄이 끝나면(로그인 완료, 오류, 사용자가 건너뜀) 차례로 시작한다.
  - 자동 갱신은 자리를 그대로 유지한다.
  - claude.ai 커넥터 줄은 링크만 출력하고 바로 끝나므로 자리를 차지하지 않는다.
- **claude.ai 커넥터 줄**(내 판단): 커넥터 링크는 브라우저에 그 순간 로그인된 claude.ai 계정으로 승인된다. 그래서 계정 다섯 개의 링크를 한 브라우저로 열면 모두 한 계정에 연결될 수 있고, ccam은 이를 알아챌 수 없다.
  - 줄에 그 계정의 이메일(`oauthAccount.emailAddress`)을 보여준다.
  - "sign in to claude.ai as <email> first" 안내를 붙인다.
  - `o`(모두 열기)에서 뺀다.
  - 같은 Claude 계정을 쓰는 ccam 폴더가 여럿이면 줄을 하나로 합친다.
- 탭을 떠나도 프로세스는 계속 돈다. 다른 탭을 보다 돌아와도 링크가 살아 있게 하기 위해서다.

### 5.4 구조

- `tui.Backend`에 두 가지를 추가한다.
  - 확인: 계정별 결과를 메시지로 하나씩 보낸다.
  - 로그인 시작: 줄마다 링크, 완료, 오류를 메시지로 보낸다.
- 실제 실행은 `internal/cli`의 Backend 구현과 새 패키지(예: `internal/mcplogin`)에 둔다. `tui`는 프로세스를 직접 다루지 않는다. 테스트는 기존 탭 테스트처럼 가짜 Backend로 한다.
- 출력 파싱(`mcp list` 줄, 로그인 URL, 종료 사유)은 순수 함수로 두고, 실제 출력을 testdata로 테스트한다.
- e2e는 기존 fake claude에 `mcp list`·`mcp login`을 흉내 내게 해서 확인한다(링크 출력, 0 종료, timeout 종료 뒤 재시작).

## 6. 제약

- Go 1.26, 코드·주석·출력은 영어, 한글 금지 테스트 통과.
- 실행 경로(`ccam <이름>`)에는 아무것도 추가하지 않는다. 새 의존성은 대시보드 경로에서만 쓴다.
- 패키지 `init()`에서 파일·터미널·네트워크에 접근하지 않는다.
- 테스트는 `CCAM_HOME`과 임시 폴더만 쓰고, 사용자의 실제 폴더는 건드리지 않는다.
- Windows: ConPTY는 Windows 10 1809 이상이다. `scripts/windows-test.sh`로 확인한다.
- macOS: 로그인은 키체인에 저장되지만 Claude Code가 쓰므로 ccam은 관여하지 않는다. `mcp.SignedIn`은 이미 키체인을 읽는다.

## 7. 문서

- `docs/claude-layout.md` MCP 절: 3절의 확인 결과.
- `site/content/en/features/dashboard.md`: Sign-ins 탭. 29개 언어 번역은 번역 에이전트로 한다.
- README의 대시보드 설명에 탭이 나열돼 있으면 함께 고친다.

## 8. 빌더에게 맡기는 것

- 줄 정렬(계정 순 또는 서버 순), 열 너비, 좁은 터미널에서 줄이는 방식.
- 계정당 확인 제한 시간의 정확한 값.
- 브라우저 열기 구현(이미 있는 함수가 있으면 그것을 쓴다).

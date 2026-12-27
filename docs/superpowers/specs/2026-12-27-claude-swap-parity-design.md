# claude-swap 기능 대조와 추가 설계 (2026-12-27)

대상: realiti4/claude-swap `688f104`(2026-12-27)의 README, docs/, src/. 소유자 요청은 "claude-swap이 지원하는 모든 기능을 ccam도 지원"이다.

## 소유자가 정한 것
- 한도 전 전환(threshold에서 옮기기, `cswap auto`): **넣지 않는다**. auto_switch는 지금처럼 한도 행이 기록된 뒤에만 옮긴다.
- 로그인 복사(제자리 `switch`, `export`/`import`): **넣지 않는다**.
- 메뉴 막대: 별도 앱이 아니라 **SwiftBar 플러그인**.

## 이미 있는 것
계정 추가·로그인, 계정별 폴더로 동시 실행, 폴더별 계정(`folder`), 사용량·`--watch`·JSON, 대시보드, `priority`, 전략(best=headroom, weekly-first=expiring-weekly), 모델별 한도, `rc`(뒤의 인자를 그대로 넘김), 별명(이름·단축 명령), API 키 계정, update, uninstall.

## 추가할 것

### W1. 설정 명령과 계정 선택
- `ccam config`(= list), `get <key>`, `set <key> <value>`, `unset <key>`, `path`. list·get은 `--json`. 값은 검증하고, 틀린 키에는 있는 키를 알려 준다. 저장은 기존 저장 경로(주석 보존, 잠금)를 쓴다. 전역 `--dry-run`을 지킨다.
- 전역 키는 config.toml 맨 위의 스칼라 설정 모두. 계정 키는 `<계정>.auto`, `<계정>.max_usage`, `<계정>.priority`, `<계정>.slot`.
- `auto = false`(TOML에는 기본값이 빠지도록 `skip_auto = true`): 자동 선택에서 뺀다. `next`(차례와 `--auto`), `pick`, `agent`, `--fallback`의 다음 계정, auto_switch의 대상, 대시보드 `n`, `ccam usage` 끝줄에 모두 적용. 이름을 직접 말하면(`ccam <이름>`, `/ccam:switch <이름>`) 그대로 된다. `list`, `usage`, 대시보드에 `off`로 표시.
- `max_usage`(1-100): 그 계정에만 쓰는 `auto_max_usage`. 명령의 `--max-usage`가 있으면 그것이 이긴다.
- 전역 `auto_max_weekly`(1-100, 없으면 auto_max_usage와 같음): 주간과 모델별 창의 상한. 있으면 `auto_max_usage`와 계정의 `max_usage`는 5시간 창만 본다. 이 값들은 "선호하는 선"이고, 모두 넘으면 지금처럼 headroom으로 고른다. 100%인 계정은 고르지 않는다.
- `slot`: 빈 번호면 옮기고, 쓰는 번호면 서로 바꾼다.

### W2. 사용량 표시, 가져오기, 메뉴 막대
- `ccam usage --usable-first`: 쓸 수 있는 계정, 한도에 걸린 계정(풀리는 순), 모르는 계정 순. JSON 행에 `usable_at`(걸린 창 중 마지막 초기화, 걸려 있고 모두 알 때만).
- pace: 주간·모델별 창에서 (초기화까지 남은 시간으로 본) 지난 비율보다 15포인트 이상 더 썼으면 표에 `ahead of pace`. 주가 시작된 지 24시간 안이면 내지 않고, 경과 시간은 지금이 아니라 측정 시각으로 센다. JSON에는 `pace: {expected_percent, ahead, runs_out_at}`을 더한다. 5시간 창에는 없다.
- `ccam usage import <file|-> [--hold 10m]`: 다른 컴퓨터의 `ccam usage --json`을 받아 같은 계정(이메일과 조직)의 더 새로운 값만 저장한다. hold 동안 그 계정을 조회하지 않는다. hold는 최대 1시간이고 가장 이른 초기화를 넘지 않으며 `--hold 0`이 푼다. 맞출 수 있게 `usage --json`에 계정 식별 정보와 `age_seconds`를 더한다. 나이는 `age_seconds`로 세어 두 컴퓨터의 시계가 달라도 된다. 토큰은 주고받지 않는다.
- `ccam menubar`: SwiftBar 형식을 출력한다(macOS). `ccam menubar install`은 SwiftBar의 플러그인 폴더에 스크립트를 두고, `uninstall`은 자기가 둔 것만 지운다. 제목은 기본 계정의 5시간 사용량. 계정마다 창별 사용량과 초기화, "Open Claude Code", "Make default", "Leave out of automatic choice"/"Use in automatic choice"(`ccam config set <계정>.auto …`). SwiftBar가 없으면 설치 방법을 말한다. 사용량은 60초 캐시를 따르는 기존 조회를 쓴다.

### W3. 계정별 Claude Desktop 창
- `ccam desktop`(목록: 열림/닫힘, 크기), `ccam desktop <계정>`(열거나 앞으로), `ccam desktop <계정> --delete`. macOS와 Windows(`%LOCALAPPDATA%\AnthropicClaude\claude.exe`), Linux는 지원하지 않는다고 말한다. 계정마다 `--user-data-dir`을 따로 준다. 로그인은 그 창에서 사용자가 하고 ccam은 복사하지 않는다. 평소의 Claude Desktop 폴더는 읽지도 쓰지도 않는다.
- 앱에는 세션의 `CLAUDE_CONFIG_DIR`, `CCAM_*`, 인증 변수를 넘기지 않는다. 프로세스 목록이나 잠금을 읽지 못하면 아무것도 띄우거나 지우지 않는다.
- `remove`는 창 폴더도 (먼저 말하고) 휴지통으로, `rename`은 따라가게, `uninstall`은 함께 지운다. 창이 열려 있으면 거절한다.

### W4. setup-token 계정과 토큰 집계
- `ccam add <이름> --token-from env:NAME|command:CMD`: `claude setup-token`의 토큰을 쓰는 계정. API 키처럼 값은 저장하지 않고 실행할 때 읽어 `CLAUDE_CODE_OAUTH_TOKEN`으로만 넘긴다. `[profile.api]`의 `auth = "setup-token"`. 구독 계정이므로 한도가 있다: 사용량은 상태 줄과 한도 기록에서 오고, 없으면 모른다고 보인다. 엔드포인트에는 묻지 않는다.
- 선택: `usage_probe = true`(기본 끔). 이 계정의 사용량을 **Claude Code를 거쳐** 아주 짧은 요청으로 잰다. ccam이 토큰으로 직접 메시지 요청을 보내지는 않는다. Claude Code의 출력에 그 값이 없으면 넣지 않고 보고한다.
- `ccam tokens [--hours 24] [--limit N] [-a 계정] [--json]`: 계정별·프롬프트별 보낸/받은 토큰, 호출 수, 모델. 프롬프트·답의 글은 저장도 출력도 하지 않고, 프로젝트는 폴더 이름만. 같은 응답이 여러 기록에 복사돼 있으면 한 번만 센다. 대화 내역을 공유하는 계정은 기록의 소유자 정보로 나누고, 알 수 없으면 `?`로 둔다.

## 넣지 않는 것과 이유
`usage.requestLog`(CCAM_TRACE와 겹침), `updates.check`(ccam은 대시보드에서만 확인), 제자리 전환의 부속(격리, unclaimed, cooldown, hysteresis, disableAccountDialog).

## 공통 조건
새 예약 이름: `config`, `desktop`, `menubar`, `tokens`(config.Reserved). 기존 계정이 그 이름이면 `ccam run <이름>`으로 쓴다. 실행 경로(`ccam <이름>`)에 읽는 파일이나 의존성을 더하지 않는다. 출력은 모두 영어.

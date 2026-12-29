# ccam 개발 계획 — Claude Code 다중 계정 관리 도구

2026-10-18 작성

## 개요와 목표

`ccam`(Claude Code Account Manager, 짧은 별칭 `ccs`)은 우분투 터미널에서 Claude Code 계정 여러 개를 추가하고 전환하는 Go 단일 바이너리 CLI/TUI 도구입니다. 계정마다 `CLAUDE_CONFIG_DIR`을 따로 두어 로그인 정보를 분리하고, MCP·설정·대화 내역은 계정별로 공유할지 고를 수 있게 합니다.

핵심 요구사항은 세 가지입니다.

1. **쉬운 추가**: `ccam add` 한 번으로 프로필 생성, 로그인, 단축 명령(`claude1`…) 생성까지 끝납니다.
2. **쉬운 전환**: `claude2`, `ccs work`, 또는 `ccam` 한 단어로 뜨는 선택 화면에서 계정을 고릅니다. `ccam next --continue`로 한도에 걸린 대화를 다음 계정에서 이어갑니다.
3. **공유 선택**: MCP 서버, 설정, 전역 CLAUDE.md, 에이전트·명령·스킬, 대화 내역을 항목별·계정별로 공유 또는 분리합니다.

범위 밖: Claude Code 자체 수정, 사용량 한도 우회 자동화, macOS/Windows 지원(v1은 우분투 22.04/24.04 기준).

## 전제: Claude Code가 저장하는 것

`CLAUDE_CONFIG_DIR`을 지정하면 기본 `~/.claude` 대신 그 폴더에 설정과 로그인 정보가 저장됩니다([Maestro 문서](https://docs.runmaestro.ai/multi-claude)). 이 폴더 안의 항목은 "분리 필수"와 "공유 가능"으로 나뉘고, ccam 설계는 이 구분을 따릅니다.

| 경로 (프로필 폴더 기준) | 내용 | ccam 처리 |
| --- | --- | --- |
| `.credentials.json` | OAuth 토큰(리눅스) | 항상 분리, 권한 0600 |
| `.claude.json` | 계정 정보(`oauthAccount`), 사용자 범위 MCP(`mcpServers`), 프로젝트별 상태 | 파일은 분리, MCP 키만 선택 공유 |
| `settings.json` | 권한, 훅, 모델, env | 선택 공유 (심볼릭 링크) |
| `CLAUDE.md` | 전역 메모리 | 선택 공유 (심볼릭 링크) |
| `agents/` `commands/` `skills/` `plugins/` | 확장 기능 | 선택 공유 (심볼릭 링크) |
| `projects/` | 프로젝트별 대화 기록(`.jsonl`) | 선택 공유 (심볼릭 링크) |
| `history.jsonl` | 입력 프롬프트 기록 | 대화 내역과 함께 선택 공유 |
| `todos/` `shell-snapshots/` `statsig/` 등 | 실행 중 상태·캐시 | 항상 분리 |

핵심 제약: MCP 서버 목록은 계정 정보와 같은 `.claude.json`에 들어 있어서 파일째 공유할 수 없습니다. 그래서 MCP만 별도 방식(공유 설계 섹션)이 필요합니다.

버전마다 파일 구성이 바뀔 수 있으므로 위 표는 Phase 0에서 설치된 Claude Code로 직접 확인하고, 확인 결과를 `docs/claude-layout.md`에 기록합니다. 과거에 `CLAUDE_CONFIG_DIR` 사용 시 MCP가 로드되지 않던 버그가 보고된 적도 있습니다([이슈](https://claudeissues.com/issue/42217-mcp-servers-from-mcp-json-not-loaded-when-claude-config-dir-is-set), 2026년 6월 해결로 표시).

## 사용자 경험과 명령어

사용자는 처음에 `ccam add`만 알면 되고, 이후에는 `claude1`·`claude2` 같은 단축 명령이나 `ccam` 선택 화면으로 전환합니다. 단축 명령은 셸 별칭이 아니라 `~/.local/bin`에 ccam 바이너리를 가리키는 심볼릭 링크로 만들어서 bash·zsh·스크립트 어디서나 동작하게 합니다.

`ccs`는 `ccam`과 똑같이 동작하는 짧은 별칭입니다. `ccs add`, `ccs next`처럼 어느 명령에서나 바꿔 쓸 수 있고, 설치할 때 `~/.local/bin/ccs` 심볼릭 링크로 함께 만들어집니다.

가장 자주 쓰는 형태는 `ccs <이름>`입니다. 하위 명령 없이 이름이나 번호만 주면 그 계정으로 Claude Code가 바로 열리고, 뒤에 붙인 인자는 그대로 `claude`에 전달됩니다(예: `ccs work --continue`). 이름과 하위 명령이 헷갈리지 않도록 `add`, `list`, `run` 같은 하위 명령 이름은 프로필 이름으로 쓸 수 없게 `ccs add`에서 막습니다.

**인자 전달 규칙**: 프로필 이름(또는 번호) 뒤의 모든 인자는 ccam이 해석하지 않고 순서 그대로 `claude`에 넘깁니다. 그래서 `claude`로 하던 일은 앞부분만 바꾸면 똑같이 됩니다.

| 입력 | 실제 실행 |
| --- | --- |
| `ccs work --resume` | work 계정으로 `claude --resume` |
| `ccs work -p "테스트 고쳐줘" --output-format json` | work 계정으로 `claude -p "테스트 고쳐줘" --output-format json` |
| `claude2 --model opus --continue` | 2번 계정으로 `claude --model opus --continue` |
| `ccs work --help` | `claude --help` (ccam 도움말이 아님) |
| `ccs -p "요약해줘"` | 기본 계정으로 `claude -p "요약해줘"` |
| `ccs work -- --version` | `claude --version` (`--`는 생략 가능, 넣어도 동작) |
| `cat log.txt \| ccs work -p "원인 찾아줘"` | 표준 입력도 그대로 전달 |

세부 규칙:

- 첫 인자가 `-`로 시작하면 ccam 자체 옵션(`--help`, `--version`), 실행할 명령만 출력하고 멈추는 `--dry-run`인지만 확인하고, 아니면 기본 계정으로 `claude`에 넘깁니다.
- 인자 배열은 셸 문자열로 합치지 않고 배열 그대로 `exec`합니다. 따옴표, 공백, 한글 인자가 깨지지 않고, 종료 코드와 시그널도 `claude`의 것이 그대로 남습니다.
- MCP flag 전략이 붙이는 `--mcp-config`는 사용자 인자 앞에 넣어서, 사용자가 직접 준 `--mcp-config`·`--strict-mcp-config`가 함께 적용되게 합니다. Phase 0에서 여러 개를 줬을 때의 동작을 확인합니다.
- `ccs run <이름> [인자]`도 같은 규칙을 따릅니다.

| 명령 | 동작 |
| --- | --- |
| `ccam` | TUI 선택 화면: 계정 목록, 이메일, 공유 상태, 마지막 사용 시각. Enter로 실행 |
| `ccam <이름\|번호> [claude 인자]` | 그 계정으로 Claude Code를 바로 엽니다 (예: `ccs work`, `ccs 2`). `run`의 줄임 |
| `ccam add [이름]` | 대화형 마법사: 이름 → 공유 항목 선택 → Claude Code 실행해 로그인 → 이메일 확인 → 단축 명령 생성 |
| `ccam list` | 표 출력 (`--json` 지원) |
| `ccam run <이름\|번호> [-- claude 인자]` | 해당 계정으로 `claude` 실행 (`exec`로 교체) |
| `ccam use <이름>` | 기본 계정 지정. `ccam run`에 이름이 없으면 이 계정 사용 |
| `ccam next [--auto] [--continue]` | 다음 계정으로 실행. `--continue`면 대화 내역 공유 시 마지막 대화를 이어감 |
| `ccam usage [--watch] [--json]` | 모든 계정의 5시간·주간 사용률과 초기화 시각을 한 번에 조회 (줄임: `ccs u`) |
| `ccam share <이름> --mcp on --history off …` | 공유 항목 변경 (데이터 이전 포함) |
| `ccam mcp add\|list\|remove` | 공유 MCP 저장소 관리 |
| `ccam login <이름>` / `ccam logout <이름>` | 재로그인 / 토큰 삭제 |
| `ccam rename` / `ccam remove` | 이름 변경 (단축 명령 갱신) / 삭제 (확인 후 휴지통 폴더로 이동) |
| `ccam import` | 기존 `~/.claude`나 `~/.claude-N` 폴더를 프로필로 가져오기 |
| `ccam doctor` | 링크 깨짐, 권한, 로그인 만료, Claude Code 버전 점검 및 자동 수리 |
| `ccam shims install` | `claude1`…`claudeN` 재생성. 번호는 추가 순서, 이름 단축 명령(`claude-work`)도 선택 |
| `ccam completion bash\|zsh` | 자동완성 스크립트 출력 |

`ccam add` 화면 예시:

```
$ ccam add work
? 공유할 항목을 고르세요 (스페이스로 선택)
  [x] MCP 서버
  [x] settings.json
  [x] 전역 CLAUDE.md
  [x] 에이전트·명령·스킬
  [ ] 대화 내역
→ Claude Code를 엽니다. /login 으로 로그인한 뒤 /exit 하세요.
✓ work (dev@company.com) 추가됨 — 단축 명령: claude3
```

실행할 때는 Claude Code 화면 위에 계정 이름이 보이도록 터미널 제목(`\e]0;claude · work\a`)을 바꾸고, 선택적으로 Claude Code 상태줄(statusline)에 계정명을 표시하는 스크립트를 함께 설치합니다.

## 사용량 조회

`ccs usage`(줄여서 `ccs u`)는 모든 프로필의 5시간·주간 사용률과 초기화 시각을 한 화면에 보여줍니다. 각 계정에 동시에 요청하고, 응답이 늦거나 실패한 계정은 마지막으로 저장해 둔 값을 기준 시각과 함께 표시합니다.

```
$ ccs usage
 계정            5시간               초기화     주간                초기화       기준
 1 personal     ███████░░░  72%    1시간 40분  ████░░░░░░  41%    3일 6시간    방금
 2 work         █░░░░░░░░░   8%    4시간 12분  ██░░░░░░░░  19%    5일 2시간    방금
 3 side         ██████████ 100%    22분        ███████░░░  68%    1일 9시간    12분 전 (캐시)
→ 여유가 가장 많은 계정: work   (ccs next --auto 로 바로 열기)
```

데이터 출처는 두 가지이고, 실시간 조회가 기본입니다.

| 출처 | 방식 | 장점 | 한계 |
| --- | --- | --- | --- |
| 실시간 조회 | 각 프로필의 `.credentials.json` 토큰으로 `GET https://api.anthropic.com/api/oauth/usage` 호출 ([ccusage](https://pypi.org/project/ccusage/)가 쓰는 방식) | Claude Code를 켜지 않아도 지금 값을 받음 | 공개 문서가 없는 엔드포인트라 예고 없이 바뀔 수 있음 |
| 상태줄 캐시 | ccam이 설치하는 상태줄 스크립트가 Claude Code가 넘겨주는 `rate_limits.five_hour`·`seven_day` 값을 프로필별 파일에 저장 ([설명](https://wmedia.es/en/tips/claude-code-usage-limit-status-line)) | Claude Code가 직접 주는 값이라 안정적 | 그 계정을 마지막으로 쓴 시점의 값, 세션의 첫 응답 이후에만 생김 |

표시 규칙:

- 실시간 응답의 새 형식(`limits` 배열의 `session`·`weekly_all`·`weekly_scoped`)과 예전 형식(`five_hour`·`seven_day`)을 모두 읽습니다. 모델별 주간 한도가 있으면 `ccs usage -v`에서 따로 보여줍니다.
- 토큰이 만료됐으면 ccam이 직접 갱신하지 않고 "로그인 만료, `ccs <이름>`을 한 번 실행하면 갱신"이라고 표시합니다. 실행 중인 Claude Code와 동시에 토큰 파일을 고쳐 쓰는 일을 막기 위해서입니다. 갱신을 원하면 `--refresh`를 붙입니다(파일 잠금 후 갱신).
- API 키로 로그인한 계정처럼 구독 한도가 없는 계정은 "한도 없음(API)"으로 표시합니다.
- 같은 계정을 60초 안에 다시 조회하면 저장된 값을 씁니다. `--no-cache`로 무시할 수 있습니다.
- 80% 이상은 노란색, 100%는 빨간색으로 표시합니다. 색만으로 구분하지 않도록 퍼센트 숫자도 항상 함께 씁니다.

옵션: `--json`(스크립트용), `--watch [초]`(주기적으로 새로 고침, 기본 60초), `-v`(모델별 한도와 출처 표시), `--source live|cache`.

다른 기능과의 연결:

- `ccs` 선택 화면의 계정 목록에 5시간 사용률을 함께 표시합니다.
- `ccs next --auto [--continue]`는 5시간 사용률이 가장 낮은 계정을 골라 엽니다. 100%인 계정은 건너뜁니다.

## 공유 설계

공유는 "공유 그룹" 단위로 동작합니다. 항목마다 프로필 값이 `local`(분리)이거나 그룹 이름(기본 `default`)이고, 같은 그룹의 프로필끼리만 내용을 함께 씁니다. 예를 들어 1~3번은 대화 내역을 `team` 그룹으로 공유하고 4~5번은 분리할 수 있습니다.

```
토큰은 계정마다 따로, 나머지는 그룹 폴더로 링크

  claude1 · personal ──┐
  claude2 · work ──────┼──▶  default 그룹
  claude3 · side ──────┘      settings.json · CLAUDE.md
                              mcp.json (MCP 서버)
                              agents · commands · skills

  claude2 · work ──────┬──▶  team 그룹
  claude3 · side ──────┘      projects/ (대화 기록)
                              history.jsonl

  각 계정의 .credentials.json · .claude.json 은 항상 분리
```

세 계정 모두 설정·MCP·확장 기능은 default 그룹을 쓰고, 대화 내역은 2·3번만 team 그룹으로 공유합니다. 로그인 파일은 어떤 그룹에도 연결되지 않습니다.

| 항목 | 공유 방식 | 비고 |
| --- | --- | --- |
| MCP 서버 | 기본: 실행 시 `--mcp-config <그룹>/mcp.json` 전달. 대안: 실행 전 `.claude.json`의 `mcpServers` 키 동기화 | 둘 중 무엇을 기본으로 할지 Phase 0에서 결정 |
| settings.json | 그룹 폴더 파일로 심볼릭 링크 | |
| 전역 CLAUDE.md | 심볼릭 링크 | |
| 에이전트·명령·스킬·플러그인 | 폴더 단위 심볼릭 링크 | 항목 하나로 묶어 토글 |
| 대화 내역 | `projects/`와 `history.jsonl`을 심볼릭 링크 | 공유하면 다른 계정에서 `--continue`/`--resume` 가능 |

MCP 두 방식의 차이:

- **실행 플래그 방식**은 `.claude.json`을 전혀 건드리지 않아 안전합니다. 대신 세션 안에서 `claude mcp add`로 추가한 서버는 그 계정에만 저장되므로, ccam이 다음 실행 때 새 서버를 감지해 "공유 저장소로 옮길까요?"를 묻습니다.
- **동기화 방식**은 `/mcp` 화면에 서버가 원래처럼 보이지만, Claude Code가 수시로 다시 쓰는 파일을 수정하므로 파일 잠금, 백업, 같은 프로필이 실행 중인지 확인이 필요합니다.

공유를 켜고 끌 때의 데이터 이전 규칙:

1. **켜기 (local → 그룹)**: 프로필의 기존 내용을 그룹 폴더로 복사합니다. 대화 파일은 세션 ID가 파일명이라 그냥 합치고, `settings.json`·`CLAUDE.md`가 다르면 차이를 보여주고 "그룹 것 유지 / 내 것으로 덮기 / JSON 병합" 중 고르게 합니다. 그다음 원본을 `.ccam-backup/<시각>/`로 옮기고 링크를 겁니다.
2. **끄기 (그룹 → local)**: 링크를 지우고 그룹 내용을 복사해 둡니다. `--fresh`를 주면 빈 상태로 시작합니다.
3. 모든 이전 작업은 먼저 계획을 출력하고(`--dry-run`과 같음) 확인을 받은 뒤 실행합니다.

동시 실행 주의: 대화 내역을 공유하는 두 계정이 같은 프로젝트 폴더에서 동시에 돌면 같은 세션 파일을 놓고 충돌할 수 있습니다. ccam은 `(그룹, 작업 폴더)`마다 잠금 파일을 두고, 이미 실행 중이면 경고 후 계속할지 묻습니다.

## 아키텍처

Go로 작성한 단일 바이너리입니다. 단축 명령이 매번 ccam을 거쳐 `claude`를 띄우므로 시작 속도가 중요하고, 의존성 없는 바이너리 하나라 설치도 쉽습니다.

| 영역 | 선택 |
| --- | --- |
| 언어 | Go 1.23 이상 |
| CLI | `spf13/cobra` |
| TUI | `charmbracelet/bubbletea`, `bubbles`, `lipgloss`, 입력 폼은 `charmbracelet/huh` |
| 설정 파일 | TOML (`pelletier/go-toml/v2`) |
| 파일 잠금 | `gofrs/flock` |
| 배포 | `goreleaser`로 `.deb`와 `tar.gz`, `install.sh` |

파일 위치 (XDG 규칙):

```
~/.config/ccam/config.toml            # 프로필 목록과 공유 설정
~/.local/share/ccam/profiles/<이름>/   # 각 계정의 CLAUDE_CONFIG_DIR
~/.local/share/ccam/groups/<그룹>/     # 공유 저장소
    settings.json  CLAUDE.md  mcp.json
    agents/ commands/ skills/ plugins/
    projects/  history.jsonl
~/.local/state/ccam/locks/  logs/  usage/   # 잠금, 로그, 사용량 캐시
~/.local/bin/claude1 … claudeN       # 단축 명령 (ccam을 가리키는 링크)
~/.local/bin/ccs -> ccam             # 짧은 별칭
```

`config.toml` 예시:

```toml
version = 1
default = "personal"
claude_bin = "claude"
mcp_strategy = "flag"        # flag | sync

[[profile]]
name = "personal"
slot = 1                      # claude1
email = "me@example.com"     # .claude.json에서 읽어 캐시
# dir = "/home/me/.claude"   # import한 기존 폴더는 제자리 등록
[profile.share]
mcp = "default"
settings = "default"
memory = "default"
extensions = "default"
history = "local"
```

모듈 구성 (`internal/` 아래):

- `config`: TOML 읽기·쓰기, 스키마 버전, 원자적 저장
- `profile`: 생성·이름 변경·삭제·가져오기, `.claude.json`에서 이메일 읽기
- `share`: 심볼릭 링크 관리, 이전 계획 생성(plan)과 실행(apply) 분리
- `mcp`: 그룹 `mcp.json` 관리, flag/sync 두 전략을 같은 인터페이스로
- `launcher`: 환경변수 구성, 잠금, 터미널 제목, `syscall.Exec`로 `claude` 실행
- `shim`: `~/.local/bin` 심볼릭 링크(claude1…, ccs) 생성·정리
- `tui`: 선택 화면과 추가 마법사
- `doctor`: 점검과 자동 수리
- `usage`: 계정별 사용량 병렬 조회, 60초 캐시, 상태줄 수집기
- `fsutil`: 원자적 쓰기, 백업, 경로 유틸

`ccam run` 실행 순서:

1. 프로필 결정: 첫 인자가 하위 명령이 아니면 프로필 이름이나 슬롯 번호로 해석 (`ccs work`, `ccs 2`), `run`에 이름이 없으면 기본 계정, 인자가 아예 없으면 TUI
2. 공유 링크 상태 확인, 깨졌으면 수리하거나 중단
3. MCP 전략 적용 (flag면 인자 추가, sync면 키 병합)
4. 대화 내역 공유 시 `(그룹, 작업 폴더)` 잠금 확인
5. `CLAUDE_CONFIG_DIR` 설정, 터미널 제목 변경, `last_used` 기록
6. `claude`로 `exec` (항상 프로세스 교체, 끝난 뒤 할 일은 다음 실행 때 처리)

단축 명령은 셸 스크립트 없이 ccam 바이너리를 가리키는 심볼릭 링크이고, 실행된 이름으로 계정을 고릅니다(성능 설계 2번).

## 성능 설계

가장 자주 실행되는 `ccs <이름>`과 `claude2`는 ccam이 붙이는 지연을 10 ms 이하로 유지합니다. 사용자는 이 시간을 매번 기다리므로, 이 경로를 가장 가볍게 만드는 것이 성능 목표의 중심입니다.

| 작업 | 목표 (p95, 일반 노트북) | 측정 방법 |
| --- | --- | --- |
| `ccs <이름>` → `claude` 실행 직전까지 | 10 ms 이하 | `hyperfine 'ccs --dry-run work'` |
| `ccs list` | 30 ms 이하 | hyperfine |
| `ccs usage` 실시간 조회, 계정 5개 | 1.5 s 이하 (계정당 제한 3 s) | 통합 테스트에서 지연을 넣은 가짜 서버로 측정 |
| `ccs usage` 캐시만 사용 | 30 ms 이하 | hyperfine |
| `ccs` 선택 화면 첫 표시 | 100 ms 이하 | teatest 타이머 |
| 메모리 (실행 직전) | 15 MB 이하 | `/usr/bin/time -v` |

**실행 경로 최적화**

1. **cobra를 거치지 않는 빠른 경로**: `main()`이 먼저 `os.Args`를 보고 `ccs <이름>`, `ccs run`, 단축 명령이면 바로 실행 경로로 갑니다. 이 경로에서는 cobra, bubbletea, lipgloss, HTTP 패키지를 초기화하지 않습니다.
2. **단축 명령은 심볼릭 링크**: `claude2`는 셸 스크립트가 아니라 ccam 바이너리를 가리키는 링크이고, 실행된 이름(`argv[0]`)으로 계정을 고릅니다. 셸을 한 번 더 띄우는 비용(약 1~2 ms)이 없어집니다.
3. **`exec`로 교체**: 항상 `syscall.Exec`로 `claude` 프로세스로 바뀝니다. ccam이 메모리에 남지 않고, 키 입력·시그널·종료 코드에 끼어들지 않습니다. MCP 새 서버 감지처럼 "끝난 뒤" 할 일은 다음 ccam 실행 때 `.claude.json` 수정 시각을 비교해서 처리합니다.
4. **최소한의 파일 접근**: 실행 경로에서 읽는 파일은 `config.toml` 하나입니다. 공유 링크는 `lstat`만으로 확인하고(항목당 시스템 호출 1번), 폴더 전체를 훑는 점검은 `doctor`에서만 합니다.
5. **`claude` 경로 캐시**: `claude` 실행 파일의 절대 경로와 수정 시각을 상태 파일에 저장해 매번 `PATH`를 뒤지지 않습니다. 파일이 바뀌거나 없어지면 다시 찾습니다.
6. **큰 파일은 통째로 읽지 않음**: `.claude.json`은 프로젝트 기록이 쌓여 수 MB가 될 수 있습니다. 이메일 같은 값은 `config.toml`에 캐시하고, 꼭 읽어야 할 때는 스트리밍 JSON 디코더로 필요한 키만 꺼냅니다.
7. **쓰기 최소화**: `last_used` 기록은 작은 상태 파일 하나에 `fsync` 없이 씁니다. 설정 변경처럼 잃으면 안 되는 쓰기만 임시 파일 + `fsync` + `rename`을 거칩니다.
8. **잠금 파일은 메모리 파일시스템에**: 잠금은 `$XDG_RUNTIME_DIR`(`/run/user/<uid>`, tmpfs)에 두고 기다리지 않는 `flock`을 씁니다.

**그 밖의 최적화**

- **사용량 조회**: 계정마다 goroutine을 하나씩 띄우고 하나의 HTTP 클라이언트(keep-alive, HTTP/2)를 공유합니다. 접속 2 s, 전체 3 s 제한을 두고, 도착한 계정부터 화면에 표시합니다.
- **데이터 이전**: 같은 파일시스템이면 복사 대신 `rename`으로 옮깁니다. 복사가 필요하면 Go의 `io.Copy`가 리눅스에서 쓰는 `copy_file_range`를 그대로 활용합니다. 폴더 순회는 `fs.WalkDir`로 해서 항목마다 `stat`을 부르지 않습니다.
- **TUI**: 첫 화면은 `config.toml`만으로 그리고, 사용량은 뒤이어 비동기로 채웁니다. 스타일 객체는 한 번만 만들어 재사용합니다.
- **빌드**: `CGO_ENABLED=0`, `-trimpath -ldflags "-s -w"`로 정적·경량 바이너리를 만듭니다(목표 10 MB 이하). Phase 6에서 실행 경로 프로파일로 PGO(`default.pgo`)를 적용합니다.

**측정과 회귀 방지**

- `CCAM_TRACE=1`이면 실행 경로 단계별 소요 시간을 표준 에러에 출력합니다.
- `CCAM_PPROF=<파일>`이면 CPU 프로파일을 남깁니다.
- 실행 경로, 설정 파싱, 링크 확인, 사용량 파서에 `go test -bench` 벤치마크를 둡니다.
- CI에서 `benchstat`으로 이전 커밋과 비교해 20% 넘게 느려지거나 위 목표를 넘으면 실패시킵니다.

## 단계별 개발 로드맵

여덟 단계로 나누고, Phase 1이 끝나면 `claude1`·`claude2`가 실제로 동작하는 상태가 됩니다. 각 단계는 Claude Code에 프롬프트 하나로 맡길 수 있는 크기이고, 완료 기준을 통과해야 다음 단계로 넘어갑니다.

**Phase 0 — 조사 스파이크 (코드 없음)**

- 확인: 사용량 엔드포인트와 상태줄 `rate_limits` 응답 형식, 프로필 폴더의 실제 파일 구성, `--mcp-config` 동작, 심볼릭 링크한 `projects/`로 다른 계정에서 `--continue`가 되는지, 로그인을 CLI 하위 명령으로 할 수 있는지(`claude --help`)
- 완료 기준: `docs/claude-layout.md` 작성, `mcp_strategy` 기본값 결정
- 프롬프트: "임시 폴더 두 개를 CLAUDE_CONFIG_DIR로 써서 Claude Code의 설정 폴더 구성을 조사해줘. docs/PLAN.md의 Phase 0 확인 항목을 하나씩 실험하고 결과를 docs/claude-layout.md에 표로 정리해줘. 내 실제 ~/.claude는 건드리지 마."

**Phase 1 — 뼈대와 프로필 (MVP)**

- 구현: `go mod init`, cobra 골격, `config`, `profile`, `launcher`, `shim` / 명령 `add`(대화형 아님), `list`, `run`, `use`, `remove`, `shims install`
- 완료 기준: 두 계정으로 각각 로그인 후 `claude1`·`claude2`가 서로 다른 이메일로 뜸, `ccs <이름>`으로도 같은 계정이 열림, 실행 경로 10 ms 이하(hyperfine), 단위 테스트 통과
- 프롬프트: "docs/PLAN.md의 Phase 1을 구현해줘. 먼저 plan 모드로 파일 구조와 인터페이스를 제안하고, 승인하면 테스트부터 작성해. 모든 파일 경로는 CCAM_HOME 환경변수로 바꿀 수 있게 해서 테스트가 실제 홈 폴더를 건드리지 않게 해줘. 실행 경로는 PLAN.md의 성능 설계대로 cobra를 거치지 않게 만들고 벤치마크도 함께 작성해줘."

**Phase 2 — 공유 엔진**

- 구현: `share` 패키지(그룹, 링크, 이전 plan/apply, 백업), `ccam share`, `doctor` 기본 점검
- 완료 기준: settings·CLAUDE.md·확장 기능을 켜고 끄기를 반복해도 데이터 손실 없음 (통합 테스트)
- 프롬프트: "Phase 2를 구현해줘. 이전 작업은 반드시 Plan 구조체를 먼저 만들고 출력한 뒤 Apply하도록 분리해. 켜기→끄기→켜기 왕복 테스트와 충돌 케이스 테스트를 넣어줘."

**Phase 3 — MCP 공유**

- 구현: 그룹 `mcp.json`, flag 전략(과 Phase 0 결과에 따라 sync 전략), `ccam mcp add|list|remove`, 다음 실행 때 새 서버 감지
- 완료 기준: 그룹에 추가한 MCP 서버가 같은 그룹의 모든 계정 `/mcp`에 보임
- 프롬프트: "Phase 3을 구현해줘. docs/claude-layout.md에서 정한 MCP 전략을 따르고, .claude.json을 수정해야 하면 flock과 백업을 반드시 거쳐."

**Phase 4 — 대화 내역 공유와 계정 이어달리기**

- 구현: `projects/`·`history.jsonl` 공유, `(그룹, 작업 폴더)` 잠금, `ccam next [--auto] [--continue]`
- 완료 기준: 1번 계정 대화를 종료하고 `ccam next --continue`로 2번 계정에서 같은 대화가 이어짐

**Phase 4.5 — 사용량 조회**

- 구현: `usage` 패키지(실시간 조회, 상태줄 캐시, 두 응답 형식 파서), `ccs usage`, `ccs next --auto`, 상태줄 수집 스크립트
- 완료 기준: 계정 5개 조회가 3초 안에 끝나고, 한 계정이 실패해도 나머지는 표시됨. 녹화해 둔 응답 JSON으로 파서 테스트 통과
- 프롬프트: "Phase 4.5를 구현해줘. 사용량 조회는 docs/claude-layout.md에 기록한 응답 형식을 따르고, 실제 API 대신 httptest 서버와 녹화한 JSON으로 테스트해. 토큰 파일은 읽기만 하고 --refresh일 때만 잠금 후 갱신해."

**Phase 5 — TUI**

- 구현: `ccam` 선택 화면, `ccam add` 마법사, 공유 항목 토글 화면
- 완료 기준: 키보드만으로 추가·전환·공유 변경 가능, 80열 터미널에서 깨지지 않음
- 프롬프트: "Phase 5를 bubbletea와 huh로 구현해줘. 화면 로직은 모델 함수로 분리해서 teatest로 테스트해줘."

**Phase 6 — 마감과 배포**

- 구현: `import`, `doctor` 자동 수리, 자동완성, 상태줄 스크립트, PGO 적용, CI 성능 회귀 검사, goreleaser(.deb), `install.sh`, README(한국어/영어)
- 완료 기준: 새 우분투 24.04 컨테이너에서 `install.sh` 한 줄로 설치하고 계정 2개 추가까지 5분 이내

## 테스트와 위험 요소

테스트는 실제 홈 폴더와 실제 Claude 계정 없이 돌아가야 합니다. 그래서 모든 경로를 `CCAM_HOME`으로 바꿀 수 있게 하고, `claude` 대신 받은 인자와 환경변수를 기록만 하는 가짜 실행 파일(`testdata/fake-claude`)을 씁니다.

- **단위 테스트**: 인자 전달(위 표의 모든 입력을 fake-claude가 받은 배열과 비교), config 읽기·쓰기, 슬롯 번호 배정, 이전 계획 생성, MCP JSON 병합
- **통합 테스트**: 임시 `CCAM_HOME`에서 add → share on/off 왕복 → remove 후 파일 상태 비교
- **TUI 테스트**: `teatest`로 키 입력 시나리오 재생
- **수동 점검**: Phase마다 실제 계정 2개로 확인 (체크리스트를 `docs/manual-qa.md`에 유지)
- **CI**: GitHub Actions에서 `go test ./...`, `golangci-lint`, Ubuntu 22.04/24.04, 벤치마크 비교(benchstat)

| 위험 | 대응 |
| --- | --- |
| Claude Code 업데이트로 파일 구성 변경 | `doctor`가 알려진 구성과 비교해 경고, 레이아웃 정의를 코드 한 곳(`layout.go`)에 모음 |
| `.claude.json` 동시 수정으로 손상 | 기본은 flag 전략, sync는 flock + 백업 + 실행 중 확인 |
| 공유 대화 내역 동시 쓰기 충돌 | `(그룹, 작업 폴더)` 잠금과 경고 |
| 토큰 파일 노출 | 프로필 폴더 0700, 토큰 0600, 공유 그룹에 토큰이 링크되지 않도록 허용 목록 방식 |
| 이전 중 데이터 손실 | plan/apply 분리, 항상 백업 후 링크, 삭제는 휴지통 폴더로 이동 |
| 계정 여러 개 사용 조건 | 각 계정의 Anthropic 이용약관을 사용자가 확인하도록 README에 명시 |
| 사용량 엔드포인트 변경·중단 | 상태줄 캐시로 자동 대체, 응답 파서를 한 파일에 두고 형식이 바뀌면 doctor가 알림 |

## Claude Code로 개발 시작하기

이 파일을 `docs/PLAN.md`로 저장하고, 아래 CLAUDE.md를 둔 뒤 Phase 0 프롬프트로 시작합니다.

1. 준비

   ```bash
   sudo snap install go --classic        # 또는 공식 tarball
   go version                            # 1.23 이상
   mkdir -p ~/dev/ccam && cd ~/dev/ccam
   git init && mkdir docs
   # 이 파일을 docs/PLAN.md로 저장
   ```

2. 프로젝트 루트에 `CLAUDE.md` 작성

   ```markdown
   # ccam — Claude Code 다중 계정 관리 도구

   전체 계획은 docs/PLAN.md, Claude Code 폴더 조사 결과는 docs/claude-layout.md를 먼저 읽는다.

   ## 규칙
   - 실행 파일은 ccam, 짧은 별칭 ccs(심볼릭 링크)로 실행해도 똑같이 동작한다
   - ccam <이름|번호>는 run의 줄임이다. 프로필 이름은 하위 명령 이름과 겹칠 수 없다
   - 프로필 이름 뒤의 인자는 파싱하지 않고 배열 그대로 claude에 넘긴다 (cobra의 DisableFlagParsing 또는 cobra 이전에 os.Args 직접 처리)
   - Go 1.23, 모듈 경로 github.com/<내아이디>/ccam
   - 코드는 internal/ 아래 패키지로 나누고 cmd/ccam/main.go는 얇게 유지
   - 모든 경로는 CCAM_HOME(테스트용)과 XDG 변수를 따른다
   - 사용자의 실제 ~/.claude, ~/.local/share/ccam은 절대 수정하지 않는다
   - 파일 쓰기는 fsutil.AtomicWrite, 데이터 이전은 Plan → Apply 순서
   - 토큰 파일(.credentials.json)은 어떤 경우에도 공유 그룹에 링크하지 않는다
   - 사용자에게 보이는 메시지는 한국어, 코드·주석·커밋은 영어

   ## 명령
   - 빌드: go build ./cmd/ccam
   - 테스트: go test ./...
   - 린트: golangci-lint run
   - 벤치마크: go test -bench=. -benchmem ./...
   - 실행 경로 측정: hyperfine 'ccs --dry-run work'

   ## 작업 방식
   - 한 번에 한 Phase만 진행하고, 끝나면 완료 기준을 직접 확인해 보고한다
   - 새 기능은 테스트를 먼저 작성한다

   ## 성능 규칙 (docs/PLAN.md의 성능 설계)
   - ccs <이름> 실행 경로는 10 ms 이하. 이 경로에서는 cobra·bubbletea·lipgloss·net/http를 쓰지 않는다
   - 패키지 init()에서 파일·터미널·네트워크에 접근하지 않는다. 무거운 초기화는 처음 쓸 때 한다
   - 실행 경로에서 읽는 파일은 config.toml 하나, 링크 확인은 lstat만
   - claude 실행은 항상 syscall.Exec, 후처리는 다음 실행 때
   - .claude.json은 통째로 파싱하지 않는다 (캐시 또는 스트리밍 디코더)
   - 네트워크 호출은 병렬 + 제한 시간 + 캐시
   - 실행 경로나 사용량 조회를 바꾸면 benchstat 결과를 커밋 메시지에 남긴다
   ```

3. Claude Code 실행 후 첫 프롬프트

   ```
   docs/PLAN.md와 CLAUDE.md를 읽고 Phase 0부터 시작해줘.
   실험은 /tmp 아래 임시 CLAUDE_CONFIG_DIR로만 하고,
   로그인이 필요한 단계에서는 멈추고 나에게 직접 로그인하라고 알려줘.
   ```

4. Phase가 끝날 때마다 커밋하고, 다음 Phase는 새 세션에서 "docs/PLAN.md의 Phase N을 진행해줘"로 이어갑니다. 진행 중 바뀐 결정은 PLAN.md에 바로 반영하게 하면 세션이 바뀌어도 맥락이 유지됩니다.


## 진행 기록과 결정

구현 중 계획과 달라진 점이나 계획에 없던 결정을 여기에 기록합니다.

- Phase 0: `ccam add`/`login`은 Claude Code 화면을 여는 대신 `claude auth login`을 실행합니다 (CLI 하위 명령으로 로그인 가능 확인).
- Phase 0: `mcp_strategy` 기본값은 `flag`. `--mcp-config`는 여러 번 줘도 모두 적용되고 `.claude.json`의 사용자 MCP와도 함께 로드됩니다.
- Phase 0: 기본 위치에서는 `.claude.json`이 `~/.claude` 안이 아니라 `~/.claude.json`에 있으므로, `import`는 이 파일을 프로필 폴더로 복사해야 합니다.
- Phase 1: 슬롯 번호는 비어 있는 가장 작은 번호를 씁니다 (삭제한 번호를 재사용).
- Phase 1: Phase 5 전까지 `ccam`만 입력하면 선택 화면 대신 목록을 보여줍니다.
- Phase 1: 실행 경로 측정 결과 프로세스 전체 2.5 ms (p95 3.0 ms), 바이너리 4.1 MB.
- Phase 2: Claude Code는 심볼릭 링크된 `settings.json`을 링크를 유지한 채 고쳐 씁니다 (플러그인 설치·해제로 확인). 링크 방식 공유가 안전합니다.
- Phase 2: 확장 기능 항목에 `output-styles/`, `rules/`도 포함합니다 (2.1.302에 존재).
- Phase 2: 공유를 켤 때 그룹에 아직 내용이 없으면 백업 없이 원본을 그룹으로 옮깁니다(첫 공유자). 이미 있으면 새 파일만 옮기고 겹치는 파일은 그룹 것을 유지, 내 것은 `.ccam-backup/`에 남깁니다.
- Phase 2: JSON 병합은 객체는 재귀 병합, 배열은 합집합, 값이 충돌하면 그룹 값을 유지합니다. `history.jsonl` 충돌은 줄 단위 병합이 기본입니다.
- Phase 2: 플러그인 `installPath`는 설치한 계정 폴더 경로로 저장됩니다. 그 계정을 지우면 다른 계정의 플러그인 경로가 깨지므로 `doctor --fix`가 그룹 폴더 경로로 바꿉니다.
- Phase 2: 실행 시 링크가 없기만 하면 바로 만들고, 실제 파일이 있는 등 데이터가 걸린 문제는 실행을 멈추고 `ccam doctor --fix`를 안내합니다. 실행 경로 벤치마크 63 µs/op (링크 확인 포함).
- Phase 3: 파일 잠금은 `gofrs/flock` 대신 `syscall.Flock`을 씁니다 (리눅스 전용이라 의존성 불필요). 잠금 fd의 close-on-exec를 풀어 `exec`된 claude 프로세스가 잠금을 계속 쥐게 하므로, 잠금이 잡혀 있으면 "그 계정이 실행 중"이라는 뜻입니다.
- Phase 3: `.claude.json` 잠금은 Claude Code와 같은 방식(`.claude.json.lock` 디렉터리, 10초 지나면 오래된 잠금)으로 잡습니다.
- Phase 3: 세션 안에서 `claude mcp add`로 추가된 서버는 실행 때 묻지 않고 한 줄 안내(`ccam mcp import <계정> <서버>`)만 보여줍니다. 실행 경로에서 입력을 기다리지 않기 위해서입니다.
- Phase 3: 이름이 겹치면 `.claude.json`의 계정 서버가 `--mcp-config`보다 우선하므로, `mcp import`는 그룹으로 복사한 뒤 계정 쪽 항목을 지웁니다 (백업 후, 실행 중이면 건너뜀).
- Phase 3: `.claude.json`의 키 하나만 꺼내는 바이트 스캐너를 만들었습니다. 1.6 MB 파일에서 json.Decoder보다 6.4배 빠르고(0.77 ms), 퍼징으로 encoding/json과 결과를 대조했습니다. `.claude.json`이 바뀐 직후 실행도 p95 5.5 ms.
- Phase 3: 완료 기준 확인 — 실제 Claude Code 2.1.302로 두 계정 모두 그룹 MCP 서버가 보임 (flag, sync 둘 다).
- Phase 4: `ccam next`는 마지막으로 쓴 계정의 다음 번호(순환)로 갑니다. 로그인 안 된 계정(`.credentials.json` 없음)은 건너뛰고, `--continue`면 같은 대화 내역 그룹의 계정만 고른 뒤 `claude --continue`를 붙입니다.
- Phase 4: `(그룹, 작업 폴더)` 잠금도 claude 프로세스가 쥡니다. 이미 잡혀 있으면 경고하고, 터미널이면 계속할지 묻고, 파이프 입력(`-p` 스크립트 등)이면 경고만 하고 진행합니다.
- Phase 4: 완료 기준 확인 — 실제 Claude Code로 1번 계정에서 시작한 대화를 `ccs next --continue`로 2번 계정에서 이어감.
- Phase 4.5: 사용량 표는 80열에 맞추려고 막대를 8칸으로 줄였습니다. 블록 문자(█░)는 한국어 로캘에서도 1칸으로 셉니다.
- Phase 4.5: 실제 계정 응답에는 `weekly_all`도 `seven_day`도 없고 모델별 `weekly_scoped`만 있었습니다. 이때 주간 칸은 `-`로 두고 `-v`에서 모델별 값을 보여줍니다.
- Phase 4.5: `--refresh`의 토큰 갱신은 실제 서비스로 확인하지 않았습니다 (refresh token이 바뀌어 실행 중인 세션이 로그아웃될 수 있어서). 해당 계정이 실행 중이면 갱신하지 않습니다.
- Phase 4.5: 확인 — 실제 계정으로 `ccs usage` 조회 성공, 실제 Claude Code 상태줄에서 `[계정] · 모델 · 5h N%` 표시와 캐시 저장 확인.
- Phase 5: Charm 라이브러리는 v2(`charm.land/bubbletea/v2`, `lipgloss/v2`)를 씁니다. v2가 Go 1.26 이상을 요구해서 `go.mod`의 Go 버전이 1.26이 됐습니다 (계획의 1.23에서 변경).
- Phase 5: `huh`는 쓰지 않습니다. huh가 끌어오는 클립보드 패키지의 `init()`이 PATH를 뒤져 WSL에서 모든 실행에 약 110 ms를 더했습니다. 추가 마법사는 Bubble Tea로 직접 만들었고, 패키지 init 비용이 5 ms를 넘으면 실패하는 테스트를 넣었습니다.
- Phase 5: 선택 화면에서 고른 동작(실행·추가·공유 변경)은 화면을 닫은 뒤 실행합니다. 공유 변경은 일반 터미널에서 이전 계획을 보여주고 확인을 받습니다.
- Phase 5: 확인 — 80×20 tmux에서 선택 화면·공유 화면·추가 마법사·번호 키 실행을 키보드만으로 확인. 첫 화면 100 ms 이내(teatest).
- Phase 6: `import`는 폴더를 옮기거나 복사하지 않고 제자리에 등록합니다. 토큰을 복사하면 refresh token이 바뀔 때 서로 로그아웃시키기 때문입니다. 기본 `~/.claude`를 가져오면 `~/.claude/.claude.json` → `~/.claude.json` 링크를 만들어 그냥 `claude`와 `ccs <이름>`이 같은 계정을 보게 합니다 (Claude Code가 이 링크를 유지하며 쓰는 것을 확인).
- Phase 6: PGO는 실행 경로 벤치마크 프로파일(`cmd/ccam/default.pgo`)로 적용했고 3% 빨라졌습니다. `CCAM_PPROF`는 `exec` 직전에 프로파일을 닫습니다.
- Phase 6: hyperfine 2.0은 JSON 형식이 바뀌어 `scripts/perf-check.sh`가 두 형식을 모두 읽습니다. 측정 결과 p95 `ccs --dry-run work` 4.2 ms, `ccs work` 4.4 ms, `ccs list` 3.9 ms, 최대 메모리 8 MB.
- Phase 6: Docker가 없어 우분투 24.04 컨테이너 대신 빈 HOME과 로컬 릴리스 서버로 `install.sh`를 확인했습니다 (설치 + 계정 2개 추가 0.2초, 체크섬 위조 시 설치 거부). 실제 컨테이너 확인은 남은 일입니다.
- Phase 6: `doctor`가 사용량 응답 형식 변경과, 확인된 Claude Code 버전(2.1.302)과 다른 버전을 알려 줍니다.
- 최종 검토: ccam이 붙이는 `--mcp-config <경로>`가 뒤따르는 프롬프트·하위 명령을 설정 파일로 삼키는 문제를 실제 Claude Code로 재현하고, `--mcp-config=<경로>` 한 인자로 바꿔 해결했습니다. 함께 고친 것: "내 것으로 덮기·병합" 전에 그룹 파일 백업, `AtomicWrite`가 심볼릭 링크를 따라가 씀(가져온 `~/.claude/.claude.json` 링크 유지), 가져온 계정은 `--refresh` 거부, `rename`·`remove` 때 플러그인 경로 갱신, dotfiles 같은 외부 링크 내용을 그룹으로 복사, JSON을 쓸 때 `&&`·`>`를 이스케이프하지 않음.
- 잔여 수정: 실행 중 판단을 잠금 fd 상속에서 "PID + 프로세스 시작 시각" 표시 파일로 바꿨습니다(claude가 띄운 백그라운드 작업이 잠금을 계속 쥐던 문제). 공유 변경이 중간에 실패해도 목표 설정을 먼저 저장해 `doctor --fix`로 마저 진행됩니다. 두 번째 계정이 확장 기능 공유에 들어오면 플러그인 목록을 합칩니다.
- 플랫폼: 계획의 "v1은 우분투만"을 넓혀 macOS와 다른 리눅스 배포판을 지원합니다. macOS는 로그인이 키체인에 있어 `security`로 읽기만 하고(이름 규칙은 docs/claude-layout.md), 세션 판단은 `kern.proc.pid` 시작 시각을 씁니다. 가져온 `~/.claude`에는 `CLAUDE_SECURESTORAGE_CONFIG_DIR=""`를 넘겨 그냥 `claude`와 같은 키체인 항목을 쓰게 합니다. 확인은 GitHub Actions의 macOS 러너와 데비안·알파인(musl)·페도라·아치 컨테이너에서 전체 테스트로 합니다. 실제 Mac에서 실제 로그인으로는 아직 확인하지 않았습니다.
- 2026-10-19: 소유자 요청으로 짧은 별칭 `ccs`를 없앴습니다. 모든 명령은 `ccam`입니다 (`ccam <이름>`, `ccam usage` 등). `ccam`이 더는 `~/.local/bin/ccs` 링크를 만들지 않고, shim 동기화(`add`·`import`·`rename`·`shims install`)와 `install.sh`가 ccam을 가리키는 예전 `ccs` 링크만 지웁니다. 일반 파일이거나 다른 곳을 가리키는 `ccs`는 건드리지 않습니다. 위 계획 본문의 `ccs` 표기는 당시 기록으로 그대로 둡니다.
- 2026-10-19: 소유자 요청으로 프로그램 출력을 모두 영어로 바꿨습니다 (도움말, 메시지, 오류, 질문, TUI, `install.sh`). 한글은 출력하지 않습니다. `internal/e2e/english_test.go`의 `TestSourceHasNoHangul`이 `cmd/`·`internal/`의 테스트 외 Go 소스(문자열·룬 리터럴은 이스케이프까지, 주석 포함)와 `install.sh`·`scripts/*.sh`에서 한글을 찾으면 실패하고, `TestOutputHasNoHangul`이 빌드한 바이너리로 모든 하위 명령의 도움말과 `list`·`usage`·`doctor`·`--dry-run`·오류 경로 출력을 검사합니다. 시간 표기는 `1h 40m`, `3d 6h`, `12m ago (cached)`이고, 예전 버전이 사용량 캐시에 남긴 한글 모델 이름은 읽을 때 `per-model`로 바꿉니다. 위 계획 본문의 한국어 출력 예시는 당시 기록으로 그대로 둡니다.
- 2026-10-19: 소유자 요청으로 `ccam migrate [폴더]`를 추가했습니다. 기존 Claude Code 설정(기본 `~/.claude`, MCP 서버는 `~/.claude.json`의 `mcpServers`)을 공유 그룹(기본 `default`, `--group`으로 변경)에 복사합니다. 옮기거나 링크하지 않고 복사만 하며 원본 폴더는 읽기만 합니다 (테스트가 원본의 해시·수정 시각을 전후로 비교). 기본 항목은 settings·memory·extensions·mcp이고, 대화 내역은 클 수 있어 `--history`를 줄 때만 복사합니다. 경로는 `share.Layout`만 보므로 `.credentials.json`·`.claude.json`은 어떤 경우에도 복사하지 않습니다. 그룹에 다른 내용이 있으면 `share`와 같은 선택지(keep group / use mine / merge JSON / merge by line)를 묻고, `--yes`면 그룹 것을 유지한 뒤 다시 고르는 방법을 알려 줍니다. 폴더 항목은 `share`처럼 그룹에 없는 파일만 더하고 겹치는 파일은 그룹 것을 유지합니다. 바뀌는 그룹 파일은 `<그룹>/.ccam-backup/<시각>/`에 남깁니다. 그룹에 복사해도 그 항목을 공유하는 계정에만 보이므로, 끝에 항목별로 공유 중인 계정과 `ccam share <이름> --<항목> on` 명령을 보여 줍니다. 첫 `ccam add` 때 `~/.claude`에 설정이 있으면 `ccam migrate` 안내 한 줄만 출력하고 자동으로 옮기지는 않습니다.
- 2026-10-19: 소유자 요청으로 단축 명령을 자동으로 만들지 않습니다. `ccam add` 마법사가 공유 항목 다음에 `Create a shortcut command for <name>? [y/N]`(기본 No)를 묻고, y면 `Shortcut name [cc<이름>]:`(예: work → `ccwork`, 쓸 수 없는 이름이면 기본값 없이 `Shortcut name:`)으로 이름을 직접 정하게 합니다. 사용자에게 보이는 예시는 모두 `ccwork` 형식이고 `claude<번호>`는 예전 링크 호환에만 남습니다. 터미널이 아니면 `--shortcut <명령>`을 줄 때만 만듭니다. 이미 있는 계정은 전용 명령 `ccam shortcut <계정> [명령] [--remove]`로 보기·만들기·이름 바꾸기·지우기를 합니다. 이름은 `[a-z0-9][a-z0-9._-]*`(64자까지)이고 `ccam`·`claude`·ccam 하위 명령, 다른 계정의 단축 명령, PATH의 다른 실행 파일을 가리는 이름은 이유와 함께 거절합니다. 단축 명령은 계정마다 하나로 `config.toml`의 `shortcut`에 저장하고, 설정 형식 버전을 2로 올렸습니다. 버전 1 설정은 CLI가 처음 읽을 때 디스크에 남아 ccam을 가리키는 `claude<번호>`(없으면 `claude-<이름>`) 링크를 그 계정의 단축 명령으로 기록하므로 기존 단축 명령은 그대로 동작하고, 그 전에도 실행 경로는 버전 1이면 예전 이름 규칙으로 계정을 찾습니다. 실행 경로는 `argv[0]`의 이름을 원래 읽던 `config.toml` 한 번으로 찾습니다(측정: `ccam` 경유 단축 명령 p95 4.7 ms, 예전 claude1 대비 중앙값 약 0.2 ms 차이). 설정에 없는 `claude<번호>` 이름으로 실행되면 다른 계정을 열지 않고 오류를 냅니다. `ccam shims install --names`(`claude-<이름>`)는 단축 명령 이름을 직접 정할 수 있게 되어 없앴고, `shims install`은 설정된 단축 명령 링크를 다시 만드는 일만 합니다. 링크 정리는 ccam을 가리키는 예전 `claude<번호>`·`claude-<이름>`·`ccs` 링크 중 설정에 없는 것만 지우고, 다른 파일과 사용자가 만든 링크는 건드리지 않습니다. `ccam import`도 단축 명령을 만들지 않습니다.
- 2026-10-19: 소유자 요청으로 예전 버전(v0.1.0, v0.2.0)과의 호환을 두지 않습니다. 현재 설계만 있습니다. 지운 것: 버전 1 설정의 `claude<번호>`·`claude-<이름>` 링크를 단축 명령으로 기록하던 `shim.Adopt`와 그 저장(`shortcut`의 "unchanged" 경로, `shims install`), 실행 경로가 버전 1 설정에서 예전 이름 규칙으로 계정을 찾던 부분, 설정 형식 버전(`version` 키와 "newer ccam" 검사; 이제 읽지도 쓰지도 않음), shim 동기화가 ccam을 가리키는 예전 `claude<번호>`·`claude-<이름>`·`ccs` 링크를 지우던 부분, `install.sh`의 예전 `ccs` 링크 삭제, 사용량 캐시의 한글 모델 이름을 `per-model`로 바꾸던 부분, 그리고 이것들의 테스트. 남긴 것: 단축 명령을 바꾸거나 지우거나 계정을 지우면 ccam이 만든 링크만 지우고(`shim.Remove`), `shims install`·`doctor --fix`는 빠진 링크를 만들기만 하며 다른 파일은 건드리지 않습니다. 설정에 없는 이름으로 실행됐는데 그 이름이 bin 폴더에서 ccam을 가리키는 링크면(손으로 `config.toml`의 `shortcut`을 바꾼 경우) 기본 계정을 열지 않고 `ccam: <이름> is not the shortcut of any account (see \`ccam list\`, \`ccam shortcut\`)` 오류를 냅니다. 사용량 응답의 예전 형식(`five_hour`·`seven_day`)은 Anthropic API 형식이라 계속 읽습니다.
- 2026-10-19: 소유자 요청으로 `ccam update [--check] [--version vX.Y.Z]`를 추가했습니다. 최신 릴리스는 GitHub API 대신 `https://github.com/jhyunwoo/ccam/releases/latest`의 리다이렉트(`/tag/<태그>`)로 알아냅니다 (API의 시간당 60회 제한을 피함, 10초 제한). 테스트와 미러용으로 `CCAM_RELEASES_URL`이 이 주소를 바꿉니다. `install.sh`의 `CCAM_BASE_URL`은 다운로드 폴더라 "최신" 위치가 없어 이름을 따르지 않았습니다. 실행 중인 버전(`cli.Version`)보다 새 릴리스가 없으면 `ccam <버전> is up to date.`, `--check`는 알려 주기만 합니다. 설치할 때는 `ccam_<os>_<arch>.tar.gz`와 `checksums.txt`를 동시에 받아(2분 제한) SHA-256이 맞을 때만 tar에서 `ccam`을 꺼내, 실행 파일(`os.Executable` + `EvalSymlinks`) 옆에 같은 권한의 임시 파일로 쓰고 이름 바꾸기 한 번으로 교체합니다(`fsutil.AtomicWrite`). 체크섬이 다르거나 파일이 없으면 아무것도 바꾸지 않습니다. 단축 명령은 이 경로를 가리키는 링크라 그대로 새 버전을 실행합니다. `--version`은 그 태그를 설치하며 이전 버전으로 돌아가는 데도 씁니다. 개발 빌드(`dev`)는 비교할 릴리스가 없어 `--version` 없이는 거절합니다. `/usr/bin` 같은 시스템 폴더에 있거나 `dpkg -S`가 소유를 확인한 바이너리는 apt에 맡기고 새 `.deb`를 받아 `sudo apt install ./ccam_<버전>_linux_<아키텍처>.deb`를 하라고 안내합니다. 폴더에 쓸 수 없으면 설치 스크립트를 다시 실행하라고 안내합니다. `--dry-run`은 최신 버전만 조회하고 받을 주소와 바꿀 경로를 보여줍니다. 업데이트는 이 명령으로만 하고, 다른 명령은 업데이트를 확인하지 않습니다 (실행 경로를 빠르게, 오프라인에서도 똑같이 두기 위해). 새 패키지 `internal/update`는 `cli`만 가져오고 실행 경로(`launcher`)는 쓰지 않습니다. `update`는 하위 명령이 되어 계정 이름으로 쓸 수 없습니다.
- 2026-10-19: 전체 점검과 정리. 모든 명령을 가짜 claude로 돌려 보고(82개 경우), 리뷰에서 나온 문제를 고쳤습니다. 동작이 바뀐 것: `--dry-run`을 지원하지 않는 명령(`add`·`remove`·`rename`·`use`·`login`·`logout`·`import`·`mcp add` 등)은 예전에 플래그를 무시하고 실제로 실행했는데, 이제 `--dry-run is not supported by …`로 거절합니다(허용 목록은 `cli.dryRunCommands`, `doctor --fix`는 점검만). `ccam run --dry-run <이름>`과 `ccam run --help`는 ccam이 처리합니다. 계정이 실행 중이면 `rename`·`remove`·`share`를 거절합니다. 브라우저 로그인이나 확인 질문처럼 오래 기다리는 명령은 저장 직전에 설정을 다시 읽어, 그사이 다른 ccam이 쓴 내용을 덮지 않습니다. `list --json`의 `share`는 항목 이름(`mcp`…`history`) → 그룹 또는 `local`입니다. `mcp import`는 그룹에 같은 이름의 다른 서버가 있으면 건너뛰고, `--force`면 `mcp.json`을 백업한 뒤 덮습니다. 초기화 시각이 지난 캐시 사용률은 0%로 봅니다(`next --auto`가 이미 초기화된 계정을 놓치던 문제). `config.toml`의 계정·그룹 이름을 읽을 때 검사해 폴더 밖을 가리키지 못하게 했습니다. 공유·이전 때 밖을 가리키는 상대 링크는 절대 경로로 바꾸고, 새 폴더는 0700으로 만듭니다. 실행 경로 벤치마크는 69.8 µs → 76.6 µs(+9.7%, 명시한 `claude_bin`이 ccam 자신인지 inode로 확인하는 비용), hyperfine p95 4.3~4.8 ms. cobra 템플릿(`SetVersionTemplate` 등)은 text/template을 끌어와 바이너리를 2 MB 늘리므로 쓰지 않습니다(`TestNoTextTemplate`).
- 2026-10-19: 소유자 요청으로 `ccam migrate`가 터미널에서 항목 옵션(`--settings`·`--memory`·`--extensions`·`--mcp`·`--history`)과 `--yes` 없이 실행되면 복사할 항목을 체크 목록으로 고르게 했습니다. 기본 선택은 예전과 같이 대화 내역만 빼고 전부이고, 원본 폴더에 그 항목이 없으면 `not found`로 표시합니다(`migrate.Found`: 파일은 lstat, MCP는 `.claude.json`의 `mcpServers`). Space로 바꾸고 Enter로 계획을 보며, Esc는 `Cancelled.`, 아무것도 고르지 않으면 `Nothing selected.`로 끝납니다. `--dry-run`에서도 고를 수 있습니다. 터미널이 아니거나 항목 옵션·`--yes`를 주면 예전과 같습니다. 체크 목록은 `ccam add` 마법사와 같은 컴포넌트(`tui.checklist`)를 씁니다.
- 2026-10-19: 소유자 요청으로 원격 서버(SSH)에서의 로그인을 돕습니다. `claude auth login`은 서버의 `http://localhost:<포트>/callback`에서 브라우저의 리다이렉트를 기다리는데, 브라우저는 사용자의 컴퓨터에서 돌아 그 주소가 열리지 않습니다. 그래서 `ccam add`·`ccam login`이 claude의 표준 입력을 직접 넘기지 않고 한 줄씩 전달하다가, `http://localhost|127.0.0.1|[::1]:<포트>/callback?code=…&state=…` 형태의 줄(스킴 생략 가능)이 오면 claude에 넘기지 않고 ccam이 서버에서 그 주소를 요청합니다(10초 제한, 리다이렉트는 따라가지 않음, 루프백 외 호스트는 받지 않음). 다른 입력(claude의 "Paste code here" 코드 등)은 그대로 claude에 갑니다. 확인: Claude Code 2.1.303의 `auth login`은 표준 입력이 파이프여도 같은 프롬프트로 기다립니다.
- 2026-10-19: 소유자 요청으로 `ccam migrate`가 복사한 MCP 서버의 저장된 OAuth 로그인(원본 `.credentials.json`의 `mcpOAuth`)도 복사합니다. 그룹에는 넣지 않고(로그인 파일은 계정마다 따로), 그 서버를 그룹으로 받는 각 계정의 `.credentials.json`에 계정에 없는 항목만 더합니다. Claude Code 2.1.303은 이 항목의 키를 `<서버 이름>|sha256({type, url, headers})의 앞 16자`로 만들어(바이너리에서 확인) 폴더와 무관하므로, 원본과 정의가 같은 서버(새로 복사, 이미 같음, use mine)에만 적용됩니다. 플러그인 서버(`plugin:` 키)는 원본에 `plugins/`가 있고 확장 기능을 복사할 때만 따라갑니다. 실행 중인 계정, 로그인 전 계정, 제자리 등록(import)한 계정(그냥 `claude`도 그 파일을 쓸 수 있음), macOS 키체인 로그인은 건너뛰고 이유를 보여 줍니다. 나중에 MCP 공유를 켠 계정은 `ccam migrate`를 다시 실행하면 받습니다.

## 2026-10-20 계획: Windows, 토큰 갱신 주소, 한도 재시도, 폴더별 계정

소유자 요청으로 비교 조사에서 나온 단점 네 가지를 구현합니다. 순서는 작은 것부터이고, 단계마다 테스트를 먼저 쓰고 통과시킨 뒤 다음으로 넘어갑니다.

| 단계 | 내용 | 확인 방법 |
| --- | --- | --- |
| A. 토큰 갱신 주소 | `usage.TokenURL`을 Claude Code 2.1.304가 쓰는 `https://platform.claude.com/v1/oauth/token`으로 바꿉니다(바이너리의 `TOKEN_URL`에서 확인). 429는 "로그인 다시"가 아니라 "잠시 뒤 다시"로 안내합니다. | 단위 테스트(가짜 서버 429·200), 실제 주소에 잘못된 토큰으로 요청해 엔드포인트가 응답하는지 확인(실제 토큰은 쓰지 않음) |
| B. 폴더별 계정 | `config.toml`에 `[[folder]] path, account`를 두고, 이름 없이 실행할 때(`ccam -p …`, `ccam run`, `ccam --dry-run`) 현재 폴더와 가장 길게 겹치는 폴더의 계정을 기본 계정보다 먼저 씁니다. 명령은 `ccam folder [이름] [폴더] [--remove]`. 실행 경로에서 읽는 파일은 여전히 `config.toml` 하나이고 `os.Getwd` 한 번만 더합니다. 선택 화면은 그 계정에 커서를 둡니다. 이름을 준 실행과 단축 명령은 그대로 그 계정입니다. | config·launcher 단위 테스트(하위 폴더, 겹치는 폴더, 경로 경계 `/a/b` vs `/a/bc`), e2e(`ccam folder`, `-p` 실행 시 고른 계정), 벤치마크 비교 |
| C. 한도 재시도 | `ccam --fallback <이름> -p …`(또는 `ccam run --fallback`): `-p`/`--print` 실행에서만 동작합니다. claude를 자식 프로세스로 돌려 표준 출력을 모아 두고, 0이 아닌 코드로 끝나면 그 계정의 사용량을 조회해 5시간·주간 한도가 찼을 때만 기록을 버리고 여유가 가장 많은 다른 계정에서 같은 명령을 다시 실행합니다(계정마다 한 번). 표준 입력은 먼저 다 읽어 두고 매번 다시 넣습니다. 대화형 실행은 지금처럼 `exec`이고, 대신 상태줄이 5시간이나 주간 사용률 90% 이상일 때 `→ ccam next --auto --continue`를 덧붙입니다. 백그라운드 감시는 하지 않습니다. | 가짜 claude가 계정별로 실패·성공하도록 하고 가짜 사용량 서버로 e2e(재시도, 한도가 아닌 실패는 재시도 안 함, 표준 입력 재전달, 종료 코드 전달, `-p` 없으면 거절), 상태줄 단위 테스트 |
| D. Windows | 아래 표. Linux·macOS 동작은 바꾸지 않습니다. | 이 컴퓨터(WSL2)의 Windows 11 호스트에서 교차 컴파일한 테스트 바이너리와 e2e를 실행, 실제 `claude.exe`로 `CLAUDE_CONFIG_DIR` 확인, CI에 `windows-latest` 추가 |

Windows에서 바뀌는 부분:

| 영역 | Linux·macOS | Windows |
| --- | --- | --- |
| claude 실행 | `syscall.Exec` | `exec`이 없어 자식 프로세스로 실행하고 기다린 뒤 종료 코드를 그대로 돌려줍니다. Ctrl+C는 콘솔이 claude에도 보내므로 ccam은 무시합니다. |
| 공유 링크 | 심볼릭 링크 | 심볼릭 링크를 먼저 시도하고, 권한이 없으면(개발자 모드 꺼짐) 폴더는 junction으로 만듭니다. 파일(`settings.json`, `CLAUDE.md`, `history.jsonl`)은 심볼릭 링크만 되므로 개발자 모드를 켜거나 그 항목을 `local`로 두라고 안내합니다. 점검은 junction도 링크로 봅니다. |
| 단축 명령 | `~/.local/bin/<이름>` 링크 | `~/.local/bin/<이름>.exe`. 심볼릭 링크, 안 되면 하드 링크. 하드 링크는 `ccam update` 뒤에 다시 만듭니다. |
| 잠금 | `flock` | `LockFileEx` |
| 실행 중 판단 | PID + 시작 시각 | 같음(`GetProcessTimes`). ccam이 claude를 기다리는 동안 살아 있으므로 표시 파일은 ccam PID를 씁니다. |
| 로그인 입력 가리기 | termios | 콘솔 모드(`ENABLE_ECHO_INPUT`, `ENABLE_LINE_INPUT` 끄기) |
| 상태줄 `--wrap` | `sh -c` | Claude Code처럼 Git Bash, 없으면 PowerShell |
| 상태줄 명령 경로 | 셸 따옴표 | `/` 구분자 경로(bash·PowerShell·cmd에서 모두 동작) |
| `--dry-run` 출력 | sh 형식 | PowerShell 형식 |
| 업데이트 | 이름 바꾸기로 교체 | 실행 중인 `ccam.exe`를 `ccam.exe.old`로 옮기고 새 파일을 놓습니다. `.old`는 다음 실행 때 지웁니다. 자산은 `ccam_windows_<arch>.zip` |
| 설치 | `install.sh` | `install.ps1`(SHA-256 확인, `~/.local/bin`, 사용자 PATH 추가) |
| 폴더 위치 | XDG | 같은 구조(`~/.config/ccam` 등, `%USERPROFILE%` 기준). Claude Code도 `%USERPROFILE%\.claude`, `%USERPROFILE%\.local\bin`을 씁니다. |
| 권한 점검(0600) | doctor가 확인 | Windows에는 해당 없음, 건너뜁니다 |
| 셸 자동 완성 | bash, zsh | powershell 추가 |

문서: README 두 개, 사이트의 설치·명령·FAQ·비교 페이지와 기능 페이지를 고치고 30개 언어로 번역합니다. 비교 페이지의 "Windows는 지원하지 않음"과 "Nothing runs between you and Claude Code"는 Windows 예외를 적어 고칩니다.

진행 기록 (2026-10-20):

- A. 토큰 갱신 주소: `usage.TokenURL`을 `https://platform.claude.com/v1/oauth/token`으로 바꿨습니다. 잘못된 토큰으로 두 주소에 요청하면 둘 다 JSON `rate_limit_error`(429)로 답해, 엔드포인트는 둘 다 살아 있습니다. 갱신 요청이 429를 받으면 `ccam login` 대신 "잠시 뒤 다시"를 안내하고 로그인 파일은 건드리지 않습니다(`TestRefreshRateLimitedSaysWait`).
- B. 폴더별 계정: `ccam folder`. 항목은 심볼릭 링크를 푼 절대 경로로 저장하고, 실행 때는 작업 폴더를 그대로 비교한 뒤 맞는 항목이 없을 때만 링크를 풀어 한 번 더 비교합니다(macOS의 `/var` → `/private/var`). 이름 변경은 항목을 따라가고, 계정 삭제는 그 계정의 항목을 지웁니다. 없는 계정을 가리키는 항목은 그 폴더에서 이름 없는 실행을 멈추고 `doctor`가 오류로 보고합니다. 측정: 항목 없음·불일치·일치 모두 hyperfine 평균 4.0~4.2 ms로 차이 없음.
- C. 한도 재시도: `ccam --fallback [이름] -p …`. 한도 판단은 Claude Code의 메시지(`hit your limit`, `usage limit reached`)나 사용량 조회 결과(5시간·주간 100%) 중 하나입니다. 다음 계정은 5시간 사용률이 가장 낮은 계정, 그다음 사용량을 알 수 없는 계정을 번호순으로 고르고, `-c`·`--continue`·`-r`·`--resume`이 있으면 같은 대화 내역 그룹만 봅니다. 실패한 시도의 출력은 버리고, 한도가 아닌 실패는 출력과 종료 코드를 그대로 넘깁니다. e2e는 가짜 claude(`FAKE_LIMITED`)로 재시도·입력 재전달·전부 한도·대화형 거절을 확인합니다. 상태줄은 5시간이나 주간 90% 이상이고 다른 계정이 있으면 `→ ccam next --auto --continue`를 덧붙입니다.
- 가짜 claude를 셸 스크립트(`testdata/fake-claude`)에서 Go 프로그램(`testdata/fakeclaude`)으로 바꿨습니다. 같은 e2e를 Windows에서도 돌리기 위해서입니다. e2e는 `CCAM_E2E_BIN`·`CCAM_E2E_FAKE`·`CCAM_E2E_ROOT`·`CCAM_E2E_RELEASES`로 미리 빌드한 바이너리를 받을 수 있어, Go가 없는 Windows 호스트에서도 돌아갑니다.
- D. Windows: 이 컴퓨터(WSL2)의 Windows 11 호스트에서 교차 컴파일한 모든 패키지 테스트와 e2e가 통과합니다. 실제 `claude.exe` 2.1.302로 확인한 것: `ccam work --version`과 `ccwork.exe --version`이 실행되고, `ccam work auth status`의 `configDirectory`가 ccam 프로필 폴더이며, `--dry-run`이 출력한 줄을 PowerShell에 그대로 넣으면 실행됩니다. 공유 항목은 실제 심볼릭 링크로 만들어지고 `doctor`가 통과하며, `ccam folder`가 동작합니다. 사용자의 실제 `C:\Users\biost\.claude`와 `.claude.json`의 수정 시각은 전후로 같았습니다. 상태줄 명령(`C:/…/ccam.exe statusline`, `~/…`)은 Git Bash와 PowerShell 양쪽에서 실행됩니다. `install.ps1`은 로컬 릴리스 서버로 설치·덮어쓰기(실행 중 파일은 `.old`로)·체크섬 위조 거부를 확인했습니다. junction 대체 경로는 심볼릭 링크 실패를 흉내 낸 테스트로 확인했고, `RemoveAll`이 junction 너머를 지우지 않는 것도 테스트합니다.
- Windows에서 확인하지 못한 것: 개발자 모드가 꺼진 실제 환경(이 컴퓨터는 심볼릭 링크가 허용됨, 테스트로 대체), 브라우저 로그인과 입력 가리기(대화형 콘솔 필요), 대화형 Claude Code 안의 상태줄 표시, `install.ps1`의 사용자 `PATH` 추가(실제 사용자 환경 변수를 바꾸므로 생략), ARM64.
- 성능: `BenchmarkLaunchPath` main 76.78 µs → 78.18 µs (+1.82%). 처음 구현에서 `share.Check`가 항목마다 `lstat`을 두 번 불러 +24%였고, 첫 `lstat` 결과를 재사용해 고쳤습니다. hyperfine p95 4.5~4.9 ms, 최대 메모리 8.3 MB.

## 2026-10-20 계획 2: clausona 비교에서 나온 보완

clausona(larcane97/clausona v0.12.0-beta) 조사에서 나온 단점을 보완합니다. 원칙은 그대로입니다: 로그인 토큰을 스스로 갱신하지 않고, 실행 경로는 10 ms 안, 셸 함수·백그라운드 프로세스 없음.

| 단계 | 내용 |
| --- | --- |
| 1. 고르는 규칙 | `config.toml`의 `auto_max_usage`(기본 100)와 `auto_strategy`(`headroom` 기본, `expiring`). 계정은 판단하는 모든 창(5시간, 주간, `--model`이 있으면 그 모델의 주간 창)이 임계값 아래면 "여유", 100% 미만이면 "넘침", 100%면 "가득". 여유 계정 중 전략으로 고르고, 없으면 넘침 계정 중 사용률이 가장 낮은 계정. `next --auto`·`--fallback`·`pick`이 같은 규칙(`usage.Policy`)을 씁니다. `next`와 `pick`은 `--max-usage`·`--strategy`로 덮어씁니다. |
| 1. 종료 코드 75 | 고를 계정이 없으면 EX_TEMPFAIL(75)로 끝냅니다(`next --auto`, `pick`, 모든 계정이 한도인 `--fallback`). |
| 1. `--wait[=시간]` | `--fallback`·`next --auto`·`pick`에서 계정이 없으면 가장 빨리 여유가 생기는 시각(막고 있는 창의 초기화 시각)까지 기다렸다가 다시 고릅니다. 기본 최대 5시간, 그 안에 생기지 않으면 75. |
| 1. 429 | 사용량 조회가 429를 받으면 `Retry-After`(없으면 5분) 동안 그 계정을 다시 조회하지 않고 저장된 값을 씁니다. |
| 2. `ccam pick` | 스크립트·병렬 작업자용. 규칙대로 고른 계정 이름을 출력(`--json`도). 잠금 아래에서 고르고, 최근 2분 안에 고른 계정은 뒤로 미뤄 동시에 시작한 작업자들이 서로 다른 계정을 받게 합니다. |
| 3. API 키 계정 | `ccam add <이름> --api --base-url … --key-from env:NAME|command:"…"`. 키는 실행할 때 그 출처에서 읽어 환경 변수로만 넘기고 파일에 저장하지 않습니다. 물려받은 인증·공급자 변수는 지웁니다. |
| 4. `ccam ext` | 읽기 전용 진단: 계정마다 로드되는 스킬·명령·에이전트·플러그인·MCP 서버·훅과 그 출처(그룹, 계정, 프로젝트), 깨진 링크, 여러 곳에 정의된 MCP 이름, 계정 사이 차이. |
| 5. Claude Code 플러그인 | 저장소의 마켓플레이스와 `ccam` 플러그인: 사용량 확인, 다음 계정, 작업자에게 계정 나누기를 알려 주는 스킬과 명령. |
| 6. 문서 | 기능 페이지(pick, API 키 계정, ext)와 바뀐 페이지, 30개 언어, 비교 페이지에 clausona. |

보류: Codex 지원(범위), 비용 집계(ccusage 안내), 쉬는 계정 토큰 자동 갱신(원칙).

진행 기록 (계획 2, 2026-10-20):

- 고르는 규칙: `usage.Policy`(`internal/usage/choose.go`)가 `next --auto`·`--fallback`·`pick`의 공통 규칙입니다. 여유(모든 창이 임계값 아래) → 넘침(100% 미만) → 가득(고르지 않음) 순이고, 전략 `expiring`은 5시간 창이 가장 빨리 초기화되는 계정을 고릅니다. 모델 창은 `--model` 값에 `opus`·`sonnet`·`haiku`·`fable`이 들어 있으면 이름에 같은 낱말이 있는 모델별 주간 창을 봅니다. `FreeAt`은 가득 찬 계정만 봅니다(넘침 계정은 어차피 고를 수 있으므로).
- `--wait`: 막고 있는 창의 초기화 시각 30초 뒤까지 자고 다시 고릅니다. 초기화 시각을 모르면 10분 뒤. `--fallback --wait`은 방금 한도에 걸린 계정이 60초 캐시에서 여유 있어 보일 수 있으므로 처음 한 번은 반드시 잡니다(바로 같은 계정을 다시 돌리는 반복 방지). 시계와 잠은 테스트에서 바꿉니다(`clock`, `sleep`).
- 종료 코드 75: `next --auto`·`pick`에서 고를 계정이 없을 때, `--fallback`에서 모든 계정이 한도일 때. 이전에는 `--fallback`이 마지막 시도의 종료 코드를 돌려줬습니다(동작 변경).
- 429: `<이름>.pause`에 다시 물을 시각(`Retry-After`, 없으면 5분, 최대 1시간)을 적고 그때까지는 `--no-cache`여도 묻지 않습니다. rename·remove가 함께 옮기고 지웁니다.
- `ccam pick`: 잠금(`picks.lock`) 아래에서 고르고 `picks/<이름>`에 시각을 적습니다. 2분 안에 고른 계정은 먼저 뺍니다. 같은 프로세스 안 동시 호출 3개가 서로 다른 계정을 받는 것을 테스트합니다.
- API 키 계정: `config.toml`의 `[profile.api]`(`base_url`, `key_from`, `auth`, `model`). 키는 실행 직전(`launcher.Ready`, dry run이 아닐 때)에 읽어 자식 환경 변수로만 넘기고, 물려받은 인증·공급자 변수 8개를 지웁니다. `command:` 출처는 dry run에서 실행하지 않습니다(e2e가 표시 파일로 확인). login·logout은 거절, usage는 `API`, 자동 선택 대상에서 빠짐.
- `ccam ext`: `internal/ext`가 읽기만 합니다. 공유 폴더 자체가 링크이면 `WalkDir`가 따라가지 않아 명령·에이전트가 빠지던 것을 실제 출력에서 발견해 고쳤습니다(링크를 먼저 풂).
- 플러그인: 저장소 루트 `.claude-plugin/marketplace.json`과 `plugins/ccam`(스킬 하나, `/ccam:usage`·`/ccam:ext`). `claude plugin validate --strict`로 둘 다 통과. 주의: `claude plugin init`은 현재 `CLAUDE_CONFIG_DIR`의 skills 폴더에 만들어서, 이 작업 중 공유 그룹에 생긴 `demo` 폴더를 지웠습니다. 플러그인은 손으로 쓰고 validate로만 확인합니다.
- 확인: 리눅스 전체 테스트, lint(리눅스·Windows), Windows 호스트 전체 테스트 통과. `BenchmarkLaunchPath` main 82.36 µs → 80.90 µs (~, p=0.161), hyperfine p95 5.1~5.7 ms.

## 2026-10-20 계획 3: 그룹, 전체 화면 대시보드, 기능 묶음

주인이 정한 것: 그룹 모델 B(레이어), 전체 화면 대시보드(탭), 숫자 키는 커서 이동·Enter로 실행, 기능 묶음 넷(이어가기 1·2·3·5, 계정 안전 6·7·환경 변수 경고, 사용량 4·9, 실행 8·10). 보고서의 나머지 추천(D2–D12, theme 자동 감지와 `theme` 키, 위저드의 API 단계, `group` 예약, 이름에서 정하는 그룹 색, 같은 변경에서 문서, 버그 먼저)은 추천대로 갑니다.

| 결정 | 내용 |
| --- | --- |
| 그룹 저장 | `[[group]] name, items, members, dir?`. 계정은 여러 그룹에 들 수 있지만 한 항목은 한 그룹에서만 받습니다(겹치면 Load 오류). `Profile.Share`는 메모리에서만 그룹으로부터 풀어 낸 값(값은 그룹 폴더 이름)이라 share.Check/Build/launcher/next는 그대로입니다. Save는 Share가 그룹과 어긋나면 내부 오류를 냅니다(그룹을 거치지 않은 변경을 잡는 안전장치). |
| 옛 형식 | `[profile.share]`만 있는 설정은 Load가 손실 없이 그룹으로 바꿉니다(폴더마다 같은 계정 집합의 항목을 한 그룹으로, 가장 큰 쪽이 폴더 이름, 나머지는 `<폴더>-<항목>`/`<폴더>-<n>`과 `dir`). 쓰는 것은 다음 저장 때이고, 그때 `config.toml.bak`을 한 번 남깁니다. 두 형식이 같이 있으면 오류. property test(2000회)로 모든 계정의 폴더가 그대로인지 확인합니다. |
| 그룹 엔진 | `internal/group`: 옛 설정과 새 설정을 비교해 항목이 바뀐 계정마다 share.Build 계획을 만들고, `share.Options.Pending`으로 앞 계정의 계획이 그룹에 넣을 것을 뒤 계정이 보게 합니다(첫 내용은 그룹 폴더 → `--from` → 기본 계정 → 번호 순). 실행 중인 계정이 있으면 거부, Windows에서 파일 링크가 안 되면 미리 거부(D11). 설정을 먼저 저장하고 순서대로 Apply(중간에 멈추면 doctor --fix가 마무리). |
| 그룹 사이 이동 | 다른 그룹으로 옮길 때 새 그룹 폴더가 비어 있으면 원래 그룹의 내용을 복사해 시작합니다(파일 항목, 그리고 MCP의 mcp.json). MCP 공유를 그만두면 ccam이 `.claude.json`에 복사해 둔 서버를 백업 후 지웁니다(D10). sync stamp에 그룹 폴더가 들어갑니다. |
| 명령 | `ccam group [list|show|add|set|join|leave|rename|remove]`. `set`은 `--add`/`--remove`/`--items`(pflag가 `-history`를 `-h`로 읽기 때문에 `+item -item` 대신 플래그). `join/leave <group> <account>...`로 그룹을 앞에 둡니다. rename은 설정만(폴더는 `dir`로 남음), remove는 계정이 있으면 `--leave` 필요, 폴더는 다른 그룹이 안 쓰면 휴지통으로. |
| 바뀐 명령 | `ccam share <계정>`은 읽기 전용(옛 플래그는 숨기고 group 안내). `ccam add`는 `--group`(반복)·`--no-group`, 기본은 default(없으면 처음 계정이 mcp·settings·memory·extensions로 만듦; 그룹은 있는데 default가 없으면 이름을 바꾼 그룹이 그 폴더를 쓰면 그 그룹, 아니면 아무 그룹도). `--share`는 숨기고 안내. migrate·mcp는 그룹 이름을 폴더로 풉니다. list와 TUI는 그룹 이름을 보여 줍니다. doctor는 계정이 아닌 멤버, 예약어가 된 계정 이름, 모르는 theme을 알립니다. ext는 그룹 이름으로 표시하고 그룹 항목의 문제는 한 번만 씁니다. |
| 계획 출력 | 경로를 데이터 폴더 기준 상대 경로로 쓰고, 같은 종류·같은 두 폴더 사이의 단계는 한 줄로 묶습니다(3계정 extensions 해제가 42줄 → 9줄). |
| 대시보드 | `ccam`(TTY)은 alt screen 탭 화면: Accounts·Groups·Folders·Extensions·Health. `internal/tui`의 `Backend` 인터페이스를 cli가 구현하고(명령과 같은 코드), 실행·추가(로그인)·로그인은 프로그램을 끝낸 뒤 cli가 하고 다시 대시보드로 돌아옵니다(실행만 끝). 테마는 Claude Code의 색 역할(suggestion #b1b9f9/#5769f7 등)을 따르고 오렌지와 ✻는 쓰지 않습니다. `theme` 키(auto 기본, dark, light, *-daltonized, *-ansi), auto는 `RequestBackgroundColor`. 그룹 색은 이름의 해시. |
| 키 | 숫자는 커서 이동(1초 안 연속 입력은 한 숫자, 맞는 번호가 없으면 새로 시작), Enter 실행, n 여유가 가장 많은 계정(next --auto 규칙), o 실행 옵션, u 사용량 상세, a 추가 위저드, l 로그인, s 그룹, d 기본, f 이 폴더, e 이름, c shortcut, x 제거(파괴적 확인, 처음 선택은 No), ? 도움말. 그룹 탭은 항목·계정 두 칸 편집기에서 겹치는 항목·계정을 이유와 함께 막습니다. |
| 위저드 | 이름 → 로그인 방식(지금 로그인 / API 키 / 나중에) → (API: 키 출처, 주소, 인증 방식, 모델) → 그룹(없으면 default가 공유할 항목) → shortcut → 요약. Esc는 한 단계 뒤로. `ccam add`(대화형)와 대시보드가 같은 위저드를 씁니다. |

진행 기록 (계획 3):

- 버그 1–5(보고서 1.2)는 그룹 작업 전에 고쳤습니다: usage의 "Most headroom"이 Policy를 따름, 좁은 폭 redraw, cache 모드의 로그아웃 표시, -v의 출처 줄, migrate의 없는 항목 체크. 6(공유 편집기 정렬)은 새 TUI로, 7(ext 반복)은 그룹 문제를 한 번만 씀으로 해결.
- `BenchmarkLaunchPath`(그룹 해석 추가 후) HEAD 82.18 µs → 82.16 µs (~, p=0.959). `config.Load` 5계정: 그룹 형식 23.5 µs, 옛 형식(변환) 31.1 µs.
- 환경 변수 경고: 로그인 계정을 실행할 때 `CLAUDE_CODE_OAUTH_TOKEN`·`ANTHROPIC_API_KEY`·`ANTHROPIC_AUTH_TOKEN`에 값이 있으면 stderr에 알립니다(getenv만, 파일 읽기 없음).
- 9 균형 전략: `auto_strategy = "balance"`(또는 `--strategy balance`)는 주간 창의 남은 양을 초기화까지 남은 날수로 나눈 값이 큰 계정, 실행 중인 ccam 세션마다 10씩 뺌. `next --auto`는 stderr에, `pick --json`은 `reason`에 고른 이유를 씁니다(모든 전략).
- Claude Code 확인(2.1.304, 읽기 전용 조사 6개, 실험은 scratch 폴더): `oauthAccount`의 accountUuid·organizationUuid·organizationName·organizationType(claude_pro/max/team/enterprise), `claude auth login --email`은 로그인 페이지 미리 채우기뿐, StopFailure(2.1.78+)의 `error`는 모든 한도에서 `rate_limit`이라 `last_assistant_message`("You've hit your session limit · resets …")로 구분, StopFailure 출력은 `terminalSequence`(OSC 9/99/777)만 쓰임, UserPromptExpansion(matcher `^ccam:switch$`)은 `continue:false`로 요청 전에 멈춤, `--resume <절대 경로.jsonl> --fork-session`은 현재 CLAUDE_CONFIG_DIR의 projects/<slug>/에 새 id로 복사, slug 규칙(UTF-16 단위마다 영숫자 외 '-', 200자 넘으면 앞 200자 + '-' + base36(abs(java hash))), `claude agents --json`은 계정 폴더마다 따로이고 supervisor를 띄우지 않음, `get_usage` 제어 요청(2.1.270+)은 Claude Code가 자기 로그인으로 사용량을 조회, file-history/·tasks/·paste-cache/는 세션 id 단위라 공유해도 안전하고 file-history가 없으면 다른 계정에서 /rewind 코드 복원이 실패.
- 6 조직 경계·7 로그인 가드: 로그인할 때 `[profile.login]`(account_uuid, email, org_uuid, org_name, org_type)을 기록. 자동 선택(next --auto, --fallback, pick, 대시보드 n, next --continue)은 같은 팀/엔터프라이즈 조직, 또는 개인 요금제끼리만. 같은 Claude 계정에 로그인한 두 폴더는 한도를 함께 쓰므로 서로 대신하지 않음. `--cross-org`/`cross_org = true`로 풂. 알 수 없는 계정은 어디에나 맞음. `ccam login`은 `--email`을 넘기고 로그인 뒤 기록과 비교(다르면 경고하고 되돌리는 방법 `ccam logout`→`ccam login`을 안내; 묻지 않는 이유는 로그인 중계 goroutine이 아직 stdin을 읽고 있기 때문), 같은 계정의 다른 폴더를 경고. `login --expired`. doctor가 기록과 다른 로그인, 같은 계정 두 폴더를 알림. list는 조직이 둘 이상일 때 Organization 열.
- 3 history 공유 없이 이어가기·2 크기 안내: `next --continue`는 모든 계정에서 이 폴더의 가장 최근 대화(또는 남은 메모)를 찾고, 새 계정이 그 폴더를 보면 `--continue`, 아니면 `--resume <파일> --fork-session`. 대화 크기(마지막 응답의 입력+캐시+출력 토큰)와 제목을 알리고, 조직이 다르면 캐시가 공유되지 않는다고 덧붙임. `internal/transcript`.
- 1 한도 훅·8 /ccam:switch: 플러그인 hooks/hooks.json이 `ccam hook stop-failure`·`ccam hook switch`를 실행. 한도면 `state/handoff/<계정>.json` 메모와 데스크톱 알림, 짧은 throttle·API 키 429는 무시. switch는 메모를 남기고 턴을 멈춤(실제 2.1.304에서 API 호출 0회로 확인). `next --continue`가 12시간 안의 메모를 한 번 쓰고(dry run은 남김), 지정한 계정으로 가며, 떠나는 계정은 --auto 후보에서 뺌. `relay = true`면 대화형 세션을 자식으로 실행해 switch 뒤 `ccam next --continue`로 이어 감(Unix는 훅이 CLAUDE_PID에 TERM, Windows는 /exit 뒤). 기본은 끔(옆에서 아무것도 돌지 않는다는 원칙).
- 4 토큰을 읽지 않는 사용량: `usage_source = "claude"`(또는 `--source claude`)면 계정마다 `claude -p --input-format stream-json --output-format stream-json --verbose --safe-mode --no-session-persistence`에 get_usage를 보내 응답을 읽음. 인증 변수는 지우고, 20초 제한, 캐시 키 `claude`. 기본은 계속 live.
- 5 이어가기 완성: history에 file-history/·tasks/·paste-cache/, settings에 keybindings.json. 나중에 더한 경로(`Late`)는 계정이 자기 사본을 가지고 있어도 실행을 막지 않고 doctor가 경고, `doctor --fix`나 다음 그룹 변경이 옮김. known에 daemon·jobs 등 2.1.304 항목 추가.
- 10 에이전트: `ccam agents [--all] [--json]`(계정마다 `claude agents --json` 병렬, 15초), `ccam attach <id>`(jobs/<id>로 계정을 찾아 `claude attach`).
- 검토 반영(리뷰 워크플로 16건 확인 + 나머지 직접 확인): 지운 계정이 그룹 멤버로 남던 문제, `dir = "local"` 거부, 같은 폴더·같은 항목을 두 그룹이 쓰는 설정 거부, 비어 있는 그룹 폴더도 원래 그룹 내용으로 시작, Late 항목의 다른 링크는 실행을 막지 않음, 그룹→그룹 MCP 이동 때 옛 그룹 사본 제거, 실행 중 계정의 doctor --fix는 QuickFix만, 조직 판단은 지금의 .claude.json 우선(세션 안 /login 반영), 대시보드: dry run이면 추가·로그인도 거부, 백엔드 출력은 버림(alt screen 보호), n이 next --auto처럼 조직·세션 규칙을 따름, 위저드 theme auto가 밝은 배경을 따름, 폴더 탭 열 맞춤, 빈 목록에서 space. API 키 출처 `command:`/`env:` 빈 값 거부. 사용량: 프로브에 WaitDelay 2초, `usage` 끝줄도 조직·세션 규칙, 설정의 `usage_source`는 claude일 때만 따름(cache는 --source 전용, doctor 안내와 일치), FormatChanged는 형식 오류에만, dry run은 Claude Code를 띄우지 않고 저장된 값만, WithoutAuth·API 계정이 지우는 변수에 `*_FILE_DESCRIPTOR`·`ANTHROPIC_UNIX_SOCKET`·`CLAUDE_CODE_USE_ANTHROPIC_AWS`/`_GOOGLE_CLOUD`/`MANTLE`/`GATEWAY` 추가.
- 이어가기 검토 반영: relay는 `CCAM_RELAY=<자기 PID>`를 넘기고 훅이 메모에 적은 값이 같을 때만 이어 가며, 그 메모를 숨은 플래그 `next --note <계정>`으로 정확히 넘김(같은 계정의 다른 세션·같은 폴더의 다른 계정 메모를 잘못 쓰던 문제). 상속된 CCAM_RELAY는 buildEnv가 지움. 훅은 `CLAUDE_PROJECT_DIR`(시작 폴더)를 적고, 메모는 대화 파일의 projects/<slug>로도 폴더를 맞춤(세션 안 cd). 공유 history에서는 `--continue` 대신 `--resume <id>`(폴더의 더 새 대화를 열지 않게). 메모의 대상 계정이 없어지면 경고하고 평소대로 고름. 메모는 실행 준비가 끝난 뒤에 지움(`launcher.LaunchThen`). `ccam agents`는 계정 조회가 실패하면 종료 코드 1. relay된 세션은 처음 인자(`--model` 등)를 넘기지 않음(문서화).
- 보류: 2단계 `--brief`(모델 없는 요약), 대시보드의 에이전트 탭. 실제 로그인이 필요한 확인(실제 get_usage 값, 실제 한도 메시지로 훅 분류, 실제 fork 뒤 cache_read)은 테스트 프로필 로그인 뒤.

## 2026-10-21: `ccam usage` 막대 표시

- 소유자 요청으로 `ccam usage`의 표를 계정별 블록으로 바꿨습니다. 계정 줄(번호, 이름, 기준 시각) 아래에 한도마다 한 줄씩 `5-hour`·`Weekly`·모델별 주간 창(예: `Fable`)을 20칸 막대, 퍼센트, `resets in …`으로 보여 줍니다(대시보드의 사용량 창과 같은 모양). 실제 계정들은 `weekly_all` 없이 Fable 주간 창만 있어 예전 표에서는 주간 칸이 `-`이고 Fable은 `-v`에서만 보였습니다. 이제 모델별 창은 항상 보이고, `-v`는 출처 줄만 더합니다. 이름표는 8칸에서 자릅니다. 80칸 안에 들어가며, 조회 중 다시 그리기는 줄 수가 늘기만 하므로 그대로 동작합니다. `--json` 출력은 바뀌지 않습니다. 사이트(30개 언어)의 출력 예시와 열 설명은 아직 예전 표입니다.

## 2026-10-21: 대시보드 Health 상자, 탭 설명, Accounts의 한도 막대

- 소유자 요청으로 대시보드(`ccam`)의 Health 탭을 계정별 상자로 바꿨습니다. 맨 위 한 줄에 `✔ General   ⚠ c1   ✔ c2 …`로 전체 상태를 요약하고, 상자마다 제목에 가장 나쁜 상태와 문제 수, 줄마다 점검 영역(Folder·Login·Share links 등)과 ✔/ℹ/⚠/✘를 보여 줍니다. 계정 상자는 Folder → Login → Share links 순서이고, 폴더 점검은 문제가 있을 때만 결과를 남기므로 문제가 없으면 `Folder OK` 줄을 넣습니다. 계정과 무관한 결과는 General 상자에 모읍니다. ↑/↓는 상자 사이를 움직이고 선택한 상자의 테두리를 강조색으로 그립니다. 이를 위해 `doctor.Finding`에 `Area`를 더했습니다. `ccam doctor`도 같은 요약 줄과 상자를 출력합니다(`tui.HealthReport`, 예전 `✓ 이름: 내용` 줄과 `Finding.String`은 없앰). 터미널이면 그 폭에 맞춰 줄을 바꾸고, 파이프로 보내면 색 없이 줄을 바꾸지도 자르지도 않으며 모든 상자를 가장 넓은 줄에 맞춥니다(grep으로 메시지를 찾을 수 있도록). 색은 터미널 자체 팔레트(`light-ansi`)이고 `NO_COLOR`를 따릅니다. 종료 코드와 `--fix` 안내 줄은 그대로입니다.
- 모든 탭의 이름 줄 아래에 그 탭이 무엇을 하는지 한 문장(`tabAbout`, 79칸 이하)을 흐리게 보여 줍니다.
- Accounts 탭의 사용량 열을 `5-hour`·`Weekly`·`Fable` 세 칸(6칸 막대와 퍼센트)으로 바꿨습니다. Fable 칸은 이름에 `fable`이 들어간 모델별 주간 창입니다. 사용량 상세 창의 `7-day`도 `Weekly`로 맞췄습니다.

## 2026-10-21: Health 탭에서 고른 상자만 수리

- 소유자 요청으로 대시보드 Health 탭의 `f`가 선택한 상자만 수리합니다. 계정 상자면 그 계정의 결과만, General 상자면 계정과 무관한 결과(플러그인 경로, 단축 명령)만 `ccam doctor --fix`처럼 고치고, 나머지 계정은 점검만 합니다. 문제가 없는 상자에서는 `nothing to repair in <이름>`만 보여 줍니다. 예전처럼 모두 고치는 키는 `F`입니다. 이를 위해 `doctor.Options.FixOnly`(계정 이름, 또는 `doctor.General`)를 더했고 `Backend.Doctor`가 그 값을 받습니다. `ccam doctor --fix` 명령은 그대로 전부 고칩니다.

## 2026-10-21: 대시보드의 업데이트 권유

- 소유자 요청으로 "ccam은 스스로 업데이트를 확인하지 않는다"는 2026-10-19 결정을 바꿨습니다. 대시보드(터미널에서 `ccam`)가 열릴 때마다 백그라운드에서 GitHub의 최신 릴리스를 묻습니다(`update.Updater.Newer`, `ccam update`와 같은 `/releases/latest` 리다이렉트, 10초 제한). 소유자가 고른 대로 하루 캐시나 끄는 설정은 두지 않았습니다. 첫 화면은 기다리지 않고, 오프라인이거나 개발 빌드면 아무것도 표시하지 않습니다.
- 새 버전이 있으면 제목 줄 아래에 `● ccam <새 버전> is available (you have <지금 버전>) · press U to update`를 보여 주고, `U`는 확인 창을 거쳐 `ccam update`와 같은 단계(`env.runUpdate`: 체크섬 확인, 한 번의 이름 바꾸기, Windows 단축 명령 다시 연결)로 설치합니다. 실행 중인 대시보드는 옛 바이너리이므로 "quit and start ccam again"을 안내합니다. apt로 설치한 경우 등 실패하면 `ccam update`와 같은 안내를 오류로 보여 주고 권유는 남깁니다. dry run에서는 설치를 거절합니다.
- 다른 명령(`ccam <이름>` 실행 경로 포함)은 여전히 네트워크에 접근하지 않습니다.

## 2026-10-21: ext가 skills/synced를 문제로 보지 않음

- 소유자가 `/ccam:ext`에서 본 `synced: no SKILL.md` 경고는 오탐이었습니다. `skills/synced/`는 Claude Code가 claude.ai에서 동기화한 스킬을 두는 폴더(계정마다 `<조직>_<계정>/`, 그 안에 `manifest.json`과 스킬 폴더)입니다. `ext.skills`는 `SKILL.md`가 없는 `synced`를 건너뜁니다. `SKILL.md`가 있으면 이름이 synced인 보통 스킬로 그대로 보여 줍니다. `ccam ext`, 대시보드 Extensions 탭, `/ccam:ext`가 같은 코드를 씁니다. `ccam doctor`는 이 검사를 쓰지 않습니다.

## 2026-10-22: Phase 1·2와 전체 오류 수정

- 한도 기록(Phase 1, D5는 모두에게): `ccam hook stop-failure`가 대화 기록 꼬리(1 MiB)에서 Claude Code가 거절한 요청의 행(`isApiErrorMessage`, `apiError: "usage_limit_reached"`, 객체인 `apiErrorParams.rate_limit_info`의 `status: "rejected"`, main thread만)을 `transcript.LastLimit`으로 읽고, 창이 five_hour·seven_day·seven_day_opus·seven_day_sonnet이면 `state/usage/<이름>.limit.json`(`{"at", "windows": {창: reset}}`, 합치기·지난 창 삭제·0600·AtomicWrite)에 기록합니다. 훅이 행보다 먼저 시작할 수 있어 100 ms 간격으로 1.5 s까지(`limitPoll`) 다시 읽고, 행이 없으면 지금처럼 문장으로만 메모·알림을 남깁니다. `ccam next --continue`가 한도 메모로 이어 갈 때 행을 다시 읽어 기록을 채웁니다(dry run은 쓰지 않음). 행은 대화의 마지막 턴을 끝낸 것만 셉니다: 그 뒤에 사람의 프롬프트(origin 없음·human, isMeta 아님, tool_result 아님)가 있으면 그 프롬프트가 연 턴의 한도가 아닙니다. 훅은 또 행의 문장(텍스트 블록을 줄바꿈으로 이은 것)이 입력의 `last_assistant_message`와 같을 때만 받습니다(그 값이 비어 있으면 마지막 턴을 끝낸 행을 받습니다). 공유 history에서 앞 계정의 거절 행이 다음 계정의 throttle 정지에 기록되던 문제(검토에서 발견)를 둘 다 막습니다. 메모는 문장만으로 종류를 알면 행을 기다리기 전에 씁니다(Claude Code가 먼저 닫혀도 메모는 남음). 조직 정지 문장("Your org is out of usage", "Your group's usage limit is set to $0", "Your usage allocation has been disabled by your admin", "This service is disabled for your org")이면 기록하지 않습니다: 관리자가 언제든 풀 수 있습니다. 같은 "You've hit your" 지출 한도(개인·팀·조직·채널)는 창이 실제로 가득 찬 것이므로 기록합니다. Fable 허용량(seven_day_overage_included)과 overage는 기록하지 않습니다(D10). `ccam login`이 다른 Claude 계정으로 로그인하면(앞의 기록된 로그인이나 `.claude.json`과 accountUuid가 다르거나 알 수 없으면) 그 폴더의 기록을 지웁니다. Anthropic이 한도를 일찍 풀어 준 경우는 알 수 없어 기록의 reset까지 100%로 남습니다.
- `usage.Fetch`가 모든 출처(60초 live 캐시, claude 프로브와 그 캐시, 저장값, statusline) 위에 기록을 덮어 그 창을 reset까지 100%·Known으로 보입니다. opus·sonnet은 이름에 그 계열이 든 Scoped 창, 없으면 새 창. API·로그아웃 계정은 그대로이고, 저장값이 전혀 없으면 기록만으로 보입니다(`source: "limit"`, `(cached)`, -v와 대시보드에 "the usage limit Claude Code reported"). 그래서 `next --auto`·`pick`·`--fallback`·`ccam usage`의 추천 줄이 방금 멈춘 계정을 reset 전에 다시 고르지 않습니다. pool 규칙(D12)은 그대로입니다. `CachePaths`에 들어가 rename·remove가 옮기고 지웁니다. `BenchmarkFetchCache`(저장값 5계정, 기록 없음·있음)를 더하고 scripts/bench-compare.sh의 `pkgs`에 `./internal/usage/`를 넣었습니다. 기록 확인 비용은 계정마다 파일 하나(없으면 약 4 µs, 있으면 읽고 해석해 약 14 µs)이고 `ccam usage --source cache --json`(5계정) hyperfine은 전후 5.3-5.7 ms로 차이가 잡음 안입니다.
- 훅은 `agent_id`가 있으면 아무것도 읽지 않고 끝납니다(subagent마다 오는 StopFailure). `CLAUDE_CODE_SESSION_ATTENDED == "0"`이거나 `CLAUDE_CODE_ENTRYPOINT`가 `sdk-`로 시작하면(-p, 백그라운드) 메모도 기록도 남기지 않습니다. 계획 4.2의 순서대로 -p 작업자의 한도는 기록하지 않습니다. 앞의 것만으로는 그 변수가 없던 옛 Claude Code의 -p가 남으므로 entrypoint도 봅니다(`pick`·`--fallback` 작업자의 메모가 사람의 `next --continue`를 가로채던 문제). 입력의 `effort.level`을 읽어 둡니다(Phase 2가 넘김). 알림의 reset은 행의 `resetsAt`을 `handoff.FormatReset`(24시간 안 `3:45pm`, 넘으면 `Oct 24, 9am`)으로 쓰고, 행이 없으면 문장의 reset에서 ` (Asia/Seoul)` 꼬리를 떼어 겹괄호를 없앱니다.
- `handoff.Classify`(classify.go): Claude Code 2.1.306이 한도로 세는 문장 접두어 목록과 `<모델> requires usage credits.` 형식을 따르고 종류는 account·model·credits·org, throttle·API 키 429는 ""입니다. 창 이름이 대문자로 시작하면(`Opus limit`) model, 지출 한도·예산(`org's monthly spend limit`, `team's shared budget` 포함)과 크레딧·좌석 문장은 credits, 위의 조직 정지 넷만 org입니다(계획 4.2의 분류). launcher가 handoff를 import해 실행 경로의 init에 들어가므로 정규식 없이 비교합니다. `LimitKind`는 이를 감싸 session·weekly·usage·model·spend·org를 돌려주며, 맨 "You've hit your limit"·"usage limit"(이제 model이 아님)·"You've reached your Fable limit"·크레딧·조직 문장을 이제 인식합니다.
- `--fallback`은 `limitText` 대신 `Classify`로 출력의 줄과 JSON 줄(`--output-format json`, stream-json)의 `result`, 그리고 `<synthetic>` 모델(Claude Code 자신)의 메시지를 봅니다. text와 json 출력의 줄과 `result`에는 Claude의 답도 들어 있어서, 한도 문장처럼 시작하는 답 줄도 셉니다(실패한 실행에서만 봅니다). stream-json에서 `<synthetic>`이 아닌 메시지만 빼고 봅니다. 사용량으로는 `Policy.Full`(5시간·주간·`--model` 창)로 판단하고, 5시간 사용량을 몰라도 아는 창이 100%인 계정(기록만 있는 주간 한도 등)은 "모르는 계정"으로 시도하지 않습니다. 흔한 "session limit" 문장과 `--model opus`의 Opus 주간 한도를 놓치던 문제입니다. fakeclaude에 `FAKE_LIMIT_TEXT`를 더했습니다.
- transcript: `LastLimit`, `PermissionMode`(permission-mode 행과 사람 프롬프트 행 중 새 값, Phase 2가 씀), `Model`(`<synthetic>` 제외), 꼬리 읽기 공유. `Size`가 `<synthetic>` 행을 건너뛰어 한도 뒤에도 크기 줄이 나옵니다. `Bridged`는 쓰는 곳(Phase 3, D11)이 없어 넣지 않았습니다. fixture `internal/transcript/testdata/limit-2.1.304-team.jsonl`·`limit-2.1.306-five_hour.jsonl`은 실제 행의 키와 `rate_limit_info` 값만 옮기고 id·경로·문장은 자리표시입니다.
- 캐시 안내는 pool 대신 OrgUUID를 비교합니다. 개인 요금제는 각자 조직이라 개인↔개인 이동에도 나옵니다. `ParseLive`가 `extra_usage.is_enabled`를 `Limits.Credits`(JSON `credits`)로 읽습니다. 선택에는 아직 쓰지 않습니다(D4는 Phase 3). macOS `creds.Has`는 `Read`와 같은 3초 제한을 둡니다.
- 사용량 오류 수정: 60초 캐시도 지금 기준으로 판단합니다(`readCache`가 `as(now)`, reset 지난 창은 0%; `--wait`가 10분 또는 다른 계정의 reset까지 더 자던 문제). 미래 시각 캐시와 pick 표시(시계가 뒤로 감)는 신선하지 않습니다. 조회가 실패할 때 더 새 statusline 캐시가 live 값을 통째로 대신하던 것을, 가장 새 조회 값 위에 statusline이 아는 5시간·주간 창만 덮도록 바꿨습니다(모델별 창 유지). 음수 퍼센트의 표 panic을 막고, `percent: null`은 0%가 아니라 모름으로 읽습니다. 계정이 없을 때 `usage --json`은 `[]`, `ext --json`은 `accounts: []`인 보고를 냅니다. 짧은 터미널에서 화면보다 긴 다시 그리기는 멈췄다가 끝에 한 번 그립니다(`liveTable`). 추천 줄은 headroom 전략일 때만 `Most headroom`이고 다른 전략이면 `→ next --auto picks <이름>: <이유>`입니다. claude 프로브가 `rate_limits_available: true, rate_limits: null`(Claude Code의 조회 실패)을 "no plan limits"로 알리던 것은 오류로 바꿨습니다. 이 경우 pause 파일은 쓰지 않습니다: 응답만으로는 429와 네트워크 오류를 구분할 수 없습니다. `TestStatuslineCollectsAndPrints`(와 e2e의 영어 검사)가 fixture의 고정 reset 시각을 지금 뒤로 옮겨 씁니다(2026-10-22 02:00 UTC부터 실패).
- Phase 2 메모: 세션마다 `state/handoff/<계정>/<세션 id>.json` 하나입니다(id의 `[A-Za-z0-9_-]` 밖 문자는 `_`, 비면 `unknown`). 필드에 `child`(relay가 띄운 claude, `CLAUDE_PID` 또는 Claude Code가 스스로 다시 띄웠을 때 그 부모), `stopped`(훅이 TERM으로 끝냄), `effort`, `window`·`resets_at`·`limit_at`(한도 행), `chosen`(Phase 3이 쓸 대상, relay의 hop만 따름)을 더했습니다. `Save`는 그 계정의 12시간 넘은 메모를 지우고, `LoadFile`은 `state/handoff/<계정>/` 아래 파일만 읽고, `Remove`는 그 파일만 지우며, `ForFolder`·`ForRelay`는 계정 폴더만 봅니다. 466행의 결정대로 옛 `<계정>.json`은 읽지도 쓰지도 않습니다. 업데이트 전에 남은 메모는 무시되고(수동 `ccam next --continue`는 그 폴더의 마지막 대화를 순번대로 이어 감), 업데이트 전에 시작한 relay는 새 메모를 찾지 못하므로 새 훅이 그 세션을 끝내지 않도록 `CCAM_RELAY`에 프로토콜(`2:<pid>`)을 넣었습니다. 옛 형식이면 `/ccam:switch`가 /exit 안내만 합니다.
- relay(Phase 2): `Plan.Run`이 자식 pid, relay 자신이 받은 HUP·TERM·QUIT(`atomic.Bool`), 마지막 SIGINT 시각(`atomic.Int64`)을 기록합니다(전달 동작은 그대로). claude가 끝나면 `handoff.ForRelay`(같은 relay 값, 그 claude 또는 child 0, 시작 뒤)로 자기 메모만 찾고 순수 함수 `hopOK`가 계획 4.4의 조건(switch이거나 chosen 있는 limit, child 일치(0은 stopped 아님만), stopped면 143 아니면 0, 바깥 신호 없음, 메모(limit은 한도 행) 뒤 Ctrl+C 없음, `term.IsTerminal(stdin)`)을 모두 볼 때만 같은 PID로 `ccam next --continue --note <메모 경로> [--auto] -- <넘길 인자>`를 exec합니다. 종료 중 Ctrl+C면 "switch cancelled …", 그 밖에 메모가 기대한 종료 코드가 아니면(사용자가 먼저 /exit, 다른 코드로 끝남) "Claude Code closed before ccam moved the conversation …"를 알리고 메모를 남깁니다. Windows의 `execSelf`는 자식 argv[0]을 `ccam`으로 둡니다(단축 명령으로 시작하면 `os.Executable()`이 단축 명령 파일이라 자식이 그 계정의 claude를 띄우던 문제, 예전부터 있던 문제). `relayable`은 `term.IsTerminal`(/dev/null은 relay 안 함)을 쓰고 `claude remote-control` 서버에는 relay가 없습니다.
- 넘길 인자(`launcher.CarryArgs`): 계획 4.5의 허용 목록(2.1.308에 있는 `--plugin-url`도 `--plugin-dir`처럼 넘김)을 Claude Code 2.1.308 `--help`의 값 개수대로 읽습니다(변수 인자는 첫 값은 무엇이든 받고 그 뒤는 다음 플래그까지, `=` 형식은 값 하나, 값 하나짜리는 `-`로 시작해도 값, `--` 뒤 전부 버림). 원래 프롬프트·세션 선택(`-c`, `-r`, `--fork-session`, `--session-id`, `--from-pr`, `--teleport`)·resume가 복원하는 것(`--model`, `-n`, `--agent`)은 조용히 버리고, 그 밖에 버린 플래그(`--worktree`, `--debug`, `--remote-control`, `--tmux`, `--bg`, 모르는 플래그)는 `ccam: not carried over: …` 한 줄로 알립니다. 변수 인자 바로 뒤의 프롬프트는 Claude Code도 그 값으로 읽었으므로 그대로 값으로 넘깁니다. `WithState`는 대화 기록의 권한 모드(`transcript.PermissionMode`)를 `--permission-mode`·`--dangerously-skip-permissions` 대신 붙이고(bypass를 허락했거나 bypass로 시작한 세션은 `--allow-dangerously-skip-permissions`도), 메모의 노력 수준(훅 입력 `effort.level`, 없으면 `CLAUDE_EFFORT`)을 `--effort` 대신 붙입니다. 2.1.308은 `--permission-mode`에 acceptEdits·auto·bypassPermissions·default·dontAsk·plan·manual 밖의 값이면 종료 1로 끝나므로(확인) 그 밖의 모드는 넘기지 않고 알림 줄에 넣습니다. 이어 가기 프롬프트는 넣지 않았습니다(D3·Phase 3이 정함, 코드 경로도 두지 않음).
- hop 모드 `ccam next`(`--note <경로>`): 그 메모 파일만 읽고 `launcher.Unattended`를 켭니다. Target(switch) 또는 Chosen으로만 가고 다시 고르지 않으며 그때는 `candidates`의 `creds.Has`를 건너뜁니다. 메모가 없거나 오래됐거나 그 계정이 없으면 `this session's note is gone …`, 대상이 없으면 `the note names p2, which is no longer an account …`로 종료 1이고 메모는 남습니다. 수동 경로는 Chosen을 무시합니다. `Unattended`면 `historyCheck`가 경고 뒤 `ccam is carrying its own conversation on, so it does not ask.`로 묻지 않고, 준비 콜백 직후 claude 시작 전에 터미널에 남은 입력을 버립니다(Linux `TIOCINQ`·`TCFLSH TCIFLUSH`, macOS는 x/sys에 없는 `FIONREAD`(0x4004667f)·`FREAD`(1)을 정의해 `TIOCFLUSH`). 줄 모드에서는 끝난 줄만 세므로 알림(`what you typed during the switch was discarded.`)은 Enter까지 친 경우에만 나오고, 버리기는 언제나 합니다.
- `/ccam:switch`(`hookSwitch`): `CCAM_RELAY`가 `2:<pid>`이고 `CLAUDE_PID`의 부모가 그 relay이거나(또는 같은 실행 파일인 부모의 부모가 relay) 할 때만 child·stopped를 쓰고 0.3 s 뒤 TERM(`endClaude`, 테스트가 바꾸는 변수)을 보냅니다. 옛 relay나 relay의 자식이 아닌 claude(Bash 도구 안의 claude가 상속한 값)는 relay 값을 쓰지 않고 /exit 안내만 합니다. Windows나 `CLAUDE_PID`가 없는 Claude Code에서는 relay 값만 써서 /exit 뒤 relay가 이어 갑니다(`hopOK`의 child 0·비-stopped·0 행). 아무도 앉아 있지 않은 세션(`CLAUDE_CODE_SESSION_ATTENDED=0`·`sdk-` entrypoint: -p, 백그라운드, 팀원)은 relay가 돌리는 세션이 아니므로 끝내지 않고, 대화 기록 파일이 아직 없으면(이어 갈 대화가 없음) 메모도 TERM도 없이 `ccam <계정>`을 안내합니다. 계정을 지정하지 않은 relay hop은 `--auto`로 가므로 안내가 "the account with the most room"이고, 그 선택은 대화 기록의 마지막 모델(`transcript.Model`)의 주간 창도 봅니다(hop의 인자에는 `--model`이 없음). 확인용으로 `internal/session`에 `Parent`·`Exe`(Linux `/proc/<pid>/stat`·`/proc/<pid>/exe`, macOS `kern.proc.pid`·`kern.procargs2`, 그 밖 false)를 더하고 `StartTime`을 공개했습니다.
- 오류 수정(history 확인): `askTTY`·`confirm`이 `os.ModeCharDevice` 대신 `term.IsTerminal`과 터미널의 foreground 프로세스 그룹이 자기 것인지(`TIOCGPGRP`)를 봅니다. Claude Code의 Bash 도구·cron·`&`가 주는 /dev/null stdin에서 `-p` 작업자가 "cancelled"로 끝나던 문제, 터미널의 백그라운드 작업이 질문을 읽다 SIGTTIN으로 멈추던 문제입니다. 새 `-p` 대화(`-c`·`--continue`·`-r`·`--resume`·`--session-id`·`--from-pr`·`--teleport` 없음)는 다른 대화를 섞을 수 없어 경고도 질문도 없이 표식만 남기고, `--version`·`--help`·대화를 열지 않는 하위 명령(`mcp`, `auth`, `plugin` …, 2.1.308 목록)은 검사도 표식도 없습니다. 새 대화형 세션은 그대로 묻습니다(/resume 선택기로 다른 계정이 연 대화를 열 수 있음). 잠금은 심볼릭 링크를 푼 실제 폴더로 겁니다(Claude Code의 `projects/` 이름과 같음).
- 오류 수정(`next --continue`): 폴더의 대화는 파일 mtime이 아니라 마지막 프롬프트·응답 시각으로 고르고(`transcript.Latest`, mtime은 그 시각의 상한으로 읽기를 일찍 멈추는 데만 쓰고 초 단위 파일 시각을 위해 2초 여유), 프롬프트도 응답도 없는 세션(/mcp·/usage·/status만 한 세션, 빈 파일)은 건너뜁니다. 메모의 2분 규칙도 그 시각으로 봅니다: Claude Code는 세션이 끝날 때 cost-state·last-prompt 행을 쓰므로 /exit가 메모보다 2분 넘게 늦으면 `/ccam:switch` 대상과 한도 계정 제외가 무시되던 문제입니다. `-p` 작업자 기록(entrypoint sdk-cli)은 건너뛰지 않습니다: claude.ai/code에서 사람이 쓴 대화도 sdk-cli로 남습니다. 공유 history에서 대화의 주인은 계정마다의 `.claude.json` `projects[*].lastSessionId`가 그 대화인 계정 중 마지막에 쓴 계정이고(Claude Code가 세션 비용을 저장할 때 씀, 2.1.308 바이너리에서 확인), 없으면 예전처럼 마지막에 쓴 계정입니다. `ccam rename`은 메모의 계정 이름, 대화 경로의 계정 폴더, 다른 메모의 target·chosen도 고칩니다.
- 플러그인: SKILL.md가 `/ccam:switch`(relay면 스스로 이어 감)와 /exit 뒤 `ccam next --continue [--auto]`를 안내하고 공유 history가 없어도 Claude Code가 대화를 복사한다고 씁니다("must share" 삭제). commands/switch.md는 훅이 돌지 않았으면 이름 준 계정을 ccam이 알 수 없다고 안내합니다. 설치된 플러그인이 새 문장을 받도록 plugin.json을 0.2.1로 올렸습니다. 훅 테스트는 TERM·CCAM_RELAY·CLAUDE_PID·CLAUDE_EFFORT를 고정합니다(rxvt TERM이나 실행 중인 세션의 변수에 따라 실패하던 문제).
- 실행 중 판단(오류 수정): 확인을 하나로 모았습니다. `session.InUse(표시 폴더, 계정 폴더)`는 ccam의 표시 파일에 더해 Claude Code가 계정 폴더에 스스로 남기는 기록을 봅니다: 세션마다 `sessions/<pid>.json`(대화형, `-p`, 백그라운드 작업자; 그냥 `claude`·IDE로 띄운 것도), 백그라운드 세션(`--bg`, `claude agents`) 뒤의 daemon은 `daemon.lock`(이 daemon은 로그인을 스스로 갱신하고 몇 시간씩 삽니다). 기록은 그 pid(1보다 큼)가 살아 있고 시작 시각(`procStartFt`, 없으면 `procStart`; Linux는 `/proc/<pid>/stat` 22번째 필드로 ccam의 값과 같음, macOS는 `ps -o lstart=`의 C 로캘·UTC 문자열, Windows는 FILETIME; macOS·Windows는 1초 안)이 맞을 때만 실행 중으로 셉니다. 시작 시각이 없거나(Claude Code의 `ps` 호출은 1초 제한) 비교할 수 없는 형식(Windows의 PowerShell 대체 경로가 쓰는 .NET ticks)이면, 그 프로세스가 기록의 `startedAt`보다 1분 넘게 늦게 시작하지 않았을 때만 셉니다(시계 이동 여유). 그래서 강제 종료로 남은 기록이나 재사용된 pid는 계속 막지 않습니다. 이 ccam이 직접 띄운 프로세스(`usage_source = "claude"`의 조회, `-p`도 기록을 남김)의 기록은 세지 않습니다(Windows는 부모를 알 수 없어 셈). Claude Code의 기록은 읽기만 하고 지우지 않으며, 64 KiB 이하 일반 파일만 엽니다(FIFO에서 멈추지 않게, 옆의 `<pid>.<hex>.key`는 열지 않음). `launcher.Running(p, 이름, 폴더)`가 이것을 감싸고 rename, remove, 대시보드의 삭제·이름 바꾸기, 그룹 변경(CLI·대시보드), doctor --fix, mcp import, Remote Control 사본 갱신, sync 전략, usage --refresh가 모두 씁니다. 제자리 등록(import)한 계정의 rename·remove는 폴더를 옮기지 않지만 같은 확인을 써서, 그냥 `claude`가 그 폴더에서 돌아도 거절합니다(안전한 쪽). 대시보드의 running 표시도 같습니다. balance 전략과 대시보드 n이 쓰는 세션 수는 그대로 ccam 표시만 셉니다(선택 규칙은 바꾸지 않음). logout은 같은 확인으로 실행 중이면 그 세션도 로그아웃된다고 알리고 묻습니다.
- 실행 경로: `prelaunch`가 매번 읽던 표시 폴더를 이제 읽지 않고, `.claude.json`을 고쳐 쓰는 두 경우(`mcp_strategy = "sync"`, Remote Control 사본 질문)에만 위 확인을 부릅니다. 계정 폴더의 기록을 읽는 비용은 그 두 경우에만 듭니다. BenchmarkLaunchPath(dry run): 이 작업 전 트리와 번갈아 10회씩 117.0 µs → 114.6 µs(~, p=0.315), scripts/bench-compare.sh HEAD는 20% 넘게 느려진 것 없음.
- 표시 파일 위치: `$XDG_RUNTIME_DIR/ccam` 대신 항상 `~/.local/state/ccam/locks`(`XDG_STATE_HOME`을 따름, `CCAM_HOME`이면 `<root>/run`)입니다. cron·ssh·su·서비스의 터미널(code-server)·다른 곳에서 띄운 tmux는 XDG_RUNTIME_DIR이 없거나 달라 서로의 세션을 보지 못했고, 소유자 기계에 두 곳 모두 표시 파일이 있었습니다. 성능 설계 8번(잠금은 tmpfs)은 이것으로 바뀝니다: 표시 파일은 PID와 시작 시각으로 스스로 확인하므로 tmpfs가 필요 없고, 재부팅 뒤 남은 것은 다음 확인 때 지워집니다. `usage --refresh` 잠금과 history 표시도 같은 곳으로 갑니다. 예전 위치는 읽지 않습니다: 업데이트 전에 시작한 세션은 Claude Code의 기록으로 보이고, 업데이트 직후 그런 세션 옆의 history 경고만 한 번 빠질 수 있습니다. 비어 있는 `history-<그룹>-<해시>` 폴더가 디스크에 남지만 무해합니다(macOS·Windows는 원래 그랬음).
- 표시 파일을 쓸 수 없어도(상태 폴더가 망가짐) 실행을 멈추지 않고 `ccam: could not mark the session as running (…); starting Claude Code anyway` 한 줄만 씁니다. Claude Code의 기록이 남으므로 확인은 그대로 동작합니다.
- 질문 뒤 다시 확인: `ccam remove`는 질문 전에 거절하고, `removeAccount`가 다시 읽은 설정에서 휴지통으로 옮기기 직전에 한 번 더 확인합니다(대시보드 삭제도 이 경로). 그룹 변경은 계획 직후 확인하고, 충돌·`Proceed?` 질문과 대시보드 계획 창 뒤 저장 직전에 `group.Change.Recheck`가 다시 확인합니다. 지금 설정에 변경을 다시 적용하면서, 적용 전 계정들의 공유가 계획의 출발점과 다르거나 적용 뒤가 계획의 목표와 다르면(멤버 없는 그룹이 그사이 바뀐 경우는 뒤쪽 비교로만 보임) 계획이 디스크와 맞지 않으므로 `the groups changed while this plan waited; nothing was moved, make the change again`으로 멈추고, 그사이 시작한 계정은 거절합니다(기본 계정·폴더·단축 명령 같은 다른 저장은 상관없음, 설정 파일 시각을 비교하지 않는 이유). rename은 질문이 없어 확인 바로 뒤에 옮깁니다. 확인과 적용 사이 밀리초의 경쟁은 남깁니다(막으려면 실행 경로가 잠금을 봐야 함).
- 거절 문구: ``<이름> is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam <이름> stop <id>` ends a background one)``, 그룹은 끝에 ``(`ccam agents` lists the sessions)``를 더합니다. 백그라운드 세션 id는 8자리 16진수라 `--mcp-config=`가 앞에 붙어도 Claude Code가 `stop <id>`를 명령으로 읽습니다.
- 보지 못하는 것: 기록을 남기지 않는 Claude Code(diskless 세션, 팀원, 표시된 tmux 안의 자식 세션), 기록을 다른 저장소에 두는 storageV5(이 기계에서는 꺼짐), 세션이 없는 Remote Control 서버(ccam이 띄웠으면 표시 파일로 보이고, 서버가 띄운 세션은 기록을 남김). 서버의 `projects/<slug>/bridge-pointer.json`은 읽지 않습니다: 공유 history에서는 그 폴더가 그룹의 것이라 한 계정의 서버가 모든 계정을 막습니다.
- 토큰 갱신(`usage --refresh`, 오류 수정): 서버가 refresh token을 받는 즉시 바꾸면 ccam이 놓친 답이 유일하게 살아 있는 로그인이므로, 보낸 요청은 끝까지 기다립니다. 제한은 Claude Code와 같은 30초(`refreshTimeout`)이고, 3초 응답 헤더 대기가 없는 별도 클라이언트(`Fetcher.TokenClient`)로 보내며, 조회의 3초 제한과 호출자의 취소(`--watch`의 Ctrl+C)는 보낸 요청에 닿지 않습니다(`context.WithoutCancel`). 이미 취소된 조회는 요청을 시작하지 않습니다. `--refresh`가 있으면 `ccam usage`가 Ctrl+C·HUP·TERM을 받아 조회만 끝내고, 갱신을 저장한 뒤 끝납니다(전에는 기본 동작으로 요청 도중 죽었음). 보내기 전에 Claude Code의 갱신 잠금(`<폴더>/.oauth_refresh.lock`과 옛 `<realpath(폴더)>.lock`, 60초 지나면 stale)을 기다리지 않고 잡고, 잡혀 있으면 `Claude Code is renewing this login right now`로 보내지 않습니다(ccam이 보지 못하는 Claude Code와 같은 토큰을 두 번 쓰지 않도록). 저장은 Claude Code의 쓰기 잠금 `.storage-write.lock`(15초 stale, 최대 5초 기다리고 그 뒤에는 잠금 없이 씀: 토큰은 이미 바뀌었음) 아래에서 파일을 다시 읽어 `claudeAiOauth`의 accessToken·refreshToken·expiresAt만 바꿉니다. 그사이 쓰인 MCP 로그인 등은 남고, 그사이 다른 refresh token이 저장됐으면(Claude Code도 갱신함) 그것을 쓰며(Claude Code의 저장 규칙과 같음), 로그아웃됐으면(`claudeAiOauth` 없음·null·파일 없음) 쓰지 않습니다. 쓰기는 100 ms 간격으로 3번 시도하고, 그래도 실패하면 `ccam login`을 안내합니다. 요청을 보낸 뒤 답을 못 받으면(httptrace의 WroteRequest로 구분) 로그인이 사라졌을 수 있다고 안내하고, 표는 expired 계정의 오류를 저장값이 있으면 그 위 한 줄(`login expired: …`)로, 없으면 계정 줄에 보여 줍니다(전에는 저장값이 있으면 숨기고, 없으면 언제나 "run `ccam x` once to refresh"). Claude Code처럼 로그인의 `clientId`로 보내고, 답의 `refresh_token_expires_in`이 있으면 `refreshTokenExpiresAt`에 저장합니다(없으면 옛 값 유지; 이제 `creds.Judge`가 이 날짜로 판정하므로 오래된 날짜가 남으면 안 됨, 검토에서 발견). 답의 숫자는 float로 읽습니다(읽지 못한 답은 잃은 로그인이 되므로). 저장 규칙도 Claude Code와 같게, 파일의 refresh token이 보낸 것이거나 ""일 때만 쓰고 없거나 다르면 그 로그인을 둡니다. scope는 그대로 보내지 않습니다(빼면 처음 받은 범위라는 검증 노트대로).
- `usage_source = "claude"`의 프로브: 시간이 다 되거나 `--watch`에서 Ctrl+C면 SIGKILL 대신 SIGTERM을 보내고(Windows는 신호가 없어 그대로), 10초(`probeExitWait`) 뒤에야 죽입니다. Claude Code는 끝날 때 진행 중인 갱신을 2초 기다립니다. 저장된 access token이 만료됐거나 5분 안에 만료되면(Claude Code가 시작하면서 갱신함), 또는 ccam이 로그인을 읽지 못하면(Credential Manager 등) 20초 대신 50초를 줍니다(토큰 요청 30초와 그 뒤 프로필 조회 10초).
- `ccam migrate`는 MCP 로그인(`mcpOAuth`)을 더는 복사하지 않습니다. 2026-10-19 소유자 요청으로 넣은 기능을 안전 때문에 되돌린 것이라 소유자 확인이 필요합니다: refresh token은 한 곳에서만 쓸 수 있어, 한 계정이 갱신하면 원본(`~/.claude`)을 포함한 나머지 복사본은 invalid_grant로 거절되고 Claude Code가 지우며, 재사용을 감지하는 서버는 전부를 끊습니다(검증에서 실제 Claude Code와 가짜 OAuth 서버로 재현). Claude Code는 공개 클라이언트로 등록해 갱신마다 토큰이 바뀝니다. 대신 계획 줄(`sign-ins  not copied (a sign-in works for one account only); sign in with /mcp: <서버> in <계정, …>; <서버> in …`, 서버마다 그 계정만)과 끝의 요약이 그룹으로 서버를 받고 그 정의로 아직 로그인하지 않은 계정을 알립니다. 충돌이 이미 정해졌으면(`--yes`는 그룹 것을 유지) 그 결정을 따릅니다. 토큰이 없는 항목(`accessToken` ""이고 refreshToken 없음, Claude Code가 로그인 전 서버에 남기는 것)은 로그인으로 세지 않습니다. 계정의 로그인 파일은 읽기만 하므로 실행 중·가져옴·키체인 건너뛰기와 `Account.SessionDir`·`Imported`는 없앴습니다. README와 사이트 migrate 문서가 이 동작을 다시 써야 합니다.
- 로그인 판정(`creds.Judge`): Claude Code 2.1.308처럼 `claudeAiOauth`가 없거나 null이면 not logged in(로그아웃이 `coworkRemoteDevice`만 남긴 파일, MCP 로그인만 있는 파일), refresh token이 ""(서버가 거절하면 Claude Code가 토큰 둘을 비우고 /status는 "Login: Expired")이거나 refreshTokenExpiresAt이 지났으면 login expired입니다. `creds.Has`(next·pick·--fallback), `Stale`(`login --expired`), doctor, claude 프로브가 같은 판정을 쓰므로 지워진 로그인을 "works"·"Claude Code refreshes it"로 보지 않습니다. macOS의 `Has`도 이제 `Read`(3초 제한)로 내용을 봅니다. `claude auth status --json`은 accessToken만 보므로 판정에 쓰지 않습니다.
- `ccam logout`: Claude Code의 로그아웃은 토큰을 폐기하고 로그인 파일을 통째로 지워 MCP 로그인도 사라지므로, 도움말이 그렇게 말하고, 토큰 있는 MCP 로그인이 있거나 계정이 실행 중이면(그 세션도 로그아웃됨) 알리고 묻습니다(`--yes`). 다른 계정 폴더가 같은 refresh token을 가지면(복사본) 그 로그인도 폐기된다고 알리고 묻습니다. 실행 중이면 거절하지 않고 묻는 것은 실행 중인 세션을 끊으려는 로그아웃도 있기 때문입니다. 다른 Claude 계정으로 로그인됐을 때의 되돌리기 안내는 `ccam logout` 없이 `ccam login <계정>`만 합니다(로그인은 MCP 로그인을 남김). 그 다음 로그인의 `--email` 힌트가 잘못 기록된 계정을 채우는 문제는 고치지 않았습니다.
- `ccam remove`: 관리 폴더(가져온 폴더가 아님), API 키 계정이 아님, 무엇이든 저장된 로그인이 있으면 폴더를 옮기기 전에 그 폴더에서 `claude auth logout`을 실행합니다. 휴지통에 살아 있는 토큰이 남지 않고, macOS에서는 Claude Code가 폴더 경로로 이름 붙인 키체인 항목을 지워 같은 이름의 새 계정이 물려받지 않습니다(Windows Credential Manager도 같음). 다른 계정 폴더가 같은 refresh token을 가지면(복사본) 그 계정도 끊기므로 로그아웃하지 않고 알립니다. 로그아웃이 실패해도(claude 없음 등) 지우고 메시지에 적습니다. Claude Code의 로그아웃은 오프라인이면 폐기를 건너뛰고 지역 로그아웃만 합니다. 대시보드 삭제 문구도 바꿨습니다("Nothing is deleted" 삭제). `--keep-login`은 넣지 않았습니다.
- macOS 키체인(오류 수정): 항목 이름이 `CLAUDE_CONFIG_DIR` 경로의 해시라 폴더를 옮기면 로그인과 MCP 로그인이 남겨지고 계정은 로그아웃된 것처럼 보이며, 그 경로를 다시 받은 계정이 물려받습니다. ccam이 남의 키체인 데이터를 쓰지 않는 쪽을 골랐습니다: macOS(와 Credential Manager를 쓰는 Windows 폴더)에서 `ccam rename`은 폴더를 옮기지 않고 이름만 바꿉니다(`[[profile]]`의 `folder` 키 = profiles/ 아래 폴더 이름, `profile.Dir`이 따름, `Trash`도). 출력에 `its folder stays …: the macOS Keychain keeps the login under the folder's path`가 붙고, 그 폴더 이름으로 새 계정을 만들거나 다른 계정을 옮기려 하면 `folder … is account job's`로 거절합니다. `CLAUDE_SECURESTORAGE_CONFIG_DIR`을 옛 경로로 두는 방법은 쓰지 않았습니다: Claude Code가 그 폴더를 다시 만들고 잠금과 평문 대체 파일을 거기 두어, 옛 이름의 새 계정이 같은 항목을 쓰게 됩니다. 키체인 항목을 복사하는 방법도 ccam이 키체인에 쓰게 되어 쓰지 않았습니다. 예전 ccam이 남긴 항목은 `ccam add`가 새 폴더 경로의 항목에 로그인(죽은 것도)이나 MCP 로그인이 있으면 만들지 않고 `security delete-generic-password -a <계정> -s '<서비스>'`를 안내합니다. Claude Code의 로그아웃이 다시 써 두는 기기 키(`coworkRemoteDevice`)만 있는 항목은 막지 않습니다. 실제 Mac에서는 확인하지 못했습니다(이름 규칙과 새 코드는 리눅스에서 순수 함수 테스트, darwin 교차 컴파일·vet).
- 키체인 이름 계산: `$USER`가 없으면 Claude Code(Bun의 `os.userInfo()`)는 `unknown`을 쓰므로 ccam도 그렇게 하고(빈 `$USER`는 전처럼 `claude-code-user`, `user.Current()`는 쓰지 않음), 경로를 NFC로 정규화해 해시합니다. 이를 위해 `golang.org/x/text`(v0.41.0, x/sync는 그대로 v0.22.0)를 더했습니다.
- Windows Credential Manager: Claude Code(2.1.304 Windows 빌드)는 `CLAUDE_CODE_FORCE_WINDOWS_CREDMAN=1`이거나 계정 폴더의 `.config.json`(비어 있지 않으면) 또는 `.claude.json`의 `cachedGrowthBookFeatures.tengu_windows_credman`이 true면 로그인을 Credential Manager에 두고, 처음 쓸 때 `.credentials.json`을 지웁니다. 플래그는 `profile.TopLevelValue`로 그 키만 읽습니다(`.claude.json`을 통째로 파싱하지 않음; 그래서 복사본 알림은 `profile.Import`가 아니라 cli의 import가 냅니다). ccam은 Bun이 만드는 대상 이름을 확인하지 못해 읽지 않고, 그 경우 파일이 없으면 `creds.ErrCredentialManager`로 "알 수 없음"을 냅니다: 로그아웃으로 보지 않아 next·pick·--fallback 후보에 남고, `login --expired`에 들지 않으며, usage는 `usage_source = "claude"`를 안내하고, doctor는 Info입니다. rename은 macOS처럼 폴더를 둡니다. 가져온 `~/.claude`에는 Windows에서도 `CLAUDE_SECURESTORAGE_CONFIG_DIR=""`를 넘겨 그냥 `claude`와 같은 항목을 씁니다(파일 저장소일 때는 같은 폴더라 차이 없음).
- 복사한 폴더(`cp -r ~/.claude ~/.claude-2`)는 같은 refresh token을 가져 먼저 갱신한 쪽이 다른 쪽을 로그아웃시킵니다. `ccam import`는 등록된 계정과 refresh token의 SHA-256(`creds.LoginKey`, 토큰은 출력하지 않음)이 같으면 알리고 `ccam login <새 계정>`을 안내하며(로그아웃은 원본도 끊으므로 하지 말라고), doctor는 Error로 알리고 그 쌍의 "share their usage limits" 경고를 대신합니다. import는 거절하지 않습니다: `import --yes`가 첫 오류에서 아무것도 등록하지 않게 되기 때문입니다.
- doctor의 알 수 없는 항목 목록에 Claude Code 2.1.308의 `.storage-write.lock`, `.oauth_refresh.lock.owner`를 더했습니다(ccam도 이제 잡는 잠금).
- MCP 소유권(오류 수정): ccam은 계정의 `.claude.json`에 자기가 쓴 항목만, 그리고 쓴 뒤 아무도 바꾸지 않았을 때만 바꾸거나 지웁니다. sync 도장(`state/mcp/<계정>/sync-stamp`)의 이름 줄에 ccam이 쓴 정의의 해시(`이름\t<해시>`, 의미로 비교한 JSON의 SHA-256 앞 16자, 비밀값은 남지 않음)를 둡니다. Sync는 그룹 서버와 이름이 같은 계정 자신의 서버를 덮지 않고 두며 그룹 정의마다 한 번 알립니다(`이름\t!<그룹 정의 해시>`). 그룹이 이름을 빼거나 계정이 그룹을 옮기거나 `--fresh`로 떠나면 해시가 맞는 사본만 지우고, 세션에서 바뀐 사본은 계정의 것으로 남깁니다(계획에 `keep … changed in .claude.json since ccam copied them`). 해시 없는 예전 도장의 이름은 지금 그룹 정의와 같을 때만 ccam 것으로 봅니다(예전 Sync가 이미 덮은 계정 서버는 구별할 수 없어, 안전한 쪽으로 남깁니다). 그룹의 mcp.json이 예전 Sync 때 그대로이면 다음 Sync가 `.claude.json`은 쓰지 않고 도장에 해시만 적고, `ccam mcp add/add-json/remove/import`도 그룹 mcp.json을 바꾸기 직전에 그 그룹 계정들의 예전 도장에 같은 일을 합니다(`mcp.NoteCopies`, 도장만 씀; 실행 때 Sync하지 않는 flag 방식의 Remote Control 사본 때문). 그래서 그 뒤 그룹 정의가 바뀌어도 사본이 따라갑니다. 그 전에 그룹 파일이 다른 방법(손으로 고침)으로 바뀐 사본은 계정 것으로 남고 한 번 알립니다. 사본 갱신 뒤의 `Updated the copy in account …`는 `.claude.json`을 실제로 썼을 때만 나옵니다. D10(공유를 그만두면 사본을 지움)은 아래 항목으로 바뀝니다.
- sync가 빠진 사본을 되살립니다: 도장이 그룹의 지금 mcp.json과 같아도 그룹 서버가 `.claude.json`에서 빠졌으면(세션의 `claude mcp remove`, 다시 만든 파일) 다시 넣고 `put back group <g>'s MCP servers …`라고 알립니다. 이 확인 때문에 sync 실행은 매번 `.claude.json`의 `mcpServers`를 한 번 훑습니다(스캐너, 아래 측정). Remote Control 사본 질문(`Synced`)도 같은 기준입니다. 사용자가 일부러 지운 것도 되살립니다: 모든 계정에서 빼려면 `ccam mcp remove`입니다.
- MCP 공유를 그만두는 계정(`group leave`, `set --remove mcp`, `remove --leave`, `--fresh` 없이)은 그룹 서버를 자기 `.claude.json`에 받습니다(`mcp.Keep`: Claude Code의 `.claude.json.lock`, 백업, 실행 중이면 그룹 변경의 Check가 거절). 같은 이름의 계정 자신의 서버는 그대로 두고 계획에 `keep <계정>'s own MCP servers …`, 복사는 `copy MCP servers x: groups/g/mcp.json → profiles/a/.claude.json`으로 보입니다. sync 사본은 그룹의 지금 정의로 남고 sync 도장은 지웁니다. 복사한 것은 `state/mcp/<계정>/kept`에 해시로 적어(멈춘 변경을 `doctor --fix`가 다시 해 Keep이 두 번 돌아도 처음 적은 바뀌지 않은 사본은 그대로 적혀 있습니다), 나중에 그 이름의 서버가 있는 그룹에 다시 들어가면 바뀌지 않은 복사본만 지웁니다(`remove MCP servers … kept in .claude.json when a left a group`; 그룹이 다시 주고, 그대로 두면 flag 방식에서 그룹의 이후 변경을 가립니다). 그룹에 없는 이름은 계정 것으로 남고, 들어갈 때 계획에 `Note: a's own MCP servers … stay its own`이 나옵니다. `--fresh`는 예전처럼 사본만 지우고 `MCP servers … stop loading for a (--fresh)`를 보여 줍니다. 이로써 leave·set·remove 도움말의 "a copy"가 MCP에도 참이 되어, 도움말에 `.claude.json`으로 간다고 적었습니다.
- 그룹 변경 기록(오류 수정): 설정을 저장하기 직전(`Recheck` 뒤, 같은 update 안) `state/group-change.json`에 계정 순서와 MCP 단계(seed, unsync, keep, kept 사본 제거, 변경 뒤의 MCP 폴더)를 적고(`Change.Begin`), 저장이 실패하면 지웁니다(`Abort`). Apply는 MCP 단계(seed 먼저, AtomicWrite로)를 계획보다 먼저 하고 끝나면 기록을 지웁니다. 중간에 멈추면 모든 오류가 `finish with ccam doctor --fix`를 말하고 `.ccam-backup`은 있을 때만 말합니다. doctor는 기록이 있으면 Error `the last change of groups stopped halfway`, `--fix`(일반 항목을 고칠 때)는 `group.Resume`: 실행 중인 계정이 있으면 거절, 계정의 지금 MCP 폴더가 기록과 다르면(설정이 저장되지 않음) 그 계정의 MCP 단계는 건너뛰고, 링크는 기록의 순서로 계획을 하나씩 만들어 바로 실행합니다(`--from`이 첫 내용을 정함). 기록이 남아 있으면 새 그룹 변경(CLI, 대시보드)은 `finish it with ccam doctor --fix first`로 거절합니다. 계정 이름 바꾸기(`ccam rename`, 대시보드)와 계정 지우기(`ccam remove`, 대시보드)도 같은 말로 거절합니다: 기록은 계정 이름으로 적혀 있어, 이름이 바뀐 계정의 단계(예: 떠나는 계정이 받을 그룹 서버)는 건너뛰어지고 기록만 지워졌고, 지운 뒤 같은 이름으로 만든 계정에는 남의 단계가 실행됩니다. `--fresh`도 기록에 남겨 Resume의 링크 계획이 따릅니다(전에는 멈춘 `leave --fresh`가 그룹 파일의 사본으로 끝났습니다). `state/group-change.lock`(flock, 최대 10초 대기)을 Begin이 기록을 쓰는 동안, Apply와 Resume이 변경을 실행하는 동안 쥡니다: Begin은 그 안에서 기록이 이미 있으면 거절하고(다른 변경의 기록을 덮지 않음), Apply는 그 사이 `doctor --fix`가 끝낸 변경(기록이 없거나 다름)을 다시 하지 않으며, 다른 ccam이 쥐고 있으면 doctor는 Error 대신 Info `a change of groups is being carried out right now`를 내고 `--fix`의 Resume은 기다린 뒤 거절합니다. doctor의 Error는 기록 파일 경로를 적고, Resume이 실패하면 고칠 수 없을 때 그 파일을 지워 변경의 나머지를 포기하는 방법을 알려 줍니다. 실행 경로는 이 기록을 읽지 않습니다.
- 그룹 변경의 계획 단계 확인(오류 수정): `.claude.json`을 고치는 MCP 단계(keep, sync 도장이 있는 계정의 사본 제거, kept 사본 제거)는 계획 때 그 파일을 끝까지 읽어 보고(`mcp.Readable`), JSON 객체로 읽히지 않으면 설정을 저장하기 전에 `the change edits the MCP servers in it; repair the file first`로 거절합니다. 실행 경로의 스캐너는 `mcpServers` 뒤가 잘린 파일도 읽으므로 계획이 통과했고, 설정이 저장된 뒤 Apply와 그 뒤의 모든 `doctor --fix`가 그 단계에서 멈춰 그룹 변경이 막혔습니다. keep의 예전 안내 `or leave with --fresh`는 sync 사본이 있으면 `--fresh`도 같은 파일을 고치므로 뺐습니다. 새 그룹의 첫 MCP 서버(다른 그룹에서 옮겨 오는 첫 계정의 mcp.json, 위의 seed)는 어느 계정의 계획보다 먼저 정해, 같은 변경에서 공유 없이 그 그룹에 들어오는 계정(예: 기본 계정이라 먼저 계획됨)도 그 서버를 보고 kept 사본을 지웁니다(전에는 계정 자신의 서버로 남아 그룹 것을 가렸습니다).
- 그룹 mcp.json 잠금(오류 수정): `ccam mcp add/add-json/remove/import`, migrate의 MCP 복사, 그룹 변경의 seed가 `<그룹 폴더>/.mcp.json.lock`의 flock(최대 10초 대기, `lock.WaitFlock`) 아래에서 읽고 고쳐 씁니다(`mcp.Update`, `mcp.Lock`, `mcp.Seed`). import는 그룹 저장부터 계정 항목 삭제까지 잠금을 쥐어, 그사이 다른 ccam이 그 서버를 그룹에서 뺄 수 없습니다. migrate는 계획 때 새 서버였던 이름을 그사이 누가 그룹에 넣었으면 그 정의를 두고, 끝나면 `ccam mcp add`처럼 Remote Control 사본을 갱신합니다(`refreshCopies`). config.toml의 같은 문제(같은 발견의 뒷부분)는 이 작업의 목표가 아니어서 고치지 않았습니다: `e.update`만 잠그면 모자라고 load·save를 따로 하는 명령 모두를 바꿔야 합니다.
- local scope(Claude Code 2.1.308 확인): 그냥 `claude mcp add`(add-json도)는 `.claude.json`의 `projects[<키>].mcpServers`에 저장하고 그 계정·그 폴더에서만 읽힙니다. 키는 링크를 푼 폴더, git 안이면 main worktree의 최상위(하위 폴더·worktree가 같이 씀; bare 저장소의 worktree는 bare 저장소 폴더), git 밖이면 그 폴더만입니다(`mcp.ProjectKey`). 프로젝트 `.mcp.json`의 신뢰도 이 키의 신뢰를 따라, main worktree를 신뢰한 계정은 다른 worktree에서도 신뢰한 것으로 봅니다(`mcp.Trusts`; 2.1.308의 `mcp list`로 확인). 같은 이름이면 local이 user보다 우선합니다. 실행 안내(`MCP servers account X has for one folder only …`, 폴더마다 한 번, 현재 폴더와 상관없이 모든 폴더), `ccam mcp list`(`only in account X, for <폴더> only`), `ccam ext`와 대시보드(현재 폴더의 것, 출처 `local`, 문제 줄), `ccam mcp import`(폴더 항목을 받아 그룹에 복사하고 그 폴더 항목에서만 지움, 다른 키는 그대로, 한 번 쓰기; 두 폴더에 다른 정의가 있으면 거절)가 봅니다. doctor는 계정 혼자 가진 서버(user·local)를 Info로 알립니다.
- 실행 안내의 그 밖의 변경: flag 방식에서 그룹 서버와 이름이 같고 정의가 다른 계정 자신의 서버(세션에서 그룹 것을 이김)도 한 번 알립니다. sync 방식에서도 안내가 나옵니다(ccam 사본은 빼고, 같은 이름 문제는 Sync가 알림).
- `claude mcp list|get|remove`는 `--mcp-config`를 무시하므로(2.1.308 확인) ccam은 그 앞에 붙이지 않고, flag 방식에서 그룹에 서버가 있으면 stderr에 `` `claude mcp list` sees only account X's own MCP servers; its sessions also load group G's: … ``를 씁니다. 그룹 mcp.json은 이 동사일 때만 읽습니다.
- `--mcp-config` 위치(오류 수정, `launcher.claudeVerb`): 첫 인자 `remote-control`·`rc`·`remote`·`sync`·`bridge`, 또는 값이 있는 루트 옵션(Claude Code 2.1.308 `--help`의 값 개수, Remote Control 허용 목록의 숨은 옵션 포함)을 건너뛴 뒤의 `remote-control`·`rc`면 Remote Control로 보고 플래그를 빼고 사본 질문을 합니다. `-d rc`(필터 값), `--add-dir /a rc`(변수 인자), `--resume rc`, `-p`가 있는 실행은 세션이라 플래그를 넣습니다. 첫 인자의 `attach`·`logs`·`stop`·`kill`·`respawn`·`rm`에는 넣지 않습니다(Claude Code는 옵션 뒤에서는 8자리 id만 동사로 읽어, 세션 이름이 프롬프트가 되던 문제). 모르는 옵션은 값 없는 것으로 봐 플래그를 넣는 쪽(Claude Code가 크게 거절)으로 둡니다. 숨은 옵션 중 `--max-turns`·`--teammate-mode`(값 하나), `--channels`·`--dangerously-load-development-channels`(여러 값), `--remote`(값 선택)도 셉니다. 첫 인자에서만 읽히는 `daemon`은 `--help`에 없는 내부 동사라 다루지 않습니다. relay의 Remote Control 판단도 같은 함수를 씁니다.
- `ccam ext`·대시보드 Extensions 탭: 켜진 플러그인의 MCP 서버를 `plugin:<플러그인>:<서버>`로 보입니다(`.mcp.json`과 `plugin.json`의 `mcpServers`를 합침, 문자열 경로·목록·`mcpServers` 감싸기). `enabledPlugins`(계정 settings, 프로젝트 `.claude/settings.json`, `settings.local.json` 순, 뒤가 이김)에서 꺼진 플러그인은 `(off)`, 이름이 없으면 `(off)`와 문제(`claude plugin enable <id>`, 그룹 join이 남길 수 있는 상태), 설치 폴더가 없으면 문제입니다. project/local 범위 설치는 그 프로젝트 안에서만 봅니다. 문제는 settings.json의 출처(계정 또는 그룹)로 나눕니다. 프로젝트 `.mcp.json`은 계정마다 신뢰가 달라 제목을 `This project (<폴더>):`로 바꾸고, 폴더를 신뢰하지 않았고 계정 settings도 승인하지 않은 계정에 `has not trusted this folder yet … "enabledMcpjsonServers": [...] in its settings.json`을 냅니다(settings를 공유하면 `for the accounts of group <그룹>`, 아니면 `for this account`). 계정 혼자 가진 user 서버(그룹에 다른 계정이 있을 때; 계정 자신의 플러그인 MCP 서버는 `.claude.json`에 없어 `ccam mcp import`로 공유할 수 없으므로 doctor와 함께 빼고, 표에서 출처 `account`로만 보입니다), 다른 계정이 로그인한 서버(`mcpOAuth`에 토큰이 있는 이름, 이름으로 맞춤; `/mcp`로 로그인하라고, 복사하지 않음; 로그인 정보는 URL로 닿는 서버를 다른 계정과 함께 받는 계정의 것만 읽습니다(`ext.SignInAccounts`, macOS 키체인 호출을 줄임)), 다른 계정이 쓴 claude.ai 커넥터(`claudeAiMcpEverConnected`), 모든 계정을 볼 때 `~/.claude.json`에만 있는 서버도 문제 줄로 냅니다.
- doctor: 위의 중단된 그룹 변경, `~/.claude.json`(정확히는 `migrate.ClaudeJSON`이 고르는 파일)의 user 서버 중 어느 계정도 받지 않는 것(Warn, `ccam migrate --mcp`, MCP를 공유하는 그룹이 default가 아닌 하나면 `--group <그룹>`, 여럿이면 `--group <a|b>`), 계정 혼자 가진 서버(Info, `ccam mcp import …`), 다른 계정이 로그인한 서버(Warn, `/mcp`로 그 계정에서 로그인). 가져온 `~/.claude`는 `.claude.json`이 `~/.claude.json`의 링크라 따로 다룰 필요가 없습니다. `ccam mcp list`도 `~/.claude.json`에만 있는 서버, 이 폴더의 `.mcp.json` 서버와 그 승인을 기다리는 계정을 알리고, 첫 `ccam add`의 migrate 안내는 `~/.claude.json`에 서버만 있어도 나옵니다. `~/.claude`가 없거나 비어 있어도 `~/.claude.json`에 서버가 있으면 `ccam migrate`가 MCP만 복사합니다.
- `ccam next --continue`(relay의 hop 포함): `→ a → b` 다음에, 대화하던 계정은 로그인했고 넘겨받는 계정은 안 한 MCP 서버(넘겨받는 계정의 그룹 서버, 두 계정이 같은 그룹으로 플러그인을 공유하면 플러그인 서버) 한 줄을 냅니다. 두 계정의 로그인만 읽습니다(손으로 한 `next --continue`는 macOS에서 키체인 두 번, relay의 hop은 키체인을 묻지 않는 규칙대로 macOS에서 이 줄을 건너뜀). 그냥 실행 경로에서는 읽지 않습니다.
- 실행 경로 비용: `.claude.json` 스캐너의 문자열 건너뛰기를 `bytes.IndexAny`에서 `bytes.IndexByte`(따옴표 앞 역슬래시 개수로 판단)로 바꿔 1.6 MB에서 771 µs → 177 µs(-77%)가 됐고, 잘못된 UTF-8 키를 encoding/json처럼 읽습니다(퍼징으로 대조). 안내(`NewLocal`)는 `.claude.json`이 바뀐 실행에서만, 한 번 읽어 `mcpServers`와 `projects`를 한 번에 훑고 project 항목은 `mcpServers`만 디코드합니다(이 작업 전 트리와 번갈아 8회: 80 KB 195.9 µs → 142.6 µs, 400개 project의 1.6 MB 1.23 ms → 1.36 ms). flag 방식의 보통 실행에 새로 읽는 파일은 없습니다(`mcp list|get|remove`일 때만 그룹 mcp.json). sync 방식은 매 실행 빠진 사본 확인으로 `.claude.json`을 한 번 읽어 훑습니다(바뀐 것이 없는 Sync가 1.6 MB에서 13 µs → 0.67 ms, 대부분 파일 읽기; 캐시가 많은 80 KB 파일은 약 0.15 ms).
- 플러그인 문서(SKILL.md, commands/ext.md)에 local scope, 계정별 MCP 로그인(`/mcp`)과 커넥터, `claude mcp list`가 그룹 서버를 보이지 않는다는 것, `~/.claude.json`의 서버와 `ccam migrate --mcp`를 적고 plugin.json을 0.2.2로 올렸습니다.
- 그룹 변경의 Pending 조회(오류 수정): `share.Options.exists`가 Pending 맵을 돌다 처음 맞는 상위 폴더 키(앞 계정이 옮겨 오는 `plugins/`)의 원본에 파일이 없으면 곧바로 없다고 답해, 셋 이상이 한 변경에서 확장 기능을 공유하기 시작하면 맵 순서에 따라 한 계정의 `installed_plugins.json`(`known_marketplaces.json`도)이 병합되지 않고 `.ccam-backup`으로 갔습니다(검증에서 40번 중 17~23번). 정확한 키를 먼저 보고, 상위 폴더 키는 원본에 파일이 있을 때만 있다고 칩니다.
- 플러그인 경로(오류 수정): Claude Code는 설치한 계정의 링크(`<계정>/plugins/...`)로 경로를 적고, 기록된 `.../plugins` 폴더가 있으면 그 안에서만 찾습니다(2.1.309 확인, docs/claude-layout.md). 그 계정이 확장 기능을 그룹 밖으로 가져가면(leave, `--fresh`, `join --replace`로 다른 그룹, `set --remove extensions`) 남은 계정들이 그 계정 폴더로 플러그인을 읽거나 잃었습니다. 그룹 변경은 이제 계획을 실행하기 전에 확장 기능이 떠나는 그룹의 `plugins/` 목록에서 모든 계정 폴더 경로를 그룹 폴더 경로로 바꾸고(계획에 `group plugin lists:`와 `paths    plugin paths under profiles/c/plugins → groups/g/plugins`), 각 사본은 그다음 자기 경로로 바뀝니다. 그룹 변경 기록(`state/group-change.json`의 `plugins`)에 남겨 `doctor --fix`(Resume)도 합니다. 하지 않은 것: 예전 ccam의 `set --remove extensions`로 이미 다른 계정 경로를 가진 계정 사본을 doctor가 고치는 일(소유자 계정은 모두 그룹 경로), ext의 설치 경로 확인(Claude Code가 없는 폴더는 스스로 바꿔 읽으므로 단순 확인은 거짓 경보).
- Windows Developer Mode 없는 `ccam add`(오류 수정): 기본 그룹 default가 settings·memory(파일 링크)를 공유해 첫 `ccam add`가 실패했습니다(Windows 호스트에서 재현). add(마법사, 대시보드 포함)는 폴더를 만들기 전에 그룹 엔진의 Check처럼 `fsutil.CanLinkFiles`를 보고, 안 되면 새로 만드는 default에서 파일 항목을 빼고 `Note: files can be linked on Windows only in Developer Mode (…), so group default shares only mcp, extensions. Once it is on, `ccam group set default --add settings,memory` shares the rest.`를 냅니다. 파일 항목을 공유하는 기존 그룹에 넣는 add는 폴더를 만들기 전에 거절합니다. 파일 링크 오류의 `Turn it on, or keep this item local`(그룹 모델에 없는 선택, `ccam import ~/.claude`의 `.claude.json` 링크에도 나오던 문장)은 뺐습니다. import는 그대로 거절합니다(링크 없이는 Claude Code가 `.claude.json`을 찾지 못함). 마법사의 기본 선택은 그대로입니다(add가 빼고 알림).
- 폴더 병합(오류 수정): 그룹에 합칠 때 폴더 안에서 내용이 다른 파일은 지금처럼 그룹 것이 남고 계정 것은 백업에 가지만, 이제 계획과 doctor가 `projects: 1 file differs from the group's copy (-w/memory/MEMORY.md); the group's is kept, the account's stays in <계정>/.ccam-backup/<시각>/projects`로 말합니다(파일 셋까지, 같은 변경에서 앞 계정의 계획이 옮기는 것도 봄; 같은 변경에서 둘 이상이 그룹에 이미 있는 폴더로 같은 새 파일을 다른 내용으로 가져오는 경우는 뒤 계정의 계획이 모릅니다). 그룹 것과 바이트까지 같은 파일은 백업에 쌓지 않고 지웁니다(대화 내역을 끄고 다시 켤 때마다 projects 전체가 계정마다 백업에 남아, 소유자 기준 한 번에 수 GB). plan 설명은 Note 안의 경로도 데이터 폴더 기준으로 줄입니다. `group add`·`join` 도움말의 "you choose which copy wins"는 settings.json 같은 파일의 이야기라고 고쳤습니다. 이어 쓴 jsonl을 계정 것으로 바꾸는 일은 하지 않았습니다(안내만).
- `doctor --fix`(오류 수정): 고치면서 계정이 그룹 사본을 쓰게 되는 파일(그룹과 다른 실제 settings.json, 나중에 공유된 keybindings.json의 둘째 계정 사본 등)은 Info로 `settings.json differed from the group's copy, which it now uses; this account's copy is in <백업 경로>`(history.jsonl은 줄을 더했다고)를 내고, 폴더 병합 안내도 같이 냅니다. `ccam --dry-run doctor --fix`는 계정 순서대로 계획만 만들어(앞 계정의 계획을 Pending으로) `--fix would use the group's, and move this account's copy to …`를 보이고 아무것도 바꾸지 않습니다. 기본 선택(그룹 것 유지)은 그대로입니다: doctor는 묻지 않고, JSON 병합을 기본으로 하면 다른 계정들의 설정이 조용히 바뀝니다. 나중에 공유된 경로의 안내는 `(ccam doctor --fix shares it; if the group has its own copy, that one is kept and this one backed up)`, 대시보드 수리 확인 문구도 그렇게 고쳤습니다. 실행 중인 계정은 빠진 링크·폴더만 만든 뒤 남은 것이 있을 때만 `is running …`을 냅니다.
- 빠진 그룹 폴더(오류 수정): 링크는 맞는데 그룹 폴더(`groups/<g>/skills`, `projects` 등)가 없으면 Claude Code가 그 안에 저장하지 못하는데 doctor는 `share links OK`였고 `--fix`도 아무것도 하지 않았습니다(ccam ext는 `doctor --fix`를 안내). doctor는 `share.CheckTargets`로 `MissingTarget`(폴더 항목은 그 폴더, 파일 항목은 그룹 폴더 전체가 없을 때만; 아직 쓰지 않은 파일은 정상)을 Warn `<경로>: the group folder it links to is missing (<폴더>), so Claude Code cannot save there (ccam doctor --fix makes it)`로 내고, `--fix`는 실행 중인 계정에도 폴더를 다시 만듭니다(잃을 것이 없음; Build는 맞는 링크를 건너뛰므로 QuickFix를 먼저). 실행 경로의 `share.Check`는 그대로입니다: 링크마다 lstat 하나를 더하면 `share.Check`가 63 µs → 90 µs(+44%), BenchmarkLaunchPath가 bench-compare.sh의 20% 문턱을 넘었기 때문입니다(ccam 밖에서 지운 경우에만 생기는 상태). 그래서 실행이 스스로 고치지는 않습니다.
- 공유를 끌 때의 사본(오류 수정): 그룹 내용을 계정으로 다시 복사하거나(leave, `set --remove`, `remove --leave`) 새 그룹으로 복사할 때 옆의 임시 경로(`<계정>/.ccam-backup/incomplete-<이름>`, `<그룹>/.ccam-incomplete-<이름>`, 남은 것은 다음 복사가 지움)에 끝까지 복사한 뒤에야 링크(또는 빈 그룹 폴더)를 지우고 이름을 바꿉니다. 중간에 멈추면(읽을 수 없는 파일, 디스크 가득, 터미널 닫힘) 링크가 그대로라 `doctor --fix`·재실행이 처음부터 다시 복사합니다(전에는 반쪽 사본이 계정 것이 되어 모든 수리가 그대로 받아들임). 이름 바꾸기가 실패하면 링크를 되돌립니다. 링크를 지우는 단계(`OpUnlink`와 사본의 교체)는 계획 때 읽은 링크 대상과 같을 때만 지우고, 그사이 실제 파일로 바뀌었으면 남긴 채 실패합니다. 그룹 자리에 복사할 때는 빈 폴더만 바꾸고, 그사이 생긴 파일(다른 계정의 세션이 링크로 쓴 CLAUDE.md 등)은 덮지 않고 실패합니다(전에는 덮어씀). 계획 문구는 그대로입니다. 남은 틈: 링크를 지우고 이름을 바꾸는 두 호출 사이에 죽으면 경로가 비고 사본은 임시 경로에 남습니다.
- `fsutil.CopyFile`(오류 수정): 임시 파일에 쓰고 이름을 바꿉니다(fsync는 하지 않음: 검증에서 파일 3000개 migrate가 0.4 s → 4~5 s, 소유자 plugins 폴더는 3만여 파일). 죽거나 디스크가 차거나 Ctrl+C된 `ccam migrate`가 남긴 잘린 대화 파일을 재실행이 `1 file differs, group copies kept`로 영원히 두던 문제입니다. 하지 않은 것: 다른 디스크 사이 이동(`MoveWithin`)에서 복사 뒤 원본을 지우기 전의 fsync(전원이 꺼질 때만 의미가 있어 재현할 수 없음).
- Windows에서 다른 드라이브 사이 이동(오류 수정): `os.Rename`은 `ERROR_NOT_SAME_DEVICE`를 돌려주는데 `syscall.EXDEV`(Windows에서는 Go가 지어낸 값)만 봐서 복사로 넘어가지 않았습니다(Windows 호스트에서 확인). `fsutil.crossDevice`가 플랫폼마다 봅니다.
- `.claude.json` 잠금(오류 수정): 오래된 잠금을 넘겨받는 일은 "오래됐는지 보기"와 "지우기" 두 단계라 둘이 동시에 하면 뒤쪽이 앞쪽의 새 잠금을 지우고 둘 다 잠금을 쥐었습니다(시험에서 40번 중 한 번꼴, MCP 변경 하나가 사라짐). `lock.DirLock`은 ccam 프로세스끼리 `<잠금>.ccam` flock으로 차례를 지키고(폴더를 만들지 않음, 파일은 남고 doctor가 아는 이름), 풀 때는 자기가 만든 그 폴더(같은 파일, 같은 수정 시각)일 때만 지웁니다(10초를 넘겨 Claude Code가 가져간 잠금을 지우지 않음). Claude Code(proper-lockfile)와의 같은 경쟁은 막을 수 없어 그대로이고, 호출하는 쪽이 실행 중인 계정을 건너뜁니다. 로그인 갱신 잠금(`DirLockStale`)은 호출하는 쪽이 이미 계정별 flock 안에서 잡아 그대로 둡니다.
- 이미 고쳐진 것: 그룹 변경이 질문 뒤 Apply 직전에 실행 중인지 다시 보는 일(unlink-step-removes-real-file의 둘째 제안)은 batch 3의 `Recheck`가 합니다.
- 제자리 등록 계정 지우기(batch 7, 치명적 오류 수정): `ccam import`로 등록한 폴더(예: `~/.claude`)가 그룹에 들어 있으면 `ccam remove`(대시보드의 삭제도 같은 경로)가 먼저 그 계정을 모든 그룹에서 뺍니다. `ccam group leave`와 같은 변경(`changeGroups`, `--fresh` 없이)이라 링크 자리에 그룹 내용의 사본이 들어가고, 플러그인 경로가 바뀌고, 그룹의 MCP 서버는 batch 5의 Keep으로 `.claude.json`에 들어갑니다(sync 전략도). 그다음에야 설정에서 지웁니다. 전에는 링크가 남은 채 잊혀서, 이후 `group remove --leave`나 설치 문서의 제거 방법(`~/.local/share/ccam` 삭제)이 plain `claude`의 settings.json, CLAUDE.md, skills, plugins, 대화 기록을 없앴습니다. 빼기가 중간에 멈추면 계정은 등록된 채(공유는 local) 남고 doctor --fix가 마무리합니다. 질문, 완료 문구(`…; it left its groups with a copy of what they share`), `remove --help`, 대시보드 창이 이를 말합니다.
- 제자리 폴더에는 `--fresh`가 적용되지 않습니다(leave, `set --remove`, `remove --leave`, 대시보드 계획, doctor --fix의 Resume): 공유하던 것은 원래 그 폴더 자신의 파일이고 plain `claude`가 계속 쓰므로 링크만 지우면 내용이 사라집니다. 계획에 `Note: <이름> keeps a copy of what it stops sharing: --fresh applies to ccam's own folders only`, `--fresh` 도움말에 `(an imported folder still keeps one)`.
- 원칙: ccam은 제자리 폴더 안에서 자기 링크 말고는 지우지 않고, 공유를 그만둘 때는 링크 자리에 사본을 돌려줍니다. 남은 것: 그룹에 든 제자리 폴더의 원본은 공유 설계(옮기고 링크)상 그룹 폴더에 있으므로, `ccam remove`(또는 `group leave`) 없이 `~/.local/share/ccam`을 지우면 여전히 사라집니다. 가입 때 원본을 폴더 안에 따로 남기는 안은 projects/처럼 큰 폴더를 두 배로 만들어 하지 않았고, install.md의 제거 안내를 고칠 일로 남깁니다(문서 batch).
- config.toml에서 읽지 않는 줄(오류 수정): 마지막 표 아래에 덧붙인 `relay = true` 같은 설정은 TOML에서 그 표의 키라 조용히 무시되고 다음 저장에서 지워졌습니다. Load는 엄격한 디코더(`DisallowUnknownFields`)로 나머지를 다 읽고 모르는 키를 줄 번호와 함께 기억합니다(`line 16: relay is read as part of the [[profile]] table above it; settings for all accounts go above the first [[group]], [[profile]] or [[folder]]`, 맨 위의 모르는 이름은 `… is not a ccam setting (a typo, or one of a newer ccam)`). 실행은 멈추지 않고 stderr에 키마다 한 줄을 쓰며(더 새 ccam의 설정을 읽는 옛 ccam도 실행됨), doctor는 Config 영역의 Warn, 설정을 저장하는 명령은 `… has lines ccam does not read, so it was not saved (that would delete them)`로 거절합니다(`.bak`도 쓰지 않음). `ccam login`과 `login --expired`는 브라우저를 열기 전에 확인합니다(`Config.Writable`). 주석은 여전히 저장 때 사라집니다(toml.Marshal). 비용: Load/old 30.9 → 32.7 µs.
- 단축 명령 이름 검증(오류 수정): Load가 `shortcut`을 검사합니다(`config.IsShortcut`, shim의 정규식을 대신하는 루프; `claude`, `ccam`, 두 계정의 같은 이름도 거절). 손으로 고친 `../escaped`가 bin 밖에 링크를 만들고 `claude`가 모든 실행을 막던 문제입니다. 예약 명령 이름은 계정 이름처럼 Load에서 보지 않습니다(새 명령이 생겨도 기존 설정이 깨지지 않게).
- 단축 명령 설치(오류 수정): `shim.Install`은 이름 순서로 모두 시도하고 문제를 모아 돌려줍니다(전에는 map 순서로 첫 충돌에서 멈춰, 다른 계정의 충돌 때문에 새 단축 명령이 만들어지지 않기도 했음). 옮겨진 ccam을 가리키는 링크는 ccam이 만들고 기록한 것일 때만 ccam의 것으로 보아 Install이 이 ccam으로 다시 잇고, Remove가 지우고, Check가 그 계정의 것으로 받아들입니다(대상 파일은 건드리지 않음, 기록은 아래 검토 수정 항목). Windows 하드 링크는 `shims install`, add, import, doctor --fix에서는 Install이, `ccam update`에서는 `Relink`가 새로 합니다(아래 하드 링크 항목). add와 import는 만들지 못한 단축 명령을 `shortcut: x (not created; see above)`로 보이고, `ccam shortcut`은 다른 계정의 충돌만 있으면 Note를 내고 성공하며, doctor --fix는 이유를 붙입니다.
- import(오류 수정): 질문 뒤에는 `e.update`로 지금의 설정에 등록합니다(그사이 저장된 add, rename, use, login이 남음). 찾은 폴더의 이름이 이미 계정이면 이름 없이 보이고(`needs a name`), 여러 폴더 가운데 실패한 것은 `Skipped <경로>: <이유>`로 건너뛰며, ✓는 저장 뒤에만 찍습니다. `--name`은 폴더 없이 쓰면 오류입니다. `~/.claude`에 자기 `.claude.json`이 따로 있으면(`~/.claude.json`으로의 링크가 아님) 그대로 두고 import와 doctor(Info)가 둘이 갈라져 있음을 알립니다(어느 쪽이 맞는지는 사용자만 앎). 등록 때 로그인 기록(`[profile.login]`)도 적습니다.
- 지금 로그인한 계정(오류 수정): `ccam list`와 `list --json`은 `.claude.json`의 지금 이메일을 보이고(기록과 다르면 `(was <기록>)`), doctor의 login 줄도 지금 이메일입니다. 로그인 기록이 없는 계정(옛 ccam, import)은 기록된 이메일과 비교해서 doctor 경고와 `ccam login`의 `this login is X, but Y was Z before`를 냅니다. 로그아웃하면 Claude Code가 oauthAccount를 지우므로 `(not logged in)`은 그대로입니다. 하지 않은 것: 대시보드의 이메일 열, `pick --json`, 자동 완성(여전히 기록된 이메일).
- 로그인 입력 중계(오류 수정): `relayLogin`은 claude가 끝나면 멈추고, 기다리던 읽기는 다음에 읽는 쪽(다음 로그인, 대시보드의 `Press Enter`, confirm, 충돌 선택)에 넘어갑니다(`lineSource`: 물을 때만 한 번에 하나씩 읽음; 대시보드는 stdin을 직접 읽으므로 미리 읽어 두는 펌프는 키를 가로챔). 전에는 `login --expired`의 둘째 로그인 코드와 대시보드의 첫 Enter가 사라지고 bufio.Reader에 데이터 경쟁이 있었습니다. 남은 것: 가린 입력으로 시작된 읽기가 다음 프롬프트에서도 별표를 그리므로 빈 줄이 하나 더 나올 수 있음.
- 저장 실패 되돌리기(오류 수정): rename은 config.toml을 저장하지 못하면 폴더와 플러그인 경로를 되돌리고(`profile.MoveFolder`), remove는 휴지통으로 간 폴더를 되돌리며(이미 로그아웃했으면 그렇다고 말함), add는 새 폴더를 지웁니다.
- 대시보드의 폴더 규칙(오류 수정): 심볼릭 링크로 들어온 폴더에서도 실행과 같은 순서(입력대로, 다음에 링크를 푼 경로)로 규칙을 찾고, 대시보드에서 정한 규칙은 `ccam folder`처럼 링크를 푼 경로로 저장합니다.
- macOS 대소문자(오류 수정, 코드 읽기로만 확인): 폴더 규칙을 Windows처럼 대소문자 없이 비교합니다(APFS·HFS+ 기본). 대소문자를 가리는 볼륨에서는 대소문자만 다른 두 폴더가 한 규칙에 걸릴 수 있습니다. F_GETPATH로 정식 이름을 얻는 안은, 저장된 규칙이 입력한 대소문자 그대로라 그 규칙과 맞추지 못해 쓰지 않았습니다.
- 실행 경로와 claude 찾기(오류 수정): PATH로 찾은 claude의 캐시(`state/claude-path`)는 파일의 mtime과 claude_bin에 PATH의 해시(FNV-1a, 할당 없음)도 함께 맞아야 씁니다. nvm·mise로 PATH가 바뀌면 다시 찾습니다(전에는 파일이 그대로면 옛 claude를 계속 실행). PATH가 그대로면 앞쪽 폴더에 새로 깔린 claude는 캐시된 파일이 바뀔 때까지 보지 못합니다(이것까지 막으면 LookPath만큼 듭니다. WSL에서 Windows PATH 뒤의 claude는 LookPath가 23~33 ms라 캐시를 없애지 않음). 경로가 있는 claude_bin은 `~/`를 홈으로 풀고 Prepare에서 실행 가능한 파일인지 확인해 `claude_bin <경로> is not an executable file. Check claude_bin in config.toml`로 멈춥니다. 그래서 실행하지 못한 launch는 last-used, 메모 소비, MCP sync를 남기지 않습니다(stat 하나는 isSelf의 것을 같이 씀). 남은 ENOEXEC 같은 exec 실패는 `exec <경로>: …`로 경로를 말하고, `Plan.Run`은 시작에 성공한 뒤에만 last-used를 적습니다.
- `--dry-run`의 환경(오류 수정): 출력 줄은 실행이 바꾸는 환경을 os.Environ()과 비교해 그대로 보입니다. 지우는 변수는 `env -u …`(PowerShell은 `Remove-Item Env:…`), 더하거나 바뀌는 변수(CLAUDE_CONFIG_DIR와 CCAM_PROFILE은 항상, API 계정의 ANTHROPIC_BASE_URL·ANTHROPIC_MODEL), 키는 값 대신 출처(`ANTHROPIC_AUTH_TOKEN="$GW_KEY"`, command:는 `"$(명령 | head -n 1)"`)로 씁니다. 그대로 물려받는 값은 찍지 않아 셸의 키가 나오지 않습니다. dry run은 여전히 키를 읽거나 command:를 실행하지 않고, env: 출처가 비어 있으면 실행처럼 멈춥니다. 붙여 넣은 줄이 실행과 같은 환경을 준다는 것을 sh로 돌려 확인하는 테스트를 더했습니다.
- `--fallback`(오류 수정): 맨 앞 `--`는 다른 실행처럼 떼고 -p 판단·`--model`·resume 판단은 claude가 받을 인자로 합니다(`launcher.ClaudeArgs`, Prepare와 한 규칙). 터미널이 아닌 stdin은 Claude Code처럼 첫 바이트를 3초만 기다립니다. 오지 않으면 `no input on stdin in 3s …`를 한 번 말하고 모든 시도에 빈 입력을 줍니다(ssh -n 없이, Node spawn, Popen(stdin=PIPE)에서 영원히 멈추던 것). 입력이 시작되면 끝까지 읽되 Claude Code의 한도인 10 MiB를 넘으면 오류입니다. `--input-format stream-json`은 거절하지 않았습니다: 끝이 있는 입력은 지금처럼 되고, 답을 기다리며 쓰는 클라이언트는 --fallback이 출력을 붙잡아 두므로 원래 쓸 수 없습니다(문서에 적을 일). `--wait`는 한 번의 실행 전체에서 기다리는 시간의 상한입니다(전에는 기다릴 때마다 새로 시작해 몇 시간씩 모든 계정을 다시 돌림). 사용량이 여유나 알 수 없음으로 보이는데 claude가 한도라고 하면 lookAgain(10분)마다 다시 해 보는 것은 그대로입니다(언제 풀리는지 알 길이 없음, -p 실행은 한도 기록을 남기지 않음). 기다린 뒤에는 `running the command again as X`만 말합니다. 128을 넘는 종료 코드(신호로 끝남, SIGTERM이면 143)나 ccam이 신호를 받아 넘긴 실행은 다른 계정으로 다시 하지 않고 그대로 끝납니다. 앱 쪽 `--fallback --wait 30m …`처럼 계정 자리에 기간이 오고 그런 계정이 없으면 `--wait takes its value after '='`로 알립니다(30m 같은 계정 이름은 허용되므로 계정이 있을 때는 그대로).
- 값을 생략할 수 있는 플래그(오류 수정): `next --auto --wait 2h`, `pick --wait 2h`, `usage --watch 10`처럼 띄어 쓴 값(기간이나 정수)이 `--` 앞 첫 인자로 오고 플래그가 기본값이면 `--wait takes its value after '=': --wait=2h`로 멈춥니다. 전에는 next에서 그 값이 claude의 첫 프롬프트가 되고 기다림은 5시간이었습니다. `--wait -- 2h`, 글로 된 프롬프트, `--wait=2h`는 그대로입니다. next의 `--` 앞 인자를 모두 거절하는 안은 `ccam next "프롬프트"`를 깨므로 하지 않았습니다.
- statusline(오류 수정): install은 기존 statusLine 객체를 고쳐 command와 type만 바꾸므로 padding, refreshInterval, hideVimModeIndicator와 앞으로 생길 키가 남습니다. `--wrap`은 Claude Code가 보이는 대로 비지 않은 줄을 모두 다듬어 보이고 첫 줄 앞에 `[계정]`을 붙이며, 명령이 실패하면 라벨만 보입니다. ccam 자신의 2초 제한은 없앴습니다(Claude Code가 status line에 10분을 주고 새 갱신이 오면 이전 실행을 멈춤). 백그라운드 자식이 파이프를 붙잡는 경우는 WaitDelay(200 ms)와 ErrWaitDelay를 성공으로 보는 것으로 막습니다. 하지 않은 것: ccam이 다른 폴더로 옮긴 뒤 install하면 옛 ccam의 status line을 한 번 더 감쌈.
- attach(오류 수정): `ccam attach <id|이름> [claude 인자]`는 id 뒤의 플래그를 claude에 그대로 넘기고(`SetInterspersed(false)`; id 앞의 `--dry-run`, `-h`는 ccam의 것), id 앞부분이 맞는 것이 없으면 `jobs/<id>/state.json`의 `name`에 대소문자 없이 포함되는 세션을 찾습니다. claude attach처럼 id 앞부분일 수 있는 것(0-9a-f 8자 이하)은 이름으로 보지 않고, 빈 값은 아무것에도 맞지 않으며, claude에는 언제나 찾은 id만 넘깁니다. 바뀐 점: `ccam attach <id> --dry-run`의 `--dry-run`은 이제 claude의 것입니다.
- 대시보드(오류 수정): Health 탭이 검사하는 동안 ↓를 누르면 커서가 -1이 되어 f에서 멈추던 것을 막았습니다(moveCursor와 healthMsg에서 0 이상으로 맞춤). 변경을 적용하는 동안의 Ctrl+C는 `ccam quits when it is done`을 보이고 끝난 뒤 나갑니다(그룹 변경, 지우기, 업데이트, 수리 모두). CLI 그룹 명령의 Ctrl+C는 그대로입니다: 멈춘 변경은 `state/group-change.json`이 남아 doctor --fix가 마무리합니다. U로 설치한 릴리스는 같은 프로세스에서 add·login 뒤 다시 열린 대시보드에도 이어져(`Installed`/`KeepInstalled`) 다시 권하지 않고 새 릴리스도 묻지 않습니다(재실행 대신 이 방법: 모든 OS에서 같음). 40x8보다 작은 터미널에서는 `Too small: ccam needs 40x8 (now WxH)` 한 줄만 그리고, 그 이상에서 줄이 모자라면 빈 줄과 탭 설명, 다음에 긴 오류의 끝 줄부터 빼서 키 줄이 남습니다.
- doctor(오류 수정): 상자를 29칸보다 좁게 그리지 않아(`healthMinBoxW`) 31칸 이하 터미널에서 글이 `…`로 잘리지 않습니다(터미널이 줄을 접음). 사용량 형식 검사는 live 출처에서 모든 계정을 합쳐 4초(`usage.LookupTimeout`+1초) 안에 끝내고(전에는 응답 없는 네트워크에서 계정마다 3초), 아무 계정도 답하지 않으면 Info로 이유를 말합니다. usage_source = "claude"는 로그인 갱신 중일 수 있어 자르지 않고 한 계정만 물어봅니다. 알려진 항목은 2.1.309 바이너리가 스스로 계정 폴더에 두는 항목 목록(호스트 설정 스냅샷에서 빼는 집합, HostConfigOverCapError 옆)으로 채웠고, `policy-limits.json.*`와 `remote-settings.json.*`은 모두 알려진 것으로 봅니다. LayoutVersion은 2.1.309이고, 버전이 다를 때마다 General에 나오던 안내는 없애고 그 버전을 unknown entries 줄에만 적습니다(Claude Code가 거의 매일 나오므로).
- 버전(오류 수정): ldflags 없이 빌드한 ccam(`go install …@vX`)은 build info의 모듈 버전이 릴리스일 때 그 버전을 씁니다(`version()`). (devel), pseudo-version(`@main`, 태그 뒤 커밋), `+dirty`는 dev 그대로입니다: pseudo-version은 다음 릴리스의 prerelease로 읽혀 update가 릴리스로 "되돌리기"를 권하게 됩니다. build info는 init이 아니라 명령에서 읽습니다.
- 시작 비용과 테스트(오류 수정): creds의 accountRe와 update의 versionRe를 `sync.OnceValue`로 처음 쓸 때 컴파일합니다(shim의 것은 batch 7에서 이미 없어짐). TestPackageInitIsCheap는 다섯 번 실행해 패키지마다 가장 빠른 값으로 판단합니다(바쁜 기계에서 아무 패키지나 한 번 밀릴 수 있고, 진짜 I/O는 매번 느림). `go test -race ./internal/e2e`는 ccam과 fake claude도 -race로 빌드하고 그때 TestPackageInitIsCheap는 건너뜁니다. 지켜지지 않던 안전장치에 테스트를 더했습니다: 물려받은 CCAM_RELAY 제거, `.claude.json.lock`을 잡은 동안 Sync·RemoveLocal이 쓰지 않음(오래된 잠금은 넘겨받음), 그사이 갱신된 로그인으로 토큰을 다시 돌리지 않음.
- 테스트가 진짜 claude에 닿지 않게(오류 수정, batch 7이 찾은 사고): internal/cli와 internal/doctor의 TestMain이 PATH 맨 앞에 아무것도 하지 않는 `claude`(Unix는 `exit 0` 스크립트, Windows는 실행할 수 없는 claude.exe)를 둡니다. `exec.LookPath("true")`·`/bin/true`로 claude_bin을 정하던 테스트는 그 파일(`stubClaude`)을 씁니다. Windows에는 `true`가 없어 claude_bin이 비고, PATH의 `C:\Users\…\.local\bin\claude.exe`가 `--version`, `auth logout`으로 실행됐습니다(doctor 테스트의 `claude --version`은 Linux에서도 진짜 claude를 실행했음). e2e는 원래 PATH를 시스템 폴더로 줄이고 fake claude를 씁니다. 확인: `claude`가 호출을 기록하는 스크립트이고 `true`가 없는 PATH로 전체 테스트를 돌려 기록이 비어 있음.
- scripts/windows-test.sh(오류 수정): WSL interop이 %TEMP%를 빈 값으로 줄 때 한 번 더 묻고, 그래도 `X:\…`가 아니면 멈춥니다. 출력 폴더가 저장소 안이면 거절합니다(전에는 `wslpath -u ""`가 `.`이라 저장소 안에 ccam-src/ccam-wt를 만듦).
- Windows의 batch claude(오류 수정, 심각): claude가 `.cmd`/`.bat`(npm 설치의 `%APPDATA%\npm\claude.cmd`)이면 Windows는 명령줄을 cmd.exe에 넘기고, cmd.exe는 argv[0]인 `claude`를 작업 폴더부터 다시 찾고(클론한 저장소의 claude.bat이 실행됨) 인자의 `& | > %VAR%`를 명령으로 읽었습니다. 이제 ccam이 `System32\cmd.exe /e:ON /v:OFF /d /c ""<파일의 전체 경로>" <인자>"`를 직접 만들고, 인자는 Rust 표준 라이브러리의 CVE-2024-24576 이후 규칙(평범하지 않은 인자는 따옴표, `"`는 `""`, 그 앞 역슬래시는 두 배, `%`는 `%%cd:~,%`)으로 씁니다. 줄바꿈이 든 인자는 cmd.exe에서 명령을 끝내므로 거절합니다(`claude is a batch file … Install the native Claude Code`). 실행(Plan.Run: Windows, relay, fallback)과 login, logout, agents, usage probe, doctor가 모두 `launcher.ClaudeCommand`를 거칩니다. 거절 대신 이 방법을 고른 것은 npm으로 설치한 Windows 사용자가 그대로 쓰게 하려는 것입니다. 확인: Windows 호스트에서 npm cmd-shim의 두 형식(새 `endLocal & goto …`, 옛 `@IF EXIST`)이 진짜 node.exe를 실행할 때 node의 process.argv가 친 인자와 같음(`&`, `"`, `%PATH%`, `!OS!`, `%1`, 빈 인자, 끝 역슬래시, é).
- Windows API 키 명령(오류 수정): `command:`는 `cmd /d /s /c "<명령>"`을 명령줄 그대로 넘깁니다(Go가 `\"`로 바꾸던 따옴표가 키에 섞이거나 명령이 깨졌음).
- Windows relay(오류 수정): hop의 `ccam next`를 기다리는 ccam이 Ctrl+C 처리기를 둡니다. 없으면 콘솔의 Ctrl+C에 Windows가 그 ccam을 끝내 셸이 프롬프트를 돌려받고 claude와 입력을 나눴습니다. 바로가기로 연 세션의 hop은 batch 2에서 이미 고쳐짐(argv[0] `ccam`); 심볼릭 링크와 하드 링크 바로가기 모두 호스트에서 확인.
- Windows 하드 링크 바로가기(오류 수정): 바로가기 이름의 일반 파일이 ccam 빌드(바이너리의 build info에 `path\tgithub.com/jhyunwoo/ccam/cmd/ccam`)이고 ccam이 기록한 바로가기(기록 전에 만든 Windows 하드 링크도)이면 다른 ccam을 실행하는 바로가기로 봅니다. Install(doctor --fix, `ccam shortcut`, `shims install`)과 Relink(`ccam update`)가 이 ccam으로 다시 잇고, 실행 중이라 지울 수 없으면 `<이름>.exe.old`로 옮깁니다. doctor는 `shortcuts in … that run another ccam (one replaced or moved)`로 따로 말합니다. Relink는 옛 이름(`ccam.exe.old`)을 받지 않습니다(그 이름이 사라진 뒤에도 찾음). install.ps1은 기존 ccam을 바꾼 뒤 `ccam shims install`을 실행하고 `OK N shortcuts now run the new ccam`을 보입니다. build info 대신 파일 내용을 찾는 것은 debug/buildinfo가 debug/elf·pe·macho를 ccam 바이너리와 실행 경로의 init에 더하기 때문입니다(읽는 것은 설정된 바로가기 이름의 일반 파일뿐, 실행 경로 밖).
- 실행 중인 `.old`(오류 수정): `ccam update`와 install.ps1은 `ccam.exe.old*`(정확히 `.old`와 `.old-<숫자>`)를 지울 수 있는 만큼 지우고, `.old`가 남아 있으면(그 파일로 세션이 아직 실행 중) `ccam.exe.old-<시각>`으로 옮깁니다(`fsutil.MoveAside`). 전에는 두 업데이트 전에 연 세션이 있으면 `Access is denied`로 실패했습니다. 확인한 것: 하드 링크가 남은 파일은 실행 중이어도 이름 하나는 지울 수 있어서, 실패는 하드 링크가 없는 `.old`에서만 납니다.
- install.ps1의 사용자 PATH(오류 수정): `HKCU:\Environment`의 Path를 `DoNotExpandEnvironmentNames`로 읽고 `-Type ExpandString`으로 씁니다(전에는 .NET이 `%USERPROFILE%` 같은 항목을 풀어 REG_SZ로 고정). 바꾼 뒤 없는 사용자 변수 `CCAM_PATH_CHANGED`를 지우는 SetEnvironmentVariable로 WM_SETTINGCHANGE를 보냅니다. `shims install`의 PATH 안내 한 줄도 같은 방식입니다. 확인은 키 이름만 바꾼 install.ps1 사본으로 임시 키(`HKCU:\Software\ccam-b9-test\Environment`)에 했습니다(진짜 PATH는 건드리지 않음).
- `--dry-run`의 PowerShell 줄(오류 수정): `& { … }` 안에서 바꾸는 변수를 저장해 두고 `Start-Process -FilePath <claude> -ArgumentList '<Go가 만드는 명령줄 그대로>' -NoNewWindow -Wait -PassThru`로 실행한 뒤 변수를 되돌리고 `$LASTEXITCODE`를 남깁니다. `& claude 'a "b"'`는 Windows PowerShell 5.1과 7이 다르게 넘기고(5.1은 안의 `"`를 지우고 빈 인자를 버리고 끝 역슬래시로 뒤 인자를 삼킴), `$env:` 대입은 셸에 남아 다음 `claude`가 그 계정으로 열렸습니다. batch claude면 실제로 실행할 cmd.exe 줄을 보입니다.
- Windows status line(오류 수정): 따옴표가 필요한 ccam 경로는 Claude Code가 쓸 셸에 맞춰 씁니다(Git Bash: 작은따옴표, PowerShell: `& '<경로>'`, 둘 다 `~` 없이). 감싼 기존 명령은 Windows에서 `--wrap-base64 <base64>`(숨긴 플래그)로 적어, 셸마다 다른 따옴표 규칙과 5.1의 인자 전달을 피합니다. Unix는 그대로 `--wrap '<명령>'`. shell()은 Claude Code처럼 PowerShell 7(`Program Files\PowerShell\7\pwsh.exe`, 7-preview)을 먼저 봅니다.
- 바꾸지 않은 것: 심볼릭 링크 바로가기를 ShellExecute(탐색기, 실행 창, Start-Process)로 열면 Windows가 링크를 풀어 argv[0]이 ccam.exe가 되어 대시보드가 열립니다(호스트에서 확인). 하드 링크로 바꾸면 이것은 풀리지만 ccam.exe를 다른 방법으로 바꿀 때마다 낡은 바로가기가 생기므로 심볼릭 링크를 유지하고 문서에 셸에서 치라고 적습니다. Credential Manager는 batch 4의 "알 수 없음" 처리 그대로 충분합니다(remove의 로그아웃은 저장된 로그인을 알 수 없을 때도 실행, 사용량은 Claude Code에 맡김, 복사본 검사는 할 수 없음). Keychain 이름(USER, NFC)과 macOS 대소문자는 batch 4·7의 것을 다시 확인만 했고, macOS에서 NFD로 입력된 폴더 규칙은 여전히 다르게 봅니다(Mac 없음).
- 검토 수정(r1, 데이터): 폴더 합치기(`mergeDir`)는 그룹 쪽 경로가 계정 자신의 파일·폴더(사용자가 만든 링크가 계정 안을 가리킴, `os.SameFile`)이면 "같은 내용"으로 지우지 않고, 그 링크 자리에 계정의 내용을 옮깁니다(유일한 사본이 지워지던 문제). 링크된 위쪽 폴더를 거쳐 같은 파일이면 그대로 둬 백업으로 갑니다.
- 검토 수정(r1, 멈춘 그룹 변경): `group-change.lock`을 Begin부터 Apply(또는 Abort)가 끝날 때까지 잡습니다. 저장과 Apply 사이에 다른 터미널의 doctor --fix가 옛 config로 변경을 끝내고 메모를 지워 Apply가 아무것도 하지 않던 문제입니다. 메모에 계정마다 충돌 답(`choices`: 항목 이름 → `Resolution.String()`)을 적고 Resume이 후보에 있는 답이면 그대로 씁니다. Resume은 실행한 계획을 담은 `*Change`를 돌려주고 doctor가 계정마다 무엇을 옮겼는지(답이 "use mine"·"merge JSON"이면 그 문장으로) 알립니다. Resume이 거절·실패하거나 다른 ccam이 변경 중이거나 `--fix`가 그 일반 항목을 고치지 않을 때(FixOnly=<계정>) doctor는 메모에 적힌 계정의 공유 링크를 config 순서로 고치지 않고 없는 링크·그룹 폴더만 만든 뒤 "the last change of groups is finished" 때 고친다고 말합니다(`group.Noted`).
- 검토 수정(r1, 되돌려 복사): 링크를 지운 뒤 rename 전에 멈춘 복사는 `.ccam-backup/incomplete-<이름>`에 완성본이 있고 자리는 비어 있습니다. `share.Build`(local 대상)가 그것을 제자리로 옮기는 단계를 만들고(Resume), `CheckTargets`가 `Staged` 문제로 알려 doctor --fix(QuickFix)가 옮깁니다. 실행 경로의 `Check`는 lstat을 더 쓰지 않습니다. plugins 항목이 이렇게 멈췄다면 그 사본의 플러그인 경로는 그룹 폴더를 가리킨 채로 남습니다(그룹 폴더는 남아 있어 동작함).
- 검토 수정(r1, remove): 로그아웃은 되돌릴 수 없으므로 `removeAccount`는 맨 앞에서 `canSave`(config의 모르는 줄 `Writable`, 그리고 config.toml을 같은 내용으로 AtomicWrite해 폴더가 새 파일을 받는지)를 보고, 로그아웃은 폴더를 휴지통으로 옮기기 바로 전에만 합니다. 휴지통 이동이 로그아웃 뒤에 실패하면 "is still registered, but logged out now; `ccam login X`"를 붙입니다. 제자리 등록 계정은 그룹을 떠나며 만든 `.claude.json` 백업(`state/mcp/<이름>/backups`)을 상태를 지우기 전에 `<폴더>/.ccam-backup/mcp-<시각>`으로 옮기고 알립니다(계속 쓰는 파일의 백업이 지워지던 문제).
- 검토 수정(r1, 로그인): rename·remove·logout은 `usage --refresh`가 갱신하는 동안 잡는 잠금(`usage.RefreshLock`)을 잡고, 잡혀 있으면 "ccam is renewing the login of X right now"로 거절합니다(갱신된 토큰이 옮겨진 폴더에 저장되지 못해 버려지던 문제). `creds.Stale`·`Has`는 "not logged in"이라도 `.claude.json`에 `primaryApiKey`가 있으면(`creds.APIKey`, usage의 hasAPIKey를 옮김) 동작하는 로그인으로 봅니다(MCP 로그인만 있는 API 키 로그인을 `login --expired`가 브라우저 로그인으로 보내던 회귀). `sameLogin`과 doctor의 같은 로그인 확인은 계정으로 등록되지 않은 `~/.claude`(plain claude)도 비교하고 "plain claude (~/.claude)"라고 부릅니다(`profile.PlainClaude`). config.Load는 `dir` 없는 두 계정이 같은 폴더(`cmp.Or(folder, name)`)를 쓰면 거절합니다. 대시보드의 삭제 질문은 `Backend.SameLogin`으로 로그아웃하지 않는 경우를 CLI처럼 말합니다.
- 검토 수정(r1, 사용량): `usage_source = "claude"`도 Judge의 "login expired"를 `StatusExpired`("login expired → `ccam login X`")로 냅니다. 표의 StatusExpired 줄은 Err를 그대로 쓰고, 갱신하지 않은 이유는 "token not renewed: …"(세션 실행 중, Keychain, 다른 ccam이 갱신 중, 토큰 서버 오류), 사용량 엔드포인트의 401·403은 "login expired: authentication failed (N)"입니다. 한도 기록이 조회 값 위에 덮이면 Report에 `limited`(Claude Code가 한도를 알린 시각)·`limited_windows`가 붙고 `-v`에 "<창> full: Claude Code reported the usage limit <전>, so 100% until the reset" 줄이 나옵니다. `usage --refresh`가 신호로 끊기면 갱신을 저장한 뒤 128+신호 번호(Ctrl+C면 130)로 끝나고, 취소된 조회는 "no response (over 3s)" 대신 "cancelled"입니다. `--wait`에 단위 없는 숫자가 띄어 쓰였으면 `--wait=<n>h`와 "계정 n이면 --wait 앞에"를 안내합니다(`--watch`만 정수).
- 검토 수정(r1, 실행): `opensSession`은 하위 명령을 먼저 봅니다(`claude mcp add x -- <명령>`이 history 질문을 하던 문제). `--fallback`은 `--input-format stream-json`이면 첫 바이트 3초 제한 없이 끝까지 읽습니다. 감싼 status line 명령은 Unix에서 자기 프로세스 그룹으로 돌고, ccam이 TERM·INT·HUP을 받으면 그 그룹을 끝냅니다(Windows는 셸만). `CarryArgs`는 값 개수를 `takes(args, i, arity(name))` 하나로 셉니다. sync 전략의 실행은 `state/mcp/<이름>/sync-checked`(그룹 mcp.json의 stamp head와 `.claude.json`의 시각·크기)가 그대로면 Sync와 그 앞의 실행 중 확인을 건너뜁니다(`mcp.SyncFresh`; Sync가 완전함을 확인하거나 쓴 뒤 기록, Unsync·Keep이 지움). BenchmarkSyncLaunchUnchanged(1 MB `.claude.json`): 479.8 µs → 30.1 µs, BenchmarkLaunchPath는 같음.
- 검토 수정(r1, 단축 명령): ccam이 만든 링크와 그 링크가 실행하게 한 바이너리를 `state/shortcuts.json`에 기록합니다. 다른 ccam의 링크로 보는 것(stale)은 기록된 링크 중 그 바이너리가 없어졌거나(옮겨짐) 바뀐 것(하드 링크가 옛 바이너리의 사본)뿐이고, 기록 전에 만든 Windows 하드 링크만 예외로 ccam 빌드 내용이면 stale입니다. 아직 있는 다른 ccam을 가리키는 기록된 링크는 그대로 둡니다(`go run` 사본이 모든 단축 명령을 가져가던 문제). Check는 새 이름의 기존 파일을 이 ccam의 링크일 때만, 그 계정의 단축 명령이면 ccam이 만든 것도 받아들입니다(사용자의 `ccam-backup` 사본이나 다른 ccam으로의 별칭을 지우던 문제). Install은 이미 맞는 링크도 기록해 둡니다(업그레이드 전 링크).
- 검토 수정(r1, Windows 문구): PowerShell 문자열은 `launcher.PSString`(작은따옴표, `'`와 U+2018–U+201B를 두 번)으로 씁니다: dry run의 변수·`-FilePath`·`-ArgumentList`, status line의 `& '…'`, PATH 안내. `PSQuote`는 없앴습니다. 빈 값으로 두는 변수(`CLAUDE_SECURESTORAGE_CONFIG_DIR=`)가 있으면 dry run이 "Windows PowerShell 5.1(7.5 전)은 ''로 두면 지운다"는 `#` 줄을 덧붙입니다(5.1에서 빈 변수를 만드는 방법이 없음). batch claude에 줄바꿈 인자처럼 실제 실행이 거절하는 dry run은 같은 오류로 실패합니다(`commandLine`이 오류를 돌려줌). `statusline install`은 ccam의 `statusline`을 실행하는 기존 명령(다른 경로·옛 따옴표·`& '…'`)을 감싸지 않고 바꾸며 `--wrap…` 부분은 그대로 둡니다.
- 검토 수정(r1, 그 밖): `mcp.KeepPlan`은 앞선 Keep의 기록(`kept`)도 읽어, Keep이 바꿀 사본을 "자기 서버"라고 하지 않습니다. 옛 ccam(v0.1·v0.2)이 쓴 `version`·`name_shims`는 Load가 무시하고 다음 저장이 뺍니다(약속대로). install.ps1은 `^ccam\.exe\.old(-\d+)?$`인 이름만 지웁니다. `mcp.RemoveLocal`·`Local.Empty`는 쓰는 곳이 없어 없앴습니다. SKILL.md의 `claude mcp list` 문장은 기본(flag) 전략에서만이라고 고쳤습니다.
- 검토 수정(r2, 자동 선택과 API 키): `creds.Has`(next·pick·--fallback이 고르는 기준)는 다시 Claude 로그인이 있을 때만 참입니다(`Judge == ""`, 또는 읽을 수 없는 Credential Manager). r1에서 `.credentials.json` 없는 Console(primaryApiKey) 로그인까지 참이 되어 구독 한도에 걸린 `-p`가 토큰 과금 계정에서 다시 실행되었습니다(계획 11절: API 키 계정을 자동 마지막 수단으로 쓰기는 범위 밖). `creds.Stale`은 그대로 API 키 로그인을 "작동함"으로 보므로 `login --expired`는 건드리지 않고, 사용량 표는 `no limits (API)`입니다. MCP 로그인만 있는 Console 폴더도 이제 자동 선택에서 빠집니다.
- 검토 수정(r2, 만료 문구): "access token 만료"와 "로그인이 사라짐"을 어디서나 다르게 씁니다. 사용량 표와 `--json`의 error: 갱신하지 않은 만료 토큰은 ``access token expired; `ccam X` renews it when it starts``, refresh token이 만료됐거나 Claude Code가 비운 로그인(`creds.Judge`의 "login expired")은 live·cache 출처에서도 조회나 갱신 없이 ``login expired → `ccam login X` ``(전에는 ``run `ccam X` once to refresh``, 비운 로그인은 not logged in). 대시보드는 Err가 `login expired`/`login may be lost`로 시작할 때만 그렇게 쓰고 나머지는 흐리게 `⚠ token expired`. doctor는 이미 구분했습니다. 갱신 오류의 앞말: 서버가 갱신했을지 모르는 경우(응답 유실, 저장 실패)는 `login may be lost: …`, 나머지만 `token not renewed: …`. 갱신 잠금이 잡혀 있으면 갱신만이 아니라 rename·remove·logout일 수도 있어 `another ccam is using this login right now (a refresh, rename, remove or logout)`(usage)와 `another ccam is using the login of X right now (…)`(rename·remove·logout)로 씁니다.
- 검토 수정(r2, `--wait` 안내): 띄어 쓴 `--wait 30`·`--wait 0`은 `--wait takes a duration after '=', such as --wait=30m or --wait=2h`입니다. 숫자에 `h`를 붙이던 것(30이 30시간)과 "계정이면 --wait 앞에"라는, pflag가 플래그 위치를 가리지 않아 따를 수 없는 말을 뺐습니다. 0처럼 waitFor가 거절하는 기간은 `--wait=0`을 권하지 않습니다. `--fallback --wait <값>`도 같은 규칙(`waitHint`)입니다.
- 검토 수정(r2, 멈춘 그룹 변경): 메모에 충돌 답을 모두 적습니다. history.jsonl의 기본은 줄 합치기라 "그룹 것 유지"를 빼고 적으면 Resume이 합쳤습니다. doctor --fix는 `group-change.lock`을 잡은 동안(`group.TryLock`, 기다리지 않음) 멈춘 변경을 끝내고 공유 링크를 고치며, 잡은 뒤 config.toml을 다시 읽습니다(`doctor.Options.Reload`; CLI와 대시보드가 `e.load`를 넘김). 그래서 `claude --version` 사이에 끝난 다른 변경을 옛 config로 되돌리지 않습니다. `group.Resume`은 잡힌 잠금(`*group.Lock`)을 받습니다. 잠금이 다른 ccam에 있으면 아무 계정의 공유 링크도(QuickFix도) 고치지 않고 `its share links are not repaired while another ccam changes the groups`라고 합니다(만들어 둔 링크 때문에 그 ccam의 다음 단계가 `file exists`로 멈추던 문제). 그룹을 바꾸는 명령(group, rename, remove, 대시보드)은 `group.Unfinished`로 "지금 진행 중"(잠금이 잡힘: `another ccam is changing the groups right now; try again when it is done`)과 "중간에 멈춤"(메모만 있음: ErrPending)을 구분합니다.
- 검토 수정(r2, doctor 미리보기): `--dry-run doctor --fix`는 멈춘 변경의 계정에 대해 설정 순서의 계획 대신 `group.Preview`(메모의 순서와 충돌 답, 앞 계정이 그룹에 넣을 것을 Pending으로)의 계획을 보이고, `--fix finishes it in its order (b, a, c), …`라고 말합니다. 그 뒤 계정의 미리보기도 그것을 Pending으로 봅니다. 미리보기 문구에 "use mine"과 "merge JSON" 답의 경우를 더했습니다.
- 검토 수정(r2, 되돌려 복사 뒤의 실행): 멈춘 되돌려 복사의 완성본(`.ccam-backup/incomplete-<이름>`)이 있는데 그 자리가 다시 생겼으면(그 사이 실행으로 Claude Code가 projects/ 등을 만듦) `CheckTargets`가 `StagedAside`로 알립니다(Warn, 완성본 경로를 말하고 옮기지 않음; --fix도 고쳤다고 하지 않음). 어느 쪽을 남길지는 사용자만 압니다. 실행 경로의 `Check`는 그대로입니다. 완성본을 제자리로 옮기는 단계의 설명은 `restore …(copied back from the group before a stop)`입니다.
- 검토 수정(r2, 그룹 항목이 계정을 가리킬 때): 그룹의 항목 자체가 들어오는 계정의 같은 항목으로 가는 링크(사용자가 groups 폴더에 만든 것, `os.SameFile`)이면 그 링크를 지우고 계정의 내용을 그룹으로 옮긴 뒤 연결합니다(OpUnlink → OpAdopt → OpLink, 메모 한 줄). 전에는 파일은 링크 고리(`too many levels of symbolic links`), 폴더는 `file exists`로 매번 실패했습니다.
- 검토 수정(r2, remove의 백업): import한 계정의 `.claude.json` 백업을 그 폴더로 옮기지 못하면 `state/mcp/<이름>/backups`는 지우지 않고 남겨 그 경로와 같은 이름의 새 계정이 보게 된다는 것을 말합니다. 나머지 이름 상태는 지웁니다.
- 검토 수정(r2, 다른 ccam의 바로가기): 아직 있는 다른 ccam으로 가게 ccam이 만든 바로가기(`shim.Other`)는 doctor가 "missing"이 아니라 Info로 ``shortcuts in <bin> that run another ccam, which is still installed: ccwork → <경로>; `ccam doctor --fix` points them at this one``이라고 하고, 명시적인 --fix는 이 ccam으로 다시 잇습니다(`shim.Repoint`; add·import·`shims install`의 Install은 전처럼 그대로 둠). missing·older 경고의 fixed는 Install이 그 이름을 실제로 만들었을 때만입니다. add·import의 줄은 `shortcut: X (runs another ccam, <경로>; …)`입니다.
- 검토 수정(r2, status line 따옴표): 예전 ccam status line을 알아볼 때 따옴표 친 경로를 쓴 규칙대로 읽습니다(sh: `'…'\''…'`와 역슬래시, PowerShell: 두 번 쓴 `'`와 U+2018–U+201B). 경로에 `'`가 있으면(O'Neil) 자기 줄을 다시 감싸던 문제입니다.
- 최종 확인 수정(e2e -race): batch 8부터 `go test -race ./internal/e2e`는 ccam과 가짜 claude도 -race로 빌드하는데, -race 바이너리는 0으로 끝날 때마다 1초를 기다립니다(GORACE `atexit_sleep_ms`, 기본 1000). 테스트가 둘을 수백 번 실행해 패키지가 go test의 10분 제한을 넘겨 실패했습니다(CI의 `go test -race ./...`도 같음). race 빌드에서 TestMain이 GORACE 앞에 `atexit_sleep_ms=0`을 붙입니다(개발자가 준 옵션이 뒤에 와서 이김). 이제 약 70초이고, 자식 프로세스의 race 보고는 없습니다(`log_path`로 확인). TestRaceBuildExitsAtOnce(race 빌드에서만)는 `ccam --version` 세 번 중 가장 빠른 것이 0.5초 안인지 봅니다(전에는 1.02초).
- 소유자 결정(2026-10-24, migrate): `ccam migrate`는 MCP 로그인(`mcpOAuth`)을 계속 복사하지 않습니다(위 migrate 항목의 소유자 확인). 이유: 복사한 refresh token은 한 곳에서만 갱신되므로 먼저 갱신한 쪽이 나머지 보유자(원본 `~/.claude` 포함)를 로그아웃시킵니다.
- 소유자 결정(2026-10-24, D12): `ccam next --auto`·`ccam pick`·`ccam --fallback`과 대시보드의 n은 같은 Claude Team(또는 Enterprise) 조직의 좌석끼리도 개인 요금제끼리처럼 여유가 가장 많은 계정을 고르고, 좌석을 자동 선택에서 빼지 않습니다(계획 10장의 (a)·(b)가 아니라 지금 동작 유지). 다른 조직으로는 `cross_org`(`--cross-org`) 없이 가지 않고, 같은 Claude 계정의 두 폴더는 서로를 대신하지 않습니다. 이유: 소유자가 한 조직 안의 자동 선택을 유지하기로 했고, Anthropic의 Team 좌석 도움말(계획 9.2, "Users can't route their work through another user's account to use that user's remaining usage.")은 소유자에게 전달됐습니다. 소유자 구성(한 Team 조직의 좌석 c1-c4·cj, `[profile.login]` 없는 옛 `[profile.share]` 형식 config.toml, `.claude.json`의 신원, c1의 한도 기록)을 e2e `TestSeatsOfOneTeamStandInForEachOther`·`TestSeatsStayInTheirOrganizationAndAccount`와 `TestDashboardMostRoomAmongSeats`(실제 Backend로 n)가 지킵니다. 좌석을 빼면 이 셋과 `TestAutoStaysInTheOrganization`이 실패합니다(복사본에서 확인).
- 오류 수정(`--fallback`의 계정 사슬): 다음 계정을 마지막으로 시도한 계정에만 맞춰 골라, c1 → c3 다음에 c1과 같은 Claude 계정인 다른 폴더(c1이 막 닿은 한도를 같이 씀)를 다시 실행했고, 조직을 모르는 계정(어디에나 맞음)을 거치면 다른 조직의 계정도 골랐습니다. 이제 `fallbackTarget`은 시도한 모든 계정과 맞는 계정만 고릅니다(`orgs.fits`: 같은 pool, 같은 계정 아님; `--wait` 뒤의 다시 고르기는 그대로). 테스트: `TestFallbackFitsEveryTriedAccount`, e2e `TestSeatsStayInTheirOrganizationAndAccount`(전에는 `c1,c3,dup`을 실행하고 0으로 끝남).
- CI 수정(좀비 프로세스): GitHub Actions의 컨테이너 작업(debian, alpine, fedora, arch)은 PID 1이 `tail -f /dev/null`(`docker create --entrypoint tail`)이라 고아 프로세스를 거두지 않습니다. 끝난 백그라운드 세션은 좀비로 남고, `session.StartTime`이 좀비에도 시작 시각을 돌려줘 ccam의 표시(`Count`)와 Claude Code의 기록(`sessions/<pid>.json`, `daemon.lock`, `ClaudeRuns`)이 계속 실행 중으로 셌습니다(`TestBackgroundSessionKeepsTheAccountRunning`: "work is running"). 이제 끝났지만 부모가 거두지 않은 프로세스는 실행 중이 아닙니다: Linux는 `/proc/<pid>/stat`의 상태가 Z·X, macOS는 `kinfo_proc`의 `p_stat`이 SZOMB(5)이면 시작 시각이 없습니다. Windows는 이미 `GetExitCodeProcess`가 STILL_ACTIVE일 때만 세므로(핸들이 남은 끝난 프로세스도 안 셈) 그대로이고, 같은 테스트가 Windows 호스트에서 통과합니다. 테스트: `TestUnreapedProcessesDoNotRun`(거두지 않는 도우미 프로세스 아래의 좀비; 전에는 시작 시각, 표시, 기록 모두 실행 중). e2e 실패 자체는 `unshare --user --map-root-user --pid --fork --mount-proc`로 PID 1이 `sleep`인 이름공간에서 재현했고(좀비 `fakeclaude`가 남음), 고친 ccam으로는 통과합니다.
- CI 수정(status line 테스트): `TestWrappedStatusLineEndsWithCcam`은 `kill(-pgid, 0)`으로 명령의 프로세스 그룹이 남았는지 봤는데, 거두는 이가 없는 좀비(위 컨테이너의 `sleep`)도 그룹에 들어 있어 실패했습니다. 이제 Linux에서는 `/proc/*/stat`에서 그 그룹의 Z·X가 아닌 프로세스를 찾고, 다른 Unix에서는 전처럼 kill로 봅니다. 제품 코드(`ownGroup`: Setpgid와 Cancel의 `kill(-pgid, SIGKILL)`)는 그대로이며 그룹을 실제로 끝냅니다: Cancel이 셸만 끝내게 바꾸면 이 테스트가 보통 시스템과 거두지 않는 PID 1 아래 모두에서 실패하는 것을 확인했습니다.
- CI 수정(Windows의 /ccam:switch): Windows의 `hookSwitch`는 `CCAM_RELAY`가 `2:<pid>`이기만 하면 relay 값을 메모에 적고 "type /exit; ccam then carries …"라고 했습니다(`TestRelayOldProtocol`의 `2:1`). 그래서 relay 세션의 Bash 도구에서 실행한 claude의 메모도 child 0으로 남아, relay의 claude가 /exit로 끝날 때 그 메모로 hop할 수 있었습니다. 이제 Windows에도 `session.Parent`(CreateToolhelp32Snapshot의 th32ParentProcessID; Windows는 끝난 부모의 pid를 다시 쓰므로, 끝났거나 자식보다 늦게 시작한 부모는 부모가 아님)와 `session.Exe`(QueryFullProcessImageName, 실행 중일 때만, 링크 풂)가 있고, 훅은 Unix와 같은 `launcher.RelayChild`로 relay의 claude일 때만 relay와 child를 적어 "type /exit; ccam then carries …"라고 합니다(Windows에서는 여전히 아무것도 끝내지 않음). 아니면 `/exit, then run ccam next --continue` 안내입니다. `CLAUDE_PID`가 없는 Claude Code는 전처럼 relay 값만 적습니다. 판단: npm의 `claude.cmd`는 relay가 띄운 cmd.exe 아래에서 node로 돌므로, `RelayChild`는 부모가 `batchCommand`의 cmd.exe(`batchShell`)이고 그 부모가 relay인 claude도 relay의 것으로 봅니다(지시의 "RelayChild와 같은 규칙"에 더한 것; 빼면 npm으로 설치한 Windows 사용자의 relay가 /exit 뒤 스스로 이어 가지 않게 됨). Windows에서도 부모를 알게 되어 ccam이 띄운 usage probe의 기록을 세지 않습니다. 테스트: e2e `TestRelayOldProtocol`(플랫폼별 기대, Windows에서는 sh 없이도 실행; 전에는 호스트와 CI에서 `2:1` 실패), cli `TestSwitchHookUnderARelay`(Windows에서도 실행; 전에는 Child 0), launcher `TestRelayChildOnWindows`(자기 자식, 다른 프로세스의 손자, 다시 실행한 같은 프로그램, cmd.exe 아래의 batch, 다른 프로그램), `TestHopOK`의 Windows 메모 두 행, session `TestParentAndExe`·`TestClaudeRunsLeavesOutItsOwnChildren`을 Windows에서도 실행.

## 2026-10-24: 자동 전환(auto_switch), --brief, 대시보드 Agents 탭

- auto_switch 핵심(Phase 3, batch I1): config.toml의 `auto_switch = true`(기본 끔)면 Linux·macOS에서 대화형 세션을 relay가 띄웁니다(`relay = true`와 같음, Windows는 무시: `LaunchThen`의 조건 하나). `ccam hook stop-failure`는 한도 행을 기록한(`usage.SaveLimit` 성공) 뒤에만 `autoSwitch`로 판단합니다. 순서: 순수 함수 `eligible`(꺼짐·계정 단위 한도 아님(Classify가 account·model 아님)·reset 모름 → 평소 알림, reset이 15분(`nearReset`) 안 → 기다린다는 알림, Remote Control(D11) → 남긴다는 알림, `CCAM_RELAY`가 `2:<pid>`가 아니거나 `CLAUDE_PID` 없음 → relay 없음 알림, relay의 자식이 아니거나 끝난 claude → 평소 알림, 요금제 모름 → 알림) → `autoTarget`(훅 시작부터 6 s, `autoDeadline`) → 한도 뒤 사람의 프롬프트 없음(`transcript.PromptedAfter`) → 조상·시작 시각 재확인 → 메모(`chosen`, 새 필드 `why`, `relay`, `child`, `stopped`) → pick 표시(`state/picks/<계정>`) → `launcher.Terminate`. 옮길 때 훅은 아무것도 출력하지 않습니다. relay는 claude가 143으로 끝나면(`hopOK`, Phase 2 그대로) 알림 `ccam: p1 hit its 5-hour limit (resets 3:45pm). Moving this conversation to p2 (12% of its 5 hours used, the least).`(stderr가 터미널일 때만, 저장값이면 `; saved 3h 0m ago`)과 줄 `ccam: p1 hit its 5-hour limit; continuing this conversation as p2`를 쓰고 hop합니다. hop의 `ccam next`는 chosen 있는 한도 메모일 때만 고정 문장 `handoff.ContinuePrompt`(D3, 상수 하나)를 `--resume …`(fork면 `--fork-session`) 바로 뒤에 넣습니다. /ccam:switch hop과 손으로 한 `next --continue`에는 넣지 않습니다.
- 대상(D7 b): 떠나는 계정과 같은 pool(한 Team·Enterprise 조직의 좌석끼리, 또는 개인 요금제끼리)의 다른 계정만입니다. `cross_org`는 적용하지 않고(`newOrgs` 뒤 `cross = false`), 같은 Claude 계정(`SameAccount`), API 계정, OrgType을 모르는 계정(`SamePool`이 어디에나 맞추므로 직접 거름), 사용량 크레딧이 켜진 계정(D4: 사용량 응답의 `extra_usage.is_enabled`, 그 값이 없는 저장값은 꺼짐)은 빼고, 폴더를 신뢰한 계정만 고릅니다. 고르는 규칙은 next --auto의 Policy(auto_max_usage, auto_strategy; 한도 창이 Opus·Sonnet 주간이면 그 계열, 아니면 한도 행 앞의 마지막 실제 모델)이고, 2분 안에 고른 계정은 뒤로 갑니다(`spread`, `pickOnce`에서 빼낸 함수로 pick 표시를 그대로 씀). 사용량은 live(만료 토큰은 저장값)이고 `usage_source = "claude"`면 저장값만 씁니다(훅에서 프로브 없음). 고르려는 계정은 `creds.Has`로 로그인을 한 번 보고, Claude Code가 갱신할 수 없으면(refresh token 만료·비움) 빼고 다시 고릅니다(계정마다 한 번, macOS는 Keychain 한 번). 조회와 이 확인은 모두 고루틴 + select 안이라 조회나 Keychain이 멈추면 고르지 않은 것(평소 알림)이 됩니다. 조회기(`e.fetcher()`)와 시각은 고루틴 밖에서 만들어 넘깁니다(`reportsWith`; `reportsOf`는 그대로 감쌈): 기한이 지나 버려진 고루틴이 테스트가 바꾸는 패키지 변수를 읽지 않게.
- 스펙과 다르게 정한 것: (1) 계획의 `Report.RefreshExpired` 대신 고른 계정만 `creds.Has`(orchestrator 결정): 60초 캐시나 저장값만 쓰는 경우에도 죽은 로그인을 잡습니다. (2) claim은 `state/handoff/claims/<계정>`이 아니라 pick 표시: `claims`라는 계정의 메모 폴더와 겹치고, pick 표시는 rename·remove가 이미 옮기고 지웁니다. (3) Remote Control은 `"type":"bridge-session"` 문자열 검사가 아니라 훅 환경의 `CLAUDE_CODE_BRIDGE_SESSION_ID` 또는 대화 끝의 마지막 bridge-session 행의 id(`transcript.RemoteControl`)로 봅니다. Remote Control을 끄면 빈 id의 행이 남기 때문입니다(2.1.310 바이너리 확인). (4) 신뢰는 새 `mcp.SessionTrusts`(2.1.310의 세션 신뢰: git 안에서는 저장소 꼭대기까지, 밖에서는 모든 상위 폴더)입니다. `mcp.Trusts`(.mcp.json 규칙)는 git 밖의 상위 폴더 신뢰를 세지 않아, 그 대상을 빼고 "폴더를 한 번 열라"는 알림을 내면 열어도 대화상자가 나오지 않아 소용이 없습니다. 바이너리에서 읽었고 실행 확인은 수동 QA Q6입니다. (5) `transcript.prompt`가 로컬 명령 행(`<command-name>`, `<local-command-…>`, isMeta·origin 없음)과 압축 요약 행(`isCompactSummary`)을 사람의 프롬프트로 세지 않습니다. 한도 뒤 `/usage` 하나로 `LastLimit`이 한도를 놓쳐 기록이 빠지던 문제이고, `PermissionMode`와 `PromptedAfter`도 같은 함수를 씁니다. (6) `launcher.Terminate`는 플랫폼별 파일 없이 하나입니다: Go의 `os.FindProcess`가 Linux에서 pidfd를 잡고 `Signal`이 그것으로 보냅니다. 보내기 전 확인은 `RelayChild`와 시작 시각(거두지 않은 좀비는 시작 시각이 없음)이고 Windows는 오류입니다. (7) 자리 없음 알림의 "Claude Code waits for p1 here"는 reset이 24시간 안일 때만(넘으면 Claude Code는 기다리지 않고 메뉴를 엶), `/ccam:switch p2 after …`는 그 계정이 떠나는 계정보다 먼저 풀릴 때만 붙고, 자리 있는 계정이 모두 신뢰하지 않은 계정이면 그 알림만 냅니다. (8) 좌석 거절 알림은 없고(D7 b), 좌석의 자리 없음 알림은 `accounts in <조직 이름>`(이름이 없으면 `accounts in this organization`)입니다.
- 훅 알림 문구: 가까운 reset `ccam: p1 hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`(Remote Control이면 `…, which resets in 9m. Remote Control is on, so Claude Code does not wait on its own: send a prompt after the reset.`), Remote Control `<hit>. This session is connected to Remote Control and would not reconnect as another account, so ccam leaves it here.`, relay 없음 ``<hit>. This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.``, 요금제 모름 `<hit>. ccam does not know p1's plan, so auto_switch leaves this session.`, 자리 없음 `<hit>. None of your other personal plans has room now; p2 frees first, at 12:30am. Claude Code waits for p1 here; /ccam:switch p2 after 12:30am moves it sooner.`, 신뢰 안 됨 `<hit>. p3 has not trusted this folder yet, so the conversation was not moved there. Open the folder once as p3 to allow it.`. 시간 초과, 한도 뒤 프롬프트, 재확인 실패, Terminate 실패, 잘못된 Policy, 다른 계정을 전혀 모를 때는 평소 문구입니다. `<hit>`는 `handoff.HitLimit`, 창 이름은 `handoff.WindowLabel`, OSC는 `handoff.Notification`이며 셋 다 cli에서 handoff로 옮겨 relay와 함께 씁니다.
- 하지 않은 것(이 batch 밖): `ccam hook --help`, doctor 줄, 플러그인, README·사이트, e2e(fakeclaude). CLAUDE.md는 성능 규칙의 exec 예외 문장에 `auto_switch = true`(Linux·macOS, relay를 함께 켬)를 넣고, 규칙에 auto_switch 한 줄(한도 행을 기록한 뒤에만, 한 pool 안에서만, 다른 조직이나 같은 Claude 계정의 다른 폴더로는 옮기지 않음, cross_org는 적용하지 않음)을 더했습니다. hook 테스트 환경(`hookEnv`)은 `CLAUDE_CODE_BRIDGE_SESSION_ID`도 비웁니다: Remote Control이 켜진 세션에서 테스트를 돌리면 auto_switch 판단이 바뀝니다.
- 테스트: config `TestRoundTrip`(auto_switch), `TestAutoSwitchIsASetting`; handoff `TestNotification`, `TestHitLimitAndWindowLabel`, `TestNotesPerSession`(why); transcript `TestPrompt`, `TestPromptedAfter`, `TestRemoteControl`, `TestPermissionMode`·`TestLastLimitEndsTheLastTurn`에 로컬 명령·압축 요약 행; mcp `TestSessionTrusts`; launcher `TestTerminateOnlyTheRelaysClaude`(다른 relay·자식·시작 시각이면 안 보냄, 진짜 SIGTERM, 끝난 프로세스, 거두지 않은 좀비), `TestTerminateEndsNothingOnWindows`, `TestLimitHopSays`; cli `TestEligible`, `TestStayNotes`, `TestNoRoomNote`, `TestAutoTarget`(16행), `TestAutoTargetDeadline`, `TestAutoTargetStartsNoClaude`(`usage_source = "claude"`에서 Claude Code를 띄우지 않고 저장값의 나이를 말함), `TestAutoSwitchHook`(옮김, 한 조직의 좌석, 다른 조직, cross_org, 기록된 login, 요금제 모름, 꺼짐, 지출 한도, 기록 실패, relay 없음·옛 relay·다른 relay, bridge 행·환경 변수, 가까운 reset, Terminate 실패, 자리 없음, 한도 뒤 프롬프트, 시간 초과), `TestHookSkipsWhenClaudeGone`, `TestContinueArgsCarriesThePrompt`, `TestNextHopFollowsItsNote`(프롬프트 있음·없음). 판단 하나씩을 빼 보는 변이로 테스트가 잡는지 확인했고, 잡지 못하는 것은 둘입니다: 저장 직전의 시작 시각 재확인(경쟁 창이라 단위 테스트로 만들 수 없음, `Terminate`가 다시 확인)과 API 계정 제외(Fetch가 이미 API 계정을 고를 수 없게 함).
- 실행 경로 측정: 바뀐 것은 `config.Load`(필드 하나)와 `LaunchThen`(조건 하나)뿐입니다. scripts/bench-compare.sh HEAD는 다른 세션의 브라우저 테스트 부하 아래에서 이 batch가 건드리지 않은 profile 패키지의 TopLevelValue가 +23.57%(p=0.000)로 실패했고, 미리 빌드한 HEAD와 작업 트리의 테스트 바이너리를 ABBA 순서로 12회씩 번갈아 돌린 비교에서는 모두 차이가 없습니다(~): Load/groups 25.53µ → 27.53µ (p=0.887), Load/old 34.89µ → 34.80µ (p=0.811), LaunchPath 117.6µ → 113.0µ (p=1.000), ResolveClaudeCached 14.47µ → 14.45µ (p=0.702), SyncLaunchUnchanged 30.64µ → 31.10µ (p=0.266), TopLevelValue 178.1µ → 175.3µ (p=0.755), FetchCache/no-limit 175.8µ → 191.1µ (p=0.478), FetchCache/limit 245.0µ → 256.9µ (p=0.178). scripts/perf-check.sh p95: `--dry-run work` 4.81 ms, `work` 4.88 ms, 단축 명령 6.95 ms, `list` 5.29 ms(최대 9.3 MB). 저장값만 쓰는 훅(`usage_source = "claude"`, 세 계정, 자리 없음 알림까지의 전체 판단, 이 셸을 relay·sleep을 claude로 둔 scratch `CCAM_HOME`)은 hyperfine 평균 11.9 ms(최대 17.3 ms, 기준 50 ms)입니다. 같은 장면에서 side에 자리를 주면 실제 바이너리의 훅이 아무것도 출력하지 않고 sleep을 SIGTERM으로 끝내며(종료 143) 메모에 chosen side와 why `10% of its 5 hours used, the least; saved 1m ago`, `state/picks/side`를 남깁니다.
- 대시보드 Agents 탭(계획 3의 10, 보류였던 것): Accounts 다음 두 번째 탭(`Accounts  Agents  Groups  Folders  Extensions  Health`)입니다. 탭을 처음 열 때, `r`, 세션을 멈춘 뒤, 설정이 바뀐 뒤 다시 열 때 `ccam agents`와 같은 `listAgents`(계정마다 `claude agents --json`을 동시에, 각 15초)를 한 번 부릅니다(`Backend.Agents`). 계정별 메시지로 나누지 않은 것은 답이 오는 대로 행이 끼어들어 커서가 다른 세션으로 옮겨 가지 않게 하려는 것이고, 그 대신 응답 없는 계정이 있으면 탭이 최대 15초 기다립니다. 열은 `ccam agents`와 같은 Account·ID·Name·State·Folder·Started이고 State·Folder 글자는 `printAgents`에서 꺼낸 같은 함수(`agentEntry.stateText`, `tildeDir`)에서 나옵니다. 좁으면 Started, Name, Folder 순으로 뺍니다(`agentColumns`, 순수 함수). 묻지 못한 계정은 행 아래 `✘ <계정>: could not list its sessions: …` 줄, 세션도 실패도 없으면 `ccam agents`의 `No sessions. …` 문장입니다(tui는 cli를 가져올 수 없어 문장을 옮겨 적음).
- Enter는 `Launch`(`attach <id>`)로 대시보드를 끝내고, `runHome`의 기존 분기가 `ccam attach`와 같은 `launcher.LaunchWith`로 exec하므로 대시보드로 돌아오지 않습니다(Accounts의 Enter와 같음, `runHome`은 그대로; 2.1.310 `claude attach --help`: ←는 agent view, Ctrl+Z는 셸). x는 계정 지우기와 같은 파괴적 확인(처음 선택은 `No, keep it`) 뒤 그 계정으로 `claude stop <id>`(ccam이 실행 중 거절 때 안내하는 `ccam <이름> stop <id>`과 같은 동작, 대화는 남음)를 실행하고, 성공이든 실패든 목록을 다시 읽습니다. dry run은 거절합니다. id 없는 행(열린 세션, job id 없는 bg 기록)은 Enter·x에 이유만 보여 줍니다. `--all`·logs·rm·respawn·자동 새로 고침은 CLI에만 둡니다. 판단: 멈춤은 계획에 없던 유일한 새 기능이라(사양 Q1) 소유자가 빼라고 하면 `StopSession`·`stopSession`·x 글자와 그 테스트만 지우면 됩니다.
- 두 claude 호출은 `asAccount`(계정 환경, 15초 제한)를 함께 쓰고, `WaitDelay` 2초(패키지 변수 `agentsWaitDelay`)를 둡니다: claude가 남긴 프로세스가 출력 파이프를 쥐고 있으면 `Output`이 그것을 기다리고, 그동안 키를 받지 않는 대시보드가 멈추기 때문입니다(`ccam agents`에도 적용). 고친 것: job id 없는 background 기록(state 없이 status만)이 `ccam agents`에서 `busy, busy`로 나오던 것을 `busy`로. `ccam agents --help`에 탭을 알리는 문단을 더했습니다.
- 테스트: tui `TestAgentColumns`(폭 표, 그리고 40칸(긴 목록은 56칸)부터 130칸까지 모든 줄이 폭 안), `TestAgentsTabListsAndAttaches`, `TestAgentsTabEmptyFailedAndLoading`, `TestAgentsTabStopAsksFirst`; 탭 순서가 바뀌어 `TestGroupsTabCreatesAndEdits`·`TestRemoveStartsOnNo`·`TestFolderColumnsLineUp`·`TestFolderRulesThroughASymlink`에 `right` 하나씩, `TestScreensFit`·`TestSmallTerminals`에 Agents 화면. cli `TestAgentStateText`(고치기 전 `busy` 행만 `busy, busy`로 실패), `TestDashboardAgentsTab`(셸 스크립트 claude와 실제 backend: 목록·폴더·시각·실패 줄, 멈춤 성공·실패·dry run, `sleep 3`을 남기는 claude에도 0.1초 대기 뒤 끝남(WaitDelay 없이는 3초로 실패), 대시보드에서 → ↓ Enter가 `Launch personal [attach 49ec0028]`). e2e `TestAgentsAcrossAccounts`는 그대로 통과. 실행 경로는 건드리지 않아 benchstat 없음.
- auto_switch e2e(batch I2): fakeclaude에 `FAKE_HOOK=stop-failure`를 더했습니다. `FAKE_HOOK_FROM`(쉼표 목록)의 계정으로 돈 실행은 대화(`FAKE_SWITCH_TRANSCRIPT`)에 2.1.306 키의 합성 행(선택적으로 permission-mode 행과 bridge-session 행, 그리고 five_hour 한도 행)을 쓰고, Claude Code가 훅에 주는 입력과 환경(`CLAUDE_PID`=자기, `CLAUDE_CODE_SESSION_ATTENDED=1`, `CLAUDE_CODE_ENTRYPOINT=cli`, `CLAUDE_PROJECT_DIR`, `CLAUDE_EFFORT`, 비운 `CLAUDE_CODE_BRIDGE_SESSION_ID`)으로 진짜 `ccam hook stop-failure`(`FAKE_CCAM`)를 돌려 기다린 뒤, terminalSequence를 터미널에 쓰고 1초(`hookGrace`) 더 갑니다. 그동안 온 SIGTERM은 143으로 끝내며 `FAKE_TERMS`에 계정을 적습니다. 그래서 e2e는 바꾼 `Terminate`가 아니라 진짜 relay, 훅, `Terminate`(Linux는 pidfd), exec hop을 봅니다. 그 밖에 `FAKE_LIMIT_RESET`(기본 1h), `FAKE_EFFORT`, `FAKE_BRIDGE`(`off`면 연결 행 뒤에 빈 id 행), `FAKE_LIMIT_AFTER`(그 파일이 생길 때까지 기다린 뒤 한도), `auth login`의 `FAKE_ORG_TYPE`·`FAKE_ORG_UUID`(기본은 지금처럼 org-1 Team)입니다. fakeclaude는 Windows·macOS로도 빌드됩니다.
- e2e harness: `newHarness`는 개발자 세션의 변수(`CCAM_PROFILE`, `CCAM_RELAY`, `CLAUDE_CONFIG_DIR`, `CLAUDE_PID`, `CLAUDE_EFFORT`, `CLAUDE_PROJECT_DIR`, `CLAUDE_CODE_SESSION_ATTENDED`, `CLAUDE_CODE_ENTRYPOINT`, `CLAUDE_CODE_BRIDGE_SESSION_ID`)를 물려주지 않습니다. 백그라운드 Claude Code 세션처럼 `CLAUDE_CODE_SESSION_ATTENDED=0`인 셸에서 돌리면 `TestRelayOldProtocol`이 실패했고(훅이 아무도 없는 세션으로 봄), 고친 뒤에는 이 변수를 모두 합성 값으로 둔 채로 `TestAutoSwitch*`·`TestRelay*`가 통과하며 가짜 `CLAUDE_CONFIG_DIR`에는 아무것도 쓰이지 않습니다.
- 테스트(internal/e2e/autoswitch_test.go, Linux·macOS만): hop은 `TestAutoSwitchCarriesOn`(개인 요금제 둘, work의 argv가 정확히 `--resume <파일> --fork-session <ContinuePrompt> --add-dir /tmp --permission-mode acceptEdits --effort high`, relay의 알림과 줄, 한도 표시가 1시간 뒤, 같은 PID와 같은 `CCAM_RELAY`, config.toml에 relay 없음), `…SameTeamOrg`(한 조직의 좌석 둘, D7 b), `…DeadLogin`(자리가 가장 많은 계정의 refresh token이 비었으면 다음 계정), `…RemoteControl`(연결 행이면 남기고, 빈 id 행이 뒤따르면 옮김), `…ChainStops`(공유 history에서 personal → work → side, 한도 표시가 있는 계정으로 돌아가지 않고 side에 남음, 두 번째 hop은 프롬프트를 다시 넘기지 않음), `…TwoSessions`(두 폴더의 두 세션이 각각 work와 side로, pick 표시 덕분)입니다. 남김은 `…OtherOrg`(다른 조직의 좌석, 좌석에서 개인 요금제, 개인 요금제에서 좌석, cross_org를 켜도 개인 요금제에서 좌석), `…NoRoom`, `…Untrusted`, `…NotRelayed`(터미널 없음), `…Off`(relay = true, auto_switch 꺼짐)입니다. 판단은 fake가 SIGTERM으로 끝났는지(`FAKE_TERMS`)와 어느 계정으로 돌았는지(`FAKE_RUNS`), 알림 문구, 메모와 한도 표시로 합니다. 사용량은 방금 저장한 값이고 `HTTPS_PROXY`는 닫힌 포트라 요청이 나가지 않습니다.
- 스펙과 다르게 정한 것: (1) 15분 안 reset, subagent, throttle, 조직 정지는 e2e에서 빼고 단위 테스트에 맡겼습니다(`TestAutoSwitchHook`의 near reset, `TestLimitHookRecordsTheLimit`의 subagent·조직 정지, `TestLimitHookAndNextContinue`·`TestLimitHookSkipsAnEarlierLimit`의 throttle). 뒤의 셋은 `autoSwitch`에 닿기 전에 끝나는 판단이고 near reset은 `eligible`의 순수 판단입니다. 그래서 `FAKE_LIMIT_WINDOW`와 `FAKE_AGENT_ID`는 만들지 않았습니다. (2) 같은 pool에 다른 계정이 없으면 I1의 훅은 평소 알림을 내므로 OtherOrg는 그 문구를 확인합니다. (3) NoRoom은 personal의 reset을 3시간 뒤로 둡니다: "frees first"는 그 계정이 떠나는 계정보다 먼저 풀릴 때만 붙는데(I1) work의 창은 2시간 뒤에 풀립니다. (4) fake는 훅 환경의 `CLAUDE_CODE_BRIDGE_SESSION_ID`를 늘 비우고 Remote Control은 대화 행으로만 알립니다. 실제 Claude Code는 연결 중에 둘 다 두지만, 이렇게 해야 e2e가 `transcript.RemoteControl`을 양쪽(연결이면 남김, 끈 뒤면 옮김)으로 확인하고, 환경 변수 쪽은 단위 테스트가 봅니다. (5) `…CrossOrgConfig`는 OtherOrg 표의 한 행입니다.
- 변이 확인(규칙 하나씩 깨고 e2e를 돌린 뒤 되돌림): cross_org를 무시하는 필터, `creds.Has`, 대화 행의 Remote Control, bridge 행의 id, 한도 hop의 프롬프트, `spread`, pick 표시, `SessionTrusts`, `Terminate`의 신호, auto_switch가 relay를 켜는 조건, `auto_switch` 설정 자체를 깨면 각각 해당 테스트가 실패합니다. I1 코드의 오류는 e2e에서 드러나지 않았습니다. 시간: `TestAutoSwitch*`는 빌드를 빼고 약 12초(그중 9초가 남김 실행 아홉 번의 `hookGrace`), `-race`로 약 15초입니다. `go test ./internal/e2e`는 61.9초, `go test -race ./internal/e2e`는 90.9초이고, hop 테스트 넷은 `-count=5`로 매번 통과합니다.
- 남은 문제(결정 필요): 떠나는 계정의 pool에 다른 계정이 없을 때(좌석들 사이의 개인 요금제 하나, 조직에 좌석 하나) 평소 알림은 "`ccam next --continue` carries on as another account."인데, `ccam next --continue`는 같은 pool만 보므로 `no logged-in account other than personal`로 거절합니다(scratch에서 확인). 이번 round 전부터의 문구이고 auto_switch가 꺼져도 같습니다.
- `ccam next --continue --brief`(계획 3의 2단계, 보류였던 것, batch I3): 이어 갈 대화를 고르는 것(메모, 마지막 메시지, 소유 계정)과 계정 선택(`--auto`, 메모가 정한 계정, 한도 기록, sign-in 줄)은 `--continue` 그대로이고, `--resume` 대신 새 대화를 시작합니다. ccam이 모델 없이 대화 파일을 처음부터 끝까지 한 번 읽어(`transcript.ReadDigest`) Markdown 요약을 `<state>/brief/<세션 id>.md`(0600, `fsutil.AtomicWrite`)에 쓰고, Claude Code를 위치 인자 프롬프트 하나 `Read @"<파일>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.`로 시작합니다. Claude Code는 첫 프롬프트의 `@"…"` 파일을 첨부하고 그 글을 새 대화 기록에 남기므로, 새 계정은 캐시 없이 대화 전체를 읽는 대신 몇 천 토큰만 읽습니다. stderr는 `→ work → personal` 다음에 `starting a new conversation with ccam's summary of "<제목>" instead of resuming it (about 182k tokens)`와 `summary (6k characters): <파일>`.
- 요약 내용(이 순서, 빈 부분은 뺌): 제목, 대화 파일 경로(자세한 것은 그 JSONL을 통째로 읽지 말고 검색하라는 안내), 첫 요청(요청이 5개 이상일 때), Claude Code가 마지막 압축 때 쓴 요약(앞뒤 고정 문단을 뺌, Artifact 안내는 남김), 마지막 요청 4개, Claude의 마지막 답(그 뒤에 요청이 왔으면 그렇다고 적음), 할 일 목록(마지막 10개), Claude가 바꾼 파일(마지막 10개, 폴더 안이면 상대 경로), `git status --short --branch`(800자, `--no-optional-locks`, 3초). 긴 부분은 앞뒤를 남기고 자르며(`clip`) 전체는 16,000자 아래입니다(`briefMax`, 최악의 입력으로 테스트). 할 일 목록은 2.1.310이 대화를 다시 열 때 하는 재생을 그대로 따릅니다(TaskCreate는 결과 `Task #<id> created successfully`에서 id를 얻고 실패하면 버림, TaskUpdate의 id 별칭 `id`·`task_id`와 deleted, Task 도구 목록이 있으면 마지막 TodoWrite보다 우선).
- 첫 프롬프트를 파일 + @-mention으로 한 이유: 요약을 인자로 넘기면 그 세션 내내 다른 사용자도 인자를 읽을 수 있고(`ps`, /proc), Windows의 batch claude는 줄바꿈 인자를 거부하고 cmd.exe는 8,191자에서 끊으며, Claude Code가 인자 안의 옛 프롬프트에 있는 `@`를 다시 첨부합니다. `--append-system-prompt-file`은 그 실행에만 있고 대화 기록에 남지 않습니다. `--` 뒤 사람의 프롬프트는 `launcher.TakePrompt`가 꺼내 ccam 프롬프트 끝(` Then: <프롬프트>`)에 붙입니다: 2.1.310의 루트 명령(commander)은 두 번째 위치 인자를 버리기 때문입니다. 나머지 옵션은 프롬프트 뒤에 그대로 가고, ccam의 `--mcp-config=<파일>`은 한 인자라 프롬프트를 먹지 않습니다.
- 결정(소유자 기본값): Q1 요약할 것이 없거나(프롬프트·답·압축 요약이 모두 없음) 대화를 읽지 못하면 대화 전체로 몰래 이어 가지 않고 안내와 함께 거절합니다(종료 코드 1, `LaunchThen` 전이라 메모는 남음). Q2 기본은 Claude가 요약을 읽고 어디까지 왔는지 한두 문장으로 말한 뒤 기다림이고, `--` 뒤 프롬프트가 기다림을 대신합니다. Q3 relay의 hop(auto_switch, /ccam:switch)은 `--brief`를 쓰지 않습니다(relay가 넘기지 않음, 코드 변경 없음). Q4 `--dry-run`은 요약을 stdout에 찍고 파일을 쓰지도 오래된 요약을 지우지도 않습니다. 요약 파일은 dry run이 아닌 `--brief` 때마다 7일 지난 것을 지웁니다(`briefKeep`). 계정에 속하지 않으므로 rename·remove·doctor는 건드리지 않습니다.
- 사람의 프롬프트를 한 가지 뜻으로: I1이 고친 `transcript.prompt`(LastLimit·PermissionMode·PromptedAfter가 씀)를 `entry.prompt`·`personText`로 나눠 다이제스트도 같은 판단을 씁니다. 그래서 `prompt`도 이제 `!` 명령과 그 출력(`<bash-…>`), Esc(`[Request interrupted by user…`), origin 없는 작업 알림(`<task-notification>`, 이 기계의 기록에는 모두 origin이 있음), 빈 글, `isVisibleInTranscriptOnly` 행을 사람의 프롬프트로 세지 않고, tool_result 블록이 있는 행은 글 블록이 함께 있어도 도구 결과로 봅니다(이 기계의 2.1.303-2.1.310 기록에는 그런 행이 없음, 한 행에 블록 하나). 모두 턴을 시작하지 않는 행이라 LastLimit·PromptedAfter에도 맞습니다. 사람이 실행한 슬래시 명령(`<command-message>` 행, origin human)은 모델에 닿는 요청이라 프롬프트이고(사양은 빼라고 했지만 `prompt`는 이미 그렇게 셈), 다이제스트에는 입력한 대로(`/review <인자>`) 들어갑니다.
- 사양과 다르게 정한 것: (1) 위 슬래시 명령. (2) fixture의 압축 요약 행에 실제 요약 9개 모두에 있는 `<tools-used-before-summary>…</tools-used-before-summary>` 줄을 넣었고, 요약에는 그대로 둡니다(Claude Code도 모델에 `Tools called before this summary: …`로 보여 줌). (3) 줄 거르기는 사양의 첫 일치 순서(assistant → user → 나머지)입니다: 이 기계에서 가장 큰 28 MB 대화를 읽는 데 약 100-110 ms(모든 종류를 다 검사하면 약 140-150 ms, 부하 3). (4) `TestBatchClaudeTakesABrief`는 batch_test.go가 아니라 새 e2e/brief_test.go에 둡니다(I2가 같은 때 e2e를 고침). (5) 마지막 TodoWrite를 읽을 수 없으면 목록이 빕니다(Claude Code와 같음).
- 테스트: transcript `TestReadDigest`(합성 fixture `testdata/brief-2.1.310.jsonl`, 없는 파일, 16 MiB 넘는 줄은 오류), `TestReadDigestPrompts`(29행), `TestReadDigestReply`, `TestReadDigestFiles`, `TestReadDigestTodos`(13행), `TestReadDigestSkipsOtherRows`, `TestPrompt`에 6행(4행은 바꾸기 전 `prompt`로 실패); launcher `TestTakePrompt`; cli `TestWriteBrief`(사양의 골든), `TestWriteBriefStaysUnderMax`, `TestClip`, `TestBriefPrompt`, `TestGitStatus`(임시 폴더의 실제 git), `TestBriefArgsSavesTheSummary`, `TestBriefArgsFails`, `TestNextContinueBrief`, `TestNextBriefNeedsContinue`, `TestBriefFindsNothingToSummarize`; e2e `TestNextContinueBrief`(실제 바이너리와 fake claude: dry run, 실행, `--mcp-config=` 뒤 프롬프트, 메모 사용), `TestBatchClaudeTakesABrief`(Windows, npm의 claude.cmd), english_test의 오류 경로. 규칙을 하나씩 빼 보는 변이 17개를 모두 테스트가 잡습니다. cli 테스트에서 dry run이 아닌 `ccam next`가 실행까지 가면 syscall.Exec가 테스트 프로세스를 stub claude로 바꿔 `go test`가 통과로 보고하므로(변이로 확인), 없는 `claude_bin`이나 `--dry-run`을 씁니다. 실행 경로 함수는 바꾸지 않아 benchstat는 없고, perf-check는 부하 3에서 통과(p95 8.3-8.8 ms)했습니다.
- Phase 4 프로그램 쪽(batch I5): `ccam hook --help` 끝에 문단 `With auto_switch = true in config.toml (Linux, macOS), stop-failure also ends Claude Code when another account like this one has room (a seat of the same Team or Enterprise organization, or another personal plan), and the ccam waiting beside the session continues the conversation there.`를 더했습니다. relay·한도·switch·`next --continue`를 말하는 다른 `--help`(root, run, next, pick, usage, agents, statusline)는 틀린 말이 없어 그대로입니다.
- doctor `checkAutoSwitch`(`auto_switch = true`일 때만, area `auto_switch`, 고침 없음): General 상자에 정보 `auto_switch is on: at a usage limit, ccam moves an interactive session it started to another account like the one it leaves (a seat of the same organization, or another personal plan) with room. Whether that fits Anthropic's terms is your call: https://ccam.dev/en/features/next#auto-switch`, 좌석이 있으면 요금제마다 정보 한 줄(`Claude Team seats (work, lab): auto_switch moves a session between seats of one organization. Anthropic's help center says "…" and "…" Whether you use it there is your call: <도움말 링크>`, Team·Enterprise 각각 사이트와 같은 인용과 링크), `claude --version`이 2.1.214보다 낮으면 경고(``… which tells hooks its process (CLAUDE_PID); this one is 2.1.200, so no session is moved. Update it with `claude update` ``), 그리고 계정 상자마다 ccam 플러그인이 없으면 `auto_switch is on, but work does not have the ccam plugin, so its sessions are not moved. In Claude Code as work: /plugin install ccam --marketplace jhyunwoo/ccam`, 꺼져 있으면 `… has the ccam plugin turned off, … /plugin enable ccam@ccam` 경고입니다. API 계정은 보지 않습니다. Windows에서는 `auto_switch is ignored on Windows; with relay = true, /ccam:switch and then /exit carry a conversation on.` 한 줄뿐입니다(relay를 켜야 /exit 뒤 이어 가므로 계획의 문장을 고침). 계획의 "p3 has not trusted <folder>" 경고는 doctor에 현재 폴더라는 개념이 없어 넣지 않았습니다(옮기지 못한 대상은 훅 알림이 이름으로 말함).
- 판단: 계정의 신원(지금 `.claude.json`, 없으면 기록된 login, 로그인 직후 요금제가 비면 같은 계정의 기록된 요금제)을 cli `orgs.of`에서 `profile.LoggedInAs`로 옮겨, doctor의 좌석 판단이 자동 선택과 같은 규칙을 씁니다(`orgs.of`는 캐시만 함). 플러그인은 `ext.ScanAccount`의 Plugins(설치 목록 + enabledPlugins, `ccam ext`의 `(off)`와 같은 판단)에서 `ccam@…` 항목을 봅니다. 설치 명령은 README·사이트 install.md와 같은 `/plugin install ccam --marketplace jhyunwoo/ccam`이고, 2.1.310에 그 형식이 있음을 확인했습니다(docs/claude-layout.md). Health 탭은 doctor와 같은 상자를 그리므로 긴 좌석 줄이 31칸 이상의 모든 폭에서 상자 안에 들어가고 글자를 잃지 않음을 테스트로 확인했습니다(링크는 줄바꿈으로 나뉨).
- 평소 알림의 끝(I2가 남긴 결정, orchestrator가 정함): 떠나는 계정을 대신할 다른 계정이 `takeover`(`ccam next --continue`가 따르는 규칙: 같은 pool, config의 `cross_org`면 같은 Claude 계정이 아닌 누구나, 로그인 여부와 무관)에 하나도 없으면 그 명령이 거절하므로, "`ccam next --continue` carries on as another account." 대신 `You have no other personal plans to carry it on as.`, `You have no other accounts in Acme to carry it on as.`(이름 없는 조직은 `accounts in this organization`, 요금제를 모르면 `accounts`)로 끝냅니다. pool 이름은 I1의 자리 없음 알림과 같은 함수(`poolName`)입니다. 이 판단은 `autoSwitch`보다 먼저라 auto_switch를 켜도 꺼도 같은 문장이 나옵니다. 다른 계정이 없으면 auto_switch도 옮길 곳이 없고, 그때 auto_switch의 "15분 안 reset", Remote Control, relay 없음 알림은 옮길 수 있었을 것처럼 들리기 때문입니다(relay 없음 알림의 `ccam next --continue` 안내는 그 경우 거짓). 다른 계정이 하나라도 맞으면 평소 문장 그대로입니다.
- 플러그인 0.3.0: plugin.json·marketplace.json·hooks.json 설명에 auto_switch, SKILL.md에 auto_switch 문단(새 세션의 첫 메시지 `handoff.ContinuePrompt`를 그대로 인용, 그 메시지를 보면 멈춘 곳부터 이어 가고 백그라운드 셸·dev 서버·에이전트는 멈췄다는 것), `ccam next --continue --brief` 한 줄(모델 없이 쓴 요약으로 새 대화, 싸지만 세부가 빠짐), "Do not"에 auto_switch·relay를 직접 켜지 말고 좌석이면 사이트 #auto-switch를 안내하라는 항목을 더했습니다. relay 문장에는 `(or auto_switch = true, on Linux and macOS)`를 넣었습니다(auto_switch가 relay를 켜므로). commands/switch.md는 그대로입니다. `claude plugin validate --strict`는 플러그인과 marketplace 모두 통과(scratch HOME).
- 테스트: doctor `TestAutoSwitchChecks`(꺼짐이면 없음, Linux·macOS의 줄과 순서, 버전 2.1.200·2.1.214·알 수 없음, 꺼진 플러그인·없는 플러그인·API 계정, 기록된 login만 있는 Enterprise 좌석, Windows 한 줄, `Run`이 `claude --version` 출력과 GOOS를 넘김), profile `TestLoggedInAs`, tui `TestHealthReportKeepsTextWhenNarrow`에 좌석 줄과 폭 검사, cli `TestHookHelpSaysWhatAutoSwitchDoes`, `TestLimitHookSaysWhenNoOtherAccountFits`(좌석들 사이의 개인 요금제, 조직에 혼자인 좌석, cross_org, 로그인하지 않은 같은 조직 좌석), `TestAutoSwitchHook`의 다른 조직 행, e2e `TestAutoSwitchOtherOrg`의 행별 문장, `TestPluginSaysHowToCarryOn`(SKILL.md의 auto_switch·`handoff.ContinuePrompt`·`--brief`, hooks.json의 auto_switch). 새 테스트는 모두 먼저 실패했고(e2e OtherOrg 1-3행은 바꾸기 전 동작의 바이너리로), 규칙을 하나씩 깨는 변이 16개를 모두 테스트가 잡습니다. 훅 시간(저장값, 개인 요금제 셋, 자리 없음): 이 변경 전후 10.8 ms와 10.9 ms(hyperfine 60회). 실행 경로는 바꾸지 않아 benchstat는 없습니다.
- 검토에서 확인된 오류 수정(batch F1, 독립 검증자가 재현한 13건): `!` 명령(transcript#1, major). 2.1.310은 입력창의 `!` 명령 뒤에 기본으로 모델에 묻고(설정 `respondToBashCommands`, 기본 true; 끄거나 명령이 중단되거나 백그라운드로 가면 local-command caveat를 먼저 쓰고 묻지 않음), REPL은 한도를 기다리는 중의 그것을 typed prompt처럼 사람이 이어 받은 것으로 칩니다. 그런데 `personText`가 `<bash-input>` 행을 Claude Code 자신의 행으로 빼고 있어, 한도 뒤에 `!` 명령을 보내도 `PromptedAfter`가 false였습니다. 그러면 첫 훅이 옮기는 메모를 쓰고 Claude Code를 끝내는 사이에, 그 `!` 요청의 거절로 생긴 두 번째 훅이 첫 메모 저장으로 그 메모를 덮어 relay가 hop하지 못했습니다(대화는 `ccam next --continue`로만 이어짐). 이제 `<bash-input>` 행은 사람의 프롬프트이고 Claude Code의 last-prompt처럼 `! <명령>`으로 읽힙니다(LastLimit·PermissionMode·PromptedAfter, `--brief` 요약의 요청 목록). 출력 행(`<bash-stdout>`, `<bash-stderr>`)은 여전히 아닙니다. 설정이 꺼져 있어 묻지 않는 경우에도 세면 판단이 더 조심스러워질 뿐입니다.
- 메모를 덮어쓰지 않기(process#1, 그리고 위 문제의 보강): 메모는 세션마다 한 파일이라 훅들이 서로의 메모를 덮어쓸 수 있었습니다. (1) `autoSwitch`는 옮기는 메모를 저장하기 바로 전에 메모를 다시 읽고, 한도 뒤에 쓴 /ccam:switch 메모(Claude Code 2.1.310은 훅이 막은 확장을 isMeta 행과 경고로만 남겨 `PromptedAfter`가 보지 못함)나 진행 중인 이동이면 그대로 두고 평소 알림을 냅니다. 한도 전의 switch 메모(취소된 옛 hop)는 막지 않습니다. (2) `Terminate`가 실패한 뒤 평범한 메모를 다시 쓰는 것은 디스크의 메모가 아직 이 훅의 것(limit, 같은 chosen)이거나 없을 때만입니다. (3) stop-failure 훅의 이른 메모 저장(한도 행 전후 두 번)은 진행 중인 이동의 메모를 덮지 않습니다(읽고 비교하고 쓰기, 그 사이의 짧은 틈은 받아들임). 진행 중인 이동(`moving`)은 orchestrator 결정의 "Stopped이고 Relay가 있는 메모"를 좁힌 것입니다: Stopped이고, Relay가 이 훅의 `CCAM_RELAY`이고, Child가 이 `CLAUDE_PID`(끝난 뒤에도) 또는 relay가 그것에 대해 아는 자식인 메모. 취소된 hop은 메모를 남기므로(쓰인 메모만 hop이 시작될 때 지워짐), 결정의 문구대로면 그 대화가 같은 계정으로 다시 한도에 닿을 때 새 메모가 쓰이지 않고 auto_switch도 다시는 옮기지 않기 때문입니다(다른 relay의 메모, 같은 relay의 예전 Claude Code의 메모 둘 다 테스트로 고정).
- 이유와 알림 문구(decision#1과 text#1, decision#3): 다른 세션이 2분 안에 고른 계정을 `spread`가 건너뛰면 `Policy.Why`의 비교(`, the least`, `resets first`, `every account is at N% or more`)가 거짓이 되므로, 정책의 첫 선택과 다르게 골랐을 때의 이유는 새 `usage.Policy.Use`(비교 없이 그 계정의 상태: headroom과 auto_max_usage 초과는 `40% of its 5 hours used`, expiring은 `its 5-hour window resets in 1h 30m (40% of its 5 hours used)`, balance는 Why 그대로)에 `; side was taken by another session a moment ago`를 붙입니다(저장값이면 그 뒤에 `; saved 2m ago`). relay 알림 예: `Moving this conversation to work (40% of its 5 hours used; side was taken by another session a moment ago).` `ccam pick --json`의 reason에 있는 같은 문제는 이번 round 전부터라 그대로 둡니다. 사용량 크레딧이 켜져 있어서만 빠진 계정에 자리가 있으면(D4는 고르지 않게만 함) "None of your other … has room now"는 거짓이므로, 이제 `<hit>. work has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch work moves it.`(여럿이면 `work and side have room but their usage credits are on, …; /ccam:switch work moves it.`, 이름은 trust 문장처럼 `a, b and c`)라고 알립니다. 순서는 trust 안 한 계정, 크레딧, 자리 없음입니다.
- 물려받은 `CLAUDE_CODE_BRIDGE_SESSION_ID`(decision#4): Claude Code(2.1.310)는 자기 bridge가 연결될 때 그 변수를 쓰고 끝날 때 지울 뿐 물려받은 값은 그대로 두므로, Remote Control에 연결된 Claude Code의 셸(그 Bash 도구가 띄운 tmux 등)에서 ccam을 띄우면 모든 훅이 세션을 연결된 것으로 보고 auto_switch가 아무것도 옮기지 않으면서 거짓 알림을 냈습니다. `launcher.buildEnv`가 `CCAM_RELAY`처럼 그 변수를 버립니다(dry run은 `env -u CLAUDE_CODE_BRIDGE_SESSION_ID`를 보여 줌). auto_switch가 relay를 켜는 조건은 순수 함수 `useRelay(cfg, goos)`로 꺼내 표 테스트로 고정했습니다(tests#4: Windows 제외(D6)를 지워도 어느 플랫폼의 테스트도 실패하지 않았음). 실행 경로 측정: 바뀐 것은 `buildEnv`의 접두사 검사 하나와 `useRelay` 호출(dry run이 끝난 뒤라 BenchmarkLaunchPath 밖)뿐입니다. scripts/bench-compare.sh HEAD는 다른 세션의 테스트 부하(load 2-5) 아래에서 LaunchPath +44.49%(p=0.000, 새 쪽 ±19%)와 이 batch가 건드리지 않은 FetchCache/limit +20.30%로 실패했고, 미리 빌드한 테스트 바이너리를 ABBA 순서로 12회씩 번갈아 돌린 두 비교는 모두 차이가 없습니다: 이 batch 전의 트리 대 작업 트리 LaunchPath 136.0µ → 131.1µ(p=0.319), HEAD 대 작업 트리 228.2µ → 228.5µ(p=0.478, load 10 이상), 나머지 벤치마크도 모두 ~.
- 실패할 수 없던 테스트(tests#1-3, transcript#2): cli 패키지의 `TestMain`이 `launcher.BeforeExec`에서 원인을 말하며 panic합니다. dry run이 아닌 실행이 exec까지 가면 stub claude가 테스트 프로세스를 대신해 0으로 끝나고, `go test`는 ok를 내며 뒤의 테스트를 모두 건너뛰었기 때문입니다(`--max-usage` 검사를 지우는 변이로 확인: 가드 없이는 ok와 다음 테스트가 돌지 않음, 가드가 있으면 FAIL). 지금 이 가드에 걸리는 테스트는 없습니다. `TestRemoteControl`에는 tool 호출의 입력에 이스케이프 없이 `bridge-session`이 든 행(형식 검사를 지우면 실패), `TestAutoSwitchHook`에는 고른 계정의 메모를 저장할 수 없을 때 아무것도 끝내지 않는 단계를 더했고, `TestPromptedAfter`의 "한도가 끝에 없음"은 끼워 넣은 프롬프트 덕에 통과하던 것을 프롬프트 없는 두 경우(1 MiB 꼬리 밖의 한도, 다른 한도)로 바꿨습니다.
- 문서(text#3, text#5)와 테스트: claude-layout.md의 local command 행은 "모델에 닿지 않음"이 아니라 요청을 시작하지 않고 뒤의 요청이 caveat 뒤에 맥락으로 싣는다고 고쳤고(transcript.go 주석도), `!` 명령의 행과 `CLAUDE_CODE_BRIDGE_SESSION_ID` 상속을 적었습니다. SKILL.md의 relay 문장에 "(on Windows, once they type `/exit`)"를 넣었습니다(Windows에서는 훅이 Claude Code를 끝낼 수 없음; 플러그인은 이미 0.3.0). 테스트: transcript `TestPrompt`·`TestPromptedAfter`(`!` 명령과 그 출력, 프롬프트 없는 두 경우)·`TestRemoteControl`·`TestReadDigestPrompts`(`! ls`), usage `TestPolicyUse`, launcher `TestUseRelay`·`TestEnvReplacesConfigDir`, cli `TestNoRoomNote`(크레딧 두 행), `TestAutoTarget`(크레딧 세 행, 이유), `TestAutoSwitchHook`(switch 뒤 Terminate 실패, 메모가 사라짐, 고르는 동안의 switch 둘, 진행 중인 이동 둘, 끝난 이동 둘, 저장 실패, 한도 전 switch), e2e `TestPluginSaysHowToCarryOn`(Windows 문장)·`TestAutoSwitchTwoSessions`(두 relay 알림의 이유). 고친 규칙을 하나씩 되돌리는 변이 21개를 모두 테스트가 잡습니다.
- 리뷰 확인 수정 F2(--brief 첫 프롬프트): 요약 파일을 `@"<경로>"`로 언급하는 것은 경로에 `"`와 `#`가 없을 때만입니다. 2.1.310은 따옴표 언급을 `(^|[\s。、？！])@"([^"]+)"`(aBr)로 읽어 `"`에서 언급이 끝나고, 모든 언급을 `^([^#]+)(?:#L(\d+)(?:-(\d+))?)?(?:#[^#]*)?$`(dBr)로 나눠 `#` 하나 뒤를 줄 범위나 앵커로 봅니다. 그래서 `#`가 든 Windows 계정 이름(`C:\Users\C#dev`)이나 HOME·XDG_STATE_HOME, Unix의 `"`가 든 경로에서는 요약 대신 없는 파일(아무것도 첨부 안 됨)이나 앞부분 폴더의 목록이 첨부됐습니다. 이제 그런 경로는 `Read the file <경로>, the summary ccam wrote …`로 이름만 대고 Claude가 Read 도구로 읽습니다(도구 호출 한 번). 공백이 든 경로는 그대로 `@"…"`입니다. 테스트 `TestBriefPrompt`(일반·공백·`"`·`#`·Windows `C#dev` 경로), 바이너리의 두 정규식(오프셋 250232729, 250233598)으로 확인.
- 리뷰 확인 수정 F2(--brief 할 일 목록): 10개가 넘는 목록은 마지막 10개가 아니라 지금 어디까지 왔는지가 남도록 고릅니다. 끝난 항목을 오래된 것부터 먼저 빼고, 그다음 대기 항목을 목록 끝(가장 먼 앞일)부터, 진행 중 항목은 마지막에 빼며, 남은 것은 목록 순서 그대로입니다. Claude는 계획 순서(끝남, 진행 중, 대기)로 목록을 쓰므로 예전에는 긴 계획의 앞부분에서 진행 중 항목과 끝난 항목이 모두 빠지고 대기 항목만 남았습니다. 뺀 수는 정확히 적습니다: `(N finished items are left out.)`, `(N unfinished items are left out.)`, `(N items are left out: F finished, U unfinished.)`. 판단: 배치 파일의 "그다음 가장 오래된 열린 항목"을 그대로 하면 리뷰의 예(끝남 2, 진행 중 1, 대기 12)에서 진행 중 항목이 여전히 빠지고, 대기 항목만 오래된 것부터 빼면 진행 중 항목 바로 뒤 단계들이 빠져 다음 단계를 잘못 알려 주므로, 대기 항목은 끝에서부터 뺍니다. 테스트 `TestWriteBriefTodos`(9행), `TestWriteBriefStaysUnderMax`의 문구.
- 리뷰 확인 수정 F2(Agents 탭 열 폭): Folder 열은 목록에서 가장 긴 폴더 폭까지만 받아 넓은 화면에서도 Started가 폴더 바로 뒤에 옵니다(예전에는 남은 폭을 모두 받아 200칸에서 Started가 140칸쯤 떨어졌음). Name은 남은 폭의 절반까지이되 Folder 최소 폭 10을 남기도록 줄여, Started가 보여도 Name·Folder가 최소 폭(4, 10) 아래로 내려가지 않습니다(예전에는 긴 목록 83칸에서 둘 다 7). 테스트 `TestAgentColumns`(82·83·200칸 행, 그리고 200칸까지 모든 폭에서 Name ≥ 4, Folder는 최소 폭과 가장 긴 폴더 사이), `TestAgentsTabListsAndAttaches`의 80칸 행.
- 리뷰 확인 수정 F2(Agents 탭 목록 읽기 번호): 목록을 읽을 때마다 번호(`agentsGen`)를 매기고 가장 최근 읽기의 답만 받습니다. 계정 하나가 늦게 답하면(각 15초 + 2초) `r`이나 멈춤 뒤의 새 읽기보다 이전 읽기의 답이 나중에 와서, 멈춘 세션이 다시 working으로 보이거나 아직 읽는 중인데 스피너가 멈췄습니다. 번호는 읽기를 시작할 때 지역 변수로 잡아 명령에 넘깁니다(명령 안에서 필드를 읽으면 경쟁 상태이자 같은 버그). 테스트 `TestAgentsTabDropsAnOlderAnswer`(Update 수준: 두 답을 거꾸로, 새 읽기 중에 온 이전 답). 변이 11개를 모두 테스트가 잡고, 실행 경로는 그대로라 benchstat는 없습니다.
- 후속 수정 F3(`ccam pick --json`의 reason): F1이 auto_switch에서 고친 것과 같은 문제를 pick에서도 고칩니다(위 F1 항목이 "그대로 둔다"고 한 것). 2분 안에 고른 계정을 `spread`가 건너뛰어 정책의 첫 선택(모든 계정에 `Choose`)과 다른 계정을 고르면, reason은 `Policy.Use`에 `; <첫 선택> was picked a moment ago`를 붙입니다(예: `30% of its 5 hours used; work was picked a moment ago`). 예전에는 `Why`의 비교 문구가 나와서, 10%인 work를 건너뛰고 30%인 personal을 고르고도 `30% of its 5 hours used, the least`, `--max-usage 20`이면 `every account is at 20% or more; it has the lowest use, …`라고 했습니다. 첫 선택을 고른 때(최근에 고른 계정이 없거나, 모두 최근에 골라서 전체에서 다시 고를 때)는 그대로 `Why`입니다. 건너뛴 계정은 2분 안에 고른 표시가 있는 계정뿐이므로(첫 선택이 최근 표시가 없는 계정 안에 있으면 `spread`도 그것을 고름) 이 문장은 참입니다. 판단: `Why`·`Use`·`Choose`는 RunE에서 `clock()` 한 번으로 계산합니다(예전의 `Why`처럼; `pickOnce` 시그니처는 그대로). headroom·expiring의 순서는 시각과 무관하고, balance만 몇 ms 차이로 순서가 바뀔 수 있으나 사실상 같은 동점에서만입니다. 테스트 `TestPickJSONReasonAfterARecentPick`(work를 고른 뒤 dry run `pick --json` 두 번: 그냥, `--max-usage 20`; 셋 다 고른 뒤에는 `10% of its 5 hours used, the least`), 조건을 늘 참으로 바꾸는 변이는 이 테스트와 `TestPickJSONDryRunAndNoRoom`이 잡습니다.
- 후속 수정 F3(Agents 탭 Name 폭): Folder를 정한 뒤 Name이 Folder가 쓰지 않는 자리를 받습니다(`agentColumns`의 `c.name = min(name, rest-4-c.folder)`). 예전에는 Name이 늘 남은 폭의 절반까지여서, 폴더가 짧고 세션 이름이 길면 이름이 잘린 채 줄이 일찍 끝났습니다(이름 53칸, 폴더 10칸, 100칸 화면: Name 25에 15칸이 빔, 이제 40). Name은 줄어들지 않으므로 F2의 최소 폭(Name 4, Folder 10)과 Folder 상한(가장 긴 폴더)은 그대로이고, 이름과 폴더가 둘 다 길면 예전처럼 절반씩입니다. 테스트 `TestAgentColumns`: 긴 이름·짧은 폴더 목록의 120·100·63칸 행, 그리고 200칸까지 모든 폭에서 "Name이나 Folder가 잘리면 머리 줄이 화면 폭을 다 씀"(세 목록; 예전 코드는 긴 이름 목록에서 87개 폭이 실패).
- 합친 트리 확인 F3(F1·F2 수정 뒤): `go test ./...` 24개 패키지 ok(테스트 없는 패키지 2개; cli 11.4초, e2e 63.3초), `go test -race`(cli, tui, transcript, launcher, usage) ok, `golangci-lint run`과 `GOOS=windows`, `GOOS=darwin` 모두 0 issues, 이번 round에 바뀐 Go 파일 54개 `gofmt -l` 깨끗함. 실행 경로와 import는 그대로라 benchstat는 없습니다.
- 리뷰 확인 수정 F4(--brief 첫 프롬프트, F2 보완): 요약 경로에 `"`나 `#`가 있으면 이름만 대기 전에, 새 세션이 시작하는 작업 폴더(링크를 푼 실제 경로)에서 본 상대 경로로 `@"<상대 경로>"`를 언급합니다(그 상대 경로에 `"`·`#`가 없을 때). `#`가 Windows 사용자 이름(`C:\Users\C#dev`)이나 HOME처럼 작업 폴더와 요약이 함께 든 폴더에 있으면 상대 경로(`..\..\.local\state\ccam\brief\<id>.md`)에는 없으므로 요약이 다른 경로처럼 첨부됩니다. 이름만 대는 `Read the file <경로>, …`는 상대 경로에도 `"`·`#`가 있거나 상대 경로가 없을 때(다른 드라이브, 작업 폴더를 모를 때)만 남습니다. 이유(두 번째 리뷰): 이름만 대면 Claude가 Read 도구로 읽는데, 2.1.310의 Read는 작업 폴더 밖 파일을 읽기 전에 묻고(`qT`가 `ask`, 이유 `workingDir`) Manual 모드는 매번, auto 모드는 계정마다 한 번("Allow this read outside the working directories?", "Yes, and keep allowing …"이면 그 계정 `.claude.json`의 `hasSeenAutoModeOutsideReadPrompt`) 묻습니다. 아무것도 모드를 정하지 않은 `-p` 실행은 2.1.302부터 Manual 모드라 읽기가 거부되어 Claude가 요약 없이 진행합니다. `@` 언급은 묻지 않고 첨부합니다(`rKn`은 사람의 언급에 거부 규칙만 봄). 그래서 이름만 대는 형식은 첨부와 같지 않고, F2 항목의 "Read 도구로 읽습니다(도구 호출 한 번)"는 이 질문과 `-p` 거부를 빠뜨린 것입니다. claude-layout.md의 Mentions 항목과 briefKeep 주석("첫 프롬프트를 보낼 때 Claude Code가 파일을 읽는다", 이름 형식에서는 틀림)을 고쳤습니다.
- Claude Code 사실(2.1.310 바이너리, F4): 상대 언급은 `ut`/`P`가 앞뒤 공백을 지운 뒤 `path.resolve(<작업 폴더>, <경로>)`로 풀고(`..`는 글자 그대로), 작업 폴더는 시작 폴더(`fe()`)를 `setup`이 `mp`로 `realpathSync`한 것입니다. 그래서 ccam도 `filepath.EvalSymlinks`한 폴더(writeBrief가 이미 쓰던 `dir`)에서 `filepath.Rel`로 잽니다. 링크를 거쳐 들어온 폴더에서 링크를 풀지 않고 재면 경로가 링크 쪽으로 돌아 `#`가 다시 들어가거나 다른 곳을 가리킵니다. 판단: (1) 요약 파일 쪽 링크는 풀지 않습니다(배치가 정한 것은 작업 폴더의 링크이고, 파일 경로의 링크는 OS가 따라가므로 결과는 같음). (2) Go 1.23부터 Windows의 `EvalSymlinks`는 junction(mount point)을 풀지 않으므로 작업 폴더 경로에 junction이 있으면 Claude Code와 기준이 다를 수 있습니다. 대화 폴더를 찾는 `transcript.ProjectDir`도 같은 가정이라 그때는 `--continue` 자체가 대화를 못 찾으므로 따로 막지 않았습니다(Windows 실기기 미확인). (3) Claude Code가 `~/`를 홈 폴더로 푸는 것도 확인했지만, 배치가 정한 순서(절대 경로, 작업 폴더 기준 경로, 이름)를 따랐습니다.
- 테스트 F4(--brief): `TestBriefPrompt`(공유 폴더의 `#`·`"` → `../../.local/…`·`../state/…`, 작업 폴더가 그 `#` 폴더 자체 → `.local/…`, `#`가 공유하지 않는 폴더에 있거나 작업 폴더가 없으면 이름; Windows에서만: `..\..\.local\…`, 다른 폴더·다른 드라이브 → 이름), 새 `TestBriefArgsMentionsFromTheFolder`(링크로 들어온 작업 폴더: 링크를 푼 폴더 기준 `../../.local/state/ccam/brief/s1.md`이고 그 경로가 저장된 요약을 가리킴, 링크를 만들 수 없는 Windows는 skip). 고치기 전 새 행은 이름 형식으로 실패했고, 변이 5개(상대 단계 없음, 상대 경로 검사 없음, Rel 오류 무시, 링크를 풀지 않은 폴더, Rel 인자 뒤바꿈)를 모두 잡습니다. 이 tree로 만든 ccam과 fake claude로 확인(scratch/F4-fixes/probe.sh): `c#dev`·`q"uote` 공유 폴더와 링크를 거친 폴더에서 `Read @"../home/state/brief/s1.md"`, 바이너리의 aBr·EAn·dBr·P를 node로 옮긴 코드가 그 언급을 저장된 요약으로 풉니다. 공유하지 않는 `#`는 이름 형식, 공백이 든 경로는 그대로 절대 경로입니다.
- 리뷰 확인 수정 F4(두 칸 문자 폴더): Agents 탭의 Folder 열과 Folders 탭의 폴더 열은 긴 경로를 왼쪽에서 잘라 끝을 남기는데(`ansi.TruncateLeft`), 자르는 자리에 두 칸 문자(한글, 한자 등)가 걸치면 TruncateLeft가 그 글자를 남겨 결과가 열보다 한 칸 넓었습니다. 그래서 Started가 없으면 줄이 화면보다 한 칸 넓어 render의 안전장치가 경로 끝을 `…`로 잘랐고(앞뒤 모두 `…`, 남기려던 마지막 폴더 이름이 잘림), Started가 있으면 그 칸이 머리보다 한 칸 오른쪽에 왔으며, Folders 탭(이번 round 전부터)은 Account가 머리보다 한 칸 밀렸습니다. 이제 두 탭이 같은 `cutLeft`(tabs.go)를 쓰고, 결과가 열보다 넓으면 한 칸 더 잘라 걸친 글자도 뺍니다(빈 칸은 padRight가 채움). 테스트: `TestAgentColumns`의 모든 폭 반복에 이름과 폴더가 한자인 목록과 "모든 행이 머리 줄 아래에 맞음"(Started가 있으면 그 칸이 머리의 Started 자리에서 시작) 검사를 더함(고치기 전 51·53칸에서 줄이 넘치고 73-92칸 여러 폭에서 Started가 밀려 실패), `TestFolderColumnsLineUp`에 한자 폴더와 60·61칸(고치기 전 61칸에서 Account가 한 칸 밀려 실패), 새 `TestCutLeft`(자르는 자리가 글자 안일 때의 정확한 결과). 변이 5개(두 번째 자르기 없음, 두 칸 더 자르기, 늘 한 번 더 자르기, 두 탭 각각 예전 코드)를 모두 잡습니다.
- 확인 F4: `go test ./...` 24개 패키지 ok(테스트 없는 패키지 2개; cli 10.9초, e2e 65.2초), `go test -race` cli·tui ok, `golangci-lint run`과 `GOOS=windows`, `GOOS=darwin` 모두 0 issues, 바뀐 Go 파일 6개 `gofmt -l` 깨끗함. 실행 경로와 import는 그대로라 benchstat는 없습니다. Windows에서만 도는 `TestBriefPrompt` 행은 컴파일과 lint만 했습니다(scripts/windows-test.sh는 최종 확인 때).
- 영어 문서(batch D1, 계획 Phase 4의 문서 쪽, D7 (b) 반영): 영어 페이지 14개(features/next·launch·doctor·dashboard·usage·pick, docs/faq·commands·usage-limits·install·quick-start, guides/usage-limit-workflow·multiple-claude-code-accounts, compare/account-switchers, 모두 `updated: 2026-10-25`), `site/messages/en.json`의 `commands.ccam`, `site/data/commands.json`(next의 Use 줄 `[--continue [--brief]]`, gen-commands로 다시 만듦), README.md·README.ko.md, docs/manual-qa.md의 세 절, docs/site-decisions.md 한 줄, docs/antislop-review.md의 Audit 006. 플러그인(I5)과 CLAUDE.md(이미 고쳐짐)는 건드리지 않았습니다. 29개 언어 번역은 다음 batch가 9fc6af4 기준 diff로 합니다.
- features/next.md: `### --brief` 절(요약의 내용과 순서, 할 일 목록 10개를 고르는 규칙(F2), `~/.local/state/ccam/brief/<세션>.md`와 7일, 첫 프롬프트 원문과 `@` 언급, `"`·`#`가 든 경로는 작업 폴더에서 본 경로로 언급하고 그것도 안 되면 파일 이름만 대어 Read 도구가 묻게 됨(F4), `--dry-run`, 오류, relay·auto_switch는 쓰지 않음), `` ### `auto_switch` `` 절(설정 키, 기본 끔·실험적·Linux와 macOS, 옮기는 조건 여덟과 남길 때의 알림 문구, 크레딧이 켜진 계정을 말하는 F1 문구, 고정 첫 메시지 원문, 사슬·자리 없음·취소, 비용, 하지 않는 일, Anthropic 약관 문단, doctor), "Inside Claude Code"의 `You have no other … to carry it on as.`(I5), Options 표의 `--brief`, Usage 예, 첫 문단과 "Run again at the limit"의 문장. 제목 `` ### `auto_switch` ``는 코드라 번역도 그대로이고 앵커는 `#auto-switch`, `### --brief`의 앵커는 `#brief`입니다.
- 화면 예는 모두 실제 출력입니다: auto_switch hop 세 줄은 빌드한 ccam과 testdata/fakeclaude(합성 개인 요금제 계정 둘, scratch CCAM_HOME)를 tmux 터미널에서 돌려 받았고(두 번째 claude가 `--resume <파일> --fork-session <ContinuePrompt>`를 받는 것도 확인), `--brief`의 두 줄은 합성 fixture(`brief-2.1.310.jsonl`)로 실제 실행한 형식, Agents 탭 화면·확인 문구는 대시보드를 tmux 80×24에서 캡처, doctor 줄은 scratch에서 `ccam doctor`로, 알림 문구는 Go 소스(autoswitch.go, hook.go, relay.go, notify.go)에서 옮겼습니다.
- 좌석 안내(Option A, 12쪽과 README 둘): 자동 선택 목록에 "켜 두었을 때의 [`auto_switch`]"를 넣고 "Whether you use it there is your call:"을 더했습니다(두 군데만 바꿔 번역할 것이 적음). auto_switch도 한 조직의 좌석 사이로 옮기므로(D7 (b)) 계획 9.6의 "so ccam does not move conversations between seats", "works only between your personal plans"는 쓰지 않았고, D7 (b) 정직성 grep 두 개는 아무것도 찾지 않습니다.
- "Nothing runs beside Claude Code"류 문장(README 둘의 "Why ccam"과 성능 절, 비교 페이지의 표 두 칸·제목·본문·"Where other tools do more"·"Which one fits?", FAQ의 속도 답, launch.md, 가이드의 "Does ccam switch accounts automatically?")에 "by default"와 relay·auto_switch 예외를 붙였습니다(relay가 생긴 뒤로 이미 어긋나 있었음). 비교 페이지 제목이 `### By default, nothing runs between you and Claude Code`가 되어 앵커가 바뀌지만 옛 앵커를 가리키는 링크는 없습니다(grep). README·FAQ의 "does not work around usage limits", "only makes switching easier"는 "한도를 늘리거나 합치거나 숨기지 않음, 요청할 때나 auto_switch로 다른 계정에서 이어 감, 허용 여부는 사용자의 판단"으로 바꾸고 Consumer·Commercial Terms와 Usage Policy 링크를 붙였습니다. FAQ에 새 질문 "Can ccam switch accounts by itself when a session hits its limit?"을 더했고, 토큰을 읽는 경우에 대시보드·pick·--fallback·auto_switch를 넣었습니다(이전 문장은 pick·--fallback·대시보드를 빠뜨림).
- 대시보드 페이지: 탭 줄(`Accounts   Agents   Groups   Folders   Extensions   Health`), Tabs 표의 Agents 행, `r`, 새 `## The Agents tab` 절(80열 화면, 읽는 때와 계정마다 15초, 실패 줄과 빈 목록 문장, 좁은 화면, Enter는 대시보드를 끝내고 `ccam attach`처럼 붙음, x의 확인과 결과 문구). `commands.ccam`은 코드의 탭 순서대로 "accounts, agents, groups, folders, extensions and health"입니다(사양 3.13의 순서와 다름). 페이지 description과 features/agents.md는 사양대로 두었습니다.
- doctor 페이지: 14번 `auto_switch`(`checkAutoSwitch`): General 상자의 정보·좌석 줄·2.1.214 경고, 계정 상자의 플러그인 없음·꺼짐 경고와 명령, API 계정 제외, Windows 한 줄, 고침 없음. General 상자 목록에 `auto_switch`. 사양 3.4의 "untrusted folder" 경고는 doctor에 없어(I5) 쓰지 않았습니다. 그 밖: commands.md의 예·문단·설정 목록·state 폴더(`picks/<이름>`, `brief/<세션>.md`), pick.md 4단계(auto_switch의 표시도 최근 고름으로 셈, `--json`의 reason이 건너뛴 계정을 말함: F3), usage.md의 한도 기록 문단, usage-limits.md·install.md·가이드의 auto_switch 문장, README의 next 행과 대시보드 예.
- 약관 인용 확인: 2026-11-12 시행 Usage Policy의 "Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products"는 2026-10-25에 https://www.anthropic.com/legal/aup 의 페이지 데이터에서 확인했습니다(이 기계에서는 화면이 한국어로 나오지만 같은 페이지에 effectiveDate 2026-11-12인 문서의 영어 본문이 있고, "Do Not Abuse Our Platform" 아래). Consumer·Commercial Terms와 AUP 주소는 200으로 열립니다. 좌석 문장은 사이트에 있던 인용(2026-10-24 확인) 그대로입니다.
- 15행의 범위 밖 "사용량 한도 우회 자동화"를 좁힙니다(15행 본문은 그대로): 한도를 늘리거나 합치거나 숨기는 일(토큰 복사·프록시·한도 전 전환·백그라운드 사용량 감시), 사람 사이 계정 공유, 조직을 넘는 자동 이동. 한 조직의 좌석 사이와 개인 요금제 사이의 자동 이동(자동 선택, 기본 끈 auto_switch)은 소유자 결정(D7 (b), D12 (c))으로 범위 안이고, 문서가 Anthropic 좌석 규칙을 인용합니다. `--fallback`이 이미 -p 실행을 한도에서 다른 계정으로 옮기고 있어 15행은 그 전부터 어긋나 있었습니다. 576행의 "relay된 세션은 처음 인자(`--model` 등)를 넘기지 않음"은 2026-10-22 Phase 2(`launcher.CarryArgs`, `WithState`)로 바뀌었고, 577행의 보류 둘(`--brief`, 에이전트 탭)은 이번에 했습니다(본문은 그대로).
- 바꾸지 않은 것: README 첫머리와 사이트 facts 문장(D12 (c)로 그대로 참), `commands.hook`·`commands.next` 메시지(거짓 아님), commands/switch.md, features/agents.md, site/data/changelog.json과 "Checked with ccam" 버전(릴리스 흐름이 함), blog/introducing-ccam.md(2026-10-19 발표 글의 "it is not running while you work"는 그때의 기본 동작 설명이라 사양대로 둠; 수용 grep에서 남는 한 줄).
- 출시 관문은 열려 있습니다(docs/manual-qa.md "한도에서 자동 전환"): Q1·Q3·Q4 실제 확인, 검증자의 계정 사이 hop QA, 실제 파일 sha256, 2026-11-12 Usage Policy 재확인, 소유자의 출시 결정. 사이트는 main에 push할 때마다 배포되고 모든 페이지가 "Checked with ccam 0.11.0"을 보이므로(Audit 006의 39번), 이 문서들은 그 기능이 든 릴리스와 함께 올립니다. 관문이 닫히면 "experimental"을 뺄지 다시 봅니다. manual-qa.md에는 `--brief`(실제 계정의 `@` 첨부, `#` 경로 둘, `--restricted`)와 Agents 탭(붙기·떼기, 실제 `claude stop`, agent view가 꺼진 계정) 절도 더했습니다.
- 확인: 사양 8.2의 grep(수용 grep은 블로그 한 줄만 남고, D7 (b) 정직성 grep 둘과 새 대시 grep은 아무것도 찾지 않음), 바뀐 페이지의 모든 프로그램 문구를 소스나 바이너리와 대조, `go test -run 'Hangul|TestPluginSaysHowToCarryOn' ./internal/e2e` 통과, `pnpm build` 통과(생성 파일 중 commands.json만 바뀜), `pnpm check`는 static·budget·hreflang·links·html 통과, i18n만 번역 전이라 1189건(바뀐 14쪽 × 29개 언어의 코드·링크·제목·용어 차이 41종, 다른 쪽은 0건).
- 최종 확인(batch V-final, 2026-10-25, 이 round의 모든 batch가 끝난 트리): `go test -count=1 ./...` 두 번(24개 패키지 ok, 테스트 없는 패키지 2개; e2e 99초·67초)과 고친 뒤 한 번 더, `go test -race -count=1 -p 2 ./...`(e2e 127초, 경쟁 보고 없음), `golangci-lint run`과 `go vet ./...`를 linux·windows·darwin으로(모두 0 issues, testdata/fakeclaude도 vet), 이번 round에 바뀌거나 생긴 Go 파일 55개 `gofmt -l` 깨끗함, `go mod tidy -diff`(GOPROXY=off) 차이 없음, `claude plugin validate --strict`(플러그인, marketplace.json) 통과(scratch HOME), 사이트 `node scripts/i18n-check.ts --strict`, `pnpm build`, `pnpm check`(static·budget·hreflang·links·html·i18n) 통과입니다. 빌드가 바꾼 추적 파일은 없고 `site/data/commands.json`은 이미 지금 코드의 것입니다(HEAD와는 `next`의 Use 줄 `[--continue [--brief]]`만 다름). 사양 8.2의 grep은 수용 grep에 블로그 한 줄(사양대로 둔 것)만 남고, D7 (b) 정직성 grep 둘과 새 대시 grep은 아무것도 찾지 않습니다. 추적하지 않는 파일 15개는 모두 I1-I4의 새 파일이고 `git worktree list`는 main 트리뿐입니다.
- Windows 호스트(scripts/windows-test.sh)에서 이번 round에 더한 테스트 둘이 실패해 테스트만 고쳤습니다(제품 동작은 맞음). (1) `TestNextHopFollowsItsNote`의 새 검사(I1)는 dry run에 보이는 이어 가기 프롬프트를 sh 따옴표(`launcher.ShellQuote`)로 기대했는데, Windows의 dry run은 PowerShell `Start-Process -ArgumentList` 안에 Windows 명령줄(`syscall.EscapeArg`의 큰따옴표)을 보이므로 Windows에서는 그 형식을 기대합니다(CI의 windows-latest에서도 실패했을 것). (2) `TestTerminateEndsNothingOnWindows`(I1)는 테스트 바이너리를 `os.Args[0]`으로 다시 띄워, argv[0]이 파일 이름뿐인 실행(WSL interop으로 띄우는 이 스크립트)에서 PATH에서 찾지 못해 실패했습니다. 옆의 `TestRelayChildOnWindows`처럼 `os.Executable()`을 씁니다. 고친 뒤 두 패키지가 Windows에서 통과하고 두 테스트는 `-test.v`로 실제로 PASS입니다. 나머지 22개 패키지는 처음부터 통과했습니다. Windows에서만 도는 `TestBriefPrompt` 행, `TestBatchClaudeTakesABrief`, `TestNextContinueBrief`도 이번에 처음 Windows에서 돌아 통과했고, e2e의 auto_switch 테스트는 D6대로 Windows에서 건너뜁니다.
- 실행 경로 측정(V-final): 확인하는 동안 다른 저장소 세션의 Playwright·vite·tsc가 load 4-9를 만들어 scripts/perf-check.sh의 p95는 9-73 ms로 흔들렸고(여섯 번 모두 실패) 10 ms를 넘었습니다. 같은 때 HEAD로 같은 스크립트를 돌려도 넘었습니다(HEAD, 트리, 트리, HEAD 순서로 `--dry-run work`·`work`·단축 명령 p95: HEAD 15.6·10.7·11.7 ms, 트리 55.8·25.1·25.4 ms와 14.1·19.3·23.7 ms(트리 차례에 load가 6.9-8.5로 오름), HEAD 10.5·10.4·9.3 ms). 더 잘게 번갈아 잰 비교(HEAD와 트리 바이너리를 hyperfine 50회 블록으로 old, new, new, old × 6, 각 600회)는 중앙값이 같습니다(`--dry-run work` 4.25/4.22 ms, `work` 5.16/5.24 ms; 두 번째 실행 5.29/5.78, 6.32/6.19, 단축 명령 6.22/6.11 ms). p95는 실행마다 어느 쪽이 높은지 바뀝니다. `GODEBUG=inittrace=1`로 본 시작 때의 init은 같은 117개 패키지에 할당이 조금 적고(windowNames 맵이 빠짐), 실행 경로의 변경은 config의 키 하나, `useRelay` 조건, `buildEnv`의 접두사 하나뿐입니다. scripts/bench-compare.sh HEAD는 통과(20% 넘게 느려진 것 없음; LaunchPath +16.14%, p=0.050)했고, 미리 빌드한 테스트 바이너리를 ABBA로 12회씩 번갈아 돌린 비교는 모두 ~입니다(LaunchPath 168.1µ → 173.0µ, p=0.977). 조용한 기계에서 perf-check를 다시 통과시키는 일은 출시 전에 남습니다.
- 앞 항목 바로잡기(번역): 29개 언어 번역은 끝났습니다. 바뀐 영어 14쪽과 `commands.ccam`이 모든 언어에 있고, 모든 번역의 sourceHash가 지금 영어와 같아 `i18n-check --strict`가 통과합니다. 그래서 영어 문서 항목의 "29개 언어 번역은 다음 batch가 9fc6af4 기준 diff로 합니다"와 확인 항목의 "i18n만 번역 전이라 1189건"은 이제 맞지 않습니다. 영어 문서는 그 항목 뒤 문서 리뷰로 몇 문장이 더 고쳐졌고(약관 문단의 Consumer Terms 자동 접근 조항과 이동이 고정 메시지 하나를 대신 보낸다는 것, FAQ "Does ccam get around usage limits?"의 답, "ccam never touches/handles a token"을 "ccam sends no token"으로, 크레딧 조건은 ccam의 사용량 조회가 보이는 만큼, install.md의 auto_switch에 Linux·macOS), 번역은 그 영어를 따릅니다.
- 출시 전 성능 확인(2026-10-25 오후, load 0.5-2): scripts/perf-check.sh를 두 번 돌려 둘 다 통과했습니다. `ccam <이름>`·`--dry-run`·단축 명령의 p95는 4.9-9.1 ms(첫 번째의 `--dry-run work`이 9.13 ms, 두 번째는 4.88 ms), `list`는 5.2-5.9 ms, 최대 메모리 8.3 MB입니다. scripts/bench-compare.sh HEAD도 통과했습니다(LaunchPath 113.4µ → 110.3µ, p=0.105; 나머지도 모두 ~이거나 빨라짐). 그래서 V-final 항목에 남긴 "조용한 기계에서 perf-check 다시 통과"는 끝났습니다.
- 소유자 결정(2026-10-25): docs/manual-qa.md의 출시 관문(Q1·Q3·Q4 실제 확인, 계정 사이 hop QA, 실제 파일 sha256, 2026-11-12 이후 약관 재확인, 선택인 D2 서면 답)이 모두 열린 채로 v0.12.0을 냅니다. D1의 "관문이 끝나기 전에는 릴리스 노트나 사이트로 알리지 않음"을 이 결정이 바꿉니다. auto_switch는 기본 끔과 experimental 그대로이고, 관문 항목은 출시 뒤의 확인으로 남습니다(manual-qa.md도 그렇게 고침).

## 2026-10-25: ccam ccusage

- 소유자 요청으로 `ccam ccusage [-a 이름[,이름…]] [ccusage 인자]`를 더했습니다. [ccusage](https://ccusage.com)는 Claude Code 대화 기록(`<폴더>/projects/`)의 토큰과 추정 비용을 보여 주는 도구인데, 기본으로는 `~/.claude`와 `~/.config/claude`만 읽어 ccam 계정 폴더를 보지 못합니다. `ccam ccusage`는 `CLAUDE_CONFIG_DIR`을 계정 폴더들을 쉼표로 이은 값으로 두고 ccusage를 실행합니다. 소유자가 고른 대로 기본은 모든 계정을 합친 보고서이고, `-a`(`--account`, 여러 번 또는 쉼표, 이름이나 번호)로 일부 계정만 고릅니다. 계정마다 따로 돌리는 방식은 고르지 않았습니다(`--json`이 계정마다 따로 나오고 `blocks --live`를 쓸 수 없으며, 그룹이 대화 기록을 공유하면 계정별로 나눌 수 없음).
- ccusage 20.0.44에서 확인한 것(scratch HOME과 가짜 대화 기록): 쉼표로 이은 폴더를 하나로 합치고, 같은 기록(같은 폴더 두 번, 심볼릭 링크로 공유한 `projects/`)은 한 번만 셉니다. `projects/`가 없는 폴더는 건너뛰지만, 그런 폴더만 주면 `No valid Claude data directories found in CLAUDE_CONFIG_DIR`로 종료 코드 1입니다. 그래서 ccam은 `projects/`가 있는 계정 폴더만 config 순서로 넘기고, 하나도 없으면 `no account has Claude Code conversations yet`(또는 `work has …`, `work and side have …`)로 먼저 멈춥니다. 경로에 쉼표가 든 폴더는 ccusage가 둘로 읽으므로 그 계정을 이름으로 알리고 `-a`로 빼라고 합니다. 인자 없는 `ccusage`는 daily이고 찾은 모든 도구(Codex 등)를 합쳐 보여 주며, Claude Code만 보려면 `ccam ccusage claude daily`입니다(도움말에 씀).
- 인자: ccusage의 옵션은 ccusage 것이므로 cobra가 파싱하지 않습니다(`DisableFlagParsing`). ccam은 앞쪽의 `-a`/`--account`/`--account=`/`-a=`, `--dry-run`, `-h`/`--help`, `--`(버림)만 읽고, 그 밖의 첫 인자부터는 그대로 넘깁니다(`ccam ccusage --json`, `ccam ccusage daily -a`도 ccusage의 것). `ccam ccusage --help`는 ccam의 도움말, ccusage 자신의 도움말은 `ccam ccusage -- --help`입니다.
- 실행: 설치된 `ccusage`, 없으면 `bun x ccusage`, 그다음 `npx ccusage@latest`(ccusage 안내서의 실행 방법), 셋 다 없으면 `install Node.js or Bun, or ccusage itself`를 안내합니다. Linux·macOS는 `launcher.ExecProgram`(syscall.Exec)으로 ccusage가 ccam을 대신하고, Windows는 자식 프로세스로 돌려 종료 코드를 그대로 돌려줍니다(`npx.cmd` 같은 batch 파일은 claude.cmd처럼 cmd.exe로). 테스트의 exec 방지(BeforeExec)도 같이 받습니다. `--dry-run`은 실행의 dry run처럼 바꾸는 변수와 명령 한 줄을 보여 줍니다(`Plan.DryRun`).
- `ccusage`는 예약 명령 이름이 됩니다. 이 이름의 기존 계정은 Load가 막지 않고(기존 규칙), `ccam doctor`가 `ccam run ccusage`나 이름 바꾸기를 안내합니다.
- 문서: README.md·README.ko.md의 명령 표, 사이트 명령 표(`site/data/commands.json`을 gen-commands로 다시 만듦, 30개 언어 `messages/<언어>.json`의 `commands.ccusage`). 사이트 본문은 계정 페이지의 예약 이름 목록만 바꿨습니다(아래 리뷰 항목).
- 리뷰(워크플로, 리뷰어 셋과 반박 검증): 27건 중 검증한 7건이 모두 확정이었고 모두 고쳤습니다. (1) 도움말 예시 `ccam ccusage blocks --live`가 실패: ccusage 18.0.1(2026-01-09, PR #782)에서 `--live`가 없어졌고 20.0.44는 `Unknown blocks option '--live'`로 종료 코드 2. 예시를 `claude monthly --json`, `-a work blocks --active`, `-a work,side weekly`로 바꿈(모두 20.0.44에서 종료 코드 0 확인). (2) 그룹으로 대화 기록을 공유하는 계정은 `-a`로 골라도 그룹 폴더의 대화가 모두 들어감: 도움말과 README에 쓰고, `-a`를 주면 고른 계정의 `projects/`가 빠진 계정과 같은 폴더일 때(`os.SameFile`, 심볼릭 링크와 Windows junction 모두) `ccam: work shares its conversation history with personal, so the report counts their conversations too`를 stderr에 알림. (3) `blocks`의 5시간 창은 계정마다 따로라 합친 보고서에서는 어느 계정의 창과도 맞지 않음: 도움말에 "name one account for it". (4) `CLAUDE_CONFIG_DIR`을 바꾸면 ccusage가 사용자의 `~/.config/claude/ccusage.json`을 읽지 않음: 자동으로 `--config`를 넣지 않고(지역 `.ccusage/` 설정보다 앞서게 되므로) 도움말에 "reads its settings (ccusage.json) only from ./.ccusage and the account folders: `--config <file>` names another"를 씀. (5) 링크된 `projects/`를 다루는 테스트가 없었음: `fsutil.Link`로 공유 폴더를 만든 테스트(`TestCcusageSharedHistory`)를 더함. 검증하지 않은 작은 지적에서 `-a=이름`, ccam 옵션이 먼저 온다는 문장, 실행기가 없을 때의 안내(`install Node.js or Bun, or ccusage itself`), README의 다른 도구 합산 안내, 7개 언어(ar·fr·th·gu·hi·mr·ta)의 용어 통일, 테스트 보강(설정 순서, `-a` 뒤의 `--dry-run`, `-h`, 대화 없는 계정과 쉼표 폴더, ccusage 출력 전달, Windows `ccusage.cmd`로 받는 적대적 인자와 줄바꿈 거절), 사이트 계정 페이지의 예약 이름 목록(이전부터 빠져 있던 `hook`·`agents`·`attach`와 `ccusage`, 30개 언어, `config.Reserved`와 같아짐)을 반영했습니다. 비교 페이지의 "clausona tracks local token cost" 문장과, Windows에서 batch 실행기에 줄바꿈 인자를 준 dry run이 claude의 안내 문구를 보이는 점은 그대로 둡니다.
- 두 번째 리뷰(고친 부분, 리뷰어 둘과 반박 검증)에서 확정 1건: WSL은 Windows PATH를 뒤에 붙이므로 ccam이 Windows의 ccusage·npx(`/mnt/c/…`)를 고를 수 있었습니다. 그 프로그램은 Windows 프로그램으로 돌아 `CLAUDE_CONFIG_DIR`을 받지 못하고(WSLENV에 없으면 전달되지 않음) Windows 사용자 폴더의 기록으로 보고서를 만들거나, Linux의 bun이 있어도 실패했습니다. 이제 Linux에서는 `/proc/self/mounts`에서 Windows 드라이브(drvfs, `aname=drvfs`인 9p, `drvfs…` 태그의 virtiofs)를 찾아, 그 아래의 실행기는 건너뛰고(링크를 풀어서 비교) PATH의 뒤쪽까지 다 찾습니다. Windows 실행기만 있으면 처음 것을 이름으로 알리고 WSL 안에 Node.js나 Bun을 설치하라고 합니다. 이 부분의 마지막 검증(에이전트 하나, 재현 필수)이 찾은 세 경우(Windows 실행기 뒤의 Linux 실행기, virtiofs, 드라이브로 가는 링크 폴더)도 고치고 테스트에 넣었습니다. 그 밖에 같은 공유 폴더의 알림은 한 번만, Windows에서 batch 실행기에 줄바꿈 인자를 준 dry run도 실행과 같은 문구, gu 문구와 README의 `blocks` 문장을 고쳤습니다.
- 확인: `go test ./...`, `go test -race ./internal/cli/`, golangci-lint와 go vet(linux, windows, darwin) 0건, gofmt, Windows 11 호스트에서 cli·launcher·config·e2e(새 테스트 11개 모두 실행, WSL 테스트는 Linux 전용이라 건너뜀; `ccusage.cmd`에 적대적 인자와 줄바꿈), 사이트 `i18n-check --strict`·`pnpm build`·`pnpm check`, 실제 ccusage 20.0.44(scratch HOME)로 합침·`-a`·종료 코드·도움말 예시. 실행 경로는 `config.Reserved`에 이름 하나가 늘었을 뿐이고, 조용한 기계에서 scripts/perf-check.sh p95 4.9-5.7 ms(`list` 4.0-4.2 ms), scripts/bench-compare.sh HEAD 통과(LaunchPath 122.2µ → 109.7µ).
- 문서(소유자 요청, 같은 날): 사이트에 `ccam ccusage`를 설명했습니다. features/usage.md에 새 절 "Tokens and costs: `ccam ccusage`"(`ccam usage`와 무엇이 다른지, ccusage가 혼자서는 어디만 읽는지, 예시 다섯 줄, ccam 옵션·실행기·WSL, 합침과 `-a`·그룹 공유·`blocks`·다른 도구·`ccusage.json`·쉼표 폴더·예약 이름), 첫 문단의 한 문장과 "How it works" 첫 문장의 주어(`ccam usage`의 숫자), docs/commands.md 예시 두 줄, 비교 페이지의 clausona 문장("tracks local token cost itself (ccam hands that to ccusage: `ccam ccusage`)")을 바꿨습니다. 위 "사이트 본문은 계정 페이지의 예약 이름 목록만" 문장은 이 항목으로 바뀝니다. 29개 언어는 워크플로(번역 5명, 배치마다 검토 1명)로 옮겼고 검토가 찾은 2건(sw의 "ikiwa"가 조건으로 읽힘, te의 "ccam이 설치한 ccusage"로 읽힘)을 고쳤습니다. 문서 리뷰(반박 검증)가 확정한 "혼자서는 ccam 계정을 보지 못한다"(그 자리에 import한 `~/.claude` 계정은 보임)와 검증하지 않은 작은 지적(명령 예시는 `claude daily`, `-a` 예시의 주석, "How it works"의 주어, 대시보드 문장)을 고쳐 다시 번역했습니다.

## 2026-10-25: 대시보드의 auto_switch 표시

- 소유자 요청으로 대시보드(터미널에서 `ccam`)가 auto_switch가 켜졌는지 보여 줍니다. 탭 이름 줄의 오른쪽 끝, 모든 탭에서 `auto_switch on`(강조색) 또는 `auto_switch off`(흐리게)입니다. 처음에는 제목 줄(`ccam <버전> · N accounts · N groups`)에 붙였지만 80열에서 Accounts 탭의 기호 설명(`✔ default · ▸ this folder · • running`)이 밀려나서, 80열에서 19칸이 비는 탭 줄로 옮겼습니다. 자리가 모자라면(on은 78열, off는 79열 미만) 자르지 않고 빼며, 기호 설명과 같은 규칙입니다. Windows는 auto_switch를 무시하므로 아무것도 보이지 않고 Health 탭이 그렇다고 말합니다. 켜져 있을 때 아직 필요한 것(켜진 ccam 플러그인, Claude Code 2.1.214 이상)은 지금처럼 Health 탭이 알립니다. 대시보드에서 켜고 끄는 키는 두지 않았습니다(요청은 확인). `Dashboard.goos`(runtime.GOOS, 테스트가 바꿈)를 더했습니다.
- 대시보드는 config.toml을 열 때 읽고 대시보드 안의 변경 뒤에만 다시 읽으므로(`r`은 사용량만), 밖에서 고친 auto_switch는 다시 열어야 보입니다. 리뷰가 지적했지만 다른 설정과 같은 기존 동작이라 반박되어 그대로 둡니다.
- 테스트 `TestTabLineSaysWhetherAutoSwitchIsOn`: 모든 탭, 오른쪽 정렬과 비운 마지막 열(줄 폭 w-1), 색(on은 accent, off는 dim), 78·79열 경계, 80열에서 기호 설명 유지, Windows. 리뷰가 확정한 "잘린 표시(`auto_s…`)를 잡지 못하는 검사"를 이렇게 고쳤고, 항상 붙이기·마지막 열 안 비우기·색 바꾸기·Windows에서 보이기 돌연변이가 모두 실패합니다. 사이트 대시보드 페이지의 두 화면 예시와 한 문장(30개 언어)도 고쳤습니다.

## 2026-10-28: ccam uninstall

- 소유자 요청으로 ccam 자체를 지우는 `ccam uninstall [--yes]`를 더했습니다(`--dry-run`은 계획만). 전에는 설치 문서의 손 단계(단축 명령 지우기, 제자리 폴더는 `ccam remove`로 그룹에서 빼기, 바이너리와 세 폴더 지우기)뿐이었습니다.
- 순서: 진행 중인 그룹 변경(`group.Unfinished`)이나 실행 중인 계정이 있으면 묻기 전에 거절 → 계획 출력 → 확인 → 계정마다 `removeAccount`(`ccam remove`와 같은 경로: 관리 폴더는 로그아웃 뒤 휴지통, 같은 로그인을 plain claude가 가지면 로그아웃하지 않음; 제자리 폴더는 그룹을 떠나 사본을 받고 등록만 지움; 단축 명령도 여기서 지움) → 제자리 폴더의 settings.json에서 ccam status line을 빼고 감쌌던 명령(`--wrap`, `--wrap-base64`)을 되돌림(읽을 수 없으면 그대로) → ccam 플러그인이 남아 있으면 `/plugin uninstall` 안내 → config·data(휴지통 포함)·state·locks 폴더 삭제 → 바이너리 삭제. 계정 하나가 실패하면 거기서 멈추고 나머지는 지우지 않습니다(다시 실행하면 이어서 함).
- 같은 로그인의 복사본을 가진 관리 계정 둘은 순서대로 지우므로 앞 계정은 로그아웃하지 않고 마지막 계정이 로그아웃합니다(`sameLogin`이 남은 계정만 봄).
- 바이너리: `.deb`(시스템 폴더나 dpkg 소유, `update.Updater.Managed`를 내보냄)는 남기고 `sudo apt remove ccam`을 안내합니다. Windows는 실행 중인 프로그램이 자신을 지울 수 없어 `Remove-Item` 명령을 출력합니다(e2e는 Windows에서 건너뜀).
- 폴더 목록은 계정을 지운 뒤 다시 구합니다: 지우는 동안 잡는 잠금이 locks 폴더를 만들 수 있습니다(CCAM_HOME에서는 state 밖).
- `uninstall`은 예약 이름이 되었습니다(`config.Reserved`, 사이트 계정 페이지 30개 언어). 문서: README 두 개, 사이트 install의 제거 절, faq, 명령 참조, `messages/<언어>.json`의 `commands.uninstall`.
- 테스트: `TestUninstall`(e2e, 바이너리 사본으로: dry run, 취소, 관리 계정 로그아웃, 단축 명령·폴더·바이너리 삭제, 그룹에 든 제자리 폴더의 로그인 유지와 감싼 status line 복원), `TestRemoveStatusLineRestoresTheWrappedOne`.

## 2026-11-01: 보안 감사의 medium 세 건 수정 (C-01·C-02·C-03)

2026-10-31의 보안 감사(보고서는 저장소 밖)가 확정한 medium 세 건을 고쳤습니다. 수정마다 따로 테스트부터 쓰고 구현한 뒤 보안·정확성·관례 리뷰를 거쳐 합쳤습니다.

- C-01 `ccam ccusage`의 실행기: 설치된 ccusage가 없을 때 쓰는 `bun x ccusage`·`npx ccusage@latest`가 지금 폴더에서 시작해, 그 폴더나 위 폴더의 `node_modules/.bin/ccusage@latest`, package.json의 bin, `.npmrc`(registry, `yes=true`)가 실행할 프로그램과 레지스트리를 골랐습니다. 그 프로그램은 모든 계정 폴더를 `CLAUDE_CONFIG_DIR`로 받습니다.
  - 이제 실행기만 dry run 뒤, `launcher.ExecProgram` 바로 앞에서 `<state>/ccusage`를 0700으로 만들어 Chdir하고(Windows 자식도 물려받음), 넘기는 환경의 PWD도 그 폴더로 바꿉니다(`enterRunnerFolder`). 설치된 ccusage는 지금처럼 지금 폴더에서 인자 그대로 실행합니다.
  - ccusage는 `./.ccusage/ccusage.json`을 먼저 찾고 처음 찾은 JSON 객체 하나만 씁니다(`--config`는 다른 위치를 모두 대신함). 그래서 실행기에는 dry run 전에 인자를 고칩니다(`ccusageConfigArgs`): `--config`가 없고 그 파일이 있으면 `--config <전체 경로>`를 (`--`가 있으면 그 앞에) 붙이고, 상대 경로 `--config <f>`·`--config=<f>`는 지금 폴더 기준 전체 경로로 바꿉니다(`fromHere`: Linux·macOS는 정리하지 않고 이어 붙여 링크 뒤의 `..`를 시스템이 풀고, Windows는 `filepath.Abs`). `--` 뒤는 보지 않고, 값 없는 `--config`는 그대로 둡니다. 다른 상대 경로(`--pi-path`, `PI_AGENT_DIR`, ccusage.json 안의 경로)는 이제 ccam 폴더 기준이므로 도움말에 전체 경로로 주라고 씁니다. 변수, 설정 파일 안의 경로, `@latest`의 새 옵션까지는 고칠 수 없어서 옵션을 더 고치지는 않습니다.
  - dry run 줄도 그 폴더에서 시작합니다: `(cd <state>/ccusage && CLAUDE_CONFIG_DIR=… npx ccusage@latest … --config …)`, PowerShell은 `Start-Process … -WorkingDirectory`(`launcher.Plan.WorkDir`, dry run만 읽음). dry run은 폴더를 만들지 않으므로 첫 실행 전에 붙여 넣으면 cd에서 멈춥니다. 리뷰가 찾은 것으로, 폴더 없는 줄을 저장소에서 붙여 넣으면 C-01이 그대로 재현됐습니다.
  - 남김: Windows에서 npm으로 설치한 `ccusage.cmd`는 옆에 node.exe가 없으면 `node`를 이름으로 실행하고 cmd.exe는 지금 폴더부터 찾습니다. claude.cmd를 포함한 모든 batch 실행에 걸친 감사의 강화 항목(`NoDefaultCurrentDirectoryInExePath`)으로 따로 둡니다.
  - 테스트: e2e `TestCcusageRunnerStartsOutsideTheWorkingFolder`(npm처럼 node_modules/.bin을 먼저 실행하는 대역 npx, 링크를 거친 CCAM_HOME으로 PWD 확인, dry run 줄을 sh에 붙여 넣기), Windows 전용 `TestBatchNpxStartsOutsideTheWorkingFolder`, cli `TestCcusageConfigArgs`·`TestCcusageConfigArgsThroughALink`·`TestCcusageDryRunNamesTheSettingsHere`, launcher `TestDryRunStartsInTheWorkDir`.
- C-02 relay hop의 `--agent`: `CarryArgs`가 `--agent`를 "resume가 복원한다"며 조용히 버렸는데(615행), Claude Code 2.1.314의 대화형 `--resume <file> --fork-session`(history를 공유하지 않는 계정으로의 hop)은 에이전트를 되살리지 않아 기본 에이전트로 모든 도구를 쓰고, bypassPermissions·acceptEdits면 묻지도 않습니다.
  - `CarryArgs`가 `--agent`를 넘깁니다. `ccam next --continue`(relay의 hop과 손으로 한 continue, `--brief` 제외)는 인자에 `--agent`가 없으면 대화가 쓰는 에이전트를 `--` 앞에 붙입니다(`launcher.WithAgent`). 그 에이전트는 `conversationAgent`가 정합니다: 프로젝트의 `.claude/settings.local.json`, `.claude/settings.json`, 대화가 속한 계정의 `settings.json` 순서로 처음 나오는 `agent` 설정이고, 없으면 대화의 마지막 `agent-setting` 행(`transcript.Agent`, 끝 1 MiB)입니다. managed settings, `--settings`, 플러그인 설정의 `agent`는 읽지 않습니다.
  - 설계와 달라진 점(리뷰 뒤): 설계는 행이 세션 인자의 `--agent`를 덮게 했지만, 2.1.314는 id로 resume한 세션을 시작 때 정한 에이전트(`--agent`, 없으면 설정)로 돌리면서 행에는 대화가 전에 쓰던 에이전트를 계속 씁니다(바이너리: `aq`가 `currentSessionAgentSetting`을 덮어쓰고, `sTe`는 시작 때 정한 에이전트를 먼저 씀). 그래서 세션 인자의 `--agent`와 agent 설정이 행보다 앞섭니다. 또 hop만이 아니라 `ccam next --continue` 전체에 두었습니다: 아래 거절 문구가 권하는 명령이 에이전트를 잃으면 안 되므로.
  - 대상 계정이 에이전트를 같은 방식으로 읽는지 봅니다(`sameAgents`: agents/·plugins/·settings.json이 각각 같은 파일(그룹 링크, `os.SameFile`)이거나 둘 다 없음). resume하는 Claude Code는 없는 `--agent`에 오류를 내지 않으므로, 인자가 에이전트를 대고 이 규칙을 못 맞추면 한도 hop은 `→` 줄 전에 아무것도 띄우지 않고 메모를 남긴 채 끝나고(터미널이면 데스크톱 알림을 한 번 더 보내 relay의 "Moving …" 알림을 바로잡음), 그 밖의 이동(/ccam:switch, 손으로 한 continue)은 `continuing …` 줄 뒤에 `… so it may not have agent "<a>" or may define it differently …` 한 줄을 쓰고 옮깁니다.
  - auto_switch의 훅(`autoTarget`)은 `conversationAgent`가 에이전트를 대면 이 규칙을 못 맞추는 계정을 빼고, 그래서 자리 있는 계정이 모두 빠지면 알림에 이름을 댑니다. 훅은 세션의 인자를 모르므로 `--agent`로만 정한 에이전트는 첫 `agent-setting` 행이 쓰이기 전까지 보지 못하고, 그때는 hop이 거절합니다(자동 이동을 잃을 뿐 제한은 잃지 않음). 훅이 행만 보고 hop이 설정을 먼저 보면 설정만으로 정한 에이전트에서 둘이 어긋나므로, 합칠 때 훅도 `conversationAgent`를 쓰게 했습니다.
  - 테스트: e2e `hop_agent_test.go`(relay hop의 `--agent`와 그 우선순위, /ccam:switch의 경고와 그 위치, 손으로 한 continue, auto_switch의 제외와 설정만으로 정한 에이전트, 한도 hop의 거절과 그 뒤의 continue), cli `TestSameAgents`·`TestConversationAgent`·`TestAutoTargetKeepsTheAgent`·`TestNoRoomNote`, launcher `TestCarryArgs`·`TestWithAgent`·`TestAgentArg`, transcript `TestAgent`.
- C-03 모델이 예약한 /ccam:switch: Claude Code 2.1.314는 모델이 만든 예약 작업(CronCreate, ScheduleWakeup; 기본 권한 모드에서 승인 없이 실행)과 `.claude/scheduled_tasks.json`의 지속 작업이 실행될 때 그 프롬프트의 `/ccam:switch`를 입력한 명령처럼 확장해, 훅이 같은 입력·환경으로 돌고 relay가 다른 조직의 계정으로 대화를 옮겼습니다.
  - (1) commands/switch.md에 `disable-model-invocation: true`(플러그인 0.3.2). 그런 프롬프트는 일반 텍스트로 모델에 가고 훅은 돌지 않으며, 사람이 입력한 명령은 그대로 훅을 실행합니다(감사 v18 check-02).
  - (2) `next`의 `confirmSwitch`: switch 메모의 대상이 대화 계정과 다른 pool이거나 어느 쪽이든 API 키 계정(`--api` 계정 또는 Console 로그인, `creds.APIKey`)이면(`apart`; `cross_org` 무관, dry run 제외) `Unattended`여도 `launcher.ConfirmMove`로 터미널에서 묻습니다. Linux·macOS는 묻기 전에 남은 입력을 버리고, `ask`가 한 줄을 읽어 y·yes만 받으며, 물을 터미널이 없으면 아니오입니다. 아니면 그 계정으로 아무것도 시작하지 않고 메모를 남긴 채 종료 1이고, `ccam next --continue`(다시 물음)와 `ccam <from> --resume <id>`를 안내합니다. 질문은 두 계정이 무엇인지 댑니다(`accountKind`: a personal plan, a Claude Team seat in Acme, an API key account …). OrgType을 모르는 로그인은 어디에나 맞는다는 규칙은 그대로입니다. API 키 계정은 리뷰 뒤 더했습니다: ccam이 스스로는 그런 계정으로 옮기지 않는데(`autoTarget`, `creds.Has`) `SamePool`이 모르는 pool을 맞춰 주었기 때문입니다.
  - (3) `hookSwitch`: 대상이 다른 pool이면 Claude Code를 끝내지 않고 relay·child만 적은 메모를 남겨 `ccam: type /exit; ccam then asks whether …`라고 답합니다. 사람이 /exit하면 relay가 hop하고(`hopOK`의 비-stopped·종료 0 행, Windows와 같은 흐름) 그때 묻습니다. 옛 플러그인에서 반복 예약 작업이 세션을 거듭 끝내지 못하게, 그리고 질문이 예약 작업이 고른 순간이 아니라 사람의 /exit 뒤에만 오게 하려는 것입니다(리뷰 뒤 더함).
  - (4) 확인 뒤 더함: 대상 없는 /ccam:switch는 ccam이 계정을 고르는데(relay의 hop은 `--auto`, 손으로 한 `ccam next --continue`는 다음 계정, `--auto`면 자리가 가장 많은 계정), `cross_org = true`면 그 계정이 다른 조직일 수 있었습니다. 샌드박스 확인이 진짜 Claude Code로 재현했습니다(입력한 /ccam:switch, 그리고 옛 플러그인에서 모델의 CronCreate가 실행한 것). 이제 `next`가 고른 계정에도 `confirmSwitch`를 부르고(`picked`; 대상이 사라진 메모로 다시 고를 때도), 질문은 `the account picked for /ccam:switch is <a>, …`, 거절 안내는 ``ccam next --continue` picks again``입니다. 훅은 그대로 Claude Code를 끝냅니다: 훅 때는 어느 계정을 고를지 모르고, pool 안이면 묻지 않고 옮겨야 하기 때문입니다. 그래서 옛 플러그인의 반복 예약 작업은 세션을 한 번 끝낼 수 있지만(그 뒤 질문에서 기다림) 대화를 다른 조직으로 옮기지는 못합니다.
  - 남김: Windows는 질문 전 입력을 버리지 않습니다(Windows의 hop은 사람의 /exit 뒤에만). OrgType을 모르는 로그인은 묻지 않습니다. 옛 플러그인(0.3.1)이 남아 있으면 같은 pool 안의 이동은 예약 작업으로도 일어납니다(감사가 본 pool 안의 회전).
  - 테스트: e2e `TestSwitchIsThePersonsCommand`, `switch_org_test.go`(터미널에서 n·y와 미리 친 입력, pool 안의 이동은 묻지 않음, 터미널 없는 손 continue는 메모를 남기고 거절, API 키 계정 양쪽, `cross_org = true`에서 고른 다른 조직 계정: relay의 n·y와 pool 안의 선택, 손으로 한 `next --continue`와 `--auto`), cli `TestConfirmSwitchOnlyOutsideThePool`·`TestSwitchHookLeavesClaudeCodeRunningOutsideThePool`, launcher `TestConfirmMoveNeedsAYes`.
- 확인(감사 샌드박스, 고친 작업 트리를 샌드박스 안에서 빌드, 진짜 npm 11.19.0과 Claude Code 2.1.314, 보고마다 로그와 대조하는 검사자 하나):
  - C-01: 감사의 세 경로(트리의 `node_modules/.bin/ccusage@latest`, package.json의 bin, `.npmrc`의 registry와 `yes=true`)가 b36fc35에서는 모두 실행됐고 고친 빌드에서는 하나도 실행되지 않았습니다(트리의 레지스트리 요청 0). npx의 cwd와 PWD(npx의 /proc에서 읽음)는 `<state>/ccusage`(0700)였고, 인자 고치기와 dry run 줄(폴더가 생기기 전에는 cd에서 멈춤)도 설명대로였으며, 진짜 ccusage 20.0.45가 정리하지 않은 `--config` 경로를 읽었습니다. bun과 Windows는 돌리지 않았습니다(Windows는 CI의 `TestBatchNpxStartsOutsideTheWorkingFolder`). 부모 npm이 트리의 `.npmrc` 값을 `npm_config_*`로 내보낸 환경(npm 스크립트 안에서 ccam을 실행)은 ccam이 환경을 그대로 넘기므로 막지 않습니다(npm 소스로만 확인).
  - C-02: /ccam:switch와 auto_switch의 파일 fork hop이 `--agent`를 넘겨, b36fc35에서 도구 25개로 Bash·Write를 실행하던 fork가 에이전트의 도구(Glob·Grep·Read)만 받고 Bash를 거절했습니다. 에이전트를 공유하지 않는 계정으로는 /ccam:switch가 경고하고, auto_switch의 훅은 알림과 함께 빼고, 한도 hop은 거절했습니다. 그 계정에 없는 `--agent`는 파일 fork에서 오류 없이 기본 에이전트(도구 25개)로 돌므로, 경고 뒤 옮긴 대화는 실제로 도구 제한을 잃습니다(경고가 말하는 대로).
  - C-03: 플러그인 0.3.2에서 지속 작업, CronCreate, ScheduleWakeup이 실행한 /ccam:switch는 훅을 한 번도 돌리지 않고 isMeta 일반 텍스트로 모델에 갔고, 입력한 것은 훅을 돌렸습니다. 다른 조직의 계정을 댄 /ccam:switch는 Claude Code를 끝내지 않았고, /exit 뒤 질문에 n이거나 터미널이 없으면 메모를 남기고 종료 1, y면 옮겼습니다. 미리 친 y 줄은 버려졌고, 질문 때 터미널은 줄 모드였습니다. pool 안은 묻지 않았습니다. 옛 플러그인에서도 예약 작업의 다른 조직 이동은 세션을 끝내지 않고 사람의 exit 뒤에 물었습니다. 찾은 틈 하나(대상 없는 /ccam:switch와 `cross_org = true`)는 위 (4)로 고쳤습니다.
  - Claude Code 2.1.314에서 본 것은 docs/claude-layout.md의 "The agent on a resume"와 "Scheduled prompts" 절에 적었습니다.
- 앞 절의 해당 문장(569·571·615·616·617·729·799·800·803행)은 고치지 않고 이 절이 대신합니다.
- 문서: README 두 개의 ccusage 줄, 플러그인 SKILL.md(에이전트, 다른 조직이면 /exit 뒤 질문, ccam이 고른 다른 조직 계정도 질문, 예약한 프롬프트로는 돌지 않음), 사이트 features/usage·next·launch와 guides/usage-limit-workflow(30개 언어), docs/claude-layout.md의 2.1.314 절 둘.

## 2026-11-02: subagent의 한도도 auto_switch

- 소유자 요청: 서브에이전트가 한도에 걸려 작업이 멈춘 때도 감지해 다음 계정으로 옮겨 이어 가기. 607행("훅은 `agent_id`가 있으면 아무것도 읽지 않고 끝납니다")과 `hookStopFailure`의 "a subagent's loop, which the main thread reports too"는 틀린 가정이었습니다. c1의 한 세션(b72baec6, Claude Code 2.1.314-2.1.316) 기록에서 백그라운드 에이전트와 워크플로 에이전트의 한도 행이 수십 개 있었지만, 그 근처(10-30 06:3x·20:5x, 10-31 02:5x, 11-01 12:2x 등)에 본 스레드의 한도 행은 없었습니다. 본 스레드는 에이전트를 기다리며 요청하지 않으므로 StopFailure도 없고, 세션은 사람이 돌아올 때까지 멈춰 있었습니다.
- Claude Code 2.1.316 바이너리: subagent의 StopFailure 입력은 `agent_id`·`agent_type`가 있지만 `transcript_path`는 본 세션 파일입니다(`agent_transcript_path`는 SubagentStop에만). 한도 행(`isSidechain: true`, `agentId`)은 `<세션 id>/subagents/agent-<id>.jsonl`, 워크플로 에이전트는 `<세션 id>/subagents/workflows/<run>/agent-<id>.jsonl`에만 씁니다. 같은 세션의 subagent들은 1초 안에 몇 개씩 함께 걸립니다(12:22:29.49와 .57 등). docs/claude-layout.md의 StopFailure 절에 적었습니다.
- 바꾼 것:
  - transcript: `SubagentPath`(바로 아래를 먼저 보고 없으면 subagents/ 아래를 찾음, id는 `[A-Za-z0-9_-]`만), `SubagentLimit`(LastLimit과 같은 판단을 isSidechain 행에, 모델도 subagent의 것), `PromptedSince`(한도 행이 본 대화에 없으므로 사람 프롬프트의 timestamp로 판단).
  - `hookStopFailure`: `agent_id`면 세션 메모 옆의 `<세션 id>.lock`을 `TryFlock`하고, 다른 훅이 잡고 있으면 그 훅에 맡기고 끝납니다. 메모가 이미 이동 중(`moving`)이면 끝납니다. 나머지는 본 스레드와 같습니다(메시지로 먼저 메모, subagent 파일의 행으로 기록, `noTakeover`, auto_switch). 메모에는 `subagent`(agent_id)를 남깁니다. 앞 메모가 같은 창·같은 reset의 한도면 알림을 다시 띄우지 않지만 auto_switch는 다시 시도합니다. `handoff.Save`는 12시간 지난 `.lock`도 지웁니다.
  - 소유자 결정: 본 스레드가 작업 중이어도 바로 옮깁니다(진행 중인 도구 실행은 끊김). 같은 계정이라 본 스레드도 다음 요청에서 거절되기 때문입니다. 예외로 모델별 주간 한도(`seven_day_opus`·`seven_day_sonnet`)는 본 대화의 마지막 답 모델이 그 계열일 때만 옮깁니다(`subagentHolds`). 그 밖에는 기록과 알림만 남기고 본 대화는 계속됩니다.
  - autoSwitch: subagent의 한도는 `PromptedAfter` 대신 `PromptedSince`로 사람이 이어 갔는지 봅니다.
  - relay hop의 첫 메시지: 메모에 `subagent`가 있으면 `handoff.SubagentPrompt`("A subagent hit your usage limit … The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; …"). 옮긴 세션에서는 백그라운드 작업이 모두 사라졌는데, 그대로면 모델이 오지 않을 알림을 기다릴 수 있기 때문입니다.
  - `ccam hook --help`의 "stop-failure also does nothing for a subagent" 문장, 플러그인 SKILL.md(새 첫 메시지, 플러그인 0.3.3), 사이트 features/next(30개 언어: 훅 절, auto_switch 조건 3, 두 번째 첫 메시지, 약관 문단의 "one of the fixed messages").
- 테스트: transcript `TestSubagentPath`·`TestSubagentLimit`·`TestPromptedSince`, cli `TestLimitHookSubagent`(기록·메모·한 번만 알림·잠금·본 스레드 행을 읽지 않음)·`TestAutoSwitchHookSubagent`(이동, Sonnet 대화의 Opus 주간, 한도 뒤 프롬프트)·`TestSubagentHolds`·`TestNextHopFollowsItsNote`(SubagentPrompt), handoff 오래된 `.lock` 정리, e2e `TestAutoSwitchSubagent`(fake claude의 `FAKE_AGENT_ID`: 한도 행을 subagent 파일에 쓰고 훅에 agent_id를 넘김). 742행이 "`FAKE_AGENT_ID`는 만들지 않았습니다"라고 한 것은 이 항목으로 바뀝니다.
- 남김: 실제 Claude Code에서 워크플로 에이전트의 StopFailure에 `agent_id`가 오는지는 바이너리의 입력 구성(훅 문맥의 `agentId`를 `agent_id`로 넣음)과 기록의 파일 이름으로만 확인했습니다(manual-qa Q1에서 함께 확인).

## 2026-11-05: next --auto의 주간 동점 처리, 대시보드 r의 토큰 갱신

- 요청: `ccam next --auto`가 5시간 사용량이 같은 계정 중에서는 주간 여유가 많은 계정을 고르고, 대시보드에서 다시 불러올 때 최신 사용량을 보여 줄 것.
- 고르는 규칙: `usage.Policy.before`의 마지막 비교가 5시간 사용률이 같으면 주간 사용률이 낮은 계정을 앞에 둡니다. 예전에는 목록 순서(앞의 계정)였습니다. headroom만이 아니라 expiring·balance에서 전략의 값이 같을 때와 넘침 계정(`Policy{}.best`)에도 적용되고, `pick`·`--fallback`·대시보드의 `n`도 같은 규칙입니다. 판단: 주간을 모르는 계정은 0%로 봅니다(balance의 `urgency`가 한 주가 그대로 남은 것으로 보는 것과 같음). `--model`이 있어도 비교하는 것은 모든 모델의 주간 창입니다. 값이 정확히 같을 때만 동점이라, 화면에서 둘 다 40%로 보여도 40.2와 40.4면 5시간으로 정합니다. `Why` 문구(`…, the least`)는 그대로입니다.
- 대시보드 `r`: 60초 캐시는 이미 건너뛰었지만, 액세스 토큰이 만료된 계정은 갱신하지 않아 저장값(`⚠ token expired`)을 보였습니다. 이제 `r`은 `ccam usage --refresh`처럼 `Options.Refresh`로 조회합니다. 대시보드를 열 때의 조회와 `--dry-run`은 갱신하지 않습니다. 실행 중인 계정, 제자리 등록, macOS Keychain, 다른 ccam이 잡은 잠금을 거절하는 것은 `refresh`의 기존 규칙 그대로입니다. `usage_source = "claude"`는 Claude Code가 직접 갱신하므로 바뀌지 않습니다.
- 대시보드 종료: bubbletea는 Quit 뒤에 실행 중인 Cmd를 기다리지 않으므로, 보낸 갱신(서버가 refresh token을 이미 바꿨을 수 있음)이 저장되기 전에 ccam이 끝날 수 있었습니다. `runHome`은 `Run` 직후 `renewals.end()`를 부릅니다. context를 취소해 아직 보내지 않은 갱신과 조회는 멈추고(`refresh`의 `ctx.Err()` 확인), 보낸 갱신은 `WithoutCancel`로 끝까지 가며 그 저장을 WaitGroup으로 기다립니다. `start`와 `end`를 mutex로 묶어 Wait 뒤에 Add가 오지 않습니다(그 뒤의 조회는 갱신 없이 조회만). q·Esc·Ctrl+C와 SIGTERM(bubbletea가 Quit으로 바꿈)에서 기다립니다. SIGHUP(터미널 닫힘)은 bubbletea가 잡지 않아 기다리지 않으며, 이전과 같습니다.
- 문서: `ccam next --help`의 `--auto` 문장, 사이트 features/next(Room·Over 항목)와 features/dashboard(`⚠ token expired` 문단, `r` 문단), 30개 언어.
- 테스트: usage `TestPolicyChoose`(5시간 동점, 모두 넘침일 때의 동점, 5시간 차이가 주간보다 우선), cli `TestDashboardReloadRenewsLogin`(열 때와 dry run은 갱신하지 않고 `r`은 갱신해 live 값), `TestDashboardWaitsForRenewal`(토큰 서버가 답하기 전에 부른 `end`가 저장까지 기다림). `r.wg.Wait()`를 지우거나 `Refresh`를 끄는 변이는 각각 이 테스트가 잡습니다.

## 2026-11-05 (2): headroom의 3포인트 범위

- 요청: 5시간 사용량이 ±3% 차이면 주간 사용량이 적은 계정을 고를 것. 같은 날의 "5시간이 정확히 같을 때만 주간"을 바꿉니다.
- 규칙: headroom(기본값)과 넘침 계정(모든 계정이 `auto_max_usage` 이상, 늘 headroom으로 고름)은 5시간 사용률이 가장 낮은 계정에서 3포인트 이내(포함)인 계정만 남기고(`best`), 그중 주간 사용률이 가장 낮은 계정, 주간이 같으면 5시간이 낮은 계정을 고릅니다(`before`). ±3%는 퍼센트포인트입니다. 판단: 두 계정씩 비교하는 허용 오차는 추이적이지 않습니다(10%·12%·14%에서 12가 10을, 14가 12를 이기고 14는 10에게 짐). 그러면 결과가 목록 순서에 달리므로, 범위를 가장 낮은 5시간에서 잽니다. 그래서 14%는 10%를 넘지 못하고 순서와 무관합니다. 3은 상수 `nearFive`이고 설정은 만들지 않았습니다. expiring·balance는 전략의 값, 5시간, 주간 순서 그대로입니다. 주간을 모르는 계정은 이전처럼 0%로 보므로, 3포인트 안에서는 주간을 아는 계정보다 앞섭니다.
- 이유 문구: `Why`가 "…, the least"라고 하면 5시간이 더 높은 계정을 고른 경우 거짓이 되므로, `Why`가 고른 계정들(Choose에 준 것과 같은 목록)을 받습니다. 가장 낮은 5시간 계정보다 높은 계정을 고르면 `52% of its 5 hours used, within 3 points of e's 50%, with less of its week used (10% against 60%)`, 넘침이면 앞에 `every account is at N% or more; `가 붙습니다. 고른 계정의 주간을 모르면 `(unknown, counted as unused against …)`입니다. 가장 낮은 계정(또는 그와 같은 5시간)을 고르면 문구는 예전 그대로입니다. 호출자 4곳(`next --auto`, `usage`의 추천 줄, `pick --json`, auto_switch 알림)이 각자 Choose에 준 목록을 넘깁니다. `Use`(비교하지 않는 문구)는 그대로입니다.
- 문서: `ccam next --help`의 `--auto` 문장, 사이트 features/next의 Room·Over 항목(30개 언어).
- 테스트: `TestPolicyChoose`(3포인트 안에서 주간, 3포인트 포함, 3포인트 넘으면 5시간, 가장 낮은 계정 기준과 순서 무관, 넘침에서도, expiring은 그대로), `TestPolicyWhy`(범위 안의 선택과 넘침의 이유). 범위를 없애거나 3을 미포함으로 바꾸거나 범위 안에서 주간을 보지 않거나 `nearWhy`를 끄는 변이는 모두 이 테스트들이 잡습니다.
- 후속(v0.13.6): headroom을 "5시간 사용량이 가장 낮은 계정"으로만 요약한 곳을 고쳤습니다. `--strategy` 도움말(`internal/cli/choose.go`), 사이트 next·pick의 전략 표, `--fallback`의 다음 계정(이제 "`--auto`가 고를 계정"), docs/usage-limits의 코드 주석, guides/usage-limit-workflow, next-auto 도식입니다(30개 언어). 고르는 방식은 바뀌지 않았습니다.

## 2026-11-11: 대시보드의 reset까지 남은 시간과 리셋권 표시

- 소유자 요청: `ccam` 대시보드의 계정 목록에서 5시간·주간 한도가 초기화될 때까지 남은 시간을 보이고, 가능하면 리셋권(Claude Code의 `/limit-reset`) 보유 여부도 보입니다. 모양은 소유자가 "한 줄, 칸 안에"를 골랐습니다.
- 목록: 5-hour·Weekly·Fable 칸마다 퍼센트 뒤에 `usage.Duration`(`2h 10m`, `3d 4h`, `40m`, 지났으면 `soon`)을 흐리게 붙입니다. reset 시각을 모르는 창은 퍼센트만입니다. 칸은 `100% 12h 30m`(12칸)이고, 막대까지 넣은 `██████ 100% 12h 30m`(19칸)은 Groups 최소 12칸까지 들어갈 때만 씁니다(이름 8칸이면 94칸부터). 그래서 80칸에서는 막대 대신 시간이 보입니다. 우선순위는 시간, 막대, Last, Email입니다. 판단: 80칸에서 막대와 시간을 모두 넣으면 Groups가 잘리고, 퍼센트는 색(80% 노랑, 100% 빨강)이 이미 알려 줍니다.
- 열려 있는 동안 남은 시간이 줄도록 `runHome`이 1분마다 `tui.Redraw`를 보냅니다. Init의 `tea.Tick`으로 하지 않은 이유: cli 테스트의 `runCmds`가 명령을 끝까지 동기로 실행하므로 끝나지 않는 tick은 테스트를 멈춥니다.
- 리셋권: 사용량 엔드포인트는 `?cedar_ember=1`에도 ccam에는 `ineligible_reason: "surface"`와 빈 grants를 줍니다(c3로 한 번 확인, docs/claude-layout.md "Limit resets"). Claude Code인 척 User-Agent를 바꾸지 않기로 했습니다. 대신 Claude Code가 `.claude.json`에 남기는 `unusedLimitResetStatusCache`를 Claude Code와 같은 규칙으로 읽습니다(`profile.HoldsReset`). 대시보드의 `backend.Usage`가 `Report.HoldsReset`을 채우고(API 계정 제외), 목록의 네 번째 표시 `↻`, 범례 `↻ limit reset`(자리가 있을 때만), `u` 창의 `↻ Holds an unused limit reset · /limit-reset in Claude Code uses it`로 보입니다. 있음/모름만 알 수 있고 개수와 만료일은 모릅니다. Claude Code가 3일 안에 그 계정으로 돌지 않았으면 표시가 없습니다. `ccam usage`의 표와 선택 규칙은 바뀌지 않았고, 조회 요청도 그대로입니다.
- 테스트: profile `TestHoldsReset`(보유, 없음, 다른 로그인, 3일 넘음, 만료, 미래 시각, 기록 없음, 로그아웃, 잘못된 형식, 깨진 파일, 파일 없음), tui `TestAccountsShowTimeToReset`(110칸과 80칸, 표시, `u` 창), `TestRedrawCountsDown`, `TestAccountsShowFiveHourWeeklyAndFable`(새 칸 너비), cli `TestDashboardUsageSaysWhoHoldsAReset`.

## 2026-11-17: 리셋권 뒤의 사용량, Fable 허용량의 auto_switch

- 소유자 보고 1: 리셋권(Claude Code의 `/limit-reset`)을 쓴 뒤 `ccam`의 계정별 사용량이 맞지 않습니다. 원인: 한도 기록이 reset까지 모든 출처 위에 100%를 덮습니다(605행의 "Anthropic이 한도를 일찍 풀어 준 경우는 알 수 없어 기록의 reset까지 100%로 남습니다"). 실제 상태: c3·c4·cj의 기록은 seven_day가 11-17·11-18까지 가득인데, 그 뒤의 엔드포인트 저장값은 주간 17%·61%·19%이고 `resets_at`은 기록과 같았습니다. 표·대시보드·`next --auto`·auto_switch가 이 셋을 가득으로 보아 c2만 고를 수 있었습니다.
- 변경: `usage.withLimit`은 그 계정의 가장 새로운 엔드포인트 조회(live·claude 저장값)가 기록의 시각보다 `liftDelay`(5분) 이상 뒤이고 그 창을 100% 아래로 보이면 그 창을 덮지 않습니다(`lifted`). 상태 줄은 세지 않습니다: 그 시각은 명령이 돈 때라 한도 전에 다른 세션이 본 값이 뒤 시각을 가질 수 있습니다. 기록 파일은 고치지 않습니다(조회는 읽기만, 훅의 `SaveLimit`과 경합 없음). 새 한도가 기록되면 그 시각이 기준이 되어 다시 덮습니다. 5분인 이유: 한도 직후의 자동 선택(auto_switch, `next --auto`, 대시보드 n)이 아직 한도를 보이지 않는 값으로 방금 거절된 계정을 고르지 않도록입니다(`TestDashboardMostRoomAmongSeats`, D12의 소유자 구성). 리셋권은 보통 그보다 뒤에 씁니다. CLAUDE.md의 한도 표시 규칙에 이 예외를 적었습니다.
- 소유자 보고 2: 모델을 Fable 5.2로 두고 `ccam next --auto`로 시작한 세션이 한도에서 다른 계정으로 넘어가지 않습니다. 원인: Fable 모델의 주간 허용량을 다 쓰면 Claude Code(2.1.322)는 `usage_limit_reached`가 아니라 `apiError: "model_requires_usage_credits"`, 문장 `You're out of usage credits. Run /usage-credits to keep using Fable 5.2 or /model to switch models.`, `rate_limit_info`(`status: "rejected"`, `rateLimitType: "seven_day_overage_included"`, `resetsAt`)을 씁니다(실제 대화 기록 11-11·11-12에 여러 번, 키만 읽음). StopFailure 훅은 불립니다(`error: "rate_limit"`, 2.1.325 바이너리 확인). 그런데 (1) `transcript.LastLimit`이 이 행을 읽지 않았고 (2) 이 창은 기록하지 않았으며(605행 D10) (3) 문장이 Credits로 분류되어 `eligible`이 stayOff였습니다. 고쳤더라도 (4) 모델 계열을 창 이름의 `seven_day_` 뒤로 잘라 "overage_included"가 되어 Policy·`subagentHolds`·기록이 Fable 창을 못 찾았을 것입니다. 2.1.325는 같은 허용량을 보통의 한도 행(`usage_limit_reached`, 문장 `You've hit your Fable limit · resets …`)으로도 씁니다(c2의 하위 에이전트 세 개, 11-16). 이때 막힌 곳은 (2)와 (4)입니다.
- 변경(605행의 D10을 뒤집음): `LastLimit`·`SubagentLimit`·`PromptedAfter`가 창이 seven_day_overage_included인 `model_requires_usage_credits` 행도 한도로 읽습니다(overage나 창 없는 행은 여전히 아님). `usage.limitWindows`에 seven_day_overage_included를 더하고, `usage.WindowModel`(opus·sonnet·fable)로 기록은 Fable 모델 창(엔드포인트의 weekly_scoped "Fable")만 100%로 덮습니다(주간 전체는 아님). 훅은 모델 창의 행이면 메모 종류를 model로, `autoSwitch`는 Classify 대신 Model로 보며, 고르는 Policy의 모델과 `subagentHolds`도 `WindowModel`을 씁니다. 그래서 Fable 대화는 Fable 창에 여유가 있는 계정으로 옮기고, Opus 대화는 Fable 창이 가득인 계정으로도 갈 수 있습니다. 근거: 엔드포인트의 Fable 창 reset이 이 행의 `resetsAt`과 같고(c3 11-17T10:00Z), Claude Code도 이 창을 "Fable limit"이라 부릅니다. 허용량을 다 쓴 c2의 11-17 엔드포인트 저장값은 Fable 100%, reset 11-21T18:00Z로 그 행의 `resetsAt`과 같았습니다. `handoff.Classify`는 그대로입니다(진짜 크레딧 정지는 그대로 머묾).
- 문서: docs/claude-layout.md의 "without `rate_limit_info`"를 실제 행으로 고치고, "Limit resets"에 리셋 뒤의 엔드포인트 값과 해제 규칙을 적었습니다. 사이트(30개 언어)의 features/next·features/usage·docs/usage-limits도 고쳤습니다.
- 테스트: usage `TestLimitRecordLiftedByALaterLookup`(live·claude 뒤 조회, 전·같은 시각·5분 안, 여전히 100%, 상태 줄만, 더 새 상태 줄 아래에서도 해제, 가장 새 조회가 결정, 새 한도, 창별), `TestLimitRecordFillsTheFableWeek`; 시각이 한도 이전임을 밝히도록 `TestLimitRecordCountsAsFull`의 설명과 `TestLimitOverALookupSaysSo`(한도 1분 전 저장값)를 고침. transcript `TestLastLimitReadsTheFableAllowance`(실제 행의 키로 만든 testdata `limit-2.1.322-fable.jsonl`), cli `TestAutoSwitchHookFableAllowance`(Fable 창이 가득인 계정을 건너뜀, overage는 머묾, Opus 대화는 그 계정으로), `TestSubagentHolds`의 Fable 두 줄. `TestAutoSwitchHookFableAllowance`는 2.1.325의 `usage_limit_reached` 형태도 확인합니다.

## 2026-11-17 (2): 열어 둔 대시보드의 빈 시간 CPU

- 소유자 보고: ccam으로 Claude Code를 띄우는 것이 너무 느립니다. 조사 결과 ccam의 몫이 아니었습니다. ccam이 claude를 띄우기까지 6-20 ms(`CCAM_TRACE`), relay도 그 동안 CPU를 쓰지 않습니다. 같은 명령을 ccam 없이 띄워도 load 10-11에서는 20-55초, 영상 렌더가 끝난 load 2-5에서는 둘 다 1.6-2.7초였습니다(독립 검토도 같은 결론). 눈에 띄는 ccam 비용은 사용량 캐시(60초)가 지난 `next --auto`의 조회 0.6-0.8초뿐입니다.
- 조사 중 찾은 것: 4시간 열려 있던 대시보드(`ccam`)가 아무 입력 없이 CPU 코어의 약 3.7%, 초당 약 290번의 깨어남을 썼습니다. Bubble Tea(v2.1.0, 최신 v2.1.1도 같음)는 바뀐 것이 없어도 초당 60번 시계로 그리고, 그때마다 화면 문자열 전체를 해석한 뒤에야 같다는 것을 압니다(`cursed_renderer.go` flush). 바뀔 때만 그리는 설정은 없고 `WithFPS`만 있습니다.
- 변경: 대시보드를 `tea.WithFPS(20)`(`cli.dashFPS`)로 띄웁니다. 샌드박스 측정(계정 5개): 깨어남 285-303 → 95-104회/초, 키 반응 중앙값 14-18 → 26-30 ms(최대 약 54 ms), 첫 화면 중앙값 약 52 → 63 ms(목표 100 ms 안). 30이면 깨어남이 절반, 15 이하면 키 반응이 60 ms를 넘습니다. 추가 마법사와 migrate 선택 화면은 오래 열어 두지 않으므로 그대로 둡니다.
- 테스트: e2e `TestIdleDashboardRarelyWakes`(Linux, 실제 바이너리를 터미널에서 띄워 1초 뒤 2초 동안 `/proc`의 voluntary context switch를 셈, 170회/초 이하). 고치기 전 289-293회로 실패, 뒤 93-98회(-race 포함, load 12에서도).

## 2026-11-19: ccam agent, 다른 계정에서 도는 작업자

- 소유자 요청: 다른 계정으로 Claude Code를 돌리는 환경을 subagent처럼 써서, 한 작업이 여러 계정의 사용량을 함께 쓰며 더 오래 가게 하기. 명령 이름은 `ccam agent`.
- 전제: Claude Code의 Agent 도구가 띄우는 subagent는 본 세션과 같은 계정(같은 `CLAUDE_CONFIG_DIR`)으로 돌아서 사용량도 같습니다. 다른 계정의 사용량을 쓰려면 다른 계정의 `claude -p` 프로세스가 필요합니다. 그래서 본 세션의 모델이 Bash 도구로 부르는 CLI로 만듭니다. 플러그인의 agent 정의로 감싸면 감싼 subagent 자체가 본 계정의 토큰을 쓰므로 하지 않습니다. MCP 서버로 만드는 방법도 있지만 도구 호출 제한 시간과 JSON-RPC 서버라는 표면이 더 큽니다. 기존 `ccam "$(ccam pick)" -p`와 `--fallback`이 가까운 일을 하지만, 부른 계정을 빼지 않고(pick이 그 계정을 고를 수 있음), 권한 모드를 넘기지 않아 `-p`가 도구를 못 쓰고, 한도에서는 처음부터 다시 돌립니다.
- 모양: `ccam agent [--model M] [--json] [--max-usage N] [--strategy S] [--wait[=D]] [--cross-org] [--resume <id>] [--] <작업>`(작업은 인자를 공백으로 이은 것, 없으면 표준 입력). 작업 폴더에서 다른 계정의 `claude -p --output-format json --session-id <새 uuid> <작업>`을 자식 프로세스로 돌리고, 끝나면 Claude의 마지막 답(`result`)만 stdout에 씁니다. stderr에는 시작 줄(`ccam: agent runs as p2 (…); session <id>`), 한도에서 옮긴 줄, 끝 줄(`ccam: agent finished as p2; follow up with: ccam agent --resume <id> "…"`)만 씁니다. `--json`은 `{account, session_id, result, is_error, accounts, turns, cost_usd, duration_ms}`. 종료 코드는 claude의 것, 고를 계정이 없으면 75.
- 결정:
  - A1 계정: 부른 계정(`CCAM_PROFILE`, 없으면 이 폴더가 띄울 계정 `HereProfile`)은 고르지 않습니다. 후보는 로그인된 계정 중 `orgs.fits(부른 계정, 후보)`(같은 Claude 계정의 다른 폴더는 한도를 함께 쓰므로 제외, 같은 pool만, `cross_org`·`--cross-org`면 넓힘). 고르기는 `pick`의 `pickOnce`(잠금 + 2분 안에 고른 계정은 뒤로)라서 동시에 띄운 작업자들이 계정을 나눠 씁니다. 여유 있는 계정이 없으면 75로 끝나고(부른 계정으로 돌리지 않음: 그건 Agent 도구가 이미 하는 일), `--wait`면 reset을 기다립니다.
  - A2 권한: `-p`에는 허락을 물을 사람이 없어서 권한 모드가 없으면 편집·명령이 거절됩니다. 부른 세션의 권한 모드(`CLAUDE_CODE_SESSION_ID`로 부른 계정 폴더의 `projects/*/<id>.jsonl`을 찾아 `transcript.PermissionMode`; Bash가 cd했을 수 있어 cwd로 찾지 않음, id는 `[A-Za-z0-9_-]`만)와 effort(`CLAUDE_EFFORT`)를 `launcher.WithState`로 넘깁니다. 권한을 바꾸는 플래그와 claude 인자 전달은 두지 않습니다: 작업자는 부른 세션보다 큰 권한을 받지 않습니다(`ccam agent:*`를 허용 목록에 넣은 기본 모드 세션이 bypass 작업자를 띄우는 일을 막음). 모드를 모르면(세션 밖, 대화를 못 찾음, Claude Code가 거절할 모드) `--permission-mode default`를 명시합니다: 그러지 않으면 작업자 계정의 설정(`permissions.defaultMode`)이 부른 세션보다 큰 권한을 줄 수 있습니다(독립 검토가 찾음). 허용 규칙(`permissions.allow`)은 그대로 적용됩니다. 부른 계정은 `CCAM_PROFILE`, 없으면 `CLAUDE_CONFIG_DIR`이 가리키는 계정 폴더(ccam 밖에서 띄운 세션), 없으면 `HereProfile`입니다. 모델은 넘기지 않고 `--model`로만 줍니다(그 모델의 주간 한도도 셈).
  - A3 한도: 작업자가 한도에 걸리면(`limited`: 출력의 한도 문장, 아니면 사용량 조회) 그 작업자 대화의 한도 행을 `transcript.LastLimit`으로 읽어 `usage.SaveLimit`으로 기록합니다(CLAUDE.md의 한도 표시 규칙: Claude Code가 쓴 한도 행에서만). `-p`에서는 훅이 `sdk-cli`라 아무것도 하지 않으므로 ccam agent가 기록해야, 다음 고르기가 방금 찬 계정을 다시 고르지 않습니다. 그다음 시도하지 않은 계정(부른 계정·시도한 계정 모두와 `fits`)에서 `claude -p --resume <대화 파일> --fork-session --session-id <새 uuid> <handoff.ContinuePrompt>`로 이어 갑니다. 계정마다 한 번, 남은 계정이 없으면 마지막 출력과 75.
  - A4 늘 fork: 이어 갈 때는 history를 공유해도 `--resume <파일> --fork-session`으로 새 대화를 만듭니다. Claude Code 2.1.328은 `--session-id`를 `--resume`과 함께 쓰려면 `--fork-session`을 요구하고(바이너리: `Error: --session-id with --continue or --resume also needs --fork-session.`), 새 id를 ccam이 정해야 대화 파일 경로를 출력 해석 없이 압니다. 또 이렇게 하면 `-p`가 언제나 자기만의 새 대화라서, 같은 history 그룹의 다른 세션(부른 세션)이 같은 폴더에서 돌 때 `historyCheck`가 묻지 않습니다(`launcher.newPrint`가 `--session-id`만 있는 실행과 `--fork-session`이 붙은 실행을 새 대화로 보도록 고침; 지금은 둘 다 이어 가기로 보아 물을 터미널이 없는 작업자가 `cancelled`로 끝남).
  - A5 기록: 작업자 대화마다 `state/agent/<session id>.json`(`account`, `cwd`, `transcript`, `caller`, `at`)을 씁니다. (1) `ccam next --continue`의 `lastConversation`이 이 대화들을 건너뜁니다(`transcript.Latest`에 skip). 아니면 본 세션이 한도에 걸린 뒤에도 배경 작업자가 2분 넘게 쓰면 note 대신 작업자 대화를 이어 갑니다. (2) `--resume <id>`가 이 기록으로 대화 파일·계정·폴더를 찾아 같은 계정(여유가 있고 부른 계정이 아닐 때) 아니면 다른 계정에서 이어 갑니다(A4대로 fork). 30일 지난 기록은 쓸 때 지웁니다.
  - A6 중첩: 작업자에게 `CCAM_AGENT=1`을 주고, 이 변수가 있으면 `ccam agent`는 거절합니다. 작업자도 같은 플러그인·스킬을 읽으므로 막지 않으면 작업자가 작업자를 띄워 모든 계정으로 퍼질 수 있습니다.
  - A7 오래 걸리는 작업: Bash 도구는 앞에서 최대 10분(기본 2분)이므로 플러그인 스킬은 `run_in_background`로 띄우라고 적습니다. ccam agent는 묻지 않고, 결과를 끝에 한 번 씁니다. SIGINT도 작업자에게 넘깁니다(`launcher.Plan.PassInterrupt`; 터미널의 Ctrl+C는 그룹 전체에 가지만 Bash 도구의 중단은 ccam에만 올 수 있음). 본 세션이 auto_switch로 옮겨지면 배경 명령과 함께 작업자도 멈춥니다. 대화는 남아 있으므로 시작 줄의 id로 `ccam agent --resume <id>`가 이어 갑니다.
  - A8 환경: 작업자는 `launcher.buildEnv`의 환경(부른 세션의 `CLAUDECODE`·`CLAUDE_CODE_SESSION_ID` 등은 그대로: Claude Code는 이것으로 띄운 세션을 `CLAUDE_CODE_LAUNCHED_BY_SESSION_IDS`로 잇고, `-p`에서 물려받은 `CLAUDE_CODE_ENTRYPOINT=cli`를 `sdk-cli`로 바꿈, 2.1.328 바이너리)에 `CCAM_AGENT=1`만 더합니다. `CCAM_RELAY`는 buildEnv가 이미 뺍니다.
  - A9 이름: `agent`는 예약어가 됩니다(`config.Reserved`). 이미 `agent`라는 계정은 그대로 읽히고 `ccam run agent`·번호·단축 명령으로 띄웁니다(doctor가 알림). `ccam agents`(세션 목록)·`ccam attach`와 헷갈리지 않게 도움말에서 서로를 가리킵니다.
- 구현 계획(단계마다 커밋):
  1. launcher: `newPrint` 고침, `Plan.PassInterrupt` → 검증: relay_test의 표에 줄 추가, `go test ./internal/launcher/`, benchstat(실행 경로).
  2. transcript: `Latest`에 skip 함수 → 검증: 건너뛴 파일 다음의 대화가 나옴.
  3. cli: `agent.go`(명령, 고르기, 실행, 한도 이어 가기, 기록, `--resume`, `--json`, dry-run), `Reserved["agent"]`, `lastConversation`의 skip, 루트 도움말 → 검증: 단위 테스트(부른 세션 찾기, id 검사, 인자 만들기, 기록 정리).
  4. e2e: fakeclaude가 `--output-format json`·`--session-id`·`--resume <파일> --fork-session`을 흉내 내고 한도 행을 대화 파일에 씀 → 테스트: 부른 계정 제외, 같은 Claude 계정 제외, 권한 모드·effort 전달, 한도에서 다른 계정으로 fork 이어 가기와 한도 기록, 모두 가득이면 75, 중첩 거절, SIGTERM·SIGINT가 작업자를 멈춤, `--resume`, `next --continue`가 작업자 대화를 건너뜀, 출력 영어(`english_test`).
  5. 플러그인: SKILL.md 절("Hand work to another account"), description 트리거, plugin.json 0.4.0, marketplace 설명 → `claude plugin validate`.
  6. 문서: README.md·README.ko.md, CLAUDE.md 규칙 한 줄, 사이트(30개 언어: 기능 페이지, `commands.agent`, gen-commands, 예약어 목록).
  7. 배포: PR → CI → 병합 → 태그 v0.15.0 → 릴리스 노트 → 사이트 버전 PR.
- 구현 결과(2026-11-19): 계획대로 1-5단계. 바뀐 점: `--resume`도 기록의 계정에 여유가 있으면 그 계정에서, 아니면 `pick`처럼 골라 늘 fork합니다(A4). 한도 뒤의 다음 계정은 `fallbackTarget`의 본문을 `targetIn`(조직 규칙을 인자로)으로 나눠 함께 씁니다(`--cross-org`가 한도 뒤에도 적용). 결과 객체가 없으면 claude의 출력을 그대로 내보냅니다. 실제 2.1.328(로그인 없는 scratch 폴더)에서 `-p --output-format json --session-id <uuid> -- "<작업>"`의 대화 파일 위치와 결과 줄, 다른 설정 폴더로의 `--resume <파일> --fork-session --session-id <새 uuid>` 복사를 확인해 docs/claude-layout.md의 "Print-mode agents"에 적었습니다.
- 테스트: transcript `TestLatestSkipsSessionsWithoutAConversation`의 skip 줄, launcher `TestHistoryQuestionArgs`(새 줄 4개), cli `TestSessionID`·`TestAgentResult`, e2e `TestAgentRunsAsAnotherAccount`(부른 계정·같은 Claude 계정·다른 조직 제외, `--cross-org`, 분산, `--json`, 표준 입력 작업, `CCAM_AGENT`, relay 변수 없음, dry-run), `TestAgentCarriesTheSessionModeAndEffort`(하위 폴더에서 id로 찾기, `../` id 거절, 중첩 거절), `TestAgentGoesOnAtTheLimit`(한도 기록, fork 인자와 첫 메시지, 복사본, `--resume`, 모두 가득이면 75), `TestNextContinueLeavesAgentConversationsOut`(skip을 빼면 실패함을 확인), `TestAgentEndsWithCcam`(Unix: SIGINT·SIGTERM에 작업자가 끝남). fakeclaude는 `--session-id`가 있는 `-p --output-format json`을 흉내 냅니다(testdata/fakeclaude/print.go).
- 독립 검토 뒤(2026-11-19): (1) 모드를 모르면 `--permission-mode default`를 명시(위 A2). (2) 결과 없이 0으로 끝난 실행은 1. (3) 부른 세션의 모드를 `transcript.LastPermissionMode`로 찾습니다: `PermissionMode`는 끝 1 MiB만 읽는데, 이 기계의 큰 대화 9개 중 4개는 마지막 모드 행이 그보다 앞에 있었습니다(모드 행 사이가 최대 4-80 MB, 긴 턴 하나가 프롬프트 뒤로 그만큼 이어짐). 이 대화들에서 새 함수는 0.7초 안에 `bypassPermissions`를 찾았습니다. 끝에서부터 1 MiB씩 거꾸로 읽고, 16 MiB보다 긴 행(도구 출력)은 잇지 않습니다. 세션 안에서 모드를 끝내 모르면 stderr에 알립니다. relay의 hop은 시작 인자가 바탕이라 `PermissionMode` 그대로 둡니다. (4) 실제 2.1.328이 `-p --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort xhigh`를 받아들이고 프롬프트 행에 `bypassPermissions`를 남김을 확인했습니다.
- 남김: 로그인된 계정으로는 돌려 보지 않았습니다(실제 ~/.local/share/ccam을 건드리지 않는 규칙). 실제 한도에서 `-p`의 결과 줄과 작업자 대화의 한도 행, 플러그인 스킬이 실제로 `run_in_background`로 띄우는지는 fakeclaude로만 확인했습니다. docs/manual-qa.md의 "다른 계정의 작업자"에 적었습니다.

## 2026-12-04: 계획을 다른 계정에서 실행하는 스킬과 에이전트 패널

- 소유자 요청: `superpowers:subagent-driven-development`(superpowers 7.0.2, MIT)처럼 계획을 작업 단위로 나눠 실행하되 작업자와 검토자를 `ccam agent`로 다른 계정에서 돌리기. 그러면 일을 넘긴 뒤 어느 계정이 무엇을 하는지 보이지 않으므로(`ccam agent`는 백그라운드 Bash로 돌고 계정 이름은 그 출력 파일의 `ccam:` 줄에만 있음) 이 세션이 띄운 `ccam agent`마다 계정·작업·상태·경과를 패널로 보여 주기. 설계는 docs/superpowers/specs/2026-12-04-ccam-agent-skill-and-pane-design.md.
- 소유자가 고른 것: 패널 범위는 A, 이 세션이 띄운 `ccam agent`만. 데이터 경로는 접근 1, ccam이 기록을 늘리고 `--list` 명령을 추가(mod가 Bash 출력을 해석하는 2는 출력 문구가 바뀌면 깨지고, `state/agent/*.json`을 직접 읽는 3은 경로 규칙을 mod에 한 번 더 만들어야 하며 작업·상태를 알려면 결국 Go 변경이 필요해 버림).
- 추가:
  - 기록(`state/agent/<세션 id>.json`)에 `title`(작업의 첫 줄, 80자), `caller_session`(부른 `CLAUDE_CODE_SESSION_ID`), `state`·`moved_to`, `ended`를 더했습니다. 실행 중인지는 기록이 아니라 `<세션 id>.lock` 파일 잠금으로 압니다: 실행 중이면 `ccam agent`가 잠금을 쥐고, 기록이 끝나지 않았는데 잠금이 풀려 있으면(강제 종료) `stopped`입니다. 없는 잠금 파일을 시험하면 만들게 되므로 `--list`는 파일이 없으면 시험하지 않고 `stopped`로 보며, 아무것도 쓰지 않습니다.
  - `ccam agent --list [--session <id>]... [--json]`: 상태는 `running`·`waiting`·`done`·`failed`·`moved`·`stopped`. 기본 범위는 최근 24시간에 시작했거나 아직 실행 중인 것, `--session`(여러 번 가능)은 그 세션이 띄운 것만 기간 없이. 한도에서 이어 간 실행은 두 줄(`moved`에 `→ <계정>`, 이어 가는 실행은 따로)입니다. JSON 키는 `session_id, account, caller, caller_session, title, cwd, state, moved_to, started_at, ended_at`.
  - 스킬 `/ccam:agent-driven-development`(`ccam` 플러그인 0.5.0): 계획의 작업, 작업 검토, 마지막 검토를 `ccam agent`로 돌리고 고칠 때는 같은 에이전트 대화를 `--resume`으로 이어 갑니다. 방이 없으면(종료 코드 75) 그 작업만 이 세션의 하위 에이전트로 대신합니다.
  - mod 플러그인 `ccam-agents` 0.1.0: 패널 `ccam agents`, 상태 줄 `ccam: <n> agent(s) running`, 명령 `/ccam-agents`. `ccam agent --list --session … --json`을 2초마다 부릅니다. 첫 에이전트에서 한 번 저절로 열리며 부르지 않은 패널은 144열 이상에서만 자리를 잡고, `/ccam-agents`는 어느 너비에서나 엽니다.
  - 문서: 사이트의 docs/install(Agents pane 절)과 features/agent, README.md·README.ko.md의 플러그인 줄.
- 내가 정한 것(소유자가 고칠 수 있음):
  - mod는 별도 플러그인 `ccam-agents`로 두고 스킬은 기존 `ccam` 플러그인에 넣습니다.
  - 사이트의 바뀐 두 페이지(docs/install, features/agent)는 29개 언어 모두로 옮깁니다. 처음에는 영어·한국어만 하려 했으나, 영어 쪽에 제목·코드 블록·링크가 늘면 다른 언어 번역과의 구조 차이로 CI의 `i18n-check`와 `check-links`가 실패하고(오래된 sourceHash만 경고), 이 저장소는 언제나 같은 변경에서 모든 언어를 옮겨 왔기 때문입니다.
  - 실행 중 판단은 파일 잠금, 조회 주기는 2초(ccam이 `--list`를 모르는 옛 버전이면 패널이 `This needs a newer ccam: run ccam update.`를 보이고 60초마다 다시 봄).
  - 한도 뒤 기다림은 `waiting` 상태, 한도 뒤 이어 간 실행은 두 줄.
  - mod는 프로세스 안에서 본 세션 id를 모아 함께 조회합니다. 프로세스가 바뀌는 relay·auto_switch 이동의 에이전트는 다루지 않습니다.
  - 릴리스는 하지 않습니다(옛 ccam에서는 패널이 `ccam update`를 안내).
  - 제목은 작업의 첫 줄 80자, `--list` 기본 범위는 24시간, 스킬 작업 폴더 이름은 `.ccam/add/`.
- 남김: 릴리스와 태그, 대시보드의 Agents 탭에 `ccam agent` 실행을 넣는 것(패널은 이 세션의 것만 보이는 범위 A), relay·auto_switch로 프로세스가 바뀐 세션의 에이전트 표시. 패널은 Claude Code 2.1.336에서만 확인했습니다.

## 2026-12-05: 상태 줄 사용량 막대와 에이전트 패널의 트리

- 소유자 요청: v0.17.0의 `ccam-agents` 패널이 돌아가기는 하지만 메인 세션과 하위 에이전트가 서로 어떻게 이어져 있는지 보이지 않으니, 옆 패널에서 연결을 아름답게 보여 주기. 또 상태 줄이 계정의 퍼센트만 보여 직관적이지 않으니 5시간·주간·Fable 사용량을 막대와 리셋까지 남은 시간으로 보여 주기. 설계는 docs/superpowers/specs/2026-12-05-agents-flow-pane-and-usage-bars-design.md, 계획은 docs/superpowers/plans/2026-12-05-agents-flow-pane-and-usage-bars.md.
- 소유자가 고른 것: B(`ccam agent` 실행과 Claude Code 자체 하위 에이전트(Agent 도구)를 한 트리에), 배치 1(행마다 시간 막대가 붙은 트리; 레인 타임라인과 카드는 버림).
- 추가:
  - 기록과 `ccam agent --list --json`에 `follows`(이 실행이 이어 가는 실행의 세션 id: 한도에서 옮겨 온 실행, 또는 `--resume`이 가리킨 실행; 첫 실행은 빈 값. JSON에서는 `moved_to` 다음에 늘 있음). 패널이 이어 간 실행을 이어받은 실행 아래에 그리는 데 씁니다.
  - `usage.Saved`: 계정에 ccam이 저장해 둔 사용량(`<이름>.json`·`<이름>.claude.json` 중 새것에 한도 행을 덮은 것)을 조회 없이 읽습니다. 상태 줄의 Fable이 이것을 씁니다(네트워크 호출 없음, 상태 줄 저장값 `<이름>.statusline.json`은 모델 창이 없어 읽지 않음).
  - `ccam statusline`의 막대 행: `[계정] 모델  5h <막대> N% ↻남은시간  7d …  Fable …`. 막대는 8칸, 8분의 1 칸 단위(`█▉▊…░`), 70% 미만 초록·90% 미만 노랑·90% 이상 빨강(`hintAt`과 같은 90), `NO_COLOR`면 색 없음. Fable은 저장값의 마지막 조회가 1시간보다 오래되면 어둡게 표시하되 한도 행이 100%로 잡아 둔 값은 그대로 둡니다. `--wrap`과 힌트를 띄우는 조건은 그대로이고, 힌트는 행 아래 둘째 줄에 둡니다(아래 리뷰 뒤 결정). 예: `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`.
  - `ccam-agents` 플러그인 0.2.0 패널: 머리줄(메인 세션과 `ccam agent`가 이름을 알려 주면 그 계정, working/idle, 상태별 개수), `ccam agent`와 Claude Code 하위 에이전트를 시작 순서대로 한 트리에, 이어 간 실행은 이어받은 실행 아래(옮겨 간 실행에 `↪`, 이어 가는 실행은 `after limit`과 새 계정, `--resume`은 `↻`), 상태 글리프(스피너·✓·✗·■·↪), 넓은 패널에서 축이 있는 시간 막대, 가장 오래된 끝난 실행은 `… <n> earlier finished`로 접기, 상태 항목은 두 종류를 함께 셈, 두 종류 중 처음 실행에서 한 번 저절로 열림(144열 하한은 그대로), 하위 에이전트 행은 Claude Code 프로세스 동안 남음(`/clear`는 유지).
  - 문서: 사이트의 features/usage(예시 행과 막대 설명, 수집기 4·5단계), docs/install(Agents pane), features/agent(`follows`), usage-statusline 도식, docs/quick-start와 guides/multiple-claude-code-accounts의 예시 행, 홈 화면 데모(UsageBoard.tsx와 `.cc-status`의 `white-space`), docs/manual-qa.md(상태 줄 항목과 패널 smoke test 항목), README.md·README.ko.md.
- 내가 정한 것(소유자가 고칠 수 있음; 설계의 "My calls"):
  - 상태 줄 막대는 mod가 아니라 ccam의 `ccam statusline`(Go)이 그립니다. mod가 설치되지 않은 사용자도 막대를 봅니다.
  - 기록에 필드 하나(`follows`)를 더해 한도 뒤 이어 간 실행과 `--resume`을 이어받은 실행의 연속으로 그립니다.
  - 바뀐 사이트 페이지는 같은 변경에서 다른 29개 언어로도 옮깁니다(CI의 `pnpm check`가 언어 사이의 구조 차이를 오류로 보기 때문).
  - 계획의 Rulings: `turn.abort`는 이벤트가 아니라 `$`의 호출이라 메인 세션의 구간은 `turn.complete`에서 끝남(중단된 턴에도 옴); 팀원(`isTeammate`)과 워크플로 에이전트(`workflow`)는 행을 만들지 않음(`$.agent.list()`가 워크플로 에이전트를 싣지 않아 조정 때 바로 끝나 버리고, 팀원은 끝나지 않고 턴 사이에 쉼); 네이티브 재개는 `agentId`를 유지하므로 행 키는 `<agentId>#<n>`; 조정은 `$.agent.list()`에서 없음·`killed`→`stopped`, `failed`→`failed`, `completed`→`done`, 나머지는 실행 중으로 두고 뒤늦은 `agent.report`가 상태를 덮되 끝 시각은 유지; 옮겨 간 행은 옛 `→ <계정>` 접미사를 버리고 이어 가는 행이 새 계정을 가짐; 상태 줄은 한 줄(Claude Code가 너비를 주지 않음); `NO_COLOR`에서도 오래된 Fable의 어둡게 표시는 유지(`NO_COLOR`는 색조에 대한 것이고, 어둡게를 없애면 오래된 값이 새 값처럼 보임).
- 성능: `BenchmarkStatusline`(`go test -run '^$' -bench BenchmarkStatusline -count 10 ./internal/cli/`, 프로세스 안) 249.6 µs → 324.5 µs(+30%). 늘어난 약 75 µs는 계정의 저장된 사용량을 읽는 값입니다(파일 최대 3개, 네트워크 없음). benchstat 표는 상태 줄 커밋 메시지에 있습니다.
- 브랜치 전체 리뷰 뒤 결정: 다음 계정 힌트(`→ ccam next --auto --continue`)는 행 끝이 아니라 행 아래 둘째 줄에 씁니다. 막대로 행이 약 114칸이 되어, 힌트가 가장 필요한 90% 이상일 때 좁은 터미널에서 힌트부터 잘렸기 때문입니다. 힌트가 없을 때의 출력은 한 줄 그대로입니다. 패널의 시간 축은 저장된 모든 턴(최대 200개)이 아니라 보이는 행 중 가장 이른 시작부터이고(보이는 행이 없을 때만 턴을 씀), 끝난 막대의 길이는 실제 시작부터 8분의 1 칸 단위로 잽니다.
- 남김: 설계의 Non-goals: 레인 타임라인·카드, 다른 세션이나 프로세스가 바뀐 세션의 에이전트, `ccam agent`를 그것을 띄운 Claude Code 하위 에이전트 아래에 붙이는 것(루트 아래에 둠), `--wrap`의 막대, mod가 그리는 상태 줄(`StatusLine` 렌더 훅), 패널의 동작(중지·재개·대화 열기), 세션이 끝난 뒤 하위 에이전트 실행 보존. 릴리스·태그·버전 올림은 하지 않았습니다. mod를 실제 Claude Code 세션에서 돌려 본 확인(smoke test)은 아직 하지 않았습니다. 패널은 fake 호스트의 단위 테스트와 `claude plugin validate`·`claude plugin test`로만 확인했습니다.

## 2026-12-13: 계정 우선순위(use_priority, priority)

- 소유자 요청: 먼저 쓸 계정의 우선순위를 숫자로 정하고, 숫자가 낮을수록 먼저 쓰며, 같은 숫자끼리는 기존 규칙으로 고르기. 대시보드에서 고치고 기능을 켜고 끌 수 있게.
- 소유자가 고른 것: 우선순위가 `auto_max_usage`보다 먼저(계정은 100%가 될 때까지 쓰고, `auto_max_usage`와 전략은 같은 우선순위 안에서만), 우선순위가 없는 계정은 있는 계정 모두의 뒤, 그냥 `ccam next`의 차례도 우선순위 순서, 설정은 대시보드 TUI(`p` 우선순위, `P` 켜고 끄기).
- 구현: `config.toml` 맨 위 `use_priority`(기본 끔)와 계정의 `priority`(1 이상, 0·없음은 우선순위 없음, 음수는 Load가 거부). `Config.PriorityOf`는 꺼져 있으면 0. `usage.Account`·`Report.Priority`를 `usageAccounts`가 채우고, `Policy.Choose`는 고를 수 있는 계정(사용량을 알고 100% 미만) 중 가장 낮은 번호만 남긴 뒤(`ranked`) 기존 pool·전략을 씁니다. 따라서 auto_switch·pick·agent·--fallback·대시보드 n·`ccam usage` 끝줄이 모두 같은 규칙을 따릅니다. `Why`는 우선순위가 고른 경우 `priority N; …`을 앞에 붙이고, `ccam usage` 끝줄은 그때 "Most headroom" 대신 이유를 씁니다. `next.Rotate`는 (우선순위, slot) 순서로 돌고, `--fallback`의 사용량 모르는 계정도 같은 순서. 대시보드는 켜져 있을 때 `Prio` 열과 탭 줄의 `priority on`을 보이고, n은 열어 둔 사용량의 우선순위를 지금 설정으로 덮어 씁니다.
- 내가 정한 것: 2분 안에 고른 계정을 뒤로 보내는 spread는 우선순위보다 먼저 둡니다(병렬 작업자 분산이 목적). 실행 경로(`ccam <이름>`)는 바뀌지 않아 벤치마크는 돌리지 않았습니다.

## 2026-12-13: herdr 세션 복원과 사이드바 계정 표시 (`ccam-herdr` 플러그인)

- 소유자 요청: herdr(코딩 에이전트용 터미널 멀티플렉서) 안에서 ccam 계정 여러 개를 pane마다 돌리는데, herdr 서버를 재시작하면 pane이 `claude --resume <id>`로 다시 열려 `CLAUDE_CONFIG_DIR`이 없는 `~/.claude`로 가고(대화는 ccam 계정 폴더에 있음), 사이드바에는 모든 pane이 `claude`로만 보임. 설계는 docs/superpowers/specs/2026-12-13-herdr-restore-and-account-label-design.md, 계획은 docs/superpowers/plans/2026-12-14-herdr-restore-and-account-label.md.
- 소유자가 고른 것: 범위는 세션 복원과 사이드바 계정 표시(사용량 표시는 넣지 않음), 복원된 세션의 권한 모드와 effort는 세션이 쓰던 그대로, 알리는 방법은 Claude Code 훅, 훅을 둘 곳은 별도 플러그인 `ccam-herdr`, 복원의 충실도는 relay 이동과 같게(시작 인자를 읽어 `hopArgs`).
- 구현:
  - `ccam hook herdr`(`internal/cli/herdr.go`): herdr pane 안(`HERDR_ENV=1`, `HERDR_PANE_ID`, `HERDR_BIN_PATH`)의, ccam이 띄운 계정의, 사람이 쓰는 세션(무인 세션·`CCAM_AGENT`·하위 에이전트 제외)에서만 `$HERDR_BIN_PATH`로 두 가지를 알립니다. `pane report-metadata … --agent claude --display-agent "claude · <계정>"`(표시 이름, 늘), `pane report-agent-session … -- ccam run <계정> --resume <세션 id> <인자>`(복원 명령, 대화 파일이 이 계정의 이 세션 것일 때만). source는 `ccam`, `--seq`는 나노초 시각, 호출마다 제한 시간 2초, 실패는 모두 무시하고 출력 없이 0으로 끝납니다. herdr의 상태 판단 권한(`pane report-agent`)은 잡지 않습니다.
  - 복원 인자는 relay hop과 같은 규칙(`launcher.HopArgs`, `AllowsBypass`를 내보냄): 시작 때 준 플래그 중 resume이 되살리지 않는 것, 권한 모드(`default`도 명시)와 effort. bypass는 세션이 bypass로 시작했거나 허락받았을 때만 실립니다.
  - 시작 인자는 훅 환경의 `CLAUDE_PID` 프로세스의 argv에서 읽되, 그 프로세스가 훅의 조상일 때만(`session.IsAncestor`, 훅은 셸을 거치므로 부모를 16단계까지 거슬러 올라감) 읽습니다(`session.Args`: darwin `kern.procargs2`, linux `/proc/<pid>/cmdline`, Windows는 읽지 않아 모드와 effort만 싣고 bypass는 싣지 않음). ccam이 넣은 `--mcp-config`는 뺍니다. `CLAUDE_PID`가 환경 변수라 꾸밀 수 있어도 조상의 argv는 훅 입력·환경 변수·대화 파일을 고쳐서는 바꿀 수 없으므로, 세션 안의 명령이 이것들을 꾸며도 bypass를 얻지 못합니다(프로세스가 자기 argv 메모리를 고쳐 쓰는 것까지 막는 것은 아님).
  - herdr의 규칙(작은따옴표·제어 문자 없음, 64개·8 KiB 이하)을 어기면 시작 플래그를 빼고 모드·effort만 붙여 다시 만들고, 그래도 어기면 복원 명령은 알리지 않습니다(표시 이름은 그대로).
  - 플러그인 `plugins/ccam-herdr`(0.1.0): `SessionStart`(matcher 없음)와 `Stop`이 `ccam hook herdr`를 부름. `.claude-plugin/marketplace.json`에 항목을 더했고 기존 `ccam` 플러그인(0.5.0)은 그대로입니다. 설치는 `/plugin install ccam-herdr --marketplace jhyunwoo/ccam`.
  - 문서: 사이트 `guides/herdr`("Using herdr with ccam", 모든 언어), README.md·README.ko.md의 플러그인 문단, docs/claude-layout.md의 "The SessionStart and Stop hooks"와 argv 항목, docs/manual-qa.md의 herdr 항목, CLAUDE.md 규칙 한 줄.
- 내가 정한 것(소유자가 고칠 수 있음):
  - 알리는 시점과 재시도: `SessionStart`(모든 source)와 `Stop`. 턴마다 다시 알리는 것이 재시도 장치이고 배경 재시도는 두지 않습니다. Claude가 끝났던 pane에서 다시 띄우면 표시 이름이 첫 턴 뒤에 보이는 것도 받아들입니다(herdr가 앞 Claude의 종료를 기록해 두면 `--agent claude` 표시 이름 알림을 버림). 고치려면 훅이 배경 프로세스를 남겨 몇 초 동안 다시 알려야 하는데 이득에 비해 장치가 크고, `--agent` 조건을 빼면 그 pane의 다음 에이전트(예: codex)에 `claude · work`가 남습니다.
  - 복원 명령은 `ccam <이름>`이 아니라 `ccam run <이름> --resume <id>`(이름이 하위 명령과 겹치는 옛 계정도 열림).
  - 표시 이름은 `claude · <이름>`(터미널 제목과 같은 형식), 사용자 정의 토큰은 두지 않습니다. herdr와는 소켓이 아니라 CLI(`HERDR_BIN_PATH`)로 말합니다. 켜고 끄는 설정은 없고 플러그인을 설치하는 것이 켜는 것입니다.
  - Windows는 빼지 않되(herdr의 Windows 지원도 베타) 모드·effort만 싣습니다.
  - 받아들인 한계(문서에 적음): 첫 턴이 끝나기 전, `/clear` 직후(앞 대화의 복원 명령이 남음), `--resume`으로 연 뒤 첫 턴 전(herdr가 아직 Claude를 알아보지 못해 거절될 수 있음), `claude -w` 세션(대화가 worktree 폴더의 프로젝트에 저장됨).
  - `ccam-herdr` 0.1.0, plugin.json과 marketplace.json의 description은 ccam 0.20.0 이상이 필요하다고 적습니다(v0.19.0까지는 `ccam hook herdr`를 몰라 훅 오류가 남). 이 기능과 `ccam agent --pane`은 v0.20.0으로 나갔습니다.
  - herdr의 문서(socket-api: custom agent는 `pane.report_agent`로 pane을 먼저 잡아야 함)와 코드(`can_record_reported_resume`: 상태를 보고하는 다른 보고자가 없고 herdr가 화면에서 `claude`를 보고 있고 기록된 종료가 없으면 명령을 받음)가 다릅니다. herdr 자신의 Claude 연동이 쓰는 경로인 코드 쪽에 기대고, herdr가 막으면 복원만 조용히 빠지고 표시 이름은 남습니다.
- 훅 입력 확인(세션을 돌리지 않고 문서와 설치된 2.1.346 바이너리를 읽기만 함): Stop은 `permission_mode`와 `effort.level`이 문서에 있고, SessionStart는 둘 다 문서의 입력에 없습니다. `CLAUDE_PID`는 문서(env-vars)상 모든 훅 명령의 환경에 있고(2.1.214부터) `CLAUDE_EFFORT`도 그렇습니다. 바이너리는 바이트코드라 훅 환경을 만드는 곳을 읽을 수 없어 실제 입력으로는 확인하지 못했고, 없을 때를 위한 대신 쓸 값(모드는 대화 파일, effort는 `CLAUDE_EFFORT`, 시작 인자·bypass는 없음)이 이미 훅에 들어 있습니다. 확인하지 못한 것은 docs/claude-layout.md와 docs/manual-qa.md에 남겼습니다. macOS는 Claude Code 프로세스가 전체 argv를 유지함을 2.1.346에서 확인했고, Linux의 `/proc/<pid>/cmdline`은 미확인(바뀌어 있으면 복원이 시작 플래그와 bypass만 잃음).
- 성능: 실행 경로(`ccam <이름>`)는 바뀌지 않아 benchstat은 돌리지 않았습니다. `ccam hook herdr`는 hyperfine(macOS, 50회)으로 herdr 안 8.3 ms ± 1.4 ms(가짜 herdr, 호출 둘), herdr 밖 4.5 ms ± 2.1 ms(`env` 자체 시작 1.7 ms 포함)입니다.
- 남김: herdr를 실제로 돌려 본 확인은 docs/manual-qa.md의 herdr 항목으로 남겼습니다(herdr 문서와 코드의 차이, 복원 명령이 실제로 쓰이는지 포함). `ccam doctor`가 herdr의 훅 폴더를 아는 것, 알림이 거절됐을 때 배경에서 다시 시도하는 것, `herdr agent start --kind claude`(셸에 `claude`를 그대로 입력하므로 ccam을 거치지 않음), 사이드바의 사용량 표시는 하지 않았습니다. 릴리스·태그·버전 올림도 하지 않았습니다.

## 2026-12-14: GitHub Actions 삭제, 검사·릴리스·배포를 로컬로

- 소유자 요청: 업로드(push 뒤 CI·배포)가 너무 오래 걸리니 GitHub Actions를 모두 지우고 CI/CD를 로컬에서 하기.
- 원인: 사이트 워크플로의 Playwright 브라우저 테스트가 약 43분(빌드 1분, 검사 30초, 배포 40초), 이어서 Lighthouse 4분.
- `.github/workflows/`(ci, release, install, site)를 지우고 스크립트 셋으로 바꿨습니다.
  - `scripts/ci.sh`: `go vet`(이 컴퓨터, `GOOS=linux`, `GOOS=windows`), `go test -race ./...`, `golangci-lint run`, `scripts/perf-check.sh`.
  - `scripts/release.sh vX.Y.Z [노트.md]`: main이 깨끗하고 origin/main과 같을 때만. ci.sh, 태그 push, 태그를 꺼낸 임시 worktree에서 `goreleaser release --clean`(토큰은 `gh auth token`, 노트는 `--release-header`), 그다음 `curl ccam.dev/install.sh | sh`를 임시 HOME에 설치해 버전과 도움말의 한글 없음을 확인.
  - `scripts/site.sh`: `pnpm install --frozen-lockfile`, build, check, 단위 테스트, `wrangler deploy`(사이트와 www 리다이렉트), IndexNow. 배포는 main이 깨끗하고 push된 상태에서만. `--full`이 브라우저 테스트와 Lighthouse를, `--no-deploy`가 검사만.
- 잃은 것: 우분투 22.04·24.04, 데비안·알파인·페도라·아치 컨테이너, windows-latest의 테스트(이제 Linux·Windows는 vet로 빌드만 확인, Windows는 WSL에서 `scripts/windows-test.sh`), arm64 Linux와 Intel macOS·PowerShell·.deb 설치 확인, PR 미리보기(`wrangler versions upload`), lychee 외부 링크 검사(실패시키지 않던 것), PR의 benchstat 비교(실행 경로를 바꿀 때 `scripts/bench-compare.sh`는 그대로).
- 내가 정한 것: 브라우저 테스트와 Lighthouse는 기본에서 빼고 `--full`로(느린 원인이 그것). push 때 자동으로 도는 git 훅은 두지 않았습니다(push마다 race 테스트 몇 분). 저장소 secret(`CLOUDFLARE_API_TOKEN`, `CLOUDFLARE_ACCOUNT_ID`)은 소유자 요청으로 같은 날 지웠고(저장소에 secret·variable이 남지 않음), 로컬 배포는 `wrangler login`의 OAuth를 씁니다. `INDEXNOW_KEY`는 GitHub secret에도 없었으므로 잃은 것은 없습니다.

## 2026-12-14: `ccam agent --pane`, herdr pane에서 도는 작업자

- 소유자 요청: herdr 안의 Claude Code가 ccam 스킬로 일부 작업을 다른 계정에 맡길 때, 작업자가 보이지 않는 백그라운드 `claude -p`라 무엇을 하는지 볼 수도, 권한 질문에 답할 수도 없음. 작업자를 옆 pane의 대화형 Claude Code로 띄우게. 설계는 docs/superpowers/specs/2026-12-14-ccam-agent-herdr-pane-design.md, 계획은 docs/superpowers/plans/2026-12-14-ccam-agent-herdr-pane.md.
- 소유자가 정한 것:
  - ccam 스킬이 herdr 안에서 작업자를 보이는 대화형 pane으로 띄운다(백그라운드 `-p` 대신).
  - pane은 ccam이 직접 연다. pane 작업자도 `ccam agent`의 권한·표시·기록·한도 규칙을 그대로 받는다.
  - pane 작업자의 계정 후보에 지금 계정도 넣는다.
  - 작업자가 답하면 ccam이 그 Claude Code를 끝내고 pane은 남긴다. 후속 지시는 같은 pane에서 대화를 다시 연다.
  - 작업자의 일에 관한 질문은 사용자가 아니라 부르는 쪽 Claude가 답한다. 사용자는 권한 질문에만 답한다.
  - herdr 안에서 Claude Code를 pane으로 띄우는 요청은 스킬 규칙으로 ccam을 거치게 한다.
- 구현:
  - `ccam agent --pane [--resume <id>]`(`internal/cli/agent.go`, 새 `internal/cli/agentpane.go`): `herdr pane split --no-focus`로 부른 pane 옆을 열고(세션의 열린 작업자 pane이 없으면 부른 pane의 오른쪽, 있으면 가장 최근 작업자 pane의 아래), 새 pane의 셸에 `ccam agent --in-pane <세션 id>`만 입력합니다. 작업 내용과 claude 인자는 기록 옆 파일로 넘겨 셸을 거치지 않습니다. `--in-pane`은 도움말에 나오지 않는 내부 입구로, 기록이 `starting`이고 60초 안이고 `CCAM_AGENT`가 없을 때 한 번만 돌며, claude를 자식 프로세스로 띄우고(`launcher.Plan.Run`, `OnStart`로 PID를 기록에 적음) 부른 `ccam agent`의 잠금이 풀리면 claude에 TERM을 보내 `stopped`로 합니다. 사이드바 이름은 `herdr pane report-metadata … --source ccam-agent --display-agent "claude · <계정> · agent"`(herdr가 claude를 알아본 뒤)이고 상태 판단 권한(`report-agent`)은 잡지 않습니다.
  - 작업자는 `--disallowedTools=AskUserQuestion`(한 인자 형식)으로 돌아 일에 관한 질문을 답에 담습니다. 권한 모드와 effort는 지금 `ccam agent`와 같고 `CCAM_AGENT=1`을 받습니다.
  - 기다리기: `herdr agent wait`로 `idle`·`done`·`blocked`를 보고, 턴 끝은 대화 파일로 한 번 더 확인합니다(`transcript.Digest`의 `Answer`, `Unanswered`, 새 `Interrupted`: 사용자가 Esc로 끊은 뒤에는 다음 답까지 기다림, 한도 행이 있는 턴도 끝). 포크한 대화(`--resume`, 한도 이동)는 복사된 앞 대화의 답을 이번 턴의 답으로 읽지 않도록, 이번 실행의 프롬프트가 들어온 뒤에야 답을 셉니다(`priorPrompts`). `blocked`가 되면 `herdr notification show`("ccam: agent on <계정> needs you", 소리 `request`)와 stderr 한 줄. 턴이 끝나면 한도 확인과 기록을 먼저 하고 claude에 TERM을 보내 끝내며, pane에는 `ccam: agent done as <계정>; session <id>`와 마지막 답이 남습니다.
  - 계정: 후보에 부른 계정을 더하되(같은 Claude 계정의 다른 폴더는 그대로 뺌, `--cross-org` 규칙도 그대로) 고르는 기준은 `ccam pick`과 같습니다. 부른 계정이 골리면 stderr가 `(this session's account)`라고 합니다. 한도에 걸리면 같은 pane에서 다음 계정으로 잇고(앞 기록 `moved`), `--resume`은 앞 pane이 열려 있고 그 pane의 입구가 끝났으면 그 pane에서, 아니면 새 pane에서 엽니다.
  - 기록(`agentRecord`)에 `pane`, `pid`, `claude_pid`와 상태 `starting`. `--json`에 `pane`, `ccam agent --list`(사람이 읽는 출력과 `--json`)에 pane. ccam-agents 플러그인은 `starting`을 실행 중으로 셉니다(0.2.1).
  - 실패: 입구가 뜨지 않으면(셸이 안 뜸, PATH에 `ccam`이 없음, 30초) pane을 닫고 같은 작업을 백그라운드로 돌립니다. 입구는 떴는데 herdr가 15초 안에 claude를 알아보지 못하면 claude를 멈추고 pane을 닫고 `failed`로 1로 끝납니다. herdr 밖에서는 2로 끝나고(`--list`와 함께 써도 오류), Windows에서는 백그라운드로 돌고 한 줄을 냅니다.
  - 스킬(플러그인 `ccam` 0.6.0): ccam 스킬이 herdr 안(`HERDR_ENV=1`)에서 `--pane`을 쓰고(권한 질문에 `herdr agent send-keys`·`agent prompt`·`pane run`으로 대신 답하지 않음, 끝나면 `herdr pane close`, 옛 ccam이 "unknown flag"를 내면 `--pane` 없이 다시), 새 절 "Claude Code in a herdr pane"이 herdr의 `agent start --kind claude`·`pane run claude` 대신 일이 있으면 `ccam agent --pane`, 빈 Claude Code면 `ccam $(ccam pick)`을 쓰게 합니다. `/ccam:agent-driven-development`는 모든 dispatch와 `--resume`에 `--pane`을 붙이고 원장에 pane을 적고 구현자·리뷰어 pane을 닫으며, 세 프롬프트 템플릿에 "Do not ask the user; put any question in your report."를 더했습니다. `ccam-agents` 플러그인은 0.2.1.
  - 문서: 사이트 `features/agent`의 "In herdr" 절과 `guides/herdr`(모든 언어), README.md·README.ko.md, `ccam agent` 도움말 첫 문단에 `--pane` 예외, CLAUDE.md의 `ccam agent` 규칙 줄과 exec 예외 줄, docs/manual-qa.md의 "herdr에서 `ccam agent --pane`".
- 내가 정한 것(소유자가 고칠 수 있음):
  - 동작 방식
    - `--pane`은 턴이 끝날 때까지 기다리고 지금과 같은 JSON을 냅니다. 처음 제안(pane을 열고 바로 돌아옴)에서 바꿨습니다. 리뷰어 템플릿과 한도 처리를 스킬로 옮기지 않아도 되고, 답을 화면이 아니라 대화 파일에서 읽어 정확합니다.
    - 답은 대화 파일에서 읽고, 턴 끝은 herdr 상태와 대화 파일을 함께 보고 정합니다.
    - 작업 내용은 기록 옆 파일로 넘기고 셸에는 `ccam agent --in-pane <id>`만 넣습니다. 이 입구는 한 번만, 60초 안에, 작업자 밖에서만 돕니다.
  - pane 다루기
    - 작업자 pane은 오른쪽 한 열에 쌓습니다. 작업이 끝나도 ccam은 닫지 않고 스킬이 닫습니다. ccam은 자기가 연 pane만 다루고, 사용자의 pane에는 아무것도 입력하지 않습니다.
    - 한도 이동은 같은 pane에서 합니다.
    - 부모가 멈추면 작업자도 멈추고 pane은 남깁니다.
  - 감시와 Windows
    - 내부 입구는 exec하지 않고 claude를 자식으로 띄워 부모를 지켜봅니다. 부모가 잡을 수 없는 신호로 죽어도 작업자가 남지 않게 하려는 것입니다. CLAUDE.md의 exec 규칙에 예외를 하나 더했습니다.
    - 사용자가 작업자를 끊으면(Esc, Ctrl+C) 턴이 끝난 것으로 보지 않고 다음 답을 기다립니다.
    - Windows에서 `--pane`은 백그라운드로 돕니다. Windows에서는 대화형 claude를 끝낼 방법이 강제 종료뿐이고 이 저장소는 그것을 피해 왔으며(auto_switch는 Windows에서 무시, relay는 `/exit`를 기다림), herdr의 Windows 지원도 베타입니다.
  - 실패
    - 작업자가 뜨기 전에 실패하면 백그라운드로 돌리고(작업자 claude가 뜨지 않았으므로 두 번 돌지 않음), 뜬 뒤에 herdr가 알아보지 못하면 실패로 끝냅니다.
    - 셸이 PATH의 `ccam`을 찾는다고 가정하고 부모와 같은 바이너리인지는 보지 않습니다. 부모의 절대 경로를 넣으면 셸마다 따옴표 규칙이 달라집니다.
  - 표시와 범위
    - 표시 이름은 `claude · <계정> · agent`, source는 `ccam-agent`입니다. `ccam-herdr` 훅은 `CCAM_AGENT`가 있으면 아무것도 알리지 않으므로 겹치지 않습니다. 작업자 pane은 herdr 복원 대상이 아닙니다.
    - 지금 계정 포함은 `--pane`에만 적용합니다. 백그라운드 `ccam agent`는 지금처럼 부른 계정을 뺍니다(같은 계정의 백그라운드 작업자는 Claude Code 자체 하위 에이전트와 다를 것이 없고, `/ccam:agent-driven-development`가 herdr 밖에서 "다른 계정에 사용량을 나눈다"는 목적을 지킴). 같은 Claude 계정의 다른 폴더는 계속 뺍니다(부른 계정이 그 사용량을 이미 대표함).
    - 일 없이 빈 Claude Code pane을 열 때는 `ccam pick`으로 고른 계정의 사용자 세션으로 엽니다. 작업자가 아니므로 `CCAM_AGENT`, 권한 상한, 기록은 붙이지 않습니다. `ccam "$(ccam pick)" -p …`로 사람이 짜는 작업은 pane으로 옮기지 않고 스킬에 "herdr 안에서 지켜볼 일이면 `ccam agent --pane`"이라는 한 줄만 더했습니다. 켜고 끄는 설정은 두지 않습니다(스킬이 herdr 안에서 `--pane`을 붙이는 것이 켜는 것).
- 확인하지 않은 것(docs/manual-qa.md "herdr에서 `ccam agent --pane`"): herdr(문서 0.9.5, 소스 `fc0f99a`를 읽기만 하고 돌려 보지 않음)가 대화형 Claude Code의 `idle`·`blocked`를 화면으로 얼마나 정확히 가르는지(턴 끝은 대화 파일로 한 번 더 확인하므로 `idle`이 일찍 와도 잘못 끝나지 않고, `blocked`를 놓치면 알림만 빠짐), "이 폴더를 믿는가" 질문이 `blocked`로 보이는지(안 보이면 작업자가 첫 턴 없이 머무는 것을 가르는 규칙이 없음), 턴이 끝난 뒤 pane이 Claude의 화면을 남기는지. 실제 herdr에서 `/ccam:agent-driven-development`로 작은 계획 하나를 돌려 pane 열림, 알림, 한도 이동, pane 닫기를 봅니다.
- 실행 경로(`ccam <이름>`)는 바뀌지 않아 벤치마크는 돌리지 않았습니다.

## 2026-12-14: herdr-core(Herdr 앱) 지원

- 소유자 요청: Herdr 데스크톱 앱 안에서 Claude Code를 쓰는데, ccam의 herdr 연동이 하나도 동작하지 않음. 앱의 엔진 herdr-core(명령 `hc`)는 ccam이 아는 herdr(명령 `herdr`)와 다른 프로그램이라서, `ccam agent --pane`은 종료 코드 2로 끝나고, 훅은 아무것도 하지 않고, herdr-core가 재시작되거나 재부팅되면 Claude 터미널은 빈 셸이 되고, 어느 터미널이 어느 계정인지 알 수 없음. herdr에서 되는 세 가지(재시작 뒤 같은 계정으로 복원, 계정 구분, 다른 계정의 작업자를 보이는 곳에서 돌리기)가 Herdr 앱에서도 되게, 그리고 herdr와 Herdr 앱을 함께 쓰는 법을 쉽게 설명하는 문서 페이지를 따로 만들기. 설계는 docs/superpowers/specs/2026-12-14-herdr-core-support-design.md, 계획은 docs/superpowers/plans/2026-12-14-herdr-core-support.md.
- 소유자가 정한 것:
  - herdr-core를 지원한다. 접근 A: herdr 옆에 herdr-core를 두 번째 연결 대상으로 더한다(같은 플러그인의 같은 훅과 같은 `--pane`이 어느 쪽 안인지 보고 맞게 동작). hc 템플릿(B)과 Herdr 앱의 분할 pane 작업자, herdr-core용 플러그인을 따로 두는 것은 뺌.
  - 계정은 작업자 도우미 줄(사이드바)과 hc 라벨로만 보인다. 본 세션의 사이드바 줄은 바꾸지 않는다(Herdr 앱 사이드바는 탭 이름이나 프로그램의 제목만 보여 주고 프로그램이 이름을 알릴 방법이 없음). 탭 이름을 바꾸거나 Herdr 앱 mod를 만들지 않는다.
  - 문서는 herdr 페이지를 따로 둔다.
- 구현:
  - 훅(`ccam hook herdr`): herdr 안이 아니고 `HC_TERMINAL_ID`가 있고 PATH에 `herdr-core`(없으면 `hc`)가 있으면 `hc label <터미널> ccam.account=<계정>`을 훅이 돌 때마다 붙이고(제한 시간 2초, 실패는 무시), Linux·macOS에서 `OSC7577_TOKEN`이 있고 `CLAUDE_PID`가 훅의 조상이고 Claude의 제어 터미널 장치(`session.TTY`)가 있고 대화 파일이 그 계정의 것이면 서명한 복원 보고(OSC 7577, `internal/cli/hcresume.go`)를 그 장치에 씁니다. 복원 명령은 herdr 복원과 같은 규칙(`resumeArgv`)으로 만든 `ccam run <계정> --resume <id> …`이고, herdr-core가 받아들이는 한도(argv 64개, 틀 8192바이트, 제어 문자 없음)에 맞지 않으면 시작 플래그 없이 다시 만들고 그래도 안 되면 보내지 않습니다. 조건 하나라도 빠지면 라벨만 붙이고 아무것도 쓰거나 출력하지 않습니다.
  - `ccam agent --pane`: herdr 안이 아니고 herdr-core가 있으면 `hc run --bg --json --no-notify --name <계정> --cwd <폴더> --label ccam.account=<계정> -- /usr/bin/env … <ccam> agent --in-pane <id>`로 도우미 터미널을 열고(`internal/cli/agenthc.go`), 기다리기는 `hc get`의 `status`(Claude 자신의 보고)와 `hc wait`로 합니다. 끝난 뒤(`done`, `moved`) `hc rm`으로 지우고, 실패나 중단이면 `hc read`로 볼 수 있게 남깁니다. 계정 고르기, 권한 상한, `CCAM_AGENT=1`, 기록, 한도 이동, JSON은 herdr pane 작업자와 같습니다. 작업자 코드는 `paneHost` 인터페이스 뒤로 나누어 herdr 쪽(`herdrHost`)은 그대로 두고 herdr-core 쪽(`hcHost`)을 더했습니다.
  - 스킬과 플러그인: ccam 스킬의 herdr 절을 "herdr나 Herdr 앱(herdr-core, `HC_TERMINAL_ID`가 있음)"으로 넓혀, 다른 Claude Code는 `hc run … claude`나 hc 템플릿이 아니라 `ccam agent --pane`으로 띄우고 ccam의 작업자에게 `hc send`·`hc wait`를 쓰지 않게 했습니다. 사람이 직접 쓸 빈 Claude는 `herdr-app do tab.new --name <계정> --folder "$PWD" --argv '["ccam","<계정>"]'`로 엽니다. ccam 0.6.0 → 0.7.0, ccam-herdr 0.1.0 → 0.2.0(설명이 "herdr와 Herdr 앱", 필요한 ccam은 "newer than 0.20.0", 곧 0.21.0부터. 이 문구는 0.21.0에도 맞으므로 29개 언어 번역을 다시 하지 않으려고 그대로 둠), `.claude-plugin/marketplace.json`의 설명도 같이.
  - 문서: 사이트 `guides/herdr`를 "Using herdr and the Herdr app with ccam"으로 다시 썼고(주소 그대로, 가이드 묶음 첫 자리), `features/agent`의 "In herdr" 절, `docs/commands`, README 두 개, 이 기록, docs/manual-qa.md, CLAUDE.md 규칙(herdr-core 줄, `--pane`과 `--in-pane` 예외를 Herdr 앱까지). 번역은 따로.
- 내가 정한 것(소유자가 고칠 수 있음):
  - 어느 쪽 안인지: herdr(`HERDR_ENV=1`과 `HERDR_PANE_ID`)가 있으면 언제나 herdr(herdr 안에서 도는 herdr는 바깥 터미널의 `HC_*`를 물려받을 뿐). herdr-core는 `HC_TERMINAL_ID`와 실행 파일이 있을 때고, 실행 파일은 `herdr-core` 다음 `hc`(`hc`는 흔한 이름이라 뒤에 둠).
  - 라벨은 훅이 돌 때마다 붙이고, 복원 보고는 herdr와 같은 때(대화 파일이 생긴 뒤 첫 턴 끝부터 매 턴 끝, 이어 연 세션의 시작)에 보냅니다.
  - 소유 pid(`CLAUDE_PID`가 훅의 조상일 때)를 정할 수 없으면 보고하지 않습니다. 지우는 보고(`clear=1`)는 보내지 않습니다(컴퓨터를 끄는 중에 기록이 지워질 수 있고, 소유 프로세스가 끝나면 herdr-core가 스스로 지움). `resumeFrame`은 설계가 적은 것 말고도 herdr-core의 해석기가 기록 전체를 버리는 입력(잘못된 UTF-8, C1 제어 문자, 빈·`.`·`..` argv[0], 제어 문자가 든 cwd)을 거절합니다.
  - 복원 보고의 cwd는 `CLAUDE_PROJECT_DIR`(절대 경로일 때만, 아니면 뺌)이고, 훅 입력의 `cwd`는 쓰지 않습니다(Bash 도구의 `cd`를 따라가서 하위 폴더에서 `--resume <id>`가 대화를 못 찾음).
  - 작업자 터미널 이름은 계정이고, 같은 이름의 살아 있는 터미널(사용자의 것이든 다른 작업자의 것이든)이 있으면 `-2`, `-3`…(32바이트, 계정 부분을 줄임). 후속 지시와 한도 이동은 언제나 새 터미널을 엽니다(herdr의 pane 재사용 규칙은 herdr-core에 두지 않음). 터미널은 `--no-notify`로 열어 hc가 소식을 부른 Claude의 입력창에 타이핑하지 못하게 합니다.
  - 작업자는 부른 쪽의 환경으로 돕니다(`hc run`은 부른 쪽이 아니라 herdr-core의 환경을 주므로, `.zshrc`에만 있는 PATH나 `ANTHROPIC_BASE_URL`이 사라지기 때문). 경로 변수(`CCAM_HOME`, `XDG_*`)는 argv 앞의 `env`로(설정된 것은 `K=V`, 안 된 것은 `-u K`), 나머지 환경은 기록 옆 실행 파일(`<id>.launch.json`, 0600, 한 번 읽고 지움)로 넘깁니다. 비밀이 herdr-core가 남기는 argv와 상태에 들어가지 않게 하려는 것입니다. 부른 쪽의 `HC_*`, `OSC7577_TOKEN`, `TERM`류, `CLAUDECODE`, `CLAUDE_CODE_SESSION_ID`, `CLAUDE_CODE_ENTRYPOINT`, `CLAUDE_PID`, `CCAM_PROFILE`, `CCAM_RELAY`, `CCAM_AGENT`는 버리고 작업자 터미널 자신의 것을 씁니다.
  - herdr도 herdr-core도 아니면 `--pane`은 종료 코드 2와 `--pane needs herdr or the Herdr app: run ccam agent from a Claude Code session in a herdr pane or a Herdr app terminal`(예전 문구는 Herdr 앱 안에서 틀림). Windows는 라벨만 붙이고 복원 보고는 보내지 않으며(다른 프로세스의 콘솔에 쓸 수 없고 herdr-core의 Windows 복원은 PowerShell을 요구), `--pane`은 herdr 때처럼 백그라운드로 돕니다.
  - 테스트가 사용자의 herdr-core에 닿지 않게: 가짜 `herdr-core`/`hc`(`testdata/fakeclaude`)를 PATH 앞에 두고, `internal/cli`의 TestMain과 e2e 하네스가 `HC_*`와 `OSC7577_TOKEN`을 비우고, e2e 프로그램은 제어 터미널 없이 시작합니다(있으면 훅이 개발자의 터미널에 기록을 씀).
  - 사이트: `guides/herdr`의 주소를 유지하고 가이드 묶음 첫 자리(`site/lib/nav.ts`)로 옮겼습니다. `guides/herdr`의 `order`는 영어를 포함한 30개 언어 모두 0입니다(번역의 `order`가 영어와 같아야 하고, 가이드 목록이 사이드바와 같은 순서가 되게 함). 문서에서 계정 예는 `c2`와 `c3`입니다. 필요한 ccam은 릴리스 전이라 "newer than 0.20.0"으로 적었습니다.
- 남김:
  - 작업자 실행 파일(`<id>.launch.json`)에는 부른 쪽의 환경이 0600으로 들어 있다가 `--in-pane`이 읽고 지웁니다. 작업자가 부른 쪽에서 받지 않는 값(`HC_*`, `OSC7577_TOKEN`, `TERM`류, Claude Code·ccam 세션 표지)은 파일을 쓸 때 이미 뺍니다(`launchEnviron`, 작업자 환경은 그대로). `--in-pane`이 읽기 전에 거절하면(기록이 없음, `starting`이 아님, 60초 지남) 그 파일도 지웁니다. 부른 쪽의 `ccam agent`가 읽기 전에 죽으면 부른 쪽의 나머지 환경(비밀 포함)이 `state/agent/`에 남을 수 있고 이를 치우는 곳은 없습니다(같은 사용자, 0600).
  - ccam은 herdr-core의 상태(OSC 7501)를 보내지 않고, `hc server …`를 돌리지 않고, 자기가 열지 않은 터미널에 `rm`·`kill`을 부르지 않습니다. 탭·공간의 이름도 바꾸지 않습니다.
  - 릴리스 전에 확인할 것(막는 항목): Herdr 앱에서 `ccam agent --pane`을 작업자 계정이 한 번도 열지 않은 폴더에서 돌려, Claude Code가 "이 폴더를 믿는가"(또는 처음 bypass 확인) 질문을 띄울 때 herdr-core가 `claude-code` 상태를 보이는지 적어 둡니다. `hcHost.status`는 Claude 자신의 보고(`app=claude-code`)가 있어야 하므로, 질문 동안 상태가 없으면 `seen`이 `paneSeeWait`(15초) 안에 안 맞아 ccam이 작업자를 멈추고 `herdr-core did not see the agent's Claude Code start in Herdr terminal <t>, so ccam stopped it`와 종료 코드 1로 끝납니다. 그렇게 되면 `hcHost`가 작업자를 보는 방식을 바꾸는 후속 변경(예: 기록에 `ClaudePID`가 있는 살아 있는 터미널을 본 것으로 치고, 상태가 한동안 없으면 `idle`로 답해 `waitTurn`이 사람에게 묻게 함)이 끝나기 전에는 릴리스하지 않습니다. 확인은 docs/manual-qa.md가 적은 격리된 `HC_SESSION`과 임시 XDG 폴더에서 합니다. 2026-12-14 사용자의 Herdr 앱에서 확인해 통과했습니다: 질문 동안 Claude Code가 `blocked`(`kind=permission`, `msg=trust this folder`)를 보고해 ccam이 기다렸습니다. 같은 확인에서 실제 `hc ls --json`이 `status`를 낱말로 내 `hcLive`가 실패하던 결함을 찾아 고쳤습니다(이름만 읽음, 가짜 herdr-core도 실제 모양).
  - Linux에서 `session.TTY`(`/proc`의 `tty_nr`)와 Windows 테스트는 이 컴퓨터(macOS)에서 돌리지 못했습니다(Windows는 vet만, Linux는 컴파일만). 실제 herdr-core와 Herdr 앱을 돌려 본 확인은 docs/manual-qa.md의 "Herdr 앱(herdr-core)" 항목으로 남겼습니다. 도우미 줄이 사이드바에서 곧바로 사라지는지, 아무도 보지 않는 도우미의 Claude가 턴 끝을 `done`으로 알리는지 `idle`로 알리는지는 확인하지 못했고 대신 쓰는 값이 있습니다(턴 끝은 대화 파일이 정하고 도우미는 부른 쪽이 `hc rm`으로 지우므로 결과는 같음).
- 실행 경로(`ccam <이름>`)는 바뀌지 않아 벤치마크는 돌리지 않았습니다.

## 2026-12-15: 주간 초기화 순 전략(expiring-weekly)과 대시보드의 기준 선택

- 소유자 요청: 주간 한도 초기화가 가장 빠른 계정부터 쓰고, 기존 방식과 이 방식을 포함한 여러 선택 기준을 사용자가 고르게. 파일 설정은 사용자 경험에 좋지 않으니 `ccam` 대시보드 TUI에서 고르게.
- 소유자가 고른 것: 기준은 하나를 고르고(여러 기준을 겹쳐 쓰지 않음), 대시보드의 키 하나가 네 전략을 설명과 함께 보이는 선택 창을 엽니다(키마다 순환하거나 설정 탭을 새로 만들지 않음).
- 구현: `usage.ExpiringWeekly`(`auto_strategy = "expiring-weekly"`, `--strategy expiring-weekly`)는 여유 있는 계정 중 주간 창(`Limits.Weekly`)의 초기화가 가장 빠른 계정을 고릅니다(`weekResetIn`). 초기화 시각을 모르는 주간과 저장값의 초기화 시각이 이미 지난 주간(그 주는 새로 시작했고 다음 초기화를 모름)은 맨 뒤이고, 같으면 `fewer`(5시간, 그다음 주간 사용량). 고르는 범위(우선순위, `auto_max_usage`, 100%와 `--model` 창, 넘침일 때 headroom)는 다른 전략과 같습니다. 이유는 `its week resets first, in 3d 0h (41% of its week used)`, 모르면 `its weekly reset is unknown (12% of its 5 hours used)`. 대시보드 Accounts 탭의 `b`가 `Choose accounts by` 창(Most room now, Weekly reset soonest, 5-hour reset soonest, Even weekly use)을 열고 `Backend.SetStrategy`가 `auto_strategy`에 씁니다(headroom은 빈 값). 탭 줄은 headroom이 아닐 때 `by weekly reset`·`by 5-hour reset`·`by balance`를 띄우고, 좁으면 `priority on`, 기준, `auto_switch` 순서로 앞에서부터 뺍니다. 한글 자판의 ㅠ도 `b`입니다(`latinKey`).
- 내가 정한 것: `--model`이 있어도 초기화 시각은 일반 주간 창의 것을 봅니다(모델 주간 창은 꽉 찼는지만). 지금 기준을 다시 고르면 아무것도 쓰지 않습니다. `auto_strategy`가 ccam이 모르는 값이면 `b`의 커서는 headroom에 두되 `current` 표시는 하지 않고, headroom을 고르면 빈 값으로 고칩니다.
- 실행 경로(`ccam <이름>`)는 바뀌지 않아 벤치마크는 돌리지 않았습니다.

## 2026-12-15: ~/.claude 변경을 모든 계정에 반영

- 소유자 요청: 어떤 AI 도구는 자기 스킬·훅·MCP 서버를 `~/.claude`에 스스로 설치한다. `ccam`으로 대시보드에 들어갈 때마다 `~/.claude`에서 바뀐 것(스킬 추가 등)을 찾아 ccam에 등록된 모든 계정에 반영.
- 소유자가 고른 것: 자동으로 넣지 않고 한 번 묻는다. 바뀐 목록을 보여 주고 모든 계정에 반영할지 묻고, "아니오"를 고른 같은 변경은 다시 묻지 않는다. 설계는 docs/superpowers/specs/2026-12-15-claude-home-sync-design.md, 계획은 docs/superpowers/plans/2026-12-15-claude-home-sync.md.
- 구현: `internal/homesync`. `Read`는 `~/.claude`에서 `share.Layout`의 mcp·settings·memory·extensions 항목(링크는 따라가고 `share.Leak` 확인, `skills/synced`와 토큰 파일은 뺌)과 `~/.claude.json`의 사용자 MCP 서버를 읽는다. 기록은 `~/.local/state/ccam/claude-home.json`(파일마다 크기·수정 시각·sha256, 서버마다 정의 해시)이고, 크기와 수정 시각이 같으면 해시를 다시 내지 않는다. `Targets`는 항목을 공유하는 그룹(구성원이 있는 것)과 어떤 그룹에서도 그 항목을 받지 않는 계정의 폴더다. `Build`는 지난 기록 뒤로 바뀐 파일마다 대상별로 정한다: 대상에 없으면 복사, 대상이 지난번 `~/.claude` 내용 그대로면 덮어쓰기, `settings.json`·`keybindings.json`은 `MergeJSONBytes`로 합침(대상 값이 이김), 플러그인 레지스트리는 경로를 대상 폴더로 바꿔 합침(`share.MergedRegistry`), 나머지는 그대로 둠. MCP는 없으면 추가, 지난번 정의 그대로면 교체, 실행 중인 계정은 미룸. `Apply`는 바꾸는 파일을 `<대상>/.ccam-backup/<시각>/`에 먼저 복사하고, 그룹 MCP는 `mcp.Update`, 계정 MCP는 새 `mcp.SetUserServers`(Claude Code의 잠금과 백업)로 쓴다. 대시보드는 `Init`에서 `Backend.HomeChanges`를 뒤에서 부르고, 다른 창이 없고 바쁘지 않을 때 한 번 `~/.claude changed`(처음이면 `Copy from ~/.claude`) 창을 연다. 1은 `ApplyHome`, 2는 `SkipHome`(기록만), esc는 아무것도 기록하지 않는다.
- 내가 정한 것: 지운 것은 지우지 않고 `hooks/`·대화 기록은 다루지 않는다. 실행 중이라 미룬 MCP 서버는 기록하지 않아 다음에 다시 묻는다. `~/.claude` 안의 링크가 다른 계정의 로그인으로 이어지면 `ccam migrate`처럼 확인 오류를 보인다. 대상의 파일이 링크·폴더이거나 읽을 수 없거나 JSON이 아니면 그대로 둔다. `--dry-run` 대시보드는 묻기는 하지만 기록하지 않고, 반영과 건너뛰기는 거절한다.
- 실행 경로(`ccam <이름>`)는 바뀌지 않아 벤치마크는 돌리지 않았다.
- 최종 검토 뒤 고친 것: `settings.json`·`keybindings.json`과 플러그인 레지스트리는 키마다(레지스트리는 플러그인·마켓플레이스마다) 세 갈래로 합친다. 기록(`keys`)에 지난번 키 값의 해시(레지스트리는 plugins 폴더 경로를 같은 자리표시로 바꾼 값)를 두고, 대상에 없는 키는 지난번에 본 적이 없을 때만 넣고(계정에서 지운 플러그인·훅을 되살리지 않음), 대상이 지난번 값 그대로인 키는 바꾸고(플러그인 업데이트가 두 항목으로 겹치지 않음), 나머지는 대상 것을 둔다(설정 키는 합침). `~/.claude`의 JSON이 깨져 있으면 아무것도 하지 않고, 파일째 지난번 그대로인 설정 파일을 덮어쓸 때도 더하는 키를 보여 준다. `Apply`는 대상마다 지금 상태로 다시 정해서 창이 열려 있는 동안 계정이 쓴 것을 덮지 않는다. 스스로 열리는 창은 0.5초 동안 키를 받지 않는다(Accounts 탭의 enter·숫자가 답하지 않게). 계정이 없을 때는 기록하지 않고, `.DS_Store`는 다루지 않는다.

## 2026-12-15: 대시보드의 전체 계정 사용량 줄

- 소유자 요청: `ccam`을 입력했을 때 보이는 계정별 사용량 위에, 전체 계정 합계 용량 중 지금 얼마나 썼는지를 5시간·주간·Fable로, 프로그래스 바와 퍼센트로 보여 준다.
- 소유자가 고른 것: Accounts 탭 표 바로 위의 한 줄(`All accounts (5)  5-hour ████░░ 62%   Weekly …   Fable …`). 창마다 데이터가 있는 계정의 사용률을 같은 무게로 평균하고(한도에 걸린 계정은 100%), 데이터가 없는 계정은 빼고 `(4 of 5)`로 적는다. Fable은 Fable 창이 있는 계정만 평균한다. 초기화 시각은 보이지 않고 `ccam usage`에는 넣지 않는다. 설계는 docs/superpowers/specs/2026-12-15-total-usage-design.md.
- 구현: `Dashboard.totalLine`(internal/tui/accounts.go)이 `d.usage`(한도 기록이 이미 덮인 보고서)에서 계산하고, `accountsView`가 계정이 둘 이상일 때 맨 앞에 둔다. 막대와 퍼센트 색은 계정 칸과 같고(`t.bar`, `percentStyle`), 막대 너비는 `min(20, (폭 - 막대 없는 폭)/3 - 1)`, 4보다 작으면 막대를 뺀다(80열에서 5칸, 약 75열 아래에서 퍼센트만).
- 내가 정한 것: 계정이 하나면 보이지 않는다. 캐시에서 온 흐린 값도 평균에 넣는다. 80열에서 계정 행은 막대를 빼지만 이 줄은 짧은 막대를 둔다.
- 실행 경로(`ccam <이름>`)는 바뀌지 않아 벤치마크는 돌리지 않았다.

## 2026-12-16: 미뤄 둔 작은 문제 정리(#34-#37)

- 소유자 요청: 지난 PR들의 최종 리뷰가 미뤄 둔 작은 문제를 모두 고친다. 묶음마다 테스트를 먼저 쓰고 PR·병합하고, 사이트가 바뀌면 배포한다.
- 사이트 주소(#38): `check-static`은 `_redirects`의 모든 정적 규칙을 따라가, 도착지가 사이트가 내는 페이지나 파일이고, 다른 규칙의 출발지가 아니며(사슬·고리), `/`로 끝나지 않는지 본다. PLAN.md의 doctor 링크도 `/` 없이.
- 고르는 기준(#40): `expiring`·`expiring-weekly`가 같은 때 초기화되는 계정 사이를 사용량으로 골랐으면 이유가 "resets first" 대신 `its week resets in 3d 0h, as b's does, and it has less of its 5 hours used (12% against 30%)`처럼 함께 초기화되는 계정과 정한 것을 말한다(주간이 정했으면 `as much of its 5 hours used (12%) but less of its week (…)`, 모르는 주간은 `unknown, counted as unused`, 반올림이 같으면 소수점). config.toml 저장은 주석을 지킨다(`config.keepComments`, go-toml의 unstable 파서): 설정·표·계정 위의 주석은 같은 것 위로, 값 뒤 주석은 그 뒤로, 키 바로 아래에 붙고 빈 줄로 끝나는 주석(주석 처리한 설정)은 그 키 아래로, 파일 맨 위·맨 끝 주석은 그 자리로. 계정·그룹·폴더 규칙은 이름(경로)으로 찾으므로 주석이 따라가고, 지우면 함께 사라진다. 결과를 다시 읽은 값이 새 내용과 다르면 주석 없이 쓴다(FuzzKeepComments). 판단: `ccam rename`은 그 계정의 주석을 잃고, 첫 키에 빈 줄 없이 붙은 맨 위 주석은 그 키의 것이다.
- 전체 사용량 줄: "All accounts (2 of 3)"가 들어가지 않는 폭(약 62열 아래)에서는 "All (2 of 3)". 계정이 화면에 다 들어가지 않으면 이 줄과 열 제목은 남고(계정에 세 줄이 남는 동안), "↑ N more"·"↓ N more"는 가려진 계정만 센다. 문서의 예시는 89열에 맞게 8칸 막대.
- ~/.claude 반영: 플러그인은 이름(`plugins/cache/<marketplace>/<plugin>`), 마켓플레이스는 "<이름> marketplace"로 보이고 그 단위로 새것인지 본다. 마켓플레이스는 git 체크아웃이므로 대상이 그 안의 파일 하나라도 바꿨으면 전체를 대상의 것으로 둔다(계획과 복사 때 모두). ~/.claude의 폴더 자리에 대상이 파일을 두었으면 그 파일을 두고(전에는 검사 전체가 ENOTDIR로 실패), 남는 파일은 대상 수와 상관없이 한 번씩, 남는 MCP 서버도 센다. 복사 뒤 Extensions·Health 탭은 다시 읽는다. `share.Leak`은 따라가지 않는 걷기 안의 일반 파일을 경로 해석 없이 자기 정보로만 본다(하드 링크만 로그인이 될 수 있음): 파일 2만 개의 Read가 566 ms에서 97 ms.

## 2026-12-16: 발견한 문제 정리와 v0.25.1

- 테스트 기계: Windows·Linux 테스트는 herdr-core의 `windows-server`·`linux-server`에서 한다(CLAUDE.md의 명령 절). 앞 라운드에서 보고한 Windows usage 테스트 16개 실패는 코드가 아니라 testdata/ 없이 실행 파일만 보낸 탓이었다(testdata와 함께 58개 통과). cli 테스트도 `../transcript/testdata`·`../usage/testdata`를 옆에 두어야 한다.
- 이름 바꾸기와 주석: `Config`가 불러온 뒤의 이름 바꾸기를 기록하고(`renamed`, `RenameProfile`, `RenameGroup`), `Save`가 그 기록으로 옛 파일의 `[[profile]]`·`[[group]]` 이름을 새 이름으로 읽어 주석을 옮긴 뒤 기록을 지운다. 바꾸기는 이어지고(a→b→c), 되돌리면 없어지고, 임시 이름을 거친 맞바꾸기도 된다. `Clone`은 기록을 복사한다. `profile.Rename`의 설정 부분은 `RenameProfile`로 옮겼다. 판단: 한 `Config`에서 계정을 지우고 다른 계정을 그 이름으로 바꾼 뒤 저장하면 지운 계정의 주석이 붙을 수 있다(지금은 명령마다 한 번 불러와 한 번 저장하므로 생기지 않음).
- 마켓플레이스: 대상에 바꿀 파일이 있는 마켓플레이스마다, 이번에 바뀌지 않은 나머지 파일을 대상이 ccam이 마지막에 본 그대로 갖고 있는지 본다(`holdsRest`: 크기 먼저, 같으면 해시; 링크는 ccam이 써 넣을 모양 `PortableLink`와 같은 곳을 가리키면 같다). 아니면 그 마켓플레이스 전체를 대상의 것으로 둔다. 그래서 한 번 붙잡힌 마켓플레이스는 뒤 라운드에서도 섞이지 않고, ccam이 전에 본 마켓플레이스가 없는 계정에는 일부만 복사하지 않는다(세지 않음). 바꾼 계정은 다른 첫 파일 하나로 센다. 2,000개 파일 마켓플레이스가 바뀐 라운드의 Build가 67 µs에서 36 ms(대상 하나), 리뷰어 측정으로 대상 10개·40 MB면 Build·Apply 각각 약 0.5 s. 마켓플레이스가 바뀐 라운드에만, 백그라운드와 복사 중 표시에서 든다. 판단: (1) "건너뛰기"한 라운드의 마켓플레이스는 계정 쪽이 마지막에 본 것과 다르므로 이후 ccam이 업데이트하지 않는다(파일 하나를 건너뛴 경우와 같음, Claude Code 자신의 업데이트는 됨). 0.25.0이 일부만 복사한 마켓플레이스도 그대로 남는다. (2) 해시 비용은 그대로 둔다(수정 시각을 보존하지 않아 싼 비교가 없음). (3) homesync는 지우지 않으므로 `~/.claude`에서 지워진 파일(git이 packed-refs로 옮긴 loose ref 등)은 계정에 남는다. 이전부터의 한계.
- Windows junction: Developer Mode가 없을 때 폴더 링크를 junction으로 만들면서 상대 경로 대상을 현재 폴더 기준으로 풀던 것을 링크 폴더 기준으로 바꿨다(`TestJunctionToARelativeTarget`, windows-server에서 RED→GREEN).

## 2026-12-16: 대시보드에서 auto_switch 켜고 끄기, `b` 안내

- 소유자 요청: `auto_switch`와 priority를 `ccam` TUI에서 바꾸게. `b`로 계정 선택 방식을 바꿀 수 있다는 안내를 TUI에 넣게.
- priority는 이미 됩니다(2026-12-13: `p`가 계정의 priority, `P`가 `use_priority`). 바꾼 것 없음.
- 구현: Accounts 탭의 `w`가 `auto_switch`를 바꿉니다(`Backend.SetAutoSwitch`). 끌 때는 바로, 켤 때는 `Turn auto_switch on?` 확인 창을 거칩니다. 창은 doctor의 안내와 같은 말(같은 조직의 좌석끼리 또는 개인 요금제끼리 옮김, 약관 판단은 사용자 몫, https://ccam.dev/en/features/auto-switch)에 지금부터 시작하는 세션에만 적용된다는 것과 Health 탭을 덧붙입니다. Windows는 `auto_switch`를 무시하므로 쓰지 않고 `auto_switch is ignored on Windows`라고 알리며, `?` 목록에서도 뺍니다.
- 안내: Accounts 탭의 키 줄에 `b for how n chooses`를 `a to add` 뒤, `s for groups` 앞에 넣었습니다. 키 줄은 좁으면 뒤에서부터 빼므로 80열은 전과 같고, 100열부터 `b`, 115열부터 `s`가 보입니다(전에는 `s`가 93열부터).
- 내가 정한 것: 키는 `w`(sWitch)입니다. `A`는 한글 자판에서 `a`(계정 추가)와 같은 자모(shift가 다른 자모를 치는 키는 Q·W·E·R·T·O·P뿐, `latinKey`)라 쓰지 않았습니다. 켤 때만 묻는 것은 세션을 다른 계정으로 옮기는 일이 사용자의 판단이기 때문입니다. `b` 안내를 `n` 바로 뒤에 두면 80열에서 `r to refresh`와 `a to add`가 빠지므로 뒤에 두었습니다. 키 줄에 `w`는 넣지 않았습니다(`?`와 탭 줄의 `auto_switch on/off`가 알림).

## 2026-12-16: 대시보드 Settings 탭

- 소유자 요청: 계정 하나가 아니라 전체에 걸리는 선택 설정(우선순위 켜기, 계정 고르는 기준, `auto_switch`)을 Accounts 탭의 글자 키에서 꺼내, ↑/↓로 옵션을 고르고 Enter로 켜고 끄게. 2026-12-15에는 설정 탭을 새로 만들지 않기로 했는데, 이 요청으로 바뀝니다. 설계는 docs/superpowers/specs/2026-12-16-settings-tab-design.md, 계획은 docs/superpowers/plans/2026-12-16-settings-tab.md.
- 소유자가 고른 것: 새 탭을 맨 끝에 두고(`Settings`), 계정 고르는 기준은 한 줄을 Enter마다 순환시키거나 기존 선택 창을 여는 대신 라디오 네 줄로 한눈에 보이게 합니다.
- 옮긴 것: `P`는 `Use priorities` 줄, `b`는 `Choose accounts by`의 네 줄(Most room now, Weekly reset soonest, 5-hour reset soonest, Even weekly use, 저장은 `auto_strategy`이고 headroom은 빈 값), `w`는 `auto_switch` 줄입니다. 제목 줄 `Priority`·`Choose accounts by`·`At a usage limit`은 커서가 건너뛰어 커서가 닿는 줄은 여섯입니다. Enter는 바로 `config.toml`에 쓰고 전에 키가 알리던 말을 알림 줄에 그대로 씁니다. Accounts 탭에서는 `P`·`b`·`w`와 키 줄의 `b for how n chooses`, `?` 도움말의 세 줄을 뺐고, 계정별 숫자를 정하는 `p`는 그대로 두되 안내만 Settings 탭을 가리킵니다(`while priorities are on (Settings tab)`, `turn priorities on in the Settings tab`). `strategyDialog`는 다른 호출처가 없어 지웠습니다. 저장 방식, 백엔드(`SetUsePriority`, `SetStrategy`, `SetAutoSwitch`), 설정 파일 형식은 바뀌지 않았습니다.
- 탭 줄: 이름 여덟 개는 사이 띄어쓰기를 두면 83열이 필요해 80열에 안 들어갑니다. 탭마다 자기 안쪽 여백이 있으므로 그 줄이 화면 폭을 넘으면 이름 사이의 띄어쓰기를 빼고 이어 붙여 80열에 여덟 개가 다 보입니다(`TestTabNamesFit80`). 오른쪽의 `auto_switch on/off`는 탭 하나만큼(11열) 더 필요해 89·90열에서 100·101열로 올랐습니다(`TestTabLineSaysWhetherAutoSwitchIsOn`). 오른쪽 상태 라벨(`priority on`, 기준, `auto_switch`)은 그대로고 좁으면 앞에서부터 빠집니다.
- 내가 정한 것: 이미 고른 기준 줄에서 Enter는 아무것도 쓰지 않습니다. `auto_strategy`가 ccam이 모르는 값이면 어느 줄도 표시하지 않고 아무 줄이나 고르면 씁니다(`b` 창이 하던 대로). 커서는 현재 기준이 아니라 첫 줄에서 시작하고 Space는 연결하지 않았습니다. `auto_switch`는 켤 때 지금처럼 확인 창을 거치고 끌 때는 바로 끄며, Windows에서는 줄을 흐리게 `ignored on Windows`로 보이고 Enter는 `auto_switch is ignored on Windows` 오류 알림만 냅니다(저장하지 않음). `auto_max_usage`, `cross_org`, `relay`, 테마 같은 다른 설정은 옮기지 않았습니다. 한글 자판은 `latinKey`가 ㅓ/ㅏ를 j/k로 바꾸므로 따로 한 일이 없습니다.
- 검토 뒤 고친 것: `p` 창의 안내 한 줄이 80열에서 `…(Settings tab); lea…`로 잘려 비우면 된다는 말이 사라져 `1 or more, lower first, while priorities are on (Settings tab); empty for none`으로 줄였습니다(`TestAccountsKeysMoved`가 80열에서 온전히 보이는지 확인). v0.26.0이 `w`와 `b`를 안내했고 `P`도 전부터 있었으므로, Accounts 탭에서 `P`·`b`·`w`를 누르면 아무것도 쓰지 않고 오류 알림 `P, b and w moved to the Settings tab`만 냅니다. 이 알림은 한두 릴리스 동안 두었다가 뺍니다.
- 문서: 영어 `site/content/en`의 features/dashboard(탭 줄 그림 세 곳, Tabs 표, Accounts 키 표, `## The Settings tab`), features/auto-switch, docs/account-selection, docs/commands를 고쳤습니다. 29개 언어 번역본은 영어를 따라 따로 고칩니다.
- 실행 경로(`ccam <이름>`)는 바뀌지 않아 벤치마크는 돌리지 않았습니다.

## 2026-12-22: 대시보드가 만료된 토큰의 사용량을 새로 가져오지 않던 문제

- 증상(소유자): 대시보드에서 어떤 계정의 사용량이 가끔 갱신되지 않고, 그 계정에 한 번 접속한 뒤에는 제대로 나온다.
- 원인: 액세스 토큰은 약 8시간이면 만료되고 Claude Code가 시작할 때만 갱신한다. 만료된 계정은 저장값을 보였고, `r`(2026-11-05)도 macOS Keychain 로그인은 거절해서 Mac에서는 계정에 접속하는 것 말고는 방법이 없었다. 실제 Keychain 로그인 다섯 개를 읽기만 하고 시계를 9시간 뒤로 옮겨 재현했다(열 때와 `r` 모두 9시간 전 값).
- Keychain 로그인의 갱신: `Options.Refresh`면 거절하는 대신 `refreshByClaude`가 get_usage 프로브로 Claude Code를 띄운다. ccam이 Keychain에 쓰지 않는다는 결정은 그대로다. Claude Code가 자기 잠금으로 갱신하므로 실행 중인 계정과 제자리 등록한 계정도 된다. 프로브의 답은 쓰지 않고(2.1.355는 저장해 둔 스냅숏으로 답할 수 있음) 갱신된 토큰으로 ccam이 엔드포인트에 묻는다. `ccam usage --refresh`도 같다.
- 대시보드를 열 때: 2026-11-05의 "열 때는 갱신하지 않는다"를 바꾼다. 처음 조회가 `StatusExpired`면 저장값을 바로 흐리게 보이고, `r`과 같은 조회를 한 번 더 한다(그래도 만료면 다시 하지 않음). 파일 로그인(Linux·Windows)도 같고, `refresh`의 거절 규칙은 그대로다. 다른 폴더가 같은 로그인을 갖고 있으면(`SameLogin`) 저절로 갱신하지 않고 `r`에만 맡긴다(갱신하면 그쪽이 로그아웃됨). `--dry-run`은 갱신하지 않는다.
- 떠날 때: Claude Code는 SIGTERM을 받으면 갱신을 2초만 기다리고, 그보다 늦은 답은 잃는다(가짜 토큰 서버로 0.3초·1.5초는 저장, 4초는 옛 refresh token이 남음). 이제 열기만 해도 갱신이 시작되므로, 조회가 취소돼도 시작한 프로브는 5초(`renewGrace`) 더 두고 나서 SIGTERM을 보낸다(`usage_source = "claude"`의 갱신 프로브도 같음, `renewContext`). 프로브는 자기 프로세스 그룹에서 돌아 터미널의 Ctrl+C를 받지 않는다. 0.3초 넘게 기다리면 `Finishing a usage lookup that may be renewing a login…`을 적는다. 파일 로그인은 ccam이 직접 갱신하므로, 대시보드가 열린 동안과 그 기다림 동안 ccam을 끝내는 신호(창 닫기의 SIGHUP, Ctrl+C, SIGTERM)를 붙잡아 두었다가 갱신이 저장된 뒤 그 신호의 종료 코드로 끝난다(`holdSignals`). `usage_source = "claude"`로 `ccam usage`를 돌리다 Ctrl+C를 누르면 갱신하지 않는 프로브도 자기 그룹이라 남지만, 입력이 닫혀 있어 스스로 끝난다(받아들임). Windows에는 이 그룹 분리가 없다. 만료된 계정이 있을 때 열자마자 계정을 실행하면 보통 2~3초, 길면 약 7초(종료하지 않으면 `probeExitWait`까지 더) 기다린다.
- 잠금: Keychain 갱신도 `RefreshLock`을 잡는다. 한 계정에 하나만 돌고, 그동안 rename·remove·logout이 거절된다.
- 리뷰(다른 계정의 작업자)가 찾은 것: 프로브에 바로 가는 Ctrl+C, 잠금 없음, `usage_source = "claude"`의 유예 없음, 복사된 로그인의 자동 갱신, 유예 끝의 테스트 없음, "요청할 때만 갱신한다"고 적은 문서(FAQ, how-it-works, account-switchers, README). 모두 고쳤다. 두 번째 리뷰가 더 찾은 것: 테스트의 data race(`renewGrace`), 파일 로그인 갱신 중의 SIGHUP·Ctrl+C. 이것도 고쳤다. 가짜 claude와 pty로 확인: 갱신 중에 창을 닫거나 SIGHUP을 보내거나 `q` 뒤에 Ctrl+C를 두 번 눌러도 갱신이 저장된 뒤 129·129·130으로 끝난다.
- 확인: 실제 Claude Code 2.1.355, 지어낸 만료 로그인(시험용 Keychain 항목), TLS를 스스로 끝내는 로컬 프록시로 토큰 요청 → Keychain 저장 → ccam의 live 조회까지. 실제 계정으로는 하지 않았다.
- 테스트: usage `TestRefreshHasClaudeCodeRenewAKeychainLogin`·`TestRefreshSaysWhyAKeychainLoginWasNotRenewed`·`TestRefreshLetsClaudeCodeFinishARenewal`·`TestRefreshEndsAHangingRenewal`·`TestRefreshOfAKeychainLoginTakesTheLock`(macOS에서만, `security`를 흉내), cli `TestProbeIsOutOfReachOfCtrlC`·`TestHoldSignals`, tui `TestOpeningRenewsAnExpiredToken`.
- 문서: 영어 features/usage, features/dashboard, docs/faq, docs/how-it-works, compare/account-switchers와 README 둘. 한국어도 함께 고쳤고, 나머지 28개 언어는 아래 스킬 페이지와 함께 옮겼다. 실행 경로(`ccam <이름>`)와 `Refresh` 없는 조회는 바뀌지 않았다.

## 2026-12-22: 사이트의 스킬과 플러그인 페이지

- 소유자 요청: 각 스킬의 설치 방법과 설명을 자세히, 언제 쓰고 어떻게 활용하는지 사용자가 이해하기 쉽게.
- `docs/skills`(Skills and plugins): 플러그인 셋(ccam, ccam-agents, ccam-herdr)과 그 안의 스킬·명령. 앞에 "하고 싶은 일 → 쓸 것" 표, 설치(설치·확인·갱신과 제거), 스킬마다 하는 일·쓸 때·말하는 법·알아 둘 점, 끝에 상황별 예와 스킬이 반응하지 않을 때. 사이드바 Getting started의 셋째. 설치와 처음 설정 페이지에서 잇는다. 설치 페이지의 절은 다른 페이지가 앵커로 가리키므로 그대로 두었다. `/plugin update`는 Claude Code에 없는 명령이라(갱신은 `/plugin`의 Installed 탭이나 `claude plugin update`) 설치·agent 페이지에서도 새 페이지의 갱신 절로 잇는다.
- 대상은 이 저장소가 배포하는 플러그인이다. 소유자가 자기 계정에 둔 스킬(herdr-app, offload 등)은 넣지 않았다.
- 영어와 한국어를 먼저 쓰고, 나머지 28개 언어는 소유자의 요청으로 같은 날 옮겼다(새 페이지 하나와 두 항목에서 바뀐 여덟 쪽). 언어마다 번역 에이전트 하나가 옮기고 다른 하나가 영어와 문장별로 맞춰 고쳤다. `i18n-check --strict`가 30개 언어 모두 통과한다.

## 2026-12-23: ccam-agents의 폴링 비용과 동시 작업 개수

- 증상(소유자): 이 Mac이 느리다. 측정해 보니 Claude Code 25개쯤이 각자 `ccam agent --list --session … --json`을 2초마다 띄웠고(초당 8회 이상), 한 번마다 `state/agent`의 기록 1,313개(30일치)를 모두 열어 CPU를 약 75~100 ms 썼다. 실행 중인 작업자는 4개뿐이었다.
- 플러그인 `ccam-agents` 0.2.2: 살아 있는(`starting`·`running`·`waiting`) `ccam agent`가 있을 때만 2초마다 묻고, 없으면 10초마다 묻는다(`IDLE_LOOKS`). 목록 조회가 실패해도 같은 주기를 따른다. 처음 보는 대화 id가 나오거나(`/clear`, `/resume`) 화면이 떨어졌다 다시 붙으면 다음 확인 때 바로 묻는다. 하위 에이전트 실행의 정리(`reconcile`)는 프로세스를 띄우지 않으므로 그대로 2초마다 한다. 대가: 새 `ccam agent`가 패널과 상태 줄에 나타나기까지 최대 10초. 한도에 걸린 `--pane` 작업자가 다음 계정으로 옮겨 가는 사이(기록이 `moved`뿐인 동안)에 물으면 이어 받은 실행도 그만큼 늦게 보인다.
- Bash의 `tool.call`에 훅을 걸어 `ccam agent` 시작을 알아채는 방법은 쓰지 않았다. 플러그인 API 문서에 따르면 그런 훅은 통과만 시켜도 그 도구의 일부 동작(플러그인이 대신 처리하는 호출의 실시간 출력 등)을 끄고, 늦어도 10초면 보이는 표시에 그만한 값어치가 없다.
- `ccam agent --list --session`: `state/agent/callers`에 기록마다 쓴 시각(mtime)과 부른 세션을 적어 두고, 다른 세션의 기록은 그 뒤로 바뀌지 않았으면 열지 않는다. 새로 읽은 기록이 64개(`agentCallersMin`) 이상일 때만 이 파일을 다시 쓴다. 없거나 깨졌으면 전처럼 모두 연다. `--dry-run`은 쓰지 않는다. `--session` 없는 목록은 그대로다.
- 벤치마크 `BenchmarkAgentListSession`(기록 1,300개): 88.8 ms → 22.9 ms(-74%, p=0.002, 부하가 높은 Mac에서). 실행 경로(`ccam <이름>`)는 바뀌지 않았다.
- 플러그인 `ccam` 0.7.1: ccam 스킬에 "How many agents at once" 절. 작업자를 둘 이상 띄우기 전에 CPU 스레드·메모리·부하를 보고(macOS·Linux·Windows 명령), 빌드·테스트·브라우저 작업은 스레드/4와 메모리 GB/4 중 작은 쪽, 읽기·검토만 하면 /2로 정한다. 이미 바쁘면 하나만 띄우고, 사용자가 동시 개수를 말하면 그 수를 쓴다.
- 스킬 시험(하위 에이전트, 실행 없이 명령만 답함): 절이 없을 때 같은 부탁에 8개(사양을 보지 않음), 2개, 3개(어림)로 갈렸다. 절을 넣은 뒤 표대로 정했고, "all in parallel"을 사용자가 정한 개수로 읽은 한 번 때문에 그 문장을 고쳤다.
- 리뷰(다른 작업자): 중요 0, 사소 7. 위의 옮겨 가는 사이 하나는 대가로 남기고 나머지는 고쳤다(실패하는 조회가 2초마다 반복, 다시 붙은 화면이 10초 기다림, `--dry-run`의 쓰기, 스킬의 바쁠 때 규칙과 Linux 메모리 열, 이 절의 틀린 문장 둘).
- 테스트: cli `TestAgentListReadsOtherSessionsOnce`·`TestAgentListSeesChangesAfterCallersFile`·`TestAgentListDryRunWritesNoCallersFile`, 플러그인 `asks ccam every 10 s while none of its agents is live` 등 다섯.

## 2026-12-23: `--no-auto-switch`, 한 세션을 시작한 계정에 두기

- 소유자 요청: auto_switch를 켜 둔 채로도 Claude Security 스캔처럼 한 계정, 한 세션에서 끝까지 돌아야 하는 작업을 위한 시작 플래그. 설계는 docs/superpowers/specs/2026-12-23-no-auto-switch-design.md.
- `ccam --no-auto-switch [이름]`과 `ccam run --no-auto-switch`(계정 이름 앞에만)는 claude의 환경에 `CCAM_NO_AUTO_SWITCH=1`을 넣고, `ccam hook stop-failure`는 이것이 있으면 `eligible`에서 `stayPinned`로 세션을 둔다. 한도 기록과 메모는 그대로 남긴다. auto_switch가 꺼져 있거나 옮기지 않는 한도(지출 한도 등)면 알림도 전과 같다.
- relay는 그대로 띄운다. relay를 빼면 `/ccam:switch`가 스스로 옮기지 못하게 되기 때문이다. relay의 hop은 숨은 `ccam next --no-auto-switch`로 표시를 이어 가고, `resumeArgv`(herdr·herdr-core 복원)는 `ccam run --no-auto-switch <계정> …`을 만든다. `buildEnv`는 물려받은 표시를 지워, 세션 안에서 띄운 다른 ccam에는 이어지지 않는다.
- `--fallback`과 함께 쓰면 오류. 단축 명령, 대시보드, `ccam attach`로 시작한 세션에는 붙일 수 없다.

## 2026-12-24: Claude Code 30개 이상을 함께 돌릴 때의 비용

- 소유자 요청: ccam으로 세션 30개 이상을 돌릴 때 중복 프로세스를 없애고, 컴퓨터가 극한으로 바쁠 때도 ccam이 제대로 동작하게 한다. 필요하면 Rust로 바꿔도 된다.
- 측정(이 Mac, 12스레드, 세션 약 13개): 40초 동안 초당 10.7개의 프로세스가 시작됐고 그중 6.5개가 `ccam-agents`의 `ccam agent --list`였다. `ccam pick`은 계정마다 `security`를 띄워 한 번에 CPU 75 ms를 썼다(`ccam version`은 7 ms).
- Rust로 바꾸지 않는다. 아무것도 하지 않는 프로그램의 시작 CPU가 Go 2.9 ms, Rust 2.3 ms로 0.6 ms 차이뿐이고, 비용은 프로세스 하나의 무게가 아니라 개수에서 나온다.
- 표식(`state/agent/marks/<부른 세션 id>`): `saveAgentRecord`가 기록을 쓴 뒤 부른 세션의 표식을 새로 쓴다(기록을 지우는 `--pane` 정리도). `ccam agent --list --json --marks`(숨은 플래그)는 `{marks, agents}`로 그 폴더를 알려 준다. `ccam-agents` 0.2.3은 2초마다 `$.fs.stat`으로 표식만 보고(프로세스 없음) 바뀌었을 때만 ccam을 띄운다. 강제 종료된 작업자는 표식을 남기지 못하므로 살아 있는 작업자가 있으면 10초마다, 없으면 5분마다 한 번은 묻는다. `--marks`를 모르는 ccam과는 0.2.2의 주기(2초·10초)로, 옛 플러그인과 새 ccam은 전과 같은 배열로 동작한다. 새 작업자가 패널에 나타나는 시간은 최대 10초에서 2초로 줄었다.
- 사용량 조회는 계정마다 한 번(`usage/share.go`): `<이름>.live.lock`(claude 조회는 `.claude.lock`)을 잡은 ccam만 조회하고 나머지는 기다려 그 결과를 쓴다. 조회의 시작·끝 시각과 결과(실패 포함)를 `<이름>.live.outcome.json`으로 나눠, 30개가 차례로 다시 실패하지 않는다. 부르기 시작한 뒤에 끝난 조회의 결과만 받고, `--no-cache`는 부른 뒤에 시작한 조회의 결과만 받는다. 기한이 있는 쪽(훅)은 남은 시간의 절반까지만 기다리고 저장값을 쓴다. 토큰을 갱신할 수 있는 조회(`--refresh`, 대시보드의 r)는 오래 걸리므로 이 잠금을 쓰지 않는다(갱신에는 자기 잠금이 있다). 잡은 쪽이 죽으면 잠금이 풀려 다음이 조회한다.
- 로그인 확인(`creds.HasSaved`, macOS만): 되는 로그인으로 확인한 시각과, 로그인 Keychain 파일·`.credentials.json`의 mtime·크기만 `<이름>.login`에 적고(토큰은 적지 않음) 1분 동안, 그 파일들이 그대로일 때만 쓴다. 로그아웃 상태는 저장하지 않는다. 묻는 것도 한 번에 한 ccam만 한다.
- 답하지 않는 Keychain(3초 초과, fork 실패, `security`가 강제 종료됨)은 `creds.ErrKeychain`이다. 전에는 "로그인 없음"으로 읽혀, 바쁠 때 멀쩡한 계정이 후보에서 빠졌다. 이제 사용량은 저장값으로, 로그인은 전에 되던 것이면 되는 것으로 본다.
- `fsutil.WriteFast`는 임시 파일에 쓰고 이름을 바꾼다(fsync는 여전히 없음). 전에는 제자리에서 잘라 쓰므로 다른 ccam이 빈 캐시를 읽을 수 있었다. 한 번에 약 0.1 ms 더 든다.
- 계정 선택: `auto_switch`도 `picks.lock` 안에서 고르고 표시한다. 전에는 같은 한도에 함께 멈춘 세션들이 서로의 선택을 못 보고 모두 한 계정으로 갔다. 잠금은 남은 시간의 절반까지만 기다린다. `ccam pick`은 조회를 잠금 밖에서 먼저 한다.
- relay의 hop처럼 메모가 대화를 정해 주면 `lastConversation`은 모든 계정의 대화 폴더를 훑지 않는다. 30일 지난 작업자 기록 정리는 ccam 프로세스마다 처음 한 번만 한다.
- `ccam agent --list`는 파일 핸들 부족 등으로 기록을 못 읽으면 실패한다(권한이 없는 기록은 전처럼 건너뜀). 빠진 목록을 플러그인이 전부로 믿고 오래 두지 않게 하려는 것이다. 잠금을 시험해 볼 수 없으면 `stopped`가 아니라 도는 것으로 본다.
- 결과(30개를 동시에, 같은 임시 CCAM_HOME): `ccam pick`의 `security` 프로세스 150 → 5개(1분 안에 다시 부르면 0개), CPU 2,384 → 381 ms(다시 부르면 2,246 → 219 ms). 작업자가 없는 세션의 `ccam agent --list`는 2초(0.2.1)·10초(0.2.2)마다 → 5분마다. 실제 Claude Code에 새 플러그인을 붙여, 시작 때 한 번과 표식이 바뀐 직후 한 번만 도는 것을 확인했다. 실행 경로(`ccam <이름>`, 번갈아 1,000쌍)는 +0.12 ms(중앙값 4.11 → 4.25 ms), `BenchmarkLaunchPath`·`BenchmarkFetchCache`는 차이 없음(p=0.94, 0.70).
- 리뷰(다른 작업자): 중간 4, 낮음 4. 모두 고쳤고, 재검토에서 나온 낮음 2도 고쳤다.
- 테스트: usage `share_test.go`, creds `TestHasSavedAsksTheKeychainOnce`·`TestSilentKeychainIsNotLoggedOut`, fsutil `TestWriteFastIsNeverHalfWritten`, cli `TestAutoTargetsAtOnceSpread`·`TestAgentChangesMarkTheirCaller`·`TestAgentPrune`·`TestAgentListWhenFilesFail`, 플러그인 넷. 전체를 `-race`로, 바뀐 패키지를 linux-server·windows-server에서 돌렸다.
- 하지 않은 것: relay의 메모리 줄이기(기다리는 relay는 5~18 MB, 작은 시험 프로그램에서 가비지 정리로 줄지 않았음), 상태 줄 저장 건너뛰기(프로세스 시작 비용에 묻힘).
- 남은 것: 2분 안에 모든 계정이 한 번씩 골라졌으면 `spread`는 가장 여유 있는 계정을 다시 고른다. 동시에 30개를 고르면 계정 다섯 중 하나에 26개가 간다. 순서를 바꾸는 일이라 소유자가 정한다.

## 2026-12-25: 대시보드 위에 찍히던 MallocStackLogging 줄

- 증상(소유자): macOS에서 대시보드 위에 `ccam(<pid>) MallocStackLogging: can't turn off malloc stack logging because it was not enabled.`가 계정 수만큼 겹쳐 찍힌다.
- 원인: 환경에 `MallocStackLogging`으로 시작하는 변수가 있으면(값이 `0`이어도) macOS의 malloc이 기록 프레임워크를 불러온다. 그러면 ccam이 `security` 등을 띄우려고 fork한 자식이 exec하기 전에 이 줄을 터미널에 쓴다. 프로그램을 띄우기 전이라 `cmd.Stderr`로는 막을 수 없다.
- 고침: malloc은 `main` 전에 변수를 읽으므로, 하위 명령과 대시보드(`routeCLI`)는 이 변수가 있을 때만 변수를 빼고 자신을 다시 exec한다(`withoutMallocLogging`). 실행 경로(`ccam <이름>`)는 바뀌지 않는다. 첫 프로세스가 `main` 전에 쓰는 한 줄(`could not tag MSL-related memory…`)은 막을 수 없지만 대시보드가 그려지기 전이다.
- 테스트: app `TestDropMallocLogging`, e2e `TestMallocStackLoggingDoesNotWriteOverCcam`(macOS에서만, pty).

## 2026-12-26: 비슷한 서비스 조사 뒤의 개선

- 소유자 요청: 조사에서 나온 개선점 여섯을 1번부터 적용하고, 홈페이지에 강점을 설명하는 섹션을 둔다.
- 1번, 다른 계정으로 이어 갈 때의 계정 변경 확인 창(Claude Code 2.1.339부터): ccam에서는 뜨지 않아 바꾸지 않았다. 가짜 계정과 가짜 API로 `-p`와 대화형, `--resume <id>`와 `--fork-session`을 모두 돌려 창이 없었고, 이 Mac의 실제 기록에서도 `auto_switch`가 같은 세션 id로 옮긴 대화 100여 개가 2.1.346~2.1.358에서 바로 이어졌다(Team 좌석끼리만). 개인 요금제는 가짜 계정으로만 봤고, 2.1.341의 `claude -p` 중단은 Claude Code가 차례로 켜는 중이라 나중에 나타날 수 있다. 그때는 `--allow-account-switch`나 항상 fork가 답이다.
- 3번, 작업을 고르게 나누기: 모든 계정이 2분 안에 골라졌으면 `spread`가 `Policy.Share`로 고른다. `auto_max_usage`(없으면 100)까지 남은 여유를 (최근에 고른 수 + 1)로 나눈 값이 가장 큰 계정이고, 같으면 정책이 고른다. 그래서 `picks/<이름>`은 최근 2분의 고른 시각을 한 줄에 하나씩 담는다(옛 ccam은 mtime만 보므로 함께 써도 된다). `dropPick`은 자기 시각 하나만 지운다. 전에는 30개 중 26개가 한 계정으로 갔다(2026-12-24의 남은 것).
- 4번, 설치와 첫 설정: `ccam completion fish`. 첫 계정을 마법사로 추가하면 `Tip: run ccam migrate` 대신 바로 복사할지 묻고, y면 `ccam migrate`의 체크 목록과 계획으로 이어진다. 옵션을 준 `ccam add`는 스크립트에서도 쓰므로 전처럼 안내만 한다. 마법사에서 답하면(아니요 포함) `~/.claude`를 본 것으로 기록해 대시보드가 같은 것을 다시 묻지 않고, 대시보드에서 추가한 첫 계정은 돌아간 대시보드가 물으므로 마법사가 묻지 않는다.
- 5번: 비교 페이지에 Orca, T3 Code, cc-switch 절을 더했다(문서와 소스 확인, 설치하지 않음).
- 하지 않은 것: 2번 VS Code의 폴더별 계정(`claudeProcessWrapper`)은 이 Mac에 VS Code가 없어 확인할 수 없다. 4번의 Homebrew·winget은 바깥 저장소와 계정이 필요하다. 6번 Windows의 `auto_switch`는 대화형 claude를 끝낼 방법이 강제 종료뿐이라 두었다. 셋 다 소유자가 정한다.
- 리뷰(다른 작업자): 중간 1(`auto_max_usage`를 모두 넘으면 모델의 주간 한도를 빼고 나눔), 낮음 3(대시보드의 되풀이 질문, `dropPick` 뒤의 mtime, 도움말). 모두 고쳤다.
- 테스트: usage `TestPolicyShare`, cli `TestPickSharesManyWorkersByRoom`·`TestRecentPicks`, e2e `TestWizardOffersToCopyClaudeHome`(pty), 사이트 `the home page lists ccam's strengths…`.

## 2026-12-27: Homebrew, winget, VS Code

- 소유자 요청: 2026-12-26에 남긴 Homebrew·winget과 VS Code의 폴더별 계정을 모두 진행하고, 릴리스와 사이트 배포까지 한다.
- Homebrew: 탭 `jhyunwoo/homebrew-tap`의 `Formula/ccam.rb`(릴리스의 바이너리를 받는 formula). `scripts/homebrew.sh`가 `checksums.txt`로 쓰고 `scripts/release.sh`가 마지막에 부른다. goreleaser의 `brews`는 폐기 예정이고, cask는 서명하지 않은 바이너리에 격리 속성이 붙어 쓰지 않았다.
- `brew upgrade`는 옛 버전 폴더(`Cellar/ccam/<버전>`)를 지운다. 단축 명령, 상태 줄, 기다리는 relay가 그 안의 ccam을 가리키면 깨지므로 `fsutil.BrewLink`로 업그레이드 뒤에도 남는 `<prefix>/opt/ccam/…` 경로를 쓴다.
- `ccam update`·`ccam uninstall`은 Homebrew나 winget이 설치한 ccam을 건드리지 않고 그쪽 명령을 보여 준다(`update.Manager`).
- winget: `scripts/winget.sh`가 매니페스트를 쓴다. 새 버전마다 microsoft/winget-pkgs에 PR을 내야 하고 심사가 있어 릴리스에서 자동으로 하지 않는다. windows-server에서 `winget validate`는 통과했고, `winget install --manifest`는 관리자가 켜는 설정(LocalManifestFiles)이 꺼져 있어 해 보지 못했다. 사이트 설치 문서에는 PR이 받아들여진 뒤에 적는다.
- VS Code(1.151, 확장 2.1.358, macOS에서 격리된 HOME으로 확인): 계정마다 VS Code 프로필을 하나 두고 `claudeCode.environmentVariables`에 `CLAUDE_CONFIG_DIR`을 넣는다. 폴더와 프로필의 연결은 VS Code가 기억해 창 둘에서 두 계정이 함께 돌고 재시작해도 남는다. 계정 폴더는 `ccam list --json`의 `dir`로 알 수 있어 새 명령은 만들지 않고 안내(`guides/vs-code`)만 썼다.
  - `CLAUDE_CONFIG_DIR=… code <폴더>`: 새로 고침에는 남지만, 그 VS Code에서 나중에 여는 폴더가 모두 그 계정이 되고 재시작하면 사라진다.
  - `claudeCode.claudeProcessWrapper`: 권한 모드가 `default`로 시작하고(anthropics/claude-code#99263), 세션 삭제와 터미널 도구가 꺼진다.
  - 두 설정 모두 `machine` 범위라 프로젝트의 `.vscode/settings.json`에서는 무시된다.
- 다른 계정으로 이어 가기: VS Code 확장은 2.1.347부터 거절하고 복사본을 제안한다(#117760, 같은 Team 조직의 좌석끼리도 #118046, 오류 `stored_login_refused`). 터미널의 Claude Code에서는 2026-12-26까지 이런 거절이 없었지만, 같은 검사가 터미널에도 켜지면 `ccam next --continue`와 `auto_switch`가 막힌다. 지켜볼 것.
- 사이트 테스트 `docs sidebar lists the groups…`는 2026-12-22에 더한 `docs/skills`를 몰라 실패하고 있었다. 시작 페이지를 `docs/skills`로 바꿨다.
- 테스트: fsutil `TestBrewLink`, update `TestPackageManagerInstallRefused`, e2e `TestShortcutSurvivesBrewUpgrade`(고친 부분을 빼면 실패하는 것을 확인).

## 2026-12-27: claude-swap(realiti4/claude-swap)에 있는 기능

- 소유자 요청: claude-swap이 하는 일을 ccam도 하게 한다. 비교와 요구 사항은 docs/superpowers/specs/2026-12-27-claude-swap-parity-design.md.
- 소유자가 넣지 않기로 한 것: 한도 전에 정한 사용률에서 옮기기(`cswap auto`), 로그인을 복사하는 일(제자리 switch, export/import). 메뉴 막대는 따로 앱을 만들지 않고 SwiftBar 플러그인으로 한다.
- 더한 명령: `ccam config`, `ccam desktop`, `ccam menubar`, `ccam tokens`, `ccam usage import`·`--usable-first`, `ccam add --token-from`. 예약 이름 `config`·`desktop`·`menubar`·`tokens`(이 이름의 계정은 `ccam run <이름>`으로 연다).
- 계정 설정 `skip_auto`·`max_usage`와 전역 `auto_max_weekly`. `auto_max_weekly`를 정하면 `auto_max_usage`·`max_usage`는 5시간 창에만 쓴다. 번호(slot)를 바꾸면 config.toml의 계정 순서도 번호를 따른다.
- `ahead of pace`: 주간 사용률이 지나간 시간 비율보다 15%p 이상 높을 때. 첫 24시간에는 보이지 않는다.
- 다른 컴퓨터의 사용량은 `state/usage/<이름>.import.json`, 조회를 멈추는 시각은 `<이름>.hold`에 둔다. 한도 표시는 풀지 않는다.
- `ccam menubar`는 5분마다 새로 고친다. 늘 떠 있는 메뉴가 1분마다 모든 계정을 조회하지 않게 하려는 것이다.
- `ccam tokens`: Claude Code 2.1.346~2.1.358은 다른 계정이 같은 세션 id로 대화를 이어도 `session-owner` 행에 처음 계정을 그대로 적는다. 이 Mac에서 `auto_switch`가 옮긴 대화 34개를 세어 확인했다(모두 옮긴 뒤에도 행이 있고, 계정이 바뀐 것은 없음). 그래서 ccam이 옮길 때 `state/moves/<세션 id>`에 시각과 계정을 적고(180일 보관, rename·remove를 따라감) 그 기록으로 센다. 기록을 남기기 전에 `auto_switch`가 옮긴 대화는 이어 가기 프롬프트부터 `?`로 센다. `ccam <다른 계정> --resume <id>`로 직접 이은 대화는 흔적이 없어 처음 계정으로 센다. 하위 에이전트 파일에는 이 행이 없어(800개 확인) 세션의 계정으로 센다. 파일을 동시에 읽어 이 Mac의 24시간치가 19초에서 2.7초가 됐다.
- 리뷰(다른 작업자 둘)에서 고친 것: setup-token·API 키 세션의 토큰이 그 안에서 띄운 다른 계정과 launch 파일로 넘어감(API 키는 전부터 그랬음), 풀린 한도가 import 뒤에 다시 100%가 됨, 오래된 파일을 다시 import하면 새 값으로 침, setup-token 계정이 모든 조직의 자동 선택에 들어감(이제 `--cross-org`나 `cross_org`가 있어야 함), 상태 줄 값의 나이로 나간 옛 모델 창, 대시보드 삭제 창의 Desktop 안내, 맞는 행이 없을 때의 `--hold 0`. 그대로 둔 것: `ccam add`가 빈 번호를 받아도 목록 끝에 붙는 것, `--usable-first`가 API 키 계정을 맨 뒤에 두는 것.
- 하지 않은 것: setup-token 계정의 사용량을 작은 요청으로 재기(claude-swap의 usage_probe). `rate_limit_event`의 창별 필드가 `-p`에서 나오는지 실제 토큰 없이 확인할 수 없었다.
- 확인하지 못한 것: 실제 Claude Desktop 창, SwiftBar에 보이는 모습, 실제 setup-token 계정(docs/manual-qa.md).

## 2026-12-29: 시간별 토큰 탭, ccusage는 bun 먼저

- 소유자 요청: 대시보드에서 1시간당 토큰 사용량의 추이를 보고 시간별로 기록한다. `ccam ccusage`는 컴퓨터에 bun이 있으면 bun을 쓴다.
- 대시보드에 `Tokens` 탭(Agents 다음)을 더했다. 위는 막대 차트, 아래는 표(보낸 토큰, 받은 토큰, 캐시 비율, 요청 수)다. `d`는 시간별·날짜별, `a`는 모든 계정·한 계정, `r`은 다시 세기. 높이가 22줄보다 작은 터미널에서는 차트를 뺀다.
- 세는 방법은 `ccam tokens`와 같다(`tokens.read`를 함께 쓴다). 이 Mac의 30일치가 `ccam tokens --hours 720`의 계정별 합과 같은 것을 확인했다(차이는 재는 사이에 돌던 세션뿐).
- 기록은 `state/token-hours.json`에 둔다(시각, 계정, 숫자, 그리고 대화 폴더마다 마지막으로 읽은 시각). Claude Code가 30일 지난 대화를 지우기 때문이다. 탭을 열거나 `r`을 누를 때 폴더마다 마지막으로 읽은 시각의 한 시간 전부터 다시 센다. 응답은 다 끝난 뒤에 적히므로 앞 시간 것이 늦게 나타날 수 있어서다. 처음 보는 폴더는 30일을 읽는다. 이 Mac에서 처음 14~17초, 그다음은 1초 안에 끝났다. 상주 프로세스는 두지 않으므로 대화가 지워지기 전에 탭을 열어야 빈 곳이 없다.
- 저장된 시간은 요청 수가 같거나 더 많은 집계로만 바꾸고 지우지 않는다(5만 개를 넘으면 오래된 것부터 뺀다). 지운 계정, 지워진 대화, 틀린 시계가 기록을 없애지 못하게 하려는 것이다.
- 계정 이름을 바꾸면 기록도 따라가고, 세는 사이에 바뀌면 다시 센다. 지운 계정의 것은 `?`로 합친다. 마지막으로 센 뒤 지우기 전까지 쓴 것은 기록되지 않는다. 읽을 수 없는 기록 파일은 덮어쓰지 않고 오류를 보여 준다. `--dry-run`은 세기만 하고 저장하지 않는다.
- 시간은 지역 시각의 정시부터다. 인도처럼 30분 어긋난 시간대에서 날짜가 자정에 바뀌게 하려는 것이다.
- 탭이 9개가 되어 80칸에서는 이름 사이를 한 칸으로 줄인다. 탭 줄 끝의 표시(`auto_switch` 등)가 모두 들어가지 않을 때도 그렇게 하므로, `auto_switch` 표시는 전보다 좁은 92칸부터 보인다.
- ccusage 실행 순서를 bun → 설치된 ccusage → npx로 바꾸고 `bun x --bun ccusage`로 부른다. ccusage의 첫 줄이 `node`라서 `--bun`이 없으면 bun이 있어도 Node.js가 뜬다(bun 1.4.5, ccusage 20.1.5로 확인). `bun x`는 PATH에 설치된 ccusage가 있으면 새로 받지 않고 그것을 실행한다(npm으로 설치한 것과 스크립트로 확인). 그래서 설치된 ccusage도 bun이 있으면 ccam의 폴더에서 시작하고, 상대 경로 `--config`는 전체 경로로 넘어간다. WSL에서 PATH의 첫 ccusage가 Windows 것이면 `bun x`가 그것을 고르므로, 그때는 Linux의 ccusage를 직접 실행하고 없으면 PATH를 보지 않는 `bun x --bun ccusage@latest`를 쓴다.
- 리뷰(다른 작업자)가 찾은 8건을 고쳤다: 나중에 더한 계정의 지난 30일이 빠짐, 지운 계정의 마지막 한두 시간이 사라짐, 시계가 한 번 틀리면 저장된 기록이 지워짐, 시계가 빨랐던 동안의 빈 곳, 세는 사이에 바뀐 이름, WSL의 Windows ccusage, 30분 어긋난 시간대의 날짜, 자정이 없는 날의 날짜.

## 2026-12-29: 토큰을 달러로 환산

- 소유자 요청: 쓴 토큰을 보여 줄 때 달러로 환산한 금액도 보여 준다. `ccam tokens`(계정별·프롬프트별 `COST`, `--json`은 `cost_usd`·`unpriced_calls`)와 대시보드 Tokens 탭(`Cost` 열, 24시간·7일 합계)에 더했다. 차트는 그대로 토큰이다.
- 금액은 요청마다 Claude API 정가로 계산해 더한다. 구독은 토큰당 청구되지 않으므로 견주어 보는 값이다. 입력, 캐시 읽기, 캐시 쓰기(5분 1.25배, 1시간 2배), 출력을 따로 치고, fast mode(2배), 미국 전용 추론(1.1배), Haiku 5.5의 10만 토큰 초과 프롬프트(5배)를 반영한다. 웹 검색처럼 토큰이 아닌 요금은 넣지 않는다.
- 단가표는 `internal/tokens/cost.go`의 `priceOf`에 있다(https://platform.claude.com/docs/en/about-claude/pricing). 새 모델이 나오거나 값이 바뀌면 표와 `PricesAsOf`를 함께 고친다. 표에 없는 모델의 요청은 금액에서 빼고 `+`를, 모두 그러면 `-`를 보인다.
- 가격은 실행 중에 받아 오지 않는다(소유자 결정, 2026-12-30). 새 모델이 나오거나 가격이 바뀔 때마다 단가표를 고쳐 ccam의 새 버전을 낸다. Claude API의 모델 목록에는 가격이 없고, 공식 가격 페이지를 하루 한 번 읽는 방법은 쓰지 않기로 했다.
- 단가표를 바꾼 버전은 지난 30일의 금액도 새 가격으로 다시 계산한다(요청한 날의 가격을 따로 두지 않는다).
- `state/token-hours.json`에 금액과, 대화 폴더마다 금액을 계산한 `PricesAsOf`를 함께 적는다. 이 값이 다르면(금액이 없던 파일도) 지난 30일을 한 번 다시 읽어 금액을 채운다. 금액이 없는 더 오래된 시간이 있으면 거기까지 읽는다. 이미 센 시간에는 요청 수와 토큰 수가 같을 때 금액만 넣는다. 그 사이 로그인이 바뀐 계정의 요청이 다른 계정으로 다시 들어가 두 번 세어지지 않게 하려는 것이다.
- 0.31.0 이하의 ccam이 같은 파일에 저장하면 금액이 빠진다. 다음에 셀 때 다시 채우지만, 대화가 이미 지워진 시간은 `-`로 남는다. 업데이트 뒤에도 예전 대시보드를 켜 둔 때의 일이라 그대로 둔다.
- 이 Mac에서 확인: 24시간치 11,035건의 합이 공식 가격표를 읽어 따로 계산한 값과 같았다($1,610.47). 저장돼 있던 1,372시간에 모두 금액이 채워졌고 토큰 수는 그대로였다(다시 읽는 데 25초, 그다음은 1초).
- 리뷰(다른 작업자)가 찾은 6건 중 5건을 고쳤다: 가격이 바뀔 때 없던 폴더의 금액이 빠짐, 세는 사이 예전 ccam이 저장하면 금액이 빠짐, 30일보다 오래된 대화를 읽지 않음, 옛 파일과 이름 바꾸기를 확인하지 못하던 테스트, 금액이 길 때 어긋나는 열. 나머지 하나는 위에 적은 0.31.0 이하 ccam의 한계다.

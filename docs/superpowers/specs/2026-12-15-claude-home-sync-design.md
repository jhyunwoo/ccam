# ~/.claude 변경을 모든 계정에 반영 (대시보드)

2026-12-15. 소유자가 승인한 설계(한 번 묻고 반영하는 방식)를 적은 문서다. "내 결정"이라고 표시한 것은 대화에서 정하지 않고 설계자가 정한 것이다.

## 왜

AI 도구(herdr, find-skills 같은)는 Claude Code를 쓰는 사람의 `~/.claude`에 스킬·훅·MCP 서버를 자동으로 설치한다. 이 도구들은 ccam의 계정 폴더를 모르기 때문에, 새로 설치된 것이 ccam 계정에서는 보이지 않는다. 지금은 `ccam migrate`를 직접 돌리거나 손으로 옮겨야 한다. 목표는 `ccam`으로 대시보드를 열 때 `~/.claude`에서 바뀐 점을 찾아, 한 번 물어본 뒤 ccam에 등록된 모든 계정에 넣는 것이다.

## ccam이 계정별 설정을 두는 곳

이 기능이 어디를 읽고 어디에 쓰는지 판단하는 기준이다. 경로는 기본값이고, `XDG_CONFIG_HOME`·`XDG_DATA_HOME`·`XDG_STATE_HOME`을 따른다(테스트는 `CCAM_HOME`).

| 무엇 | 위치 | 계정별인가 |
| --- | --- | --- |
| 계정 목록, 그룹, 폴더 규칙, 설정(`auto_strategy` 등) | `~/.config/ccam/config.toml`의 `[[profile]]`, `[[group]]` | 파일 하나에 모든 계정 |
| 계정 폴더(Claude Code의 `CLAUDE_CONFIG_DIR`) | `~/.local/share/ccam/profiles/<이름>/`. `folder` 값이 있으면 그 폴더(`ccam import`로 등록한 폴더, 이름을 바꾼 macOS 계정) | 계정마다 하나 |
| 로그인 | 계정 폴더의 `.credentials.json`. macOS는 키체인(계정 폴더 경로로 이름 붙인 항목) | 항상 계정별, 공유하지 않음 |
| 계정 정보, 사용자 MCP 서버, 폴더별 설정과 캐시 | 계정 폴더의 `.claude.json` | 항상 계정별 파일 |
| `settings.json`, `keybindings.json`(settings 항목) | 계정 폴더 안 | 그 항목을 공유하는 그룹이 있으면 그룹 폴더로 가는 링크, 없으면 계정 폴더의 실제 파일 |
| `CLAUDE.md`(memory 항목) | 계정 폴더 안 | 위와 같음 |
| `agents/` `commands/` `skills/` `plugins/` `output-styles/` `rules/`(extensions 항목) | 계정 폴더 안 | 위와 같음 |
| `projects/` `history.jsonl` `file-history/` `tasks/` `paste-cache/`(history 항목) | 계정 폴더 안 | 위와 같음 |
| 그 밖의 것(`sessions/`, `cache/`, `backups/` 등) | 계정 폴더 안 | 항상 계정별 |
| 그룹이 공유하는 실제 파일 | `~/.local/share/ccam/groups/<그룹 폴더>/` | 그룹의 모든 계정 |
| 그룹의 MCP 서버 | 그룹 폴더의 `mcp.json`. 기본(flag 방식)은 실행할 때 `--mcp-config`로 넘기고, `mcp_strategy = "sync"`면 각 계정의 `.claude.json`에 복사한다 | 그룹의 모든 계정 |
| 덮어쓰기 전 백업 | 덮어쓴 폴더의 `.ccam-backup/<시각>/` | 대상마다 |
| 계정별 상태 | `~/.local/state/ccam/` 아래 `usage/<이름>.json`(사용량), `last-used/<이름>`, `mcp/<이름>/`(sync 기록), `locks/profile-<이름>/`(실행 중 표시), `handoff/`, `agent/` | 계정마다 |

공유 가능한 경로는 `share.Layout`(허용 목록)에만 있다. `.credentials.json`과 `.claude.json`은 `share.Never`라서 어떤 그룹에도 들어가지 않는다. 지금 소유자의 계정 다섯 개(c1, c2, c3, c4, cj)는 모두 그룹 `default`에서 mcp·settings·memory·extensions·history를 공유한다. 그래서 각 계정 폴더의 해당 경로는 모두 `groups/default/`로 가는 링크다.

이 기능은 새 파일 하나를 쓴다: `~/.local/state/ccam/claude-home.json`(`~/.claude`를 마지막으로 본 상태, 아래 참고).

## 목표

- 대시보드를 열면 화면을 막지 않고 뒤에서 `~/.claude`와 `~/.claude.json`을 지난번에 본 상태와 비교한다.
- 다루는 것: settings 항목(`settings.json`, `keybindings.json`), memory 항목(`CLAUDE.md`), extensions 항목(`agents/` `commands/` `skills/` `plugins/` `output-styles/` `rules/`), `~/.claude.json`의 사용자 MCP 서버.
- 실제로 바뀌는 게 있을 때만 바뀔 목록을 보여 주고 "모든 계정에 반영할까요?"라고 한 번 묻는다.
- 반영 대상은 그 항목을 공유하는 그룹마다 하나, 그리고 어느 그룹에서도 그 항목을 받지 않는 계정마다 그 계정 폴더 하나다.

## 하지 않는 것

- `~/.claude`에서 지워진 것은 계정에서 지우지 않는다.
- 대화 기록(history 항목)은 다루지 않는다.
- `share.Layout`에 없는 것(`~/.claude/hooks/` 같은 폴더)은 복사하지 않는다. 훅 설정은 `settings.json`으로 넘어가고, 훅 스크립트는 `~/.claude`에 그대로 있으며 설정이 절대 경로로 가리킨다.
- `skills/synced/`(claude.ai에서 계정별로 동기화한 스킬)는 복사하지 않는다. Claude Code가 계정마다 관리한다. (내 결정)
- `ccam <이름>` 실행 경로(10 ms)는 바꾸지 않는다. 새 명령이나 config.toml 옵션도 만들지 않는다. 손으로 복사하는 길은 지금처럼 `ccam migrate`다.

## 절대 하면 안 되는 것

- `~/.claude`와 `~/.claude.json`에 무엇이든 쓰기. 읽기만 한다.
- 계정 쪽에서 스스로 바꾼 파일을 덮어쓰기(아래 규칙).
- `.credentials.json`·`.claude.json` 파일 자체나 MCP 로그인(`mcpOAuth`)을 복사하기.
- 실행 중인 계정의 `.claude.json`에 쓰기. Claude Code가 그 파일을 메모리에 들고 있다가 통째로 다시 쓰기 때문이다.

## 방법 비교

1. **물어보지 않고 자동 반영.** 가장 편하지만, 몰래 들어온 훅이나 MCP 서버(명령을 실행한다)도 묻지 않고 모든 계정에 퍼진다.
2. **바뀐 게 있을 때 한 번 묻기.** 소유자가 고른 방법이다. 바뀐 게 있을 때만 창이 뜨니 번거롭지 않고, 원치 않는 훅이 퍼지는 것을 막는다.

바뀐 점을 찾는 방법도 비교했다(내 결정).

- **지난번 상태를 기록해 두고 비교(고름).** `~/.claude` 쪽 변경과 계정 쪽 변경을 구별할 수 있다. 그래서 거절한 변경을 다시 묻지 않고, 계정 쪽 수정을 덮어쓰지 않는다.
- **매번 그룹과 직접 비교.** 기록이 필요 없지만, 계정 쪽에서 바꾼 파일과 `~/.claude`에서 바뀐 파일을 구별하지 못한다. 거절한 차이도 열 때마다 다시 묻는다.
- **파일 감시(상주 프로세스).** ccam에는 상주 프로세스가 없고, 소유자는 대시보드를 열 때라고 정했다.

## "바뀐 것"을 정하는 규칙 (내 결정)

- `claude-home.json`은 `~/.claude`의 다루는 경로 아래 파일마다 크기, 수정 시각, sha256을 기록한다. MCP 서버는 이름별 정의의 해시를 기록한다. 크기나 수정 시각이 그대로인 파일은 다시 해시하지 않는다.
- 파일이 새로 생겼거나 해시가 달라졌으면 "바뀐 것"이다. 기록이 없으면(처음) 모든 파일을 바뀐 것으로 본다.
- 바뀐 파일마다, 대상마다 이렇게 한다.
  - 대상에 없으면 복사한다.
  - 대상이 새 내용과 같으면 아무것도 하지 않는다.
  - 대상이 지난번에 본 `~/.claude`의 내용과 같으면(계정 쪽에서 바꾸지 않았으면) 백업한 뒤 덮어쓴다.
  - 그 밖의 경우(계정 쪽에서 바꿨거나, 처음이라 알 수 없으면):
    - `settings.json`, `keybindings.json`: JSON으로 합친다. 같은 값이 다르면 대상 쪽을 남기고, 배열은 합집합이다(`ccam migrate`의 merge JSON과 같다).
    - `plugins/installed_plugins.json`, `plugins/known_marketplaces.json`: `share.MergeRegistry`로 합치고 절대 경로를 대상의 `plugins/`로 고친다.
    - 나머지 파일: 대상 것을 그대로 두고, "계정 쪽에서 바꾼 파일 N개는 그대로 둠"이라고 알린다.
- MCP 서버는 새로 생겼거나 정의가 바뀐 것만 다룬다. 대상에 없으면 넣고, 대상이 지난번 정의와 같으면 바꾸고, 그 밖에는 대상 것을 둔다.
- 대상이 실제로 바뀌는 것이 하나도 없으면 창을 띄우지 않고 기록만 새로 한다.
- 링크를 따라가면 `~/.claude` 쪽 경로가 대상 안에 있는 경우는 건너뛴다(`~/.claude`를 그 자리에 등록한 계정, 또는 `~/.claude`의 항목이 그룹으로 가는 링크인 경우).

## 반영 대상 (내 결정 포함)

- config.toml에서 그 항목을 공유하고 계정이 한 명 이상인 그룹마다 그룹 폴더. MCP는 그 그룹의 `mcp.json`에 lock을 잡고 쓴다(`mcp.Update`).
- 그 항목을 어느 그룹에서도 받지 않는 계정마다 그 계정 폴더(`profile.Dir`). MCP는 그 계정의 `.claude.json` 사용자 서버에 Claude Code의 lock을 잡고 백업한 뒤 쓴다(`mcp` 패키지의 `editServers`). 계정이 실행 중이면 그 계정의 MCP만 건너뛰고, 그 서버는 기록하지 않아 다음에 다시 묻는다.
- 덮어쓰거나 합치기 전에는 대상의 `.ccam-backup/<시각>/`에 백업한다.
- 플러그인 목록의 절대 경로는 대상의 `plugins/`를 가리키도록 고친다(`ccam migrate`와 같다).

## 대시보드에서 보이는 것

- `Init`에서 새 릴리스 확인처럼 뒤에서 확인을 시작한다. 화면은 기다리지 않는다.
- 바뀔 것이 있고 다른 창이 열려 있지 않으면 이 창을 연다(다른 창이 열려 있으면 닫힌 뒤에 연다).

```
 ──────────────────────────────────────────────
  ~/.claude changed

  Since ccam last looked, ~/.claude gained:
    skills/         new: ego-browser, find-skills
    settings.json   adds hooks.SessionStart
    MCP servers     new: linear
  Copy them into every account (c1, c2, c3, c4, cj)?

  ❯ 1. Copy into every account
    2. No, skip these changes
```

- 항목별로 한 줄씩 보여 준다. 폴더 항목은 맨 위 이름(스킬 폴더 이름 등)을 몇 개까지 보여 주고 나머지는 "+N more"로 줄인다. `settings.json`은 합친 뒤 대상에서 새로 생기거나 바뀌는 키를 두 단계까지 보여 준다(예: `hooks.SessionStart`). `CLAUDE.md`는 "changed", MCP는 "new: …"와 "changed: …"다. 대상마다 다르면 합쳐서 보여 준다.
- 1을 고르면 반영하고, 알림 줄에 "copied from ~/.claude into c1, c2, c3, c4, cj"를 띄운다. 그대로 둔 파일이나 실행 중이라 건너뛴 계정이 있으면 덧붙인다.
- 2를 고르면 지금 상태를 기록해서 같은 변경은 다시 묻지 않고, 알림 줄에 "ccam asks again when ~/.claude changes"를 띄운다.
- esc는 아무것도 기록하지 않고 닫는다. 다음에 열 때 다시 묻는다(실수로 누른 esc 때문에 변경을 잃지 않게. 내 결정).
- 확인 중 오류(읽을 수 없는 `~/.claude.json` 등)는 알림 줄에 오류로 보여 준다. 반영 중 오류도 그렇고, 그때는 기록하지 않는다.
- 모든 출력은 영어다(CLAUDE.md 규칙).

## 제약

- 파일 쓰기는 `fsutil.AtomicWrite`, 복사는 `fsutil.CopyFile`·`copyMissing`과 같은 방식으로 한다. 공유 가능한 경로는 `share.Layout`에서만 고른다.
- 패키지 `init()`에서 파일에 접근하지 않는다. 새 의존성은 없다.
- 실행 경로(`ccam <이름>`)에는 아무것도 더하지 않는다. 확인은 대시보드에서만, 화면 밖에서 돈다. 소유자의 `~/.claude`는 파일이 3,300개쯤이고, lstat만 하면 수십 ms다.
- 테스트는 `CCAM_HOME` 아래 가짜 home에서만 돈다. 진짜 `~/.claude`와 `~/.local/share/ccam`은 건드리지 않는다.
- Windows에서도 같은 방식으로 동작한다(경로만 다름).

## 구현자에게 맡기는 것

- 새 패키지 이름과 나누는 방법(`ccam migrate`의 `Build`/`Apply`를 재사용할지, 같은 원칙으로 새로 짤지).
- 기록 파일의 정확한 JSON 모양.
- 창에 보이는 이름 개수 제한과 줄바꿈.
- 문서: 사이트의 대시보드 페이지(또는 migrate 페이지)에 이 기능 설명, `site/content/en/docs/how-it-works.md`의 "Files ccam keeps"에 새 기록 파일, `docs/PLAN.md`에 결정 기록, 29개 언어 번역.

---
title: ccam으로 Remote Control 쓰기
description: "ccam <name> rc로 원하는 계정의 Claude Code Remote Control을 시작하는 법, 적용되는 옵션, 공유 MCP 서버 복사를 묻는 이유, 문제 해결 방법을 다룹니다."
updated: 2026-11-29
order: 3
translation: reviewed
sourceHash: "e00b1dda83c0"
---

`ccam work rc`는 `work` 계정으로 Claude Code의 Remote Control을 시작하므로, 이 컴퓨터의 세션을 claude.ai/code나 Claude 모바일 앱에서 조작할 수 있습니다. 동작은 `claude rc`와 같고 한 가지만 다릅니다. 계정이 MCP 서버를 공유하고 있으면, Remote Control 세션이 서버를 읽는 곳은 계정의 `.claude.json`뿐이므로 ccam이 그 파일에 서버를 복사할지 한 번 묻습니다.

## 시작하기

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc`는 `work` 계정으로 Remote Control을 시작하고, `ccam 2 rc`는 `ccam list`에서 2번인 계정으로 시작합니다. `remote-control`은 `rc`의 긴 이름입니다. [단축 명령](/features/shortcuts)도 똑같이 동작해서 `ccwork rc`는 `ccam work rc`와 같습니다. 작업할 폴더에서 명령을 실행한 뒤, `work`와 같은 Claude 계정으로 로그인한 claude.ai/code나 Claude 앱을 여세요.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

`rc` 뒤의 옵션은 그대로 Remote Control에 넘어갑니다. `--name laptop`은 claude.ai/code에 보일 세션 이름을 정하고, `--spawn worktree`는 새 세션마다 git worktree를 따로 만들어 시작합니다([Remote Control 옵션](#remote-control-options)).

```sh
ccam --dry-run work rc
```

계정 이름 앞에 `--dry-run`을 쓰면 실행하지 않고 명령만 출력합니다([ccam 옵션](#ccam-options-and-settings)).

## 옵션

여기서는 두 종류의 옵션이 만납니다. 계정 이름 앞에 쓰거나 ccam 설정에 두는 ccam의 옵션과, `rc` 뒤에 써서 그대로 Claude Code에 넘어가는 Remote Control의 옵션입니다.

### ccam 옵션과 설정

| 옵션이나 설정 | 동작 | 기본값 |
| --- | --- | --- |
| `--dry-run`(계정 이름 앞) | 환경 변수와 명령, 그리고 MCP 안내가 있으면 그것까지 출력합니다. 묻지도 복사하지도 않습니다 | 꺼짐 |
| `~/.config/ccam/config.toml` 맨 위의 `mcp_strategy = "sync"` | Remote Control이든 아니든 실행할 때마다 그룹 서버를 `.claude.json`에 복사하므로 묻는 일이 없습니다 | `"flag"` |
| `ccam group leave <group> work` | MCP를 공유하는 그룹에서 계정을 뺍니다. 그룹 서버가 계정 자신의 서버로 `.claude.json`에 복사되므로 Remote Control에서도 쓸 수 있고 묻지도 않습니다. `--fresh`를 주면 계정 자신의 서버만 가지고 시작합니다 | `default`에 속함 |

계정이 MCP 서버를 공유하는데 `.claude.json`에 그룹의 현재 서버 목록이 없거나 복사한 서버가 사라졌으면, ccam이 `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`라고 묻습니다. `y`면 복사하고, `N`이나 Enter면 서버 없이 시작합니다.

### Remote Control 옵션

`rc` 뒤의 모든 것은 Claude Code의 것입니다. 아래는 Claude Code 2.1.304의 `claude remote-control` 옵션이며, 쓰고 있는 버전의 목록은 `ccam work rc --help`로 볼 수 있습니다.

| 옵션 | 동작 |
| --- | --- |
| `--name <name>` | claude.ai/code에 표시할 세션 이름 |
| `--remote-control-session-name-prefix <prefix>` | 자동으로 만드는 세션 이름의 접두사(기본값: 호스트 이름) |
| `-c`, `--continue` | Remote Control이 이 폴더에 마지막으로 기록한 세션에 다시 붙습니다(약 4시간 이내) |
| `--session-id <id>` | 특정 세션에 다시 붙습니다 |
| `--permission-mode <mode>` | 새 세션의 권한 모드: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk`, `plan` |
| `--spawn <mode>` | `same-dir`(기본값), `worktree`(세션마다 git worktree), `session`(세션 하나, 세션이 끝나면 종료) |
| `--capacity <N>` | `same-dir`와 `worktree` 모드의 최대 동시 세션 수(기본값 32) |
| `--[no-]create-session-in-dir` | 시작할 때 현재 폴더에 첫 세션을 만듭니다(기본값 켜짐) |
| `--[no-]chrome` | 새 세션에서 Claude in Chrome을 씁니다(기본값 꺼짐) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | 디버그 출력과 자세한 출력 |

ccam은 Claude Code와 같은 방식으로, 옵션과 그 값을 건너뛰며 Claude Code의 명령을 읽습니다. 그래서 `ccam work rc --name laptop`도 `ccam work --model opus rc`도 Remote Control을 시작합니다. ccam이 모르는 옵션은 값이 없는 옵션으로 보므로, 확실하게 하려면 계정 이름 바로 뒤에 `rc`를 쓰세요.

## ccam이 하는 일

실행은 평소와 같은 경로를 거치며([계정 전환](/features/launch)), MCP 단계 하나만 다릅니다.

<!-- motion:launch-rc -->

1. 다른 실행처럼 계정을 찾고, 공유 링크를 확인하고, `claude`를 찾습니다.
2. 명령이 `rc`나 `remote-control`인 것을 보고 `--mcp-config`를 넣지 않습니다.
3. 계정이 MCP 서버를 공유하면, 그룹의 `mcp.json`을 `~/.local/state/ccam/mcp/work/`의 `sync-stamp`와 비교하고, 그룹 서버가 모두 `.claude.json`에 남아 있는지 확인합니다. `.claude.json`에 이미 현재 서버가 있거나 그룹에 서버가 없으면 바로 6단계로 갑니다.
4. 그렇지 않으면 세션에서 빠질 서버를 알려 줍니다.

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. `y`면 `.claude.json`을 백업하고, Claude Code 자체 잠금을 잡고, 그룹 서버를 `mcpServers`에 넣으며 계정의 다른 서버는 그대로 둡니다. 계정에 그룹 서버와 같은 이름의 자기 서버가 있으면 계정 쪽을 두고 그 사실을 알립니다. `N`이거나, 터미널이 없거나, 계정이 실행 중이면 아무것도 바꾸지 않고 그 사실을 알립니다.

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. 세션을 기록하고, `CLAUDE_CONFIG_DIR`을 계정 폴더로 정하고, `exec`로 자신을 `claude rc`로 바꿉니다.

그 뒤 Remote Control은 서버로 계속 실행됩니다. 서버가 시작하는 세션은 모두 그 프로세스의 자식이므로 `work`로 실행됩니다. `work`의 로그인, 설정, 대화 기록을 쓰고, 사용량은 `work`의 한도에서 빠집니다. ccam이 시작한 Remote Control 서버가 실행 중인 동안에는 그 계정을 실행 중으로 봅니다. 일반 `claude remote-control`로 시작한 서버는 세션이 있을 때만 실행 중으로 셉니다. 아직 세션이 없는 서버는 ccam이 알 수 없습니다.

미리 보기에서 차이가 보입니다. 평소 실행은 그룹 서버를 인자로 넘기지만, Remote Control은 넘기지 않습니다.

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## 이렇게 동작하는 이유

**Remote Control은 `--mcp-config`를 받지 않습니다.** 평소 실행에서 ccam은 그룹 서버를 `--mcp-config=<path>`로 Claude Code에 넘기고, Claude Code의 파일에는 쓰지 않습니다. 그런데 `claude remote-control`은 명령 이름 앞의 이 옵션을 거부하고 뒤에서는 아무 옵션도 받지 않습니다. 그래서 ccam 0.6.0 이전에는 MCP 서버를 공유하는 계정마다 `ccam work rc`가 실패했습니다. 지금은 ccam이 이 옵션을 빼고 실행합니다.

**세션은 `.claude.json`에서만 서버를 읽습니다.** Remote Control이 시작하는 세션은 명령줄의 옵션을 물려받지 않으며, 사용자 MCP 서버를 찾는 곳은 계정의 `.claude.json` 하나뿐입니다. 이 파일에는 계정의 로그인 정보와 폴더별 상태도 들어 있어서, `settings.json`처럼 공유 사본에 링크할 수 없습니다. 세션에 공유 목록을 주는 방법은 서버를 이 파일에 복사하는 것뿐입니다.

**쓰기 전에 묻습니다.** 기본 플래그 방식에서 ccam은 실행할 때 `.claude.json`을 건드리지 않습니다. Remote Control은 그 파일에 써야 하는 유일한 실행이므로 먼저 묻고, 백업을 남기고, `mcpServers` 말고는 아무것도 건드리지 않습니다(실행 밖에서는 MCP 공유에서 빠지거나 다시 들어올 때와 `ccam mcp import`도 계획에 나온 대로 이 파일에 씁니다).

**계정이 실행 중일 때는 쓰지 않습니다.** Claude Code는 세션 중에 `.claude.json`을 다시 쓰므로, 밖에서 바꾼 내용은 사라지거나 덮어써집니다. 그래서 다른 Remote Control 서버나 ccam 없이 시작한 Claude Code를 포함해, 계정의 세션이 하나라도 실행 중이면 복사를 건너뜁니다.

**변경마다 한 번만 묻습니다.** 복사한 뒤에는 `sync-stamp`에 그룹 `mcp.json`의 수정 시각이 기록됩니다. ccam은 `ccam mcp add` 뒤처럼 그 파일이 바뀌거나, 복사한 서버가 `.claude.json`에서 사라졌을 때만 다시 묻습니다. `N`으로 답하면 아직 사본이 없으므로 Remote Control을 실행할 때마다 묻습니다.

**`ccam mcp`가 사본을 최신으로 유지합니다.** 이름이 겹치면 `.claude.json`의 항목이 `--mcp-config`보다 이기므로, 오래된 사본은 평소 실행에서도 새 정의를 가리게 됩니다. 그래서 `ccam mcp add`, `add-json`, `remove`, `import`와 `ccam migrate`는 실행 중이지 않은 모든 계정의 사본을 고치고, 사본이 바뀌면 알려 줍니다.

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**터미널이 없으면 답은 '아니요'입니다.** Remote Control은 스크립트, 서비스, `nohup`처럼 답할 사람이 없는 곳에서 자주 실행됩니다. 이때 ccam은 기다리지 않고 서버 없이 시작합니다.

## 문제와 해결 방법

### Remote Control 세션에 공유 MCP 서버가 없습니다

질문에 `N`으로 답했거나, 터미널이 없었거나, 계정이 실행 중이었습니다. Remote Control을 멈추고, 그 계정의 다른 세션을 닫은 뒤, 터미널에서 `ccam work rc`를 다시 실행해 `y`로 답하세요. 더 묻지 않게 하려면 `~/.config/ccam/config.toml`에 `mcp_strategy = "sync"`를 두세요. 이미 실행 중인 세션의 서버는 바뀌지 않으므로, 복사한 뒤에는 새 세션을 시작하세요.

### "Account work is running, so its .claude.json is left alone"

평소의 `ccam work`, 단축 명령, 다른 Remote Control 서버처럼 `work`의 세션이 아직 열려 있습니다. 그 세션을 끝내고 `ccam work rc`를 다시 실행하세요. 다른 계정의 세션은 상관없습니다.

### ccam이 매번 묻습니다

아직 서버를 복사하지 않았기 때문입니다. `y`로 한 번 답하거나 `mcp_strategy = "sync"`를 두세요. Remote Control에서 서버를 아예 쓰지 않으려면, 서버를 남기지 않고 그 계정의 MCP 공유를 멈추세요. `ccam group leave default work --fresh`를 쓰거나, 그 계정이 속하지 않은 별도 그룹에서 MCP를 공유하면 됩니다. 옵션 없는 `ccam group leave`는 그룹 서버를 계정의 `.claude.json`에 복사하므로 Remote Control에 서버가 생깁니다.

### `ccam work rc`가 `--mcp-config` 관련 오류와 함께 바로 실패합니다

ccam이 0.6.0보다 오래되어 Remote Control에 `--mcp-config`를 넘기고 있습니다. `ccam update`를 실행하세요. 최신 ccam에서 같은 오류가 난다면, 값이 있는 모르는 옵션이 `rc` 앞에 있어 ccam이 그 값을 명령으로 잘못 읽은 것입니다. `rc`를 계정 이름 바로 뒤에 쓰세요.

### `ccam mcp`로 바꾼 내용이 Remote Control에 반영되지 않습니다

`ccam mcp add`와 `remove`는 실행 중이지 않은 계정의 사본만 고치고, 그 사실을 알립니다. `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Remote Control을 멈췄다가 다시 시작하세요. ccam이 바뀐 `mcp.json`을 보고 다시 묻습니다.

### 그룹 서버 대신 내 서버가 쓰입니다

계정에 그룹 서버와 같은 이름의 자기 서버가 있으면 복사할 때 그 서버를 그대로 두고 알려 줍니다. `account work has its own MCP servers fs, so group default's servers with those names are not copied there` 그룹 서버를 쓰려면 계정의 서버를 지우세요(`claude mcp remove -s user <name>`). 내 정의를 모든 계정에 주려면 `ccam mcp import work <server> --force`로 그룹에 옮기세요. `.claude.json` 백업은 `~/.local/state/ccam/mcp/work/backups/`에 최신 5개까지 남아 있습니다.

### 복사한 서버를 지우고 싶습니다

`ccam mcp remove <server>`는 그룹과 모든 사본에서 서버를 지웁니다. 복사하기 전 상태로 돌아가려면, 그 계정의 세션이 실행 중이지 않을 때 `~/.local/state/ccam/mcp/work/backups/`의 가장 최근 백업을 되돌리세요.

### Remote Control이 폴더를 신뢰할지 묻거나, 터미널 없이 끝납니다

폴더 신뢰는 계정마다 `.claude.json`에 저장되므로, `personal`로 신뢰한 폴더도 `work`에게는 처음 보는 폴더입니다. 그 폴더에서 `ccam work`를 한 번 실행해 신뢰한 뒤 Remote Control을 시작하세요.

### "You must be logged in with a Claude account that has a subscription"

Remote Control에는 Claude 구독 로그인이 필요합니다. `ccam list`에서 계정의 이메일을 확인하고, 필요하면 `ccam login work`로 다시 로그인하세요.

### 휴대폰에 세션이 보이지 않습니다

Claude 앱이나 claude.ai/code가 다른 Claude 계정으로 로그인되어 있습니다. `ccam list`가 보여 주는 `work`의 이메일과 비교해 보세요.

### 이 폴더에서 다른 Claude Code 세션이 대화 기록을 공유한다고 ccam이 경고합니다

같은 대화 기록 그룹의 다른 계정이 같은 폴더에서 실행 중입니다. 두 계정에서 같은 대화를 이어 가면 대화 기록이 섞일 수 있습니다. 서로 다른 대화를 작업할 때만 `y`로 답하거나, 다른 폴더에서 Remote Control을 시작하세요.

## 관련 문서

- [계정 전환](/features/launch)
- [공유 MCP 서버](/features/mcp)
- [계정 간 공유](/features/share)
- [계정 추가](/features/accounts)

---
title: 계정 전환
description: "ccam <name>, 계정 번호, ccwork 같은 단축 명령, 대시보드로 원하는 계정의 Claude Code를 시작합니다. 뒤에 쓴 인자는 그대로 claude에 전달됩니다."
updated: 2026-11-29
order: 2
translation: machine
sourceHash: "a53e3c243ace"
---

계정을 바꾸려면 원하는 계정으로 Claude Code를 시작하면 됩니다. `ccam work`, `ccam 2`, `ccwork` 같은 단축 명령, 또는 대시보드를 쓰세요. 이름 뒤에 쓴 내용은 모두 그대로 `claude`에 전달되므로, `claude`를 입력하던 곳이면 어디서든 쓸 수 있습니다. 터미널에서도, 스크립트에서도, 입력을 파이프로 넘길 때도 마찬가지입니다. 세션은 끝날 때까지 처음 계정을 그대로 씁니다. 대화를 다른 계정으로 옮기려면 [한도에 걸렸을 때 이어 가기](/features/next)를 참고하세요.

## 사용법

```sh
ccam work                        # Claude Code as the account work
ccam 2                           # the account with number 2 (see ccam list)
ccam work --resume               # claude --resume, as work
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
ccam -p "summarise"              # no name: the folder's account, else the default
ccam use work                    # make work the default account
ccam folder work ~/code/company  # use work in that folder when no name is given
ccam run work --continue         # same as ccam work --continue
ccam                             # the dashboard on a terminal, the list otherwise
ccam --dry-run work -p hi        # print the command instead of running it
ccam --fallback work -p "fix the tests"   # run again as another account at the limit
```

계정 이름이나 `ccam list`의 번호를 쓰면 됩니다. ccam은 이름 뒤의 인자를 읽지 않으므로 `ccam work --help`는 Claude Code의 도움말을 보여 줍니다. 이름 뒤의 `--`는 써도 되고 안 써도 됩니다. 표준 입력, 종료 코드, 시그널은 `claude`를 직접 실행할 때와 똑같이 동작합니다.

### 단축 명령

단축 명령은 `work` 계정의 `ccwork`처럼 한 계정 전용의 명령입니다. `ccam add`가 만들지 물어보고, 나중에는 `ccam shortcut`으로 추가합니다.

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

이제 `ccwork --resume`은 `ccam work --resume`과 똑같이 동작합니다. 이름 변경, 삭제, Windows에서의 동작은 [단축 명령](/features/shortcuts)에서 다룹니다.

### 대시보드

표준 입력과 출력이 터미널이면 인자 없는 `ccam`은 [대시보드](/features/dashboard)를 열고, 아니면 `ccam list`를 출력합니다. 화살표 키나 번호로 계정으로 이동한 뒤 `Enter`를 누르면 그 계정이 시작됩니다. `n`은 여유가 가장 많은 계정을 시작하고, `o`는 `--continue`, `--resume` 같은 인자를 골라 시작하게 해 줍니다. 대시보드는 Claude Code가 시작되기 전에 닫히므로 터미널이 먼저 원래대로 돌아옵니다.

### 계정 이름 없이 실행하기

첫 인자가 `-`로 시작하고 ccam 자체 옵션이 아니면, ccam이 계정을 대신 고르고 모든 인자를 Claude Code에 넘깁니다. 현재 폴더에 [`ccam folder`](/features/folder)로 정한 계정이 있으면 그 계정을, 없으면 기본 계정을 씁니다. 기본 계정은 `ccam use`로 정한 계정이고, 정하지 않았다면 번호가 가장 작은 계정입니다([자세히](/docs/account-selection#starting-without-an-account-name)).

## 옵션

| 옵션 | 동작 | 기본값 |
| --- | --- | --- |
| `--dry-run` | ccam이 실행할 환경 변수와 명령을 출력하고 끝냅니다 | 꺼짐 |
| `--fallback` | `-p`/`--print` 실행 전용: 계정이 사용량 한도에 걸리면 여유가 가장 많은 로그인된 계정으로 같은 명령을 다시 실행합니다([자세히](/features/next#run-again-at-the-limit)) | 꺼짐 |
| `-v`, `--version` | `ccam <version>`을 출력합니다(첫 인자로 쓸 때만) | |
| `-h`, `--help` | `ccam --help`나 `ccam run --help`로 ccam 도움말을 봅니다 | |

인자 규칙은 다음과 같습니다.

- ccam은 계정 이름 앞에 있는 자체 옵션만 읽습니다. 이름 뒤의 인자는 `--dry-run`과 `--help`를 포함해 모두 Claude Code의 것입니다.
- `--dry-run`은 `ccam --dry-run work`, `ccam run --dry-run work`, `ccam --dry-run`(폴더 계정이나 기본 계정)처럼 씁니다. `--dry-run`과 `--fallback`은 순서를 바꿔 써도 됩니다.
- `ccam run <name|number> [claude args]`는 `ccam <name>`을 길게 쓴 형태입니다. 이름 없이 `ccam run`만 쓰면 폴더 계정이나 기본 계정을 씁니다.
- 계정 이름으로 `add`, `list`, `run`, `usage` 같은 ccam 명령 이름을 쓸 수 없으므로 `ccam <word>`가 헷갈릴 일은 없습니다.

미리 보기는 셸에, Windows라면 PowerShell에 그대로 붙여 넣을 수 있는 한 줄을 출력합니다. 줄 앞부분에는 실행이 바꾸는 환경 변수가 나옵니다. `CLAUDE_CONFIG_DIR`과 `CCAM_PROFILE`은 항상 나오고, 지우는 변수(물려받은 `CCAM_RELAY` 등)는 `env -u <name>`으로 나옵니다. [API 키 계정](/features/api)이면 엔드포인트, 모델, 키를 어디서 읽는지(`ANTHROPIC_API_KEY="$WORK_KEY"`)가 나오며, 키 자체는 절대 출력하지 않습니다.

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

PowerShell용 줄은 셸의 `VAR=x cmd`처럼 실행이 끝나면 변수를 원래대로 돌려놓고, `Start-Process`로 Claude Code에 명령줄을 넘깁니다. 그래서 Windows PowerShell 5.1과 PowerShell 7에서 똑같이 실행됩니다. 실행이 변수를 빈 값으로 정하면, PowerShell 7.5 이전 버전은 그런 변수를 아예 지운다는 `#` 줄이 아래에 붙습니다. npm으로 설치한 `claude.cmd`라면 실제 실행이 쓸 `cmd.exe` 명령을 그대로 출력하고([아래](#safety-and-edge-cases) 참고), 실제 실행에서 거부될 인자는 미리 보기에서도 실패합니다.

## 동작 방식

ccam을 거치면 Claude Code가 시작되기까지 약 4 ms가 더 걸립니다. ccam은 `~/.config/ccam/config.toml`을 읽고, 계정을 찾고, 계정 폴더와 그룹 사이의 링크를 확인하고, 그룹의 MCP 서버를 추가하고, 세션을 기록한 다음, `CLAUDE_CONFIG_DIR`을 계정 폴더로, `CCAM_PROFILE`을 계정 이름으로 정하고 자신을 `claude`로 바꿉니다. `relay`나 [`auto_switch`](/features/auto-switch)를 켜지 않았다면 ccam은 아무것도 남지 않습니다. 단계별 설명은 [ccam 작동 원리](/docs/how-it-works#starting-claude-code)에 있습니다.

### Remote Control

`ccam work rc`(또는 `ccam work remote-control`)는 `work` 계정으로 Claude Code의 Remote Control을 시작합니다. Remote Control 세션은 MCP 서버를 계정의 `.claude.json`에서만 읽으므로, 계정이 MCP 서버를 공유하고 있으면 ccam이 먼저 서버를 그 파일에 복사할지 묻습니다([ccam으로 Remote Control 사용하기](/guides/remote-control)).

## 안전장치와 예외 상황

- 셸에 `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`이 설정되어 있으면 Claude Code가 계정의 로그인 대신 그 키나 토큰을 쓸 수 있으므로, ccam이 시작하기 전에 표준 오류로 경고합니다(`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). ccam은 변수를 읽기만 하며, [API 키 계정](/features/api)은 반대로 이 변수들을 지웁니다.
- 없는 이름이나 번호를 주면 `no account "<name>"`로 멈추고 `ccam list`를 안내합니다. 계정이 하나도 없으면 `ccam add <name>`으로 추가하라고 안내합니다.
- 공유 경로가 일반 파일로 바뀌었거나 엉뚱한 곳을 가리키면 `stopped because of share link problems:`와 함께 문제를 나열하고 `ccam doctor --fix`를 실행하라고 안내합니다. 실행 경로에서는 데이터를 옮기지 않습니다.
- 이 계정과 대화 기록을 공유하는 다른 Claude Code 세션(같은 그룹)이 같은 폴더에서 실행 중이면, 대화 기록이 섞일 수 있다고 경고하고 `Run anyway? [y/N]`을 묻습니다. 폴더는 심볼릭 링크를 따라간 실제 경로로 비교합니다. 터미널이 없거나(표준 입력이 `/dev/null`이면 없는 것으로 봅니다) 백그라운드 작업에서 실행하면 경고만 하고 계속합니다. 새 `-p` 실행은 자기 대화를 새로 시작하므로 경고하지 않고, `--version`, `--help`, 그리고 `mcp`, `auth`, `plugin`처럼 대화를 열지 않는 하위 명령은 아예 확인하지 않습니다.
- `--dry-run`은 MCP 동기화, 새 서버 안내, `mcp list` 안내, 대화 기록 확인, 세션 표시, 터미널 제목, 마지막 사용 시각 기록을 모두 건너뛰고 실제로 실행하지도 않습니다. 공유 링크 확인은 하며, 빠진 링크는 실제 실행처럼 만듭니다.
- `work`가 실행 중일 때 `ccam work rc`를 실행하면 `.claude.json`은 건드리지 않고 그 사실을 알린 뒤, 그룹 서버 없이 Remote Control을 시작합니다. 서버를 복사하려면 세션을 끝낸 뒤 다시 실행하세요. `--dry-run`이면 안내만 출력하고 묻거나 복사하지 않습니다.
- `mcp_strategy = "sync"`일 때 동기화에 실패하면 `ccam: MCP sync failed (launching anyway): …`를 출력하고, Claude Code는 원래 있던 서버로 시작합니다.
- Windows에서 npm으로 설치한 `claude.cmd`는 전체 경로와 모든 인자를 따옴표로 감싸 `cmd.exe`에서 실행하므로, `cmd.exe`가 인자를 자기 문법(`&`, `%PATH%`)으로 해석하지 않습니다. 줄바꿈이 들어간 인자는 이렇게 넘길 수 없어서 거부하고, 네이티브 Claude Code를 설치하라고 안내합니다.

## 관련 문서

- [단축 명령](/features/shortcuts)
- [폴더별 계정](/features/folder)
- [대시보드](/features/dashboard)
- [ccam 작동 원리](/docs/how-it-works)
- [ccam으로 Remote Control 사용하기](/guides/remote-control)
- [명령어 레퍼런스](/docs/commands)

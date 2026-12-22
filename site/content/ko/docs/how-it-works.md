---
title: ccam 작동 원리
description: "ccam이 Claude Code 계정마다 폴더를 따로 두고, 약 4 ms 만에 Claude Code를 시작하고, 링크로 파일을 공유하고, 계정별 사용량을 알아내는 방식을 설명합니다."
updated: 2026-12-22
order: 3
translation: machine
sourceHash: "d1b119bdb5a0"
---

ccam은 실행기입니다. 계정마다 Claude Code 설정 폴더를 따로 두고, 그 폴더로 Claude Code를 시작한 뒤에는 물러납니다. 나머지는 Claude Code가 평소처럼 처리합니다. 몇 가지 구성 요소만 알면 ccam이 어떻게 움직일지 예상할 수 있습니다. 어떤 명령이 어느 계정을 쓰는지, 계정끼리 무엇을 공유하는지, 사용량 숫자가 어디서 오는지, ccam이 언제 계속 실행 중인지 같은 것들입니다.

## 계정은 폴더입니다

Claude Code는 로그인, 설정, 대화 기록을 폴더 하나에 둡니다. 기본은 `~/.claude`이고, `CLAUDE_CONFIG_DIR`이 다른 폴더를 가리키면 그 폴더를 씁니다. ccam 계정이 바로 이런 폴더입니다. ccam이 만든 계정은 `~/.local/share/ccam/profiles/<name>/`이고, `~/.claude`처럼 `ccam import`로 제자리에 등록한 폴더일 수도 있습니다. 폴더에 무엇이 들어 있는지는 [CLAUDE_CONFIG_DIR 이해하기](/guides/claude-config-dir)에 정리되어 있습니다.

로그인 정보는 Claude Code가 둔 자리에 그대로 있습니다. 폴더 안의 `.credentials.json`, macOS라면 폴더 경로로 키체인에 저장됩니다. ccam은 로그인 정보를 절대 복사하거나 옮기지 않습니다. `~/.config/ccam/config.toml`에는 계정, 그룹, 폴더 규칙이 들어 있으며, 실행할 때 읽는 설정 파일은 이것 하나뿐입니다.

## Claude Code를 시작하는 과정

실행은 명령줄에서 Claude Code까지 매번 같은 단계를 거칩니다.

<!-- motion:launch -->

1. `config.toml`을 읽고 이름이나 번호로 계정을 찾습니다. 이름이 없으면 폴더의 계정이나 기본 계정을 씁니다([계정 선택 방식](/docs/account-selection#starting-without-an-account-name)).
2. `claude` 실행 파일을 찾습니다. 경로는 파일의 수정 시각, `PATH`의 해시와 함께 `~/.local/state/ccam/claude-path`에 캐시해 두므로, 둘 중 하나가 바뀔 때만 `PATH`를 다시 찾습니다. `config.toml`의 `claude_bin`으로 직접 경로를 정할 수 있으며(`~/`는 홈 폴더로 풀립니다), 실행 파일이 아니면 무엇이든 쓰기 전에 `claude_bin X is not an executable file. Check claude_bin in config.toml`과 함께 실행을 멈춥니다. ccam 자신인 `claude`는 무한히 반복되므로 거부합니다.
3. 계정 폴더와 그룹 사이의 링크를 항목마다 시스템 콜 한두 번으로 확인합니다. 빠진 링크는 그 자리에서 만듭니다. 데이터를 잃을 수 있는 문제가 있으면 실행을 멈추고 `ccam doctor --fix`를 안내합니다.
4. 그룹의 MCP 서버를 내 인자보다 앞에 `--mcp-config=<path>` 인자 하나로 넣습니다([공유 MCP 서버](/features/mcp)).
5. 세션을 `~/.local/state/ccam/locks/profile-<name>/`에 기록해, 다른 ccam 명령이 그 계정이 실행 중임을 알게 합니다. 이 계정과 대화 기록을 공유하는 다른 세션이 같은 폴더에서 실행 중이면 경고합니다. 기록을 쓰지 못해도 실행은 멈추지 않습니다. `ccam: could not mark the session as running (…); starting Claude Code anyway` 계정이 실행 중인지 확인할 때는 계정 폴더에 있는 Claude Code 자체 기록도 읽으므로, 일반 `claude`, IDE, 백그라운드 세션처럼 ccam 없이 시작한 Claude Code도 알아챕니다.
6. 터미널 제목을 `claude · <name>`으로 바꾸고, 실행 시각을 `~/.local/state/ccam/last-used/<name>`에 쓴 뒤, `exec`로 자신을 `claude`로 바꿉니다.

Claude Code는 `CLAUDE_CONFIG_DIR`이 계정 폴더로, `CCAM_PROFILE`이 계정 이름으로 정해진 채 시작합니다. ccam은 이 변수들의 물려받은 값과, 물려받은 `CCAM_RELAY`를 지웁니다. `ccam import`로 등록한 `~/.claude`라면 macOS와 Windows에서 `CLAUDE_SECURESTORAGE_CONFIG_DIR`도 빈 값으로 정해, 그 계정과 일반 `claude`가 같은 곳(키체인, 자격 증명 관리자)에 저장된 로그인을 쓰게 합니다.

자신을 `claude`로 바꾸기 때문에 ccam은 메모리에 남지 않고, 키 입력, 시그널, 종료 코드는 모두 Claude Code의 것이 되며, 인자는 셸 문자열을 거치지 않고 입력한 그대로 Claude Code에 닿습니다. Windows에는 `exec`가 없으므로 같은 환경 변수, 인자, 콘솔로 `claude.exe`를 자식 프로세스로 시작하고, 끝날 때까지 기다렸다가 그 종료 코드로 끝납니다. 이때 Ctrl+C는 콘솔에서 Claude Code로 바로 가므로, ccam은 기다리는 동안 Ctrl+C를 무시합니다.

`claude mcp add`로 추가한 MCP 서버를 알아채는 것처럼 세션이 끝난 뒤에 할 일은 다음 실행 때 처리합니다.

`ccwork` 같은 단축 명령도 같은 경로를 거칩니다. ccam은 단축 명령을 시작된 이름으로, `ccam <name>`은 첫 인자로 알아봅니다. `ccam usage` 같은 ccam 명령만 전체 명령 해석기를 거칩니다.

<!-- motion:launch-route -->

ccam을 거치면 Claude Code가 시작되기까지 약 4 ms가 더 걸리며, `scripts/perf-check.sh`가 10 ms라는 기준을 지키는지 확인합니다. 단계마다 걸리는 시간을 보려면 `CCAM_TRACE=1`을 설정하세요.

```console
$ CCAM_TRACE=1 ccam --dry-run work >/dev/null
ccam trace: start                 2.830ms (total 2.830ms)
ccam trace: load config           0.397ms (total 3.227ms)
ccam trace: prepare               0.112ms (total 3.339ms)
ccam trace: check links           0.238ms (total 3.578ms)
ccam trace: prelaunch             0.083ms (total 3.661ms)
```

## 그룹으로 공유하는 원리

그룹은 고른 항목을 `~/.local/share/ccam/groups/<group>/` 폴더 하나로 계정끼리 공유합니다. 각 계정의 공유 항목은 그룹의 것을 가리키는 링크이므로, 한 계정에서 바꾼 내용이 모든 계정에 반영됩니다. 공유할 수 있는 항목은 MCP 서버, `settings.json`, 전역 `CLAUDE.md`, 확장 기능(에이전트, 명령, 스킬, 플러그인, 출력 스타일, 규칙), 대화 기록입니다. 첫 계정이 대화 기록을 뺀 모든 항목을 공유하는 `default` 그룹을 만듭니다.

로그인 파일인 `.credentials.json`과 `.claude.json`은 절대 공유하지 않습니다. ccam은 정해진 목록에 있는 경로만 링크하는데, 이 두 파일은 목록에 없습니다. 무엇이든 옮기기 전에 계획을 보여 주고, 바꾸는 것은 백업해 둡니다. 그룹에 대한 자세한 내용은 [계정 간 공유](/features/share)에 있습니다.

## 사용량 숫자의 출처

`ccam usage`는 모든 계정에 대해 한꺼번에, 계정마다 그 계정의 로그인으로 Anthropic의 사용량 엔드포인트에 묻고, 계정마다 최대 3초를 기다립니다. 60초가 안 된 숫자는 다시 씁니다. 답하지 않는 계정은 마지막으로 저장한 숫자를 보여 주며, 작업하는 동안 상태 표시줄이 저장한 숫자도 여기에 포함됩니다. `usage_source = "claude"`라면 Claude Code가 직접 숫자를 조회하고, ccam은 토큰을 보내지 않습니다.

Claude Code가 세션을 사용량 한도에서 멈추면 ccam 플러그인이 어느 한도가 가득 찼고 언제 초기화되는지 기록합니다. 그때까지 그 한도는 다른 숫자가 어떻든 100%로 치므로 ccam이 그 계정을 너무 일찍 다시 고르지 않습니다. 다만 한도에 걸린 지 5분 이상 지나 조회한 사용량에서 그 한도에 다시 여유가 보이면 예외입니다. 출처, 캐시, 한도 기록은 [모든 계정 사용량 보기](/features/usage)에서 다룹니다.

## Claude Code 플러그인이 하는 일

[ccam 플러그인](/docs/install#claude-code-plugin)은 Claude Code와 ccam을 이어 줍니다.

- 턴이 사용량 한도에서 멈추면 훅이 실행됩니다. 알림을 띄우고, 한도를 기록하고, 대화를 메모해 두므로 `ccam next --continue`가 정확히 그 대화를 이어 갑니다. [`auto_switch`](/features/auto-switch)가 켜져 있으면 다른 계정으로 옮기는 일도 시작합니다.
- `/ccam:switch`는 대화를 메모하고 턴을 끝내, 다른 계정에서 이어 갈 수 있게 합니다([한도에 걸렸을 때 이어 가기](/features/next#inside-claude-code)).
- `/ccam:usage`와 `/ccam:ext`는 Claude Code 안에서 모든 계정의 사용량과 확장 기능을 보여 줍니다.
- 스킬은 Claude에게 ccam 쓰는 법을 알려 줍니다. 어느 계정에 여유가 있는지, [`ccam agent`](/features/agent)로 다른 계정에서 작업을 실행하는 법, ccam 설정을 바꾸지 말아야 할 때입니다.

플러그인이 없어도 나머지 기능은 모두 동작합니다. 다만 대화형 세션이 한도에 걸린 것은 사용량 숫자로만 알 수 있습니다. `--fallback`과 `ccam agent`는 Claude Code의 출력에서 한도를 직접 읽습니다.

## ccam이 계속 실행되는 경우

기본적으로는 작업하는 동안 ccam이 전혀 실행되고 있지 않습니다. 자신을 Claude Code로 바꾸기 때문입니다. ccam이 계속 실행되는 경우는 다음뿐입니다.

- `relay = true`나 `auto_switch = true`일 때(Linux와 macOS). 대화형 세션마다 옆에서 실행되며, `/ccam:switch` 뒤나 한도에서 다른 계정으로 대화를 이어 갈 수 있게 합니다([릴레이](/features/next#relay)).
- `--fallback`일 때. 다른 계정으로 명령을 다시 실행할 수 있도록 `claude -p`를 자식 프로세스로 실행합니다([한도에서 다시 실행](/features/next#run-again-at-the-limit)).
- `ccam agent`일 때. 다른 계정으로 `claude -p`를 실행하고 Claude의 답을 출력합니다.
- `exec`가 없는 Windows에서 Claude Code가 끝나기를 기다리는 동안.

## ccam이 하지 않는 일

- 백그라운드에서 실행되거나 사용량을 지켜보지 않습니다. `auto_switch`도 Claude Code가 세션을 한도에서 멈춘 뒤에야 움직입니다.
- 로그인을 복사하거나 공유하거나 넘기지 않으며, MCP 서버 로그인도 복사하지 않습니다. 만료된 액세스 토큰은 대시보드와 `ccam usage --refresh`에서만 갱신하고, 그것도 실행 중이지 않은 계정에 한합니다. macOS 키체인에 있는 로그인은 ccam이 잠깐 시작하는 Claude Code가 갱신합니다.
- Claude Code가 계정으로 실행 중인 동안에는 그 계정의 파일을 옮기지 않습니다. 그룹 변경, 이름 변경, 삭제는 세션을 끝낼 때까지 거부합니다.
- 텔레메트리가 없습니다. ccam이 스스로 보내는 요청은 계정마다 그 계정의 로그인으로 하는 사용량 조회와, 대시보드가 GitHub에 새 ccam 릴리스를 확인하는 요청뿐입니다.

## ccam이 쓰는 파일

- `~/.config/ccam/config.toml`: 계정, 그룹, 폴더 규칙, 설정
- `~/.local/share/ccam/profiles/<name>/`: 계정마다의 Claude Code 폴더
- `~/.local/share/ccam/groups/<group>/`: 그룹마다 공유하는 것
- `~/.local/state/ccam/`: 사용량 캐시와 한도 기록, 실행 시각, 세션 표시, `ccam next --continue`용 메모 등의 상태
- `~/.local/state/ccam/claude-home.json`: ccam이 `~/.claude`와 `~/.claude.json`에서 마지막으로 본 내용으로, 대시보드가 그 뒤에 바뀐 것만 알려 주는 데 씁니다
- `~/.local/bin/<shortcut>`: ccam을 가리키는 링크인 단축 명령

`XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME`을 설정하면 이 폴더들의 위치가 바뀝니다. 전체 파일 목록은 [명령어 레퍼런스](/docs/commands#files)에 있습니다.

## 관련 문서

- [계정 선택 방식](/docs/account-selection)
- [계정 전환](/features/launch)
- [계정 간 공유](/features/share)
- [CLAUDE_CONFIG_DIR 이해하기](/guides/claude-config-dir)

---
title: 컴퓨터 한 대에서 Claude Code 여러 계정 쓰기
description: "CLAUDE_CONFIG_DIR로 Claude Code 계정 여러 개를 나란히 실행하고 전환하는 방법입니다. 셸 별칭으로 직접 설정하거나 ccam으로 자동화할 수 있습니다."
updated: 2026-12-05
order: 1
translation: machine
sourceHash: "c43b5d54d15c"
---

계정마다 설정 폴더를 따로 주면 됩니다. Claude Code는 `CLAUDE_CONFIG_DIR` 환경 변수에서 폴더를 읽고, 폴더마다 로그인, 설정, 대화 기록을 따로 둡니다. 그래서 모든 계정이 로그인된 상태를 유지하고, 여러 계정을 동시에 실행할 수 있습니다. 셸 별칭으로 직접 설정해도 되고, ccam에 맡겨도 됩니다.

## 직접 설정하려면 어떻게 하나요?

[Claude Code 문서가 설명하는 방법](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts)입니다. 계정을 하나 더 쓸 때마다 `~/.bashrc`나 `~/.zshrc`에 한 줄씩 추가합니다.

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

터미널을 새로 열고 `claude-work`를 실행하세요. 폴더가 새것이라 Claude Code가 로그인을 요청합니다. 이제 `claude`는 첫 번째 계정, `claude-work`는 두 번째 계정입니다.

WSL 없이 Windows를 쓴다면 PowerShell 프로필(`notepad $PROFILE`)에 함수를 넣어 같은 일을 할 수 있습니다.

```powershell
function claude-work { $env:CLAUDE_CONFIG_DIR = "$HOME\.claude-work"; try { claude @args } finally { Remove-Item Env:CLAUDE_CONFIG_DIR } }
```

## 별칭 방식에는 무엇이 빠져 있나요?

계정이 두 개라면 별칭으로도 충분합니다. 알아 둘 점은 다음과 같습니다.

- 폴더마다 빈 상태로 시작합니다. 설정도, `CLAUDE.md`도, MCP 서버도, 에이전트나 스킬도 없습니다. 필요한 것은 직접 복사하거나 링크하고, 사본도 직접 맞춰 줘야 합니다.
- 별칭은 대화형 셸에만 있습니다. 스크립트, Makefile, 다른 프로그램에서는 보이지 않습니다.
- MCP 서버는 로그인 정보와 같은 `.claude.json`에 있으므로 폴더끼리 그냥 링크할 수 없습니다.
- 대화는 시작한 계정에만 남으므로 다른 계정에서 이어 갈 수 없습니다.
- 모든 계정의 사용량을 한 번에 보여 주는 것이 없습니다.

## /login으로 계정을 바꾸면 안 되나요?

가끔만 바꾼다면 그래도 됩니다. Claude Code 안에서 `/login`을 입력하면 지금 폴더의 [계정이 바뀝니다](https://code.claude.com/docs/en/quickstart). 다만 한 번에 한 계정만 로그인되므로 바꿀 때마다 다시 로그인해야 하고, 두 계정을 나란히 실행할 수 없습니다. 폴더를 따로 두면 두 문제가 모두 사라집니다.

## ccam으로 설정하려면 어떻게 하나요?

ccam은 같은 방식을 자동화하고 빠진 부분을 채워 줍니다.

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work --shortcut ccwork
```

이제 `ccam personal`과 `ccam work`로 두 계정을 시작할 수 있고, work 계정에 붙인 단축 명령 `ccwork`로도 시작할 수 있습니다. 별칭이 아니라 실제 프로그램이므로 스크립트에서도 동작합니다. `ccam`만 실행하면 목록에서 계정을 고를 수 있고, `ccam use work`로 기본 계정을 정할 수 있습니다.

설정, `CLAUDE.md`, MCP 서버, 확장 기능은 처음부터 공유됩니다. `ccam next --continue`는 다른 계정에서 대화를 이어 갑니다. 대화 기록 공유를 켜면 두 계정이 사본이 아니라 같은 대화를 함께 씁니다. `ccam usage`는 모든 계정의 5시간 사용량과 주간 사용량을 한 번에 보여 줍니다.

이미 `~/.claude`를 쓰고 있다면 그 계정을 다시 추가하지 말고 `ccam import`로 등록하거나, `ccam migrate`로 설정, MCP 서버, 확장 기능을 공유 그룹 `default`에 복사하세요.

## 지금 어느 계정으로 실행 중인지 어떻게 알 수 있나요?

Claude Code 안에서 `/status`를 입력하면 로그인된 계정이 나옵니다. ccam에서는 `ccam statusline install`을 한 번 실행해 두면 상태 표시줄에 `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`처럼 계정 이름과 사용량이 항상 표시됩니다.

## Windows와 WSL에서도 되나요?

Claude Code는 [Windows와 WSL 모두에서 네이티브로](https://code.claude.com/docs/en/setup) 실행됩니다. `CLAUDE_CONFIG_DIR`도 양쪽에서 동작하므로 네이티브 Windows에서는 위의 별칭이나 PowerShell 함수로 충분합니다. ccam도 Windows에서 네이티브로 실행됩니다. PowerShell에서는 `irm https://ccam.dev/install.ps1 | iex`로, WSL 안에서는 Linux 명령으로 설치하세요. 단축 명령은 `ccwork.exe`가 되고, `settings.json` 같은 파일을 공유하려면 개발자 모드가 필요합니다([ccam 설치](/docs/install)).

## 문제 해결

**Claude Code가 매번 로그인을 요청합니다.** 새 폴더에서 처음 시작할 때는 항상 요청합니다. 계속 요청한다면 로그인이 만료됐거나 지워진 것이니 `ccam login work`를 실행하세요(별칭이라면 한 번 실행해 로그인하세요).

**MCP 서버가 한 계정에만 보입니다.** 세션 안에서 `claude mcp add`로 추가한 서버는 그 계정에만 속하고, `-s user` 없이 추가했다면 그 폴더에서만 쓰입니다. `ccam mcp import work <server>`로 모든 계정에 옮기세요.

**계정마다 설정이 다릅니다.** `ccam share work`는 계정이 무엇을 어느 그룹으로 공유하는지 보여 줍니다. `ccam group join default work`는 바뀔 내용을 먼저 보여 준 뒤 `default`가 공유하는 것을 그 계정도 공유하게 합니다. `ccam doctor --fix`는 깨진 링크를 고치고, 바꾸는 파일은 모두 백업해 둡니다.

**두 계정이 같은 대화를 엽니다.** 한 대화를 두 계정에서 동시에 작업하지 마세요. 그렇게 하려고 하면 ccam이 경고합니다.

## 어느 쪽을 골라야 하나요?

계정이 두 개이고 공유할 것이 없다면 별칭으로 충분합니다. 설정과 MCP 서버를 공유하거나, 계정이 더 많거나, 사용량을 한눈에 보거나, 대화를 이어 가고 싶다면 ccam이 그 관리를 대신해 줍니다. 차이점은 [셸 별칭과 비교](/compare/aliases)에 나란히 정리되어 있고, 로그인 하나를 바꿔 끼우는 도구들은 [ccam과 다른 계정 전환 도구](/compare/account-switchers)에서 다룹니다.

계정을 여러 개 써도 되는지는 각 계정에 적용되는 약관에 따라 다릅니다. 시작하기 전에 약관을 읽어 보세요.

**Team·Enterprise 시트.** 자동 계정 선택(`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, 대시보드의 `n`, 그리고 켜 두었을 때의 [`auto_switch`](/features/auto-switch))은 같은 Claude Team이나 Enterprise 조직의 시트 사이에서도 계정을 바꾸며, 이는 Anthropic의 약관 위반일 수 있습니다. 이 기능에 기대기 전에 [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)를 읽고 소속 조직과 Anthropic에 확인하세요.

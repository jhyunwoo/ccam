---
title: ccam과 셸 별칭 비교
description: "여러 Claude Code 계정을 쓸 때, CLAUDE_CONFIG_DIR을 쓰는 셸 별칭과 ccam을 기능별로 비교합니다."
updated: 2026-11-29
order: 1
translation: reviewed
sourceHash: "c30d84bceba0"
---

계정마다 셸 별칭을 하나씩 두는 것이 Claude Code 계정 여러 개를 쓰는 가장 간단한 방법입니다. ccam도 안에서는 같은 일을 하며, 여기에 공유, 전환, 사용량 확인을 더합니다.

## 별칭으로 설정하기

계정을 하나 더 쓸 때마다 `~/.bashrc`나 `~/.zshrc`에 한 줄을 추가하고, 터미널을 새로 연 뒤 별칭을 한 번 실행해 로그인합니다.

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

`claude`는 그대로 첫 번째 계정이고 `claude-work`가 두 번째 계정을 시작합니다. [Claude Code 문서가 설명하는 방법](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts)입니다.

## ccam으로 설정하기

ccam을 설치하고 계정을 추가합니다. 여기서는 그 계정만의 단축 명령도 함께 만듭니다.

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add work --shortcut ccwork
```

`ccam work`와 `ccwork`로 계정을 시작하며, 둘 다 스크립트에서도 동작합니다.

## 나란히 비교

| | 셸 별칭 | ccam |
| --- | --- | --- |
| 로그인 분리 | 예 | 예 |
| 계정마다 할 설정 | `~/.bashrc` 수정 후 로그인 | `ccam add` |
| 스크립트와 다른 프로그램에서 쓰기 | 안 됨. 별칭은 셸에만 있음 | 됨. `ccam work`와 `ccwork` 같은 단축 명령은 실제 명령 |
| 설정, `CLAUDE.md`, 확장 기능 공유 | 직접 복사하거나 링크 | 됨. 항목마다 고르고 백업도 남김 |
| MCP 서버 공유 | 계정마다 직접 | `ccam mcp add` 한 번 |
| 다른 계정에서 대화 이어 가기 | 안 됨 | `ccam next --continue` |
| 모든 계정의 사용량 | 안 됨 | `ccam usage` |
| 여유가 가장 많은 계정 고르기 | 안 됨 | `ccam next --auto` |
| 한도에 걸린 `-p` 작업을 다른 계정으로 다시 실행 | 안 됨 | `ccam --fallback` |
| 프로젝트 폴더마다 계정 정하기 | 안 됨 | `ccam folder` |
| 상태 표시줄에 계정 이름 표시 | 안 됨 | `ccam statusline install` |
| 깨진 링크 고치기 | 직접 | `ccam doctor --fix` |
| 추가 소프트웨어 | 없음 | 정적 바이너리 하나 |

계정이 두 개이고 계정끼리 아무것도 공유하지 않으려면 별칭을 고르세요. 여러 계정을 하나의 환경처럼 쓰고 싶다면 ccam을 고르세요. 별칭으로 시작했다가 나중에 ccam으로 옮겨도 됩니다. `ccam import`가 기존 `~/.claude-*` 폴더를 제자리에 등록합니다.

두 방법은 [컴퓨터 한 대에서 여러 계정 쓰기](/guides/multiple-claude-code-accounts)에서 단계별로 설명하고, 로그인 하나를 바꿔 끼우는 도구와의 비교는 [ccam과 다른 계정 전환 도구](/compare/account-switchers)에 있습니다.

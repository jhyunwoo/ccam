---
title: 확장 살펴보기
description: "ccam ext는 계정마다 불러오는 스킬, 명령, 플러그인, MCP 서버, 훅과 각각의 출처를 보여 주고, 제대로 불러오지 못하는 것도 알려 줍니다."
updated: 2026-11-29
order: 16
translation: reviewed
sourceHash: "9f5705204b5f"
---

`ccam ext`는 "이 스킬(또는 MCP 서버)이 왜 한 계정에서는 되고 다른 계정에서는 안 될까?"라는 질문에 답합니다. 계정마다 Claude Code가 불러오는 확장 기능과 각각의 출처, 즉 공유 그룹인지 계정 자신의 폴더인지 지금 있는 프로젝트인지를 보여 줍니다. 표 아래에는 확장 기능이 기대대로 불러와지지 않는 원인을 나열합니다. 아무것도 바꾸지 않습니다.

## 사용법

```sh
ccam ext
ccam ext work
```

`ccam ext`는 모든 계정을 나란히 보여 주고, `ccam ext work`는 `work` 계정만 보여 줍니다(이름이나 번호).

```console
$ ccam ext
Skills
          personal   work
  half    account !  -
  review  -          default

Commands
          personal  work
  deploy  default   default

MCP servers
       personal   work
  ctx  default !  default

Hooks (commands per event)
              personal     work
  PreToolUse  1 (default)  1 (default)

This project (/home/me/code/app):
  commands: ship
  MCP servers: fs

Sources: a group name (shared), account (its own folder), local (its own, for this folder only), - (not loaded); (off): installed, not turned on.
! personal: MCP server ctx is defined differently in group default's mcp.json and .claude.json
! personal: half: no SKILL.md, so Claude Code does not load it
```

각 칸에는 그 계정에서 그 항목이 어디서 오는지가 나옵니다. 공유 그룹이면 그룹 이름(`default`), 계정 자신의 폴더에 있으면 `account`, 이 폴더에서만 쓰는 계정의 MCP 서버면 `local`, 계정에 없으면 `-`입니다. 설치했지만 켜지 않은 플러그인은 출처 뒤에 `(off)`가 붙습니다. `!`는 문제가 있는 항목이며 표 아래에서 설명합니다. 일반 `claude`에만 있는 서버처럼 어느 계정에도 속하지 않는 문제는 계정 이름 없이 맨 끝에 나옵니다.

```sh
ccam ext --json
```

`--json`은 스크립트에서 쓸 수 있도록 같은 보고서(`accounts`, 프로젝트, `problems`)를 출력하며, Claude Code가 네트워크로 연결하는 MCP 서버에는 `remote`가 붙습니다. 계정이 하나도 없으면 `accounts: []`인 보고서를 출력합니다.

## 읽는 곳

| 종류 | 위치 | 표시하는 출처 |
| --- | --- | --- |
| 스킬 | `skills/` 안에서 `SKILL.md`가 있는 각 폴더 | `skills/`가 링크된 그룹, 또는 `account` |
| 명령, 에이전트 | `commands/`와 `agents/` 아래의 `.md` 파일. 하위 폴더는 `folder/name`으로 | 그룹, 또는 `account` |
| 플러그인 | `plugins/installed_plugins.json`. 켜고 끄는 것은 계정과 프로젝트 설정의 `enabledPlugins`가 정합니다. 한 프로젝트에만 설치한 플러그인은 그 프로젝트에서만 나옵니다 | 그룹, 또는 `account`. 켜지 않았으면 `(off)` |
| MCP 서버 | 그룹의 `mcp.json`(MCP를 공유할 때), 계정의 `.claude.json`(계정 자신의 서버와 이 폴더에서만 쓰는 서버), 플러그인의 서버(`plugin:<plugin>:<server>`) | 그룹, `account`, `local` |
| 훅 | `settings.json`의 `hooks`. 이벤트별 개수 | 그룹, 또는 `account` |
| 이 프로젝트 | 현재 폴더의 `.claude/skills`, `.claude/commands`, `.claude/agents`, `.claude/settings.json`, `.claude/settings.local.json`, `.mcp.json` | 한 번만 나열합니다. 폴더를 아직 신뢰하지 않은 계정에는 `.mcp.json` 서버에 대한 문제가 표시됩니다 |

## 알려 주는 문제

- **깨진 링크**: `skills/`, `commands/`, `agents/` 안에서 대상이 사라진 링크, 또는 없는 곳을 가리키는 공유 폴더(`skills`, `commands`, `agents`, `plugins`). 사라진 그룹 폴더를 다시 만드는 `ccam doctor --fix`로 고칩니다.
- **`SKILL.md`가 없는 스킬 폴더**: Claude Code가 건너뜁니다.
- **두 곳에서 다르게 정의된 MCP 서버**: 그룹의 `mcp.json`과 계정의 `.claude.json`, 또는 둘 중 하나와 프로젝트의 `.mcp.json`. 두 곳의 정의가 똑같으면(`mcp_strategy = "sync"`가 쓰는 경우) 문제가 아닙니다. 계정 자신의 서버를 그룹으로 옮기려면 `ccam mcp import <account> <server>`를 쓰세요.
- **JSON이 올바르지 않은 `installed_plugins.json`**, `enabledPlugins`에 없는 플러그인, 폴더가 사라진 플러그인.
- **한 계정만 불러오는 서버**: 그룹의 다른 계정은 불러오지 않는, 이 계정의 `.claude.json`에만 있는 서버, 그리고 이 폴더용 로컬 범위에 있는 서버(`-s user` 없이 `claude mcp add`를 실행하면 이렇게 됩니다). 각각 공유하는 `ccam mcp import` 명령을 함께 알려 줍니다. 어느 계정도 불러오지 않는, 일반 `claude`의 `~/.claude.json`에 있는 서버에는 `ccam migrate --mcp` 명령을 알려 줍니다.
- **승인을 기다리는 프로젝트 서버**: 계정이 아직 폴더를 신뢰하지 않아 Claude Code가 한 번 묻게 되고, 그 전까지 프로젝트 `.mcp.json`의 서버는 대기합니다. 어디서 승인하는지도 알려 줍니다. 설정 그룹 계정들, 또는 이 계정의 `settings.json`에 있는 `"enabledMcpjsonServers"`입니다. git 저장소의 메인 worktree에 준 신뢰는 다른 worktree에도 적용됩니다.
- **로그인과 커넥터**: 다른 계정은 로그인했는데 이 계정은 아직 로그인이 필요한 MCP 서버(로그인은 계정 하나에만 유효하니 `/mcp`로 로그인하세요), 그리고 다른 계정은 써 봤지만 이 계정은 쓰지 않은 claude.ai 커넥터.

## 안전장치와 예외 상황

- `ccam ext`는 아무것도 바꾸지 않고 네트워크 요청도 하지 않습니다. 서버 이름과 훅 개수만 읽으며, MCP 정의에 있는 `env`나 헤더의 값은 읽지 않습니다. 로그인 확인을 위해 각 계정 로그인 정보에서 MCP 로그인의 이름만 읽고(macOS에서는 키체인에서) 토큰은 읽지 않으며, 그것도 다른 계정과 같은 서버를 불러오는 계정에 한해서입니다.
- 디스크에 있는 그대로를 보여 줍니다. 관리형 설정으로 막힌 서버도 나오고, 설정에서 끈 플러그인은 `(off)`로 표시됩니다.
- 프로젝트의 `.claude` 폴더와 `.mcp.json`까지 보려면 그 프로젝트 폴더에서 실행하세요.

## 관련 문서

- [계정 간 공유](/features/share)
- [공유 MCP 서버](/features/mcp)
- [점검과 복구](/features/doctor)

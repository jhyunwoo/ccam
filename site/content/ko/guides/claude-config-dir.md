---
title: CLAUDE_CONFIG_DIR 이해하기
description: "Claude Code에서 CLAUDE_CONFIG_DIR이 하는 일, 폴더에 저장되는 내용, macOS가 로그인 정보를 두는 곳, 계정끼리 공유할 수 있는 파일을 설명합니다."
updated: 2026-11-29
order: 4
translation: reviewed
sourceHash: "e6982b4bbd14"
---

`CLAUDE_CONFIG_DIR`은 Claude Code에게 `~/.claude` 대신 쓸 폴더를 알려 줍니다. 로그인, 설정, MCP 서버, 플러그인, 대화 기록처럼 계정마다 다른 것은 모두 이 폴더에 들어갑니다. 서로 다른 폴더를 가리키게 하면 계정을 나눌 수 있습니다.

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## CLAUDE_CONFIG_DIR은 공식 지원되나요?

네. Claude Code는 설정 폴더를 바꾸는 방법으로 이 변수를 [환경 변수](https://code.claude.com/docs/en/env-vars) 목록에 올려 두고 "useful for running multiple accounts side by side"(여러 계정을 나란히 실행할 때 유용하다)라고 설명하며, [인증 가이드](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts)도 여러 계정으로 로그인할 때 이 변수를 씁니다. 셸이나 사용자 설정에서는 정할 수 있지만, 프로젝트 설정에서는 정할 수 없습니다.

## 폴더에는 무엇이 들어 있나요?

Claude Code 2.1.309 기준입니다.

| 경로 | 내용 | 공유 가능 |
| --- | --- | --- |
| `.credentials.json` | 로그인 토큰(Linux, Windows), MCP OAuth 토큰 | 아니요 |
| `.claude.json` | 계정 정보, 사용자 MCP 서버, 프로젝트별 상태 | 아니요(MCP 서버는 따로) |
| `settings.json` | 권한, 훅, 모델, 상태 표시줄, 플러그인 | 예 |
| `CLAUDE.md` | 전역 지침 | 예 |
| `agents/`, `commands/`, `skills/`, `plugins/` | 확장 기능 | 예 |
| `projects/` | `.jsonl` 파일로 된 대화, 프로젝트별 메모리 | 예 |
| `history.jsonl` | 프롬프트 기록 | 예 |
| `sessions/`, `shell-snapshots/`, `cache/` 등 | 실행 중 상태 | 아니요 |

## 자주 헷갈리는 점은 무엇인가요?

**`CLAUDE_CONFIG_DIR`이 없으면 `.claude.json`은 `~/.claude` 안에 있지 않습니다.** 이때 Claude Code는 폴더 옆의 `~/.claude.json`에 이 파일을 둡니다. 그런데 `CLAUDE_CONFIG_DIR=~/.claude`로 쓰기 시작하면 Claude Code가 대신 `~/.claude/.claude.json`을 찾으므로 기존 계정을 찾지 못합니다. `ccam import`는 두 파일을 링크로 이어 이 문제를 해결합니다. 예전에 `CLAUDE_CONFIG_DIR=~/.claude`로 실행해서 `~/.claude` 안에 별도의 `.claude.json`이 이미 있다면, 어느 쪽이 맞는지는 사용자만 알 수 있으므로 ccam은 두 파일을 그대로 두고 그 사실을 알려 줍니다.

**macOS에서는 로그인 정보가 폴더가 아니라 키체인에 있습니다.** Claude Code는 `Claude Code-credentials`라는 이름으로 저장합니다. `CLAUDE_CONFIG_DIR`을 설정하면 이름 끝에 `-`와 폴더 경로 SHA-256의 앞 16진수 8자리가 붙습니다. 키체인 항목의 계정 이름은 `$USER`입니다. 그래서 폴더마다 키체인 항목이 따로 생기고, 폴더를 옮기거나 이름을 바꾸면 로그인이 사라집니다. macOS에서 `ccam rename`이 폴더 이름을 그대로 두는 이유입니다. 키체인에 쓰지 못하면 Claude Code는 [문서](https://code.claude.com/docs/en/authentication#credential-management)에 나온 대로 폴더 안의 `.credentials.json`을 대신 씁니다.

**모든 로그인이 폴더 안에 있는 것은 아닙니다.** API 키 없이 로그인한 Claude Console 로그인은 폴더 밖에 저장되므로, 폴더를 나눠도 이런 로그인 두 개를 따로 둘 수 없습니다. claude.ai 로그인과 API 키는 폴더마다 따로 저장됩니다.

## Windows에서는 폴더가 어디에 있나요?

기본값은 `%USERPROFILE%\.claude`입니다. 로그인 정보는 그 안의 `.credentials.json`에 있고, Claude Code가 Windows 자격 증명 관리자를 쓰도록 설정되어 있다면 macOS처럼 폴더 경로에서 만든 이름으로 그곳에 저장됩니다. 계정을 하나 더 쓸 때마다 Linux, macOS와 마찬가지로 `CLAUDE_CONFIG_DIR`을 다른 폴더로 정하세요.

## 폴더끼리 파일을 공유할 수 있나요?

심볼릭 링크를 쓰면 됩니다. Claude Code는 링크된 `settings.json`이나 `projects/` 폴더를 통해 읽고 쓰며, 링크도 그대로 둡니다. 예외는 MCP 서버입니다. 로그인 정보와 같은 `.claude.json`에 들어 있으므로, 대신 `--mcp-config`로 넘기세요.

ccam은 바로 이 규칙들 위에서 동작합니다. 폴더를 링크하는 방식은 [공유](/features/share)를, 전체 흐름은 [여러 계정 쓰기 가이드](/guides/multiple-claude-code-accounts)를 참고하세요.

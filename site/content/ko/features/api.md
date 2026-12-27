---
title: API 키 계정
description: "ccam add --api로 Anthropic API나 게이트웨이용 API 키 계정을 추가합니다. 키는 실행할 때마다 환경 변수나 명령에서 읽고, 어디에도 저장하지 않습니다."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

API 키 계정은 Claude 구독 로그인 대신 API 키로 Claude Code를 시작합니다. 키는 Anthropic API용일 수도 있고, LiteLLM이나 OpenRouter 게이트웨이처럼 같은 Messages 형식을 쓰는 다른 엔드포인트용일 수도 있습니다. ccam은 키를 저장하지 않습니다. 계정을 시작할 때마다 환경 변수나 비밀번호 관리자 같은 명령에서 키를 읽어, 그 Claude Code 프로세스에만 넘깁니다.

## 사용법

```sh
ccam add api --api --key-from env:ANTHROPIC_KEY_WORK
ccam add gw --api --base-url https://llm.example.com --auth bearer \
  --model claude-sonnet-5-5 --key-from 'command:pass show llm/gateway-key'
ccam add mac --api --key-from 'command:security find-generic-password -s anthropic-api -w'
ccam gw -p "summarise the open issues"
ccam list
```

```console
$ ccam list
   #  Name      Shortcut  Email                   Groups   Last used
*  1  personal  -         me@example.com          default  2h ago
   2  gw        -         (API: llm.example.com)  default  -
```

API 키 계정도 다른 계정처럼 그룹에 들어가고(기본은 설정, `CLAUDE.md`, 확장 기능, MCP 서버를 공유하는 `default` 그룹), 단축 명령, `ccam folder`, `ccam ext`도 똑같이 쓸 수 있습니다.

## 옵션

| 옵션 | 동작 | 기본값 |
| --- | --- | --- |
| `--api` | 로그인하는 대신 API 키 계정을 추가합니다 | 꺼짐 |
| `--key-from env:NAME` | 환경 변수 `NAME`에서 키를 읽습니다 | |
| `--key-from command:COMMAND` | `COMMAND`를 실행해(`sh -c`로, Windows에서는 따옴표를 그대로 둔 채 `cmd /d /s /c "…"`로) 출력한 첫 줄을 키로 씁니다 | |
| `--base-url <url>` | 엔드포인트(`ANTHROPIC_BASE_URL`) | Anthropic API |
| `--auth api-key\|bearer` | 키를 `ANTHROPIC_API_KEY`(`x-api-key`)로 보낼지, 게이트웨이가 흔히 요구하는 `ANTHROPIC_AUTH_TOKEN`(`Authorization: Bearer`)으로 보낼지 정합니다 | `api-key` |
| `--model <model>` | 모델(`ANTHROPIC_MODEL`) | Claude Code 기본값 |

설정은 `config.toml`에 저장됩니다.

```toml
[[profile]]
name = 'gw'
slot = 2

[profile.api]
base_url = 'https://llm.example.com'
key_from = 'command:pass show llm/gateway-key'
auth = 'bearer'
model = 'claude-sonnet-5-5'
```

## 동작 방식

계정을 시작할 때마다 평소의 확인을 마친 뒤, Claude Code가 시작되기 전에 다음을 합니다.

1. 키를 읽습니다. `env:`는 환경 변수에서, `command:`는 명령을 30초 제한으로 실행해 읽습니다. 명령이 터미널에서 비밀번호를 물어도 되고, 명령의 오류 출력도 터미널로 나옵니다. 키가 비어 있으면 키를 어디서 찾으려 했는지 알려 주며 실행을 멈춥니다.
2. Claude Code의 로그인 방식이나 제공자를 정하는 변수 가운데 물려받은 것은 모두 지웁니다.
   - 키와 토큰: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`
   - 엔드포인트: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`
   - 제공자 전환: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`

   그래서 셸에 다른 용도로 설정해 둔 키가 이 계정에 섞여 들지 않고, 구독 로그인이 이 계정의 키보다 앞서지도 않습니다.
3. 값이 있으면 `ANTHROPIC_BASE_URL`과 `ANTHROPIC_MODEL`을 정하고, 키를 `ANTHROPIC_API_KEY`나 `ANTHROPIC_AUTH_TOKEN`으로 정합니다.

구독 로그인 계정은 지금처럼 물려받은 환경 변수를 그대로 씁니다. 대화형 세션에서는 Claude Code가 환경 변수에서 찾은 키를 쓸지 한 번 물을 수 있습니다.

## setup-token 계정

`claude setup-token`은 브라우저로 로그인할 수 없는 컴퓨터를 위해 Claude 구독용 장기 토큰을 출력합니다. ccam은 이런 토큰으로 계정을 시작할 수 있습니다.

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

API 키처럼 ccam은 토큰을 저장하지 않습니다. 실행할 때마다 읽어, API 키 계정에서와 같이 상속된 변수를 지운 뒤 그 Claude Code에만 `CLAUDE_CODE_OAUTH_TOKEN`으로 넘깁니다.

- 사용량 엔드포인트는 이런 토큰에 응답하지 않습니다. `ccam usage`는 Claude Code가 상태 표시줄이나 한도에서 알린 값을 보여 주고, 그 전에는 `usage not known yet`을 보여 줍니다.
- 자동 선택은 5시간 사용량을 아는 계정만 고르며, `--cross-org`나 `cross_org = true`일 때만 고릅니다. 토큰이 누구의 구독인지 ccam이 알 수 없기 때문입니다. `auto_switch`는 이 계정으로, 또는 이 계정에서 세션을 옮기지 않습니다.

## 안전장치와 예외 상황

- 키는 `config.toml`, 캐시, 로그 어디에도 쓰지 않으며, `ccam --dry-run gw`도 키를 읽지 않습니다. `command:` 출처는 미리 보기에서 실행하지 않습니다. 대신 엔드포인트, 모델, 키를 어디서 읽는지를 보여 줍니다.

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  실행 때 지우는 물려받은 변수는 줄 앞에 `env -u <name>`으로 나옵니다. `env:` 출처의 변수가 비어 있으면 미리 보기도 실제 실행처럼 실패합니다.
- `ccam add --api`는 `env:` 출처를 바로 확인해 변수가 비어 있으면 경고합니다. `command:` 출처는 실행할 때까지 실행하지 않습니다.
- API 키 계정에는 로그인이 없으므로 `ccam login`과 `ccam logout`은 거부합니다. `ccam doctor`는 엔드포인트와 키 출처를 보여 주고, `env:` 변수가 비어 있으면 경고합니다.
- `ccam usage`는 이 계정을 `no limits (API)`로 표시합니다. API 키에는 비교할 5시간 한도나 주간 한도가 없으므로 `ccam next --auto`, `--fallback`, `ccam pick`은 구독 계정 중에서만 고릅니다.
- 공유하는 `settings.json`에 `env` 블록이나 `apiKeyHelper`가 있으면 API 키 계정을 포함해 그룹의 모든 계정에 적용됩니다. 제공자 설정은 공유 설정에 넣지 말거나, API 키 계정을 `settings`를 공유하지 않는 그룹에 넣으세요.
- 키나 토큰은 그 계정에만 남습니다. 이 계정의 세션 안에서 다른 계정을 시작해도 ccam은 키나 토큰을 넘기지 않습니다.

## 관련 문서

- [계정 추가](/features/accounts)
- [계정 전환](/features/launch)
- [명령어 레퍼런스](/docs/commands)

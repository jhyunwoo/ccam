---
title: "Аккаунты с ключом API"
description: "ccam add --api добавляет аккаунт с ключом API для API Anthropic или шлюза; ключ читается при запуске из переменной или команды и нигде не хранится."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

Аккаунт с ключом API запускает Claude Code не со входом по подписке Claude, а с ключом API. Ключ может быть от API Anthropic или от любого эндпоинта, который понимает тот же формат Messages, например шлюза LiteLLM или OpenRouter. ccam ключ не хранит: он читает его при каждом запуске аккаунта — из переменной окружения или из команды, например из менеджера паролей, — и передаёт только этому процессу Claude Code.

## Использование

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

Аккаунт с ключом API вступает в группы, как любой другой (по умолчанию — в группу `default`, где общие настройки, `CLAUDE.md`, расширения и MCP-серверы), и работает с короткими командами, `ccam folder` и `ccam ext`.

## Параметры

| Параметр | Что делает | По умолчанию |
| --- | --- | --- |
| `--api` | Добавить аккаунт с ключом API вместо входа | выкл. |
| `--key-from env:NAME` | Читать ключ из переменной окружения `NAME` | |
| `--key-from command:COMMAND` | Выполнить `COMMAND` (через `sh -c`, а в Windows — так, как если бы она была набрана в `cmd /d /s /c "…"`, с сохранением кавычек) и взять первую строку её вывода | |
| `--base-url <url>` | Эндпоинт (`ANTHROPIC_BASE_URL`) | API Anthropic |
| `--auth api-key\|bearer` | Передавать ключ как `ANTHROPIC_API_KEY` (`x-api-key`) или как `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`, обычно этого ждут шлюзы) | `api-key` |
| `--model <model>` | Модель (`ANTHROPIC_MODEL`) | модель Claude Code по умолчанию |

Настройки хранятся в `config.toml`:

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

## Как это работает

При каждом запуске аккаунта, после обычных проверок и до старта Claude Code:

1. ccam читает ключ: для `env:` — из окружения, для `command:` — выполнив команду, на которую отводится 30 секунд. Команда может запросить пароль в терминале; её поток ошибок тоже выводится в терминал. Пустой ключ останавливает запуск с сообщением о том, где ccam ожидал найти ключ.
2. Убирает все унаследованные переменные, которые определяют, как Claude Code выполняет вход и каким провайдером пользуется:
   - ключи и токены: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - эндпоинт: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - переключатели провайдера: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`.

   Ключ, заданный в вашей оболочке для чего-то другого, в этот аккаунт не попадёт, а вход по подписке не возьмёт верх над его ключом.
3. Задаёт `ANTHROPIC_BASE_URL` и `ANTHROPIC_MODEL`, если они указаны, а ключ передаёт как `ANTHROPIC_API_KEY` или `ANTHROPIC_AUTH_TOKEN`.

Аккаунты со входом по подписке, как и прежде, получают унаследованное окружение без изменений. В интерактивной сессии Claude Code может один раз спросить, использовать ли ключ, найденный в окружении.

## Аккаунты с токеном setup-token

`claude setup-token` выводит долгоживущий токен подписки Claude — для компьютеров, где войти через браузер нельзя. ccam умеет запускать аккаунт с таким токеном:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

Как и ключ API, токен ccam не хранит. Он читает его при каждом запуске и передаёт этому Claude Code как `CLAUDE_CODE_OAUTH_TOKEN`, предварительно убрав те же унаследованные переменные.

- Эндпоинт использования на такой токен не отвечает. `ccam usage` показывает то, что Claude Code сообщил в строке состояния или при лимите, а до тех пор — `usage not known yet`.
- Автоматический выбор берёт этот аккаунт, только если известно его использование за 5 часов и только с `--cross-org` или `cross_org = true`: ccam не знает, чья это подписка. `auto_switch` никогда не переносит сессию на этот аккаунт и с него.

## Безопасность и особые случаи

- Ключ никогда не записывается ни в `config.toml`, ни в кэш, ни в журнал, а `ccam --dry-run gw` его не читает: при пробном запуске источник `command:` не выполняется. Вместо ключа пробный запуск показывает эндпоинт, модель и то, откуда берётся ключ:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  Унаследованная переменная, которую запуск убирает, показывается в начале как `env -u <name>`. Если у источника `env:` переменная пуста, пробный запуск завершается ошибкой, как и настоящий запуск.
- `ccam add --api` сразу проверяет источник `env:` и предупреждает, если переменная пуста; источник `command:` до запуска не выполняется.
- `ccam login` и `ccam logout` отказываются работать с аккаунтом с ключом API: входа у него нет. `ccam doctor` показывает его эндпоинт и источник ключа и предупреждает, если переменная `env:` пуста.
- `ccam usage` показывает для него `no limits (API)`. `ccam next --auto`, `--fallback` и `ccam pick` выбирают только среди аккаунтов с подпиской: у ключа API нет ни 5-часового, ни недельного лимита, которые можно было бы сравнить.
- Общий `settings.json` с блоком `env` или `apiKeyHelper` действует на все аккаунты группы, включая аккаунты с ключом API. Либо не храните настройки провайдера в общих настройках, либо поместите аккаунт с ключом API в группу без `settings`.
- Ключ или токен остаётся у своего аккаунта: если из сессии этого аккаунта вы запускаете другой, ccam его не передаёт.

## См. также

- [Добавление аккаунтов](/features/accounts)
- [Переключение аккаунтов](/features/launch)
- [Справочник команд](/docs/commands)

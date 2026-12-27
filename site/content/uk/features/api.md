---
title: "Облікові записи з ключем API"
description: "ccam add --api додає обліковий запис із ключем API для API Anthropic або шлюзу. Ключ ccam читає під час запуску зі змінної чи команди й ніколи не зберігає."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

Обліковий запис із ключем API запускає Claude Code не зі входом за підпискою Claude, а з ключем API. Ключ може бути від API Anthropic або від будь-якої кінцевої точки, що розуміє той самий формат Messages, як-от шлюз LiteLLM чи OpenRouter. ccam ключ не зберігає: він читає його під час кожного запуску облікового запису зі змінної середовища або з команди, наприклад менеджера паролів, і передає тільки цьому процесу Claude Code.

## Як користуватися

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

Обліковий запис із ключем API входить до груп, як і будь-який інший (за замовчуванням до групи `default`, де спільні налаштування, `CLAUDE.md`, розширення та сервери MCP), і працює з короткими командами, `ccam folder` і `ccam ext`.

## Параметри

| Параметр | Що робить | За замовчуванням |
| --- | --- | --- |
| `--api` | Додає обліковий запис із ключем API замість входу | вимкнено |
| `--key-from env:NAME` | Читає ключ зі змінної середовища `NAME` | |
| `--key-from command:COMMAND` | Виконує `COMMAND` (через `sh -c`, а у Windows — у `cmd /d /s /c "…"` точно так, як її введено, зі збереженням лапок) і бере перший рядок, який вона виведе | |
| `--base-url <url>` | Кінцева точка (`ANTHROPIC_BASE_URL`) | API Anthropic |
| `--auth api-key\|bearer` | Передає ключ як `ANTHROPIC_API_KEY` (`x-api-key`) або як `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`, якого зазвичай чекають шлюзи) | `api-key` |
| `--model <model>` | Модель (`ANTHROPIC_MODEL`) | модель Claude Code за замовчуванням |

Ці налаштування зберігаються в `config.toml`:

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

## Як це працює

Під час кожного запуску облікового запису, після звичайних перевірок і до старту Claude Code:

1. ccam читає ключ: для `env:` — із середовища, для `command:` — виконуючи команду з тайм-аутом 30 секунд. Команда може запитати пароль у терміналі, і її потік помилок теж виводиться в термінал. Якщо ключ порожній, запуск зупиняється з повідомленням, де ccam очікував знайти ключ.
2. Прибирає всі успадковані змінні, які визначають, як Claude Code входить і з яким провайдером працює:
   - ключі й токени: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - кінцева точка: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - перемикачі провайдера: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`.

   Тож ключ, який ви задали в оболонці для чогось іншого, до цього облікового запису не потрапить, а вхід за підпискою не візьме гору над його ключем.
3. Задає `ANTHROPIC_BASE_URL` і `ANTHROPIC_MODEL`, якщо їх указано, а ключ передає як `ANTHROPIC_API_KEY` або `ANTHROPIC_AUTH_TOKEN`.

Облікові записи зі входом за підпискою, як і раніше, отримують успадковане середовище без змін. В інтерактивному сеансі Claude Code може один раз запитати, чи брати ключ, знайдений у середовищі.

## Облікові записи з setup-token

`claude setup-token` виводить довготривалий токен підписки Claude для комп'ютерів, де увійти через браузер не можна. ccam може запустити обліковий запис із таким токеном:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

Як і ключ API, токен ccam не зберігає. Він читає його під час кожного запуску й передає цьому Claude Code як `CLAUDE_CODE_OAUTH_TOKEN`, попередньо прибравши ті самі успадковані змінні.

- Кінцева точка використання на такий токен не відповідає. `ccam usage` показує те, що Claude Code повідомив у рядку стану або на ліміті, а до того — `usage not known yet`.
- Автоматичний вибір бере такий обліковий запис, лише коли відомо його 5-годинне використання, і лише з `--cross-org` або `cross_org = true`, бо ccam не може визначити, чия це підписка. `auto_switch` ніколи не переносить сеанс у такий обліковий запис і з нього.

## Безпека та граничні випадки

- Ключ ніколи не потрапляє в `config.toml`, кеш чи журнал, а `ccam --dry-run gw` його не читає: під час пробного запуску джерело `command:` не виконується. Натомість пробний запуск показує кінцеву точку, модель і те, звідки береться ключ:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  Успадкована змінна, яку запуск прибирає, з'являється на початку як `env -u <name>`. Якщо змінна джерела `env:` порожня, пробний запуск завершується помилкою так само, як завершився б справжній запуск.
- `ccam add --api` одразу перевіряє джерело `env:` і попереджає, якщо змінна порожня; джерело `command:` виконується лише під час запуску.
- `ccam login` і `ccam logout` не працюють для облікового запису з ключем API, бо входу в нього немає. `ccam doctor` показує його кінцеву точку й джерело ключа та попереджає, коли змінна `env:` порожня.
- `ccam usage` показує для нього `no limits (API)`. `ccam next --auto`, `--fallback` і `ccam pick` вибирають лише серед облікових записів із підпискою, бо в ключа API немає 5-годинного чи тижневого ліміту, який можна було б порівняти.
- Спільний `settings.json` із блоком `env` або `apiKeyHelper` діє на всі облікові записи групи, зокрема й на облікові записи з ключем API. Не додавайте налаштувань провайдера до спільних налаштувань або додайте обліковий запис із ключем API до групи без `settings`.
- Ключ чи токен лишається в своєму обліковому записі: коли ви запускаєте інший обліковий запис зсередини сеансу цього, ccam його не передає.

## Пов'язані сторінки

- [Додавання облікових записів](/features/accounts)
- [Перемикання облікових записів](/features/launch)
- [Довідник команд](/docs/commands)

---
title: "Переключение аккаунтов"
description: "Запускайте Claude Code от имени любого аккаунта: ccam <name>, номер аккаунта, короткая команда вроде ccwork или панель. Аргументы уходят в claude как есть."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

Переключить аккаунт — значит запустить Claude Code от имени нужного аккаунта: командой `ccam work` или `ccam 2`, короткой командой вроде `ccwork` или с панели. Всё, что идёт после имени, передаётся в `claude` без изменений, поэтому ccam можно использовать везде, где вы набрали бы `claude`: в терминале, в скрипте или в конвейере. Сессия остаётся на своём аккаунте до самого завершения; как перенести разговор в другой аккаунт, описано на странице [«Продолжение работы при лимите»](/features/next).

## Использование

### Запуск аккаунта

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` запускает Claude Code от имени аккаунта `work`, а `ccam 2` — от имени аккаунта с номером 2 в `ccam list`. `ccam run work` — полная форма `ccam work`; `ccam run` без имени запускает аккаунт папки или аккаунт по умолчанию ([ниже](#without-an-account-name)). Аккаунт нельзя назвать так же, как команду ccam, например `add`, `list`, `run` или `usage`, поэтому `ccam <word>` всегда понимается однозначно.

### Передача аргументов в Claude Code

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

Аргументы после имени аккаунта ccam не разбирает, а передаёт в `claude` в том же порядке. Поэтому `ccam work --resume` выполняет `claude --resume` от имени `work`, а `ccam work --help` показывает справку Claude Code. Ставить `--` после имени необязательно. Стандартный ввод, код выхода и сигналы ведут себя так же, как у `claude`, так что можно передавать данные через конвейер и запускать ccam из скриптов.

Собственные параметры ccam читает только до имени аккаунта: это `--dry-run` и `--fallback` (о них ниже), `--no-auto-switch`, который при включённом `auto_switch` [оставляет сессию на её аккаунте](/features/auto-switch#keep-one-session-on-its-account), `-v` или `--version` первым аргументом, которые выводят `ccam <version>`, и `-h` или `--help`, которые в виде `ccam --help` или `ccam run --help` показывают справку ccam. После имени все аргументы относятся к Claude Code, в том числе `--dry-run` и `--help`.

### Короткие команды

Короткая команда — это отдельная команда для одного аккаунта, например `ccwork` для `work`. `ccam add` предлагает её создать, а `ccam shortcut` добавляет её позже:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

После этого `ccwork --resume` делает то же, что `ccam work --resume`. Как переименовать и удалить короткие команды и как они работают в Windows, рассказано на странице [«Короткие команды»](/features/shortcuts).

### Панель

Если стандартный ввод и вывод подключены к терминалу, `ccam` без аргументов открывает [панель](/features/dashboard), а иначе выводит то же, что `ccam list`. Выберите аккаунт (стрелками или набрав его номер) и нажмите `Enter`, чтобы его запустить; `n` запускает аккаунт с наибольшим запасом, а `o` предлагает `--continue`, `--resume` или другие аргументы. Панель закрывается до запуска Claude Code, поэтому терминал сначала возвращается в обычное состояние.

### Без имени аккаунта

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

Если первый аргумент начинается с `-` и не относится к собственным флагам ccam, аккаунт ccam выбирает сам, а все аргументы передаёт в Claude Code. Берётся аккаунт, заданный для текущей папки командой [`ccam folder`](/features/folder), а если такого нет — аккаунт по умолчанию: тот, что задан командой `ccam use`, или, если вы его не задавали, аккаунт с наименьшим номером ([подробнее](/docs/account-selection#starting-without-an-account-name)).

`ccam use work` назначает `work` аккаунтом по умолчанию. `ccam folder work ~/code/company` закрепляет `work` за этой папкой и всеми вложенными в неё, каким бы ни был аккаунт по умолчанию.

### Предварительный просмотр запуска

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` выводит команду, которую выполнил бы ccam, и завершается, не запуская Claude Code. Параметр можно указать так: `ccam --dry-run work`, `ccam run --dry-run work` или `ccam --dry-run` (для аккаунта папки или аккаунта по умолчанию), причём `--dry-run` и `--fallback` можно ставить в любом порядке.

Пробный запуск выводит одну строку, которую можно вставить в оболочку, а в Windows — в PowerShell. В начале строки идёт то, что запуск меняет в окружении: всегда `CLAUDE_CONFIG_DIR` и `CCAM_PROFILE`, `env -u <name>` для переменной, которую он убирает (например, унаследованной `CCAM_RELAY`), а для [аккаунта с ключом API](/features/api) — эндпоинт, модель и то, откуда берётся ключ (`ANTHROPIC_API_KEY="$WORK_KEY"`), но никогда не сам ключ:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

Строка для PowerShell после выполнения возвращает переменным прежние значения, как это делает `VAR=x cmd` в оболочке, и передаёт Claude Code его командную строку через `Start-Process`, поэтому Windows PowerShell 5.1 и PowerShell 7 выполняют её одинаково. Если запуск задаёт переменной пустое значение, строка с `#` под ней предупреждает, что PowerShell до версии 7.5 такую переменную не задаёт, а удаляет. Для `claude.cmd`, установленного через npm, строка выполняет ту же команду `cmd.exe`, что и настоящий запуск ([ниже](#safety-and-edge-cases)), и аргумент, который запуск там отклонил бы, приводит к ошибке и в пробном запуске.

### Повторный запуск при лимите

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` предназначен для запусков с `-p` и `--print`. Когда аккаунт упирается в лимит использования, ccam выполняет ту же команду ещё раз от имени аккаунта с выполненным входом и наибольшим запасом и передаёт дальше вывод только того запуска, который завершился ([как ccam это решает](/features/next#run-again-at-the-limit)). Без `-p` ccam останавливается и советует `ccam next --auto --continue`.

## Как это работает

Запуск добавляет около 4 мс перед стартом Claude Code. ccam читает `~/.config/ccam/config.toml`, находит аккаунт, проверяет ссылки между папкой аккаунта и его группами, добавляет MCP-серверы группы, отмечает сессию и заменяет себя на `claude`, указав в `CLAUDE_CONFIG_DIR` папку аккаунта, а в `CCAM_PROFILE` — его имя. Ни один процесс ccam после этого не продолжает работать, если только вы не включили `relay` или [`auto_switch`](/features/auto-switch). Каждый шаг подробно разобран на странице [«Как устроен ccam»](/docs/how-it-works#starting-claude-code).

### Remote Control

`ccam work rc` (или `ccam work remote-control`) запускает Claude Code в режиме Remote Control от имени `work`. Сессии Remote Control читают MCP-серверы только из `.claude.json` аккаунта, поэтому, если у аккаунта общие MCP-серверы, ccam сначала предлагает скопировать их туда ([Remote Control с ccam](/guides/remote-control)).

## Безопасность и особые случаи

- Если в оболочке задана переменная `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` или `ANTHROPIC_AUTH_TOKEN`, Claude Code может использовать этот ключ или токен вместо собственного входа аккаунта, поэтому перед запуском ccam предупреждает об этом в стандартный поток ошибок (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). Эти переменные ccam только читает, а [аккаунт с ключом API](/features/api), наоборот, их очищает.
- Если имя или номер неизвестны, ccam останавливается с сообщением `no account "<name>"` и советует `ccam list`. Если аккаунтов нет вовсе, ccam предлагает добавить аккаунт командой `ccam add <name>`.
- Если общий путь превратился в обычный файл или указывает не туда, ccam останавливается с сообщением `stopped because of share link problems:`, перечисляет проблемы и просит выполнить `ccam doctor --fix`. Во время запуска ccam данные не перемещает.
- Если в той же папке уже работает другая сессия Claude Code, у которой общая с этим аккаунтом история разговоров (та же группа), ccam предупреждает, что истории могут перемешаться, и спрашивает `Run anyway? [y/N]`. Папки сравниваются после раскрытия символических ссылок. Без терминала (стандартный ввод из `/dev/null` тоже считается отсутствием терминала) или из фонового задания ccam выводит предупреждение и продолжает. Новый запуск с `-p` начинает собственный разговор, поэтому предупреждения не получает, а `--version`, `--help` и подкоманды, которые не открывают разговор, например `mcp`, `auth` или `plugin`, вообще не проверяются.
- С `--dry-run` ccam пропускает синхронизацию MCP, уведомление о новых серверах, примечание о `mcp list`, проверку истории, отметку сессии, заголовок терминала и запись времени последнего использования, а себя на Claude Code не заменяет. Ссылки общего доступа он всё равно проверяет и создаёт недостающую ссылку, как обычный запуск.
- Если `work` уже запущен, `ccam work rc` не трогает `.claude.json`, сообщает об этом и запускает Remote Control без серверов группы; чтобы скопировать их, выполните команду ещё раз, когда сессия завершится. С `--dry-run` сообщение выводится, но ccam ничего не спрашивает и не копирует.
- С `mcp_strategy = "sync"` при неудачной синхронизации выводится `ccam: MCP sync failed (launching anyway): …`, и Claude Code запускается с теми серверами, которые у него уже были.
- В Windows `claude.cmd`, установленный через npm, запускается в `cmd.exe`, причём полный путь к нему и каждый аргумент берутся в кавычки, чтобы `cmd.exe` не принял ни один из них за свой синтаксис (`&`, `%PATH%`). Аргумент с переводом строки так передать нельзя, поэтому он отклоняется с советом установить нативную версию Claude Code.

## См. также

- [Короткие команды](/features/shortcuts)
- [Аккаунты по папкам](/features/folder)
- [Панель управления](/features/dashboard)
- [Как устроен ccam](/docs/how-it-works)
- [Remote Control с ccam](/guides/remote-control)
- [Справочник команд](/docs/commands)

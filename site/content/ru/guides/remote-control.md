---
title: "Remote Control с ccam"
description: "Remote Control от имени любого аккаунта: ccam <name> rc, действующие параметры, зачем ccam предлагает скопировать общие MCP-серверы и как решать проблемы."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` запускает Claude Code в режиме Remote Control от имени аккаунта `work`, и сессиями на этом компьютере можно управлять из claude.ai/code или мобильного приложения Claude. Всё работает как `claude rc`, кроме одного: если у аккаунта есть общие MCP-серверы, ccam один раз спросит, скопировать ли их в `.claude.json` аккаунта, ведь сессии Remote Control берут серверы только из этого файла.

## Запуск

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` запускает Remote Control от имени аккаунта `work`, а `ccam 2 rc` — от имени аккаунта с номером 2 в `ccam list`. `remote-control` — полное название `rc`. [Короткая команда](/features/shortcuts) работает так же: `ccwork rc` — то же самое, что `ccam work rc`. Выполните команду в папке, где хотите работать, затем откройте claude.ai/code или приложение Claude, войдя в тот же аккаунт Claude, что и `work`.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

Параметры после `rc` передаются в Remote Control без изменений: `--name laptop` задаёт имя сессии, которое видно в claude.ai/code, а `--spawn worktree` запускает каждую новую сессию в отдельном git worktree ([параметры Remote Control](#remote-control-options)).

```sh
ccam --dry-run work rc
```

`--dry-run` перед именем аккаунта выводит команду, а не выполняет её ([параметры ccam](#ccam-options-and-settings)).

## Параметры

Здесь встречаются параметры двух видов. Собственные параметры ccam ставятся перед именем аккаунта или задаются в настройках ccam, а параметры Remote Control идут после `rc` и попадают в Claude Code без изменений.

### Параметры и настройки ccam

| Параметр или настройка | Что делает | По умолчанию |
| --- | --- | --- |
| `--dry-run` (перед аккаунтом) | Выводит окружение и команду, а также предупреждение о MCP, если оно есть. Ничего не спрашивает и не копирует | выкл. |
| `mcp_strategy = "sync"` в начале `~/.config/ccam/config.toml` | Копирует серверы группы в `.claude.json` перед каждым запуском, с Remote Control или без, так что вопрос не возникает никогда | `"flag"` |
| `ccam group leave <group> work` | Убирает аккаунт из группы, через которую у него общие MCP-серверы. Серверы группы копируются в его `.claude.json` как собственные, поэтому они есть у Remote Control и вопрос не возникает; с `--fresh` у аккаунта остаются только его собственные серверы | в `default` |

Если у аккаунта есть общие MCP-серверы, а в его `.claude.json` нет текущего списка группы или оттуда пропал скопированный сервер, ccam спрашивает `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`. `y` копирует серверы, а `N` или Enter запускает Remote Control без них.

### Параметры Remote Control

Всё, что идёт после `rc`, относится к Claude Code. Ниже перечислены параметры `claude remote-control` в Claude Code 2.1.304; список для вашей версии выводит `ccam work rc --help`.

| Параметр | Что делает |
| --- | --- |
| `--name <name>` | Имя сессии, которое видно в claude.ai/code |
| `--remote-control-session-name-prefix <prefix>` | Префикс для автоматически созданных имён сессий (по умолчанию — имя хоста) |
| `-c`, `--continue` | Заново подключается к последней сессии, которую Remote Control записал для этой папки, — примерно в течение 4 часов |
| `--session-id <id>` | Заново подключается к указанной сессии |
| `--permission-mode <mode>` | Режим разрешений для новых сессий: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` или `plan` |
| `--spawn <mode>` | `same-dir` (по умолчанию), `worktree` (отдельный git worktree для каждой сессии) или `session` (одна сессия; Remote Control завершается вместе с ней) |
| `--capacity <N>` | Наибольшее число одновременных сессий в режимах `same-dir` и `worktree` (по умолчанию 32) |
| `--[no-]create-session-in-dir` | Создавать при запуске первую сессию в текущей папке (по умолчанию включено) |
| `--[no-]chrome` | Claude in Chrome для новых сессий (по умолчанию выключено) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | Отладочный и подробный вывод |

ccam находит команду Claude Code так же, как сам Claude Code, — пропуская параметры вместе с их значениями, поэтому и `ccam work rc --name laptop`, и `ccam work --model opus rc` запускают Remote Control. Параметр, которого ccam не знает, считается параметром без значения, так что для надёжности ставьте `rc` сразу после имени аккаунта.

## Что делает ccam

Запуск идёт обычным путём ([Переключение аккаунтов](/features/launch)), но шаг с MCP меняется:

<!-- motion:launch-rc -->

1. Как и при любом запуске, ccam находит аккаунт, проверяет его ссылки общего доступа и находит исполняемый файл `claude`.
2. Видит, что команда — `rc` или `remote-control`, и не добавляет `--mcp-config`.
3. Если у аккаунта есть общие MCP-серверы, сравнивает `mcp.json` группы с `sync-stamp` в `~/.local/state/ccam/mcp/work/` и проверяет, что каждый сервер группы всё ещё есть в `.claude.json`. Если в `.claude.json` уже лежат актуальные серверы или у группы их нет, ccam сразу переходит к шагу 6.
4. Иначе называет серверы, которых не будет в сессиях:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. При ответе `y` сохраняет резервную копию `.claude.json`, берёт блокировку самого Claude Code, добавляет серверы группы в `mcpServers` и не трогает остальные серверы аккаунта. Если у аккаунта есть собственный сервер с тем же именем, что и у сервера группы, ccam оставляет сервер аккаунта и сообщает об этом. При ответе `N`, без терминала или пока аккаунт запущен, ccam ничего не меняет и тоже сообщает об этом:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. Отмечает сессию, указывает в `CLAUDE_CONFIG_DIR` папку аккаунта и через `exec` заменяет себя на `claude rc`.

Дальше Remote Control работает как сервер. Каждая сессия, которую он для вас запускает, — дочерний процесс этого сервера, поэтому она работает от имени `work`: со входом, настройками и историей разговоров `work`, а расход идёт в счёт лимита использования `work`. Пока работает сервер Remote Control, запущенный через ccam, ccam считает аккаунт запущенным. Сервер, запущенный обычной командой `claude remote-control`, учитывается, только пока у него есть сессии: сервер без сессий ccam не видит.

Разницу видно в пробном запуске: обычный запуск передаёт серверы группы аргументом, а Remote Control — нет:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## Почему так устроено

**Remote Control не принимает `--mcp-config`.** При обычном запуске ccam передаёт серверы группы в Claude Code как `--mcp-config=<path>` и никогда не пишет в файлы Claude Code. Но `claude remote-control` отвергает этот параметр перед названием своей команды и не принимает его после, поэтому до ccam 0.6.0 `ccam work rc` не работал ни в одном аккаунте с общими MCP-серверами. Теперь ccam этот параметр не добавляет.

**Его сессии берут серверы только из `.claude.json`.** Сессии, которые запускает Remote Control, не наследуют параметры командной строки, и пользовательские MCP-серверы они находят только в `.claude.json` аккаунта. В этом же файле хранятся данные входа аккаунта и состояние по папкам, поэтому заменить его ссылкой на общую копию, как `settings.json`, ccam не может. Остаётся единственный способ передать сессиям общий список — скопировать серверы в этот файл.

**ccam спрашивает, прежде чем записывать.** При стратегии с флагом, которая действует по умолчанию, ccam при запуске не трогает `.claude.json`. Remote Control — единственный запуск, при котором туда приходится писать, поэтому ccam сначала спрашивает, сохраняет резервную копию и меняет только `mcpServers`. (Помимо запусков, туда пишут ещё `ccam mcp import`, а также выход из общего доступа к MCP и возвращение в него — их планы об этом предупреждают.)

**Пока аккаунт запущен, ccam туда не пишет.** Во время сессии Claude Code перезаписывает `.claude.json`, и изменение, сделанное извне, потерялось бы или было бы затёрто. Поэтому ccam пропускает копирование, если запущена любая сессия аккаунта, в том числе другой сервер Remote Control или Claude Code, запущенный без ccam.

**Вопрос задаётся один раз на каждое изменение.** После копирования в `sync-stamp` хранится время изменения `mcp.json` группы. Снова ccam спросит, только когда этот файл изменится (например, после `ccam mcp add`) или когда скопированный сервер пропадёт из `.claude.json`. Если ответить `N`, копии так и нет, поэтому вопрос будет появляться при каждом запуске Remote Control.

**`ccam mcp` поддерживает копии в актуальном состоянии.** Когда имена совпадают, запись в `.claude.json` берёт верх над `--mcp-config`, и старая копия скрывала бы более новое определение сервера даже при обычных запусках. Поэтому `ccam mcp add`, `add-json`, `remove` и `import`, а также `ccam migrate` обновляют копии во всех незапущенных аккаунтах и сообщают, если копия изменилась:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**Без терминала ответ — «нет».** Remote Control часто запускают из скрипта, как службу или через `nohup`, и ответить там некому. Тогда ccam не ждёт ответа, а запускает Remote Control без серверов.

## Проблемы и решения

### В сессиях Remote Control нет общих MCP-серверов

На вопрос ответили `N`, терминала не было или аккаунт был запущен. Остановите Remote Control, закройте остальные сессии аккаунта и снова выполните `ccam work rc` в терминале, ответив `y`. Чтобы вопрос больше не появлялся, задайте `mcp_strategy = "sync"` в `~/.config/ccam/config.toml`. Набор серверов в работающей сессии не меняется, поэтому после копирования начните новую сессию.

### «Account work is running, so its .claude.json is left alone»

Сессия `work` ещё открыта: обычный `ccam work`, короткая команда или другой сервер Remote Control. Завершите её и снова выполните `ccam work rc`. Сессии других аккаунтов не в счёт.

### ccam спрашивает каждый раз

Серверы ещё не скопированы. Ответьте `y` один раз или задайте `mcp_strategy = "sync"`. Если серверы в Remote Control вам вообще не нужны, уберите у аккаунта общие MCP-серверы, не сохраняя их: `ccam group leave default work --fresh`. Или вынесите MCP в отдельную группу, в которую этот аккаунт не входит. Обычный `ccam group leave` копирует серверы группы в `.claude.json` аккаунта, и тогда они есть у Remote Control.

### `ccam work rc` сразу завершается с ошибкой про `--mcp-config`

Ваш ccam старше 0.6.0 и передаёт `--mcp-config` в Remote Control. Выполните `ccam update`. В актуальной версии ccam такая ошибка означает, что перед `rc` стоял незнакомый параметр со значением и ccam принял это значение за команду. Ставьте `rc` сразу после имени аккаунта.

### Изменение через `ccam mcp` не доходит до Remote Control

`ccam mcp add` и `remove` обновляют копии только в незапущенных аккаунтах и предупреждают об этом: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Остановите Remote Control и запустите снова: ccam увидит изменившийся `mcp.json` и спросит ещё раз.

### Вместо сервера группы используется мой собственный

Если у аккаунта есть собственный сервер с тем же именем, что и у сервера группы, при копировании ccam оставляет его на месте и сообщает: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. Чтобы пользоваться сервером группы, удалите сервер аккаунта (`claude mcp remove -s user <name>`). Чтобы ваш вариант получили все аккаунты, перенесите его в группу командой `ccam mcp import work <server> --force`. Резервные копии `.claude.json` лежат в `~/.local/state/ccam/mcp/work/backups/`; там хранятся пять самых новых.

### Нужно удалить скопированные серверы

`ccam mcp remove <server>` удаляет сервер из группы и из всех копий. Чтобы вернуть всё как было до копирования, восстановите самую новую резервную копию из `~/.local/state/ccam/mcp/work/backups/`, пока ни одна сессия аккаунта не запущена.

### Remote Control спрашивает, доверять ли папке, или завершается без терминала

Доверие к папкам хранится в `.claude.json` отдельно для каждого аккаунта, поэтому папка, которой вы доверяете в аккаунте `personal`, для `work` новая. Один раз выполните в этой папке `ccam work` и подтвердите доверие, а затем запускайте там Remote Control.

### «You must be logged in with a Claude account that has a subscription»

Для Remote Control нужен вход по подписке Claude. Проверьте email аккаунта в `ccam list` и при необходимости войдите заново командой `ccam login work`.

### Сессия не появляется на телефоне

В приложении Claude или на claude.ai/code выполнен вход в другой аккаунт Claude. Сравните его с email, который `ccam list` показывает для `work`.

### ccam предупреждает, что в этой папке работает другая сессия Claude Code с общей историей разговоров

В этой же папке запущен другой аккаунт, который делит с этим историю разговоров через ту же группу. Если обе сессии продолжат один и тот же разговор, история может перепутаться. Отвечайте `y`, только если они будут работать с разными разговорами, или запустите Remote Control в другой папке.

## См. также

- [Переключение аккаунтов](/features/launch)
- [Общие MCP-серверы](/features/mcp)
- [Общий доступ между аккаунтами](/features/share)
- [Добавление аккаунтов](/features/accounts)

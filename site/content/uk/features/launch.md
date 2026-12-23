---
title: "Перемикання облікових записів"
description: "Запускайте Claude Code в будь-якому обліковому записі: ccam <name>, номер, коротка команда на зразок ccwork чи панель керування. Аргументи йдуть у claude як є."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

Щоб перемкнути обліковий запис, запустіть Claude Code від імені потрібного: через `ccam work`, `ccam 2`, коротку команду на зразок `ccwork` або панель керування. Усе, що стоїть після назви, потрапляє в `claude` без змін, тож запускайте ccam усюди, де ввели б `claude`: у терміналі, у скрипті чи з введенням через конвеєр. Сеанс лишається в тому самому обліковому записі, доки не завершиться; як перенести розмову в інший обліковий запис, читайте на сторінці [Продовження роботи після ліміту](/features/next).

## Як користуватися

### Запуск облікового запису

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` запускає Claude Code від імені облікового запису `work`, а `ccam 2` — від імені облікового запису з номером 2 у `ccam list`. `ccam run work` — повна форма `ccam work`; `ccam run` без назви запускає обліковий запис теки або обліковий запис за замовчуванням ([нижче](#without-an-account-name)). Назва облікового запису не може збігатися з назвою команди ccam, як-от `add`, `list`, `run` чи `usage`, тож `ccam <word>` ніколи не буває неоднозначним.

### Передавання аргументів у Claude Code

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

Аргументів після назви облікового запису ccam не читає, а передає їх у `claude` в тому самому порядку. Тож `ccam work --resume` виконує `claude --resume` від імені `work`, а `ccam work --help` показує довідку Claude Code. `--` після назви ставити необов'язково. Стандартне введення, код виходу й сигнали поводяться так само, як із `claude`, тож можна передавати введення через конвеєр і запускати ccam зі скриптів.

Власні параметри ccam читає лише перед назвою облікового запису: `--dry-run` і `--fallback` (див. нижче), `--no-auto-switch`, що [залишає сеанс у його обліковому записі](/features/auto-switch#keep-one-session-on-its-account), коли `auto_switch` увімкнено, `-v` або `--version` першим аргументом, що виводить `ccam <version>`, а також `-h` або `--help`, що показує довідку ccam, коли ви пишете `ccam --help` чи `ccam run --help`. Після назви кожен аргумент належить Claude Code, зокрема `--dry-run` і `--help`.

### Короткі команди

Коротка команда — це окрема команда для одного облікового запису, наприклад `ccwork` для `work`. `ccam add` пропонує її створити, а пізніше її можна додати командою `ccam shortcut`:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Після цього `ccwork --resume` робить те саме, що й `ccam work --resume`. Як перейменовувати й видаляти короткі команди і як вони працюють у Windows, описано на сторінці [Короткі команди](/features/shortcuts).

### Панель керування

Якщо стандартне введення й вивід під'єднано до термінала, `ccam` без аргументів відкриває [панель керування](/features/dashboard), а інакше виводить `ccam list`. Перейдіть до облікового запису (стрілками або ввівши його номер) і натисніть `Enter`, щоб його запустити; `n` запускає обліковий запис, де найбільше запасу, а `o` пропонує `--continue`, `--resume` чи інші аргументи. Панель керування закривається ще до запуску Claude Code, тож термінал спершу повертається до звичайного стану.

### Без назви облікового запису

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

Коли перший аргумент починається з `-` і не є власним параметром ccam, ccam сам вибирає обліковий запис і передає всі аргументи в Claude Code. Він бере обліковий запис, заданий для поточної теки через [`ccam folder`](/features/folder), а якщо такого немає — обліковий запис за замовчуванням: заданий через `ccam use` або, якщо ви його не задавали, той, що має найменший номер ([докладніше](/docs/account-selection#starting-without-an-account-name)).

`ccam use work` робить `work` обліковим записом за замовчуванням. `ccam folder work ~/code/company` закріплює `work` за цією текою та всіма її підтеками, хоч би який обліковий запис був за замовчуванням.

### Попередній перегляд запуску

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` виводить команду, яку виконав би ccam, і завершується, не запускаючи Claude Code. Він працює у формах `ccam --dry-run work`, `ccam run --dry-run work` і `ccam --dry-run` (для облікового запису теки або облікового запису за замовчуванням), а `--dry-run` і `--fallback` можна писати в будь-якому порядку.

Пробний запуск виводить один рядок, який можна вставити в оболонку, а у Windows — у PowerShell. Рядок починається з того, що запуск змінює в середовищі: завжди `CLAUDE_CONFIG_DIR` і `CCAM_PROFILE`, `env -u <name>` для змінної, яку запуск прибирає (наприклад, успадкованого `CCAM_RELAY`), а для [облікового запису з ключем API](/features/api) — його кінцеву точку, модель і джерело ключа (`ANTHROPIC_API_KEY="$WORK_KEY"`), але ніколи не сам ключ:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

Рядок для PowerShell після виконання повертає змінним попередні значення, як це робить `VAR=x cmd` в оболонці, і передає Claude Code командний рядок через `Start-Process`, тож Windows PowerShell 5.1 і PowerShell 7 виконують його однаково. Коли запуск задає змінній порожнє значення, рядок `#` під командою попереджає, що PowerShell до версії 7.5 таку змінну натомість видаляє. Для `claude.cmd`, встановленого через npm, рядок виконує ту саму команду `cmd.exe`, що й справжній запуск ([нижче](#safety-and-edge-cases)), а аргумент, який запуск там відхилив би, зриває й пробний запуск.

### Повторний запуск після ліміту

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` призначено для запусків із `-p` і `--print`. Коли обліковий запис досягає ліміту використання, ccam ще раз виконує ту саму команду від імені облікового запису з найбільшим запасом серед тих, у які виконано вхід, і передає далі лише вивід того запуску, який завершився ([як ccam вирішує](/features/next#run-again-at-the-limit)). Без `-p` ccam зупиняється й радить `ccam next --auto --continue`.

## Як це працює

Запуск через ccam додає приблизно 4 мс до старту Claude Code. ccam читає `~/.config/ccam/config.toml`, знаходить обліковий запис, перевіряє посилання між текою облікового запису та його групами, додає сервери MCP групи, реєструє сеанс і замінює себе на `claude`, задавши `CLAUDE_CONFIG_DIR` (тека облікового запису) і `CCAM_PROFILE` (його назва). Після цього жоден процес ccam не працює, якщо ви не ввімкнули `relay` або [`auto_switch`](/features/auto-switch). Кожен крок докладно розібрано на сторінці [Як працює ccam](/docs/how-it-works#starting-claude-code).

### Remote Control

`ccam work rc` (або `ccam work remote-control`) запускає Remote Control у Claude Code від імені `work`. Сеанси Remote Control читають сервери MCP лише з `.claude.json` облікового запису, тож якщо обліковий запис спільно використовує сервери MCP, ccam спершу пропонує скопіювати їх туди ([Remote Control з ccam](/guides/remote-control)).

## Безпека та граничні випадки

- Якщо в оболонці задано `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` чи `ANTHROPIC_AUTH_TOKEN`, Claude Code може взяти цей ключ або токен замість власного входу облікового запису, тому перед запуском ccam попереджає про це в стандартному потоці помилок (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). Змінні ccam лише читає, а от [обліковий запис із ключем API](/features/api) їх очищає.
- Невідома назва чи номер зупиняє запуск із повідомленням `no account "<name>"` і порадою подивитися `ccam list`. Якщо облікових записів немає взагалі, ccam пропонує додати перший командою `ccam add <name>`.
- Якщо спільний шлях став звичайним файлом або вказує не туди, ccam зупиняється з повідомленням `stopped because of share link problems:`, перелічує проблеми й просить виконати `ccam doctor --fix`. Під час запуску ccam даних не переміщує.
- Якщо в тій самій теці вже працює інший сеанс Claude Code, який має з цим обліковим записом спільну історію розмов (та сама група), ccam попереджає, що історія може перемішатися, і питає `Run anyway? [y/N]`. Теки порівнюються після розв'язання символьних посилань. Без термінала (стандартне введення з `/dev/null` теж вважається відсутністю термінала) або у фоновому завданні ccam лише показує попередження й продовжує. Новий запуск із `-p` починає власну розмову й попередження не отримує, а `--version`, `--help` і підкоманди, які не відкривають розмови, як-от `mcp`, `auth` чи `plugin`, взагалі не перевіряються.
- `--dry-run` пропускає синхронізацію MCP, повідомлення про нові сервери, примітку до `mcp list`, перевірку історії, позначку сеансу, заголовок термінала й час останнього запуску, а також не виконує exec. Посилання спільного використання він усе одно перевіряє й створює відсутнє посилання, як і звичайний запуск.
- Якщо `work` уже працює, `ccam work rc` не чіпає `.claude.json`, повідомляє про це й запускає Remote Control без серверів групи; щоб скопіювати їх, виконайте команду ще раз після завершення сеансу. З `--dry-run` команда виводить повідомлення, але нічого не питає й не копіює.
- З `mcp_strategy = "sync"` невдала синхронізація виводить `ccam: MCP sync failed (launching anyway): …`, і Claude Code запускається з тими серверами, які вже мав.
- У Windows `claude.cmd`, встановлений через npm, запускається в `cmd.exe`: повний шлях і кожен аргумент беруться в лапки, щоб `cmd.exe` не прочитав жоден із них як власний синтаксис (`&`, `%PATH%`). Аргумент із розривом рядка так передати не можна, тож ccam його відхиляє й радить встановити нативний Claude Code.

## Пов'язані сторінки

- [Короткі команди](/features/shortcuts)
- [Облікові записи за теками](/features/folder)
- [Панель керування](/features/dashboard)
- [Як працює ccam](/docs/how-it-works)
- [Remote Control з ccam](/guides/remote-control)
- [Довідник команд](/docs/commands)

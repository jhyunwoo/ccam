---
title: "Встановлення ccam"
metaTitle: "Встановлення ccam на Linux, macOS і Windows"
description: "Встановіть ccam на Linux, macOS або Windows однією командою, з пакета .deb чи через go install, а оновлюйте командою ccam update. Спершу потрібен Claude Code."
updated: 2026-12-04
order: 1
translation: machine
sourceHash: "c014ef268f76"
---

ccam сам запускає Claude Code, тому спершу встановіть [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) і переконайтеся, що команда `claude --version` працює.

На Linux або macOS виконайте в терміналі:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

Скрипт завантажує випуск для вашої системи, перевіряє його контрольну суму SHA-256 і розміщує `ccam` у `~/.local/bin`. У цій самій теці ccam згодом створює короткі команди, які ви виберете, наприклад `ccwork`. Якщо теки немає в `PATH`, скрипт виведе рядок, який треба додати до `~/.bashrc` або `~/.zshrc`.

У Windows виконайте в PowerShell:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

Скрипт завантажує `ccam_windows_<arch>.zip`, перевіряє контрольну суму SHA-256 і розміщує `ccam.exe` у `%USERPROFILE%\.local\bin` — у тій самій теці, куди інсталятор Claude Code встановлює `claude.exe`. Якщо цієї теки ще немає в користувацькому `PATH`, скрипт її додає, а записи на кшталт `%USERPROFILE%\bin` залишає як є. Після цього відкрийте новий термінал.

## Підтримувані системи

- Linux на x86-64 і ARM64: Ubuntu, Debian, Fedora, Arch, Alpine та інші дистрибутиви. Виконуваний файл статичний і не має залежностей.
- macOS на Apple silicon та Intel.
- Windows 10 і 11 на x86-64 та ARM64, у PowerShell, Windows Terminal або Git Bash:
  - Спільні теки працюють і без режиму розробника.
  - Для спільних файлів (`settings.json`, `CLAUDE.md`, `history.jsonl`) потрібен режим розробника («Параметри» > «Система» > «Для розробників»): створювати посилання на файли Windows дозволяє лише в цьому режимі або адміністраторові. Докладніше — у розділі [спільне використання у Windows](/features/share#on-windows).
  - Без режиму розробника перший `ccam add` створює групу `default` лише із серверами MCP і розширеннями та підказує, як додати решту, коли режим розробника буде ввімкнено.
- У WSL ccam працює так само, як у будь-якій іншій системі Linux.

## Інші способи встановлення

**Пакет для Debian і Ubuntu.** Завантажте `ccam_<version>_linux_amd64.deb` зі [сторінки випусків](https://github.com/jhyunwoo/ccam/releases) і встановіть його:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

Пакет встановлює `/usr/bin/ccam`.

**З вихідного коду.** Потрібен Go 1.26 або новіший:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

Якщо встановити тег випуску (`@latest` або `@vX.Y.Z`), ccam показуватиме саме цю версію, а `ccam update` і пропозиція оновлення на панелі керування працюватимуть. Збірка з `@main` або з локальної копії, де після тегу є нові коміти, показує версію `dev`, і `ccam update` відмовляється її оновлювати, якщо не передати `--version`.

**Певна версія.** Задайте `CCAM_VERSION`:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## Автодоповнення в оболонці

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
```

```powershell
ccam completion powershell >> $PROFILE
```

Автодоповнення охоплює всі команди й параметри `ccam`, зокрема назви облікових записів.

## Плагін Claude Code

Щоб користуватися ccam повною мірою, встановіть плагін ccam. Від нього залежать сповіщення й запис про ліміт, коли обліковий запис досягає ліміту використання, команда `/ccam:switch`, [автоматичне перемикання](/features/auto-switch), а також те, що Claude може сам користуватися [`ccam agent`](/features/agent). Крім того, плагін навчає Claude Code працювати з ccam: перевіряти, в якому обліковому записі ще є запас, запускати через `ccam pick` паралельні робочі процеси `claude -p` у різних облікових записах, а через `ccam ext` пояснювати, чому бракує навички чи сервера MCP. Встановіть його всередині Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Плагін додає:

- навичку, яка пропонує команди для входу чи переміщення файлів, але ніколи не виконує їх сама;
- команди `/ccam:usage`, `/ccam:ext` і `/ccam:switch`;
- навичку `/ccam:agent-driven-development`, яка виконує завдання плану та їхні перевірки через [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts), тож використання за планом лягає на ваші інші облікові записи (якщо плагін у вас уже є, оновіть його командою `/plugin update`);
- два хуки ([докладніше](/features/next#inside-claude-code)). Перший показує сповіщення в терміналі, коли сеанс зупиняється на ліміті використання; на Linux і macOS з увімкненим [`auto_switch`](/features/auto-switch) ccam після цього переносить сеанс в інший обліковий запис, де є запас. Другий дає змогу передати розмову іншому обліковому запису командою `/ccam:switch [account]`.

Хуки викликають `ccam`, тому він має бути в `PATH`, який бачить Claude Code. Плагін достатньо встановити один раз: його завантажують усі облікові записи, що спільно використовують розширення й `settings.json` через групу, як це робить група `default`. Які саме облікові записи його завантажують, показує `ccam ext`.

## Панель агентів

Плагін `ccam-agents` додає поруч із розмовою панель, що перелічує запуски [`ccam agent`](/features/agent#watching-agents), які почав цей сеанс: стан кожного, обліковий запис, від імені якого він працює, тривалість роботи та завдання. Запуск, який на ліміті використання продовжився від імені іншого облікового запису, показує свою першу частину зі станом `moved` і `→ <account>`, а завершені запуски затемнено. Поки працює хоч один агент, рядок стану показує `ccam: <n> agent(s) running`. Встановіть плагін всередині Claude Code:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

Потрібна версія Claude Code, що підтримує mods (перевірено на 2.1.336), і `ccam` у `PATH`; зі старішим ccam панель показує `This needs a newer ccam: run ccam update.`, а без `ccam` у `PATH` — `ccam was not found on the PATH.` Панель відкривається сама один раз, на першому агентові цього сеансу, і лише коли термінал завширшки щонайменше 144 стовпці. `/ccam-agents` відкриває її за будь-якої ширини. Вона показує лише агентів цього сеансу: агенти сеансу, що перейшов в інший процес, як це роблять [`auto_switch`](/features/auto-switch) і ретранслятор, не відображаються.

## Перевірка встановлення

```sh
ccam version
ccam doctor
```

`ccam doctor` перевіряє, що Claude Code знайдено і що всі теки облікових записів, посилання та входи в порядку. Далі переходьте до [першого налаштування](/docs/quick-start).

## Оновлення

```sh
ccam update --check
ccam update
```

`ccam update --check` лише повідомляє, чи вийшов новіший випуск. `ccam update` завантажує випуск для вашої системи, звіряє його контрольну суму SHA-256 з файлом `checksums.txt` цього випуску й замінює файл `ccam` за один крок. Якщо контрольна сума не збігається, нічого не змінюється. Короткі команди на кшталт `ccwork` — це посилання на ccam, тож вони одразу запускають нову версію.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

Панель керування (`ccam` без аргументів у терміналі) теж щоразу під час відкриття перевіряє, чи не вийшов новий випуск, і, якщо вийшов, пропонує його встановити: натисніть `U` і підтвердьте. Жодна інша команда оновлень не перевіряє, і без вашої згоди ccam ніколи не оновлюється. Щоб встановити певний випуск, зокрема старіший, передайте `--version`. `ccam --dry-run update` показує, що буде завантажено й замінено, нічого не змінюючи.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

Повторний запуск скрипта встановлення теж оновлює копію в `~/.local/bin`. Якщо ви зібрали ccam через `go install` з тегу випуску, можна виконати `ccam update` або ще раз ту саму команду `go install`.

**Windows.** `ccam update` завантажує `.zip` для Windows. Запущену програму Windows замінити не дає, тому ccam перейменовує старий виконуваний файл на `ccam.exe.old`, а наступне оновлення його видаляє; якщо з попереднього `ccam.exe.old` ще працює якийсь сеанс, старий файл отримує назву `ccam.exe.old-<time>`. Короткі команди, створені як жорсткі посилання, ccam оновлює одразу після цього. Повторний запуск `install.ps1` діє так само, навіть поки сеанс Claude Code ще працює зі старого виконуваного файлу, а коли оновлює короткі команди, створені як жорсткі посилання, виводить `OK 2 shortcuts now run the new ccam`.

**Пакет для Debian і Ubuntu.** `/usr/bin/ccam`, встановлений через apt, `ccam update` не замінює, а натомість виводить такі кроки. Завантажте новий `ccam_<version>_linux_amd64.deb` зі [сторінки випусків](https://github.com/jhyunwoo/ccam/releases) і встановіть його поверх старого:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## Видалення

`ccam uninstall` видаляє ccam і все, що він створив. Спершу команда показує, що саме зникне, і просить підтвердження:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` лише показує цей список і нічого не видаляє. Без пробного запуску `ccam uninstall` робить ось що:

- ccam видаляє кожен обліковий запис так само, як `ccam remove`: якщо обліковий запис лежить у теках ccam, спершу виходить із нього, а потім видаляє разом із текою, тобто й з історією розмов та налаштуваннями.
- Тека `~/.claude`, яку ви [імпортували](/docs/commands), залишається на місці для звичайного `claude`. Якщо вона входить до групи, то отримує назад копію всього, що спільно використовувала. Рядок стану ccam у її `settings.json` поступається місцем рядку стану, який обгортав ccam, якщо такий був. Якщо в ній встановлено плагін ccam, ccam виводить команду `/plugin uninstall`, яку треба виконати в Claude Code.
- Видаляються короткі команди, `~/.config/ccam`, `~/.local/share/ccam` (разом із кошиком ccam) і `~/.local/state/ccam`, а наостанок і сама команда `ccam`.

Поки працює хоч один обліковий запис, ccam відмовляється видаляти; спершу завершіть його сеанси Claude Code. `/usr/bin/ccam`, встановлений через apt, залишається; видаліть його потім командою `sudo apt remove ccam`. У Windows запущена програма не може видалити сама себе, тому наприкінці `ccam uninstall` виводить команду `Remove-Item` для `ccam.exe`.

---
title: "Установка ccam"
metaTitle: "Установка ccam на Linux, macOS и Windows"
description: "Установите ccam на Linux, macOS или Windows одной командой, из пакета .deb или через go install, а обновляйте командой ccam update. Сначала нужен Claude Code."
updated: 2026-11-29
order: 1
translation: machine
sourceHash: "6bf05e468171"
---

ccam запускает Claude Code за вас, поэтому сначала установите сам [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) и проверьте, что команда `claude --version` работает.

В Linux и macOS выполните в терминале:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

Скрипт скачивает выпуск для вашей системы, проверяет его контрольную сумму SHA-256 и кладёт `ccam` в `~/.local/bin`. В эту же папку ccam потом добавляет короткие команды, которые вы выберете, например `ccwork`. Если этой папки нет в `PATH`, скрипт выведет строку, которую нужно добавить в `~/.bashrc` или `~/.zshrc`.

В Windows выполните в PowerShell:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

Скрипт скачивает `ccam_windows_<arch>.zip`, проверяет контрольную сумму SHA-256 и сохраняет `ccam.exe` в `%USERPROFILE%\.local\bin` — в ту же папку, куда установщик Claude Code кладёт `claude.exe`. Если этой папки ещё нет в пользовательском `PATH`, скрипт её добавит, а остальные записи, например `%USERPROFILE%\bin`, оставит как есть. После установки откройте новый терминал.

## Поддерживаемые системы

- Linux на x86-64 и ARM64: Ubuntu, Debian, Fedora, Arch, Alpine и другие дистрибутивы. Исполняемый файл собран статически и ни от чего не зависит.
- macOS на Apple silicon и Intel.
- Windows 10 и 11 на x86-64 и ARM64, в PowerShell, Windows Terminal или Git Bash:
  - Общие папки работают без режима разработчика.
  - Для общих файлов (`settings.json`, `CLAUDE.md`, `history.jsonl`) нужен режим разработчика («Параметры > Система > Для разработчиков»): в Windows создавать ссылки на файлы можно только в этом режиме или с правами администратора (см. [общий доступ в Windows](/features/share#on-windows)).
  - Без режима разработчика первый `ccam add` создаёт группу `default` только с MCP-серверами и расширениями и подсказывает, как добавить остальное, когда вы включите этот режим.
- В WSL ccam работает так же, как в любом другом Linux.

## Другие способы установки

**Пакет для Debian и Ubuntu.** Скачайте `ccam_<version>_linux_amd64.deb` со [страницы выпусков](https://github.com/jhyunwoo/ccam/releases) и установите его:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

Пакет устанавливает `/usr/bin/ccam`.

**Из исходного кода.** Понадобится Go 1.26 или новее:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

Если установить ccam по тегу выпуска (`@latest` или `@vX.Y.Z`), ccam сообщает эту версию, и обновления работают: и `ccam update`, и предложение обновиться на панели. Сборка из `@main` или из локальной копии с коммитами после тега называет себя `dev`, и `ccam update` откажется её обновлять, если не указать `--version`.

**Конкретная версия.** Задайте `CCAM_VERSION`:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## Автодополнение в оболочке

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
```

```powershell
ccam completion powershell >> $PROFILE
```

Автодополнение охватывает все команды и параметры `ccam`, а также имена аккаунтов.

## Плагин для Claude Code

Чтобы пользоваться ccam в полную силу, установите плагин ccam. Без него не будет ни уведомления и записи о лимите, когда аккаунт упирается в лимит использования, ни `/ccam:switch`, ни [автоматического переключения](/features/auto-switch), а Claude не сможет пользоваться [`ccam agent`](/features/agent). Кроме того, плагин учит сам Claude Code работать с ccam: проверять, у какого аккаунта есть запас, запускать через `ccam pick` параллельные рабочие процессы `claude -p` на разных аккаунтах и с помощью `ccam ext` объяснять, почему недоступен навык или MCP-сервер. Установите его в самом Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Он добавляет:

- навык, который предлагает команды для входа или перемещения файлов, но сам их никогда не выполняет;
- команды `/ccam:usage`, `/ccam:ext` и `/ccam:switch`;
- два хука ([подробнее](/features/next#inside-claude-code)). Первый показывает уведомление в терминале, когда сессия останавливается на лимите использования; в Linux и macOS при включённом [`auto_switch`](/features/auto-switch) ccam после этого переносит сессию в другой аккаунт, у которого есть запас. Второй нужен команде `/ccam:switch [account]`, чтобы передать разговор другому аккаунту.

Хуки вызывают `ccam`, поэтому он должен быть в том `PATH`, который видит Claude Code. Плагин достаточно установить один раз: его загружают все аккаунты, у которых расширения и `settings.json` общие через группу, как в группе `default`. Какие аккаунты загружают плагин, показывает `ccam ext`.

## Проверка установки

```sh
ccam version
ccam doctor
```

`ccam doctor` проверяет, что Claude Code найден, а все папки аккаунтов, ссылки и входы в порядке. Дальше переходите к [начальной настройке](/docs/quick-start).

## Обновление

```sh
ccam update --check
ccam update
```

`ccam update --check` только сообщает, вышел ли новый выпуск. `ccam update` скачивает выпуск для вашей системы, сверяет его контрольную сумму SHA-256 с файлом `checksums.txt` из того же выпуска и одним шагом заменяет файл `ccam`. Если контрольная сумма не совпала, ничего не меняется. Короткие команды вроде `ccwork` — это ссылки на ccam, поэтому они сразу запускают новую версию.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

Панель (`ccam` без аргументов в терминале) при каждом открытии тоже проверяет, нет ли нового выпуска, и если он есть, предлагает обновиться: нажмите `U` и подтвердите. Больше ни одна команда обновления не проверяет, и без вашего согласия ccam не обновляется никогда. Чтобы установить определённый выпуск, в том числе более старый, укажите `--version`. `ccam --dry-run update` показывает, что будет скачано и заменено, и ничего не меняет.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

Копию в `~/.local/bin` обновляет и повторный запуск скрипта установки. Если вы собрали ccam через `go install` из тега выпуска, можно выполнить `ccam update` или ещё раз ту же команду `go install`.

**Windows.** `ccam update` скачивает `.zip` для Windows. Работающую программу Windows заменить не даёт, поэтому старый исполняемый файл переименовывается в `ccam.exe.old`, а следующее обновление его удаляет. Если из прежнего `ccam.exe.old` ещё работает сессия, файл получает имя `ccam.exe.old-<time>`. Короткие команды на жёстких ссылках обновляются сразу после этого. Повторный запуск `install.ps1` действует так же, даже если из старого исполняемого файла ещё работает сессия Claude Code, а обновив короткие команды на жёстких ссылках, выводит `OK 2 shortcuts now run the new ccam`.

**Пакет для Debian и Ubuntu.** `/usr/bin/ccam`, установленный через apt, `ccam update` не заменяет, а вместо этого выводит такие шаги. Скачайте новый `ccam_<version>_linux_amd64.deb` со [страницы выпусков](https://github.com/jhyunwoo/ccam/releases) и установите его поверх старого:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## Удаление

`ccam uninstall` удаляет ccam и всё, что он создал. Сначала команда показывает, что будет удалено, и просит подтверждения:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` только показывает этот список и ничего не удаляет. Без пробного запуска `ccam uninstall` делает следующее:

- Все аккаунты удаляются так же, как это делает `ccam remove`. Из аккаунта, чья папка лежит в папках ccam, ccam сначала выходит, а потом удаляет его вместе с папкой — а значит, и с историей разговоров и настройками.
- [Импортированная](/docs/commands) папка `~/.claude` остаётся на месте, чтобы ею по-прежнему мог пользоваться обычный `claude`. Если она входит в группу, в неё возвращается копия всего, что было общим. Строку состояния ccam в её `settings.json` сменяет та строка состояния, которую ccam оборачивал, если такая была. Если в этой папке установлен плагин ccam, ccam выводит команду `/plugin uninstall`, которую нужно выполнить в Claude Code.
- Удаляются короткие команды, `~/.config/ccam`, `~/.local/share/ccam` (вместе с корзиной ccam) и `~/.local/state/ccam`, а последней — сама команда `ccam`.

Пока какой-нибудь аккаунт запущен, ccam отказывается удаляться: сначала завершите его сессии Claude Code. `/usr/bin/ccam`, установленный через apt, остаётся на месте; удалите его потом командой `sudo apt remove ccam`. В Windows запущенная программа не может удалить сама себя, поэтому в конце `ccam uninstall` выводит команду `Remove-Item` для `ccam.exe`.

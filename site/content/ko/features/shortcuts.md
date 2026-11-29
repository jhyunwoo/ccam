---
title: 단축 명령
description: "ccam shortcut으로 계정에 ccwork 같은 전용 명령을 붙이고, ccam shims install로 ~/.local/bin의 링크를 다시 만듭니다."
updated: 2026-11-29
order: 8
translation: reviewed
sourceHash: "c0028a6ba8c7"
---

단축 명령은 한 계정으로 Claude Code를 시작하는, 이름을 직접 정한 명령입니다. `ccwork --resume`은 `ccam work --resume`과 똑같이 동작합니다. 단축 명령은 `~/.local/bin`에 있는 ccam 링크라서 bash, zsh, 스크립트를 비롯해 `PATH`에서 프로그램을 실행하는 곳이면 어디서든 동작합니다. 꼭 만들 필요는 없으니 자주 쓰는 계정에만 만드세요.

## 사용법

### 단축 명령 만들기

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

`ccam shortcut work ccwork`는 `work` 계정으로 Claude Code를 시작하는 `ccwork` 명령을 만들고, `ccam shortcut 2 ccside`는 2번 계정에 같은 일을 합니다. 계정을 추가할 때 `--shortcut`을 주면 같은 단계에서 단축 명령도 만듭니다.

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

계정마다 단축 명령은 하나뿐이며, `~/.config/ccam/config.toml`에 `shortcut`으로 저장됩니다. `ccam add` 마법사는 `Create a shortcut command for <name>? [y/N]`를 물은 뒤 `Shortcut name [cc<name>]:`을 묻습니다. 마법사 없이 쓰는 `ccam add`는 `--shortcut`을 줄 때만 단축 명령을 만듭니다. `ccam list`는 계정마다 단축 명령을 보여 주고, 없으면 `-`로 표시합니다.

이름 규칙은 다음 순서로 확인합니다.

- `a-z`, `0-9`, `.`, `-`, `_`로 된 1~64자이고, 영문자나 숫자로 시작해야 합니다.
- `ccam`, `claude`, 또는 `run`, `usage` 같은 ccam 명령 이름은 쓸 수 없습니다.
- 다른 계정의 단축 명령과 겹치면 안 됩니다.
- `~/.local/bin`에 이미 있는 파일과 겹치면 안 됩니다. 단, ccam이 만든 링크(이 계정의 기존 단축 명령 등)는 괜찮습니다.
- `PATH`에 있는 다른 실행 파일의 이름과 겹치면 안 됩니다.

`config.toml`을 불러올 때도 같은 규칙으로 확인합니다. 단축 명령을 손으로 고쳐 형식에 맞지 않거나, `claude`나 `ccam`이거나, 두 계정이 같이 쓰게 되면 고칠 때까지 모든 명령이 그 계정을 짚는 메시지와 함께 실패합니다.

`--dry-run`을 주면 `ccam shortcut`은 이름을 확인하고, 저장하거나 링크를 만들지 않은 채 `Would set the shortcut of work to ccwork.`를 출력합니다.

### 단축 명령 확인, 이름 바꾸기, 삭제

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

명령 이름 없이 쓴 `ccam shortcut work`는 계정의 단축 명령을 보여 줍니다. 새 명령 이름을 주면 단축 명령의 이름이 바뀌며, ccam이 이전 링크를 지우고 새 링크를 만듭니다. `--remove`는 단축 명령과 그 링크를 지웁니다. `--dry-run`과 함께 지우면 `Would remove ccwork, the shortcut of work.`만 출력하고 아무것도 바꾸지 않습니다.

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

명령 이름과 `--remove`를 함께 주면 `give a command or --remove, not both`로 멈춥니다. 계정의 현재 이름을 다시 정하면 `work: ccwork (unchanged)`를 출력하고, 링크가 없으면 다시 만듭니다.

### 단축 명령 쓰기

```sh
ccwork -p "summarise" --output-format json
```

단축 명령은 `ccam <name>`이 이름 뒤의 인자를 넘기듯 모든 인자를 Claude Code에 넘깁니다. `--dry-run`과 `--help`도 마찬가지이므로, 실행을 미리 보려면 `ccam --dry-run work`를 쓰세요.

### 링크 다시 만들기

```sh
ccam shims install
```

`ccam shims install`은 없는 단축 명령 링크를 모두 만들고, 오래된 링크는 지금 실행한 ccam 바이너리를 가리키게 고칩니다. ccam을 다른 곳으로 옮긴 뒤에 쓰면 됩니다. 한 단축 명령 자리에 다른 파일이 있어도 나머지 링크는 계속 만듭니다. 인자는 받지 않으며, `--dry-run`은 `` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed ``와 함께 거부합니다.

## 동작 방식

ccam은 단축 명령 이름을 저장하기 전에 bin 폴더와 `PATH`의 다른 모든 폴더에 비추어 확인합니다.

<!-- motion:shortcuts-check -->

이름은 위에서부터 차례로 확인을 거칩니다. 각 확인 옆에는 그 단계에서 거부되는 이름이 있습니다. `Work`는 형식에 맞지 않고, `run`은 ccam 명령이고, `ccside`는 다른 계정의 것이고, `ccfile`은 `~/.local/bin`에 이미 있는 파일이고, `git`은 `/usr/bin/git`을 가리게 됩니다. 모든 확인을 통과한 이름만 저장하고 링크합니다.

1. 이름을 `^[a-z0-9][a-z0-9._-]{0,63}$`와 맞춰 보고, ccam 명령 이름, 다른 계정의 단축 명령과 비교합니다. `~/.local/bin/<name>`을 살펴보고, `PATH`의 다른 폴더마다 ccam 링크가 아닌 같은 이름의 실행 파일이 있으면 거부합니다.
2. `config.toml`을 임시 파일에 쓰고 `fsync`한 뒤 `rename`해 저장합니다.
3. 이전 단축 명령의 링크가 ccam 링크일 때만 지웁니다.
4. 설정된 단축 명령을 이름순으로 훑으며 빠진 링크를 만듭니다. 링크는 ccam 바이너리의 실제 경로를 가리키는 심볼릭 링크입니다. 한 단축 명령 자리에 다른 파일이 있어도 나머지는 계속 만들고, 오류에서 하나하나 알려 줍니다.

ccam은 만든 링크와 그 링크가 실행하는 바이너리를 모두 `~/.local/state/ccam/shortcuts.json`에 기록합니다. 링크가 ccam 경로를 가리키거나, 링크와 ccam 경로가 같은 파일로 풀리면 ccam의 링크로 봅니다. 기록된 링크의 바이너리가 그 뒤에 옮겨졌거나 바뀌었다면(ccam 바이너리를 다른 폴더로 옮겼거나 다시 설치한 경우) 오래된 링크로 보고 지금의 ccam 바이너리를 가리키게 고칩니다. 설치되어 있는 다른 ccam 사본을 가리키는 기록된 링크는 그대로 둡니다. 지우거나 덮어쓰기 전에 항상 이렇게 확인하므로, 직접 만든 ccam 사본이나 링크처럼 ccam이 만들지 않은 파일은 건드리지 않습니다.

단축 명령을 실행하면 ccam에게 필요한 것은 입력한 이름 하나뿐입니다.

<!-- motion:shortcuts-link -->

셸이 `PATH`에서 `ccwork`를 찾고, 커널이 링크를 따라가 ccam 바이너리를 시작합니다. 이때 시작한 이름(`argv[0]`)은 여전히 `ccwork`입니다. `ccam`이 아닌 이름으로 시작되면 ccam은 `config.toml`을 한 번 읽어 `shortcut`이 그 이름인 계정을 찾습니다. 그다음 설정을 이미 읽은 상태로 [`ccam <name>`](/features/launch)과 같은 단계를 밟고, 인자는 손대지 않고 그대로 `claude`에 넘깁니다.

셸 별칭이나 래퍼 스크립트가 아니라 심볼릭 링크를 쓰는 이유는 이렇습니다. 심볼릭 링크는 모든 셸과 스크립트에서 동작하고, 셸을 하나 더 띄우는 비용(약 1~2 ms)이 없으며, 실행할 때 여전히 파일 하나만 읽습니다. `scripts/perf-check.sh`는 단축 명령을 `hyperfine`으로 재서 `ccam <name>`과 같은 10 ms(p95) 기준에 맞는지 확인합니다.

### Windows에서

단축 명령은 `%USERPROFILE%\.local\bin`에 있는 `ccwork.exe`입니다. ccam은 이름에서 `.exe`를 대소문자 구분 없이 떼고 찾으므로 `ccwork`, `ccwork.exe`, `CCWORK.EXE`가 모두 `work`를 시작합니다. ccam은 먼저 심볼릭 링크를 만드는데, Windows에서는 개발자 모드이거나 관리자일 때만 만들 수 있습니다. 그 권한이 없으면 하드 링크를 만듭니다. 하드 링크는 같은 `ccam.exe` 파일에 붙인 또 하나의 이름이라 특별한 권한이 필요 없습니다. 하드 링크가 `ccam.exe`와 같은 파일이면 ccam의 링크로 봅니다.

하드 링크는 처음 만들 때의 파일을 계속 실행합니다. 그래서 `ccam update`가 `ccam.exe`를 새 파일로 바꾸면 하드 링크 단축 명령도 모두 새로 만들고 `✓ shortcut ccwork renewed`를 출력합니다. `install.ps1`을 다시 실행해도 `ccam shims install`을 거쳐 같은 일을 하며(`OK 2 shortcuts now run the new ccam`), `ccam shims install`과 `ccam doctor --fix`도 이전 버전 ccam의 사본인 단축 명령을 모두 새로 만듭니다. 이름을 확인할 때는 다른 `PATH` 폴더에서 `PATHEXT`의 확장자(`.exe`, `.cmd` 등)를 붙인 `<name>`도 찾습니다.

단축 명령은 셸(PowerShell, cmd.exe, Git Bash)에서 입력해 실행하세요. 탐색기나 실행 대화 상자, `Start-Process`로 연 심볼릭 링크는 그냥 `ccam`으로 시작되므로 계정 대신 대시보드가 열립니다.

## 안전장치와 예외 상황

- **어느 계정도 쓰지 않는 링크.** `config.toml`의 `shortcut`을 손으로 고친 뒤처럼, `~/.local/bin`의 ccam 링크 이름을 쓰는 계정이 없으면 ccam은 기본 계정으로 대신 실행하지 않고 `` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) ``로 멈춥니다. `ccam shortcut`으로 이름을 다시 정하거나 링크를 지우세요.
- **이미 있는 파일.** ccam은 자기가 만들지 않은 파일을 절대 덮어쓰지 않습니다. `ccam shims install`은 `<path> already exists and is not a ccam link, so it was left alone`을 알리고 나머지 링크는 계속 만듭니다. 이때 `ccam add`와 `ccam import`는 `shortcut: ccwork (not created; see above)`를 출력합니다.
- **옮긴 ccam 바이너리.** ccam 바이너리를 옮기면 ccam이 만든 링크는 사라진 경로를 가리키게 됩니다. `ccam shims install`(또는 `ccam doctor --fix`)을 실행하면 그 명령을 실행한 ccam 바이너리를 가리키도록 고칩니다.
- **이름 변경과 삭제.** `ccam rename`은 단축 명령 이름을 그대로 둡니다. 링크는 ccam을 가리키고 ccam이 `config.toml`에서 이름을 찾으므로 계속 동작합니다. `ccam remove`는 계정의 링크를 지웁니다. `ccam shortcut <account> <new>`는 새 링크를 만들기 전에 이전 링크를 지웁니다.
- **PATH.** 링크를 만들 때 `~/.local/bin`이 `PATH`에 없으면 `Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:`와 함께 추가할 `export PATH=...` 줄을 출력합니다. Windows에서는 그 폴더를 사용자 `PATH`에 추가하는 PowerShell 줄을 대신 출력합니다.
- **나중에 확인하기.** `ccam doctor`는 `missing shortcuts in /home/me/.local/bin: ccwork`와 이전 버전 ccam을 실행하는 단축 명령을 알려 주고, 그 폴더가 `PATH`에 없으면 경고합니다. `ccam doctor --fix`는 빠진 링크를 만들고 오래된 링크를 새로 만들며, 실제로 만든 것에만 `→ fixed`라고 표시합니다. 아직 설치되어 있는 다른 ccam을 실행하는 단축 명령은 동작은 하므로 `ccam doctor`는 정보로만 알립니다. `ccam doctor --fix`는 그 명령을 실행한 ccam 바이너리를 가리키도록 고치고, `ccam add`와 `ccam import`는 ``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)``로 보여 줍니다.

## 관련 문서

- [계정 전환](/features/launch)
- [계정 추가](/features/accounts)
- [명령어 레퍼런스](/docs/commands#shortcuts)
- [ccam 설치](/docs/install)

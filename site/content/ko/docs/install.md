---
title: ccam 설치
metaTitle: Linux, macOS, Windows에 ccam 설치
description: "Linux, macOS, Windows에서 명령 한 줄이나 Homebrew, .deb 패키지, go install로 ccam을 설치하고 ccam update로 업데이트합니다. Claude Code를 먼저 설치하세요."
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam은 Claude Code를 대신 실행해 주는 도구이므로 [Claude Code](https://docs.claude.com/en/docs/claude-code/overview)를 먼저 설치하고 `claude --version`이 동작하는지 확인하세요.

Linux나 macOS에서는 터미널에서 다음을 실행합니다.

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

스크립트는 시스템에 맞는 릴리스를 내려받아 SHA-256 체크섬을 확인하고 `ccam`을 `~/.local/bin`에 넣습니다. 나중에 만드는 `ccwork` 같은 단축 명령도 이 폴더에 생깁니다. 이 폴더가 `PATH`에 없으면 `~/.bashrc`나 `~/.zshrc`에 추가할 줄을 알려 줍니다.

Windows에서는 PowerShell에서 다음을 실행합니다.

```powershell
irm https://ccam.dev/install.ps1 | iex
```

`ccam_windows_<arch>.zip`을 내려받아 SHA-256 체크섬을 확인하고, Claude Code 설치 프로그램이 `claude.exe`를 두는 폴더인 `%USERPROFILE%\.local\bin`에 `ccam.exe`를 넣습니다. 이 폴더가 아직 사용자 `PATH`에 없으면 추가하고, `%USERPROFILE%\bin` 같은 기존 항목은 그대로 둡니다. 설치가 끝나면 터미널을 새로 여세요.

## 지원 시스템

- x86-64와 ARM64의 Linux: Ubuntu, Debian, Fedora, Arch, Alpine 등. 바이너리는 정적으로 빌드되어 의존성이 없습니다.
- Apple 실리콘과 Intel의 macOS.
- x86-64와 ARM64의 Windows 10, 11. PowerShell, Windows 터미널, Git Bash에서 쓸 수 있습니다.
  - 폴더 공유는 개발자 모드 없이도 됩니다.
  - 파일 공유(`settings.json`, `CLAUDE.md`, `history.jsonl`)에는 개발자 모드(설정 > 시스템 > 개발자용)가 필요합니다. Windows에서는 이 모드에서나 관리자만 파일 링크를 만들 수 있기 때문입니다. [Windows에서 공유하기](/features/share#on-windows)를 참고하세요.
  - 개발자 모드가 꺼져 있으면 첫 `ccam add`가 MCP 서버와 확장 기능만 공유하는 `default` 그룹을 만들고, 개발자 모드를 켠 뒤 나머지를 추가하는 방법을 알려 줍니다.
- WSL 안에서는 다른 Linux와 똑같이 동작합니다.

## 다른 설치 방법

**Homebrew.** macOS와 Linux에서 씁니다.

```sh
brew install jhyunwoo/tap/ccam
```

`ccwork` 같은 단축 명령은 이때도 `~/.local/bin`에 만들어지므로 이 폴더가 `PATH`에 있어야 합니다. `brew upgrade` 뒤에도 그대로 동작합니다.

**Debian·Ubuntu 패키지.** [릴리스 페이지](https://github.com/jhyunwoo/ccam/releases)에서 `ccam_<version>_linux_amd64.deb`를 내려받아 설치합니다.

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

패키지는 `/usr/bin/ccam`을 설치합니다.

**소스에서 빌드.** Go 1.26 이상이 필요합니다.

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

릴리스 태그(`@latest`나 `@vX.Y.Z`)로 설치하면 ccam이 그 버전을 표시하고, `ccam update`와 대시보드의 업데이트 제안도 동작합니다. `@main`이나 태그 이후 커밋이 있는 로컬 체크아웃으로 빌드하면 버전이 `dev`로 표시되고, `--version`을 주지 않는 한 `ccam update`가 업데이트를 거부합니다.

**특정 버전.** `CCAM_VERSION`을 지정합니다.

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## 셸 자동 완성

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

계정 이름을 포함해 `ccam`의 모든 명령과 옵션을 자동 완성합니다.

## Claude Code 플러그인

ccam을 제대로 쓰려면 ccam 플러그인을 설치하세요. 사용량 한도에 걸렸을 때의 알림과 한도 기록, `/ccam:switch`, [계정 자동 전환](/features/auto-switch), Claude가 [`ccam agent`](/features/agent)를 쓰는 기능이 모두 이 플러그인에 달려 있습니다. 플러그인은 Claude Code가 ccam을 직접 쓰는 법도 알려 줍니다. 여유 있는 계정을 확인하고, `ccam pick`으로 병렬 `claude -p` 작업을 여러 계정에 나눠 실행하고, 스킬이나 MCP 서버가 보이지 않는 이유를 `ccam ext`로 설명합니다. Claude Code 안에서 설치합니다.

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

플러그인이 추가하는 것은 다음과 같습니다.

- 스킬: 로그인하거나 파일을 옮기는 명령은 제안만 하고 직접 실행하지 않습니다.
- 명령: `/ccam:usage`, `/ccam:ext`, `/ccam:switch`.
- 스킬 `/ccam:agent-driven-development`: 계획의 작업과 리뷰를 [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts)로 실행해, 계획의 사용량이 내 다른 계정에 쌓이게 합니다. 이미 플러그인이 있다면 [업데이트](/docs/skills#3-update-or-remove)하세요.
- 훅 두 개([자세히](/features/next#inside-claude-code)). 하나는 세션이 사용량 한도에 걸리면 터미널 알림을 띄웁니다. Linux와 macOS에서 [`auto_switch`](/features/auto-switch)를 켜 두었다면 ccam이 이어서 세션을 여유 있는 다른 계정으로 옮깁니다. 다른 하나는 `/ccam:switch [account]`로 대화를 다른 계정에 넘길 수 있게 합니다.

훅이 `ccam`을 실행하므로 Claude Code가 보는 `PATH`에 ccam이 있어야 합니다. 플러그인은 한 번만 설치하면 됩니다. `default` 그룹처럼 확장 기능과 `settings.json`을 그룹으로 공유하는 계정은 모두 플러그인을 불러옵니다. 어느 계정이 플러그인을 불러오는지는 `ccam ext`로 확인합니다.

[스킬과 플러그인](/docs/skills)에서 스킬과 명령마다 하는 일, 쓸 때, Claude에게 할 말을 설명합니다.

## 에이전트 패널

`ccam-agents` 플러그인은 대화 옆에 패널을 추가합니다. 패널에는 이 세션을 위해 일하는 실행이 시작된 순서대로 트리 하나로 나옵니다. 첫 줄은 메인 세션으로, [`ccam agent`](/features/agent#watching-agents) 실행이 계정을 지정하면 그 계정이 나오고, `working` 또는 `idle` 상태와 상태별 실행 수가 함께 나옵니다. 그 아래에는 이 세션이 시작한 `ccam agent` 실행과 Claude Code 자체 서브에이전트(Agent 도구)가 있습니다. 각 행에는 상태(실행 중에는 스피너, 이후 완료 `✓`, 실패 `✗`, 중지 `■`), ccam 에이전트의 계정, 실행 시간, 작업이 나옵니다. 다른 실행에 이어지는 실행은 사용량 한도에서 다른 계정으로 넘어갔든 `--resume`으로 이어졌든 앞선 실행 아래에 붙습니다. 한도에서 넘어간 실행에는 `↪`가 표시되고, 이어지는 실행의 제목은 `after limit`과 새 계정입니다. 다시 열어 이어 간 실행은 `↻`로 표시됩니다. 패널이 넓으면 각 행에 공통 축 위의 시간 막대도 나옵니다. 끝난 실행이 행 수보다 많아지면 오래된 것부터 `… <n> earlier finished`로 접힙니다. 어느 종류든 실행 중인 것이 있으면 상태 표시줄에 `ccam: <n> agent(s) running`이 나옵니다. Claude Code 안에서 설치합니다.

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

mod를 실행하는 Claude Code 버전(2.1.336에서 테스트)과 `PATH`의 `ccam`이 필요합니다. 이전 버전 ccam에서는 패널에 `This needs a newer ccam: run ccam update.`가, `PATH`에 `ccam`이 없으면 `ccam was not found on the PATH.`가 나옵니다. 패널은 이 세션의 첫 실행(어느 종류든)이 시작될 때 한 번만 저절로 열리고, 터미널 너비가 144열 이상일 때만 열립니다. `/ccam-agents`는 너비와 관계없이 패널을 엽니다. 패널에는 이 세션의 실행만 나옵니다. [`auto_switch`](/features/auto-switch)나 relay처럼 세션이 다른 프로세스로 옮겨 가면 그 세션의 에이전트는 보이지 않고, 팀원(teammate)과 워크플로 에이전트도 나오지 않습니다. Claude Code 서브에이전트의 행은 Claude Code 프로세스가 살아 있는 동안 남으므로 `/clear`를 해도 그대로이고, Claude Code를 다시 시작하면 사라집니다.

## 설치 확인

```sh
ccam version
ccam doctor
```

`ccam doctor`는 Claude Code를 찾을 수 있는지, 모든 계정 폴더와 링크와 로그인이 정상인지 점검합니다. 다음은 [처음 설정하기](/docs/quick-start)입니다.

## 업데이트

```sh
ccam update --check
ccam update
```

`ccam update --check`는 새 릴리스가 있는지만 알려 줍니다. `ccam update`는 시스템에 맞는 릴리스를 내려받아 SHA-256 체크섬을 릴리스의 `checksums.txt`와 대조한 뒤 `ccam` 파일을 한 번에 교체합니다. 체크섬이 다르면 아무것도 바꾸지 않습니다. `ccwork` 같은 단축 명령은 ccam을 가리키는 링크라서 바로 새 버전으로 실행됩니다.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

대시보드(터미널에서 인자 없이 실행한 `ccam`)도 열릴 때마다 새 릴리스를 확인하고, 있으면 업데이트를 제안합니다. `U`를 누르고 확인하면 됩니다. 다른 명령은 업데이트를 확인하지 않으며, ccam이 묻지 않고 업데이트하는 일은 없습니다. 이전 버전을 포함해 특정 릴리스를 설치하려면 `--version`을 줍니다. `ccam --dry-run update`는 아무것도 바꾸지 않고 무엇을 내려받아 교체할지 보여 줍니다.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

설치 스크립트를 다시 실행해도 `~/.local/bin`의 ccam이 업데이트됩니다. 릴리스 태그로 `go install`해서 빌드했다면 `ccam update`를 쓰거나 같은 `go install` 명령을 다시 실행하면 됩니다.

**Windows.** `ccam update`는 Windows용 `.zip`을 내려받습니다. Windows에서는 실행 중인 프로그램을 교체할 수 없으므로 기존 바이너리 이름을 `ccam.exe.old`로 바꾸고, 다음 업데이트 때 지웁니다. 이전 `ccam.exe.old`로 실행 중인 세션이 남아 있으면 이름이 `ccam.exe.old-<time>`이 됩니다. 하드 링크로 만든 단축 명령은 업데이트 직후 새로 만듭니다. `install.ps1`을 다시 실행해도 똑같이 동작하며, 이전 바이너리로 Claude Code 세션이 실행 중이어도 됩니다. 하드 링크 단축 명령을 새로 만들면 `OK 2 shortcuts now run the new ccam`을 출력합니다.

**Homebrew.** Homebrew로 설치한 ccam은 `ccam update`가 교체하지 않습니다. 아래 명령으로 업데이트하세요.

```sh
brew upgrade ccam
```

**Debian·Ubuntu 패키지.** `ccam update`는 apt가 설치한 `/usr/bin/ccam`을 교체하지 않고 대신 아래 단계를 안내합니다. [릴리스 페이지](https://github.com/jhyunwoo/ccam/releases)에서 새 `ccam_<version>_linux_amd64.deb`를 내려받아 기존 패키지 위에 설치하세요.

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## 제거

`ccam uninstall`은 ccam과 ccam이 만든 모든 것을 지웁니다. 먼저 지울 항목을 보여 주고 확인을 받습니다.

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall`은 그 목록만 보여 주고 아무것도 지우지 않습니다. 미리 보기 없이 실행한 `ccam uninstall`은 다음 일을 합니다.

- 모든 계정을 `ccam remove`처럼 삭제합니다. ccam 폴더 안의 계정은 먼저 로그아웃한 뒤 폴더째 지우므로 대화 기록과 설정도 함께 사라집니다.
- [가져온](/docs/commands) `~/.claude` 폴더는 일반 `claude`가 계속 쓸 수 있도록 제자리에 둡니다. 그룹에 속해 있었다면 공유하던 항목을 모두 복사해 돌려줍니다. `settings.json`에 들어 있던 ccam 상태 표시줄은 ccam이 감싸고 있던 원래 상태 표시줄이 있으면 그 상태 표시줄로 되돌립니다. ccam 플러그인이 설치되어 있으면 Claude Code에서 실행할 `/plugin uninstall` 명령을 알려 줍니다.
- 단축 명령, `~/.config/ccam`, `~/.local/share/ccam`(ccam 휴지통 포함), `~/.local/state/ccam`을 지운 뒤 마지막으로 `ccam` 명령을 지웁니다.

계정이 실행 중이면 거부하므로 먼저 그 계정의 Claude Code 세션을 종료하세요. apt로 설치한 `/usr/bin/ccam`은 남으니 나중에 `sudo apt remove ccam`으로 지우세요. Homebrew로 설치한 ccam도 남으며, `brew uninstall ccam`으로 지웁니다. Windows에서는 실행 중인 프로그램이 자신을 지울 수 없으므로 `ccam uninstall`이 마지막에 `ccam.exe`를 지우는 `Remove-Item` 명령을 출력합니다.

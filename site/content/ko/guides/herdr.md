---
title: ccam으로 herdr 쓰기
description: "ccam-herdr 플러그인으로 herdr 패널마다 어떤 ccam 계정으로 실행 중인지 보고, herdr가 재시작된 뒤에도 같은 계정으로 패널의 대화를 다시 엽니다."
updated: 2026-12-14
order: 5
translation: machine
sourceHash: "cc8eb04e59d7"
---

[herdr](https://github.com/ogulcancelik/herdr)는 코딩 에이전트용 터미널 멀티플렉서입니다. herdr 패널 여러 개에서 Claude Code를 각각 다른 ccam 계정으로 실행하면, 도움 없이는 두 가지가 어긋납니다. 사이드바에는 모든 패널이 `claude`로 표시되어 패널이 어느 계정을 쓰는지 알 수 없습니다. 또 Claude Code 연동이 설치된 상태로 herdr가 재시작되면 패널마다 평범한 `claude --resume <id>`로 다시 여는데, 이 명령은 계정 폴더가 아니라 `~/.claude`를 쓰므로 대화를 찾지 못하거나 엉뚱한 계정으로 열립니다.

`ccam-herdr` 플러그인이 두 가지를 모두 해결합니다. 이 플러그인은 각 패널이 어느 계정으로 실행 중인지(사이드바에 `claude · work`가 표시됩니다)와, 그 계정으로 대화를 다시 여는 명령을 herdr에 알립니다.

## 설정하기

프로그램이 보낸 복원 명령을 받는 herdr 0.9.2 이상과, `ccam hook herdr`가 들어 있는 ccam 릴리스(0.19.0보다 새로운 버전)가 필요합니다. `ccam update`로 최신 ccam을 받은 다음 Claude Code 안에서 플러그인을 설치하세요.

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

플러그인은 `SessionStart`와 `Stop`용 훅을 추가하며, 이 훅이 `ccam hook herdr`를 실행합니다. 따라서 Claude Code가 보는 `PATH`에 `ccam`이 있어야 합니다. 플러그인은 한 번만 설치하면 됩니다. `default` 그룹처럼 그룹으로 확장 기능을 공유하는 계정은 모두 이 플러그인을 불러오며, 어느 계정이 불러오는지는 `ccam ext`에서 볼 수 있습니다([Claude Code 플러그인](/docs/install#claude-code-plugin)). 그 밖에 바뀌는 것은 없습니다. 켜는 설정이 따로 없고, herdr 패널 밖의 세션에는 영향이 없습니다.

## 패널에서 세션 시작하기

herdr 패널에서 평소처럼 ccam을 실행하세요.

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

`ccam work`는 `work` 계정을 시작합니다. `ccam "$(ccam pick)"`은 여유가 가장 많은 계정을 시작하므로, 패널을 차례로 열면 계정이 골고루 나뉩니다([스크립트용 계정 고르기](/features/pick)). 몇 초 안에 herdr 사이드바의 패널 이름이 `claude`에서 `claude · work`로 바뀝니다. ccam이 터미널 제목에 넣는 것과 같은 텍스트입니다. Claude Code가 끝나면 herdr가 이름을 지웁니다.

## 복원으로 돌아오는 것

턴이 끝난 뒤에는 herdr가 패널을 다시 여는 방법을 압니다. herdr를 재시작하면 패널의 폴더에서 다음 명령을 실행합니다. 이 폴더는 대화가 속한 폴더입니다.

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

대화가 `work`로 열리고 세션이 이전 상태 그대로 돌아옵니다.

- **권한 모드와 effort.** 턴이 끝났을 때 세션이 있던 모드와 effort 수준입니다. Shift+Tab으로 바꾼 모드도 포함됩니다. `default`도 그대로 적어 넣으므로, 계정의 `permissions.defaultMode` 설정 때문에 복원된 세션이 다른 모드로 열리는 일은 없습니다.
- **`--resume`이 되살리지 못하는 시작 옵션.** 세션을 시작할 때 준 옵션으로, `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir`, 도구와 시스템 프롬프트 옵션 등이 있습니다. 프롬프트, `--worktree`, 대화를 고르는 옵션은 빠집니다. 공유 MCP 서버는 `ccam run`이 다시 추가하므로 명령에 옵션이 필요 없습니다.
- **bypass 모드는 세션이 들어갈 수 있었을 때만.** 세션이 `bypassPermissions` 모드(`--dangerously-skip-permissions` 또는 `--permission-mode bypassPermissions`)로 시작했거나 `--allow-dangerously-skip-permissions`와 함께 시작했다면 bypass가 돌아옵니다. 이 옵션 없이 시작한 세션은 대화 파일에 뭐라고 적혀 있든 bypass 없이 복원됩니다. ccam은 이 정보를 Claude Code 프로세스 자체의 시작 옵션에서 읽습니다. 훅의 입력, 환경 변수, 대화 파일에서는 읽지 않습니다. 세션 안에서 실행되는 명령이 이들을 위조하거나 고칠 수 있기 때문입니다.
- **Windows에서는 돌아오는 것이 더 적습니다.** Windows에서는 ccam이 다른 프로세스의 시작 옵션을 읽을 수 없으므로, 명령에 권한 모드와 effort 수준은 들어가지만 시작 옵션은 없고 bypass도 절대 들어가지 않습니다.

ccam은 다른 계정으로 옮길 때(`relay`, `auto_switch`)와 같은 방식으로 명령을 만듭니다. 그래서 복원할 때와 옮길 때 같은 옵션을 같은 방식으로 다룹니다. 옵션 하나가 herdr의 복원 명령 제한을 어기면(시스템 프롬프트 안의 `'`, 또는 64개를 넘는 인자) 명령에는 모드와 effort 수준만 남습니다.

## 제한 사항

- **첫 턴이 끝나기 전.** Claude Code는 첫 프롬프트를 보낸 뒤에 대화 파일을 쓰며, 없는 대화는 다시 열 수 없습니다. 그 전에 herdr를 재시작하면 패널이 복원되지 않습니다. 사이드바 이름은 이미 표시됩니다.
- **`/clear` 직후.** 새 세션에는 아직 대화 파일이 없으므로, 다음 턴이 끝날 때까지 herdr는 `/clear` 전 대화의 명령을 그대로 가지고 있습니다. 그 사이에 재시작하면 이전 대화가 열립니다.
- **Claude Code가 전에 끝난 적 있는 패널.** 이런 패널에서 새 세션이 시작될 때 보낸 사이드바 이름을 herdr가 버릴 수 있습니다. 이름은 첫 턴이 끝난 뒤에 표시됩니다.
- **`--resume`이나 `--continue`로 연 세션.** ccam은 시작할 때 명령을 보내지만, herdr가 아직 Claude Code를 알아채지 못해 거부할 수 있습니다. 첫 턴이 끝날 때 다시 보냅니다. 그 전에 재시작하면 패널이 복원되지 않습니다.
- **`claude -w` 세션.** Claude Code는 대화를 worktree 아래에 저장하고 herdr는 패널의 폴더에서 복원 명령을 실행하므로, `--resume`이 대화를 찾지 못할 수 있습니다. `--worktree` 옵션은 넘어가지 않습니다.
- **이전 herdr.** 0.9.2 이전 herdr는 복원 명령을 무시합니다.

이 내용은 herdr 0.9.5의 문서와 소스를 기준으로 합니다. herdr가 보고를 받는 방식을 바꿀 수도 있습니다.

## Claude Code용 herdr 연동

ccam과 함께 쓸 때는 `herdr integration install claude`가 필요 없으며, 설치하지 않는 편이 낫습니다. 둘 다 패널을 다시 열 수 있고, ccam의 명령이 먼저 쓰입니다. 하지만 ccam이 아직 보고하지 않은 패널(예: 첫 턴이 끝나기를 기다리는 패널)은 herdr 자체의 `claude --resume`으로 돌아가는데, 이 명령은 `~/.claude`로 열리므로 엉뚱한 계정일 수 있습니다.

`herdr agent start --kind claude`는 패널의 셸에 `claude`를 입력하므로 ccam을 거치지 않습니다. 그 패널에는 ccam이 준 계정도, 사이드바 이름도, 복원 명령도 없습니다. 대신 패널을 열고 그 셸에서 `ccam <name>`을 실행하세요. 패널에서 다른 계정에 작업을 맡기려면 `ccam agent --pane`을 쓰세요([아래](#agents-on-other-accounts-in-a-pane)).

## 패널에서 다른 계정의 에이전트 쓰기

herdr 패널의 Claude Code 세션에서 `ccam agent --pane "<task>"`를 실행하면 내 패널 옆의 새 패널에서 작업을 대화형 Claude Code로, 내 계정 중 하나(세션 자신의 계정 포함)로 실행합니다. 사이드바에는 그 패널이 `claude · <account> · agent`로 표시되고, 에이전트의 권한 프롬프트에는 그 패널에서 직접 답하며, 에이전트가 기다리면 herdr가 알림을 띄웁니다. 필요한 것은 herdr와 ccam뿐이고 `ccam-herdr` 플러그인은 필요하지 않습니다. ccam은 이런 패널의 복원 명령을 herdr에 알리지 않으므로, herdr를 재시작한 뒤에는 `ccam agent --pane --resume <id>`로 대화를 이어 갑니다. 동작 방식은 [herdr에서](/features/agent#in-herdr)에 있습니다.

## ccam이 하는 일

`ccam hook herdr`는 세션을 시작할 때와 매 턴이 끝날 때 실행됩니다.

1. herdr 패널 안에서 실행 중인지 확인합니다(`HERDR_ENV=1`, `HERDR_PANE_ID`, `HERDR_BIN_PATH`가 설정됨). herdr 밖에서는 아무것도 읽기 전에 멈춥니다.
2. 사람이 앉아 있지 않은 세션(`claude -p`, 백그라운드 세션), `ccam agent` 작업자(`ccam agent --pane`은 자기 패널의 사이드바 이름을 직접 정합니다), 서브에이전트의 턴, ccam이 시작하지 않은 세션에서는 멈춥니다.
3. 패널 이름을 herdr에 보고합니다(`herdr pane report-metadata … --display-agent "claude · work"`).
4. 대화 파일이 있고 그 계정의 것이면, 세션의 모드와 effort 수준, Claude Code 프로세스의 시작 옵션으로 복원 명령을 만들어 보고합니다(`herdr pane report-agent-session … -- ccam run work --resume <id> …`).

herdr와는 `herdr` 프로그램으로만 통신하고, 호출마다 2초를 주며, 실패는 모두 무시하고, 아무것도 출력하지 않습니다. 그래서 herdr가 없거나 느려도 훅 오류로 나타나지 않습니다. 이 명령이 정하는 것은 이름과 복원 명령뿐입니다. herdr가 에이전트 상태(작업 중, 대기, 막힘)로 보여 주는 것은 여전히 herdr의 몫이며, 화면에서 판단합니다. herdr가 Claude Code의 종료를 알아채면 둘 다 지웁니다. herdr는 같은 보고를 다시 받아도 아무것도 바꾸지 않으므로 매 턴 반복해도 문제가 없고, 거부된 보고는 이렇게 다시 시도됩니다.

## 문제와 해결 방법

### 세션을 시작하고 턴이 끝날 때마다 훅 오류가 나타납니다

플러그인이 ccam보다 새 버전이라 ccam이 아직 `ccam hook herdr`를 모르는 경우입니다(`ccam hook --help`는 내 ccam에 있는 훅을 보여 줍니다). `ccam update`를 실행하세요.

### 사이드바에 여전히 `claude`가 표시됩니다

패널에서 `echo $HERDR_ENV`가 `1`을 출력하는지, 세션을 `ccam <name>`으로 시작했는지(그냥 `claude`는 ccam이 아닙니다), 계정이 플러그인을 불러오는지(`ccam ext`에 나옵니다) 확인하세요. Claude Code가 전에 끝난 적 있는 패널에서는 첫 턴이 끝날 때 이름이 나타납니다([제한 사항](#limits)).

### 재시작한 뒤 패널이 엉뚱한 계정으로 열렸거나 아예 열리지 않았습니다

대화에 끝난 턴이 아직 없었거나, herdr가 0.9.2보다 오래됐거나, ccam이 아직 보고하지 않은 패널을 herdr 자체의 Claude Code 연동이 다시 열었기 때문입니다([위](#the-herdr-integration-for-claude-code)). 직접 이어 가려면 패널의 폴더에서 `ccam work --resume`을 실행하세요.

### 복원된 세션에 옵션이 빠져 있습니다

명령에는 Claude Code 프로세스를 시작할 때 준 옵션이 들어갑니다. `/add-dir` 같은 것으로 나중에 설정한 옵션은 포함되지 않습니다. herdr의 규칙을 어기는 명령에는 모드와 effort 수준만 남습니다. [복원으로 돌아오는 것](#what-a-restore-brings-back)을 참고하세요.

## 관련 문서

- [계정 전환](/features/launch)
- [다른 계정에 작업 맡기기: herdr에서](/features/agent#in-herdr)
- [스크립트용 계정 고르기](/features/pick)
- [한도에 걸렸을 때 이어 가기](/features/next)
- [ccam 설치](/docs/install)

---
title: ccam으로 herdr와 Herdr 앱 쓰기
description: "herdr와 Herdr 앱에서 ccam을 쓰는 방법입니다. 패널이나 터미널마다 어느 계정을 쓰는지 확인하고, 재시작한 뒤 대화를 되찾고, 다른 계정에 작업을 맡깁니다."
updated: 2026-12-23
order: 0
translation: machine
sourceHash: "068b2e3b14d8"
---

[herdr](https://github.com/ogulcancelik/herdr)와 Herdr 앱은 모두 Claude Code 세션 여러 개를 한 화면에 보여 줍니다. ccam은 둘 다에서 동작하므로 각 세션이 자기 계정을 유지합니다. 다음 세 가지를 얻을 수 있습니다.

- 각 세션이 어느 계정으로 실행 중인지 알 수 있습니다.
- 재시작한 뒤에도 세션이 같은 계정, 같은 대화로 돌아옵니다.
- 세션이 작업을 내 다른 계정에 넘길 수 있고, 작업하는 모습을 별도의 창에서 지켜볼 수 있습니다.

ccam이 없으면 이 중 어느 것도 되지 않습니다.

- 모든 세션이 그냥 `claude`라서 계정을 구분할 수 없습니다.
- 재시작한 뒤 herdr는 세션을 평범한 `claude --resume`으로 다시 엽니다. 이 명령은 계정 폴더가 아니라 `~/.claude`를 쓰므로 대화를 찾지 못하거나 엉뚱한 계정으로 열립니다.
- 재시작한 뒤 Herdr 앱은 터미널을 빈 셸로 다시 엽니다.
- 다른 계정에 넘긴 작업은 보이지 않는 곳에서 실행됩니다.

## 어느 쪽을 쓰나요?

둘은 서로 다른 프로그램입니다.

| | herdr | Herdr 앱 |
| --- | --- | --- |
| 정체 | 코딩 에이전트용 터미널 멀티플렉서. 명령은 `herdr` | 데스크톱 앱. 엔진은 herdr-core. 명령은 `herdr-app`과 `hc` |
| Claude Code가 실행되는 곳 | 패널 | 터미널(탭) |
| 안에 있는지 확인 | `echo $HERDR_ENV`가 `1`을 출력 | `echo $HC_TERMINAL_ID`가 `t1w` 같은 주소를 출력 |

Herdr 앱의 터미널 안에서 herdr를 실행하면 ccam은 그것을 herdr로 취급합니다. 이 문서에서는 같은 단계는 한 번만 설명하고, 다른 단계에는 어느 쪽 이야기인지 표시합니다.

예제에는 `c2`와 `c3` 두 계정을 씁니다. 내 계정 이름으로 바꿔 쓰세요. 계정 이름은 `ccam list`로 볼 수 있습니다.

## 설정하기

herdr나 Herdr 앱을 실행하는 컴퓨터마다 아래 순서대로 한 번만 하면 됩니다. herdr나 Herdr 앱 밖의 세션에는 영향이 없고, 켜는 설정도 따로 없습니다.

### 버전 확인하기

셸에서 다음 명령을 실행하세요.

```sh
ccam --version
herdr status
hc --version
```

- **ccam 0.21.0 이상.** herdr에는 0.20.0이면 충분하고, Herdr 앱에는 0.21.0이 필요합니다. `ccam update`로 최신 ccam을 받으세요.
- **herdr 0.9.2 이상.** 이전 herdr는 복원 명령을 무시합니다. `herdr status`는 클라이언트 버전과 `server:` 아래의 실행 중인 서버 버전, 두 가지를 보여 줍니다. 기준은 서버 버전입니다. `herdr update` 뒤에는 서버를 다시 시작할 때까지 둘이 다를 수 있습니다.
- **Herdr 앱.** 이 문서는 Herdr 앱 0.1.21과 그 엔진인 herdr-core 0.1.23으로 확인했습니다. `hc --version`은 herdr-core 버전을 출력합니다.

쓰는 쪽의 항목만 확인하면 됩니다.

### 패널이 ccam을 찾게 하기

플러그인의 훅은 `ccam hook herdr`를 실행하고, 복원은 패널의 새 셸에서 `ccam run …`을 실행합니다. 둘 다 herdr나 Herdr 앱이 시작하는 셸의 `PATH`에 `ccam`이 있어야 합니다. 새 패널이나 터미널을 열고 다음 명령을 실행하세요.

```sh
command -v ccam
```

`/home/you/.local/bin/ccam` 같은 경로가 출력되어야 합니다. 아무것도 출력되지 않으면 셸 시작 파일(`~/.zshrc`, `~/.bashrc` 등)에서 ccam이 있는 폴더를 `PATH`에 추가하세요. 설치 스크립트는 ccam을 `~/.local/bin`에, `go install`은 `~/go/bin`에 넣습니다. 그런 다음 새 패널을 여세요. 이미 열려 있던 패널은 이전 `PATH`를 그대로 씁니다.

Herdr 앱에서는 `herdr-core`나 `hc`도 그 `PATH`에 있어야 합니다(`command -v hc`). herdr는 각 패널에 자기 `herdr`의 위치를 알려 주므로 더 필요한 것이 없습니다.

### 플러그인 설치하기

ccam으로 세션을 시작하고(예: `ccam c2`) Claude Code 안에서 플러그인을 설치하세요.

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

- `ccam-herdr`는 herdr의 사이드바나 터미널 레이블에 계정 이름을 표시하고 복원 명령을 보냅니다. 세션을 시작할 때와 턴이 끝날 때 `ccam hook herdr`를 실행합니다.
- `ccam`은 다른 계정에 작업을 별도의 창에서 넘기는 데 씁니다([아래](#hand-work-to-your-other-accounts)). 이 플러그인의 스킬이 Claude Code에 언제, 어떻게 넘길지 알려 줍니다. 이름 표시와 복원만 필요하면 건너뛰어도 됩니다.

플러그인은 한 번만 설치하면 됩니다. `default` 그룹처럼 그룹으로 확장 기능을 공유하는 계정은 모두 이 플러그인을 불러옵니다([Claude Code 플러그인](/docs/install#claude-code-plugin)). 어느 계정이 불러오는지는 셸에서 `ccam ext`로 볼 수 있습니다.

```console
$ ccam ext
Plugins
                   c2       c3       c4
  ccam-herdr@ccam  default  default  -
  ccam@ccam        default  default  -
```

`default` 같은 그룹 이름은 계정이 그 그룹에서 플러그인을 불러온다는 뜻이고, `account`는 계정 자체 폴더에서 불러온다는 뜻입니다. `-`는 계정이 불러오지 않는다는 뜻이므로, 그 계정을 시작하고(`ccam c4`) 거기에도 플러그인을 설치하세요. `(off)`는 플러그인이 설치되어 있지만 꺼져 있다는 뜻입니다. 그 계정의 세션에서 `/plugin`으로 켜세요.

플러그인을 설치할 때 이미 실행 중이던 세션은 다시 시작해야 플러그인을 불러올 수 있습니다.

### herdr 자체의 Claude Code 연동 쓰지 않기

herdr에는 Claude Code용 연동(`herdr integration install claude`)이 따로 있습니다. ccam과 함께 쓰지 마세요. 이 연동도 패널을 다시 열기 때문에 둘이 모두 시도합니다. ccam의 명령이 먼저 쓰입니다. 하지만 ccam이 아직 보고하지 않은 패널(예: 첫 턴이 끝나기를 아직 기다리는 패널)은 herdr 자체의 `claude --resume`으로 돌아가는데, 이 명령은 `~/.claude`로 열리므로 엉뚱한 계정일 수 있습니다.

이 연동은 `herdr-agent-state.sh`를 실행하는 `SessionStart` 훅입니다. herdr는 설치한 셸의 Claude Code 폴더에 이 훅을 씁니다. 일반 셸에서 설치했다면 `~/.claude`인데, 이 폴더는 그냥 `claude`만 읽으므로 ccam의 세션에는 해가 없습니다. ccam 세션 안의 셸(예: Claude Code 자체의 Bash 도구)에서 설치했다면 그 계정의 폴더에 쓰입니다. `ccam migrate`도 `~/.claude/settings.json`과 함께 이 훅을 복사합니다. 내 계정에서 찾으려면 다음 명령을 실행하세요.

```sh
grep -l herdr-agent-state ~/.local/share/ccam/profiles/*/settings.json
```

출력된 파일은 모두 이 연동을 불러옵니다. 파일을 열어 `herdr-agent-state.sh`를 실행하는 `SessionStart` 항목을 지우세요. 파일을 그룹으로 공유하고 있으면 경로는 `~/.local/share/ccam/groups/`로 가는 링크이며, 고치면 그 그룹의 모든 계정에 적용됩니다. 이 패턴은 ccam이 만든 계정만 찾습니다. `ccam import`로 등록한 계정은 원래 폴더를 그대로 쓰며, 그 폴더는 `ccam list --json`으로 볼 수 있습니다.

### 세션을 ccam으로 시작하기

패널이나 터미널을 열고 평소처럼 ccam으로 Claude Code를 시작하세요. herdr에서는 기본 키로 `ctrl+b`를 누른 뒤 `v`나 `-`를 누르면 패널이 나뉘고, `ctrl+b`를 누른 뒤 `c`를 누르면 탭이 열립니다.

```sh
ccam c2
ccam c3 --model opus
ccam "$(ccam pick)"
```

`ccam c2`는 `c2` 계정을 시작합니다. `ccam "$(ccam pick)"`은 여유가 가장 많은 계정을 시작하므로, 패널을 차례로 열면 계정이 골고루 나뉩니다([스크립트용 계정 고르기](/features/pick)).

ccam이 시작한 세션만 계정을 가집니다. 그냥 `claude`는 ccam의 것이 아니며, ccam은 아무것도 하지 않습니다. Herdr 앱의 + 메뉴에 있는 Claude 탭도 그냥 `claude`를 시작하므로 마찬가지입니다. Herdr 앱에서는 터미널에서 `ccam c2`를 실행하거나, 이를 대신 실행해 주는 탭을 여세요.

```sh
herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'
```

이 명령은 `c2`라는 탭을 현재 폴더에서 열고, 그 탭에서 `ccam c2`를 실행합니다. Claude Code에 다른 Claude Code를 열어 달라고 하면 ccam 플러그인의 스킬이 같은 일을 하므로, 새 세션에도 계정이 있습니다.

herdr에서는 `herdr agent start --kind claude`로 Claude Code를 시작하지 마세요. 패널에 그냥 `claude`를 입력하므로 그 세션에는 계정이 없고, ccam은 사이드바 이름도 복원 명령도 설정하지 않습니다.

### 동작 확인하기

패널이나 터미널에서 `ccam c2`를 시작하고 프롬프트를 하나 보낸 뒤 답이 올 때까지 기다리세요.

- **herdr에서는** 사이드바의 패널 이름이 `claude`에서 `claude · c2`로 바뀝니다.
- **Herdr 앱에서는** 그 터미널에서 `hc get $HC_TERMINAL_ID`를 실행하세요. Claude Code 프롬프트에서 실행하려면 먼저 `!`를 입력합니다. 출력의 `labels` 아래에 `"ccam.account":"c2"`가 있어야 합니다. 재시작한 뒤 터미널이 돌아오는 데 필요한 `"keep":true`도 있어야 합니다([아래](#get-the-conversation-back-after-a-restart)).

herdr에서 복원을 시험하려면 `herdr server stop`으로 서버를 멈추고 `herdr`를 다시 실행하세요. herdr의 모든 패널에서 실행 중인 프로그램이 모두 끝나므로, 다른 작업이 없을 때 하세요. 패널이 `ccam run c2 --resume …`로 열리고 같은 대화가 보여야 합니다. `ctrl+b`를 누른 뒤 `q`를 눌러 분리하는 것은 아무것도 멈추지 않으므로 복원이 필요 없습니다. herdr는 `~/.config/herdr/config.toml`에서 끄지 않는 한 에이전트 패널을 다시 엽니다.

```toml
[session]
resume_agents_on_restore = false
```

이 줄이 있다면 지우세요. Herdr 앱은 엔진이나 컴퓨터를 다음에 재시작할 때 복원합니다.

빠진 것이 있으면 [문제와 해결 방법](#problems-and-fixes)을 참고하세요.

## 세션이 쓰는 계정 확인하기

**herdr에서는** 몇 초 안에 사이드바의 패널 이름이 `claude`에서 `claude · c2`로 바뀝니다. ccam이 터미널 제목에 넣는 것과 같은 텍스트입니다. Claude Code가 끝나면 herdr가 이름을 지웁니다.

**Herdr 앱에서는** 터미널에 `ccam.account=c2` 레이블이 붙습니다. 터미널에서 다음 명령을 실행하면 볼 수 있습니다.

```sh
hc get $HC_TERMINAL_ID
```

앱의 사이드바에는 내 세션이 여전히 탭 이름이나 Claude Code의 제목으로 표시됩니다. 앱에는 프로그램이 계정 이름을 넣을 자리가 없기 때문입니다. 계정은 에이전트의 도우미 행에 표시됩니다([아래](#hand-work-to-your-other-accounts)). 사용량 한도 등으로 세션이 다른 계정으로 이어지면 레이블도 함께 바뀝니다.

## 재시작한 뒤 대화 되찾기

턴이 끝나면 ccam이 herdr나 Herdr 앱에 세션을 다시 여는 방법을 알립니다. 재시작되면 세션의 폴더에서 다음 명령을 실행합니다.

```console
ccam run c2 --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

대화가 `c2`로 열리고, 하던 곳에서 이어서 작업할 수 있습니다.

- **herdr에서는** herdr가 재시작될 때 이렇게 됩니다. ccam이 보고한 패널은 모두 그 명령으로 다시 열립니다.
- **Herdr 앱에서는** 앱의 엔진이 재시작되거나 컴퓨터를 다시 켤 때, 그리고 유지되는 터미널에서만 이렇게 됩니다. ccam이 보고하지 않은 유지되는 터미널은 그 폴더의 빈 셸로 다시 열립니다. 유지되지 않는 터미널은 복원되지 않습니다.

앱 창에서 연 터미널은 유지됩니다. 모바일 앱처럼 다른 방법으로 연 터미널은 유지되지 않을 수 있습니다. 터미널이 유지되는지는 `hc get $HC_TERMINAL_ID`로 볼 수 있고, 다음 명령으로 유지하도록 켤 수 있습니다.

```sh
hc keep $HC_TERMINAL_ID
```

### 복원으로 돌아오는 것

세션이 이전 상태 그대로 돌아옵니다.

- **권한 모드와 effort.** 턴이 끝났을 때 세션이 있던 모드와 effort 수준입니다. Shift+Tab으로 바꾼 모드도 포함됩니다. `default`도 그대로 적어 넣으므로, 계정의 `permissions.defaultMode` 설정 때문에 복원된 세션이 다른 모드로 열리는 일은 없습니다.
- **`--resume`이 되살리지 못하는 시작 옵션.** 세션을 시작할 때 준 옵션으로, `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir`, 도구와 시스템 프롬프트 옵션 등이 있습니다. 프롬프트, `--worktree`, 대화를 고르는 옵션은 빠집니다. 공유 MCP 서버는 `ccam run`이 다시 추가하므로 명령에 옵션이 필요 없습니다.
- **`--no-auto-switch`.** 이 옵션으로 시작한 세션은 복원한 뒤에도 [그 계정에 그대로](/features/auto-switch#keep-one-session-on-its-account) 남습니다.
- **bypass 모드는 세션이 들어갈 수 있었을 때만.** 세션이 `bypassPermissions` 모드(`--dangerously-skip-permissions` 또는 `--permission-mode bypassPermissions`)로 시작했거나 `--allow-dangerously-skip-permissions`와 함께 시작했다면 bypass가 돌아옵니다. 이 옵션 없이 시작한 세션은 대화 파일에 뭐라고 적혀 있든 bypass 없이 복원됩니다. ccam은 이 정보를 Claude Code 프로세스 자체의 시작 옵션에서 읽습니다. 훅의 입력, 환경 변수, 대화 파일에서는 읽지 않습니다. 세션 안에서 실행되는 명령이 이들을 위조하거나 고칠 수 있기 때문입니다.
- **Windows에서는 돌아오는 것이 더 적습니다.** Windows에서는 ccam이 다른 프로세스의 시작 옵션을 읽을 수 없으므로, 명령에 권한 모드와 effort 수준은 들어가지만 시작 옵션은 없고 bypass도 절대 들어가지 않습니다. Windows의 Herdr 앱은 레이블만 받고 복원은 되지 않습니다.

ccam은 다른 계정으로 옮길 때(`relay`, `auto_switch`)와 같은 방식으로 명령을 만듭니다. 그래서 복원할 때와 옮길 때 같은 옵션을 같은 방식으로 다룹니다. 옵션 하나가 복원 명령의 제한을 어기면(herdr에서는 시스템 프롬프트 안의 `'`, 어느 쪽이든 64개를 넘는 인자) 명령에는 모드, effort 수준, `--no-auto-switch`만 남습니다.

## 다른 계정에 작업 맡기기

herdr나 Herdr 앱 안의 Claude Code 세션에서 `ccam agent --pane "<task>"`를 실행하면, 작업이 대화형 Claude Code로, 별도의 창에서, 내 계정 중 하나로 실행됩니다. 세션 자신의 계정이 선택될 수도 있습니다. 작업하는 모습을 지켜볼 수 있고, 권한 프롬프트에는 직접 답하며, 에이전트의 답은 내 세션으로 돌아갑니다.

이 명령을 직접 입력할 일은 거의 없습니다. `ccam` 플러그인을 설치했다면 Claude Code에 평소 말투로 부탁하면 됩니다. 예를 들면 '이 변경을 내 다른 계정 중 하나에서 리뷰해 줘. 작업하는 모습도 보고 싶어'라고 하면 됩니다. 플러그인의 스킬이 herdr에서도 Herdr 앱에서도 Claude Code가 `--pane`으로 에이전트를 시작하게 합니다. `/ccam:agent-driven-development`는 계획의 모든 작업에 이렇게 합니다. 이 용도에는 `ccam-herdr` 플러그인이 필요하지 않습니다.

**herdr에서는** 에이전트가 포커스를 가져오지 않고 내 패널 옆의 새 패널에서 열립니다. 사이드바에는 `claude · c3 · agent`로 표시됩니다. 에이전트가 기다리면 herdr가 알림을 띄웁니다. 에이전트가 끝나도 패널은 열린 채로 남고, 후속 작업이 이 패널을 다시 쓸 수 있습니다.

**Herdr 앱에서는** 에이전트가 내 세션 아래의 도우미 터미널에서 열립니다. 사이드바에는 계정 이름을 딴 행, `c3`로 표시됩니다. 같은 이름의 터미널이 이미 열려 있으면 행은 `c3-2`가 됩니다.

- 행을 클릭하면 에이전트가 하는 일을 보고 권한 프롬프트에 답할 수 있습니다.
- 에이전트가 기다리면 앱이 그 탭과 스페이스에 사용자의 확인이 필요하다고 표시합니다.
- 에이전트가 답하면 ccam이 에이전트를 끝내고 터미널을 지우므로 행이 사라집니다. 답은 내 세션에 전달됩니다.
- 사용량 한도에 걸리면 에이전트는 새 터미널에서 다른 계정으로 이어 가고, ccam은 이전 터미널을 지웁니다.
- 실행이 실패했거나 직접 멈추면 터미널이 남으므로 `hc read <terminal>`로 읽을 수 있습니다.
- `--resume`으로 후속 작업을 하면 새 터미널이 열립니다.

Herdr 앱에서는 세션에 다음과 같은 줄이 보입니다.

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as c3 in Herdr terminal t5k; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in Herdr terminal t5k is waiting for you
The change drops the last token of every line …
ccam: agent finished as c3; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

둘째 줄은 에이전트가 권한 프롬프트 때문에 멈출 때 나타납니다. herdr에서는 이 두 줄이 터미널 대신 패널 이름을 씁니다. 첫 줄은 `ccam: agent runs as c3 in herdr pane w1:p4; session …`이고, 둘째 줄은 `ccam: the agent in pane w1:p4 is waiting for you`입니다.

Claude Code에 다른 Claude Code를 시작해 달라고 하면 `hc run … claude`가 아니라 ccam을 거쳐 시작하므로, 에이전트에는 계정이 있고 ccam의 제한이 적용됩니다. Herdr 앱에서 ccam은 자기가 연 터미널만 다룹니다. 앱의 엔진을 멈추거나 재시작하는 일은 없습니다. `--pane`이 동작하는 방식은 [herdr에서](/features/agent#in-herdr) 절에 자세히 나와 있습니다.

## 제한 사항

- **첫 턴이 끝나기 전.** Claude Code는 첫 프롬프트를 보낸 뒤에 대화 파일을 쓰며, 없는 대화는 다시 열 수 없습니다. 그 전에 재시작하면 세션이 복원되지 않습니다. 계정 레이블이나 사이드바 이름은 이미 표시됩니다.
- **`/clear` 직후.** 새 세션에는 아직 대화 파일이 없으므로, 다음 턴이 끝날 때까지 이전 복원 명령이 남아 있습니다. 그 사이에 재시작하면 `/clear` 전의 대화가 열립니다.
- **`claude -w` 세션.** Claude Code는 대화를 worktree 아래에 저장하고 복원 명령은 세션의 폴더에서 실행되므로, `--resume`이 대화를 찾지 못할 수 있습니다. `--worktree` 옵션은 넘어가지 않습니다.
- **Claude Code가 전에 끝난 적 있는 패널(herdr).** 이런 패널에서 새 세션이 시작될 때 보낸 사이드바 이름을 herdr가 버릴 수 있습니다. 이름은 첫 턴이 끝난 뒤에 표시됩니다.
- **`--resume`이나 `--continue`로 연 세션(herdr).** ccam은 시작할 때 명령을 보내지만, herdr가 아직 Claude Code를 알아채지 못해 거부할 수 있습니다. 첫 턴이 끝날 때 다시 보냅니다. 그 전에 재시작하면 패널이 복원되지 않습니다.
- **이전 herdr.** 0.9.2 이전 herdr는 복원 명령을 무시합니다.
- **Herdr 앱이 터미널에 토큰을 주기 전에 만든 터미널.** 이런 터미널에는 레이블은 붙지만, ccam이 복원 기록에 서명할 수 없습니다. 새 터미널을 여세요.
- **복원 기록을 보내는 다른 쪽(Herdr 앱).** Claude Code나 다른 프로그램이 같은 세션에 대해 자기 복원 기록을 보내기 시작하면 가장 나중 것이 적용됩니다. ccam은 턴이 끝날 때마다 하나씩 보내므로 보통은 ccam의 기록이 남습니다.

이 내용은 herdr 0.9.5와 herdr-core 0.1.23의 문서와 소스를 기준으로 합니다. 둘 중 하나가 보고를 받는 방식을 바꿀 수도 있습니다.

## 문제와 해결 방법

### 세션을 시작하고 턴이 끝날 때마다 훅 오류가 나타납니다

플러그인이 ccam보다 새 버전이라 ccam이 아직 `ccam hook herdr`를 모르는 경우입니다(`ccam hook --help`는 내 ccam에 있는 훅을 보여 줍니다). `ccam update`를 실행하세요.

### 사이드바에 여전히 `claude`가 표시됩니다(herdr)

패널에서 `echo $HERDR_ENV`가 `1`을 출력하는지, 세션을 `ccam <name>`으로 시작했는지(그냥 `claude`는 ccam이 아닙니다), 계정이 플러그인을 불러오는지(`ccam ext`에 나옵니다) 확인하세요. Claude Code가 전에 끝난 적 있는 패널에서는 첫 턴이 끝날 때 이름이 나타납니다([제한 사항](#limits)).

### 터미널에 `ccam.account` 레이블이 없습니다(Herdr 앱)

`echo $HC_TERMINAL_ID`가 주소를 출력하는지, 세션을 + 메뉴의 Claude 탭이 아니라 `ccam <name>`으로 시작했는지, 계정이 플러그인을 불러오는지(`ccam ext`) 확인하세요. 레이블을 붙이려면 `herdr-core`나 `hc`가 Claude Code가 보는 `PATH`에 있어야 합니다. 앱 터미널에서 ssh로 들어간 셸에는 `HC_TERMINAL_ID`가 있지만 이 둘이 없을 수 있고, 그러면 ccam은 아무것도 하지 않습니다.

### 재시작한 뒤 패널이 엉뚱한 계정으로 열렸거나 아예 열리지 않았습니다(herdr)

대화에 끝난 턴이 아직 없었거나, herdr가 0.9.2보다 오래됐거나, herdr 설정에 `resume_agents_on_restore = false`가 있거나([위](#check-that-it-works)), ccam이 아직 보고하지 않은 패널을 herdr 자체의 Claude Code 연동이 다시 열었기 때문입니다([위](#leave-out-herdr-s-claude-code-integration)). 직접 이어 가려면 패널의 폴더에서 `ccam c2 --resume`을 실행하세요.

### 재시작한 뒤 터미널이 빈 셸이거나 사라졌습니다(Herdr 앱)

빈 셸이라면 대화에 끝난 턴이 아직 없었거나, 앱이 터미널에 토큰을 주기 전에 만든 터미널이거나, 세션을 ccam이 시작하지 않은 경우입니다. 터미널이 사라졌다면 유지되지 않은 터미널입니다. 다음부터는 `hc keep $HC_TERMINAL_ID`를 실행하세요([위](#get-the-conversation-back-after-a-restart)). 직접 이어 가려면 그 폴더에서 `ccam c2 --resume`을 실행하세요.

### 복원된 세션에 옵션이 빠져 있습니다

명령에는 Claude Code 프로세스를 시작할 때 준 옵션이 들어갑니다. `/add-dir` 같은 것으로 나중에 설정한 옵션은 포함되지 않습니다. 복원 명령의 제한을 어기는 명령에는 모드와 effort 수준만 남습니다. [복원으로 돌아오는 것](#what-a-restore-brings-back)을 참고하세요.

### `--pane needs herdr or the Herdr app`

Claude Code 세션이 herdr나 Herdr 앱 안에서 실행되지 않으면 `ccam agent --pane`은 이 메시지를 출력하고 코드 2로 끝납니다. 세션을 패널이나 터미널에서 시작하세요. Herdr 앱에서는 `herdr-core`나 `hc`도 `PATH`에 있어야 합니다.

### 도우미 터미널이 열린 채 남았습니다(Herdr 앱)

ccam은 실패했거나 직접 멈춘 에이전트의 터미널을 이유를 볼 수 있도록 남겨 둡니다. `hc read t5k`로 읽고, 다 보면 `hc rm t5k`로 지우세요. 에이전트가 답한 뒤나 사용량 한도에서 다른 계정으로 이어 갈 때는 ccam이 터미널을 직접 지웁니다.

### ccam이 터미널에서 에이전트를 시작하지 못했습니다(Herdr 앱)

ccam은 다음 셋 중 하나를 알립니다.

- `herdr-core could not start the agent in a Herdr terminal (…)` 또는 `the Herdr terminal did not start ccam`. 터미널에서는 아무것도 실행되지 않았습니다. ccam은 자기가 연 터미널을 지우고, `ccam agent`가 `--pane` 없이 하는 것처럼 대신 작업을 백그라운드에서 실행합니다.
- `the agent's ccam in Herdr terminal t5k failed; see it with: hc read t5k`. ccam은 터미널에서 시작됐지만 Claude Code가 실행되기 전에 실패했습니다(예: `claude`를 찾지 못한 경우). ccam은 `1`로 끝나고, 오류가 보이는 터미널을 남겨 둡니다.
- `herdr-core did not see the agent's Claude Code start in Herdr terminal t5k, so ccam stopped it`. ccam은 `1`로 끝나고, 읽을 수 있도록 터미널을 남겨 둡니다.

## ccam이 하는 일

`ccam hook herdr`는 세션을 시작할 때와 매 턴이 끝날 때 실행됩니다. 아무도 앉아 있지 않은 세션(`claude -p`, 백그라운드 세션), `ccam agent` 작업자, 서브에이전트의 턴, ccam이 시작하지 않은 세션에서는 멈춥니다.

- **herdr에서는** 이름을 위해 `herdr pane report-metadata … --display-agent "claude · c2"`를 실행하고, 대화 파일이 있고 그 계정의 것이면 복원 명령을 위해 `herdr pane report-agent-session … -- ccam run c2 --resume <id> …`도 실행합니다.
- **Herdr 앱에서는** `hc label <terminal> ccam.account=c2`를 실행하고, 같은 명령에 대한 복원 기록을 Claude Code의 터미널에 씁니다. 이 기록은 그 터미널 자체의 토큰으로 서명하므로, 앱은 그 터미널 안의 프로그램이 보낸 것만 받아들입니다.

`herdr`나 `hc`를 호출할 때마다 2초를 주고, 실패는 모두 무시하며, 훅은 아무것도 출력하지 않습니다. 그래서 프로그램이 없거나 느려도 훅 오류로 나타나지 않습니다. 훅이 정하는 것은 이름, 레이블, 복원 명령뿐입니다. 앱이 Claude Code에 대해 보여 주는 상태(working, idle, blocked)는 여전히 앱의 몫이며, ccam은 이를 보고하지 않습니다. Claude Code가 끝나면 herdr와 Herdr 앱 모두 복원 명령을 잊습니다. 매 턴 다시 보내도 문제가 없고, 거부된 보고는 이렇게 다시 시도됩니다.

## 관련 문서

- [계정 전환](/features/launch)
- [다른 계정에 작업 맡기기: herdr에서](/features/agent#in-herdr)
- [스크립트용 계정 고르기](/features/pick)
- [한도에 걸렸을 때 이어 가기](/features/next)
- [ccam 설치](/docs/install)

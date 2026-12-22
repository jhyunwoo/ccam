---
title: 스킬과 플러그인
metaTitle: Claude Code용 ccam 스킬과 플러그인
description: ccam의 Claude Code 플러그인을 설치하는 방법과, 스킬과 명령이 각각 하는 일, 쓰면 좋은 때, Claude에게 할 말을 설명합니다.
updated: 2026-12-22
order: 7
translation: machine
sourceHash: "834faec1b4ae"
---

`ccam`은 터미널에서 입력하는 명령입니다. 플러그인을 설치하면 Claude Code 안에서도 ccam을 쓸 수 있습니다. '여유 있는 계정이 어디야?', '이 작업은 내 다른 계정으로 해 줘', '여기서는 이 스킬이 왜 안 보이지?'처럼 평소 말로 물으면 됩니다. 그러면 Claude가 알맞은 `ccam` 명령을 대신 실행합니다.

플러그인은 세 가지입니다. 대부분은 첫 번째만 있으면 됩니다.

| 플러그인 | 용도 | 추가되는 것 |
| --- | --- | --- |
| `ccam` | Claude Code 안에서 계정 다루기 | `ccam` 스킬, `/ccam:usage`, `/ccam:switch`, `/ccam:ext`, `/ccam:agent-driven-development`, 사용량 한도에 걸렸을 때의 알림 |
| `ccam-agents` | 내 세션을 위해 일하는 에이전트 지켜보기 | 대화 옆 패널, `/ccam-agents` |
| `ccam-herdr` | herdr나 Herdr 앱에서 ccam 쓰기 | herdr의 사이드바와 Herdr 앱 터미널에 계정 이름 표시, 재시작해도 이어지는 대화 |

스킬은 요청이 맞을 때 Claude가 읽는 지침 모음이므로 이름을 외울 필요가 없습니다. `/`로 시작하는 것은 직접 입력합니다. 요청이 맞으면 Claude가 `/ccam:usage`, `/ccam:ext`, `/ccam:agent-driven-development`을 스스로 시작할 수도 있습니다. `/ccam:switch`는 직접 입력했을 때만 실행됩니다.

## 무엇이 필요한가요?

| 하려는 일 | 쓸 것 |
| --- | --- |
| 어느 계정에 여유가 있는지 보기 | [`/ccam:usage`](#ccam-usage-see-every-account-s-usage) 또는 Claude에게 묻기 |
| 이 대화를 다른 계정에서 이어 가기 | [`/ccam:switch`](#ccam-switch-continue-on-another-account) |
| 큰 작업의 일부를 내 다른 계정에 맡기기 | [`ccam` 스킬](#the-ccam-skill-ask-in-plain-words): '이 작업은 내 다른 계정으로 해 주세요' |
| 작성한 계획을 작업마다 리뷰하며 실행하기 | [`/ccam:agent-driven-development`](#ccam-agent-driven-development-carry-out-a-plan) |
| 한 계정에서만 스킬이나 MCP 서버가 안 보이는 이유 찾기 | [`/ccam:ext`](#ccam-ext-find-out-what-is-missing) |
| 어떤 에이전트가 어느 계정으로 실행 중인지 보기 | [`ccam-agents`](#the-ccam-agents-plugin-watch-the-agents) |
| herdr나 Herdr 앱에서 계정 구분하기 | [`ccam-herdr`](#the-ccam-herdr-plugin-names-and-restores) |

## 플러그인 설치하기

먼저 ccam 자체를 설치해야 하고([ccam 설치](/docs/install)), Claude Code가 보는 `PATH`에 `ccam`이 있어야 합니다. 아래 명령은 Claude Code 2.1.292 이상이 필요합니다. `claude update`로 최신 버전을 받을 수 있습니다.

### 1. 설치

ccam으로 Claude Code를 시작하고(예: `ccam work`) 프롬프트에 다음을 입력하세요.

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

나머지 두 개는 필요할 때만 추가하세요.

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

```text
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

셸에서도 설치할 수 있습니다. ccam은 계정 이름 뒤의 인자를 모두 Claude Code에 넘깁니다.

```sh
ccam work plugin install ccam --marketplace jhyunwoo/ccam
```

이미 열려 있던 세션은 다시 시작하기 전에는 플러그인을 불러오지 않을 수 있습니다.

### 2. 어느 계정에 설치됐는지 확인

`default` 그룹처럼 확장 기능과 `settings.json`을 그룹으로 공유하는 계정은 한 번 설치한 플러그인을 모두 불러옵니다. 누가 가지고 있는지는 `ccam ext`로 확인합니다.

```console
$ ccam ext
Plugins
             personal  work     side
  ccam@ccam  default   default  -
```

`default`는 그 그룹에서 플러그인을 받는다는 뜻이고, `account`는 계정 자신의 폴더에 있다는 뜻입니다. `-`는 플러그인이 없다는 뜻이므로, 그 계정을 시작하고(`ccam side`) 거기에도 설치하세요. `(off)`는 설치했지만 꺼져 있다는 뜻이며, 그 계정의 세션에서 `/plugin`으로 켜세요.

### 3. 업데이트와 제거

새 버전을 받으려면 `/plugin`을 입력하고 **Installed** 탭에서 플러그인을 열어 **Update now**를 고르세요. 셸에서 다음을 실행해도 됩니다.

```sh
ccam work plugin update ccam@ccam
```

플러그인은 ccam과 같은 저장소에서 오고, 새 스킬이 ccam의 새 옵션을 쓸 수도 있으므로 `ccam update`도 실행하세요.

플러그인을 제거하려면 세션에서 다음을 입력하세요. 잠시 꺼 두려면 **Installed** 탭을 쓰세요.

```text
/plugin uninstall ccam@ccam
```

업데이트한 뒤에는 세션을 다시 시작하세요. 그룹으로 플러그인을 공유하는 계정은 이 변경도 함께 공유합니다. 한 계정에서 업데이트하거나 끄거나 제거하면 모두 바뀝니다.

## ccam 스킬: 평소 말로 부탁하기

가장 자주 쓰게 될 스킬이며, 직접 부르지 않아도 됩니다. 계정, 사용량 한도, 병렬 작업을 이야기하면 Claude가 이 스킬을 읽습니다. 질문에 답하려면 어떤 `ccam` 명령을 써야 하는지, 어떤 명령은 사용자에게 맡겨야 하는지를 Claude에게 알려 주는 스킬입니다.

**이럴 때 쓰세요**

- 큰 작업을 시작하려는데 어느 계정에 여유가 있는지 알고 싶을 때
- 작업 하나가 너무 커서 이 계정의 5시간 한도를 다 쓸 것 같을 때
- 패키지 세 개의 테스트를 고치는 것처럼 서로 독립된 일이 여러 개일 때
- 대화를 본 적 없는 에이전트에게 변경 사항을 다시 봐 달라고 하고 싶을 때
- 스킬이나 MCP 서버가 한 계정에서는 되는데 다른 계정에서는 안 될 때

**이렇게 말하세요**

```text
Which of my accounts has the most room right now?
```

```text
Use my other accounts for this: review internal/api, internal/db and internal/web
separately, then give me one list of problems.
```

```text
Have an agent on another account review my uncommitted changes. It should only read.
```

한국어로 말해도 됩니다. 위 예시는 차례대로 '지금 어느 계정에 여유가 가장 많아?', '내 다른 계정으로 세 폴더를 따로 리뷰하고 문제를 한 목록으로 정리해 줘', '다른 계정의 에이전트에게 커밋하지 않은 변경을 리뷰하게 해 줘. 읽기만 해야 해'라는 뜻입니다.

두 번째와 세 번째 요청에서 Claude는 [`ccam agent`](/features/agent)로 에이전트를 시작합니다. 에이전트는 각각 내 다른 계정 중 하나로, 같은 폴더에서, 세션과 같은 권한 모드로 실행됩니다. 사용량도 그 계정에 쌓입니다. Claude는 에이전트의 답을 기다렸다가 하나로 합칩니다.

**일을 맡기기 전에**

- **에이전트가 변경할 수 있게 하기.** 에이전트는 사용자에게 권한을 물을 수 없습니다. 기본 권한 모드에서는 읽을 수만 있고, 파일을 바꾸거나 테스트를 실행하지 못할 수 있습니다. 파일을 고치거나 테스트를 돌려야 하는 일이라면 먼저 Shift+Tab을 눌러 세션을 `acceptEdits`나 `auto`로 바꾸세요. `acceptEdits`에서는 에이전트가 `permissions.allow` 규칙이 허용하는 명령만 실행합니다.
- **도울 수 있는 계정 알아 두기.** ccam은 같은 종류의 계정만 씁니다. Team이나 Enterprise 시트에서는 같은 조직의 다른 시트를, 개인 요금제에서는 내 다른 개인 요금제를 씁니다. API 키 계정은 쓰지 않습니다.
- **약관 확인하기.** 다른 시트에서 작업을 실행하면 Anthropic 약관에 어긋날 수 있습니다. 먼저 [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)를 읽어 보세요.

매번 부탁하지 않아도 Claude가 이렇게 하게 하려면 `CLAUDE.md`에 적어 두세요.

```markdown
For big tasks, hand independent parts to my other accounts with `ccam agent`.
```

**알아 두세요**

- 에이전트는 내 대화를 보지 못합니다. Claude가 에이전트에게 작업 지시를 따로 써 주므로, 원하는 것을 분명히 말할수록 결과가 좋아집니다.
- 같은 파일을 동시에 고치는 에이전트들은 서로의 변경을 덮어씁니다. 겹치지 않게 나눠서 맡기세요.
- herdr와 Herdr 앱에서는 에이전트마다 자기 패널이나 터미널이 열립니다. 거기서 에이전트의 권한 질문에 답할 수 있고, 에이전트가 지금 쓰고 있는 계정으로 실행될 수도 있습니다.
- 일을 넘기는 데도 시간과 사용량이 조금 듭니다. 작은 작업은 Claude가 직접 하게 두세요.
- 이 스킬은 로그인하거나 파일을 옮기는 명령(`ccam add`, `ccam login`, `ccam migrate` 등)을 Claude가 직접 실행하지 않고 제안만 하게 합니다. 또 Claude가 [자동 전환](/features/auto-switch)을 대신 켜지 못하게 합니다.

## /ccam:usage: 모든 계정 사용량 보기

Claude가 모든 계정의 5시간·주간 사용량을 조회해서, 여유가 가장 많은 계정, 한도에 가까운 계정, 그 한도가 언제 초기화되는지를 한두 문장으로 알려 줍니다.

**이럴 때 쓰세요.** 대화를 벗어나지 않고 빠르게 확인하고 싶을 때입니다. 긴 작업을 시작하기 전, 다른 계정에 일을 넘기기 전, 답에 한도 이야기가 나오기 시작할 때가 그렇습니다.

```text
/ccam:usage
```

**알아 두세요**

- 전체 표를 보려면 Claude Code 프롬프트에 `! ccam usage`를 입력하거나 셸에서 `ccam usage`를 실행하세요. 한도에 걸려 Claude가 요약을 쓸 수 없을 때도 이 방법은 됩니다.
- 숫자를 계속 보이게 두려면 [상태 표시줄](/features/usage#usage-in-the-status-line)에 넣으세요.

## /ccam:switch: 다른 계정에서 이어 가기

이 대화를 다른 계정에 넘깁니다. 멈춘 곳에서 대화 전체를 그대로 이어 갑니다.

**이럴 때 쓰세요**

- 이 계정이 한도에 걸렸거나 곧 걸리는데, 초기화를 기다리고 싶지 않을 때
- 엉뚱한 계정으로 대화를 시작해서 맞는 계정으로 이어 가고 싶을 때(두 계정이 대화 기록을 공유하지 않으면 원래 대화는 처음 계정에 남습니다)

```text
/ccam:switch
/ccam:switch side
```

그다음 `/exit`를 입력하고, 같은 폴더에서 다음을 실행하세요.

```sh
ccam next --continue
```

계정 이름을 주지 않으면 ccam은 순서상 다음 계정을 고릅니다. 그 계정이 거의 찼더라도 그렇습니다. 여유가 가장 많은 계정으로 가려면 대신 다음을 실행하세요.

```sh
ccam next --auto --continue
```

**알아 두세요**

- 한도에 걸린 상태에서도 됩니다. Claude에 아무것도 보내기 전에 턴을 끝내기 때문입니다.
- 사용자만 실행할 수 있습니다. Claude는 이 명령으로 스스로 계정을 바꾸지 못합니다.
- 지정한 계정이 이 대화의 조직 밖이면(예: Team 시트로 일하다 개인 요금제로 옮길 때) ccam이 먼저 묻습니다.
- `config.toml`에 `relay = true`가 있으면 Linux와 macOS에서는 ccam이 `/exit`와 두 번째 명령을 대신 처리합니다([릴레이](/features/next#relay)).
- 아주 긴 대화라면 `ccam next --continue --brief`가 요약으로 새 대화를 시작하므로, 다른 계정의 사용량이 훨씬 덜 듭니다.

플러그인은 세션이 한도에서 멈췄을 때도 알려 줍니다. 데스크톱 알림을 지원하는 터미널에서는 알림을 띄웁니다. [한도에 걸렸을 때 이어 가기](/features/next#inside-claude-code)를 참고하세요.

## /ccam:ext: 안 보이는 이유 찾기

Claude가 각 계정이 불러오는 스킬, 명령, 플러그인, MCP 서버, 훅과 그 출처를 확인합니다. 그다음 무엇이 잘못됐는지, 어떤 명령으로 고치는지 알려 줍니다.

**이럴 때 쓰세요**

- 스킬, 명령, MCP 서버가 한 계정에서는 되는데 다른 계정에서는 안 될 때
- 방금 무언가를 설치했는데 어느 계정에 들어갔는지 알고 싶을 때
- MCP 서버가 한 계정에서 다시 로그인하라고 할 때

```text
/ccam:ext
```

**알아 두세요**

- 보기만 합니다. 전체 목록은 셸에서 `ccam ext`를 실행하세요. 깨진 링크를 고치려면 `ccam doctor --fix`를, 한 계정이 따로 추가한 서버를 공유하려면 `ccam mcp import <account> <server>`를 실행하세요.
- [확장 살펴보기](/features/ext)에서 모든 열과 보고할 수 있는 모든 문제를 설명합니다.

## /ccam:agent-driven-development: 계획 실행하기

작성해 둔 구현 계획을 작업 단위로 실행하며, 내 다른 계정을 씁니다. 작업마다 에이전트 하나가 코드를 쓰고 테스트하고 커밋하면, 다른 에이전트가 리뷰합니다. 중요한 문제는 다음 작업을 시작하기 전에 고치고 다시 리뷰하며, 최대 다섯 번까지 되풀이합니다. 작은 문제와 그 뒤에도 남은 문제는 적어 두었다가, 마지막에 에이전트 하나가 브랜치 전체를 리뷰할 때 함께 봅니다.

**이럴 때 쓰세요**

- 서로 크게 얽히지 않은 작업이 여러 개 있는 계획이 있을 때
- 계정 하나의 한도로는 모자랄 만큼 작업이 길 때
- 코드를 쓴 에이전트가 아니라 다른 에이전트가 단계마다 리뷰하게 하고 싶을 때

**다른 방법을 쓰세요.** 아직 계획이 없거나(먼저 Claude에게 계획을 쓰게 하세요), 변경이 작거나, 작업이 서로 얽혀 한 번에 해야 할 때입니다. 작업마다 리뷰하면 한 대화에서 모두 하는 것보다 사용량이 더 듭니다.

**사용 방법**

1. 커밋이 하나 이상 있는 git 저장소에 계획을 파일로 준비하세요. 작업마다 `## Task 1: Add the parser` 같은 제목이 필요하며, 영어 단어 `Task`를 써야 합니다. Claude에게 부탁해도 됩니다. `Write an implementation plan to docs/plan.md, with a heading "## Task N: …" for each task.` (작업마다 Task 번호가 붙은 제목을 넣어 계획을 써 달라는 뜻입니다.)
2. 계획을 읽고 고치세요. 이후 Claude는 단계마다 묻지 않고 계획대로 진행합니다.
3. Shift+Tab을 눌러 권한 모드를 `acceptEdits`, `auto`, `bypassPermissions` 중 하나로 설정하세요. 에이전트는 세션과 같은 모드를 받으며, 기본 모드에서는 파일을 바꾸지 못할 수 있습니다. `acceptEdits`에서는 테스트와 커밋 명령에 대한 `permissions.allow` 규칙도 계정에 있어야 합니다.
4. 다음 명령으로 시작하세요.

```text
/ccam:agent-driven-development docs/plan.md
```

**알아 두세요**

- 사용자가 동의하지 않는 한 `main`이 아니라 별도의 git worktree나 브랜치에서 작업합니다.
- 되돌릴 수 없는 일, 보안에 관한 일, 자기 브랜치를 벗어나는 일(병합, 공유 브랜치로의 push 등) 앞에서는 멈추고 먼저 묻습니다. 계획이 너무 불분명해서 따를 수 없을 때도 멈춥니다. 나머지는 스스로 정합니다. 끝나면 그 결정을 나열하고, 브랜치를 어떻게 할지 묻습니다.
- 진행 상황은 저장소의 `.ccam/add/`에 기록되며 git은 이 폴더를 무시합니다. 쉬었다가 이어 가려면 같은 폴더에서 같은 명령을 다시 입력하세요.
- [`ccam` 스킬](#the-ccam-skill-ask-in-plain-words)과 마찬가지로 같은 종류의 계정만 도울 수 있고, 약관도 먼저 확인해야 합니다.
- 다른 계정에 여유가 없으면 그 단계는 세션 자신의 서브에이전트가 대신 합니다.
- superpowers 플러그인의 스킬(subagent-driven development)을 바탕으로 만들었습니다. 그 플러그인은 필요 없습니다.

## ccam-agents 플러그인: 에이전트 지켜보기

대화 옆에 패널을 열어, 이 세션을 위해 일하는 에이전트를 트리로 보여 줍니다. 내 다른 계정에서 도는 에이전트(각각 어느 계정으로 실행되는지 함께 나옵니다)와 Claude Code 자체 서브에이전트가 나오고, 각각 상태, 실행 시간, 작업이 함께 나옵니다. 상태 표시줄에는 실행 중인 수가 나옵니다.

**이럴 때 쓰세요.** 여러 에이전트에 한꺼번에 일을 맡기거나 계획을 실행하면서, Claude에게 묻지 않고 진행 상황을 보고 싶을 때입니다.

```text
/ccam-agents
```

**알아 두세요**

- 터미널 너비가 144열 이상이면 첫 에이전트가 시작될 때 패널이 저절로 열립니다. 명령으로는 어떤 너비에서도 열 수 있습니다.
- mods를 지원하는 Claude Code 버전이 필요합니다. 없으면 `ccam agent --list`가 다른 계정에서 실행한 에이전트를 출력합니다.
- [에이전트 패널](/docs/install#agents-pane)에서 기호를 설명합니다.

## ccam-herdr 플러그인: 이름 표시와 복원

herdr나 Herdr 앱에서 세션 여러 개를 나란히 실행하는 사람을 위한 플러그인입니다. herdr의 사이드바에는 세션마다 어느 계정으로 실행 중인지 나옵니다. Herdr 앱은 계정을 터미널의 라벨로 가지고 있으며 `hc get $HC_TERMINAL_ID`로 볼 수 있습니다. Herdr 앱의 사이드바에는 나오지 않습니다. 재시작한 뒤에는 턴을 한 번 이상 마친 세션이 같은 계정, 같은 대화로 돌아옵니다(Windows의 Herdr 앱에서는 돌아오지 않습니다).

**이럴 때 쓰세요.** herdr나 Herdr 앱에서 계정 여러 개를 한꺼번에 열어 둘 때입니다. 이 둘 밖에서는 아무 일도 하지 않습니다.

입력할 명령은 없습니다. 다음에 `ccam <name>`으로 시작하는 세션부터 작동합니다. 필요한 버전과 작동 확인 방법은 [ccam으로 herdr와 Herdr 앱 쓰기](/guides/herdr)에 있습니다.

## 상황별로 쓰기

**큰 작업 전에.** `/ccam:usage`를 입력하세요. 이 계정이 거의 찼다면 다른 계정에서 작업을 시작하거나(`ccam side`), Claude에게 일을 내 다른 계정에 나눠 맡기라고 하세요.

**작업 중에 한도에 걸렸을 때.** `/ccam:switch`를 입력하고, `/exit`를 입력한 다음 `ccam next --auto --continue`를 실행하세요. 이 과정을 ccam이 모두 대신하게 하려면 먼저 Anthropic 약관의 내용을 포함해 [자동 전환](/features/auto-switch)을 읽어 보세요.

**하루 종일 걸리는 기능을 만들 때.** Claude에게 계획을 쓰게 하고, 읽어 본 뒤 `/ccam:agent-driven-development`을 실행하세요. `ccam-agents`를 설치했다면 패널에서 진행 상황을 볼 수 있습니다.

**한 계정에만 있는 새 MCP 서버.** `/ccam:ext`를 입력하고, Claude가 알려 주는 명령을 실행하세요.

## 스킬이 반응하지 않을 때

1. `/`를 입력하고 목록에서 `ccam:`을 찾아보세요. 아무것도 없으면 플러그인을 불러오지 않은 것입니다. 셸에서 `ccam ext`를 실행해 `Plugins` 부분을 확인하세요.
2. 세션을 다시 시작하세요. 세션이 열려 있는 동안 설치하거나 업데이트한 플러그인은 아직 불러오지 않았을 수 있습니다.
3. Claude Code 프롬프트에 `! ccam version`을 입력하세요. 명령을 찾을 수 없다고 나오면 ccam 폴더를 `PATH`에 추가하고([ccam 설치](/docs/install)) Claude Code를 다시 시작하세요.
4. 내 다른 계정이 하길 바랐는데 Claude가 직접 하면, `ccam agent`를 쓰라고 이름을 직접 말하세요. `/ccam:ccam`을 입력해 Claude가 스킬을 읽게 할 수도 있습니다.
5. `ccam doctor`를 실행하세요. 깨진 링크, 로그인, 플러그인 경로를 찾아 줍니다.

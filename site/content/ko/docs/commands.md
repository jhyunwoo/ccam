---
title: 명령어 레퍼런스
metaTitle: ccam 명령어 레퍼런스
description: "ccam add와 ccam <name>부터 ccam usage, ccam next, ccam doctor까지 ccam의 모든 명령과 옵션을 정리했습니다."
updated: 2026-12-30
order: 5
translation: machine
sourceHash: "ca733840b25d"
---

명령이 실제로 무엇을 할지 실행하지 않고 보려면 명령 앞에 `--dry-run`을 붙이세요. 예를 들면 `ccam --dry-run work`입니다. Claude Code를 시작하는 명령(`ccam <name>`, `ccam run`, `ccam next`, `ccam agent`, `ccam attach`, `ccam ccusage`)과 `group`, `migrate`, `folder`, `shortcut`, `pick`, `config`, `update`, `uninstall`, `doctor --fix`에서 동작합니다. `list`, `usage`, `share`, `ext`처럼 읽기만 하는 명령은 받아들이지만 어차피 아무것도 바꾸지 않습니다. 나머지 명령은 `group rename`을 포함해 실행하지 않고 거부합니다.

<!-- commands -->

## 계정 추가와 삭제

- `ccam add`는 이름, 로그인, 그룹, 단축 명령을 차례로 묻는 마법사를 엽니다.
- `ccam add work --group default --group team`은 마법사 없이 `work`를 추가하고 두 그룹에 넣습니다.
- `ccam add side --shortcut ccside`는 `side`를 시작하는 `ccside` 명령도 함께 만듭니다.
- `ccam add ci --no-login`은 로그인하지 않고 `ci`를 만듭니다. 나중에 `ccam login ci`로 로그인합니다.
- `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY`는 Claude 로그인 대신 API 키를 쓰는 계정을 추가합니다. 키는 실행할 때마다 읽고 저장하지 않습니다([API 키 계정](/features/api)).
- `ccam add ci --token-from env:CLAUDE_TOKEN_CI`는 `claude setup-token`이 만든 토큰으로 로그인하는 계정을 추가합니다. 토큰도 같은 방식으로 실행할 때마다 읽습니다([setup-token 계정](/features/api#setup-token-accounts)).
- `ccam login --expired`는 로그인이 더는 동작하지 않는 계정에 차례로 로그인합니다. Claude Code가 로그인을 지운 계정도 포함합니다.
- `ccam logout side`는 `side`를 로그아웃하며, MCP 로그인도 함께 사라지는 경우에는 먼저 묻습니다.
- `ccam rename work job`은 `work`의 이름을 `job`으로 바꿉니다. macOS에서는 키체인이 폴더 경로로 로그인을 보관하므로 폴더 이름은 그대로 둡니다.
- `ccam remove side`는 확인을 받은 뒤 계정을 지웁니다. ccam이 만든 계정(`ccam import`로 등록한 계정이 아닌 것)은 다른 계정이 같은 로그인을 갖고 있지 않은 한 로그아웃하고, 폴더를 `~/.local/share/ccam/trash`로 옮깁니다. 가져온 계정을 삭제하면 그룹에서 빼고, 공유하던 항목은 사본을 폴더에 남깁니다.
- `ccam import ~/.claude-old --name old`는 이미 있는 폴더를 제자리에 둔 채 `old`로 등록합니다. ccam은 로그인 정보를 절대 옮기거나 복사하지 않습니다.

폴더를 지정하지 않은 `ccam import`는 `~/.claude`와 `~/.claude-*`를 찾아 하나씩 묻습니다. 실패한 폴더는 `Skipped <path>: <reason>`로 알리고 나머지는 등록합니다. 폴더 이름이 이미 쓰이는 이름이면 `ccam import <folder> --name <name>`으로 그 폴더만 따로 가져오세요.

`ccam rename`, `ccam remove`, `ccam group` 명령은 어떤 방식으로 시작했든(백그라운드 세션 포함) Claude Code가 그 계정으로 실행 중이면 계정을 바꾸지 않고 거부합니다. 먼저 세션을 끝내세요. 끝나지 않은 그룹 변경이 있을 때도 ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``와 함께 거부합니다.

`ccam list --json`은 계정마다 번호, 단축 명령, 이메일, 폴더를 출력합니다. `groups` 배열에는 계정이 속한 그룹이, `share` 객체에는 각 항목(`mcp`, `settings`, `memory`, `extensions`, `history`)이 어느 그룹에서 오는지, 또는 `local`인지가 들어 있습니다.

## Claude Code 시작하기

`ccam <name|number> [arguments]`는 그 계정으로 Claude Code를 시작합니다. ccam은 이름 뒤의 인자를 읽지 않고 같은 순서로 `claude`에 넘기며, 표준 입력, 종료 코드, 시그널은 `claude`를 직접 실행할 때와 똑같이 동작합니다. 이름 뒤의 `--`는 써도 되고 안 써도 됩니다.

`ccam -p "summarise"`처럼 계정 이름 없이 인자만 붙여 `ccam`을 실행하면 현재 폴더에 정한 계정을, 없으면 기본 계정을 씁니다.

- `ccam folder work ~/code/company`는 `~/code/company`와 그 아래 모든 폴더에서 `work`를 쓰게 합니다.
- `ccam folder`는 계정을 정한 폴더 목록과 현재 폴더에서 쓰는 계정을 보여 줍니다.
- `ccam folder --remove ~/code/company`는 그 폴더의 항목을 지웁니다.
- `ccam use work`는 `work`를 기본 계정으로 정합니다.

`ccam --fallback work -p "fix the tests"`처럼 계정 이름 앞에 쓰는 `--fallback`은 `-p`/`--print` 실행용입니다. 계정이 사용량 한도에 걸리면 여유가 가장 많은 로그인된 계정으로 같은 명령을 다시 실행하고, 끝까지 실행된 쪽의 출력만 내보냅니다. [폴더별 계정](/features/folder)과 [한도에서 다시 실행](/features/next#run-again-at-the-limit)을 참고하세요.

`ccam --no-auto-switch work`처럼 계정 이름 앞에 `--no-auto-switch`를 주면, `auto_switch = true`가 다른 세션을 옮기는 동안에도 그 세션은 사용량 한도에서 자기 계정에 남습니다. [세션 하나를 한 계정에 그대로 두기](/features/auto-switch#keep-one-session-on-its-account)를 참고하세요.

`ccwork` 같은 단축 명령도 같은 방식으로 계정을 시작합니다. `ccwork --resume`은 `ccam work --resume`과 같습니다. 아래 [단축 명령](/docs/commands#shortcuts)을 참고하세요.

## 단축 명령

- `ccam shortcut work ccwork`는 `work`에 `ccwork` 단축 명령을 만들거나, 이미 있는 단축 명령의 이름을 바꿉니다.
- `ccam shortcut work`는 단축 명령을 보여 줍니다.
- `ccam shortcut work --remove`는 단축 명령을 지웁니다.

단축 명령은 한 계정으로 Claude Code를 시작하는, 이름을 직접 정한 명령입니다. `ccam work`처럼 모든 인자를 그대로 Claude Code에 넘기므로 `ccwork --resume`과 `ccwork -p "hi"`가 기대한 대로 동작합니다. 단축 명령은 `~/.local/bin`에 있는 ccam 링크입니다.

단축 명령은 꼭 만들 필요는 없습니다. `ccam add` 마법사가 만들지 묻고, `ccam add <name> --shortcut <command>`는 묻지 않고 만들며, `ccam list`는 계정마다 단축 명령을, 없으면 `-`를 보여 줍니다.

이름에는 a-z, 0-9, `.`, `-`, `_`를 씁니다. ccam 명령 이름, 다른 계정의 단축 명령, `PATH`에 있는 다른 프로그램 이름은 쓸 수 없고, 직접 만든 ccam 사본이나 링크처럼 ccam이 만들지 않은 `~/.local/bin`의 파일과 겹쳐도 안 됩니다. `config.toml`에서 단축 명령을 손으로 고쳐 이 규칙을 어기거나, `claude`나 `ccam`으로 정하거나, 두 계정에 같은 이름을 주면 그 계정을 짚으며 `config.toml`을 불러오지 못합니다.

`ccam rename`은 단축 명령 이름을 그대로 두고, `ccam remove`는 계정과 함께 단축 명령을 지웁니다. `ccam shims install`은 ccam을 옮긴 뒤처럼 모든 계정의 링크를 다시 만듭니다. 한 단축 명령 자리에 다른 파일이 있어도 나머지는 계속 만듭니다.

## 사용량과 전환

- `ccam usage`(또는 `ccam u`)는 모든 계정의 5시간 사용량과 주간 사용량을 보여 줍니다. `--watch`는 60초마다 다시 그리고, `--json`은 스크립트용으로 출력하며, `--source claude`는 Claude Code가 조회하게 하므로 ccam이 토큰을 보내지 않습니다. `--usable-first`는 여유 있는 계정을 앞에 놓습니다.
- `ccam usage import`는 다른 컴퓨터에서 잰 사용량을 가져옵니다([다른 컴퓨터의 사용량](/features/usage#usage-from-another-computer)).
- `ccam tokens`는 최근 24시간 동안 계정별, 프롬프트별로 보내고 받은 토큰 수를 세고, API 가격으로 얼마인지도 계산합니다([`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)).
- `ccam next --continue`는 이 폴더의 마지막 대화를 다음 계정에서 이어 가고, `--brief`를 주면 이전 대화의 요약에서 새 대화를 시작합니다.
- `ccam next --auto`는 여유가 가장 많은 계정으로 시작합니다. `--max-usage 80`은 사용량이 80%보다 낮은 계정을 먼저 고르고, `--wait`는 여유 있는 계정이 없으면 초기화를 기다립니다.
- `ccam next -c --auto --dsp`는 두 가지를 함께 하면서 Claude Code를 `--dangerously-skip-permissions`로 시작합니다.
- `ccam pick`은 스크립트에 쓸 수 있도록 여유가 가장 많은 계정을 출력하고, `ccam "$(ccam pick)" -p "…"`는 그 계정으로 작업을 시작합니다.
- `ccam agent "…"`는 서브에이전트처럼 다른 계정으로 작업을 실행하고, `ccam agent --resume <id> "…"`는 그 에이전트에 후속 작업을 줍니다.
- `ccam agents`는 모든 계정의 백그라운드 세션을 보여 주고, `ccam attach 49ec0028`은 그중 하나를 ID나 이름으로 골라 그 세션을 시작한 계정으로 엽니다.
- `ccam ccusage claude daily`는 ccusage로 모든 계정의 Claude Code 토큰과 비용을 보고하고, `ccam ccusage -a work blocks --active`는 한 계정의 지금 5시간 구간을 보여 줍니다.

**Team·Enterprise 시트.** 자동 계정 선택(`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, 대시보드의 `n`, 그리고 켜 두었을 때의 [`auto_switch`](/features/auto-switch))은 같은 Claude Team이나 Enterprise 조직의 시트 사이에서도 계정을 바꾸며, 이는 Anthropic의 약관 위반일 수 있습니다. 이 기능에 기대기 전에 [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)를 읽고 소속 조직과 Anthropic에 확인하세요.

- `next --auto`, `--fallback`, `ccam pick`, `ccam agent`는 같은 방식으로 고릅니다([계정 선택 방식](/docs/account-selection)). `auto_max_usage`(`config.toml`, 기본값 100) 아래인 계정을 먼저 보고, `auto_strategy`(`headroom`, `expiring`, `expiring-weekly`, `balance`. 대시보드의 Settings 탭에서 정함)로 고르며, `--model` 주간 한도도 따집니다. 100%인 계정(Claude Code가 가득 찼다고 알린 한도는 초기화 전까지 100%)과 API 키 로그인은 고르지 않으며, 출발한 계정의 조직 안에서만 고릅니다(더 넓히려면 `--cross-org`나 `cross_org = true`). `use_priority = true`이면 `priority` 번호가 가장 낮으면서 아직 여유가 있는 계정부터 봅니다([우선순위](/docs/account-selection#priority)).
- `--wait`의 값은 `=` 뒤에 씁니다(`--wait=2h`). 띄어 쓰면 안내와 함께 거부합니다. 고를 계정이 없으면 코드 75로 끝나며, `--wait`을 주면 첫 계정이 초기화될 때까지 기다립니다.
- `ccam next --continue`는 대화 기록을 공유하지 않는 계정 사이에서도 대화를 넘깁니다. 이때 Claude Code가 대화를 새 계정에 복사합니다. `--brief`를 주면 새 계정은 대신 새 대화를 시작하며, ccam이 모델 없이 직접 쓴 이전 대화의 요약에서 출발합니다([`--brief`](/features/next#brief)).
- `ccam <name>`과 달리 `ccam next`는 자기 옵션을 직접 읽으므로 Claude Code의 옵션은 `--` 뒤에 씁니다. 없으면 `unknown flag`로 멈춥니다.
- `ccam agent`는 자신을 부른 계정이 아닌 다른 계정으로, 부른 세션의 권한 모드와 effort를 그대로 써서 이 폴더에서 `claude -p`로 작업을 실행하고 Claude의 마지막 답을 출력합니다. 그 계정이 한도에 걸리면 다른 계정에서 대화를 이어 갑니다([다른 계정에 작업 맡기기](/features/agent)). herdr나 Herdr 앱 안에서 `--pane`을 주면 대신 새 패널이나 터미널에서 대화형 Claude Code로 작업을 실행하며, 부른 계정도 쓸 수 있습니다([herdr에서](/features/agent#in-herdr)).
- Claude Code 안에서는 플러그인의 `/ccam:switch [account]`로 대화를 넘기며, 플러그인의 훅이 실행하는 것은 `ccam hook`입니다.
- `config.toml`에 `auto_switch = true`를 두면(Linux와 macOS, 기본값 꺼짐), 한도 훅이 ccam으로 시작한 대화형 세션을 끝내고 여유 있는 다른 계정에서 이어 갑니다. 다만 같은 종류의 계정, 즉 같은 조직의 다른 시트나 다른 개인 요금제로만 옮깁니다([`auto_switch`](/features/auto-switch)).

[한도에 걸렸을 때 이어 가기](/features/next), [스크립트용 계정 고르기](/features/pick), [다른 계정에 작업 맡기기](/features/agent), [모든 계정의 백그라운드 세션](/features/agents)도 참고하세요.

## 설정

- `ccam config`는 모든 설정과 그 값을 보여 주고, `ccam config --help`는 설정마다 설명합니다.
- `ccam config set auto_max_usage 80`은 값을 검사한 뒤 설정을 바꿉니다.
- `ccam config set work.auto false`는 `work`를 자동 선택에서 뺍니다. `ccam work`로는 여전히 시작할 수 있습니다.
- `ccam config set work.slot 1`은 `work`의 번호를 바꿉니다. 이미 쓰는 번호이면 서로 맞바꿉니다.
- `ccam config unset auto_max_usage`는 설정을 기본값으로 되돌립니다.

계정 하나의 설정은 `<account>.<setting>` 형태로 씁니다. `auto`, `max_usage`, `priority`, `slot`이 있습니다. `ccam config get <setting>`은 스크립트에서 쓰도록 값 하나를 출력하고, `ccam config path`는 `config.toml`의 위치를 출력합니다. 자동 선택 설정이 하는 일은 [계정 선택 방식](/docs/account-selection#settings)에 있습니다.

## 메뉴 막대와 Claude Desktop

- `ccam menubar install`은 [SwiftBar](https://github.com/swiftbar/SwiftBar)(`brew install swiftbar`)로 모든 계정의 사용량을 macOS 메뉴 막대에 띄웁니다. 메뉴에서는 계정으로 Claude Code를 열고, 기본 계정을 정하고, 계정의 자동 선택을 끄고 켤 수도 있습니다. `ccam menubar uninstall`은 이를 제거합니다.
- `ccam desktop work`는 평소 쓰는 창, 다른 계정의 창과 별도로 `work`용 Claude Desktop 창을 엽니다. `ccam desktop`은 창 목록을 보여 주고, `ccam desktop work --delete`는 창 하나의 폴더를 삭제합니다.

`ccam desktop`은 실험 기능이며 macOS와 Windows에서 동작합니다. 각 창은 설치된 앱을 `--user-data-dir`로 지정한 자체 데이터 폴더에서 시작한 것입니다. Anthropic은 Claude Desktop의 이 옵션을 문서로 밝히지 않았으므로 이후 버전에서 받아들이지 않을 수 있습니다. 창마다 한 번씩 로그인하세요. ccam은 로그인을 복사하지 않고, 어떤 계정으로 로그인하는지도 확인하지 않습니다. 평소 쓰는 Claude Desktop과 그 데이터는 읽거나 바꾸지 않습니다. Windows에서는 앱을 사용자별로 설치해야 하며, 닫은 창은 **File**, **Exit**를 차례로 고를 때까지 계속 실행됩니다.

## 공유

- `ccam group`은 그룹 목록과 각 그룹이 공유하는 항목, 속한 계정을 보여 줍니다.
- `ccam group add team --items history --members work,side`는 `work`와 `side`가 대화 기록을 공유하는 `team` 그룹을 만듭니다.
- `ccam group set default --add history`는 `default`의 모든 계정이 대화 기록을 공유하기 시작하게 합니다.
- `ccam group join team personal`은 `personal`을 `team`에 넣습니다.
- `ccam group leave team side --fresh`는 `side`를 `team`에서 빼며, `--fresh`를 주었으므로 그룹 항목의 사본 없이 시작합니다.
- `ccam share work`는 `work`가 무엇을 어느 그룹으로 공유하는지 보여 줍니다.

그룹은 항목을 계정끼리 공유합니다. 한 계정이 여러 그룹에 속할 수 있지만, 항목 하나는 한 그룹에서만 가져옵니다. [계정 간 공유](/features/share)를 참고하세요.

## 기존 설정 복사하기

- `ccam migrate`는 `~/.claude`를 `default` 그룹으로 복사합니다.
- `ccam --dry-run migrate`는 계획만 보여 주고 아무것도 복사하지 않습니다.
- `ccam migrate ~/.claude-work --group work --settings --mcp`는 `~/.claude-work`의 `settings.json`과 MCP 서버만 `work` 그룹으로 복사합니다.
- `ccam migrate --history --yes`는 묻지 않고 대화 기록만 복사합니다.

`ccam migrate`는 Claude Code 폴더의 `settings.json`, `CLAUDE.md`, 확장 기능, 사용자 MCP 서버를 그룹에 복사하므로, 그 항목을 공유하는 모든 계정이 같은 설정을 받습니다. 원본 폴더는 읽기만 합니다.

- `--settings`, `--memory`, `--extensions`, `--mcp`, `--history`는 지정한 항목만 복사합니다. 하나도 주지 않으면 터미널에서는 대화 기록을 뺀 모든 항목이 선택된 체크리스트로 고르고, 터미널이 아니면 대화 기록을 뺀 모든 항목을 복사합니다.
- `--mcp`는 `~/.claude`가 비어 있거나 없어도 `~/.claude.json`에 서버가 있으면 동작합니다.
- `-g`나 `--group`으로 그룹을 고릅니다.
- `-y`나 `--yes`는 묻지 않고 복사하며, 파일 내용이 다르면 그룹의 사본을 유지합니다.

MCP 로그인은 복사하지 않습니다. 복사한 로그인은 다른 보유자를 로그아웃시키기 때문입니다. 대신 계획에 `/mcp`로 직접 로그인해야 하는 계정을 알려 줍니다. [기존 설정 복사하기](/features/migrate)를 참고하세요.

## MCP 서버

- `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code`는 명령을 실행하는 서버를 그룹의 모든 계정에 추가합니다.
- `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"`은 요청마다 헤더를 보내는 원격 서버를 추가합니다.
- `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'`는 `claude mcp add-json`이 받는 JSON으로 서버를 추가합니다.
- `ccam mcp list`는 모든 그룹의 서버와, 한 계정에만 있는 서버를 보여 줍니다.
- `ccam mcp import work gh`는 `work`에만 있는 `gh` 서버를 그 계정의 그룹으로 옮깁니다.
- `ccam mcp remove fs`는 그룹에서 서버를 지웁니다.

`ccam mcp import <account>`는 그 계정에만 있는 서버를 그룹으로 옮깁니다. 폴더 하나에서만 쓰던 서버(일반 `claude mcp add`)도 포함되며, 옮긴 뒤에는 모든 폴더에서 불러옵니다. 그룹이 이미 같은 이름을 다른 정의로 쓰고 있는 서버는 건너뛰며, `--force`를 주면 그룹의 사본을 백업한 뒤 바꿉니다.

## 유지 관리

- `ccam doctor`는 ccam 설정을 점검하고 아무것도 바꾸지 않으며, `ccam doctor --fix`는 안전하게 고칠 수 있는 것을 백업과 함께 복구합니다([점검과 복구](/features/doctor)).
- `ccam statusline install`은 Claude Code의 상태 표시줄에 계정 이름과 사용량을 띄웁니다.
- `ccam ext`는 모든 계정의 스킬, 명령, MCP 서버, 훅과, 이들을 불러오지 못하게 하는 문제를 보여 줍니다.
- `ccam shims install`은 단축 명령 링크를 다시 만듭니다.
- `ccam update`는 최신 ccam 릴리스를 설치하고, `ccam update --check`는 더 새 릴리스가 있는지만 알려 줍니다.
- `ccam uninstall`은 모든 계정, ccam 폴더, ccam 자신을 지웁니다.
- `ccam version`, `ccam -v`, `ccam --version`은 버전을 출력합니다.
- `ccam completion bash`는 bash용 자동 완성 스크립트를 출력하며, `zsh`, `fish`, `powershell`도 같은 방식으로 씁니다.

`ccam update`는 ccam을 교체하기 전에 릴리스의 SHA-256 체크섬을 확인하며, `--version v0.2.0`처럼 특정 릴리스를 설치할 수도 있습니다. `.deb` 패키지로 설치한 ccam은 apt로 업데이트합니다. [업데이트](/docs/install#update)를 참고하세요.

`ccam uninstall`은 지울 것을 보여 주고 먼저 묻습니다. 모든 계정을 `ccam remove`처럼 지우고, 단축 명령, ccam 폴더, `ccam` 명령을 지웁니다. 가져온 폴더는 제자리에 남습니다. [제거](/docs/install#uninstall)를 참고하세요.

## 파일

| 경로 | 내용 |
| --- | --- |
| `~/.config/ccam/config.toml` | 계정, 그룹, 설정(`theme`, `usage_source`, `relay`, `auto_switch`, `cross_org` …). 설정은 첫 `[[group]]`, `[[profile]]`, `[[folder]]`보다 앞, 맨 위에 둡니다. 표 아래에 둔 설정은 그 표에 속하게 되므로 ccam이 실행할 때마다, 그리고 `ccam doctor`에서 경고하며, 설정을 저장하는 명령은 옮길 때까지 거부합니다. ccam이 파일을 저장할 때 설정, 표, 계정의 위와 뒤에 있는 주석은 남깁니다. 이름을 바꾼 계정이나 그룹의 주석도 남깁니다. 삭제한 계정의 주석과 여러 줄에 걸친 값 안의 주석은 사라집니다 |
| `~/.local/share/ccam/profiles/<name>/` | 계정마다의 `CLAUDE_CONFIG_DIR` |
| `~/.local/share/ccam/desktop/<name>/` | 계정마다 Claude Desktop 창의 데이터 폴더 |
| `~/.local/share/ccam/groups/<group>/` | 공유하는 설정, MCP 서버, 확장 기능, 대화 기록 |
| `~/.local/state/ccam/` | 사용량 캐시, 한도 기록, 잠금, 메모 등의 상태(표 아래 목록 참고) |
| `~/.local/bin/<shortcut>` | `ccwork` 같은 단축 명령. ccam을 가리키는 링크입니다 |

상태 폴더에는 다음이 들어 있습니다.

- 사용량 캐시와 한도 기록(`usage/<name>.json`, `usage/<name>.limit.json`)
- 마지막 사용 시각
- 세션 표시와 잠금(`locks/`)
- ccam이 만든 단축 명령 목록(`shortcuts.json`)
- 끝나지 않은 그룹 변경(`group-change.json`)
- ccam이 마지막으로 확인했을 때 `~/.claude`와 `~/.claude.json`에 있던 내용(`claude-home.json`). 대시보드는 그 뒤에 바뀐 것만 제안합니다
- `/ccam:switch`와 한도 훅이 남긴 메모(`handoff/<account>/<session>.json`)
- `ccam pick`, `ccam agent`, `auto_switch`가 각 계정을 마지막으로 고른 시각(`picks/<name>`. 고른 시각은 2분 동안 유효)
- 대화가 다른 계정으로 옮겨 간 시각과 옮겨 간 계정, 180일 동안 보관(`moves/<session id>`)
- 대시보드의 [Tokens 탭](/features/dashboard#the-tokens-tab)이 보여 주는 시간별 토큰 수(`token-hours.json`)
- 7일 동안 보관하는 `--brief`의 요약(`brief/<session>.md`)
- 30일 동안 보관하는 `ccam agent`의 대화 기록(`agent/<session id>.json`)

`XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME`을 설정하면 이 폴더들의 위치가 바뀝니다. Windows에서는 `~`가 `%USERPROFILE%`이고, 단축 명령은 `<shortcut>.exe`입니다.

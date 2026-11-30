---
title: 계정 간 공유
description: "ccam 그룹은 MCP 서버, settings.json, CLAUDE.md, 확장 기능, 대화 기록을 Claude Code 계정끼리 공유합니다. 로그인 정보는 계정마다 따로 둡니다."
updated: 2026-11-29
order: 7
translation: reviewed
sourceHash: "737df85c56b7"
---

로그인 정보는 계정마다 따로 둡니다. 그 밖의 것은 **그룹**으로 공유할 수 있습니다. 그룹은 공유할 항목과 참여할 계정을 정하고, ccam은 그 계정들의 해당 파일을 `~/.local/share/ccam/groups/<group>/` 폴더 하나로 링크합니다. 그래서 한 계정에서 바꾼 내용이 모든 계정에 그대로 반영됩니다.

## 공유할 수 있는 항목

| 항목 | 공유하는 것 |
| --- | --- |
| `mcp` | MCP 서버. 그룹의 `mcp.json`을 Claude Code 시작 때 넘깁니다([공유 MCP 서버](/features/mcp)) |
| `settings` | `settings.json`: 권한, 훅, 모델, 상태 표시줄 |
| `memory` | 전역 `CLAUDE.md` |
| `extensions` | `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/`, `rules/` |
| `history` | 대화 기록: `projects/`와 `history.jsonl`. 다른 계정에서 대화를 이어 갈 수 있습니다 |

첫 계정이 `default` 그룹을 만들며, 이 그룹은 대화 기록을 뺀 모든 항목을 공유합니다. 따로 정하지 않으면 이후 계정도 이 그룹에 들어갑니다. 계정이 속한 어느 그룹도 공유하지 않는 항목은 계정 폴더에 따로 남습니다.

로그인 파일인 `.credentials.json`과 `.claude.json`은 절대 공유하지 않습니다. ccam은 정해진 목록에 있는 경로만 링크하는데, 이 두 파일은 목록에 없습니다.

## 그룹

가장 흔한 변경은 한 계정에서 하던 대화를 다른 계정에서 이어 갈 수 있게 하는 것입니다. 그룹에 대화 기록을 추가하면 됩니다.

```sh
ccam group set default --add history
```

이제 `default`의 모든 계정이 대화 기록 하나를 함께 씁니다. 한 계정이 여러 그룹에 속할 수 있지만, 항목 하나는 한 그룹에서만 가져옵니다. 예를 들어 `work`와 `side`만 대화 기록을 공유하고 다른 계정은 빼려면, `default`에는 대화 기록을 넣지 않고 두 계정만의 그룹을 따로 만드세요. 이 구성을 `config.toml`로 쓰면 다음과 같습니다.

```toml
[[group]]
name = 'default'
items = ['mcp', 'settings', 'memory', 'extensions']
members = ['personal', 'work', 'side']

[[group]]
name = 'team'
items = ['history']
members = ['work', 'side']
```

`ccam share work`는 계정이 무엇을 어느 그룹으로 공유하는지 보여 줍니다. [대시보드](/features/dashboard)의 **Groups** 탭에서도 같은 변경을 할 수 있고, 계정에서 `s`를 누르면 그 계정의 그룹을 고를 수 있습니다.

## 사용법

계정은 이름이나 번호로, 항목은 `mcp`, `settings`, `memory`, `extensions`, `history`를 쉼표로 구분한 목록으로 줍니다. 계정을 추가할 때는 `ccam add --group <group>`(여러 번 가능)이나 `--no-group`으로 그룹을 정합니다([계정 추가](/features/accounts)).

### 그룹 확인하기

```sh
ccam group
ccam group show default
ccam share work
```

`ccam group`(또는 `ccam group list`)은 그룹 목록과 각 그룹이 공유하는 항목, 속한 계정을 보여 줍니다. `ccam group show default`는 여기에 그룹의 폴더와 MCP 서버를 더해 보여 줍니다. `ccam share work`는 반대쪽에서 봅니다. 계정 하나가 무엇을 어느 그룹으로 공유하는지 보여 줍니다.

```console
$ ccam group
Group    Shares                          Accounts
default  mcp settings memory extensions  personal, work, side
team     history                         work, side

$ ccam share work
Sharing for work
  mcp         MCP servers                        group default
  settings    settings.json                      group default
  memory      global CLAUDE.md                   group default
  extensions  agents, commands, skills, plugins  group default
  history     conversation history               group team
Groups: default, team. Change them with `ccam group`.
```

### 그룹 만들기

```sh
ccam group add team --items history --members work,side
```

`ccam group add`는 `--items`로 준 항목을 `--members`로 준 계정끼리 공유하는 그룹을 만듭니다. `--members`는 빼고 나중에 `ccam group join`으로 계정을 넣어도 됩니다. ccam은 계정들이 가진 그 항목의 복사본을 그룹 폴더로 옮깁니다. 첫 복사본이 폴더를 채우고 나머지는 그 안에 합치며, 내용이 다른 파일은 계정의 백업에 남깁니다([계정이 공유를 시작할 때](#when-an-account-starts-sharing)). `--from <account>`로 누구의 복사본을 먼저 넣을지 정합니다. 없으면 기본 계정이 먼저이고, 그다음은 번호순입니다.

### 그룹이 공유하는 항목 바꾸기

```sh
ccam group set default --add history
ccam group set default --remove history --fresh
ccam group set team --items history,memory --from work
```

`--add`는 그룹의 모든 계정이 그 항목을 공유하기 시작하게 하고, `--remove`는 공유를 멈추게 하며, 둘을 함께 써도 됩니다. `--items`는 그 대신 목록 전체를 정하므로 앞의 두 옵션과 함께 쓸 수 없습니다. 항목 공유를 멈추는 계정은 그룹 내용의 복사본을 받고, `--fresh`를 주면 복사본 없이 시작합니다(가져온 폴더는 그래도 복사본을 받습니다). `--from`은 `ccam group add`에서와 같습니다.

### 계정 넣고 빼기

```sh
ccam group join team personal
ccam group join team personal --replace
ccam group leave team side
```

`ccam group join team personal`은 `personal`을 `team`에 넣어 그룹의 항목을 공유하게 합니다. 그 항목 중 하나를 이미 다른 그룹에서 가져오는 계정은 거부하며, `--replace`를 주면 먼저 그 그룹에서 뺍니다. `ccam group leave team side`는 `side`를 그룹에서 빼며, 이 계정은 MCP 서버를 포함해 그룹 항목의 복사본을 받습니다. `--fresh`를 주면 복사본 없이 시작합니다([계정이 공유를 멈출 때](#when-an-account-stops-sharing)). 두 명령 모두 계정을 여러 개 한꺼번에 받습니다.

### 그룹 이름 바꾸기와 삭제

```sh
ccam group rename team pair
ccam group remove pair --leave
```

`ccam group rename team pair`는 설정에서만 그룹 이름을 바꾸므로 아무것도 옮기지 않습니다. `ccam group remove pair --leave`는 그룹의 계정을 빼면서 각 계정에 항목의 복사본을 주고, 그다음 그룹을 지웁니다. `--leave`가 없으면 아직 계정이 있는 그룹은 거부합니다([자세히](#renaming-removing-and-the-old-format)).

### 계획, 확인, 미리 보기

```sh
ccam --dry-run group set default --add history
```

데이터를 옮기는 명령은 모두 계획을 먼저 출력하고, 그룹의 것과 내용이 다른 파일마다 어떻게 할지 묻고, 무엇이든 바꾸기 전에 `Proceed? [y/N]`으로 확인을 받습니다.

```console
$ ccam group set default --add history
Plan (paths in /home/me/.local/share/ccam):
personal: +history (group default)
  move     projects, history.jsonl: profiles/personal → groups/default (first content of the group)
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/personal → groups/default
work: +history (group default)
  merge    new files in projects: profiles/work → groups/default
  conflict profiles/work/history.jsonl ↔ groups/default/history.jsonl: merge by line
  back up  projects, history.jsonl: profiles/work → profiles/work/.ccam-backup/20261023-213057
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/work → groups/default
  Note: projects: 1 file differs from the group's copy (-home-me-code-app/s1.jsonl); the group's is kept, the account's stays in profiles/work/.ccam-backup/20261023-213057/projects
Proceed? [y/N]
```

`--dry-run`은 계획만 출력하고 아무것도 바꾸지 않습니다. 아무것도 옮기지 않는 `ccam group rename`은 이 옵션을 거부합니다. `--prefer group|mine|merge`는 묻지 않고 모든 충돌을 같은 방식으로 정합니다. `-y`나 `--yes`는 묻지 않고 실행하며, 이때 충돌은 `--prefer`를 따르고, 없으면 파일마다 정해진 기본값을 따릅니다([충돌](#how-it-works)).

## 계정이 공유를 시작할 때

계정이 어떤 항목을 공유하기 시작하면(그룹에 들어가거나, 그룹이 항목을 추가하면) ccam은 다음 순서로 진행합니다.

1. 계정마다 옮기거나 복사하거나 링크할 파일을 모두 계획으로 보여 주고, 시작하기 전에 확인을 받습니다.
2. 그룹이 아직 비어 있으면 계정의 파일을 그룹 폴더로 옮기고, 아니면 그룹에 없는 파일만 추가합니다.
3. 같은 파일의 내용이 다르면 그룹 쪽을 둘지, 내 것을 쓸지, JSON을 합칠지 묻습니다.
4. 원래 파일은 계정 폴더 안의 `.ccam-backup/<time>/`에 보관합니다.
5. 원래 파일 자리를 그룹으로 가는 링크로 바꿉니다.

대화 파일은 세션 ID로 이름이 붙으므로 여러 계정의 대화 기록을 합쳐도 충돌하지 않습니다.

어떤 방식으로 시작했든(백그라운드 세션 포함) Claude Code가 그 계정으로 실행 중이면 ccam은 계정을 바꾸지 않습니다. 실행 중인 세션이 옮기려는 파일에 계속 쓰기 때문입니다. 먼저 세션을 종료하세요. ccam은 저장하기 직전에 한 번 더 확인하므로, 답을 기다리는 동안 시작된 세션도 잡아냅니다.

## 계정이 공유를 멈출 때

```sh
ccam group leave team work
ccam group set default --remove history
```

`ccam group leave team work`는 계정 하나를 그룹에서 빼고, `ccam group set default --remove history`는 그룹 전체가 항목 공유를 멈추게 합니다. 어느 쪽이든 링크를 지우고 그룹의 현재 내용을 계정에 복사해 줍니다. 그룹의 MCP 서버는 계정 자신의 `.claude.json`에 계정이 원래 가진 서버와 나란히 들어갑니다. 빈 상태로 시작하려면 `--fresh`를 붙이세요. 이때 계획에 더는 불러오지 않을 MCP 서버가 나옵니다. `~/.claude`처럼 가져온 폴더는 항상 복사본을 받습니다. 그룹은 다른 계정을 위해 내용을 그대로 둡니다.

## 기존 설정 복사하기

ccam을 쓰기 전부터 Claude Code를 써 왔다면 설정은 `~/.claude`에, MCP 서버는 `~/.claude.json`에 있습니다. `ccam migrate`는 이 설정과 서버를 그룹에 복사하므로, 그 항목을 공유하는 모든 계정이 같은 설정을 받습니다.

```sh
ccam migrate
```

ccam은 무엇을 복사할지 먼저 보여 주고 확인을 받습니다. `~/.claude`는 읽기만 하고, 로그인 정보는 절대 복사하지 않으며, 대화 기록은 `--history`를 붙였을 때만 복사합니다. 체크리스트, 옵션, MCP 로그인은 [기존 설정 복사하기](/features/migrate)에서 다룹니다.

## MCP 서버

Claude Code는 MCP 서버를 로그인 정보와 같은 파일인 `.claude.json`에 저장하므로, 이 파일은 공유할 수 없습니다. 그래서 ccam은 그룹의 서버를 그룹의 `mcp.json`에 따로 두고, Claude Code를 `--mcp-config=<group>/mcp.json`과 함께 시작합니다.

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp list
```

세션 안에서 `claude mcp add`로 추가한 서버는 그 계정에만 남습니다. 다음에 그 계정을 시작하면 ccam이 서버 이름과 함께 그룹으로 옮기는 명령(`ccam mcp import work gh`)을 알려 줍니다. OAuth로 로그인하는 서버는 로그인 정보가 계정마다 따로 저장되므로, 계정마다 `/mcp`로 한 번씩 로그인하세요. 명령, `sync` 방식, Remote Control은 [공유 MCP 서버](/features/mcp)에서 다룹니다.

## 같은 폴더에서 두 계정 쓰기

대화 기록을 공유하는 계정들은 같은 파일에 씁니다. 같은 그룹의 다른 계정이 이미 실행 중인 폴더에서 두 번째 Claude Code 세션을 시작하면 ccam이 경고하고 계속할지 묻습니다.

## 동작 방식

관련 파일은 다음과 같습니다.

- `~/.config/ccam/config.toml`: `[[group]]` 항목. `name`, `items`, `members`, 그리고 폴더 이름이 그룹 이름과 다르면 `dir`.
- `~/.local/share/ccam/profiles/<name>/`: 계정의 `CLAUDE_CONFIG_DIR`.
- `~/.local/share/ccam/groups/<folder>/`: 공유하는 사본.

`config.toml`을 읽을 때 계정마다 그룹을 풀어 항목별 폴더 하나로 정합니다. 계정 다섯 개에 약 25 µs밖에 걸리지 않으므로 실행 때는 여전히 `config.toml`만 읽습니다. 한 계정이 같은 항목을 두 그룹에서 받게 되는 설정은 오류이며, 고칠 때까지 아무것도 시작되지 않습니다.

변경은 설정의 사본 위에서 이루어집니다.

1. 명령이 사본을 고치고, 이때 규칙을 확인합니다.
2. ccam이 이전 설정과 새 설정을 비교해 항목이 바뀌는 계정마다 계획을 세웁니다. 계획은 차례로 세우며, 각 계획은 앞선 계획이 그룹 폴더에 넣을 것을 알고 있으므로 첫 계정만 복사본을 옮겨 넣습니다. 그룹의 첫 복사본은 그룹 폴더(이미 있으면), `--from` 계정, 기본 계정, 나머지 계정 번호순으로 정합니다.
3. 해당 계정 중 하나라도 실행 중이면, 어떤 방식으로 시작했든 거부합니다(``work is running; quit Claude Code there first, then change the groups (`ccam agents` lists the sessions)``). Windows에서 개발자 모드가 꺼져 있는데 파일 링크가 필요할 때도 거부합니다.
4. 충돌을 정하고(물어보거나 `--prefer`대로), 계획을 출력해 확인을 받습니다.
5. 저장하기 직전에 한 번 더 확인합니다. 답을 기다리는 동안 계정이 시작됐으면 변경을 멈추고, 그사이 다른 ccam 프로세스가 같은 그룹을 바꿨어도 멈춥니다(`the groups changed while this plan waited; nothing was moved, make the change again`). 무엇이든 옮기기 전에 새 설정을 저장하고, 진행 중인 변경을 `~/.local/state/ccam/group-change.json`에 적어 둡니다. 어느 단계에서 멈추면 이 기록이 남아, `ccam doctor --fix`가 처음 답한 내용대로 MCP 단계까지 포함해 원래 순서로 변경을 마칩니다. 그 전에는 다른 그룹 변경을 시작할 수 없습니다(``the last group change stopped halfway; finish it with `ccam doctor --fix` first``).
6. MCP 단계를 먼저 실행합니다. 계정들이 그룹에서 확장 기능을 빼면, 그룹의 플러그인 목록에서 계정 폴더를 거치는 경로를 그룹 폴더로 바꿉니다(계획의 `group plugin lists:`). 그다음 계획을 차례로 실행합니다. 모든 단계는 데이터를 그룹이나 백업 폴더로 옮기며, 그룹의 것과 똑같은 파일만 백업 없이 지웁니다.

ccam은 항목마다 다룰 경로를 허용 목록으로 갖고 있고, 목록에 없는 것은 절대 그룹에 들어가지 않습니다. `.credentials.json`과 `.claude.json`은 공유하지 않는 파일로 따로 지정해 두었으며, 어느 쪽이든 목록에 나타나면 내부 오류로 멈춥니다. `mcp` 항목에는 경로가 없습니다. 서버 목록이 `.claude.json` 안에 있기 때문에 [MCP 공유](/features/mcp)는 그룹의 `mcp.json`으로 이루어집니다.

다음은 그룹에 이미 내용이 있을 때 `side`가 대화 기록을 공유하기 시작하면서 `projects/` 폴더 하나에 일어나는 일입니다.

<!-- motion:share-on -->

그룹의 그 경로가 아직 비어 있으면 이 계정이 처음 공유하는 것이므로 폴더를 그대로 옮깁니다. 그렇지 않으면 그룹에 없는 파일만 그룹으로 옮기고, 양쪽에 다 있는 파일은 계정 폴더에 남겨 그룹 쪽을 유지합니다. 그룹의 것과 똑같은 파일은 지우고, 내용이 다른 파일은 계획에서 알려 줍니다(`Note: projects: 1 file differs from the group's copy (…); the group's is kept, the account's stays in …`).

그다음 계정의 폴더를 계정 폴더 안의 `.ccam-backup/<time>/`으로 옮기고 그 자리에 링크를 만듭니다. 그룹의 항목이 들어오려는 계정 자신의 항목을 가리키는 링크라면, 계정의 내용이 그 자리를 대신합니다. 대화 파일은 세션 ID로 이름이 붙으므로 여러 계정의 대화 기록을 합쳐도 겹치지 않습니다. `plugins/`의 레지스트리는 계정 폴더를 거치는 절대 경로를 저장하므로, ccam이 그 경로를 그룹 폴더로 바꾸고 계정의 항목을 그룹에 이미 있는 레지스트리에 합칩니다.

그룹에서 빠질 때는 링크를 거꾸로 되돌립니다.

<!-- motion:share-off -->

ccam은 그룹의 현재 내용을 먼저 계정 폴더의 `.ccam-backup/incomplete-<name>`에 복사하고, 복사가 끝난 뒤에야 링크를 바꿉니다. 복사가 도중에 멈추면 링크는 그대로 두고 `ccam doctor --fix`가 다시 복사합니다(이렇게 마무리하는 계획에는 `restore <entry>: … (copied back from the group before a stop)`가 나옵니다). 그룹은 다른 계정을 위해 내용을 그대로 둡니다.

- 링크가 계획을 세울 때처럼 여전히 그룹 폴더를 가리킬 때만 링크를 지웁니다. 그 뒤에 바뀐 경로(링크 자리에 생긴 실제 파일 등)는 그대로 두고 변경을 멈춥니다.
- `--fresh`면 복사를 건너뜁니다.
- 아직 비어 있는 그룹 폴더로 항목을 옮기는 계정은 자신이 보던 내용의 복사본을 가져가므로 파일을 그대로 유지합니다. 이 복사본은 완성될 때까지 `<group>/.ccam-incomplete-<name>`에 둡니다.
- MCP 공유를 멈추는 계정은 그룹의 서버를 그대로 갖습니다. 서버는 계정 자신의 `.claude.json`에 들어가며(백업 보관), 같은 이름의 서버가 계정에 이미 있으면 그 서버는 그대로 둡니다. `--fresh`면 대신 계획에 더는 불러오지 않을 서버가 나옵니다. 다시 들어오면 아무도 고치지 않은 복사본을 지웁니다.
- `extensions`에서 빠질 때도 그룹의 플러그인 목록에서 빠지는 계정의 폴더를 거치던 경로를 그룹 폴더로 바꿉니다. 다른 계정에게는 바뀐 경로도 같은 플러그인을 가리킵니다.

양쪽에 다 있는데 내용이 다른 파일 하나는 충돌입니다.

<!-- motion:share-conflict -->

`settings.json` 같은 파일 하나짜리 항목은 직접 고르고, 폴더 안에서는 그룹 쪽을 유지하며 내용이 다른 파일을 계획에서 알려 줍니다. 고를 수 있는 선택지는 파일마다 다르며, 맨 앞의 것이 기본값입니다.

| 파일 | 선택지 |
| --- | --- |
| `history.jsonl` | `merge by line`, `keep group`, `use mine` |
| 그 밖의 `.json` 파일 | `keep group`, `use mine`, `merge JSON` |
| 나머지 | `keep group`, `use mine` |

`merge JSON`은 객체를 재귀적으로 합치고, 배열은 중복 없이 이어 붙이며, 양쪽이 같은 키를 다르게 정했으면 그룹의 값을 남기므로 다른 계정에서는 달라지는 것이 없습니다. `keep group`을 뺀 모든 선택지는 먼저 그룹의 사본을 계정의 `.ccam-backup/<time>/group/`에 저장합니다. 내 파일은 언제나 백업으로 갑니다.

ccam은 실행할 때마다 목록의 각 경로를 계정의 그룹과 비교하며, 이때 `lstat`과 `readlink`만 씁니다. 빠진 링크는 그 자리에서 만듭니다. 링크가 있어야 할 자리에 있는 실제 파일, 엉뚱한 곳을 가리키는 링크, 더는 쓰지 않는 링크가 있으면 실행을 멈추고 `ccam doctor --fix`를 안내합니다.

### 이름 변경, 삭제, 이전 형식

- `ccam group rename`은 설정만 바꿉니다. 폴더 이름은 그대로 두고 그룹에 `dir`로 기록하므로, 옮기는 것도 잃는 것도 없습니다.
- `ccam group remove`는 계정이 있는 그룹을 지우려면 `--leave`가 필요합니다. 이때 각 계정은 복사본을 받고, 다른 그룹이 쓰지 않는 폴더는 `~/.local/share/ccam/trash/`로 옮깁니다.
- 그룹이 생기기 전에는 `config.toml`이 계정마다 `[profile.share]` 표를 저장했습니다. ccam은 이 형식을 아무것도 옮기지 않고 그룹으로 읽습니다. 처음 저장할 때 새 형식으로 쓰고 이전 파일은 `config.toml.bak`으로 남깁니다. 같은 계정들이 공유하던 항목은 폴더 이름을 딴 그룹 하나가 되고, 나머지는 `default-history` 같은 이름을 받아 같은 폴더를 계속 씁니다.

### Windows에서

Windows는 개발자 모드(설정 > 시스템 > 개발자용)에서나 관리자만 심볼릭 링크를 만들 수 있습니다. 이 권한이 없으면 공유 폴더는 디렉터리 정션이 되며, Claude Code에게는 똑같이 동작합니다. 공유 파일(`settings.json`, `CLAUDE.md`, `history.jsonl`)은 심볼릭 링크로만 만들 수 있으므로, 파일 링크가 필요한 그룹 변경은 무엇이든 옮기기 전에 거부합니다. 같은 이유로 이 환경에서 첫 `ccam add`는 `mcp`와 `extensions`만 공유하는 `default` 그룹을 만들고 그 사실을 알려 주며, 설정, 메모리, 대화 기록을 공유하는 그룹으로 들어가는 `ccam add --group`은 거부합니다.

## 문제가 생겼을 때

```sh
ccam doctor
ccam doctor --fix
```

백업을 손으로 되돌리는 등의 이유로 공유 경로가 일반 파일이 되면, ccam은 Claude Code를 시작하기 전에 멈추고 `ccam doctor --fix`를 안내합니다. 복구하면 그 경로를 다시 그룹에 링크합니다. 그룹에 사본이 없으면 그 파일이 그룹의 사본이 되고, 있으면 그룹의 사본을 유지하고 내 파일은 `--fix`가 알려 주는 백업으로 옮깁니다. 도중에 멈춘 그룹 변경도 `ccam doctor --fix`가 마무리합니다([점검과 복구](/features/doctor)).

## 안전장치와 예외 상황

- **실행 중인 계정.** 옮길 계정 중 하나로 Claude Code가 실행 중이면, ccam이 시작했든 아니든(일반 `claude`, IDE, 백그라운드 세션) 변경을 거부합니다. 세션이 그 파일에 계속 쓰기 때문입니다. 저장하기 직전에 한 번 더 확인합니다. 그룹에 들어가거나 빠지는 일은 지정한 계정에만 영향을 줍니다. `extensions`에서 빠질 때는 그룹의 플러그인 목록 경로도 고치지만, 다른 계정에게 그 뜻은 달라지지 않습니다. `--dry-run`이어도 계획은 출력합니다.
- **백업.** 계획마다 계정 폴더 안에 `.ccam-backup/<time>/` 폴더가 따로 생깁니다. ccam은 백업을 지우지 않습니다.
- **직접 만든 링크.** 경로가 이미 직접 만든 링크(dotfiles 저장소를 가리키는 링크 등)이고 그룹이 비어 있으면, ccam은 링크가 가리키는 대상을 그룹에 복사하고 링크 자체는 백업으로 옮깁니다. 링크의 대상은 건드리지 않습니다.
- **가져온 폴더.** `ccam import`로 제자리에 등록한 계정(`~/.claude` 등)은 그 자리에서 바뀌므로 일반 `claude`에도 변경이 보입니다. 계획에서도 이를 알려 줍니다. 이런 계정은 그룹에서 빠질 때 `--fresh`를 줘도 항상 복사본을 받으며, `ccam remove`도 계정 등록을 지우기 전에 같은 방식으로 그룹에서 뺍니다. 그룹에 있는 동안 공유 파일은 그룹 폴더에 있으므로, `~/.local/share/ccam`을 지우기 전에 계정을 삭제하거나 그룹에서 빼세요.
- **한 폴더의 두 계정.** 대화 기록을 공유하는 계정들은 같은 파일에 씁니다. 한 계정이 실행 중인 폴더에서 다른 계정을 시작하면 ccam이 경고하고 묻습니다.
- **직접 편집.** `members`에 계정이 아닌 이름이 있으면 ccam은 무시하고 `ccam doctor`가 알려 줍니다. `local`, `on`, `off`, `none`은 그룹 이름으로 쓸 수 없습니다.

## 관련 문서

- [공유 MCP 서버](/features/mcp)
- [기존 설정 복사하기](/features/migrate)
- [대시보드](/features/dashboard)
- [ccam 작동 원리](/docs/how-it-works)
- [명령어 레퍼런스](/docs/commands)

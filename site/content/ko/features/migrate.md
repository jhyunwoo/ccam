---
title: 기존 설정 복사하기
description: "ccam migrate로 기존 ~/.claude의 설정, CLAUDE.md, 확장 기능, MCP 서버를 ccam 그룹에 복사합니다. 원본 폴더는 읽기만 합니다."
updated: 2026-11-29
order: 12
translation: machine
sourceHash: "6814f4502983"
---

ccam을 쓰기 전부터 Claude Code를 써 왔다면 설정이 `~/.claude`와 `~/.claude.json`에 있습니다. `ccam migrate`는 이 설정을 공유 그룹에 복사하므로, 그룹으로 해당 항목을 공유하는 모든 계정이 지금까지 쓰던 설정으로 시작합니다. 원본 폴더는 읽기만 하므로 일반 `claude`도 전처럼 동작합니다. 첫 `ccam add` 뒤에 한 번 실행하세요. `~/.claude.json`에 MCP 서버가 있으면 첫 `ccam add`가 안내 문구에서 그 서버들을 알려 줍니다.

## 사용법

```sh
ccam migrate                         # ~/.claude into group default, checklist on a terminal
ccam --dry-run migrate               # show the plan, copy nothing
ccam migrate --settings --mcp        # only these items, no checklist
ccam migrate --history --yes         # conversation history only, no questions
ccam migrate ~/.claude-work --group work
```

터미널에서 항목 옵션과 `--yes` 없이 실행하면 먼저 체크리스트가 나옵니다.

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Space(또는 `x`)로 커서가 있는 항목을 켜고 끄고, 화살표 키나 `j`/`k`로 이동하고, Enter로 계획을 봅니다. Esc, `q`, Ctrl+C를 누르면 `Cancelled.`를 출력합니다. 원본에 아무것도 없는 항목에는 `not found`가 표시됩니다. 모두 끄면 `Nothing selected.`를 출력하고 멈춥니다.

그다음 계획을 출력하고, 복사하기 전에 확인을 받습니다.

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

그룹은 자기 계정과 자기가 공유하는 항목에만 영향을 주므로, 요약에 그룹의 계정 목록이 나옵니다. 그룹이 복사한 항목 중 일부를 공유하지 않거나 일부 계정이 그룹에 없으면, 이를 바꾸는 `ccam group set <group> --add <items>`와 `ccam group join <group> <accounts>` 명령을 알려 줍니다.

## 옵션

| 옵션 | 동작 | 기본값 |
| --- | --- | --- |
| `[folder]` | 복사할 Claude Code 폴더 | `~/.claude` |
| `--settings` | `settings.json`을 복사합니다 | 꺼짐 |
| `--memory` | 전역 `CLAUDE.md`를 복사합니다 | 꺼짐 |
| `--extensions` | `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/`, `rules/`를 복사합니다 | 꺼짐 |
| `--mcp` | 사용자 MCP 서버(`.claude.json`의 `mcpServers`)를 복사합니다 | 꺼짐 |
| `--history` | 대화 기록(`projects/`, `history.jsonl`)을 복사합니다 | 꺼짐 |
| `-g`, `--group <group>` | 복사해 넣을 공유 그룹 | `default` |
| `-y`, `--yes` | 묻지 않고 복사합니다. 충돌하면 그룹의 사본을 유지합니다 | 꺼짐 |
| `--dry-run` (전역) | 계획을 출력하고, 질문이나 복사 전에 멈춥니다 | 꺼짐 |

터미널에서 항목 옵션을 하나도 주지 않으면 체크리스트에서 항목을 고릅니다. 터미널이 아니거나 `--yes`를 주면 대화 기록을 뺀 모든 항목을 복사합니다. `projects/`가 클 수 있어서 대화 기록은 기본적으로 뺍니다.

`--group on`은 `default`를 뜻합니다. `--group off`와 `--group local`은 `--group takes a group name, not "off"`와 함께 거부합니다. `ccam migrate`는 `--dry-run`을 지원하며, 미리 보기에서도 체크리스트가 나오므로 고른 결과를 미리 볼 수 있습니다.

## 동작 방식

ccam은 무엇이든 복사하기 전에 전체 계획을 세웁니다. 항목을 고르고, 원본과 그룹을 읽고, 경로마다 계획을 정합니다. 확인을 받기 전에는 아무것도 쓰지 않습니다.

1. **원본 찾기.** 없는 경로, 폴더가 아닌 경로, 아는 Claude Code 항목이 하나도 없는 경로는 거부합니다. MCP 서버만 복사할 때는 `~/.claude.json`에 서버가 있으면 `~/.claude`가 비어 있거나 없어도 됩니다. 폴더에 딸린 `.claude.json`을 찾는데, 폴더 안에 있으면 그 파일을, 안에 없는 `~/.claude`라면 그 옆의 `~/.claude.json`을 씁니다. `CLAUDE_CONFIG_DIR`을 설정하지 않았을 때 Claude Code가 두는 곳입니다.
2. **항목을 경로로 바꾸기.** 모든 경로는 그룹이 쓰는 것과 같은 허용 목록에서 옵니다. MCP 서버는 `.claude.json` 전체를 해석하지 않고 그 키 하나만 찾아 읽습니다.
3. **옮기지 않고 복사만.** 파일은 `~/.local/share/ccam/groups/<group>/`에 복사하며, 대상 옆에 임시 파일을 쓴 뒤 이름을 바꾸므로 도중에 멈춰도 반쯤 쓰인 파일이 남지 않습니다. MCP 서버는 잠금을 잡은 상태에서 그룹의 `mcp.json`에 넣으므로, 그사이 다른 ccam 프로세스가 추가한 서버도 남습니다. [Remote Control](/guides/remote-control)용으로 만든 사본은 그 뒤에 고칩니다.

항목마다 원본 경로 하나가 그룹 경로 하나에 대응합니다.

<!-- motion:migrate-items -->

대화 기록 두 줄은 `--history`를 줄 때만 복사하므로 점선입니다. `.credentials.json`과 `.claude.json`은 ccam의 '절대 공유하지 않는 파일' 목록에 있어 그룹에 들어가지 않습니다. 경로 중에 둘 중 하나라도 나타나면 ccam이 내부 오류로 멈추고, 폴더를 훑을 때도 이름으로 걸러 냅니다.

ccam은 경로마다 상태를 정하며, 계획의 각 줄이 이 상태를 보여 줍니다.

<!-- motion:migrate-states -->

- **Missing**: 원본에 없거나, 폴더여야 할 자리에 파일이 있음. 항목마다 한 번 `not found, skipped`로 나옵니다.
- **Linked**: 원본 경로가 이미 그룹의 사본을 가리킴. 원본이 ccam 계정 폴더일 때 등입니다.
- **Same**: 그룹에 이미 똑같은 내용이 있음.
- **New**: 그룹에 없으므로 통째로 복사합니다.
- **Merge**: 양쪽에 다 있는 폴더. 그룹에 없는 파일만 추가하고, 내용이 다른 파일은 그룹 쪽을 그대로 두며 계획에 `group copies kept`라고 표시합니다. `plugins/`는 레지스트리 `installed_plugins.json`과 `known_marketplaces.json`을 합치고, 플러그인의 절대 경로를 그룹 폴더를 가리키도록 고칩니다.
- **Conflict**: 양쪽에 다 있는데 내용이 다른 파일. 파일마다 `keep group`, `use mine`을 고르며, `.json` 파일은 `merge JSON`(값이 겹치면 그룹이 이기는 깊은 병합), `history.jsonl`은 `merge by line`도 고를 수 있습니다. 정의가 다른 MCP 서버도 충돌이며 `keep group`과 `use mine` 중에서 고릅니다. Enter를 누르면 맨 앞의 선택지를 고르고, `--yes`는 언제나 그룹의 사본을 유지합니다.

체크리스트는 `ccam add`가 쓰는 것과 같은 종류입니다. 경로와 MCP 서버 목록을 확인해 없는 항목을 표시합니다.

### MCP 로그인

OAuth로 로그인하는 MCP 서버의 토큰은 서버 목록이 아니라 로그인 파일인 `.credentials.json`의 `mcpOAuth`에 저장됩니다. ccam은 이 토큰을 복사하지 않습니다. 복사한 로그인은 원본과 같은 리프레시 토큰을 갖는데, 서버는 처음 갱신할 때 그 토큰을 바꿉니다. 그러면 원본 `~/.claude`를 포함한 다른 모든 보유자가 그 서버에서 로그아웃됩니다. 그래서 원본이 로그인해 둔 서버를 복사할 때마다, 계획의 `sign-ins` 줄에 `/mcp`로 직접 로그인해야 하는 그룹 계정을 나열하고 요약에서도 다시 알려 줍니다. 토큰이 없는 항목은 로그인이 아니므로 나열하지 않으며, 이미 자기 로그인이 있는 계정과 그룹이 자기 정의를 유지하는 서버도 나열하지 않습니다. 로그인 파일은 쓰지 않습니다.

## 안전장치와 예외 상황

- 원본은 읽기만 합니다. 원본의 파일은 옮기거나 링크하거나 바꾸지 않으며, 원본 로그인도 쓰지 않습니다. 로그인을 키체인에서 읽을 수 있는 macOS에서도 마찬가지입니다.
- `use mine`, 병합, 기존 `mcp.json`에 새 MCP 서버 추가 등으로 그룹 파일을 바꾸기 전에는 그룹의 사본을 `<group>/.ccam-backup/<time>/`에 저장합니다. 폴더 이름은 실행마다 달라서 같은 초에 두 번 실행해도 백업을 덮어쓰지 않습니다. 요약에 경로가 나옵니다.
- `--yes`면 모든 충돌에서 그룹의 사본을 유지하고, 직접 고르려면 `--yes` 없이 같은 명령을 실행하라고 알려 줍니다.
- 바뀔 것이 없으면 `Nothing to copy.`를, 모든 충돌에서 그룹 사본을 유지하면 `Nothing to copy: the group keeps its own copies.`를 출력합니다.
- 복사가 도중에 실패하면 `The source folder was not changed. Group files replaced so far are saved in`과 백업 폴더를 알리고 멈춥니다. 다시 실행하면 제대로 복사되지 않은 파일을 복사합니다.
- 여러 그룹이 MCP를 공유하면 `ccam doctor`, `ccam ext`, `ccam mcp list`가 안내하는 명령은 `ccam migrate --mcp --group <a|b>`가 됩니다.
- 원본이 없으면 `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>`로 끝납니다.

## 관련 문서

- [계정 간 공유](/features/share)
- [점검과 복구](/features/doctor)
- [컴퓨터 한 대에서 Claude Code 여러 계정 쓰기](/guides/multiple-claude-code-accounts)
- [CLAUDE_CONFIG_DIR 이해하기](/guides/claude-config-dir)

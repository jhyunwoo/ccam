---
title: 점검과 복구
description: "ccam doctor로 공유 링크, 파일 권한, 로그인, Claude Code 버전을 점검하고, ccam doctor --fix로 안전하게 고칠 수 있는 문제를 복구합니다."
updated: 2026-11-29
order: 17
translation: machine
sourceHash: "1e240f8a7f3e"
---

`ccam doctor`는 ccam 설치 상태를 점검합니다. Claude Code 바이너리, 계정마다 폴더와 로그인과 공유 링크, 공유 MCP 서버, 사용량 엔드포인트, 단축 명령을 확인합니다. `ccam doctor --fix`는 데이터를 잃지 않고 고칠 수 있는 것을 복구하며, 바꾸는 파일은 먼저 백업 폴더로 옮겨 둡니다. `ccam <name>`이 공유 링크 문제로 멈췄을 때, 파일을 손으로 되돌린 뒤, Claude Code를 업데이트한 뒤에 실행하세요.

## 사용법

```sh
ccam doctor                  # check everything, change nothing
ccam doctor --fix            # check, then repair what is safe to repair
ccam --dry-run doctor --fix  # report only: what --fix would repair and set aside
```

첫 줄에 모든 계정의 상태를 한꺼번에 표시하므로, 다른 것을 읽기 전에 어디에 문제가 있는지 먼저 보입니다. 그 아래에는 계정마다 상자가 하나씩 있고, 어느 계정에도 속하지 않는 결과(Claude Code, 환경 변수, 플러그인, MCP 서버, 단축 명령, 폴더 규칙, 그룹과 설정, `auto_switch`)는 `General` 상자에 들어갑니다. 상자 제목에는 그 계정에서 가장 심각한 표시와 문제 개수가 나옵니다. 상자 안의 각 줄은 점검한 영역 하나이며, 항상 `Folder`, `Login`, `Share links` 순서로 나온 뒤 나머지가 이어집니다. 표시는 `✔` 정상, `ℹ` 정보, `⚠` 경고, `✘` 오류입니다. 문제가 없는 폴더는 `✔ Folder  OK`로 표시됩니다.

```console
$ ccam doctor
 ⚠ General   ✘ personal   ⚠ work

 ╭─ ⚠ General · 1 problem ───────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp              │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

`ccam doctor --fix` repairs what it can.
```

`--fix`를 주면 복구한 결과마다 끝에 `→ fixed`가 붙고, 더는 문제로 세지 않습니다.

```console
$ ccam doctor --fix
 ✔ General   ✔ personal   ⚠ work

 ╭─ ✔ General ───────────────────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp → fixed      │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✔ personal ──────────────────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700) → fixed        │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600) →   │
 │                fixed                                                      │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link → fixed     │
 │ ℹ              settings.json differed from the group's copy, which it now │
 │                uses; this account's copy is in                            │
 │                /home/me/.local/share/ccam/profiles/personal/.ccam-        │
 │                backup/20261023-212553/settings.json                       │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯
```

터미널에서는 상자를 터미널 너비에 맞추고, 긴 메시지는 줄을 바꾸며, 터미널 자체의 색을 씁니다(`NO_COLOR`로 끌 수 있음). 상자 너비는 29열보다 좁아지지 않으므로 좁은 터미널에서도 단어가 잘리지 않습니다. 파이프나 파일로 보내면 색을 넣지 않고 메시지도 줄을 바꾸거나 자르지 않으므로, `ccam doctor | grep settings.json`으로 줄 전체를 찾을 수 있습니다. 이때 모든 상자는 가장 긴 줄만큼 넓어집니다. 대시보드의 Health 탭도 같은 상자를 보여 줍니다.

## 옵션

| 옵션 | 동작 | 기본값 |
| --- | --- | --- |
| `--fix` | 안전하게 고칠 수 있는 것을 복구합니다(바꾼 파일은 백업) | 꺼짐 |
| `--dry-run` (전역) | 모든 점검을 실행하되, `--fix`가 있어도 아무것도 복구하지 않습니다 | 꺼짐 |

`ccam doctor`는 인자를 받지 않습니다. `--dry-run`을 지원하며, `ccam --dry-run doctor --fix`는 `ccam doctor`의 결과에 `--fix`가 따로 치워 둘 것을 덧붙여 출력할 뿐 아무것도 바꾸지 않습니다.

```text
ℹ settings.json differs from the group's copy: --fix would use the group's, and move this account's copy to /home/me/.local/share/ccam/profiles/personal/.ccam-backup/20261023-212543/settings.json
```

고치지 못한 `✘` 결과가 하나라도 남으면 종료 코드는 `1`, 아니면 `0`입니다. 경고와 정보만으로는 실패하지 않습니다. `--fix` 없이 실패하면 빈 줄 하나와 `` `ccam doctor --fix` repairs what it can. ``로 끝납니다. 설정을 불러오지 못해도 `1`과 `ccam:` 오류로 끝납니다.

## 동작 방식

점검은 정해진 순서로 실행되며, 결과는 계정마다 상자 하나로 모입니다. ccam은 `~/.config/ccam/config.toml`을 읽고 점검을 실행합니다. 결과마다 속한 계정과 점검한 영역이 붙고, ccam은 이를 상자로 묶습니다. 미리 보기에서는 `--fix`가 있어도 아무것도 고치지 않습니다.

<!-- motion:doctor-checks -->

가운데 부분은 계정마다 한 번씩 실행됩니다. 점검 항목과 각각에 대해 `--fix`가 하는 일은 다음과 같습니다.

1. **Claude Code 버전**. 실행할 때처럼 `claude` 바이너리를 찾아 `claude --version`을 실행합니다. 바이너리가 없거나, `claude_bin`이 실행 파일이 아니거나, `--version`이 실패하면 오류입니다. 복구하지 않습니다.
2. **환경 변수의 인증 정보**. `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`이 설정되어 있으면 경고합니다. 그 셸에서 실행하는 모든 계정이 이 값을 물려받고, Claude Code는 계정 자신의 로그인보다 이 값을 먼저 쓰기 때문입니다. 복구하지 않으니 직접 지우세요.
3. **폴더**. 계정 폴더가 없으면 오류이며 그 계정의 점검을 끝냅니다. 그룹이나 다른 사용자 권한 비트가 켜져 있으면 경고이며, `--fix`는 `chmod 0700`을 실행합니다. 가져온 `~/.claude`에 `~/.claude.json`과 별도의 `.claude.json`이 있으면 정보로 알립니다. 이 경우 `ccam main`과 일반 `claude`가 로그인 정보와 MCP 서버를 따로 씁니다. Windows에는 권한 비트가 없으므로 이 점검과 아래의 `0600` 점검을 건너뜁니다. 사용자 프로필 안의 폴더는 접근 제어 목록이 보호합니다.
4. **로그인 파일**. `.credentials.json`을 `lstat`으로 확인합니다. 심볼릭 링크면 오류입니다. 계정마다 자기 토큰이 있어야 하기 때문이며, 복구하지 않습니다. 권한이 `0600`이 아니면 경고이며, `--fix`는 `chmod 0600`을 실행합니다.

   그다음 로그인을 읽습니다(macOS에서는 키체인부터). 로그인이 없거나 로그인 파일에 로그인이 들어 있지 않으면 `ccam login <name>`을 안내하는 경고입니다. 리프레시 토큰이 만료됐거나, 서버가 거부해 Claude Code가 로그인을 지웠으면 `` login expired → `ccam login <name>` `` 오류입니다. 액세스 토큰 만료는 다음 실행 때 Claude Code가 갱신하므로 정보로만 알립니다. Windows 자격 증명 관리자에 보관된 로그인은 ccam이 읽을 수 없으므로 정보로 알립니다. 로그인이 유효하면 폴더가 지금 로그인된 이메일과 요금제를 보여 줍니다(`login valid (dev@company.com, Claude Team · Acme)`). 이 중 어느 것도 복구하지 않으며, `ccam login --expired`로 필요한 계정에 모두 로그인할 수 있습니다.
5. **공유 링크**. 항목이 공유할 수 있는 모든 경로를 계정의 그룹과 비교하며, 이때 `lstat`과 `readlink`만 씁니다. 다섯 가지를 알립니다. 빠진 링크, 엉뚱한 곳을 가리키는 링크, 링크가 있어야 할 자리의 실제 파일, 이제 공유하지 않는 항목에 남은 링크, 그리고 링크는 맞는데 그룹 폴더가 없는 경우입니다(`the group folder it links to is missing (…), so Claude Code cannot save there (ccam doctor --fix makes it)`. 실행 때는 이것을 확인하지 않습니다). 빠진 링크와 그룹 폴더가 없는 경우는 경고이고, 나머지는 오류입니다.

   그룹에서 도로 복사하다 도중에 멈춘 것도 알립니다. `--fix`는 완성된 준비 사본을 제자리에 놓지만, 그사이 실행 때문에 그 경로가 다시 만들어졌다면 완성된 사본이 있는 폴더를 알려 주어 직접 정리하게 합니다. 이후 버전의 ccam이 항목에 추가한 경로(대화 기록의 `file-history/`, `tasks/`, `paste-cache/`, 설정의 `keybindings.json`)는 계정이 아직 자기 사본을 갖고 있는 동안에는 경고로만 알립니다. `is not shared with the group yet (ccam doctor --fix shares it; if the group has its own copy, that one is kept and this one backed up)` 이 때문에 실행이 멈추지는 않습니다.
6. **알 수 없는 항목**. 계정 폴더 맨 위에서 ccam이 모르는 이름을 나열합니다. Claude Code의 폴더 구조가 바뀌었을 수 있다는 신호이며, 정보로만 알립니다.
7. **플러그인 경로**. 플러그인 레지스트리(`installed_plugins.json`, `known_marketplaces.json`)는 절대 경로를 저장합니다. 각 그룹의 `plugins/`에서 어떤 계정 폴더를 거치는 경로는 그 계정을 삭제하거나 이름을 바꾸면 깨집니다. `--fix`는 레지스트리 파일을 원자적으로 한 번에 써서 그 경로를 그룹 폴더로 바꿉니다.
8. **MCP 서버**. 각 그룹의 `mcp.json`을 한 번씩 읽습니다. 읽을 수 없는 파일은 오류이고, 정의가 올바르지 않은 서버는 경고입니다. 일반 `claude`의 `~/.claude.json`에 있지만 어느 계정도 불러오지 않는 서버는 이를 복사하는 `ccam migrate --mcp` 명령(여러 그룹이 MCP를 공유하면 `--group <a|b>` 포함)과 함께 경고합니다. 그룹에서 한 계정만 가진 서버는 공유하는 `ccam mcp import` 명령과 함께 정보로 알리고, 다른 계정은 로그인한 MCP 서버에 로그인하지 않은 계정에는 `/mcp`로 로그인하라고 경고합니다(ccam은 로그인을 절대 복사하지 않습니다). 복구하지 않습니다.
9. **사용량 응답 형식**. 캐시를 쓰지 않고 계정을 하나씩 사용량 엔드포인트에 물어, 4초라는 한 번의 제한 시간 안에 답하는 계정이 나올 때까지 계속합니다. `usage_source = "claude"`면 계정 하나에 대해 Claude Code에 묻습니다. 응답을 더는 해석할 수 없으면 `ccam usage`가 상태 표시줄 캐시로 대신한다고 경고하고, 답한 계정이 없으면 정보로 알립니다(`could not check the usage response format: …`). 네트워크를 쓰는 점검은 이것 하나뿐입니다.
10. **단축 명령**. 단축 명령이 있는 계정이 있을 때만 점검합니다. `~/.local/bin`에 빠진 링크는 경고이며, ccam이 만든 단축 명령이 바뀌었거나 옮겨진 이전 버전 ccam을 실행하는 경우도 경고입니다(`shortcuts in <bin> that run another ccam (one replaced or moved): …`). `--fix`는 ccam이 만들어 `~/.local/state/ccam/shortcuts.json`에 기록한 링크만 만들거나 새로 만들고, 다른 파일은 건드리지 않습니다. 경고 끝의 `→ fixed`는 그 링크를 모두 만들었을 때만 붙고, 만들지 못한 것이 있으면 이유를 덧붙입니다. 아직 설치되어 있는 다른 ccam을 실행하는 단축 명령은 동작은 하므로 `ccam doctor`는 정보로만 알리고, `--fix`는 이 ccam 바이너리를 가리키도록 고칩니다. bin 폴더가 `PATH`에 없으면 경고하며, 복구하지 않습니다.
11. **폴더 규칙**. [`ccam folder`](/features/folder) 항목이 있을 때만 점검합니다. 계정이 없는 항목은 오류, 폴더가 사라진 항목은 경고입니다. 항목을 지우면 그 폴더에서 시작되는 계정이 바뀌므로 둘 다 복구하지 않습니다.
12. **그룹과 설정**. 계정이 아닌 그룹 멤버, 이름이 그 뒤에 ccam 명령 이름이 된 계정(`ccam run <name>`으로 시작하거나 이름을 바꾸세요), 알 수 없는 `theme`이나 `usage_source`, ccam이 읽지 않는 `config.toml` 줄은 경고입니다. 마지막 경우는 대개 `[[group]]`, `[[profile]]`, `[[folder]]` 표 아래에 둔 설정이며, 그러면 그 표의 일부가 됩니다(`config.toml line 43: relay is read as part of the [profile.login] table above it; settings for all accounts go above the first [[group]], [[profile]] or [[folder]]`). 고칠 때까지 설정을 바꾸는 명령은 거부합니다. 복구하지 않습니다.
13. **로그인 계정**. 각 폴더가 누구로 로그인되어 있는지 `.claude.json`에서 읽습니다. 폴더가 `ccam login`이 기록한 것과 다른 계정으로 로그인되어 있으면(세션 안에서 `/login`을 쓴 뒤 등) 경고입니다. 가져온 계정이나 이전 버전 ccam이 만든 계정처럼 로그인 기록이 없는 계정은 기록된 이메일로 비교합니다. 다른 폴더와 같은 Claude 계정에 로그인된 폴더도 사용량 한도를 함께 쓰므로 경고입니다. 다른 폴더와 같은 로그인 토큰을 가진 폴더(일반 `claude`의 `~/.claude`를 포함한 복사한 폴더)는 오류입니다. 먼저 갱신하는 쪽이 다른 쪽을 로그아웃시키기 때문이며, `ccam login <name>`으로 자기 로그인을 만들어 주세요. 복구하지 않습니다.
14. **`auto_switch`**. `auto_switch = true`일 때만 점검합니다. `General` 상자에 `auto_switch`가 하는 일을 정보로 알리고 [설명 페이지](/features/auto-switch)를 연결합니다. 계정 중 시트 요금제(Claude Team, Claude Enterprise)가 있으면 요금제마다 그 계정들을 알리고, `auto_switch`가 한 조직의 시트 사이에서 세션을 옮긴다는 점과 Anthropic의 시트 규칙을 도움말 센터 링크와 함께 인용하며, 선택은 사용자에게 맡깁니다. 훅에 자기 프로세스(`CLAUDE_PID`)를 알려 주지 않는 2.1.214 이전 Claude Code는 세션을 옮길 수 없으므로 여기서 경고합니다.

    ccam 플러그인이 없거나 꺼 둔 계정에는 그 계정의 상자에서 Claude Code에서 고치는 명령과 함께 경고합니다. `auto_switch is on, but work does not have the ccam plugin, so its sessions are not moved. In Claude Code as work: /plugin install ccam --marketplace jhyunwoo/ccam`(또는 `/plugin enable ccam@ccam`). API 키 계정은 제외합니다. Windows에서는 `auto_switch is ignored on Windows; with relay = true, /ccam:switch followed by /exit still moves a conversation to another account.` 한 줄만 나옵니다. 복구하지 않습니다.

계정 점검 전에, 도중에 멈춘 **그룹 변경**이 있으면 `General` 상자에 오류로 알립니다. ``the last group change stopped halfway (ccam doctor --fix finishes it; noted in ~/.local/state/ccam/group-change.json)`` `--fix`는 처음 계획한 순서대로, 충돌에 답한 내용 그대로 그 변경을 마칩니다. 그 전에는 다른 그룹 변경, 이름 변경, 삭제를 시작할 수 없습니다. 변경을 마칠 때까지 관련 계정에는 빠진 링크만 만듭니다. 마칠 수 없으면 그 파일을 지우면 나머지 변경을 포기하게 된다고 오류에서 알려 줍니다.

`ccam --dry-run doctor --fix`는 그 순서(`--fix finishes it in its order (b, a, c), with the answers given to its conflicts`)와 계정마다 따로 치워 둘 것을 보여 줍니다. 다른 ccam 프로세스가 지금 진행 중인 그룹 변경은 정보로 알리며, 그 변경이 진행되는 동안 `--fix`는 공유 링크를 복구하지 않습니다(`its share links are not repaired while another ccam changes the groups; …`). `--fix`는 복구하는 동안 `~/.local/state/ccam/group-change.lock`을 잡고 있으며, 변경을 마친 뒤 `config.toml`을 다시 읽습니다.

### 공유 링크 복구

실행할 때 빠진 링크는 그 자리에서 만들지만, 데이터를 잃을 수 있는 문제에서는 멈추고 이 명령을 안내합니다.

```console
$ ccam work
ccam: stopped because of share link problems:
  /home/me/.local/share/ccam/profiles/work/CLAUDE.md: set to shared but is a real file, not a link
Repair them with `ccam doctor --fix`, then run again
```

공유 링크 문제가 있으면 `--fix`는 계정의 현재 설정을 이전 상태와 새 상태로 똑같이 두고 공유 계획을 다시 세워 실행합니다. ccam은 모든 단계를 디스크에 있는 그대로에서 끌어내므로, `ccam group` 변경과 같은 계획이 나오고 그룹에 들어갈 때와 같은 규칙으로 복구합니다.

<!-- motion:doctor-repair -->

그림에서 `settings.json`은 실제 파일입니다. 그룹에 이미 다른 `settings.json`이 있으므로 충돌의 기본값인 `keep group`을 골라 그룹의 사본을 유지합니다. 계정의 파일은 계정 폴더 안의 `.ccam-backup/<time>/settings.json`으로 옮기고, 경로는 그룹에 링크합니다. `--fix`도 이렇게 알려 줍니다. `settings.json differed from the group's copy, which it now uses; this account's copy is in …` 다른 경우는 다음과 같습니다.

- 그룹에 아직 사본이 없으면 계정의 파일을 그룹으로 옮겨 그룹의 첫 내용으로 삼습니다.
- 폴더라면 그룹에 없는 파일을 그룹으로 옮깁니다. 그룹의 사본과 똑같은 파일은 지우고, 내용이 다른 파일은 백업으로 보내며 안내에서 이름을 알려 줍니다(`projects: 1 file differs from the group's copy (-w/memory/MEMORY.md); the group's is kept, the account's stays in …`).
- 그룹 폴더가 없으면 먼저 만듭니다.
- `history.jsonl`은 기본값이 `merge by line`으로, 그룹의 줄 뒤에 내 새 줄을 붙입니다. 그룹의 이전 사본은 `.ccam-backup/<time>/group/`에 저장합니다.
- 다른 그룹을 가리키는 링크는 바꿉니다. ccam 밖의 폴더를 가리키는 링크는 백업으로 보내고, 그룹이 비어 있으면 그 내용으로 그룹을 채웁니다.
- 이제 공유하지 않는 항목에 남은 링크는 지우고, 계정에 그룹 내용의 사본을 줍니다.

링크를 지우는 것과 그룹 사본과 똑같은 파일을 지우는 것 말고는, 모든 단계가 데이터를 그룹이나 백업 폴더로 옮깁니다. 잃는 것은 없습니다.

## 안전장치와 예외 상황

- 옵션 없는 `ccam doctor`는 아무것도 바꾸지 않습니다. 스크립트에서 확실히 하려면 `--fix`와 함께 `--dry-run`을 쓰세요.
- 어떤 방식으로 시작했든 실행 중인 계정에는 `doctor --fix`가 잃을 것이 없는 일, 즉 빠진 링크와 빠진 그룹 폴더 만들기만 합니다. 다른 문제가 남으면 `` is running; quit Claude Code there, then run `ccam doctor --fix` again to repair the rest ``를 덧붙입니다. 실행 중인 세션이 복구로 옮길 파일에 계속 쓰기 때문입니다.
- 공유 복구에 실패하면 그 계정에 `could not repair share links: <error>`를 알리고 알 수 없는 항목 점검을 건너뜁니다. 다른 계정은 계속 점검합니다.
- `ccam group` 변경이 도중에 실패하면 새 그룹은 이미 저장되어 있고 변경은 `~/.local/state/ccam/group-change.json`에 기록되어 있습니다. ccam이 `ccam doctor --fix`로 마치라고 안내하며, 이 명령이 MCP 단계까지 포함해 나머지를 실행합니다.
- 심볼릭 링크인 `.credentials.json`, 만료된 로그인, 환경 변수의 인증 정보는 알리기만 하고 바꾸지 않습니다.
- 플러그인 레지스트리를 고칠 때는 원자적으로 쓰지만 `.ccam-backup/`에 사본을 남기지는 않습니다.

## 관련 문서

- [계정 간 공유](/features/share)
- [기존 설정 복사하기](/features/migrate)
- [명령어 레퍼런스](/docs/commands)

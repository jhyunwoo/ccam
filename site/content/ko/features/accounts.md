---
title: 계정 추가
description: "ccam add로 Claude Code 계정을 추가하고, 원격 컴퓨터에서 로그인하고, ccam import로 기존 폴더를 등록하고, 계정을 확인하거나 이름을 바꾸거나 삭제합니다."
updated: 2026-12-26
order: 1
translation: reviewed
sourceHash: "710d1d1f0a06"
---

ccam 계정은 저마다 로그인 정보를 가진 별도의 Claude Code 설정 폴더입니다. `ccam add`는 계정을 만들고 로그인까지 마치며, `ccam import`는 `~/.claude`처럼 이미 있는 폴더를 등록합니다. 계정 목록 확인, 이름 변경, 삭제도 이 페이지에서 다룹니다.

## 사용법

명령이 `<name|number>`를 받는 곳에는 계정 이름이나 번호(`ccam list`의 `#` 열)를 쓰면 됩니다. `ccam list`와 `ccam completion`은 아무것도 바꾸지 않으므로 `--dry-run`을 받아들입니다. 계정을 바꾸는 명령(`add`, `login`, `logout`, `use`, `rename`, `remove`, `import`)은 `` --dry-run is not supported by `ccam add`; nothing was changed ``(해당 명령 이름 포함)와 함께 거부합니다.

### 계정 추가하기

```sh
ccam add
```

터미널에서 옵션 없이 `ccam add`를 실행하면 마법사가 열리고, 다음 순서로 진행합니다.

1. 계정 이름(명령줄에서 주지 않았을 때)
2. 로그인 방식: 지금 Claude 로그인, API 키, 나중에 Claude 로그인
3. 참여할 그룹(`default`가 선택된 상태. 그룹이 아직 없으면 `default` 그룹이 공유할 항목을 보여 줍니다)
4. `Create a shortcut command for work? [y/N]`
5. 확인용 요약

`Esc`를 누르면 이전 단계로 돌아갑니다. 요약을 확인하면 ccam이 계정을 만들고, 지금 Claude 로그인을 골랐다면 `claude auth login`을 시작합니다. 그러면 브라우저에 로그인 페이지가 열립니다.

```sh
ccam add work --shortcut ccwork
ccam add side --no-login --group default --group team
```

`--group`, `--no-group`, `--shortcut`, `--no-login` 중 하나를 주거나 터미널 없이(예: 파이프로) 실행하면 마법사를 건너뛰며, 이때는 이름을 꼭 줘야 합니다. 옵션은 다음처럼 처리합니다.

- `--shortcut <command>`: 무엇을 만들기 전에 명령 이름이 [단축 명령 규칙](/features/shortcuts)에 맞는지 확인하고, 마지막 단계에서 `~/.local/bin`에 그 명령을 만듭니다. 이 옵션이 없으면 단축 명령을 만들지 않습니다.
- `--group <group>`: `default` 대신 이 그룹에 들어갑니다. 여러 그룹에 넣으려면 여러 번 씁니다. `default`는 없으면 새로 만들지만, 다른 그룹은 아직 없으면 거부하고 `ccam group add`를 안내합니다.
- `--no-group`: 어떤 그룹에도 들어가지 않으므로 아무것도 공유하지 않습니다.
- `--no-login`: 로그인하지 않고 계정만 만듭니다. 나중에 `ccam login <name>`으로 로그인합니다.
- `--api --key-from <source>`: Claude 로그인 대신 API 키를 쓰는 계정을 만듭니다([API 키 계정](/features/api)).

계정 이름은 `a-z`, `0-9`, `-`, `_`로 된 1~32자이고, 영문자나 숫자로 시작해야 합니다. `ccam 2`가 2번 계정을 뜻하므로 숫자로만 된 이름은 쓸 수 없습니다. ccam 명령 이름(`add`, `list`, `ls`, `run`, `use`, `next`, `usage`, `u`, `share`, `mcp`, `login`, `logout`, `rename`, `remove`, `rm`, `import`, `migrate`, `doctor`, `shims`, `shortcut`, `completion`, `help`, `version`, `statusline`, `update`, `uninstall`, `folder`, `pick`, `ext`, `group`, `groups`, `hook`, `agent`, `agents`, `attach`, `ccusage`)도 쓸 수 없으므로 `ccam <name>`이 헷갈릴 일은 없습니다.

처음 추가한 계정이 기본 계정이 됩니다. `--group`을 주지 않으면 새 계정은 `default` 그룹에 들어갑니다. 첫 계정이 이 그룹을 만들며, 그룹은 MCP 서버, 설정, `CLAUDE.md`, 확장 기능을 공유합니다. [계정 간 공유](/features/share)를 참고하세요. Windows에서는 개발자 모드에서만 파일 링크를 만들 수 있습니다. 개발자 모드가 꺼져 있으면 첫 계정이 `mcp`와 `extensions`만 공유하는 `default`를 만들고 그 사실을 알려 줍니다(`Note: files can be linked on Windows only in Developer Mode (Settings > System > For developers), so group default shares only mcp, extensions. …`). 설정, 메모리, 대화 기록을 공유하는 그룹을 `--group`으로 지정하면 거부합니다.

### 원격 컴퓨터에서 로그인하기

SSH로 접속한 컴퓨터에서는 `claude auth login`의 브라우저 단계가 막힐 수 있습니다. Claude Code는 원격 컴퓨터의 콜백 서버(`http://localhost:<port>/callback`)에서 로그인을 기다리는데, 로그인을 마치는 브라우저는 내 컴퓨터에서 실행되기 때문입니다. 내 컴퓨터에서 그 주소로는 아무 데도 연결되지 않아 브라우저에 `ERR_CONNECTION_REFUSED` 같은 오류가 뜹니다. 하지만 주소에는 일회용 코드가 그대로 들어 있으므로 ccam이 그 코드를 대신 전달할 수 있습니다.

<!-- motion:accounts-relay -->

ccam은 터미널을 Claude Code에 그대로 넘기지 않습니다. Claude Code의 표준 입력을 파이프로 연결하고 입력한 줄을 한 줄씩 넘기므로, Claude Code의 `Paste code here` 프롬프트에 코드를 붙여 넣어도 제대로 전달됩니다. 입력한 줄이 콜백 주소라면 호스트가 `localhost`, `127.0.0.1`, `[::1]` 중 하나이고, 포트가 있고, 경로가 `/callback`이고, `code`와 `state`가 모두 있을 때만 받아들입니다. `http://`는 생략해도 됩니다. 그러면 ccam이 브라우저 대신 그 주소로 서버에 요청을 보냅니다. 제한 시간은 10초이고 리디렉션은 따라가지 않습니다. 요청은 기다리고 있던 `claude auth login`의 콜백 서버에 닿고(그림의 점선), Claude Code가 코드를 받아 로그인 정보를 저장합니다. Linux에서는 계정 폴더의 `.credentials.json`에 저장됩니다. 붙여 넣은 줄 때문에 ccam이 다른 호스트에 접속하는 일은 없습니다.

로그인을 시작하기 전에 ccam은 다음 안내를 출력합니다.

```text
On a remote machine? If your browser ends up on an http://localhost:…/callback page that does not load, paste that address here.
```

성공하면 `→ Passed the sign-in to Claude Code on this machine.`을 출력합니다.

터미널에서 입력을 기다리는 동안에는 터미널의 에코와 줄 단위 입력을 끄고 글자마다 `*`를 보여 주므로, 붙여 넣은 코드나 콜백 주소가 화면에 드러나지 않습니다. 줄 편집은 ccam이 직접 처리합니다. `Enter`는 줄을 보내고, `Backspace`는 한 글자를 지우고, 빈 줄에서 `Ctrl+D`를 누르면 입력을 마칩니다. 로그인이 끝나면 터미널 설정을 되돌리며, `Ctrl+C`, `SIGTERM`, `SIGHUP`으로 ccam이 끝날 때도 마찬가지입니다. 표준 입력과 표준 오류가 터미널이 아니면 입력을 받는 대로 넘깁니다.

### 기존 폴더 등록하기

```sh
ccam import
ccam import ~/.claude-ops --name ops
```

`ccam import`는 새 폴더를 만들지 않고 기존 폴더를 제자리에 둔 채 `config.toml`에 `dir`로 등록합니다. 폴더를 옮기거나 복사하지 않습니다. 리프레시 토큰이 복사되면 복사본끼리 서로를 로그아웃시키기 때문입니다.

폴더를 지정하지 않으면 등록되지 않은 `~/.claude`와 `~/.claude-*` 폴더를 찾아 하나씩 물어보고, `-y`나 `--yes`를 주면 찾은 폴더를 묻지 않고 모두 가져옵니다. 계정 이름은 폴더 이름에서 정합니다(`~/.claude`는 `main`, `~/.claude-work`는 `work`, `~/.claude-2`는 `acct2`). 이름을 정할 수 없거나 이미 쓰는 이름이면 그 폴더와 함께 실행할 `--name` 명령을 보여 줍니다. 찾은 폴더 중 실패한 것은 `Skipped <path>: <reason>`으로 알리고 나머지는 그대로 가져옵니다.

`ccam import ~/.claude-ops --name ops`는 그 폴더 하나를 `ops`라는 이름으로 등록합니다. `--name`이 없으면 위처럼 폴더 이름에서 이름을 정합니다. `--name`은 폴더와 함께 써야 하므로, `ccam import --name ops`는 `--name needs a folder: ccam import <folder> --name ops`와 함께 거부합니다.

ccam은 질문을 모두 마친 뒤 `config.toml`을 다시 읽고 폴더를 등록합니다. 그래서 그사이 다른 ccam 명령이 저장한 변경도 사라지지 않습니다. `✓` 줄은 저장한 뒤에 출력됩니다.

`CLAUDE_CONFIG_DIR`이 없으면 Claude Code는 `.claude.json`을 `~/.claude` 옆, 즉 홈 폴더에 둡니다. 그래서 `.claude.json`이 없는 `~/.claude`를 가져오면 ccam이 `~/.claude/.claude.json`에서 `~/.claude.json`으로 가는 링크를 만듭니다. 그러면 일반 `claude`와 `ccam main`이 같은 계정을 봅니다.

`~/.claude` 안에 `~/.claude.json`과 별도의 `.claude.json`이 있으면 둘 다 그대로 두고 그 사실을 알려 줍니다. 이 경우 `ccam main`은 안쪽 파일을, 일반 `claude`는 바깥쪽 파일을 써서 로그인 정보와 MCP 서버가 따로 놉니다. 하나만 쓰려면 안쪽 파일을 링크로 바꾸세요([점검과 복구](/features/doctor)에서도 알려 줍니다).

폴더에 이미 등록된 계정과 같은 로그인 정보가 들어 있으면(복사한 폴더) ccam이 알려 줍니다. 먼저 갱신하는 쪽이 다른 쪽을 로그아웃시키므로, 쓰기 전에 `ccam login <name>`을 실행하세요.

가져온 계정은 직접 그룹에 넣기 전까지(`ccam group join <group> <name>`) 어느 그룹에도 속하지 않으며, 단축 명령도 만들지 않습니다.

### 계정 목록과 기본 계정

```sh
ccam list
ccam list --json
ccam use 2
```

`ccam list`(줄여서 `ccam ls`)는 번호, 이름, 단축 명령, 이메일, 그룹, 마지막 사용 시각을 보여 주고, 기본 계정 앞에 `*`를 붙입니다. 이메일은 폴더가 지금 로그인된 계정의 것입니다(`.claude.json`에서 읽음). ccam이 기록해 둔 이메일과 다르면 기록된 이메일을 `(was …)`로 덧붙입니다.

```console
$ ccam list
   #  Name      Shortcut  Email             Groups        Last used
*  1  work      ccwork    user@example.com  default team  -
   2  personal  -         me@side.dev       default       -
```

```console
$ ccam list
   #  Name      Shortcut  Email                                     Groups   Last used
*  1  work      ccwork    other@company.com (was work@example.com)  default  2m ago
```

계정들이 여러 조직에 걸쳐 있으면 `ccam list`에 `Organization` 열이 생깁니다(개인 요금제는 `personal`).

`ccam list --json`은 스크립트에서 쓸 수 있도록 계정 목록을 JSON으로 출력합니다. 계정마다 `slot`, `shortcut`, `name`, `email`(표와 같은 현재 로그인 이메일), `default`, `dir`, `last_used`(한 번도 시작하지 않은 계정은 빠짐), `groups`, `share`, `plan`, `org`가 담긴 객체입니다. `share`는 각 항목(`mcp`, `settings`, `memory`, `extensions`, `history`)이 어느 그룹에서 오는지, 또는 `"local"`인지를 알려 줍니다.

`ccam use 2`는 2번 계정을 기본 계정으로 정합니다. 기본 계정은 계정 이름 없이 시작했는데 [폴더](/features/folder)에 정해 둔 계정도 없을 때 시작하는 계정입니다. `config.toml`의 `default`만 바꾸며 옵션은 없습니다.

### 다시 로그인하기와 로그아웃

```sh
ccam login work
ccam login --expired
```

`ccam login work`는 기존 계정 `work`에 다시 로그인합니다. `ccam add`와 같은 방식입니다([동작 방식](#how-it-works)의 5, 6단계). Claude Code는 이메일을 로그인 페이지의 힌트로만 쓰므로, 전과 다른 Claude 계정으로 로그인될 수도 있습니다. ccam은 새 로그인을 `[profile.login]`과 비교해 알려 줍니다(`ccam: this login is other@company.com, but work was dev@company.com before.`). 새 로그인은 그대로 두고 되돌리는 방법을 안내합니다. ``To undo it, run `ccam login work` again and sign in as dev@company.com.``

다른 Claude 계정으로 로그인하면 그 계정의 [한도 기록](/features/usage#the-limit-record)도 지웁니다. 그 한도는 이전 계정의 것이기 때문입니다. 다른 ccam 계정이 같은 Claude 계정에 로그인되어 있으면 두 계정이 사용량 한도를 함께 쓴다고 경고합니다.

`ccam login --expired`는 한 번도 로그인하지 않았거나 로그인이 만료된 계정에 차례로 로그인합니다. 리프레시 토큰이 만료됐거나, 서버가 거부해서 Claude Code가 로그인 정보를 지운 경우가 만료에 해당합니다. 첫 브라우저를 열기 전에 `config.toml`을 저장할 수 있는지 먼저 확인합니다. `ccam login`의 옵션은 `--expired` 하나뿐입니다.

```sh
ccam logout side
```

`ccam logout side`는 계정에서 `claude auth logout`을 실행하고 저장된 이메일을 지웁니다. 로그인 기록은 남겨 두었다가 다음 로그인 때 비교합니다. Claude Code는 로그인을 폐기하면서 그 계정에 저장한 정보를 지우는데, 여기에는 MCP 서버 로그인도 포함됩니다. 그래서 다음 경우에는 미리 경고하고 확인을 받습니다.

- 로그인에 MCP 서버 로그인이 들어 있을 때
- 계정이 실행 중일 때(실행 중인 세션도 로그아웃됩니다)
- 다른 계정 폴더에 같은 로그인 정보가 있을 때(복사한 폴더). 로그아웃하면 그쪽 로그인도 함께 폐기됩니다.

예를 들면 다음과 같습니다.

```console
$ ccam logout side
Logging out also removes side's MCP server sign-ins (linear); sign in to them again with /mcp.
Log out side? [y/N]
```

`-y`나 `--yes`를 주면 묻지 않고 로그아웃합니다. 다른 Claude 계정으로 로그인하려면 `ccam login <name>`만으로 충분하며, 이때는 MCP 로그인이 유지됩니다.

### 계정 이름 바꾸기와 삭제

```sh
ccam rename side personal
ccam remove personal
```

`ccam rename side personal`은 계정 `side`의 이름을 `personal`로 바꿉니다. 폴더, ccam이 계정 이름으로 보관하는 상태, 세션 메모가 새 이름을 따라가고, 기본 계정이었다면 그대로 기본 계정으로 남습니다. 단축 명령은 이름이 그대로이고 계속 동작합니다. 옵션은 없습니다.

`ccam remove personal`은 먼저 확인을 받습니다. 그다음 ccam이 만든 폴더라면 계정을 로그아웃하고, 폴더를 `~/.local/share/ccam/trash/` 휴지통으로 옮기고, 계정의 단축 명령을 지웁니다. `-y`나 `--yes`를 주면 묻지 않고 삭제합니다. `ccam import`로 등록한 계정은 폴더와 로그인을 그대로 남깁니다([안전장치와 예외 상황](#safety-and-edge-cases)).

두 명령 모두 Claude Code가 그 계정으로 실행 중이면 거부합니다. 무엇을 어떤 순서로 옮기는지, 폴더 이름이 그대로 남는 경우는 언제인지는 [이름 변경과 삭제](#rename-and-remove)에서 설명합니다.

### 셸 자동 완성

```sh
ccam completion zsh > "${fpath[1]}/_ccam"
```

`ccam completion zsh`는 계정 이름까지 자동 완성하는 zsh 스크립트를 출력합니다. 위 예시는 이 스크립트를 zsh `fpath`의 첫 번째 폴더에 저장합니다. `bash`, `fish`, `powershell`도 같은 방식으로 쓰고, 그 밖의 셸을 주면 `only bash, zsh, fish and powershell are supported` 오류를 냅니다.

## 동작 방식

계정을 추가하면 폴더를 만들고, 그룹에 넣고, 설정을 저장하고, 로그인하고, 단축 명령을 만드는 순서로 진행합니다. `ccam add work --shortcut ccwork`를 실행하면 ccam은 다음 단계를 거칩니다.

<!-- motion:accounts-add -->

1. 무엇을 만들기 전에 이름과 단축 명령부터 확인합니다.
2. `~/.local/share/ccam/profiles/work/`를 권한 `0700`으로 만들고, 비어 있는 가장 작은 번호를 줍니다. 그래서 삭제한 계정의 번호를 다시 씁니다. 첫 계정은 기본 계정이 됩니다.
3. 계정을 그룹에 넣고(`--group`이나 `--no-group`이 없으면 `default`. 첫 계정이 `default`를 만듭니다), 비어 있는 새 폴더를 그룹에 연결합니다. 예를 들어 `settings.json`을 `groups/default/settings.json`으로 링크합니다. 이 단계가 실패하면 새 폴더를 지웁니다. 폴더가 남아 있으면 다시 시도할 때마다 `folder already exists`로 막히기 때문입니다.
4. 계정을 `~/.config/ccam/config.toml`에 저장합니다. 임시 파일에 쓰고 `fsync`한 뒤 `rename`하므로, 도중에 멈춰도 설정 파일이 반쯤 쓰인 채로 남지 않습니다.
5. `CLAUDE_CONFIG_DIR`을 계정 폴더로 정하고 `claude auth login`을 시작합니다. 로그인 페이지에 이메일이 채워지도록 계정의 마지막 이메일을 `--email`로 넘깁니다. 로그인에 실패해도 계정은 남고, ccam이 오류를 출력하며 나중에 `ccam login work`를 실행하라고 안내합니다.
6. `profiles/work/.claude.json`에서 `oauthAccount`를 읽습니다. 여기에는 이메일, 계정·조직 ID, 조직 이름, 요금제(`claude_max`, `claude_team` …)가 들어 있습니다. 이 파일은 몇 MB나 될 수 있으므로 파일 전체를 해석하지 않고 그 키 하나만 찾아 읽습니다. 읽은 정보는 `config.toml`의 `[profile.login]`에 저장합니다.
7. `~/.local/bin/ccwork`를 ccam 바이너리에 링크합니다. ccam은 시작할 때 `argv[0]`을 `config.toml`에서 찾습니다. 링크는 `~/.local/state/ccam/shortcuts.json`에 기록합니다. 링크를 만들 수 없어도 계정은 추가되며, ccam이 이유를 알려 주고(`Could not create shortcuts: …`) 요약에 `shortcut: ccwork (not created; see above)`로 표시합니다.

로그인에는 몇 분이 걸릴 수 있고 그사이 다른 ccam 프로세스가 설정을 저장할 수도 있습니다. 그래서 기다리는 명령은 `config.toml`을 다시 읽고, 바꿀 것 하나(여기서는 이메일)만 반영해 저장합니다. `ccam remove`도 같은 이유로 확인 질문 뒤에 설정을 다시 읽습니다.

### 이름 변경과 삭제

`ccam rename`과 `ccam remove`는 계정 폴더와, ccam이 다른 곳에 계정 이름으로 보관하는 다음 항목에 작용합니다.

- `~/.local/state/ccam/last-used/<name>`
- `~/.local/state/ccam/mcp/<name>`
- 사용량 캐시 `~/.local/state/ccam/usage/<name>.json`, `<name>.statusline.json`
- 한도 기록 `<name>.limit.json`
- `~/.local/state/ccam/handoff/<name>/`의 세션 메모

`ccam remove work`는 이렇게 처리합니다.

<!-- motion:accounts-remove -->

1. `ccam remove`는 계정이 실행 중이면 먼저 거부하고, 아니면 확인을 받은 뒤 한 번 더 확인합니다(질문하는 동안 시작된 세션을 잡기 위해서입니다).
2. 무엇이든 바꾸기 전에 `config.toml`을 저장할 수 있는지 확인합니다.
3. 계정이 확장 기능을 공유하고 있으면 그룹의 `installed_plugins.json`과 `known_marketplaces.json`을 고칩니다. Claude Code는 플러그인 경로를 절대 경로로 저장하는데, 그 경로가 이 계정 폴더를 거칠 수 있기 때문입니다.
4. ccam이 만든 계정(`ccam import`로 등록한 계정이 아닌 것)은 이어서 로그아웃합니다. 계정 폴더에서 `claude auth logout`을 실행하므로, 휴지통에 유효한 로그인이 남지 않습니다(macOS라면 폴더 이름이 붙은 키체인 항목에도 남지 않습니다. 남아 있으면 나중에 같은 이름으로 만든 계정이 그대로 물려받습니다). API 키 계정이거나, 다른 계정 폴더에 같은 로그인이 있어 로그아웃하면 그쪽까지 폐기되는 경우에는 건너뜁니다. 로그아웃에 실패하면 알리고 삭제는 계속합니다.
5. 폴더를 `~/.local/share/ccam/trash/<name>-<time>/`로 옮기고, `config.toml`에서 계정을 빼고, 위 항목들을 지워 나중에 같은 이름으로 만든 계정이 물려받지 않게 하고, 단축 명령 링크를 지웁니다. `✓ side removed (folder moved to /home/you/.local/share/ccam/trash/side-20261023-212306; logged out first)`

끝내 `config.toml`을 저장하지 못하면 폴더를 휴지통에서 되돌립니다. 삭제한 계정을 되살리려면 휴지통에서 폴더를 다시 옮기고 로그인하세요.

`ccam rename`은 폴더 이름을 바꾸고, 폴더의 `plugins/`에 들어 있는 플러그인 경로를 옛 폴더에서 새 폴더로 고칩니다. 위 항목들도 새 이름으로 옮기고, 기본 계정이었다면 그대로 기본 계정으로 둡니다. 세션 메모도 고치므로 `ccam next --continue`가 메모를 계속 찾습니다. 단축 명령 이름은 그대로입니다. 플러그인 경로를 고치지 못하거나 `config.toml`을 저장하지 못하면 폴더 이름을 되돌립니다.

macOS, 그리고 Claude Code가 로그인을 자격 증명 관리자에 저장하는 Windows에서는 폴더 이름을 바꾸지 않습니다. 로그인과 MCP 로그인이 폴더 경로를 기준으로 저장되어 있어서, 폴더를 옮기면 로그아웃되기 때문입니다. 이때 설정에는 새 이름과 함께 폴더를 `folder`로 기록하고, `its folder stays …: the macOS Keychain keeps the login under the folder's path`라고 알려 줍니다.

## 안전장치와 예외 상황

- `ccam rename`과 `ccam remove`는 계정이 실행 중이면 ``work is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam work stop <id>` ends a background one)``와 함께 거부합니다. 실행 중인 세션이 폴더에 계속 쓰기 때문입니다. ccam으로 시작했든, 일반 `claude`, IDE, 백그라운드 세션과 그 데몬으로 시작했든 모두 확인합니다.
- 다른 ccam 프로세스가 그 로그인을 갱신하거나 바꾸는 중이면 `ccam rename`, `ccam remove`, `ccam logout`은 ``another ccam process is using the login of work right now (a refresh, rename, remove or logout); try again in a moment``와 함께 거부합니다.
- 다른 ccam 프로세스가 그룹을 바꾸는 중이면 `ccam rename`과 `ccam remove`는 `another ccam process is changing the groups right now; try again when it is done`로, 그룹 변경이 도중에 멈춘 상태면 ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``로 거부합니다.
- 가져온 계정에 `ccam remove`를 실행하면 일반 `claude`가 쓸 수 있도록 폴더와 로그인을 남깁니다. 그룹에 속해 있었다면 먼저 `ccam group leave`처럼 그룹에서 빠집니다. 공유하던 항목은 모두 그룹의 것을 폴더에 복사하고, 그룹의 MCP 서버는 폴더의 `.claude.json`에 넣습니다. 그런 다음 등록을 해제합니다. `✓ main unregistered (folder ... left in place; it left its groups with a copy of what they share)` ccam이 만들어 둔 `.claude.json` 백업은 `<folder>/.ccam-backup/mcp-<time>`으로 옮기고, 옮길 수 없으면 `~/.local/state/ccam/mcp/<name>/backups`에 남긴 채 그 사실을 알려 줍니다. `~/.claude`는 휴지통으로 옮기지 않습니다.
- 두 계정이 한 폴더를 쓸 수는 없습니다. `config.toml`에 같은 폴더가 두 번 나오면 설정을 불러오지 못합니다.
- `ccam add`는 `profiles/`에 같은 이름의 폴더가 이미 있으면 거부하고 `ccam import`를 안내합니다. macOS에서는 이전 버전의 ccam이 남긴 로그인이나 MCP 로그인이 새 폴더 경로로 키체인에 남아 있을 때도 멈추고, 이를 지우는 `security delete-generic-password` 명령을 알려 줍니다. `config.toml`을 저장하지 못하면 새 폴더를 다시 지웁니다.
- `ccam import`는 이미 등록된 폴더, 폴더가 아닌 경로, 이미 쓰는 이름을 거부합니다. 폴더가 `~/.claude`의 복사본(같은 로그인)이면 `~/.claude`가 등록되지 않았더라도 경고합니다.
- `ccam logout`은 계정이 실행 중이면 먼저 묻고, `ccam login`은 확인하지 않습니다.
- 로그인이 이미 끝난 뒤처럼 로그인 정보를 Claude Code에 전달할 수 없으면 이유와 함께 `ccam: could not pass the sign-in to Claude Code:`를 출력합니다. HTTP 오류라면 대개 코드가 만료된 것이니 로그인을 다시 시작하세요.

## 관련 문서

- [처음 설정하기](/docs/quick-start)
- [계정 전환](/features/launch)
- [단축 명령](/features/shortcuts)
- [계정 간 공유](/features/share)
- [API 키 계정](/features/api)

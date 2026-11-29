---
title: 공유 MCP 서버
description: "ccam mcp add, add-json, list, remove, import로 그룹마다 MCP 서버 목록을 하나로 관리하고, --mcp-config로 넘기거나 각 계정에 동기화합니다."
updated: 2026-11-29
order: 11
translation: reviewed
sourceHash: "09361c508190"
---

`ccam mcp`로 MCP 서버를 한 번만 추가하면 모든 계정에서 씁니다. 한 세션 안에서 추가한 서버는 `ccam mcp import`로 다른 계정과 나눠 쓸 수 있습니다. Claude Code는 사용자 MCP 서버를 계정의 로그인 정보와 같은 파일인 `.claude.json`에 저장하므로 이 파일은 계정끼리 공유할 수 없습니다. 그래서 ccam은 공유 서버를 그룹 파일인 `mcp.json`에 따로 두고, 실행할 때마다 그룹의 모든 계정에 넘깁니다.

## 사용법

`ccam mcp list`는 아무것도 바꾸지 않으므로 `--dry-run`을 받아들이고, `add`, `add-json`, `remove`, `import`는 이 옵션을 거부하며 아무것도 바꾸지 않습니다. 어느 명령이든 뒤에 `-h`나 `--help`를 붙이면 도움말을 보여 줍니다.

### 서버 추가하기

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>`는 로컬(stdio) 서버를 추가합니다. Claude Code가 `--` 뒤의 명령을 인자와 함께 실행합니다. `-e`나 `--env KEY=VALUE`는 그 명령에 환경 변수를 주며, 여러 번 쓸 수 있습니다.

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url`은 Claude Code가 네트워크로 접속하는 원격 서버를 추가합니다. 접속 방식은 `--transport`로 정하며, 기본값인 `http`나 `sse`를 씁니다. `--header 'Name: value'`는 토큰 같은 HTTP 헤더를 요청마다 보내며, 여러 번 쓸 수 있습니다. `add`에는 `--` 뒤의 명령이나 `--url` 중 하나가 필요하며, 둘 다 없으면 `a command to run (after --) or --url is required`로 실패합니다. `--header`는 `--url` 서버에만, `--env`는 명령 서버에만 적용됩니다.

변경은 각 계정을 다음에 실행할 때부터 적용되며, 실행 중인 세션은 시작할 때의 서버를 그대로 씁니다.

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

그룹에 이미 있는 이름으로 추가하면 정의를 바꾸고 `added` 대신 `updated`를 출력합니다. 서버는 계정이 그 그룹에 속하고 그룹이 MCP를 공유할 때만(`ccam group set <group> --add mcp`) 계정에 닿으며, 그룹이 MCP를 공유하지 않으면 `add`가 그 사실을 알려 줍니다.

### JSON으로 서버 추가하기

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json`은 `claude mcp add-json`과 같은 JSON을 받습니다. 정의는 `command`나 `url`이 있는 객체여야 합니다.

### 그룹 고르기

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g`나 `--group`은 서버를 다른 그룹에 넣습니다. 이 옵션이 없으면 `add`, `add-json`, `remove`는 계정들이 MCP를 공유하는 그룹이 하나뿐일 때 그 그룹을, 아니면 `default`를 씁니다. `import`는 항상 계정이 MCP를 공유하는 그룹을 쓰고 `list`는 모든 그룹을 보여 주므로, 둘에는 `-g`가 아무 영향이 없습니다.

### 서버 목록 보기와 삭제

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list`는 모든 그룹의 서버를 보여 줍니다.

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

그룹 목록 아래에는 다른 계정에 닿지 않는 서버를 모두 알려 줍니다.

- `only in account work: pg`: 계정이 자기만 쓰려고 추가한 서버
- `only in account side, for /home/me/code/app only: notes`: 폴더 하나용으로 추가한 서버(일반 `claude mcp add`, 아래 참고)
- `account work has its own …, used in its sessions in place of the group's`: 계정 자신의 서버 이름이 그룹 서버와 같을 때
- 이 폴더의 `.mcp.json`과, 아직 승인하지 않은 계정을 보여 주는 `waiting for approval in`
- `in no account, only in ~/.claude.json (plain claude's)`인 서버와, 이를 복사하는 [`ccam migrate --mcp`](/features/migrate) 명령

`ccam mcp remove ctx`는 그룹에서 서버를 지우고, Remote Control을 실행하면서 계정의 `.claude.json`에 만들어 둔 복사본에서도 지웁니다.

### 계정 자신의 서버 공유하기

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work`는 `work`만 가진 서버를 그 계정이 MCP를 공유하는 그룹으로 옮깁니다. 폴더 하나에서만 쓰는 서버도 포함하며, 옮긴 서버는 백업한 뒤 계정의 `.claude.json`에서 지웁니다. 그룹이 같은 이름을 다른 정의로 쓰고 있는 서버는 건너뜁니다. `--force`를 주면 이전 `mcp.json`을 저장해 둔 뒤 그룹의 정의를 바꾸고, `--keep-local`을 주면 계정의 `.claude.json`에 있는 항목을 그대로 둡니다([방식](#leaving-and-joining)).

## 동작 방식

관련 파일은 다음과 같습니다.

- `~/.local/share/ccam/groups/<group>/mcp.json`: 공유 서버. `--mcp-config`가 읽는 `{"mcpServers": {…}}` 형식입니다. 서버 항목에 API 키가 들어 있는 경우가 많으므로 권한 `0600`으로, 임시 파일에 쓴 뒤 이름을 바꾸는 방식으로 씁니다. 또 `<group>/.mcp.json.lock` 잠금을 잡은 상태에서만 쓰므로, `ccam mcp add` 두 개를 동시에 실행해도 둘 다 서버가 남습니다.
- `~/.local/share/ccam/profiles/<name>/.claude.json`: 계정의 서버가 들어 있는 Claude Code 자체 파일. ccam은 `mcpServers` 키 하나만 찾아 읽으며, 실행 경로에서 파일 전체를 해석하지 않습니다.
- `~/.local/state/ccam/mcp/<name>/`: `seen` 파일, `sync-stamp`(ccam이 쓴 사본마다 해시가 있어 아무도 손대지 않은 사본과 직접 고친 사본을 구분합니다), `sync-checked`(sync 방식이 마지막으로 본 것), `kept`(계정이 MCP 공유에서 빠질 때 남긴 서버), `.claude.json` 백업.

방식은 두 가지이며 `~/.config/ccam/config.toml`의 `mcp_strategy`로 정합니다. 기본은 플래그 방식입니다.

<!-- motion:mcp-flag -->

1. 계정의 MCP 그룹을 찾고, 그룹의 `mcp.json`을 해석하지 않은 채 `stat` 한 번으로 있는지만 확인합니다.
2. `--mcp-config=<path>`를 `claude` 바로 뒤, 내 인자보다 앞에 넣습니다. 그래서 직접 준 `--mcp-config`나 `--strict-mcp-config`가 그 위에 그대로 적용됩니다.
3. 계정의 `.claude.json`이 지난 실행 이후 바뀌었는지 확인하고, 바뀌었을 때만 서버 목록을 해석합니다.
4. 자신을 Claude Code로 바꿉니다(`exec`).

인자는 `claude` 바로 뒤, 내 인자보다 앞에 들어갑니다.

<!-- motion:launch-mcp -->

경로는 두 인자가 아니라 `--mcp-config=<path>` 한 인자로 넘깁니다. Claude Code의 `--mcp-config`는 값을 여러 개 받으므로 `claude --mcp-config a.json "prompt"`라고 쓰면 프롬프트까지 두 번째 설정 파일로 읽어 `MCP config file not found`로 실패합니다. 한 인자로 넘기면 이런 일이 없어 뒤에 프롬프트나 하위 명령을 써도 됩니다. ccam은 Claude Code와 같은 방식으로, 옵션과 그 값을 건너뛰며 인자에서 Claude Code의 하위 명령을 찾습니다. 그리고 Claude Code가 플래그를 거부하는 경우에는 넣지 않습니다. `remote-control`이나 `rc`(아래 참고), 맨 앞에 쓴 백그라운드 세션 명령(`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`), 그리고 `ccam work mcp list`, `get`, `remove`입니다. 마지막 세 명령에는 대신 그룹의 서버를 표준 오류로 알려 줍니다.

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

그 밖의 하위 명령과 모든 세션에는 플래그를 넣습니다. Claude Code는 `--mcp-config` 서버를 계정 자신의 서버에 더해 불러오며, 이름이 겹치면 `.claude.json`의 항목이 이깁니다. 플래그 방식이 `.claude.json`에 쓰는 경우는 Remote Control, 계정이 MCP 공유에서 빠지거나 다시 들어올 때([아래](#leaving-and-joining)), 그리고 `ccam mcp import`뿐입니다.

`claude remote-control`(`rc`)은 `--mcp-config`를 받지 않고, 그 세션은 서버를 `.claude.json`에서만 읽습니다. 그래서 `ccam work rc`에서는 플래그를 빼고, 터미널이면 `sync` 방식처럼 백업을 남기고 그룹의 서버를 `.claude.json`에 복사할지 묻습니다. 사본이 생길 때까지는 매번 묻고, 그 뒤에는 그룹의 `mcp.json`이 바뀌거나 복사한 서버가 사라졌을 때만 다시 묻습니다([Remote Control](/guides/remote-control#what-ccam-does)). 이렇게 복사한 서버는 이름이 겹치면 `--mcp-config`보다 이기므로, `ccam mcp add`, `add-json`, `remove`, `import`는 그룹의 다른 계정이 가진 사본도 함께 고칩니다.

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

`✓ Updated` 줄은 사본이 실제로 바뀌었을 때만 나옵니다. 이전 버전의 ccam이 만든 사본이나 `ccam migrate` 이후의 사본도 같은 방식으로 최신 상태가 됩니다.

세션 안에서 `claude mcp add`로 추가한 서버는 그 계정의 `.claude.json`에만 들어갑니다. 일반 `claude mcp add`는 로컬 범위를 쓰므로, 서버는 그 계정의 그 폴더에서만 불러와집니다(`-s user`를 주면 그 계정의 모든 폴더에서 씁니다). Claude Code가 이미 ccam 프로세스를 대신하고 있어서 ccam은 그 순간을 알 수 없으므로, 다음 실행 때 확인합니다. `seen` 파일에는 `.claude.json`의 수정 시각과 이미 알린 서버 이름이 들어 있습니다. 시각이 다르면 서버 이름을 그룹과 비교해, 새 서버마다 한 번씩 입력을 기다리지 않고 안내를 출력합니다. 두 방식 모두 같습니다.

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

계정 자신의 서버 이름이 그룹 서버와 같으면 그 계정의 세션에서는 계정 쪽이 이기므로 이것도 함께 알려 줍니다.

`mcp_strategy = "sync"`로 하면 서버가 `claude mcp list`와 `/mcp`에 일반 사용자 서버로 나오며, ccam이 실행 전에 각 계정의 `.claude.json`에 서버를 써 넣습니다.

<!-- motion:mcp-sync -->

1. 그룹 `mcp.json`의 수정 시각을 `sync-stamp`와, 계정 `.claude.json`을 마지막으로 본 상태와 비교합니다. 둘 다 그대로면 아무것도 하지 않습니다. 하나라도 바뀌었으면 그룹 서버가 모두 `.claude.json`에 남아 있는지도 확인하고, 사라진 사본은 다시 넣습니다(`put back group default's MCP servers that were gone from account work's .claude.json: ctx`).
2. Claude Code 자체 잠금, 즉 파일 옆에 `mkdir`로 만드는 `.claude.json.lock` 폴더를 잡습니다. 최대 2초까지 기다리며, Claude Code의 잠금 라이브러리처럼 10초가 넘은 잠금은 버려진 것으로 봅니다.
3. 현재 `.claude.json`을 상태 폴더의 `backups/`에 저장하고, 최신 5개만 남깁니다.
4. `mcpServers`에 그룹 서버를 모두 넣고, 전에 썼지만 그룹에서 사라진 서버는 지운 뒤, 바뀐 것이 있을 때만 원래 권한으로 파일을 원자적으로 씁니다. 바꾸거나 지우는 것은 ccam이 썼고 그 뒤로 아무도 손대지 않은 사본뿐입니다. 계정에 그룹 서버와 같은 이름의 자기 서버가 있으면 계정 쪽을 두고 한 번 알려 줍니다. `account work has its own MCP servers fs, so group default's servers with those names are not copied there`
5. 사본마다 해시를 담은 새 기록을 남기고, Claude Code는 `--mcp-config` 없이 시작합니다.

어떤 방식으로 시작했든 그 계정의 세션이 실행 중이면 `ccam: account work is already running, skipping MCP sync`를 출력하고 동기화를 건너뜁니다. Claude Code가 실행 중에 `.claude.json`을 다시 쓰기 때문입니다. 동기화에 실패하면 `ccam: MCP sync failed (launching anyway): …`를 출력하고 그대로 실행합니다.

### 빠질 때와 다시 들어올 때

MCP 공유를 멈추는 계정(`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`)은 그룹의 서버를 그대로 갖습니다. 계획이 백업을 남기고 서버를 계정의 `.claude.json`에 복사하며, 같은 이름의 계정 자신의 서버는 그대로 둡니다. `--fresh`면 아무것도 받지 않고, 계획에 더는 불러오지 않을 서버가 나옵니다. 그 서버들이 있는 그룹에 다시 들어가면 아무도 손대지 않은 사본을 지우므로, 그 뒤의 그룹 변경이 계정에 다시 반영됩니다.

`ccam mcp import`는 계정 자신의 서버를 그룹으로 옮깁니다.

<!-- motion:mcp-import -->

ccam은 계정의 서버(자신의 서버와 폴더 하나에서만 쓰는 서버)를 읽어, 키 순서와 공백을 무시하고 같은 이름의 그룹 서버와 하나씩 비교합니다. 폴더 서버는 모든 폴더에서 쓰는 그룹 서버가 되며(`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`), 한 이름에 서로 다른 폴더 정의가 둘 있으면 거부합니다. 플러그인 서버는 플러그인이 가져오므로 옮기지 않습니다. 그룹에 없거나 정의가 같은 서버는 복사합니다. 정의가 다른 서버는 건너뜁니다. 다른 모든 계정이 그룹의 정의를 쓰고 있기 때문입니다.

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

`--force`를 주면 그룹의 서버를 바꾸며, 이전 `mcp.json`은 먼저 그룹 폴더 안의 `.ccam-backup/<time>/mcp.json`에 저장합니다. 그다음 상태 폴더에 백업을 남기고 같은 잠금 아래에서, 복사한 항목을 계정의 `.claude.json`에서 지웁니다. 계정 자신의 항목과 폴더용 항목을 한 번에 씁니다. ccam은 그룹의 `mcp.json`을 읽은 순간부터 그 항목을 지울 때까지 잠금을 잡고 있으므로, 그사이 누가 그룹에서 서버를 지울 수 없습니다. 이름이 겹치면 계정 쪽 항목이 그룹 쪽보다 이기기 때문에 이렇게 해야 합니다. `--keep-local`을 주면 항목을 계정의 `.claude.json`에 그대로 둡니다.

## 안전장치와 예외 상황

- **로그인.** OAuth로 로그인하는 서버의 토큰은 서버 목록이 아니라 각 계정의 `.credentials.json`(`mcpOAuth`)에 저장되므로, 서버를 공유해도 로그인은 공유되지 않습니다. 계정마다 `/mcp`로 한 번씩 로그인하세요. ccam은 로그인을 절대 복사하지 않으며, [`ccam migrate`](/features/migrate)도 마찬가지입니다. 리프레시 토큰을 복사하면 다른 모든 보유자가 로그아웃되기 때문입니다. [`ccam ext`](/features/ext)와 `ccam doctor`는 다른 계정은 로그인했는데 이 계정은 로그인하지 않은 서버를 알려 주고, `ccam next --continue`는 새 계정에 빠진 로그인을 알려 줍니다. 그룹에는 로그인 파일이 절대 들어가지 않습니다.
- **실행 중인 계정.** `import`는 그룹에는 복사하지만 실행 중인 계정 자신의 항목은 그대로 두고 그 사실을 알립니다. 세션이 끝난 뒤 다시 실행하세요. 동기화는 실행 중인 계정을 건너뜁니다. 둘 다 ccam 없이 시작한 Claude Code 세션도 알아챕니다.
- **Remote Control용 사본.** 실행 중인 계정의 사본은 건드리지 않습니다. `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` `mcp_strategy = "sync"`라면 실행할 때마다 동기화하므로 고칠 것이 없습니다.
- **망가진 파일.** `.claude.json`이 올바른 JSON이 아니면 동기화는 파일을 건드리지 않고 오류를 알립니다. 2초 안에 잠금을 잡지 못하면 `could not lock … (Claude Code is writing the file)`을 알립니다.
- **MCP를 공유하지 않는 계정.** `import`는 거부하며, 먼저 MCP를 공유하는 그룹에 계정을 넣으라고 안내합니다(`ccam group join <group> side`).
- **그룹 이름.** `-g`에는 그룹 이름만 씁니다. 이름이 `groups/` 아래 폴더 이름이 되므로 `../x` 같은 이름은 거부합니다.

## 관련 문서

- [계정 간 공유](/features/share)
- [기존 설정 복사하기](/features/migrate)
- [ccam으로 Remote Control 사용하기](/guides/remote-control)
- [명령어 레퍼런스](/docs/commands)

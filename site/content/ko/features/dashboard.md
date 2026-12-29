---
title: 대시보드
description: "터미널에서 ccam을 실행하면 계정, 그룹, 폴더 규칙, 확장 기능, 점검 결과를 보여 주는 전체 화면 대시보드가 열립니다. 모든 변경은 계획을 먼저 보여 줍니다."
updated: 2026-12-30
order: 10
translation: machine
sourceHash: "a910039104e5"
---

표준 입력과 출력이 터미널이면 인자 없는 `ccam`은 전체 화면 대시보드를 열고, 아니면 `ccam list`를 출력합니다. 대시보드는 모든 계정의 사용량과 그룹을 보여 주고, 명령으로 하는 일을 그대로 할 수 있습니다. 실행, 계정 추가, 로그인, 그룹 변경, 폴더 규칙 설정, 백그라운드 세션 목록, 점검과 복구까지 됩니다. 계정을 실행하거나 백그라운드 세션에 붙으면 대시보드가 닫히고, 계정을 추가하거나 로그인할 때는 잠시 터미널을 넘겼다가 대시보드로 돌아옵니다.

```console
 ccam v0.14.0 · 3 accounts · 2 groups               ✔ default · ▸ this folder · • running

 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

 All accounts (2 of 3)  5-hour ████░░░░  48%   Weekly ██████░░  70%   Fable ████░░░░  49%
    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

탭 이름 아래 줄은 지금 탭이 무엇을 하는지 한 문장으로 알려 줍니다. 터미널이 넓으면 Accounts 탭에 계정마다 이메일도 나옵니다. 터미널이 약 92열 이상이면 모든 탭에서 탭 줄 끝에 [`auto_switch`](/features/auto-switch)가 켜져 있는지 표시됩니다(Linux와 macOS. Windows에서는 무시합니다). [Settings 탭](#the-settings-tab)에서 켜고 끌 수 있습니다. 켜져 있으면 Health 탭이 아직 필요한 것을 알려 줍니다. Claude Code 2.1.214 이상, 그리고 Claude 구독으로 로그인하는 모든 계정에서 켠 ccam 플러그인입니다. [우선순위](/docs/account-selection#priority)가 켜져 있는 동안에는 탭 줄에 자리가 있으면 `priority on`도 표시되고, Accounts 탭에는 `Prio` 열이 추가됩니다(없으면 `-`). 기본이 아닌 [전략](/docs/account-selection#choosing-by-usage)으로 계정을 고르는 중이면 탭 줄에 자리가 있을 때 그 이름이 `by weekly reset`, `by 5-hour reset`, `by balance` 중 하나로 표시됩니다. 터미널이 좁으면 `priority on`을 먼저 줄이고, 그다음 전략을 줄입니다.

대시보드는 열릴 때마다 백그라운드에서 GitHub에 새 ccam 릴리스가 있는지 물어봅니다. 첫 화면은 이 답을 기다리지 않으며, 오프라인이면 아무것도 표시하지 않습니다. 새 릴리스가 있으면 제목 아래 줄에서 권합니다.

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

`U`를 누르면 먼저 확인을 받은 뒤 [`ccam update`](/features/update)와 같은 방식으로 업데이트합니다. 릴리스를 SHA-256 체크섬으로 확인하고 ccam을 한 번에 교체합니다. 지금 열려 있는 대시보드는 여전히 이전 버전이므로, 종료하고 `ccam`을 다시 시작하세요. `.deb` 패키지로 설치한 ccam처럼 여기서 업데이트할 수 없으면 `ccam update`와 같은 안내를 보여 주고 제안은 그대로 남겨 둡니다.

첫 화면은 `config.toml`만 읽어 100 ms보다 훨씬 빨리 그리고, 사용량은 계정마다 답이 오는 대로 채웁니다. 한도마다 열이 따로 있습니다. 5시간 한도, 모든 모델의 주간 한도, Fable 전용 주간 한도이며, `-`는 계정에 그 한도가 없다는 뜻입니다. 각 열은 사용한 비율과 초기화까지 남은 시간(`1h 40m`, `3d 6h`)을 보여 주고, 대시보드가 열려 있는 동안 시간이 줄어듭니다. 터미널이 약 94열 이상이면 비율 앞에 막대도 그립니다. 비율은 80%에서 노란색, 100%에서 빨간색이 됩니다. `↻`는 쓰지 않은 한도 초기화권이 있는 계정이며, Claude Code의 `/limit-reset`으로 쓸 수 있습니다. ccam은 지난 사흘 안에 Claude Code가 그 계정 폴더에서 실행되며 남긴 기록으로만 이를 알 수 있으므로, 표시가 없는 계정에도 초기화권이 있을 수 있고 몇 개인지는 알 수 없습니다. 조회에 실패하면 캐시된 값을 흐리게 보여 줍니다. Claude Code가 가득 찼다고 알린 한도는 초기화될 때까지 100%로 표시됩니다.

몇 시간 쓰지 않아 액세스 토큰이 만료된 계정은 처음에 캐시된 값을 흐리게 보여 줍니다. 그동안 ccam이 [`ccam usage --refresh`](/features/usage#expired-logins)처럼 토큰을 갱신하고, 갱신이 끝나면 최신 값을 보여 줍니다. 토큰을 갱신하지 못하면 값이 흐린 채로 남고, 값이 없으면 흐린 `⚠ token expired`가 나옵니다. 예를 들어 macOS 키체인이 아니면 ccam은 실행 중인 계정의 로그인을 갱신하지 않습니다. 다른 계정 폴더에 같은 로그인이 있으면 `r`을 누를 때만 갱신합니다. 갱신하면 그 다른 계정이 로그아웃되기 때문입니다. `⚠ login expired`는 `ccam login`이 필요하다는 뜻입니다.

계정이 두 개 이상이면 표 위 줄에 모든 계정의 한도를 얼마나 썼는지 보여 줍니다. 한도마다 그 한도를 보고한 계정의 평균 비율이며, 한도에 걸린 계정은 100%로 셉니다. `All accounts (2 of 3)`은 계정 하나에 데이터가 없다는 뜻입니다(아직 불러오는 중이거나, 로그아웃했거나, API 키 계정). Fable은 Fable 한도가 있는 계정만 셉니다. 터미널이 약 75열보다 좁으면 이 줄은 막대 없이 비율만 보여 주고, 약 62열보다 좁으면 `All (2 of 3)`으로 시작합니다. 계정이 화면에 다 들어가지 않으면 이 줄과 열 제목은 계속 위에 남고, `↑ 2 more`와 `↓ 1 more`는 화면 밖에 있는 계정 수를 셉니다.

## 탭

| 탭 | 보여 주는 것 | 키 |
| --- | --- | --- |
| Accounts | 번호, 이름, 이메일, 5시간·주간·Fable 사용량과 각 초기화까지 남은 시간, 마지막 사용, 그룹. `✔`는 기본 계정, `▸`는 이 폴더의 계정, `•`는 실행 중(ccam 없이 시작한 일반 `claude`, IDE, 백그라운드 세션과 그 데몬도 포함), `↻`는 쓰지 않은 한도 초기화권이 있는 계정 | 아래 참고 |
| Agents | [`ccam agents`](/features/agents)가 보여 주는 것. 모든 계정의 백그라운드 세션과 열린 세션, 상태, 폴더, 시작 시각(아래 참고) | `enter` 붙기(`ccam attach`처럼), `x` 멈추기, `r` 다시 읽기 |
| Tokens | 모든 계정 또는 한 계정이 시간별이나 일별로 보내고 받은 토큰 수를 차트와 표로 표시(아래 참고) | `d` 시간별·일별 전환, `a` 다음 계정, `↑`/`↓` 이동, `r` 다시 세기 |
| Groups | 각 그룹이 공유하는 항목과 계정, 어느 그룹에도 없는 계정 | `enter` 편집, `n` 새로 만들기, `e` 이름 변경, `x` 삭제 |
| Folders | [`ccam folder`](/features/folder) 규칙과 여기 적용되는 규칙. 심볼릭 링크를 거쳐 폴더에 왔어도 맞게 찾습니다(새 규칙은 링크를 따라간 경로로 저장) | `n` 여기서 쓸 계정 정하기, `enter` 바꾸기, `x` 삭제 |
| Extensions | [`ccam ext`](/features/ext)가 보여 주는 것. 확장 기능마다 한 번씩 출처 그룹과 함께 나오고, `off:`는 플러그인을 켜지 않은 계정, 이 폴더에서만 쓰는 계정 자신의 서버, `This folder's project`, 어느 계정에도 속하지 않는 문제 | `r` 다시 읽기 |
| Sign-ins | 계정마다 아직 로그인해야 하는 MCP 서버와 로그인 링크, 그 상태(아래 참고) | `enter` 링크 열기, `o` 기다리는 링크 모두 열기, `p` 리디렉션 URL 붙여 넣기, `x` 건너뛰기, `r` 다시 확인 |
| Health | [`ccam doctor`](/features/doctor)의 결과를 계정마다 상자 하나로(아래 참고) | `f` 선택한 상자 복구, `F` 전체 복구(`doctor --fix`), `↑`/`↓` 상자 사이 이동 |
| Settings | [우선순위](/docs/account-selection#priority) 켜짐 여부, [사용량으로 계정을 고르는 방식](/docs/account-selection#choosing-by-usage), [`auto_switch`](/features/auto-switch) 켜짐 여부(아래 참고) | `↑`/`↓` 이동, `enter` 켜고 끄기 또는 고르기 |

`←`/`→`나 `Tab`으로 탭을 바꾸고, `?`는 지금 탭의 키를 보여 주고, `r`은 짧은 캐시를 건너뛰고 만료된 액세스 토큰을 갱신하며 사용량을 새로 고치고 Agents, Tokens, Extensions, Sign-ins, Health 탭을 다시 읽습니다. `q`나 `Esc`는 대시보드를 닫습니다. 대시보드를 닫을 때나 계정을 시작할 때, 이미 보낸 토큰 갱신이 있으면 끝날 때까지 기다립니다. 서버가 리프레시 토큰을 이미 바꿨을 수 있고, 새 로그인은 그 응답에만 들어 있기 때문입니다.

## Accounts 탭의 키

| 키 | 동작 |
| --- | --- |
| `Enter` | 선택한 계정으로 Claude Code를 시작합니다 |
| `1`–`9` | 그 번호의 계정으로 이동합니다. 12번이라면 `1` `2`를 빠르게 누릅니다. 실행은 `Enter`로만 합니다 |
| `↑`/`↓`, `k`/`j` | 이동 |
| `n` | [`ccam next --auto`](/features/next)가 고를 계정을 시작합니다([고르는 방식](/docs/account-selection#choosing-by-usage)) |
| `o` | `--continue`, `--resume`, 다른 인자, 미리 보기 같은 옵션을 골라 시작합니다 |
| `u` | 사용량 자세히 보기: 5시간·주간·모델별 한도와 초기화 시각, 쓰지 않은 한도 초기화권이 있는지, 숫자의 출처 |
| `a` | 계정 추가(아래의 마법사) |
| `l` | 다시 로그인 |
| `s` | 계정의 그룹 고르기 |
| `d` | 기본 계정으로 정하기 |
| `f` | 현재 폴더에서 이 계정 쓰기 |
| `e` | 이름 변경 |
| `c` | 단축 명령 정하기 또는 지우기 |
| `p` | [우선순위](/docs/account-selection#priority) 정하기: 1 이상, 번호가 낮을수록 먼저 씀, 비우면 없음. 우선순위는 [Settings 탭](#the-settings-tab)에서 켜 둔 동안에만 적용됨 |
| `x` | 삭제(먼저 묻고, No가 선택된 상태) |

## Health 탭

Health 탭은 열 때 [`ccam doctor`](/features/doctor)의 점검을 실행하고 같은 화면을 그립니다. 첫 줄에는 계정마다 표시가 하나씩 있고, 그 아래에 계정마다 상자가 하나씩 있습니다. 상자의 각 줄은 점검한 영역 하나이며, `Folder`, `Login`, `Share links`가 먼저 나옵니다. `✔`는 정상, `ℹ`는 정보, `⚠`는 경고, `✘`는 오류이므로 어느 계정의 어디에 문제가 있는지 한눈에 보입니다. 어느 계정에도 속하지 않는 결과는 `General` 상자에 들어갑니다.

```console
 ✘ personal   ⚠ work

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

 4 problems; f repairs the selected box, F all of them (ccam doctor --fix).
```

`↑`/`↓`로 상자 사이를 이동하며, 선택한 상자는 테두리가 강조 색으로 바뀝니다. `f`는 선택한 상자만 `ccam doctor --fix`처럼 복구합니다. 계정 상자에서는 그 계정만, `General` 상자에서는 계정에 속하지 않는 결과(플러그인 경로와 단축 명령)만 복구하고, 다른 계정은 다시 점검만 합니다. 먼저 확인을 받으며(``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``), 복구할 것이 없는 상자에서는 `nothing to repair in <name>`만 알려 줍니다. `F`는 `ccam doctor --fix`처럼 전체를 한 번에 복구하고, `r`은 다시 점검합니다.

## Agents 탭

Agents 탭은 [`ccam agents`](/features/agents)가 출력하는 것, 즉 모든 계정의 백그라운드 세션과 열린 세션을 각 세션이 속한 계정과 함께 보여 줍니다. 탭을 처음 열 때, `r`을 누를 때, 세션을 멈춘 뒤, 설정이 바뀐 뒤에 모든 계정의 Claude Code에 한꺼번에 묻고(`claude agents --json`, 각각 15초 제한), 모두 답할 때까지 `Asking every account's Claude Code for its sessions…`를 표시합니다.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Background agents and open sessions of every account; enter attaches to one.

    Account   ID        Name   State          Folder      Started
 ❯  work      -         -      open (busy)    ~/code/web  now
    personal  49ec0028  probe  blocked, idle  ~/code/app  12m

 ✘ lab: could not list its sessions: exit status 1 'claude agents --json' is
   not available in this environment.

 enter to attach · x to stop · r to reload · ? for shortcuts
```

`State`는 `ccam agents`처럼 백그라운드 세션의 상태와 프로세스가 하는 일을 보여 주며, 대화형 세션은 `open`으로 표시됩니다. 물어볼 수 없는 계정이 있으면 목록 아래 `✘` 줄에 Claude Code가 한 말을 보여 줍니다. 위의 `lab`은 에이전트 보기를 꺼 둔 계정입니다. 끝난 백그라운드 세션은 빼고 보여 주며(`ccam agents --all`로 볼 수 있음), 모든 계정이 답했는데 세션이 하나도 없으면 ``No sessions. Start one in the background with `ccam <account> --bg "…"`.``라고 알려 줍니다. 터미널이 좁으면 `Started`, `Name`, `Folder` 순으로 열을 빼고, 긴 폴더 경로는 왼쪽부터 자릅니다.

백그라운드 세션에서 `Enter`를 누르면 대시보드를 닫고 `ccam attach <id>`처럼 이 터미널에서 그 계정으로 세션을 엽니다. 대시보드로 돌아오지는 않습니다(Claude Code에서 `←`는 에이전트 보기로, `Ctrl+Z`는 셸로 갑니다). 열린 세션에는 ID가 없으므로 `Enter`와 `x`는 백그라운드 세션이 필요하다고만 알려 줍니다. `x`는 `No, keep it`이 선택된 상태로 먼저 묻습니다. ``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.`` 예를 고르면 그 계정으로 `claude stop <id>`를 실행하고 ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again``이나 멈추지 못한 이유를 알려 준 뒤 목록을 다시 읽습니다.

## Tokens 탭

Tokens 탭은 계정들이 시간마다 토큰을 얼마나 썼는지, 그리고 API 가격으로 얼마인지 보여 주므로, 언제 작업했는지와 날이 지나며 어떻게 달라지는지 알 수 있습니다. [`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)와 같은 요청을 이 컴퓨터의 대화에서 셉니다. claude.ai에서 쓴 것이나 같은 계정을 다른 컴퓨터에서 쓴 것은 포함하지 않습니다.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Tokens sent and received per hour on this computer; cost at API list prices.

 Tokens per hour · all accounts · 24h 1.0B ($1,046) · 7d 6.7B ($5,180) · counted at 14:30

 246.5M │          █
        │          █▂                 ▂     ▆                                             ▁
        │    ▁▆    ██                 █▂  ▁ █                  ▄ ▁▅▅ ▂                   ▄█
        │    ███ ▄▅██▆   ▇            ██ ▇████               ▁▂█ ███▄█   ▁           ▃▅▁ ██
        │   ▂███▅█████▄ ▅█▇         ▃▇██▅█████▅ ▆▇█         ▃███▆█████▅ ▇█▅         ▄███▇██
      0 └─────────────────────────────────────────────────────────────────────────────────▲
                12:00       12-27       12:00       12-28       12:00       12-29

    Hour          Tokens       Cost     Sent  Received  From cache  Requests
 ❯  12-29 14:00   155.2M    $181.06   154.4M    878.4k         89%       460
    12-29 13:00   122.3M    $161.37   121.6M    683.2k         87%       362
    12-29 12:00    41.1M     $94.98    40.9M    195.2k         74%       120
   ↓ 141 more

 d for days · a for one account · r to count again · ? for shortcuts
```

차트에서는 가장 최근 시간이 오른쪽에, 표에서는 맨 위에 있고, `▲`는 선택한 시간을 가리킵니다. `Tokens`는 `Sent`와 `Received`를 더한 값입니다. `Cost`는 그 토큰을 Claude API 정가로 계산한 미국 달러 금액으로, 비교용 추정치입니다. 구독은 이 금액으로 청구되지 않습니다. `Sent`는 요청에 담기는 모든 것으로, 새 입력, 프롬프트 캐시에서 읽은 것, 캐시에 쓴 것을 합칩니다. `From cache`는 그중 캐시에서 읽은 비율입니다. `d`는 시간별(최근 30일)과 일별을 전환하고, `a`는 전체 계정에서 토큰이 있는 계정 하나하나로 차례로 넘어갑니다. `?`는 어느 계정인지 알 수 없는 요청과 삭제한 계정을 나타냅니다. 터미널이 22행보다 작으면 차트 없이 표만 나옵니다.

Claude Code는 오래된 대화를 지웁니다. `cleanupPeriodDays`로 따로 정하지 않으면 30일이 지난 대화입니다. 그래서 ccam은 시간별 수치를 `~/.local/state/ccam/token-hours.json`에 보관합니다. 여기에는 시각, 계정 이름, 개수, 비용만 담기며 프롬프트나 답의 내용은 담기지 않습니다. 탭을 처음 열면 ccam이 최근 30일을 읽는데 몇 초가 걸릴 수 있고, 그다음부터는 그 뒤에 새로 생긴 것만 읽습니다. 탭을 열 때와 `r`을 누를 때 세고 백그라운드에서는 아무것도 실행되지 않으므로, 빠지는 구간이 없게 하려면 30일에 한 번 이상 탭을 여세요.

## Sign-ins 탭

MCP 서버 로그인은 계정마다 따로 하므로, 계정 다섯 개가 불러오는 서버라면 로그인도 다섯 번 해야 합니다. Sign-ins 탭은 이 로그인을 한 화면에 모두 보여 주고 대신 시작해 줍니다. 탭을 열 때와 `r`을 누를 때 ccam은 현재 폴더에서 모든 계정으로 `claude mcp list`를 한꺼번에 실행하고(각각 60초 제한), `Needs authentication`으로 보고된 서버를 남깁니다. 계정 자신의 서버, 이 폴더에서 승인한 프로젝트 서버, 플러그인 서버, claude.ai 커넥터가 여기에 해당합니다. 기본값인 `mcp_strategy = "flag"` 그룹에서만 받는 서버는 목록에 나오지 않습니다. ccam이 이런 서버를 세션을 시작할 때만 Claude Code에 넘기므로 `claude mcp list`와 `claude mcp login`에는 보이지 않기 때문입니다. `mcp_strategy = "sync"`이거나 Remote Control 때문에 계정의 `.claude.json`에 복사된 그룹 서버는 목록에 나옵니다([MCP 공유](/features/mcp#how-it-works)).

행은 `Checking 3 accounts…` 아래에 계정이 답하는 대로 나타납니다. 모든 계정이 답하면 ccam은 행마다 그 계정으로 `claude mcp login <server> --no-browser`를 실행하며, 한 번에 여섯 개까지 돌립니다. 나머지 행은 자리가 날 때까지 `queued`로 표시됩니다.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 MCP servers each account still has to sign in to; open the links to sign in.

 ❯  personal  linear                                                          ✓ signed in
    personal  plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 3:41
    side      linear                ✗ the login ended without storing a token
    work      claude.ai Gmail       https://claude.ai/api/organizations/x/m…  open link
              sign in to claude.ai as me@work.example first
    work      plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 4:11

 enter open link · o open all · p paste redirect URL · x skip · r check again
```

링크는 모두 터미널 하이퍼링크이므로 대부분의 터미널에서 Ctrl+클릭이나 Cmd+클릭으로 열 수 있습니다. `Enter`는 선택한 링크를 브라우저에서 열고, `o`는 먼저 물은 뒤 기다리는 링크를 모두 엽니다. ccam이 스스로 브라우저 탭을 여는 일은 없습니다. Claude Code는 브라우저를 5분 동안 기다리고, 상태 칸에는 남은 시간이 줄어드는 것이 보입니다. 시간이 다 되면 ccam이 로그인을 다시 시작해 행에 새 링크가 나오며, 대시보드가 열려 있는 동안 계속 그렇게 합니다.

브라우저에서 승인하면 행이 `✓ signed in`으로 바뀝니다. ccam은 로그인이 어떻게 끝났는지가 아니라 계정에 저장된 토큰을 보고 이를 판단합니다. 로그인은 먼저 그 서버의 기존 토큰을 폐기하므로, ccam은 계정에 토큰이 없는 서버에만 로그인을 시작하고 시작하기 직전에 이를 다시 확인합니다. 계정의 로그인 정보를 읽지 못하면 로그인을 시작하지 않고 그 행을 실패로 처리합니다. 토큰을 저장한 뒤 서버 주소가 바뀐 경우처럼 ccam이 로그인을 시작하기도 전에 계정에 이미 토큰이 있는 서버에는 링크가 나오지 않고, 행에 `has a token already; sign in again with /mcp in Claude Code`가 표시됩니다.

실패한 행에는 `✗`와 이유 한 줄이 나옵니다. 시작한 지 2분 30초가 안 되어 시간 초과로 끝나는 일이 세 번 연달아 일어나도 행이 이렇게 끝납니다. `x`는 다음 확인 때까지 로그인을 건너뛰고, `r`은 모든 계정을 다시 확인하며 실패했거나 건너뛴 행을 다시 시작합니다.

claude.ai 커넥터는 Claude 계정에 딸려 있으므로, 같은 Claude 계정인 계정들은 커넥터 행 하나를 함께 씁니다. 커넥터 링크로 로그인하면 그 순간 브라우저에 로그인되어 있는 claude.ai 계정에 연결되므로, 행에 어느 계정을 써야 하는지 나옵니다(`sign in to claude.ai as me@work.example first`). `o`도 커넥터 링크는 빼고 열므로 하나씩 `Enter`로 여세요. ccam은 커넥터 로그인이 끝났는지 알 수 없습니다. `Enter`로 열면 상태가 `open link`에서 `opened`로 바뀌고, 로그인된 커넥터는 다음 확인 때 목록에서 빠지며, 다음에 Claude Code를 시작할 때부터 작동합니다.

SSH로 접속한 컴퓨터에서는 브라우저가 다른 컴퓨터에서 실행됩니다. 승인하고 나면 브라우저는 열리지 않는 `http://localhost:…/callback?code=…&state=…` 주소로 이동하고, 탭에 `On a remote machine, press p and paste the address from the browser after approving.` 안내가 나옵니다. `p`는 그 주소를 받아 기다리고 있는 로그인에 넘깁니다. ccam은 먼저 그 주소가 선택한 행의 현재 링크에서 나온 것인지 확인하고, 다른 행이나 만료된 링크의 주소면 `this redirect URL belongs to another sign-in or an expired link`라며 거부합니다. 커넥터에는 붙여 넣을 주소가 없습니다.

다른 탭을 보는 동안에도 로그인은 계속 돌아갑니다. 대시보드가 닫히면 멈추며, 계정을 추가하거나 로그인하려고 터미널을 넘길 때도 멈춥니다. 확인하지 못한 계정은 목록 아래에 `could not check: claude mcp list did not finish within 1m0s` 같은 줄이 나옵니다. 로그인할 것이 없으면 탭에 `Every account is signed in to every MCP server it loads.`라고 나옵니다.

## Settings 탭

Settings 탭에는 계정 하나가 아니라 모든 계정에 적용되는 선택 사항이 모여 있습니다. `↑`/`↓`로 여섯 행 사이를 이동하고, `Enter`를 누르면 커서가 있는 행의 값이 바뀝니다. 바꿀 때마다 `config.toml`에 바로 저장되며, 상태 표시줄에 무엇이 바뀌었는지 나옵니다.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 How ccam chooses accounts and what it does at a usage limit.

 Priority
 ❯ [✔] Use priorities        lowest priority number first (p on Accounts)

 Choose accounts by
   (●) Most room now         the least 5-hour use, then weekly
   ( ) Weekly reset soonest  waste no weekly quota
   ( ) 5-hour reset soonest  waste no 5-hour quota
   ( ) Even weekly use       the most weekly quota left per day

 At a usage limit
   [ ] auto_switch           move a session to another account with room

 enter to change · ↑/↓ to move · ? for shortcuts
```

- `Use priorities`는 `use_priority`를 켜고 끕니다. 계정의 번호는 Accounts 탭의 `p`로 정하며, 번호는 이 설정이 켜져 있는 동안에만 적용됩니다([우선순위](/docs/account-selection#priority)). 상태 표시줄은 `priority is on: the lowest number with room goes first` 또는 `priority is off: accounts are chosen by usage alone`라고 알려 줍니다.
- `Choose accounts by` 아래의 네 행은 [전략](/docs/account-selection#choosing-by-usage)이며, 표시된 행이 지금 쓰는 전략입니다. 다른 행에서 `Enter`를 누르면 그 전략을 고르고 `auto_strategy`로 저장합니다. `Most room now`는 `headroom`, `Weekly reset soonest`는 `expiring-weekly`, `5-hour reset soonest`는 `expiring`, `Even weekly use`는 `balance`입니다. `headroom`이 기본값이므로 `Most room now`를 고르면 파일에서 `auto_strategy`를 지웁니다. 상태 표시줄에는 예를 들어 `accounts are now chosen by weekly reset soonest (expiring-weekly)`라고 나옵니다. 표시된 행에서 `Enter`를 누르면 아무것도 쓰지 않습니다. `config.toml`에 ccam이 모르는 `auto_strategy`가 들어 있으면 표시된 행이 없으며, 아무 행이나 고르면 그 값을 덮어씁니다.
- `auto_switch`는 같은 이름의 설정을 켜고 끕니다(Linux와 macOS). `Enter`를 누르면 바로 꺼집니다. 켤 때는 먼저 묻습니다. 세션을 계정 사이에서 옮기는 기능이고, 그것이 Anthropic의 약관에 맞는지는 사용자가 정할 일이기 때문입니다([자세히](/features/auto-switch#anthropic-s-terms)). 그 뒤에 시작하는 세션부터 적용됩니다. Windows에서는 이 설정을 무시하므로 행이 흐리게 표시되고 `ignored on Windows`라고 나오며, `Enter`를 누르면 그렇게 알려 주기만 하고 아무것도 저장하지 않습니다.

## 그룹 바꾸기

Groups 탭에서 `Enter`를 누르면 편집기가 열립니다. 왼쪽에 항목, 오른쪽에 계정이 있고, `Tab`으로 오가며 `Space`로 켜고 끕니다. 계정 중 하나가 이미 다른 그룹에서 받는 항목은 이유와 함께 흐리게 표시되고, 같은 항목을 두 번 받게 되는 계정도 마찬가지입니다. 항목 하나는 한 그룹에서만 받을 수 있습니다. `Enter`를 누르면 계획을 보여 줍니다.

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

그룹의 것과 내용이 다른 파일이 있으면 어떻게 할지(그룹 것 유지, 내 것 사용, 합치기) 먼저 묻습니다. 그다음 [`ccam group`](/features/share)과 같은 코드로 백그라운드에서 변경을 실행합니다. 설정을 먼저 저장하고, 계정마다 데이터를 차례로 옮기고, 원본은 `.ccam-backup/`으로 보냅니다. MCP 공유에서 빠지는 계정은 그룹의 서버를 자신의 `.claude.json`에 받아 둡니다.

실행 중인 계정의 데이터를 옮기게 되는 변경은 그 계정 이름과 함께 거부합니다. 계획을 열어 둔 사이에 계정이 시작됐어도 마찬가지입니다. 다른 ccam 프로세스가 그룹을 바꿔 계획이 낡았으면 `the groups changed while this plan waited; nothing was moved, make the change again`로 거부합니다. 다른 ccam 프로세스가 그룹을 바꾸는 중이면 새 변경, 이름 변경, 삭제는 `another ccam process is changing the groups right now`라고 알립니다. 도중에 멈춘 변경이 있으면 Health 탭의 `F`(또는 `ccam doctor --fix`)로 그 변경을 마칠 때까지 기다립니다.

## 계정 추가

`a`는 터미널에서 `ccam add`가 쓰는 것과 같은 마법사를 엽니다.

1. 계정 이름
2. 로그인 방식: 지금 Claude 구독으로(브라우저에서), [API 키](/features/api), 나중에 Claude 구독으로
3. API 키라면: 실행할 때마다 키를 읽을 곳(`env:NAME`이나 `command:COMMAND`), 엔드포인트, 키를 보내는 방식, 모델
4. 참여할 그룹(`default`가 선택된 상태. 그룹이 아직 없으면 `default` 그룹이 공유할 항목)
5. 원하면 단축 명령
6. 확인용 요약

`Esc`는 한 단계 뒤로 가며, 첫 단계에서는 마법사를 닫습니다.

## 계정 삭제

`x`는 아무것도 하기 전에 No가 선택된 상태로 묻고, 삭제하면 어떻게 되는지 알려 줍니다. `It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.` API 키 계정은 폐기할 로그인이 없고, 다른 계정에 같은 로그인이 있으면 로그아웃하지 않습니다. 가져온 계정은 폴더를 그대로 둡니다. `It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`

## 색

색은 Claude Code 터미널 UI의 역할별 색을 따르므로 ccam이 Claude Code 옆에서도 어색하지 않습니다. 그룹 이름은 이름에서 정한 색을 씁니다. ccam은 터미널에 배경색을 물어 밝은 테마나 어두운 테마를 고릅니다. 직접 정하려면 `config.toml` 맨 위, 첫 `[[group]]`, `[[profile]]`, `[[folder]]`보다 앞에 씁니다.

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

`-daltonized` 테마는 적록 색각 이상을 위한 것이고, `-ansi` 테마는 터미널 자체의 16색을 씁니다. `NO_COLOR`를 설정하면 색을 끕니다.

## ~/.claude에 생긴 것 복사하기

일부 도구는 스킬, 플러그인, 훅, MCP 서버를 `~/.claude`와 `~/.claude.json`에 설치합니다. 일반 `claude`는 이 파일을 읽지만 ccam 계정은 읽지 않습니다. 대시보드를 열 때마다 ccam이 백그라운드에서 이 파일들을 지난번에 본 내용과 비교합니다. 계정에 새로 전해질 것이 있으면, 다른 대화상자가 열려 있지 않을 때 한 번 묻습니다.

```console
 ──────────────────────────────────────────────────────────────────────────────
  ~/.claude changed

  Since ccam last looked, ~/.claude gained:
    skills/        new: find-skills, review
    settings.json  adds hooks.SessionStart
    MCP servers    new: linear
  Copy them into every account (personal, work, side)?

  ❯ 1. Copy into every account
    2. No, skip these changes
```

- `1`을 누르면 복사합니다. 각 항목은 그것을 공유하는 그룹으로 가므로 그룹의 모든 구성원이 한 번에 받습니다. 어떤 그룹에서도 그 항목을 받지 않는 계정은 계정 폴더로 직접 갑니다. 상태 표시줄에 어느 계정이 받았는지 나옵니다.
- `2`를 누르면 지금 `~/.claude`에 있는 내용을 기록해 두고 아무것도 복사하지 않습니다. 상태 표시줄에는 `skipped; ccam asks again when ~/.claude changes`가 나옵니다.
- `Esc`를 누르면 대화상자를 닫고 아무것도 기록하지 않으므로, 다음 대시보드에서 다시 묻습니다.

처음에는 ccam에 기록이 없으므로 대화상자 제목이 `Copy from ~/.claude`이고, `~/.claude`에는 있지만 계정에는 없는 것을 나열합니다. 바뀌는 것이 없으면 대시보드는 묻지 않습니다.

복사하는 것은 `settings.json`, `keybindings.json`, `CLAUDE.md`, `agents`, `commands`, `skills`, `plugins`, `output-styles`, `rules` 폴더, 그리고 `~/.claude.json`의 사용자 MCP 서버입니다. [그룹](/features/share)이 공유할 수 있는 항목이며 대화 기록은 빠집니다. `~/.claude`에서 지운 것을 계정에서 지우지는 않고, `hooks/`, `skills/synced/`, 로그인 토큰은 복사하지 않습니다.

- 계정이 바꾼 파일은 그대로 둡니다. ccam은 계정의 사본이 ccam이 `~/.claude`에서 마지막으로 본 것과 같을 때만 파일을 덮어씁니다. 그렇지 않으면 상태 표시줄 끝에 `1 file differs in the accounts and stays as it is`가 나옵니다. `settings.json`과 `keybindings.json`은 덮어쓰지 않고 합칩니다. 새 키를 추가하고, 값이 겹치면 계정의 값을 씁니다. 플러그인 레지스트리의 경로는 그룹 폴더나 계정 폴더를 가리키도록 바뀝니다.
- 플러그인 마켓플레이스(`plugins/marketplaces/<name>`)는 체크아웃 하나이므로 ccam은 통째로 업데이트하거나 전혀 하지 않습니다. 계정이 ccam이 `~/.claude`에서 마지막으로 본 상태 그대로 마켓플레이스 전체를 갖고 있을 때만 업데이트합니다. 계정이 파일을 하나라도 바꿨다면 마켓플레이스 전체를 계정의 상태 그대로 둡니다. ccam이 전에 본 마켓플레이스가 계정에 없으면 그 마켓플레이스는 하나도 복사하지 않습니다. `~/.claude`에 새로 생긴 마켓플레이스는 모든 계정에 들어갑니다.
- 덮어쓰거나 합치는 파일은 먼저 해당 그룹이나 계정 폴더의 `.ccam-backup/<time>/`에 복사해 둡니다.
- 실행 중인 계정의 `.claude.json`은 Claude Code도 쓸 수 있는 동안에는 쓰지 않습니다. 그 계정의 MCP 서버는 기다리고, 상태 표시줄에는 `MCP servers wait until no session runs in side`가 나옵니다. 세션이 끝난 뒤 처음 여는 대시보드에서 다시 묻습니다.
- `~/.claude`와 `~/.claude.json`은 읽기만 합니다. ccam은 기록을 `~/.local/state/ccam/claude-home.json`에 보관합니다.

## 안전장치와 예외 상황

- 대시보드는 명령과 같은 함수를 호출하므로 모든 규칙이 그대로 적용됩니다. 데이터를 옮기기 전에 계획을 보여 주고, 실행 중인 계정은 거부하고, 백업을 남기며, 로그인 토큰은 절대 계정 밖으로 나가지 않습니다.
- 대시보드에는 미리 보기가 없습니다. 이름 없이 `ccam --dry-run`을 실행하면 이 폴더의 계정이 어떻게 시작될지 보여 주고, 계정에서 `o`를 누르면 그 실행 하나를 미리 볼 수 있습니다.
- Claude Code가 시작되거나 로그인 화면이 열리기 전에 터미널을 원래대로 되돌립니다.
- 화면이 대화 상자보다 작으면 탭의 줄부터 줄이고, 줄은 감싸지 않고 `…`로 자릅니다. 화면이 낮으면 빈 줄과 탭 설명을 이어서 줄여 키 안내 줄이 계속 보이게 합니다. 40열이나 8행보다 작으면 `Too small: ccam needs 40x8 (now 36x7)`만 표시합니다.
- 변경, 삭제, 업데이트, 복구를 적용하는 중에 `Ctrl+C`를 누르면 끝날 때까지 기다리며, 상태 줄에 `ccam quits when it is done.`가 나옵니다.
- `U`로 ccam을 업데이트한 뒤에는 계정 추가나 로그인에서 대시보드로 돌아와도 업데이트 제안이 다시 나오지 않습니다.

## 관련 문서

- [계정 간 공유](/features/share)
- [계정 전환](/features/launch)
- [계정 추가](/features/accounts)
- [모든 계정 사용량 보기](/features/usage)

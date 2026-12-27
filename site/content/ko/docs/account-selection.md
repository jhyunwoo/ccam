---
title: 계정 선택 방식
description: "계정 이름을 주지 않으면 ccam이 폴더, 순서, 사용량 중 하나로 계정을 고릅니다. ccam next, --fallback, ccam pick, ccam agent, auto_switch의 선택 규칙을 설명합니다."
updated: 2026-12-27
order: 4
translation: machine
sourceHash: "c9b799d5ac8f"
---

`ccam work`나 `ccwork` 같은 단축 명령처럼 계정을 직접 지정하면 ccam은 그 계정을 시작합니다. 그 밖의 실행에서는 ccam이 세 가지 규칙 중 하나로 계정을 대신 고릅니다. 지금 있는 폴더, 순서대로 돌기, 각 계정이 한도를 얼마나 썼는지입니다. 이 페이지는 세 규칙이 어떻게 동작하는지, 어떤 명령이 어떤 규칙을 쓰는지, 계정에 줄 수 있는 우선순위, 어떤 계정은 절대 고르지 않는지를 설명합니다.

## 명령별 선택 방식

| 명령 | 고르는 방식 | 다른 조직 계정 |
| --- | --- | --- |
| `ccam -p "…"`, `ccam run`, `ccam --dry-run` | 폴더의 계정, 없으면 기본 계정([아래](#starting-without-an-account-name)) | 해당 없음: 계정이 정해져 있음 |
| `ccam next` | 마지막으로 쓴 계정의 다음 계정([순서대로 돌기](#taking-turns)) | 고를 수 있음. `--continue`를 주면 `cross_org = true`일 때만 |
| `ccam next --auto`, 대시보드의 `n` | 여유가 가장 많은 계정([사용량으로 고르기](#choosing-by-usage)) | `--cross-org`나 `cross_org = true`일 때만 |
| `ccam --fallback` | 지정한 계정이나 폴더의 계정. 그 계정이 한도에 걸리면 사용량으로 다음 계정([자세히](/features/next#run-again-at-the-limit)) | `cross_org = true`일 때만 |
| `ccam pick` | 사용량으로 고르며, 함께 시작한 작업에는 서로 다른 계정을 줌([자세히](#spreading-parallel-work)) | `--cross-org`나 `cross_org = true`일 때만 |
| `ccam agent` | 사용량으로 고르며, 자신을 부른 계정은 절대 고르지 않음(`--pane`은 예외, [herdr에서](/features/agent#in-herdr)) | `--cross-org`나 `cross_org = true`일 때만 |
| [`auto_switch`](/features/auto-switch) | 사용량으로 고르며, 조건이 더 붙음([자세히](#when-auto-switch-chooses)) | 절대 고르지 않음 |
| `relay = true`일 때의 `/ccam:switch` | 지정한 계정, 없으면 사용량으로 | 먼저 물어봄 |

**Team·Enterprise 시트.** 자동 선택(`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, 대시보드의 `n`, 그리고 켜 두었을 때의 [`auto_switch`](/features/auto-switch))은 같은 Claude Team이나 Enterprise 조직의 시트 사이에서도 계정을 바꾸며, 이는 Anthropic의 약관 위반일 수 있습니다. 이 기능에 기대기 전에 [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)를 읽고 소속 조직과 Anthropic에 확인하세요.

## 계정 이름 없이 실행할 때

계정 이름 없이 실행하면 다음 순서로 계정을 정합니다.

1. 지금 폴더나 가장 가까운 상위 폴더에 [`ccam folder`](/features/folder)로 정한 계정
2. 없으면 `ccam use`로 정한 기본 계정
3. 기본 계정도 없으면 `ccam list`에서 번호가 가장 작은 계정

계정 이름이 없는 실행은 이런 것들입니다. `ccam -p "…"`처럼 첫 인자가 Claude Code 옵션인 모든 실행, 다른 것 없이 쓴 `ccam run`과 `ccam --dry-run`, 그리고 `ccam --fallback -p "…"`의 첫 시도입니다. 대시보드(인자 없는 `ccam`)는 그 계정에 커서를 두고 열립니다.

`ccam next`는 폴더를 보지 않습니다. `ccam pick`은 어느 조직 안에서 고를지 정할 때만 폴더의 계정을 씁니다.

## 순서대로 돌기

옵션 없는 `ccam next`는 번호 순서대로 돌아가며 계정을 고릅니다. ccam으로 실행할 때마다 그 시각을 `~/.local/state/ccam/last-used/<name>`에 적어 두므로, 마지막으로 쓴 계정을 압니다. 그 계정에서 시작해 번호를 따라 앞으로 가고, 마지막 번호 다음에는 처음으로 돌아가며, 처음 만나는 로그인된 계정을 고릅니다.

<!-- motion:next-rotate -->

그림에서는 `work`를 가장 최근에 실행했으므로 그다음부터 살펴봅니다. `side`는 로그인되어 있지 않아 건너뛰고 `lab`을 고릅니다. `lab`도 로그아웃 상태였다면 처음으로 돌아가 `personal`을 골랐을 것입니다(그림의 `% len`).

- 순서대로 돌기는 출발한 계정을 다시 고르지 않습니다. 로그인된 다른 계정이 없으면 `no logged-in account other than <name>`로 멈춥니다.
- 사용량은 보지 않으므로 한도에 걸린 계정을 고를 수도 있습니다. 이를 피하려면 `--auto`를 쓰세요.
- `--continue`를 주면 대화가 있는 계정에서 출발하고, `cross_org = true`가 아니면 다른 조직의 계정은 건너뜁니다([아래](#staying-in-one-organization)).
- 미리 보기(`ccam --dry-run next`)는 실행을 기록하지 않으므로 순서가 넘어가지 않습니다.
- [우선순위](#priority)를 켜 두면 우선순위를 먼저 따라 돌고, 우선순위가 같은 계정끼리는 번호 순서로 돕니다.

## 사용량으로 고르기

`ccam next --auto`, 대시보드의 `n`, `--fallback`, `ccam pick`, `ccam agent`, `auto_switch`, 릴레이는 여유가 가장 많은 계정, 즉 한도가 가장 많이 남은 계정을 고릅니다. ccam은 [`ccam usage`](/features/usage)처럼 후보 계정의 사용량을 한꺼번에 조회하고, 계정마다 5시간 한도와 주간 한도를 봅니다. 모델을 지정하면(Claude Code, `ccam pick`, `ccam agent`에 주는 `--model`) 그 모델의 주간 한도도 따집니다(이름에 `opus`, `sonnet`, `haiku`, `fable`이 들어 있는 모델). 릴레이와 `auto_switch`는 대화가 쓰는 모델을 따집니다. `ccam next --continue --auto`를 직접 입력할 때 모델까지 따지게 하려면 `--` 뒤에 모델을 주세요(`-- --model opus`).

ccam은 계정을 세 단계로 나눕니다.

<!-- motion:next-auto -->

1. **여유(Room)**: 모든 한도가 `auto_max_usage`(기본값 100) 아래인 계정. 이 계정들 중에서 전략이 고릅니다.
2. **초과(Over)**: 100%는 아니지만 `auto_max_usage` 이상인 계정. 여유 단계에 계정이 하나도 없을 때만 쓰며, 이때는 `headroom` 전략으로 고릅니다. 작업을 여러 계정에 나눌 때는 방금 고른 계정을 뒤로 미루므로, 그 때문에 `auto_max_usage`를 넘은 계정을 고르게 될 수도 있습니다([아래](#spreading-parallel-work)).
3. **가득 참(Full)**: 한도 중 하나가 100%이거나 5시간 사용량을 알 수 없는 계정. 고르지 않습니다. 다만 `--fallback`과, 한도에 걸린 뒤 이어서 실행하는 `ccam agent`는 사용량을 알 수 없는 계정을 마지막에 시도합니다.

전략은 [대시보드](/features/dashboard)의 Settings 탭에서 고르며, `config.toml`의 `auto_strategy`로 저장됩니다. 명령 하나에만 다른 전략을 쓰려면 `--strategy`를 씁니다.

| 전략 | 고르는 계정 | 이럴 때 좋습니다 |
| --- | --- | --- |
| `headroom` (기본값) | 5시간 사용량이 가장 낮은 계정과 3%p 안쪽인 계정들 중 주간 사용량이 가장 적은 계정. 그래서 주간 사용량이 더 적으면 12%인 계정이 10%인 계정을 이기지만, 14%인 계정은 이기지 못합니다 | 지금 당장 여유가 가장 많은 계정을 쓰고 싶을 때 |
| `expiring` | 5시간 한도가 가장 먼저 초기화되는 계정 | 5시간 한도를 남김없이 쓰고 싶을 때 |
| `expiring-weekly` | 주간 한도가 가장 먼저 초기화되는 계정. 주간 초기화 시각을 모르는 계정은 맨 뒤로 가고, 동점이면 5시간 사용량으로 가립니다 | 주간 한도를 남김없이 쓰고 싶을 때 |
| `balance` | 주간 한도가 초기화될 때까지 하루당 남은 주간 사용량이 가장 많은 계정. 실행 중인 ccam 세션마다 그 계정의 몫에서 뺍니다 | 여러 세션에 걸쳐 주간 한도를 고르게 쓰고 싶을 때 |

숫자는 `ccam usage`의 규칙을 따릅니다. 60초가 안 된 숫자는 다시 쓰고, 답하지 않거나 액세스 토큰이 만료된 계정은 저장해 둔 숫자로 판단합니다. 저장된 한도 중 초기화 시각이 이미 지난 것은 0%로 칩니다. 기본값인 `live` 출처에서는 계정마다 조회에 3초를 주며, 계정을 고르면서 로그인을 갱신하지 않습니다. `usage_source = "claude"`라면 Claude Code가 직접 숫자를 조회하고(최대 20초, 토큰 만료가 가까우면 50초), 시작하면서 토큰을 갱신합니다.

Claude Code가 요청을 거부한 한도는 숫자가 어떻든 초기화될 때까지 100%로 칩니다. [ccam 플러그인](/docs/install#claude-code-plugin)이 그 한도를 기록하기 때문입니다([한도 기록](/features/usage#the-limit-record)). 그래서 방금 한도에 걸린 계정은 저장된 숫자가 오래됐더라도 초기화 전에는 다시 고르지 않습니다. 한도 초기화권을 쓴 경우(Claude Code의 `/limit-reset`)처럼, 한도에 걸린 지 5분 이상 지나 조회한 사용량에서 그 한도에 여유가 보일 때만 일찍 풀립니다.

순서대로 돌기와 달리 `--auto`는 마지막으로 쓴 계정이라도 여유가 가장 많으면 다시 고를 수 있습니다.

## 우선순위

어떤 계정을 먼저 쓸지 ccam에 알려 줄 수 있습니다. 계정에 1 이상의 정수인 우선순위를 주면 번호가 낮은 계정을 먼저 씁니다. 우선순위는 `use_priority = true`일 때만 적용되므로, 값을 지우지 않고 기능만 끌 수 있습니다. [대시보드](/features/dashboard)에서는 Accounts 탭의 `p`로 선택한 계정의 우선순위를 정하고, Settings 탭의 `Use priorities`로 우선순위를 켜고 끕니다. `config.toml`을 직접 고쳐도 됩니다.

```toml
use_priority = true

[[profile]]
name = "personal"
slot = 1
priority = 1   # used first

[[profile]]
name = "work"
slot = 2
priority = 2
```

- **사용량으로 고르기**: 여유가 있는 계정(100% 미만이고 5시간 사용량을 아는 계정) 중에서 우선순위 번호가 가장 낮은 계정만 후보가 됩니다. 계정은 가득 찰 때까지, `auto_max_usage`를 넘어서도 계속 씁니다. 그다음 `auto_max_usage`와 전략이 위에서 설명한 대로 우선순위가 같은 계정끼리 고릅니다. 가장 낮은 번호의 계정이 모두 가득 차면 다음 번호를 씁니다.
- **순서대로 돌기**: 옵션 없는 `ccam next`는 우선순위 순서로, 그다음 번호 순서로 계정을 돕니다.
- 우선순위가 없는 계정은 우선순위가 있는 모든 계정 뒤에 옵니다.
- 우선순위가 선택을 결정했다면 이유에 그렇게 나옵니다. `priority 1; 60% of its 5 hours used, the least`.
- `--fallback`은 사용량을 알 수 없는 계정을 같은 순서로 마지막에 시도합니다.
- 작업 나누기 규칙은 그대로 적용됩니다. 최근 2분 안에 고른 계정은 우선순위와 관계없이 뒤로 미룹니다.

## 고르지 않는 계정

`ccam next`, `--auto`, `--fallback`, `ccam pick`, `ccam agent`, `auto_switch`는 다음 계정을 고르지 않습니다.

- 쓸 수 있는 로그인이 없는 계정: 한 번도 로그인하지 않았거나, 로그아웃했거나, 로그인이 완전히 만료된 계정(`ccam login <name>`으로 해결합니다)
- `ccam config set <name>.auto false`나 대시보드 Accounts 탭의 `t`로 뺀 계정. `ccam <name>`으로는 여전히 시작할 수 있고, `auto_switch`도 한도에 걸린 그 계정의 세션은 계속 다른 계정으로 옮깁니다.
- Console 로그인을 포함해 API 키를 쓰는 계정. 요금제 한도가 없기 때문입니다([API 키 계정](/features/api)).
- 사용량으로 고를 때는 100%인 계정과 5시간 사용량을 알 수 없는 계정(위의 '가득 참' 단계의 예외 참고)
- `claude setup-token`이 만든 토큰을 쓰는 계정. 다른 조직을 허용한 경우는 예외이며, 토큰이 누구의 구독인지 ccam이 알 수 없기 때문입니다([setup-token 계정](/features/api#setup-token-accounts)).
- `ccam agent`라면 자신을 부른 계정(`--pane`은 예외, [herdr에서](/features/agent#in-herdr))

대시보드의 `n`과 `ccam usage`의 마지막 줄은 사용량 숫자만 보고 로그인은 확인하지 않습니다. 그래서 로그인이 만료된 계정을 가리킬 수도 있습니다. `ccam next --auto`는 그런 계정을 건너뜁니다.

## 같은 조직 안에서만 고르기

사용량으로 고를 때와 `ccam next --continue`는 떠나는 계정과 같은 종류의 계정 중에서만 고릅니다. 같은 Claude Team이나 Enterprise 조직의 시트끼리, 또는 개인 요금제(Pro, Max)끼리입니다. 그래서 회사 계정으로 하던 일이 개인 계정에서 이어지거나 그 반대가 되는 일은 없습니다. 떠나는 계정은 `--continue`라면 대화가 있는 계정, `ccam next --auto`라면 마지막으로 쓴 계정, `ccam pick`이라면 폴더의 계정, `ccam agent`라면 부른 계정, 대시보드라면 커서가 있는 계정입니다.

- ccam은 계정의 조직을 `.claude.json`에서 알아내고, 그 파일에 정보가 없으면 `ccam login`이 기록해 둔 것을 씁니다. 조직을 알 수 없는 계정은 어느 계정과도 짝이 될 수 있습니다.
- 같은 Claude 계정에 로그인된 두 폴더는 한도를 함께 쓰므로, `cross_org`를 켜도 서로를 대신하지 않습니다.
- `--cross-org`나 `config.toml`의 `cross_org = true`를 쓰면 다른 조직의 계정도 고릅니다. `--fallback`과 대시보드의 `n`은 `cross_org = true`만 따릅니다.
- `auto_switch`는 `cross_org`가 어떻든 조직을 벗어나지 않습니다.
- `/ccam:switch` 뒤에 다른 조직으로 옮길 때는 항상 사용자의 확인을 기다립니다([자세히](/features/next#inside-claude-code)).

사용량으로 고를 때 이 규칙 때문에 남는 계정이 없으면 `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``라고 알려 줍니다.

## 여러 작업에 계정 나누기

새 작업의 사용량이 숫자에 반영되기까지는 시간이 걸리므로, 함께 시작한 작업들은 모두 같은 계정을 여유가 가장 많은 계정으로 보게 됩니다. 그래서 `ccam pick`과 `ccam agent`는 고를 때마다 `~/.local/state/ccam/picks/<name>`에 기록하고, 최근 2분 안에 고른 계정을 뒤로 미룹니다. 덕분에 함께 시작한 작업은 여유 있는 계정이 충분한 한 서로 다른 계정을 받습니다. 여유 있는 계정을 모두 최근에 골랐다면 그다음 작업은 계정마다 남은 여유에 맞춰 나누며, 이때 최근에 고른 횟수도 셉니다([작동 방식](/features/pick#how-it-works)). `auto_switch`도 세션을 옮길 때 같은 방식으로 기록합니다.

선택은 잠금(`~/.local/state/ccam/picks.lock`) 아래에서 하나씩 이루어지므로, 동시에 시작한 두 스크립트도 서로의 선택을 봅니다. 고른다고 계정을 예약하지는 않으므로, 한도에 걸려도 끝까지 가야 하는 작업에는 `--fallback`을 붙이세요. `balance` 전략도 실행 중인 세션을 계정의 몫에서 빼므로 세션을 나누는 효과가 있습니다.

## auto_switch가 고를 때

[`auto_switch`](/features/auto-switch)는 `--auto`처럼 사용량으로 고르며(`auto_max_usage`, `auto_strategy`, 대화가 쓰는 모델), 떠나는 계정과 같은 종류의 계정 중에서만 고릅니다. 여기에 더해 계정이 다음 조건을 모두 갖춰야 합니다.

- Claude Code가 갱신할 수 있는 로그인으로 로그인되어 있을 것
- 같은 Claude 계정에 로그인되어 있지 않을 것
- API 키를 쓰지 않을 것
- ccam이 요금제를 알고 있을 것
- ccam의 사용량 조회로 확인되는 한, 사용량 크레딧이 꺼져 있을 것
- Claude Code에서 이 폴더를 신뢰했을 것
- 대화가 에이전트로 실행 중이라면 떠나는 계정의 에이전트를 공유할 것. `agents`와 `plugins` 폴더, `settings.json`이 각각 (그룹을 통해) 완전히 같거나 양쪽 모두 없어야 합니다.

최근 2분 안에 다른 세션이 옮겨 간 계정은 뒤로 미룹니다. 선택은 약 6초 안에 끝나야 하며, 사용량 조회가 더 오래 걸리면 세션은 그대로 남습니다. `usage_source = "claude"`라면 `auto_switch`는 저장된 숫자만으로 판단하고, 이때는 사용량 크레딧이 켜져 있는지 알 수 없으므로 꺼져 있다고 봅니다.

## 여유 있는 계정이 없을 때

사용량으로 고를 계정이 없으면 ccam은 종료 코드 75(`EX_TEMPFAIL`)로 끝나므로, 스크립트가 '나중에 다시 시도'와 실패를 구분할 수 있습니다. 순서대로 돌기는 대신 `no logged-in account other than <name>`과 함께 코드 1로 멈춥니다. 로그인된 계정이 없으면 `no logged-in account to pick`을, 모든 계정이 가득 찼거나 사용량을 알 수 없으면 `` no account with known usage and headroom (see `ccam usage`) ``를 출력합니다.

`--wait`을 주면 `ccam next --auto`, `ccam pick`, `ccam agent`는 끝내지 않고 기다립니다. 가장 먼저 풀리는 계정의 한도가 초기화될 때까지(사용량 조회에 새 한도가 보이는 초기화 30초 후까지) 기다리며 `ccam: no account has room; waiting until 15:10`을 출력하고, 그다음 다시 고릅니다. 초기화 시각을 알려 주는 계정이 없으면 10분 뒤에 다시 살펴봅니다. 값 없는 `--wait`은 최대 5시간을 기다리고, `--wait=2h`처럼 한도를 정할 수 있습니다. 값은 `=` 뒤에 씁니다. 그 안에 풀리는 계정이 없으면 75로 끝납니다. `--fallback`도 계정 이름 앞에 `--wait`을 주면 같은 방식으로 기다립니다([자세히](/features/next#run-again-at-the-limit)).

`auto_switch`는 기다리지 않습니다. 여유 있는 다른 계정이 없으면 Claude Code가 평소처럼 한도를 처리합니다([이때 보이는 것](/features/auto-switch#when-nothing-moves)).

## 설정

모든 계정에 적용되는 설정은 `config.toml` 맨 위, 첫 `[[group]]`, `[[profile]]`, `[[folder]]`보다 앞에 둡니다. 표 아래에 둔 설정은 그 표에 속하게 되므로, ccam이 실행할 때마다 경고하고 설정을 저장하는 명령은 설정을 옮길 때까지 거부합니다. 파일을 열지 않고 설정을 바꾸려면 `ccam config set <setting> <value>`를 쓰세요.

```toml
# ~/.config/ccam/config.toml
auto_max_usage = 80        # keep 20% of each account for interactive work
auto_max_weekly = 97       # a line of its own for the weekly windows
auto_strategy = "expiring" # or "headroom" (the default), "expiring-weekly" or "balance"
cross_org = false          # true: --auto, pick and agent may choose in other organizations
use_priority = true        # each account's priority = N counts (lower first)
```

| 설정 | 명령 하나에만 쓸 때 | 기본값 |
| --- | --- | --- |
| `auto_max_usage` | `--max-usage <1-100>` | 100 |
| `auto_max_weekly` | 없음 | 없음. `auto_max_usage`가 모든 구간에 적용됩니다 |
| 계정의 `max_usage` | `--max-usage <1-100>` | 없음. `auto_max_usage`가 적용됩니다 |
| 계정의 `auto` | 없음 | `true` |
| `auto_strategy` | `--strategy headroom\|expiring\|expiring-weekly\|balance` 또는 대시보드의 Settings 탭 | `headroom` |
| `cross_org` | `--cross-org` | `false` |
| `use_priority` | 없음 | `false` |

## 관련 문서

- [한도에 걸렸을 때 이어 가기](/features/next)
- [한도 도달 시 계정 자동 전환](/features/auto-switch)
- [모든 계정 사용량 보기](/features/usage)
- [스크립트용 계정 고르기](/features/pick)
- [다른 계정에 작업 맡기기](/features/agent)

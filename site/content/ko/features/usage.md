---
title: 모든 계정 사용량 보기
description: "ccam usage는 모든 Claude Code 계정의 5시간 한도, 주간 한도, 모델별 한도를 한 번에 보여 주고, ccam statusline은 Claude Code에 계정과 사용량을 표시합니다."
updated: 2026-12-30
order: 3
translation: machine
sourceHash: "2df40c687862"
---

`ccam usage`는 모든 계정이 각 한도를 얼마나 썼는지 한 번에 보여 줍니다. 5시간 한도, 주간 한도, 그리고 Fable 같은 모델별 주간 한도입니다. 긴 작업을 시작하기 전이나 Claude Code가 한도가 가깝다고 알려 줄 때, 어느 계정에 여유가 남았는지 확인하세요. `ccam statusline`은 작업하는 동안 Claude Code의 상태 표시줄에 계정 이름과 사용량을 띄웁니다. 사용량 뒤에 있는 토큰 수와 예상 비용은 `ccam ccusage`가 모든 계정의 대화에 [ccusage](https://ccusage.com)를 돌려 보여 줍니다([아래](#tokens-and-costs-ccam-ccusage)).

## 사용법

### 모든 계정 한 번에 보기

```sh
ccam usage
ccam u
```

`ccam usage`(줄여서 `ccam u`)는 모든 계정을 조회해 한도마다 얼마나 썼는지 보여 줍니다. 인자는 받지 않으며, 자기 캐시 말고는 아무것도 바꾸지 않으므로 `--dry-run`도 쓸 수 있습니다.

```console
$ ccam usage
 1 personal  9h 36m ago (cached)
   5-hour   ░░░░░░░░░░░░░░░░░░░░   0%
   Weekly   ██████████████░░░░░░  70%  resets in 2d 16h
   Fable    ██░░░░░░░░░░░░░░░░░░  12%  resets in 2d 16h
 2 work      just now (cached)
   5-hour   █████░░░░░░░░░░░░░░░  24%  resets in 2h 29m
   Weekly   ████████░░░░░░░░░░░░  41%  resets in 3d 11h
   Fable    ███████████░░░░░░░░░  55%  resets in 5d 2h
 3 side      access token expired; `ccam side` renews it when it starts
→ Most headroom: personal   (open it with ccam next --auto)
```

계정마다 번호, 이름, 숫자가 얼마나 오래된 것인지가 한 줄에 나옵니다. `(cached)`는 엔드포인트가 아니라 저장된 파일에서 가져온 숫자라는 뜻입니다. 그 아래에는 한도마다 한 줄씩 20칸짜리 막대, 비율, 초기화까지 남은 시간이 나옵니다. `5-hour`, `Weekly`(모든 모델), 그다음 `Fable` 같은 모델별 주간 한도 순서입니다. 계정에 없는 한도는 `-`로 표시합니다. 비율은 80%에서 노란색, 100%에서 빨간색이 됩니다. 터미널에서는 모든 계정이 먼저 `fetching…`으로 나오고, 답이 오는 대로 줄이 그려집니다.

Claude Code가 한도가 가득 차 요청을 거부했다면, 그 한도는 초기화될 때까지 100%로 표시됩니다. 다만 한도에 걸린 지 5분 이상 지나 조회한 사용량에 다시 여유가 보이면 그 값을 씁니다([한도 기록](#the-limit-record)).

로그인되지 않은 계정은 `not logged in → ccam login <name>`, API 키 계정은 `no limits (API)`로 표시됩니다. 만료된 로그인은 [아래](#expired-logins)에서 다룹니다.

마지막 줄은 계정이 둘 이상일 때만 나오며, [`ccam next --auto`](/features/next)가 열 계정을 거의 같은 규칙으로 알려 줍니다. `auto_max_usage`, `auto_strategy`, `use_priority = true`일 때의 [우선순위](/docs/account-selection#priority), 실행 중인 세션, 마지막으로 쓴 계정의 조직을 따지며, 한도 중 하나라도 100%인 계정은 알려 주지 않습니다([계정 선택 방식](/docs/account-selection#choosing-by-usage)). 다만 `ccam next --auto`와 달리 로그인은 확인하지 않으므로 로그인이 만료된 계정을 알려 줄 수도 있습니다. 기본 전략인 `headroom`에서는 `→ Most headroom: <name>`으로 나오고, `expiring`, `expiring-weekly`, `balance`일 때, 또는 우선순위가 계정을 정했을 때는 `→ next --auto picks personal: its 5-hour window resets first, in 1h 12m (40% of its 5 hours used)`처럼 이유를 함께 보여 줍니다. 한도에 걸렸을 때 그 계정으로 이어 가는 방법은 [한도에 걸렸을 때 이어 가기](/features/next)와 [한도 도달 시 계정 자동 전환](/features/auto-switch)을 참고하세요.

### 계속 지켜보기

```sh
ccam usage --watch
ccam usage --watch=10
```

`--watch`는 Ctrl+C를 누를 때까지 60초마다, `--watch=10`은 10초마다 결과를 다시 그립니다. 0 이하의 값도 60을 뜻합니다. 값은 `=` 뒤에 써야 하며, `--watch 10`은 안내와 함께 거부합니다.

### 여유 있는 계정 먼저 보기

```sh
ccam usage --usable-first
```

`--usable-first`는 여유 있는 계정을 먼저, 그다음 한도에 걸린 계정을 다시 쓸 수 있게 되는 시각이 빠른 순서로, 마지막에 사용량을 모르는 계정을 나열합니다. 이 옵션이 없으면 계정은 번호 순서입니다.

주간 줄 끝에 `ahead of pace`가 붙는 경우는 계정이 지나간 한 주의 비율보다 15%p 이상 더 썼을 때입니다. 한 주의 첫날에는 나오지 않습니다.

### 자세한 정보와 JSON

```sh
ccam usage -v
ccam usage --json
```

`-v`(`--verbose`)는 계정마다 숫자의 출처(사용량 엔드포인트, Claude Code, 상태 표시줄, 저장된 파일, Claude Code가 알린 사용량 한도)를 `source:` 줄로 덧붙입니다. 한도 기록이 숫자를 덮으면 `Weekly full: Claude Code reported the usage limit 1h 0m ago, so 100% until the reset` 같은 줄이 이어집니다.

`--json`은 스크립트에서 쓸 수 있도록 결과를 JSON으로 출력합니다. `name`, `slot`, `status`, `limits`(사용량 크레딧이 켜진 계정은 `credits` 포함), `source`, `at`, `error`, 그리고 한도 기록이 한도를 100%로 만들었다면 `limited`와 `limited_windows`가 들어갑니다. 계정이 없으면 `[]`를 출력합니다.

### 숫자를 가져올 곳 정하기

```sh
ccam usage --source cache
ccam usage --source claude
ccam usage --no-cache
```

`--source`는 ccam이 숫자를 가져오는 방법을 정합니다.

- `live`는 계정마다 그 로그인으로 사용량 엔드포인트에 묻습니다. `config.toml`의 `usage_source`가 따로 정하지 않았다면 기본으로 쓰는 방식입니다.
- `claude`는 Claude Code가 사용량을 조회하게 하므로 ccam은 토큰을 보내지 않습니다([아래](#usage-from-claude-code-itself)).
- `cache`는 저장된 숫자만 보여 주며 네트워크 요청을 하지 않습니다.

그 밖의 값은 `--source must be live, claude or cache`로 실패합니다. 조회한 지 60초가 지나지 않은 결과는 다시 묻지 않고 그대로 씁니다. `--no-cache`를 주면 그래도 다시 묻지만, 요청이 너무 많아 엔드포인트가 기다리라고 한 계정은 예외입니다([숫자의 출처](#where-the-numbers-come-from)).

### Claude Code에서 직접 사용량 받기

`config.toml` 맨 위(첫 `[[group]]`, `[[profile]]`, `[[folder]]`보다 앞)에 `usage_source = "claude"`를 두거나 `--source claude`를 주면, ccam은 로그인 토큰을 아예 읽지 않습니다. 계정마다 그 계정 폴더에서 `claude -p --input-format stream-json --output-format stream-json --verbose --safe-mode --no-session-persistence`를 시작하고, 표준 입력으로 Claude Code의 `get_usage` 요청을 보냅니다(Claude Code 2.1.270 이상). Claude Code가 자기 로그인으로 사용량을 조회해 5시간, 주간, 모델별 한도를 답합니다.

`--safe-mode`는 계정의 훅, MCP 서버, 플러그인이 시작되지 않게 하며, 세션도 저장되지 않습니다. 계정마다 Claude Code를 한 번(약 1초) 시작해야 하므로 `live`보다 느립니다. 계정에는 한꺼번에 물으며 각각 20초 제한을 두고, 60초 캐시도 평소처럼 적용됩니다.

액세스 토큰이 만료됐거나 5분 안에 만료되는 로그인은 50초를 줍니다. Claude Code가 시작하면서 토큰을 갱신하는데, 갱신이 도중에 끊기면 로그인을 잃을 수 있기 때문입니다. 조회를 포기할 때는 그런 갱신에 5초를 더 주고, 그다음 Claude Code에 SIGTERM으로 종료를 요청합니다. 이미 시작한 갱신이 있으면 Claude Code가 2초를 더 기다립니다(Windows에는 SIGTERM이 없어 프로세스를 강제로 끝냅니다).

로그인이 완전히 만료된 계정은 Claude Code를 시작하지 않고 `` login expired → `ccam login <name>` ``을 보여 줍니다. Claude Code는 이 요청을 실험 기능으로 표시하므로, 답하지 않게 되면 ccam이 저장된 숫자를 보여 주고 `ccam doctor`가 알려 줍니다. Claude Code가 자기 조회에 실패했다고 답하면, 한도 없는 요금제로 보지 않고 저장된 숫자와 함께 `the usage endpoint gave Claude Code no usage (it may be refusing lookups for now)`를 보여 줍니다.

`--dry-run`이면 Claude Code가 계정 폴더에 쓰기 때문에 Claude Code를 시작하지 않고 저장된 숫자를 보여 줍니다. `usage_source`에는 `live`나 `claude`를 쓰며, `cache`는 `--source`에서만 고를 수 있습니다.

### 다른 컴퓨터의 사용량

```sh
ccam usage --json | ssh laptop ccam usage import - --hold 10m
```

여러 컴퓨터가 같은 계정을 쓸 때는 한 대가 모든 컴퓨터를 대신해 사용량을 조회할 수 있습니다. `ccam usage import`는 `ccam usage --json`의 출력을 파일에서, 또는 `-`를 주면 표준 입력에서 읽고, 이메일과 조직으로 계정을 맞춥니다. 로그인은 읽지도 보내지도 않습니다. `--hold 10m`은 받는 컴퓨터가 그 계정을 10분 동안(최대 1시간) 직접 조회하지 않게 하며, `--hold 0`은 이를 끝냅니다. 1시간이 넘은 출력은 거부하고, 받는 컴퓨터에서 Claude Code가 알린 한도는 그대로 남습니다.

## 만료된 로그인

액세스 토큰은 몇 시간 동안 유효하고, Claude Code가 시작할 때 갱신합니다. Claude Code 세션이 쓰고 있는 로그인을 갱신하면 그 세션이 로그아웃될 수 있으므로 `ccam usage`는 대신 갱신하지 않습니다. 액세스 토큰이 만료된 계정은 저장된 숫자가 있으면 그 위에 ``access token expired; `ccam <name>` renews it when it starts``를 보여 줍니다. `ccam <name>`으로 한 번 시작하면 Claude Code가 토큰을 갱신하고, `--refresh`를 줘도 됩니다. [대시보드](/features/dashboard)는 `--refresh`처럼 만료된 토큰을 갱신합니다. 리프레시 토큰이 만료됐거나 서버가 거부해서 Claude Code가 로그인을 지운 경우처럼 로그인이 완전히 만료되면 `` login expired → `ccam login <name>` ``이 나오며, 새로 로그인해야 합니다.

```sh
ccam usage --refresh
```

`--refresh`는 만료된 액세스 토큰을 갱신합니다. macOS 키체인에 저장된 로그인은 ccam이 계정 폴더에서 Claude Code를 잠깐 시작해 Claude Code가 갱신하게 합니다. 그래서 실행 중인 계정과 가져온 계정에도 쓸 수 있고, 보통 몇 초(최대 50초)면 됩니다. 그 밖의 로그인은 ccam이 직접 갱신하지만, 어떤 방식으로 시작했든 Claude Code 세션이 실행 중이지 않은 계정에만 하고 가져온 `~/.claude`에는 하지 않으며, 최대 30초가 걸릴 수 있습니다([토큰 갱신](#renewing-tokens)). 로그인 토큰을 다시 쓰는 옵션이므로 `--dry-run`과 함께 쓰면 `--dry-run cannot be combined with --refresh, which rewrites login tokens`로 거부합니다.

## 상태 표시줄에 사용량 표시하기

```sh
ccam statusline install
```

이제 Claude Code의 상태 표시줄에 계정 이름과 사용량이 나옵니다. 예를 들면 다음과 같습니다.

```text
[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h
```

각 한도에는 8칸짜리 막대가 있고, 막대는 한 칸의 8분의 1 단위로 채워집니다. 그 뒤에 사용률이 나오고, `↻` 다음에 초기화까지 남은 시간(`42m`, `1h52m`, `4d3h`)이 나옵니다. 막대와 사용률은 70% 미만이면 초록색, 70%부터 노란색, 90%부터 빨간색이며, `NO_COLOR`가 설정되어 있으면 색이 없습니다. `Fable`은 계정의 Fable 주간 한도로, ccam이 계정에 저장해 둔 숫자에서 가져옵니다(상태 표시줄은 사용량 엔드포인트에 묻지 않습니다). 저장된 숫자에 Fable 한도가 있고 그 초기화 시각이 지나지 않았을 때만 나옵니다. 저장된 숫자가 1시간보다 오래됐으면 ccam이 이 항목을 흐리게 표시합니다. 다만 [한도 기록](#the-limit-record)이 100%로 잡고 있으면 흐리게 하지 않습니다. 흐린 표시는 `NO_COLOR`에서도 남아, 오래된 숫자가 최신처럼 보이지 않게 합니다. 90%부터는 `→ ccam next --auto --continue`도 함께 권하는데, 직접 쓰던 상태 표시줄 명령을 감싸고 있다면 붙지 않습니다. 계정에 이미 상태 표시줄 명령이 있으면 ccam은 그 명령을 그대로 두고 앞에 계정 이름만 붙입니다. 상태 표시줄은 숫자를 저장해 두기도 하며, `ccam usage`는 엔드포인트가 답하지 않을 때 이 숫자를 씁니다([상태 표시줄 수집기](#the-status-line-collector)).

`ccam statusline install`은 옵션이 없고, 모든 계정의 `settings.json`에 `ccam statusline` 명령을 써넣습니다. 이 명령은 표준 입력으로 Claude Code의 상태 표시줄 JSON을 읽으며, 옵션은 `--wrap <command>` 하나입니다. 기존 상태 표시줄 명령을 감싸 그 첫 출력 줄 앞에 계정 이름을 붙입니다. 둘 다 `--dry-run`은 `` --dry-run is not supported by `ccam statusline`; nothing was changed ``와 함께 거부합니다.

## 토큰과 비용: `ccam ccusage`

`ccam usage`는 계정이 각 한도를 얼마나 썼는지 보여 주고, [ccusage](https://ccusage.com)는 Claude Code의 대화 기록에서 토큰 수와 예상 비용을 셉니다. ccusage는 혼자서는 `~/.claude`와 `~/.config/claude`(또는 `CLAUDE_CONFIG_DIR`이 가리키는 폴더)에서만 Claude Code 기록을 찾으므로, 볼 수 있는 ccam 계정은 `~/.claude`에 제자리로 가져온 계정뿐입니다. `ccam ccusage`는 대화가 있는 모든 계정 폴더를 `CLAUDE_CONFIG_DIR`로 넘겨 ccusage를 실행하므로, 보고서 하나에 모든 계정이 들어갑니다.

```sh
ccam ccusage
ccam ccusage daily --breakdown
ccam ccusage claude monthly --json
```

`ccam ccusage`만 실행하면 모든 계정을 합친 ccusage의 일별 보고서를 출력합니다. ccam은 자기 옵션부터 읽고, 그 밖의 첫 인자부터는 입력한 그대로 ccusage에 넘깁니다. `daily --breakdown`은 모델별 비용을 덧붙이고, `claude monthly --json`은 Claude Code만 월별로 JSON으로 보여 줍니다. `ccam ccusage -- --help`는 ccusage 자체의 도움말을 보여 줍니다. ccam이 바꿀 수 있는 인자는 `bun x`와 `npx`에 넘기는 `--config` 하나뿐입니다(아래 참고).

```sh
ccam ccusage -a work blocks --active
ccam ccusage -a work,side weekly
```

`-a`(`--account`)는 지정한 계정만 보고서에 넣습니다. 계정 이름이나 번호를 쉼표로 구분해 쓰거나 여러 번 씁니다. `blocks --active`는 지금의 5시간 구간을 보여 주는데, 구간은 계정마다 따로 있으므로 계정 하나를 지정하세요.

`PATH`에 Bun이 있으면 ccam은 `bun x --bun ccusage`를 실행합니다. Bun은 설치해 둔 `ccusage`를 실행하거나 npm에서 내려받으며, Node.js는 시작하지 않습니다. Bun이 없으면 `ccusage`가 설치되어 있을 때 그것을 실행하고, 없으면 `npx ccusage@latest`를 실행해 내려받습니다. Bun과 `npx`는 지금 폴더가 아니라 ccam 자신의 폴더(`~/.local/state/ccam/ccusage`)에서 시작하므로, 지금 폴더의 프로젝트가 `node_modules/.bin`, `package.json`의 `bin`, `.npmrc`의 레지스트리로 실행할 것을 바꿀 수 없습니다. `ccam --dry-run ccusage`는 실행하지 않고, 그 폴더로 가는 `cd`까지 넣은 명령을 출력합니다. 셋 다 없으면 Node.js, Bun, ccusage 중 하나를 설치하라고 안내합니다. Linux와 macOS에서는 ccusage가 ccam을 대신하고, Windows에서는 ccam이 ccusage를 기다렸다가 그 종료 코드로 끝납니다. WSL에서는 Windows 드라이브에 있는 `ccusage`, `bun`, `npx`를 건너뜁니다. 그런 것은 계정 폴더 없이 Windows 프로그램으로 실행되기 때문입니다. 그곳에서 Windows `ccusage`가 먼저 잡히면 ccam이 Linux에 설치된 것을 시작하거나 Bun이 내려받게 합니다.

- 보고서에는 폴더에 대화가 있는(`projects` 폴더가 있는) 계정이 들어갑니다. 그룹으로 공유하는 대화는 한 번만 셉니다.
- `-a`로 지정한 계정이 그룹으로 대화 기록을 공유하면 그룹 전체의 대화가 함께 들어오며, ccam이 누구의 대화인지 알려 줍니다. `ccam: work shares its conversation history with personal, so the report counts their conversations too`
- 도구를 지정하지 않으면 ccusage는 Codex처럼 찾을 수 있는 다른 코딩 도구도 함께 보고합니다. `ccam ccusage claude daily`는 Claude Code만 보여 줍니다.
- ccam이 실행하는 동안 ccusage는 설정(`ccusage.json`)을 `./.ccusage`와 계정 폴더에서만 읽습니다. 다른 파일은 `--config`로 지정합니다. `ccam ccusage daily --config ~/.config/claude/ccusage.json` Bun과 `npx`는 ccam 자신의 폴더에서 시작하므로, 그 파일이 있고 따로 지정하지 않았다면 ccam이 `./.ccusage/ccusage.json`을 `--config`로 넘기고, 상대 경로로 준 `--config`는 전체 경로로 바꿔 넘깁니다. 이때 ccusage는 `--pi-path` 같은 다른 상대 경로를 ccam의 폴더 기준으로 읽으므로, 그런 경로는 전체 경로로 주세요.
- ccusage는 경로에 쉼표가 있는 폴더를 두 폴더로 읽으므로 ccam이 거부하고 그 계정을 알려 줍니다. `-a`로 그 계정을 빼세요.
- `ccusage`는 ccam 명령이므로 이름이 ccusage인 계정은 `ccam run ccusage`로 시작합니다. `ccam doctor`도 이를 알려 줍니다.

## 프롬프트별 토큰: `ccam tokens`

```sh
ccam tokens
ccam tokens --hours 72 --limit 0
ccam tokens -a work --json
```

`ccam tokens`는 이 컴퓨터의 대화에서 최근 24시간 동안 보내고 받은 토큰 수를 먼저 계정별로, 그다음 최근 프롬프트 25개마다 셉니다. `--hours`는 더 먼 과거까지 살펴보고, `--limit`는 나열할 프롬프트 수를 정하며(0이면 합계만), `-a`는 계정 하나만 봅니다. 숫자, 시각, 모델, 프로젝트 폴더 이름만 보여 주고 프롬프트나 답의 내용은 보여 주지 않습니다. 다른 프로그램이 필요 없습니다. 일별, 주별, 월별 보고서는 `ccam ccusage`로 보세요. 시간에 따른 추이는 대시보드의 [Tokens 탭](/features/dashboard#the-tokens-tab)에서 시간별, 일별 토큰 수로 볼 수 있습니다.

`COST`는 토큰을 Claude API 정가로 요청마다 계산한 미국 달러 금액입니다. 입력, 캐시 읽기, 캐시 쓰기, 출력을 답한 모델의 가격으로 셉니다. 비교용 추정치이며, 구독은 이 금액으로 청구되지 않습니다. 금액 뒤의 `+`는 ccam이 가격을 모르는 모델에 보낸 요청을 뺐다는 뜻이고, `-`는 모든 요청이 그렇다는 뜻입니다. 가격은 ccam에 들어 있으므로 새 모델의 가격은 `ccam update`로 받습니다.

계정끼리 대화 기록을 공유하면 ccam은 Claude Code가 대화에 적은 계정과, 자기가 옮긴 대화마다 남긴 기록을 따릅니다. 둘 다 계정을 알려 주지 않는 요청은 `?`로 나옵니다. 다른 계정으로 직접 이어 간 대화는 처음 시작한 계정의 몫으로 셉니다.

## 동작 방식

### 숫자의 출처

숫자는 세 곳에서 옵니다.

- Anthropic의 사용량 엔드포인트 `GET https://api.anthropic.com/api/oauth/usage`를 계정마다 자기 로그인으로 호출한 결과. 공개 문서가 없는 엔드포인트라 바뀔 수 있으며, 형식이 바뀌면 `ccam doctor`가 알려 줍니다.
- Claude Code가 상태 표시줄 명령에 넘기는 값. `ccam statusline`이 저장합니다.
- `usage_source = "claude"`일 때 Claude Code가 직접 조회한 값([위 참고](#usage-from-claude-code-itself)).

ccam은 모든 계정을 한꺼번에, 계정마다 따로 조회하고, 답이 오는 대로 그 계정의 줄을 다시 그립니다. 연결에는 2초까지 기다리고, 계정마다 전체 3초를 줍니다. 실패하거나 제때 답하지 않은 계정은 저장된 숫자를 보여 주므로, 느린 계정 하나가 다른 계정을 붙잡지 않습니다. 리디렉션을 따라가면 토큰이 다른 곳으로 갈 수 있으므로 따라가지 않으며, 답은 1 MB까지만 읽습니다.

<!-- motion:usage-fetch -->

`personal`과 `work`는 제때 답해 실시간 숫자를 보여 줍니다. `side`는 3초보다 오래 걸려서 대신 저장된 숫자를 보여 줍니다. 그다음 ccam이 계정마다 블록을 그리고, 마지막 줄에 나올 계정을 고릅니다.

계정 하나에 대해서는 다음 순서로 확인합니다.

<!-- motion:usage-cache -->

1. `--source cache`면 바로 저장된 숫자로 갑니다.
2. `--no-cache`가 아니면, `~/.local/state/ccam/usage/<name>.json`에 60초가 안 된 실시간 결과가 있으면 그 결과를 지금 시각 기준으로 씁니다. 그사이 초기화된 한도는 0%로 보고, 시계보다 앞선 날짜의 파일은 새것으로 치지 않습니다. 그래서 `ccam usage`를 연달아 두 번 실행해도 요청은 계정마다 한 번입니다.
3. `.credentials.json`(또는 macOS 키체인)에서 로그인을 바꾸지 않고 읽되, `claudeAiOauth` 부분만 읽습니다. 구독 로그인이 없으면 `not logged in`이고, `.claude.json`에 API 키가 있으면 `no limits (API)`입니다. 리프레시 토큰이 만료됐거나 Claude Code가 지운 로그인은 `` login expired → `ccam login <name>` ``으로 표시하고 조회하지 않습니다.
4. 만료된 액세스 토큰은 쓰지 않습니다. `--refresh`가 없으면 저장된 숫자와 함께 ``access token expired; `ccam <name>` renews it when it starts``를 보여 줍니다.
5. 그 밖의 경우에는 엔드포인트를 호출합니다. 401이나 403은 만료된 로그인으로 보고(`login expired: authentication failed (401)`), 다른 상태 코드나 읽을 수 없는 답은 오류로 보며, 둘 다 저장된 숫자로 대신합니다. Ctrl+C로 중단한 조회는 `cancelled`로 표시합니다. 429는 그 계정에 대한 요청이 너무 많았다는 뜻입니다. 그러면 다시 물어볼 시각(`Retry-After`, 없으면 5분, 최대 1시간)을 `<name>.pause`에 쓰고, `rate limited by the usage endpoint; asking again after 15:10`과 함께 저장된 숫자를 보여 주며, 그때까지는 `--no-cache`여도 그 계정의 엔드포인트를 호출하지 않습니다. 바로 다시 물으면 요청 제한이 길어질 뿐이기 때문입니다.
6. 제대로 된 답은 조회 시각과 함께 `<name>.json`에 씁니다.

저장된 숫자를 쓸 때는 가장 최근에 저장한 조회 결과(`<name>.json`, 또는 Claude Code가 조회한 `<name>.claude.json`)를 가져오고, 그보다 나중에 쓴 `<name>.statusline.json`이 있으면 상태 표시줄의 5시간·주간 한도를 그 위에 덮습니다. 상태 표시줄에 없는 모델별 한도는 조회 결과에 저장된 그대로 둡니다. 숫자를 저장한 뒤 초기화된 한도는 이전 비율이 더는 맞지 않으므로 0%로 보여 줍니다. 위 예에서 `personal`이 초기화 시각 없이 `0%`로 나온 이유입니다.

엔드포인트의 답 형식은 두 가지입니다. 새 형식은 `session`(5시간), `weekly_all`, `weekly_scoped`(모델별) 항목이 담긴 `limits` 배열이고, 이전 형식은 `five_hour`, `seven_day`, `seven_day_opus`, `seven_day_sonnet` 객체입니다. ccam은 둘 다 읽으며, `limits` 배열을 우선하고 그 배열에 없는 것은 이전 객체로 채웁니다. 한도가 하나도 없는 답은 형식이 바뀐 것으로 보고, `ccam doctor`가 알려 줍니다.

### 한도 기록

Claude Code가 사용량 한도에서 턴을 멈추면 [ccam 플러그인](/docs/install#claude-code-plugin)의 훅이 대화에서 거부된 요청을 읽습니다. 어느 한도(5시간, 주간, Opus, Sonnet, Fable)가 가득 찼고 언제 초기화되는지를 `~/.local/state/ccam/usage/<name>.limit.json`에 씁니다. ccam은 모든 출처에서 알게 된 것 위에 이 기록을 덮어씌웁니다. 기록에 있는 한도는 저장된 숫자가 아무리 오래됐거나 낮아도 초기화 전까지 100%로 치므로, `ccam next --auto`, `ccam pick`, `--fallback`, [`auto_switch`](/features/auto-switch)가 그 전에는 그 계정을 다시 고르지 않습니다.

한도 초기화권을 쓸 때(Claude Code의 `/limit-reset`)처럼 한도가 초기화 시각보다 일찍 풀릴 수도 있습니다. 그래서 한도에 걸린 지 5분 이상 지나 ccam이나 Claude Code가 사용량 엔드포인트를 조회했는데 그 한도가 100% 아래로 나오면, 그 한도에 대해서는 조회 결과가 기록보다 우선합니다. 상태 표시줄 값은 여기에 해당하지 않습니다. 5분을 두는 이유는, 방금 거부된 계정이 아직 한도를 반영하지 못한 숫자 때문에 다시 선택되는 일을 막기 위해서입니다.

다른 정보가 없으면 기록만으로 계정을 보여 줍니다(`-v`를 주면 `source: the usage limit Claude Code reported`). 훅은 무인 세션(`-p` 실행과 백그라운드 세션)에는 기록을 남기지 않지만, `ccam agent`는 자기 실행이 걸린 한도를 기록합니다. 사용량이 바닥났거나 그룹 한도가 $0인 경우처럼 조직이 건 중지도 기록하지 않습니다. 관리자가 언제든 풀 수 있기 때문입니다. 다른 Claude 계정으로 `ccam login`하면 기록이 지워지며, 파일을 지워도 됩니다.

### 토큰 갱신

리프레시 토큰은 갱신할 때마다 바뀝니다. 갱신하면 새 리프레시 토큰을 받고 이전 것은 무효가 됩니다. 같은 계정으로 Claude Code가 실행 중일 때 ccam이 로그인을 갱신하면 그 세션이 로그아웃됩니다. 그래서 `ccam usage`는 토큰을 읽기만 하고 쓰지 않으며, `--refresh`를 줄 때만 예외입니다.

ccam은 macOS 키체인에 절대 쓰지 않습니다. 키체인에 있는 로그인이 만료됐으면 [위](#usage-from-claude-code-itself)에서 설명한 요청으로 계정 폴더에서 Claude Code를 시작합니다. Claude Code가 시작하면서 자기 잠금 아래에서 로그인을 갱신하므로, 그 계정에서 실행 중인 세션은 로그인이 유지됩니다. 그다음 ccam이 갱신된 토큰으로 사용량 엔드포인트에 묻습니다. 한 로그인의 갱신은 한 번에 하나만 실행되고, 그동안 `ccam rename`, `remove`, `logout`은 거부합니다. Ctrl+C를 누르면 이미 시작한 갱신에 5초를 더 주고 나서 Claude Code에 종료를 요청합니다. 그 뒤에도 로그인이 만료된 상태이면 계정에 `token not renewed: still expired after running Claude Code`이 나옵니다.

`.credentials.json`에 있는 로그인은 ccam이 다음과 같이 갱신합니다.

1. `ccam import`로 제자리에 등록한 계정은 거부합니다. ccam이 모르는 사이에 일반 `claude`가 그 로그인을 쓸 수 있기 때문입니다.
2. 잠금 파일 `~/.local/state/ccam/locks/profile-<name>.refresh.lock`을 잡아 두 ccam 프로세스가 같은 토큰을 함께 갱신하지 않게 합니다. 잠금이 잡혀 있는 동안 그 계정은 `token not renewed: another ccam process is using this login right now (a refresh, rename, remove or logout)`로 표시됩니다. `ccam rename`, `remove`, `logout`도 이 잠금을 잡으며, 갱신이 진행 중이면 거부합니다.
3. 잠금을 잡은 상태에서, 어떤 방식으로 시작했든(ccam, 일반 `claude`, IDE, 백그라운드 세션과 로그인을 직접 갱신하는 그 데몬) 계정의 세션이 실행 중이면 거부하고, 다른 프로세스가 이미 토큰을 갱신했다면 요청을 건너뜁니다.
4. Claude Code가 계정 폴더에 자기 갱신 잠금(`.oauth_refresh.lock`, `<folder>.lock`)을 잡고 있으면 아무것도 보내지 않습니다. 바로 그때 Claude Code가 그 로그인을 갱신하고 있다는 뜻이기 때문입니다.
5. 리프레시 토큰을 토큰 엔드포인트로 보내고, Claude Code가 자기 갱신에 주는 것과 같은 30초까지 답을 기다립니다. 한번 보낸 요청은 Ctrl+C로도 중단하지 않습니다. 서버가 이미 리프레시 토큰을 바꿨을 수 있고, 새 로그인은 그 응답에만 들어 있기 때문입니다. Ctrl+C나 행업은 다른 조회를 끝내며, ccam은 답을 저장한 뒤 끝납니다(Ctrl+C 뒤에는 130).
6. Claude Code의 쓰기 잠금(`.storage-write.lock`) 아래에서, 그 시점의 `.credentials.json`에서 토큰 필드만 바꿔 저장합니다. 그사이 Claude Code가 쓴 것(MCP 로그인 등)은 그대로 두고, 그사이 Claude Code가 갱신한 로그인은 유지하며, 로그아웃을 되돌리지도 않습니다. 답에 새 리프레시 토큰의 수명이 있으면 Claude Code처럼 `refreshTokenExpiresAt`으로 저장합니다.

갱신이 되지 않으면 계정 줄이나 저장된 숫자 위에 이유를 보여 줍니다. 예를 들어 `token not renewed: a session is running`이 나오고, 요청은 보냈는데 답을 쓰거나 저장하지 못했다면 `login may be lost: …`와 함께, 그 뒤 Claude Code가 로그인을 요구하면 `ccam login <name>`을 실행하라고 안내합니다.

### 상태 표시줄 수집기

Claude Code는 상태 표시줄 명령을 실행하며 JSON 문서를 파이프로 넘깁니다. ccam은 여기서 모델 이름과 `rate_limits`를 읽습니다.

<!-- motion:usage-statusline -->

1. ccam이 Claude Code를 시작할 때 설정하는 `CCAM_PROFILE`로 계정을 찾고, 없으면 `CLAUDE_CONFIG_DIR`을 계정 폴더와 맞춰 봅니다.
2. `rate_limits.five_hour`와 `rate_limits.seven_day`를 읽습니다. API 키 계정이거나 세션의 첫 답이 오기 전에는 JSON에 요청 한도 정보가 없으므로 아무것도 저장하지 않습니다.
3. `~/.local/state/ccam/usage/<name>.statusline.json`을 씁니다. `ccam usage`는 엔드포인트가 답하지 않을 때 이 파일을 씁니다.
4. `[name] model  5h <bar> N% ↻<left>  7d <bar> N% ↻<left>`를 출력합니다. 모델을 알 수 없으면 모델을, 사용량을 알 수 없는 한도는 그 한도를 뺍니다. 저장된 숫자에 Fable 한도가 있고 초기화 시각이 지나지 않았으면 그 뒤에 `Fable <bar> N% ↻<left>`가 붙습니다. 한도의 앞으로 올 초기화 시각을 알 수 없으면 `↻` 부분을 뺍니다. `--wrap`이 있으면 같은 입력으로 내 명령을 `sh -c`로 실행하고, Claude Code가 상태 표시줄을 보여 주는 방식대로 그 출력을 내보냅니다. 비어 있지 않은 줄을 모두 출력하고 첫 줄 앞에 `[name]`을 붙입니다. 명령이 실패하면 계정 이름만 보여 줍니다. Windows에서는 Claude Code와 같은 방식으로, Git Bash가 있으면 Git Bash로, 없으면 PowerShell로 명령을 실행합니다.
5. 5시간이나 주간 사용량이 90% 이상이고 다른 계정이 있으면 그 줄 아래 두 번째 줄에 `→ ccam next --auto --continue`를 보여 줍니다. 예를 들면 `[work] Opus  5h ███████▌ 93% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`입니다. 감싼 명령의 출력에는 이 안내를 붙이지 않습니다.

감싼 명령에는 따로 제한 시간이 없습니다. Claude Code가 상태 표시줄 명령에 10분을 주고, 더 새 업데이트가 시작되면 이전 실행을 멈추기 때문에, 느린 명령도 ccam이 없을 때와 똑같이 보입니다. Claude Code가 ccam을 끝내면 감싼 명령도 함께 끝납니다(Linux와 macOS에서는 그 명령이 시작한 모든 프로세스까지).

`ccam statusline install`은 각 계정의 `settings.json`에 `statusLine`을 쓰며, `padding`, `refreshInterval`, `hideVimModeIndicator` 같은 객체의 다른 키는 그대로 둡니다. 계정에 이미 상태 표시줄 명령이 있으면 `--wrap '<old command>'`로 감싸 그대로 쓰며, Windows에서는 두 셸 모두에서 따옴표가 필요 없는 `--wrap-base64 <base64>`로 감쌉니다. 상태 표시줄이 이미 ccam을 실행하고 있으면(다른 경로에서, 또는 이전 버전이 쓴 따옴표 방식으로) 감싸지 않고 바꾸며, 감싸고 있던 명령은 그대로 둡니다.

Windows에서는 ccam 경로를 슬래시와 홈 폴더를 뜻하는 `~`로 씁니다(`~/.local/bin/ccam.exe statusline`). Git Bash와 PowerShell이 모두 알아듣는 형식입니다. 따옴표가 필요한 경로는 Claude Code가 쓰는 셸에 맞춰 전체 경로로 씁니다. Git Bash는 `'…'`, PowerShell은 `& '…'`입니다. 그룹으로 공유하는 `settings.json`은 링크를 통해 한 번만 쓰므로 그룹의 모든 계정에 적용됩니다. 다시 실행하면 이미 ccam을 쓰는 파일에는 `(already set)`을 출력합니다.

## 안전장치와 예외 상황

- `ccam usage`는 `--refresh`를 주지 않는 한 토큰 파일을 바꾸지 않습니다. 액세스 토큰이 만료됐으면 `ccam <name>`으로 계정을 한 번 실행하세요. Claude Code가 갱신합니다. 로그인이 완전히 만료됐으면 `ccam login <name>`이 필요합니다.
- `--refresh`는 실행 중인 계정(ccam 없이 시작한 Claude Code 포함)이나 가져온 계정의 로그인 파일은 건드리지 않고, 키체인 로그인은 Claude Code에 맡깁니다. 갱신을 거부하면 저장된 숫자와 이유(`token not renewed: …`)를 보여 줍니다.
- 사용량 엔드포인트는 공개 문서가 없어 바뀔 수 있습니다. 바뀌어도 저장된 숫자는 계속 보이고, `ccam doctor`가 형식 변경을 알려 줍니다.
- 저장된 숫자도 답도 없으면 계정 줄에 `lookup failed:`와 이유가 나옵니다. 예를 들어 `--source cache`라면 `no saved usage`입니다.
- 캐시 파일에는 비율과 초기화 시각만 들어 있고, 토큰은 절대 들어 있지 않습니다.

## 관련 문서

- [계정 선택 방식](/docs/account-selection)
- [한도에 걸렸을 때 이어 가기](/features/next)
- [한도 도달 시 계정 자동 전환](/features/auto-switch)
- [Claude Code 사용량 한도에 걸렸을 때 할 일](/guides/usage-limit-workflow)
- [명령어 레퍼런스](/docs/commands)

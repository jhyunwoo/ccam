---
title: 스크립트용 계정 고르기
description: "ccam pick은 스크립트에 여유가 가장 많은 계정을 알려 주고, 함께 시작한 작업에는 서로 다른 계정을 주며, 여유 있는 계정이 없으면 75로 끝납니다."
updated: 2026-12-26
order: 13
translation: reviewed
sourceHash: "7a4df80bbca1"
---

`ccam pick`은 로그인된 계정 중 여유가 가장 많은 계정의 이름을 출력하므로, 스크립트가 그 계정으로 Claude Code를 시작할 수 있습니다. 동시에 시작한 작업은 여유 있는 계정이 충분한 한 저마다 다른 계정을 받습니다. 그래서 `claude -p` 작업 여러 개가 한 계정만 바닥내지 않고 여러 계정에 나뉩니다.

## 사용법

### 고른 계정으로 작업 시작하기

```sh
ccam "$(ccam pick)" -p "fix the failing tests"
```

`ccam pick`은 계정 이름만 출력하므로 `ccam "$(ccam pick)"`으로 그 계정의 Claude Code를 시작할 수 있습니다. 종료 코드는 표준 출력에 이름을 냈으면 `0`, 여유 있는 계정이 없거나 로그인된 계정이 없으면 `75`(`EX_TEMPFAIL`), 잘못된 옵션 같은 그 밖의 오류면 `1`입니다. 스크립트에서는 `75`를 확인하거나, `--wait`(아래)로 작업이 기다리게 하세요.

**Team·Enterprise 시트.** 자동 계정 선택(`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, 대시보드의 `n`, 그리고 켜 두었을 때의 [`auto_switch`](/features/auto-switch))은 같은 Claude Team이나 Enterprise 조직의 시트 사이에서도 계정을 바꾸며, 이는 Anthropic의 약관 위반일 수 있습니다. 이 기능에 기대기 전에 [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)를 읽고 소속 조직과 Anthropic에 확인하세요.

### 병렬 작업 나누기

```sh
for task in parse lint docs; do
  ccam "$(ccam pick)" -p "do the $task task" > "$task.json" &
done; wait
```

`ccam pick`은 고른 계정을 2분 동안 기억하고, 그동안 다른 계정에 여유가 있으면 다음에 고를 때 그 계정을 뺍니다. 그래서 여유 있는 계정이 셋이면 위의 세 작업은 서로 다른 세 계정에서 시작합니다([동작 방식](#how-it-works)).

### 계정을 고른 이유 보기

```sh
ccam pick --json
```

`--json`은 계정, 5시간·주간 사용량, 숫자의 출처, 고른 이유를 출력합니다.

```console
$ ccam pick --json
{
  "name": "work",
  "slot": 2,
  "email": "dev@company.com",
  "five_hour": { "percent": 12, "resets_at": "2026-10-20T15:10:00Z", "known": true },
  "weekly": { "percent": 41, "resets_at": "2026-10-24T09:00:00Z", "known": true },
  "source": "live",
  "reason": "12% of its 5 hours used, the least"
}
```

### 고르는 방식 바꾸기

```sh
ccam pick --model opus
ccam pick --max-usage 80 --strategy expiring
ccam pick --strategy balance
ccam pick --cross-org
```

- `--model <model>`: `opus`처럼 그 모델의 주간 한도도 따집니다. 그래서 Opus 한도를 다 쓴 계정은 Opus 작업에 고르지 않습니다.
- `--max-usage <1-100>`: 사용량이 이 값보다 낮은 계정을 먼저 고릅니다. 옵션이 없으면 `auto_max_usage` 설정값을, 설정도 없으면 100을 씁니다.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom`은 5시간 사용량이 가장 낮은 계정과 3%p 안쪽인 계정 중 주간 사용량이 가장 적은 계정을, `expiring`은 5시간 한도가 가장 먼저 초기화되는 계정을, `expiring-weekly`는 주간 한도가 가장 먼저 초기화되는 계정을, `balance`는 하루당 남은 주간 사용량이 가장 많은 계정을 고르며 실행 중인 세션이 적은 계정을 앞에 둡니다. 옵션이 없으면 `auto_strategy` 설정값을, 설정도 없으면 `headroom`을 씁니다.
- `--cross-org`: 다른 조직의 계정도 고릅니다. 옵션이 없으면 `cross_org`를 따르며, 따로 켜지 않았다면 꺼져 있습니다.

`ccam --dry-run pick`은 같은 방식으로 고르지만 고른 결과를 기록하지 않으므로, 다음에 고를 때 같은 계정이 다시 나올 수 있습니다.

### 여유 있는 계정이 없을 때

```sh
ccam pick --wait=2h
ccam --fallback "$(ccam pick)" -p "…"
```

`--wait`는 종료 코드 75로 끝내지 않고 첫 계정이 초기화될 때까지 기다립니다. 최대 5시간, 또는 지정한 시간만큼 기다립니다. 값은 `=` 뒤에 써야 하며, `--wait 30m`은 `--wait takes its value after '=': --wait=30m`라는 안내와 함께 거부합니다.

작업 도중에 계정이 한도에 걸리면, 계정 이름 앞에 붙인 `--fallback`이 다른 계정으로 작업을 다시 실행합니다([한도에서 다시 실행](/features/next#run-again-at-the-limit)).

## 동작 방식

1. 이 폴더에서 시작되는 계정과 같은 조직의 로그인된 계정을 모읍니다([조직](/docs/account-selection#staying-in-one-organization) 참고). API 키 계정과 Console 로그인은 한도가 없으므로 빼고, 그 계정과 같은 Claude 계정에 로그인된 폴더도 뺍니다.
2. 잠금(`~/.local/state/ccam/picks.lock`)을 잡으므로 동시에 들어온 선택 요청도 하나씩 차례로 처리됩니다.
3. `ccam usage`와 같은 방식으로 60초 캐시를 쓰며 모든 계정의 사용량을 한꺼번에 조회합니다. Claude Code가 가득 찼다고 알린 한도는 초기화될 때까지 100%로 칩니다([한도 기록](/features/usage#the-limit-record)). 그래서 방금 한도에 걸린 계정은 저장된 숫자에 여유가 남아 있어도 빠집니다.
4. 최근 2분 안에 `ccam pick`이나 `ccam agent`가 골랐거나 [`auto_switch`](/features/auto-switch)가 세션을 옮겨 간 계정(`~/.local/state/ccam/picks/<name>`. 시각이 미래로 찍힌 기록은 세지 않음)은 먼저 빼고, 나머지에서 `ccam next --auto`의 [고르는 규칙](/docs/account-selection#choosing-by-usage)으로 고릅니다. `auto_max_usage` 아래인 계정을 먼저 보고, 전략에 따라 고르며, 100%인 계정은 고르지 않습니다. 이 때문에 원래 규칙대로라면 골랐을 계정을 건너뛰면 `--json`의 `reason`에 그 사실이 나옵니다. `30% of its 5 hours used; work was picked a moment ago`
5. 여유 있는 계정이 모두 최근에 골라졌다면 그다음 작업은 작업 하나에 돌아가는 여유가 가장 큰 계정으로 갑니다. 계정의 남은 여유(`auto_max_usage`까지)를 최근 2분 동안 그 계정으로 보낸 작업 수로 나누며, 새 작업도 하나로 셉니다. 여유가 80, 80, 40포인트인 계정 셋이라면 작업 열 개는 4개, 4개, 2개로 나뉩니다.
6. 고른 결과를 기록하고 잠금을 푼 뒤 이름을 출력합니다.

2분이라는 시간이 필요한 이유는 새 작업의 사용량이 숫자에 반영되기까지 시간이 걸리기 때문입니다. 이 시간이 없으면 함께 시작한 다섯 작업이 모두 같은 계정을 여유가 가장 많은 계정으로 보게 됩니다.

## 안전장치와 예외 상황

- `ccam pick`은 사용량을 읽고 고른 시각을 기록할 뿐입니다. `ccam usage`가 하는 것 이상으로 토큰을 읽거나 갱신하지 않습니다.
- 고른다고 계정을 예약하는 것은 아닙니다. 2분이 지나면 두 스크립트가 같은 계정에서 시작될 수 있으니, 그 계정이 한도에 걸릴 때를 대비해 `--fallback`을 쓰세요.
- `--wait`으로 기다리는 동안에는 잠금을 잡지 않으므로 다른 선택 요청은 그대로 진행됩니다.
- `ccam pick`은 [`ccam folder`](/features/folder)로 정한 폴더 계정을 그대로 돌려주지 않습니다. 사용량으로 고르며, 폴더 계정은 어느 조직 안에서 고를지 정할 때만 씁니다.

## 관련 문서

- [계정 선택 방식](/docs/account-selection)
- [한도에서 다시 실행](/features/next#run-again-at-the-limit)
- [다른 계정에 작업 맡기기](/features/agent)
- [모든 계정 사용량 보기](/features/usage)
- [API 키 계정](/features/api)

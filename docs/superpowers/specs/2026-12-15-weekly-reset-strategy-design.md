# 주간 초기화 순 전략과 대시보드의 기준 선택: 설계

작성 2026-12-15. 크기: 작은 변경(짧은 설계).

## 의도

소유자는 주간 한도가 가장 빨리 초기화되는 계정부터 쓰고 싶다. 곧 초기화될 주간 한도를 남기지 않고 다 쓰려는 것이다(소유자가 고칠 수 있는 해석). 또 계정 선택 기준을 `config.toml`을 고치지 않고 `ccam` 대시보드에서 고르고 싶다. 파일로 설정하는 것은 사용자 경험에 좋지 않다는 것이 소유자의 판단이다.

## 지금

- 기준은 `auto_strategy`(`config.toml`) 또는 `--strategy`로 고른다: `headroom`(기본), `expiring`(5시간 창 초기화가 가장 빠른 계정), `balance`(초기화까지 하루당 주간 잔량이 가장 큰 계정). `usage.Policy`(`internal/usage/choose.go`)가 `next --auto`, 대시보드 `n`, `--fallback`, `pick`, `agent`, `auto_switch`, relay에 모두 쓰인다.
- 주간 초기화 순으로 고르는 전략은 없다. 대시보드에서 바꿀 수 있는 선택 설정은 우선순위(`p`, `P`)뿐이다.

## 목표

1. 새 전략 `expiring-weekly`: 여유 있는 계정 중 주간 창이 가장 빨리 초기화되는 계정.
2. 대시보드 Accounts 탭에서 키 하나로 기준 선택 창을 열어 네 전략 중 하나를 고르고 `config.toml`에 저장.
3. 탭 줄에 지금 기준을 표시.

## 비목표·반목표

- 여러 기준을 순서대로 겹쳐 쓰는 설정(질문의 (b))은 만들지 않는다. 기준은 하나를 고른다.
- 설정 탭은 만들지 않는다(접근 3을 고르지 않음). `auto_max_usage`, `cross_org` 등 다른 설정은 대시보드로 옮기지 않는다.
- `auto_strategy`와 `--strategy`는 그대로 둔다. 기존 세 전략의 동작은 바꾸지 않는다.
- 반목표: 새 전략이 꽉 찬 계정, 우선순위, 조직 경계, 2분 분산 규칙을 우회하면 실패다.

## 접근

1. **키를 누르면 선택 창(고름)**: Accounts 탭의 `b`로 네 전략을 설명과 함께 보여 주는 창을 연다. 모든 선택지를 한눈에 보며, 기존 `choiceDialog`를 그대로 쓴다.
2. 누를 때마다 다음 전략으로 순환: 가장 빠르지만 네 개를 다 보려면 여러 번 눌러야 하고 설명이 한 번에 하나만 보인다.
3. 새 Settings 탭: 요청보다 크고 `P`와 겹친다.

소유자가 1을 골랐다.

## 동작

### 전략 `expiring-weekly`

- 고르는 범위는 다른 전략과 같다: 우선순위(`use_priority`)로 좁힌 뒤, 모든 창이 `auto_max_usage` 아래인 계정 중에서 고른다. 그런 계정이 없으면 기존대로 `headroom`이 넘침 계정 중에서 고른다. 100%인 계정과 5시간 사용량을 모르는 계정은 고르지 않는다.
- 주간 창(`Limits.Weekly`)의 초기화 시각이 가장 빠른 계정을 고른다. 초기화 시각을 모르는 계정(창이 돌지 않거나 주간을 모름)은 맨 뒤.
- 초기화 시각이 같으면 기존 `fewer`(5시간 사용량이 적은 쪽, 같으면 주간 사용량이 적은 쪽).
- `--model`이 있어도 초기화 시각은 일반 주간 창의 것을 본다. 그 모델의 주간 창은 다른 전략처럼 꽉 찼는지만 판단한다(빌더의 판단으로 정함: 모델 주간 창의 초기화 시각은 보통 같고, 기준을 하나로 두면 이유 문구도 단순하다).
- 고른 이유(`Why`, `Use`): `its week resets first, in <기간> (<N>% of its week used)`. 초기화 시각을 모르면 `its weekly reset is unknown (<N>% of its 5 hours used)` 정도. 정확한 문구는 빌더가 정한다(영어).
- `Check`, `--strategy` 도움말, `auto_strategy` 오류 문구에 새 값을 더한다.

### 대시보드

- Accounts 탭의 `b`(choose **b**y): 제목 `Choose accounts by` 선택 창. 순서와 설명:
  1. `Most room now (headroom)`: 5시간 여유, 같으면 주간 사용량이 적은 계정
  2. `Weekly reset soonest (expiring-weekly)`
  3. `5-hour reset soonest (expiring)`
  4. `Spread the weekly quota (balance)`
  지금 값에 커서를 두고 표시한다. `auto_strategy`가 비었거나 잘못된 값이면 headroom에 둔다.
- 고르면 백엔드의 새 `SetStrategy(s string)`가 `config.toml`의 `auto_strategy`에 쓴다(`SetUsePriority`처럼 `update`로, 기본값 headroom은 빈 값으로 저장). 알림 줄에 바뀐 기준을 한 줄로 쓴다.
- 탭 줄 오른쪽 라벨(지금 `priority on`, `auto_switch on/off`)에 headroom이 아닐 때 기준을 더한다(예: `by weekly reset`). 폭이 모자라면 기존처럼 앞의 라벨부터 뺀다. 정확한 문구와 빼는 순서는 빌더가 정한다.
- `?` 도움말에 `b`를 더한다. 키 줄(`keysLine`)에는 넣을지 빌더가 정한다(폭이 좁아 뒤에서 잘린다).
- 한글 자판: `latinKey`가 ㅠ를 `b`로 바꾸므로 따로 할 일은 없다. 테스트로 확인한다.
- 대시보드의 `n`은 이미 `auto_strategy`를 읽으므로, 고른 기준이 바로 적용된다.

## 제약

- 출력·코드·주석·커밋은 영어(TestSourceHasNoHangul, TestOutputHasNoHangul).
- 설정 쓰기는 기존 `backend.update`(AtomicWrite)를 쓴다.
- 실행 경로(`ccam <이름>`)는 건드리지 않는다.

## 테스트

- `internal/usage/choose_test.go`: 주간 초기화가 빠른 계정을 고름, 초기화 모름은 뒤, 동점은 5시간 사용량, 꽉 찬 계정과 `auto_max_usage` 넘침은 기존 규칙, `Check`가 새 값을 받음, `Why` 문구.
- `internal/tui`: `b`가 창을 열고 지금 값에 커서, 고르면 `SetStrategy` 호출과 알림, 탭 줄 라벨, ㅠ 키.
- `internal/cli`: `SetStrategy`가 `auto_strategy`를 쓰고 headroom은 비움. `--strategy expiring-weekly`가 받아짐.

## 문서

- `docs/PLAN.md` 결정 기록.
- 사이트 영어 원문: `docs/account-selection`(전략 표), `features/next`, `features/pick`, `features/agent`, `features/usage`, `docs/commands`(전략 값), `features/dashboard`(`b` 키). 그다음 번역 에이전트로 각 언어.
- README.md·README.ko.md의 `--strategy headroom|expiring|balance` 목록.

## 빌더에게 남긴 것

- 이유 문구, 탭 줄 라벨 문구, 키 줄에 `b`를 넣을지.
- 새 상수 이름(예: `ExpiringWeekly`)과 `resetIn`을 주간용으로 나눌지.

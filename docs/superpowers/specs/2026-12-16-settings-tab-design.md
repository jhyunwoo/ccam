# 대시보드 Settings 탭: 설계

작성 2026-12-16. 크기: 작은 변경(짧은 설계).

## 의도

계정 하나가 아니라 전체에 걸리는 선택 설정(우선순위 켜기, 계정 고르는 기준, auto_switch)을 Accounts 탭의 글자 단축키(`P`, `b`, `w`)에서 꺼내 한곳에서 보이게 한다. 사용자는 ↑/↓로 옵션을 고르고 Enter로 켜고 끈다(소유자 요청). 한곳에 모아 보이게 하려는 것은 소유자가 고칠 수 있는 해석이다.

## 지금

- Accounts 탭: `P`는 `use_priority` 켜기/끄기, `b`는 `auto_strategy` 선택 창(`strategyDialog`), `w`는 `auto_switch`(켤 때 약관 안내 확인, Windows는 무시) (`internal/tui/accounts.go`).
- 저장은 백엔드의 `SetUsePriority`, `SetStrategy`, `SetAutoSwitch`가 한다.
- 탭 줄 오른쪽에 `priority on`, 기준 라벨, `auto_switch on/off`가 보인다.
- 2026-12-15 설계(주간 초기화 순 전략)는 Settings 탭을 만들지 않기로 했었다. 이번 요청으로 바뀐다.

## 목표

1. 맨 끝에 새 탭 `Settings`.
2. 옵션 6줄: `Use priorities`(체크), 기준 4개(라디오: Most room now, Weekly reset soonest, 5-hour reset soonest, Even weekly use), `auto_switch`(체크). 제목 줄 `Priority`, `Choose accounts by`, `At a usage limit`은 커서가 건너뛴다.
3. ↑/↓(j/k, home/end/g/G)로 옵션 사이를 움직이고 Enter로 바꾼다. ←/→·tab은 다른 탭처럼 탭을 바꾼다.
4. Enter는 바로 `config.toml`에 저장하고 알림 줄에 결과를 쓴다(지금 문구).
   - 우선순위: 켜고 끄기.
   - 기준: 그 줄을 고른다. 이미 고른 줄이면 아무것도 쓰지 않는다.
   - auto_switch: 끌 때는 바로, 켤 때는 지금의 확인 창. Windows에서는 줄을 흐리게 `ignored on Windows`로 보이고 Enter는 지금의 오류 알림.
5. Accounts 탭에서 `P`, `b`, `w`를 뺀다(키 줄의 `b for how n chooses`, `?` 도움말 포함). 계정별 숫자를 정하는 `p`는 남는다.
6. 탭 줄 오른쪽 상태 라벨은 그대로 둔다.

## 비목표·반목표

- `auto_max_usage`, `cross_org`, `relay`, 테마 등 다른 설정은 옮기지 않는다.
- 저장 방식, 백엔드 인터페이스, 설정 파일 형식은 바꾸지 않는다.
- 반목표: auto_switch를 확인 없이 켤 수 있게 되거나, Windows에서 auto_switch를 저장하면 실패다.

## 접근

1. **새 탭 파일(고름)**: Folders 탭(`foldersView`/`foldersKey`)처럼 `internal/tui/settingstab.go`에 화면과 키 처리를 두고 기존 백엔드 함수를 부른다.
2. 기준을 한 줄로 두고 Enter마다 순환: 네 개를 한눈에 못 보고 Enter의 뜻이 줄마다 달라진다.
3. 기준 한 줄에서 Enter로 기존 선택 창 열기: 화살표와 Enter로 바로 바꾼다는 요청에서 한 단계 멀다.

소유자가 설계를 승인했다(1, 기준은 라디오 4줄).

## 그 밖에

- 한글 자판: `latinKey`가 ㅓ/ㅏ를 j/k로 바꾸므로 따로 할 일은 없다.
- 테스트는 `internal/tui/dash_test.go`에. 출력은 영어만(TestOutputHasNoHangul).
- 문서: 영어 `site/content/en`의 features/dashboard, features/auto-switch, docs/account-selection, docs/commands를 고치고 29개 언어 번역본은 번역 에이전트가 따른다.
- 줄 문구, 설명 칸 폭, 좁은 화면에서 자르는 방식은 빌더가 정한다.

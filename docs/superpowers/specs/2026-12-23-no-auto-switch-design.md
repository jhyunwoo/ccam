# `--no-auto-switch`: 한 세션을 시작한 계정에 두기: 설계

작성 2026-12-23. 크기: 작은 변경(짧은 설계).

## 의도

`auto_switch = true`를 켜 둔 채로, 특정 세션만 한도에 걸려도 다른 계정으로 옮기지 않게 한다(소유자 요청). 자동 전환은 Claude Code를 끝내고 다시 띄우므로 그때 돌던 서브에이전트와 워크플로가 끊긴다. Claude Security 스캔처럼 한 계정, 한 세션에서 끝까지 돌아야 하는 작업을 위한 것이다.

## 지금

- 이동은 `ccam hook stop-failure`의 `autoSwitch`(`internal/cli/autoswitch.go`)가 정하고, `config.toml`의 `auto_switch`만 본다. 세션별로 끄는 방법은 없다.
- 훅은 Claude Code의 환경을 물려받는다(`CCAM_RELAY`가 이 방식). `buildEnv`는 물려받은 ccam 변수를 지우고 다시 넣는다.

## 목표

1. `ccam --no-auto-switch [이름|번호] [claude 인자]`와 `ccam run --no-auto-switch …`. `--dry-run`처럼 계정 이름 앞에만 온다. 이름 뒤의 인자는 그대로 claude에 넘어간다.
2. ccam이 claude의 환경에 `CCAM_NO_AUTO_SWITCH=1`을 넣고, 훅은 이것이 있으면 세션을 옮기지 않는다. `--dry-run`에도 보인다. 세션 안에서 새로 실행한 ccam에는 이어지지 않는다.
3. 한도 기록과 메모는 그대로 남긴다. auto_switch가 다루는 한도의 알림은 `ccam: c1 hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on c1.`
4. `/ccam:switch`와 `ccam next --continue`는 지금처럼 된다(relay도 그대로 띄운다). relay가 `/ccam:switch`로 옮긴 세션에도 플래그가 이어진다.
5. ccam-herdr의 복원 명령에도 플래그를 넣는다: `ccam run --no-auto-switch <계정> --resume <id> …`.
6. `--fallback`과 함께 쓰면 오류. auto_switch가 꺼져 있거나 Windows면 효과가 없을 뿐 오류가 아니다.

## 비목표·반목표

- 이미 실행 중인 세션, 단축 명령, 대시보드에서 시작한 세션에는 붙일 수 없다.
- 한도에 멈춘 뒤의 재개는 Claude Code가 한다. ccam은 관여하지 않는다.
- 반목표: 플래그 없이 띄운 세션의 자동 전환이 달라지거나, 실행 경로가 느려지면 실패다.

## 접근

1. **환경 변수 표시(고름)**: 훅이 세션을 구별할 수 있고, relay와 알림이 정확하다.
2. relay를 띄우지 않기: 훅이 "auto_switch를 켜기 전에 시작한 세션"이라고 잘못 말하고, `relay = true`면 여전히 옮긴다.
3. 계정별 설정: 그 계정의 모든 세션이 빠진다. 요청은 세션 하나다.

소유자가 설계를 승인했다(2026-12-23).

## 문서

도움말, README 둘, 사이트의 features/auto-switch, features/launch, docs/commands, guides/herdr(영어와 번역), PLAN.md, CLAUDE.md의 auto_switch 규칙. 릴리스와 배포는 하지 않는다.

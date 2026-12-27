---
title: ccam과 다른 Claude Code 계정 전환 도구 비교
description: "ccam을 Paradev, claude-swap, CCS, clausona, clauth, CAAM, cux 등 Claude Code 계정 전환 도구와 기능, 가격, 속도, 쓰임새로 비교합니다."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "3ca94f6b28a7"
---

Claude Code 계정 전환 도구는 두 방식 중 하나를 씁니다. 대부분은 `~/.claude` 폴더 하나 안에서 로그인을 바꿔 끼우므로 한 번에 한 계정만 활성 상태입니다. ccam을 포함한 나머지는 `CLAUDE_CONFIG_DIR`로 계정마다 폴더를 따로 주므로, 모든 계정이 로그인된 상태를 유지하고 여러 계정을 동시에 실행할 수 있습니다. ccam은 여기에 설정과 MCP 서버 공유를 더하고, 다른 계정의 폴더에서 대화를 이어 갈 수 있게 합니다. Paradev는 여러 코딩 에이전트를 실행하는 데스크톱 앱이며, 계정 전환은 그 기능 중 하나입니다.

요약하면, 터미널에서 계정 여러 개로 Claude Code를 쓰면서 무료에 가입 없이, 기본적으로 옆에서 아무것도 실행되지 않기를 원한다면 ccam이 가장 잘 맞습니다. Claude Code, Codex 같은 여러 에이전트를 앱 하나로 다루고 싶다면 Paradev가 더 맞습니다. 한도에 걸리기 전에 실행 중인 세션이 계정을 바꾸기를 원한다면 로그인을 바꿔 끼우는 도구가 맞습니다. 자세한 내용은 [어떤 도구가 맞을까요?](#which-one-fits)를 참고하세요.

## 로그인을 바꿔 끼울까, 폴더를 나눌까?

**로그인을 바꿔 끼우는 방식**은 폴더가 하나뿐이므로 설정, MCP 서버, 대화 기록도 한 벌입니다. 전환이 빠르고, 실행 중인 세션이 새 로그인을 이어받을 수도 있습니다. 다만 최근 버전의 Claude Code는 계정을 바꾸는 것을 사용자가 확인할 때까지 그 세션을 멈춰 둘 수 있습니다. 그리고 모든 터미널과 편집기에서 한 번에 한 계정만 활성 상태입니다.

바꿔 끼우려면 도구가 다른 모든 계정의 로그인 사본을 갖고 있다가 제자리에 써 넣어야 합니다. Claude Code는 로그인을 갱신할 때마다 그 안의 리프레시 토큰을 바꾸므로, 저장해 둔 사본마다 실행 중인 세션과 계속 맞춰 줘야 합니다. 전환 뒤 계정이 로그아웃되거나 `/login`을 다시 해야 하는 문제는 이런 프로젝트들이 가장 자주 고치는 문제 중 하나입니다.

**폴더를 나누는 방식**은 [Claude Code 문서가 설명하는 방법](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts)입니다. 모든 계정이 로그인된 상태를 유지하므로 회사 세션과 개인 세션을 나란히 실행할 수 있습니다. 로그인은 각자의 폴더에 있고, Claude Code가 평소처럼 갱신합니다. 대신 도구가 공유해 주지 않는 한 폴더마다 설정, MCP 서버, 대화 기록이 따로 시작합니다.

## 도구 비교

2026-12-26에 각 프로젝트의 문서와 소스 코드에서 확인한 내용입니다. 이 페이지를 위해 다른 도구를 설치하거나 실행해 보지는 않았습니다.

| 도구 | 방식 | 동시에 여러 계정 | 5시간·주간 사용량 | 한도에 걸렸을 때 | 플랫폼 |
| --- | --- | --- | --- | --- | --- |
| ccam | 폴더 분리 | 예 | 예, `ccam usage` | ccam 플러그인이 있으면 데스크톱 알림. `ccam next --auto --continue`가 대화 기록 공유 여부와 상관없이 대화를 여유가 가장 많은 계정으로 옮김. `/ccam:switch`는 지정한 계정이나 다음 계정으로 대화를 넘김. 선택 기능 `auto_switch`(Linux, macOS)는 알아서 옮김. `ccam --fallback`은 `-p` 작업을 다시 실행하고, `ccam pick`은 작업자에게 계정을 나눠 줌 | Linux, macOS, Windows |
| [Paradev](https://paradev.com) | 데스크톱 앱. 계정마다 폴더를 두거나, 로그인을 Paradev의 라우터에 보관 | 예 | 예, 앱에서 | Local 계정: 새 에이전트는 지정한 순서에서 여유 있는 첫 계정으로 시작하고, 멈춘 채팅에서는 **Switch account**를 선택. Managed 계정: 라우터가 순서대로 시도 | macOS. Linux(실험 기능) |
| [claude-swap](https://github.com/realiti4/claude-swap) | 로그인 교체. `cswap run`이면 폴더 분리 | 예, `cswap run`으로 | 예 | `cswap auto`가 기준치(기본 90%)에서 로그인을 바꿈. 실행 중인 세션은 확인한 뒤에 이어 가며, 확인을 끄면 묻지 않고 이어 감 | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | 폴더 분리. 풀로 묶은 계정은 로컬 프록시 | 예 | 일부: macOS 메뉴 막대 앱. 프록시 계정은 명령과 웹 대시보드도 | 프록시에 추가한 계정끼리는 서로 이어받음. 자기 폴더를 쓰는 계정은 그렇지 않음 | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | 폴더 분리 | 예 | 예 | `clausona run`을 시작하기 전에 경로가 사용량이 남은 계정을 고르고, 초기화를 기다릴 수 있으며, 작업자마다 다른 계정을 줌. 실행 중인 세션은 그대로 둠 | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | 로그인 교체. `clauth start`면 폴더 분리 | 예, `clauth start`로 | 예 | 선택 기능인 대체 계정 목록이 한도 직전에 전환함. 터미널 앱이나 데몬이 실행되는 동안에만 | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | 로그인 교체 또는 격리된 프로필 | 예, 격리된 프로필로 | 예 | `caam run`이 비대화형 명령을 다른 계정으로 다시 시도 | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | 로그인 교체와 `claude` 감싸기 | 아니요, 활성 계정 하나 | 예 | 로그인을 바꾸고 Claude Code를 다시 시작해 같은 대화를 다시 엶 | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | 로그인 교체 | 아니요 | 예 | 선택 기능으로 기준치에서 전환 | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | 로그인 교체 | 아니요 | 예 | 선택 기능으로 100%에서 전환 | macOS |

ccswap은 Codex 로그인까지 관리하는 claude-swap의 포크입니다. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile), [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles)도 계정마다 폴더를 따로 줍니다. 이 도구들 중 여럿은 Codex나 Gemini 같은 다른 코딩 에이전트도 다룹니다.

## 가격과 라이선스

| 도구 | 가격 | 라이선스 | 제작사 가입 필요 |
| --- | --- | --- | --- |
| ccam | 무료, 모든 기능 | MIT | 아니요 |
| Paradev | 무료 요금제: 데스크톱 앱, 명령줄, 로컬 작업 공간, 계정 여러 개. [유료 요금제](https://paradev.com/pricing): Pro(사용자당 월 $20, 연 결제 시 $16)는 원격 접속, 휴대폰 앱, 자동화, 클라우드 작업 공간을 추가. Team $60(연 결제 시 $54), Ultra $200, Enterprise는 문의 | MIT | 예, GitHub나 Google로. 무료 요금제도 마찬가지 |
| claude-swap, CCS, clausona, clauth, CCSwitcher | 무료 | MIT | 아니요 |
| CAAM | 무료 | OpenAI와 Anthropic에 어떤 권리도 주지 않는 추가 조항을 덧붙인 MIT | 아니요 |
| cux | 무료 | GPL-3.0 | 아니요 |
| Claude Switcher | 무료 | README에는 MIT라고 되어 있으나 저장소에 라이선스 파일이 없음 | 아니요 |

Claude 구독료는 어느 경우든 Anthropic에 냅니다. 이 페이지의 어떤 도구에도 Claude 사용량은 포함되어 있지 않습니다.

## 기능별 비교

'–'는 문서에도 소스 코드에도 그 기능이 보이지 않는다는 뜻입니다. 조건은 셀에 적었습니다.

| 기능 | ccam | Paradev | claude-swap | CCS | clausona | clauth | CAAM | cux | CCSwitcher | Claude Switcher |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 동시에 여러 계정 | 예 | 예 | 예 | 예 | 예 | 예 | 예 | 아니요 | 아니요 | 아니요 |
| 실행 중인 세션을 알아서 옮김 | 선택 기능, 한도에서(Linux, macOS) | Managed 계정, 라우터로 | 선택 기능 | 프록시 계정 | – | 선택 기능 | 선택 기능, tmux나 WezTerm에서 | 예 | 선택 기능 | 선택 기능 |
| 한도에 걸리기 전에 실행 중인 세션을 전환 | 아니요 | – | 예 | – | – | 예 | – | 더 낮은 기준치로 | 예 | – |
| 다음 계정에서 같은 대화 | 예, 대화 기록을 공유하지 않으면 복사본으로 | 예 | 예 | 대화 기록 공유 시 | 대화 기록 공유 시 | 예 | 대화 기록 공유 시 | 예 | 예 | 예 |
| 한도에서 `claude -p` 작업을 다시 실행 | 예 | – | – | – | – | – | 예 | – | – | – |
| 새 에이전트나 스크립트에 여유 있는 계정을 골라 줌 | 예, 사용량 기준 | 예, 지정한 순서대로 | 예, 로그인을 바꿔서 | 프록시 계정 | 예, 사용량 기준 | 예 | 예, 사용량 기준 | – | – | – |
| 계정끼리 공유할 항목 선택 | 항목별, 그룹마다 | 고정 목록 | 설정과 대화 기록 | 설정과 대화 기록 | 대화 기록 | 전부 아니면 전무 | 확장 기능, 항목별 | 폴더 하나 | 폴더 하나 | 폴더 하나 |
| 프로젝트 폴더별 계정 | 예 | – | 예 | – | 예 | – | 예 | 예 | – | – |
| API 키 | 예 | 예 | 예, `cswap run`에서는 아니요 | 예 | 예 | 예 | 예 | – | – | – |
| 토큰 수나 비용 | 토큰, 비용은 ccusage로 | 둘 다 | 토큰 | 둘 다 | 둘 다 | 둘 다 | 둘 다 | 토큰 | 둘 다 | – |
| 다른 코딩 에이전트 | 아니요 | Codex 외 다수 | 아니요 | Codex, Droid | Codex | Codex | Codex, Gemini 외 | – | 아니요 | Codex |
| 명령 외 인터페이스 | 터미널 대시보드, SwiftBar를 통한 메뉴 막대 | 데스크톱 앱 | 터미널 대시보드, 메뉴 막대 | 웹 대시보드, 메뉴 막대 | 터미널 대시보드 | 터미널 대시보드 | 터미널·웹 대시보드 | – | 메뉴 막대, 위젯 | 메뉴 막대 |
| 에이전트마다 git worktree 생성 | Remote Control 세션만 | 예 | Remote Control 세션만 | – | 자체 플러그인으로 | – | – | – | – | – |
| 스크립트용 JSON 출력 | 예 | 예 | 예 | 예 | 예 | 예 | 예 | 일부 명령 | – | – |

## 각 도구의 강점과 ccam의 대응

| 도구 | 눈에 띄는 점 | ccam에서는 |
| --- | --- | --- |
| Paradev | 여러 에이전트를 창 하나에서: 작업마다 worktree, diff와 pull request, 클라우드 작업 공간, 휴대폰 앱, 자동화 | 계정 여러 개, 그 사용량, 공유 설정과 대화 기록: 있음. 휴대폰에서는 [Claude Code의 Remote Control](/guides/remote-control)로 가능. worktree, diff, 클라우드 작업 공간, 자동화: 없음 |
| claude-swap | 한도에 걸리기 전에 전환, 계정마다 Claude Desktop 창, 계정 내보내기와 가져오기 | `ccam desktop`으로 계정마다 Claude Desktop 창(macOS, Windows, 실험 기능). 한도에 걸린 뒤에만 세션을 옮기며 내보내기는 없음 |
| CCS | 서드파티·로컬 모델, 웹 대시보드, 요청을 나눠 주는 프록시 | Anthropic 형식 엔드포인트용 [API 키 계정](/features/api), 터미널 대시보드. 프록시는 없음 |
| clausona | 실행마다 계정을 고르는 경로, 계정별 MCP 서버 켜고 끄기, 작업자 여럿을 돌리는 플러그인 | `ccam pick`과 `ccam next --auto`가 사용량으로 고르고, MCP 서버는 그룹이 정하며, [`ccam agent`](/features/agent)가 다른 계정에서 서브에이전트를 실행 |
| clauth | 대체 계정 목록, Claude Code 안에서 프롬프트를 다른 계정에 넘기기, 휴대폰으로 권한 질문 받기 | 한도에 걸린 뒤 `auto_switch`, `ccam agent`. 휴대폰에서는 Remote Control |
| CAAM | 여러 에이전트, `claude -p` 재시도, 쿨다운과 상태 점수, SSH 동기화 | `--fallback`으로 재시도, 가득 찬 계정을 건너뛰는 한도 기록. 다른 에이전트도 동기화도 없음 |
| cux | 멈춘 세션을 알아서 이어 가기, 프로젝트별 계정 풀, API 오류 뒤 재시도 | `auto_switch`와 [폴더마다 계정 하나](/features/folder). 풀도 API 오류 뒤 재시도도 없음 |
| CCSwitcher, Claude Switcher | macOS 메뉴 막대에서 사용량 확인과 전환 | 터미널, [대시보드](/features/dashboard), Claude Code 상태 표시줄에서 사용량 확인. `ccam menubar`로 메뉴 막대에서도 확인하며 SwiftBar가 필요함 |

## Orca, T3 Code, cc-switch

이 세 데스크톱 앱은 계정 전환 말고도 하는 일이 훨씬 많아 위 표에는 넣지 않았습니다. 모두 무료이고 MIT 라이선스이며 macOS, Windows, Linux에서 돌아갑니다. 2026-12-26에 각 프로젝트의 문서와 소스 코드를 보고 정리했으며, 설치하거나 실행해 보지는 않았습니다.

- **[Orca](https://github.com/stablyai/orca)**는 여러 종류의 에이전트를 창 하나에서 돌리고 휴대폰 앱도 있습니다. 추가한 Claude 계정마다 폴더가 따로 생기고, 다른 계정을 고르면 새 세션부터 적용됩니다. 모든 계정의 사용량을 보여 주고, 한도에 걸린 세션을 다음 계정으로 옮길 수 있습니다. 문서는 이 기능을 Codex 기준으로 설명하지만 소스 코드는 Claude도 다룹니다. 끄지 않으면 임의의 식별자를 붙여 사용 데이터를 보냅니다.
- **[T3 Code](https://github.com/pingdotgg/t3code)**는 데스크톱, 브라우저, 휴대폰에서 Claude Code, Codex 같은 에이전트를 다룹니다. 두 번째 Claude 계정을 쓰려면 폴더를 만들고 `CLAUDE_CONFIG_DIR`로 그 폴더에 로그인한 뒤 설정에서 추가합니다. 대화는 시작한 폴더에 머물고, 자동 전환은 일부러 넣지 않았습니다. 끄지 않으면 사용 데이터를 일부 보냅니다.
- **[cc-switch](https://github.com/farion1231/cc-switch)**는 Claude Code, Codex 같은 도구가 쓰는 제공자와 모델을 바꿉니다. Claude 구독이 여러 개라면 모든 터미널과 편집기의 로그인을 한꺼번에 바꾸거나, 계정별 폴더로 터미널을 엽니다. 남은 사용량을 보여 주지만, 한도에 가까워져도 계정을 바꾸지 않도록 일부러 만들었습니다.

ccam은 지금 쓰는 터미널에서 계정 일만 합니다. 설정을 항목별로 공유하고, 다른 계정으로 대화를 이어 가고, 스크립트가 쓸 계정을 골라 줍니다. 에이전트를 다룰 앱이 필요하면 Orca나 T3 Code가, 제공자와 모델을 자주 바꾼다면 cc-switch가 맞습니다.

## Paradev와 ccam 중 무엇이 맞을까요?

Paradev(예전 이름 Superset)는 작업 공간이고, ccam은 런처입니다. 둘 다 계정마다 폴더를 따로 줄 수 있고, 모든 계정의 5시간·주간 사용량을 보여 주고, 설정, 확장 기능, MCP 서버를 공유하고, 다른 계정으로 대화를 이어 갈 수 있습니다. 차이는 다음과 같습니다.

- **작업하는 곳.** Paradev의 계정 순서는 Paradev를 거쳐 시작한 에이전트에만 적용됩니다. 앱, 앱의 터미널, 명령줄이 그에 해당합니다. ccam은 어느 터미널과 스크립트에서나 쓸 수 있고 Windows에서도 됩니다.
- **한도에 걸렸을 때.** Local 계정이면 Paradev는 새 에이전트를 지정한 순서에서 여유 있는 첫 계정으로 시작하고, 멈춘 채팅은 사용자가 직접 옮깁니다. Managed 계정이면 라우터가 순서대로 시도합니다. ccam은 계정마다 남은 여유를 보고 고르고, `--fallback`으로 `claude -p` 작업을 다시 실행하며, `auto_switch`를 켜면(Linux, macOS) 멈춘 세션을 알아서 옮깁니다.
- **로그인이 가는 곳.** Paradev의 계정 추가 양식은 **Managed**가 선택된 상태로 시작합니다. Managed는 클라우드 작업 공간에서도 쓸 수 있도록 로그인을 Paradev의 라우터에 저장합니다. [Paradev 개발자 노트](https://github.com/ParadevAI/Paradev/blob/4e4809569259cf7e92ab67707d2b4f73b6a220aa/docs/agent-tooling.md)에 따르면 이때 Claude Code의 요청은 그 라우터를 거칩니다. 다만 Paradev의 FAQ는 Paradev가 모델 호출을 프록시하는 일은 없다고 합니다. **Local**은 로그인을 컴퓨터에 둡니다. ccam에서는 로그인이 언제나 컴퓨터에 있고, 요청은 해당 계정의 엔드포인트로 곧바로 갑니다.
- **공유.** Paradev는 고정된 목록을 공유합니다. ccam에서는 항목별, 계정별로 고릅니다.
- **가입과 텔레메트리.** Paradev는 로그인이 필요하고, 끄지 않으면 사용 데이터를 보냅니다. ccam은 둘 다 없습니다.
- **에이전트 주변의 모든 것.** worktree, diff, pull request, 브라우저, 클라우드 작업 공간, 휴대폰 앱은 Paradev에 있고 ccam에는 없습니다.

## 구현 방식

| 도구 | 언어 | Claude Code 실행 중에 | 로그인을 다른 곳으로 복사 | 계정끼리 공유할 수 있는 것 |
| --- | --- | --- | --- | --- |
| ccam | Go, 정적 바이너리 하나 | 기본적으로 아무것도 없음. ccam이 자신을 `claude`로 바꿈(그럴 수 없는 Windows에서는 Claude Code가 끝나기를 기다림). `relay`나 `auto_switch`를 켜면 대화형 세션 옆에서 계속 실행되고, `--fallback`과 `ccam agent`를 쓰면 부모 프로세스로 남음 | 아니요 | 그룹. 그룹마다 공유할 항목과 계정을 정하며, 한 계정이 여러 그룹에 속할 수 있음 |
| Paradev | TypeScript, 데스크톱 앱(Electron) | 앱과 백그라운드 서비스. Managed 계정은 Paradev의 라우터를 더함 | Local 계정은 아니요. Managed 계정은 라우터에 저장됨 | `~/.claude`의 고정 목록: 설정, `CLAUDE.md`, 확장 기능, MCP 서버, 대화 기록 |
| claude-swap | Python 3.12+, uv나 pipx로 설치 | `cswap run`이면 아무것도 없음(Windows에서는 Claude Code를 기다림). `cswap auto`와 메뉴 막대 앱은 계속 실행됨 | 예, 로그인을 바꿀 때와 `cswap run`의 폴더로 복사할 때 | `cswap run`이면 설정, `CLAUDE.md`, 스킬, 명령, 에이전트, 규칙을 함께(플러그인은 제외). 대화 기록은 끌 수 있음. MCP 서버는 실행할 때마다 복사 |
| CCS | Node.js 18+ 또는 Bun | CCS가 부모 프로세스로 남음. 풀은 로컬 프록시를 더함 | 계정 폴더는 아니요. 풀은 자체 로그인을 둠 | 계정마다 공유 또는 따로, 대화 기록은 컨텍스트 그룹으로. MCP 서버는 복사 |
| clausona | TypeScript, Node.js 20+ | 일반 `claude`가 셸 함수를 거쳐 실행됨. `clausona run`은 Node가 부모로 남음. 종료할 때마다 백그라운드 Node 프로세스 | 아니요. 다만 사용량을 읽으려고 쉬는 계정의 토큰을 직접 갱신함 | 기본 계정 하나에서 계정별 파일을 뺀 전부, 대화는 선택. `claude mcp add`로 추가한 서버는 공유하지 않음 |
| clauth | Rust | `clauth start`면 clauth가 부모 프로세스로 남음. 자동 전환에는 터미널 앱이나 데몬 | 예, 로그인을 바꿀 때 | `~/.claude` 전체, 또는 아무것도 |
| CAAM | Go | 모드에 따라 다름. 선택 기능으로 데몬 | 예, vault와 shallow 모드에서 | 모드에 따라 다름: 폴더 하나, 고른 확장 기능, 또는 대화 기록은 공유하고 설정은 따로 |
| cux | Go | 래퍼가 `claude`를 감싼 채 남음 | 예 | 전부. 폴더 하나 |
| CCSwitcher, Claude Switcher | macOS 앱(Swift, Python) | 메뉴 막대 앱 | 예 | 전부. 폴더 하나 |

## 속도와 크기

이 페이지를 위해 직접 측정한 것은 ccam뿐입니다. 나머지 수치는 각 프로젝트가 공개한 것이며 측정 대상이 서로 다르므로 도구의 순위를 매기지 않습니다. 다운로드 크기는 2026-12-26 기준 최신 릴리스의 것입니다.

| 도구 | 공개된 속도 | 다운로드 |
| --- | --- | --- |
| ccam | 실행할 때마다 약 4 ms 추가 | 4~5 MB |
| Paradev | – | 240~275 MB |
| claude-swap | – | Python 패키지. Python 필요 |
| CCS | – | npm 패키지. Node.js나 Bun 필요 |
| clausona | clausona 자체가 시작할 때 0.1초 이상. 일반 `claude`는 보통 캐시된 스크립트로 시작하므로 거치지 않음 | 1.5 MB. Node.js 필요 |
| clauth | – | 21~30 MB |
| CAAM | 로그인 전환에 약 50 ms | 11~12 MB, 압축 |
| cux | 다음 계정에서 Claude Code를 다시 시작하는 데 약 2초 | 6.5~7 MB |
| CCSwitcher | – | 7.5 MB |
| Claude Switcher | – | 16 MB |

## ccam이 잘하는 것

### 로그인은 Claude Code가 둔 자리에 그대로 있습니다

ccam은 Claude 로그인을 한 곳에서 다른 곳으로 절대 복사하지 않습니다. 계정마다 로그인은 자기 폴더에, macOS라면 그 폴더의 키체인 항목에 그대로 있고, 갱신은 Claude Code가 합니다. 따로 저장한 사본이 없으니 어긋날 일도 없습니다. `ccam import`로 등록한 기존 `~/.claude`는 일반 `claude`가 쓰는 키체인 항목을 그대로 쓰므로 어느 쪽으로 실행해도 로그인이 유지됩니다.

ccam이 만료된 토큰을 갱신하는 것은 대시보드와 `ccam usage --refresh`뿐입니다. macOS 키체인에 있는 로그인은 Claude Code를 잠깐 시작해 Claude Code가 토큰을 갱신하게 합니다. 그 밖의 로그인은 가져온 `~/.claude`를 제외하고 ccam이 직접 갱신하며, 이때는 먼저 잠금을 잡고, 어떤 방식으로 시작했든(백그라운드 세션과 그 데몬 포함) 그 계정이 실행 중이거나 Claude Code가 그 로그인을 갱신하는 중이면 거부하므로, 실행 중인 세션 아래에서 토큰을 바꾸는 일이 없습니다.

### 기본적으로 사용자와 Claude Code 사이에서 아무것도 실행되지 않습니다

ccam은 파일 하나를 읽고, 링크를 확인하고, 자신을 `claude`로 바꿉니다(`exec`). 그래서 기본적으로 작업하는 동안에는 ccam 프로세스도, 래퍼도, 프록시도, 데몬도 없습니다. 표준 입력, 시그널, 종료 코드는 Claude Code의 것이고, 요청은 곧바로 Anthropic으로 갑니다. Windows는 프로세스를 바꿀 수 없어서 ccam이 같은 콘솔로 Claude Code를 시작하고 종료 코드를 기다리며, 그동안 아무것도 하지 않습니다. `relay = true`나 `auto_switch = true`라면 다른 계정에서 대화를 이어 갈 수 있도록 ccam이 대화형 세션 옆에서 같은 방식으로 계속 실행되지만, Claude Code의 요청은 여전히 곧바로 Anthropic으로 갑니다.

이렇게 계정을 시작하면 약 4 ms(95번째 백분위수 6 ms 미만)가 더 걸리고, 최대 메모리는 12 MB입니다([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh)와 hyperfine으로 300회). 같은 노트북에서 Python 인터프리터를 띄우는 데만 13 ms, Node.js는 31 ms가 걸립니다. 프로그램이 무엇을 하기도 전의 시간입니다.

### 무엇을 공유할지는 그룹이 정합니다

MCP 서버, `settings.json`, `CLAUDE.md`, 확장 기능(에이전트, 명령, 스킬, 플러그인), 대화 기록은 각각 다른 항목입니다. 그룹은 공유할 항목과 참여할 계정을 정하므로, 회사 계정 두 개는 `work` 그룹에서 대화 기록을 공유하고 개인 계정은 자기 기록을 따로 두면서, 세 계정 모두 `default`로 같은 MCP 서버를 공유할 수 있습니다. `ccam group set work --add memory`는 계획 하나로 그룹의 모든 계정을 바꿉니다. [대시보드](/features/dashboard)에서는 체크박스로 같은 일을 하며, 계정이 이미 다른 그룹에서 받는 항목은 흐리게 표시합니다.

- MCP 서버는 실행할 때 `--mcp-config`로 넘기므로, 기본적으로는 실행할 때 Claude Code가 실행 중에 다시 쓰는 파일인 `.claude.json`을 건드리지 않습니다. ccam이 그 파일에 쓰는 것은 그렇다고 밝힌 단계에서만이며, Claude Code의 잠금 아래에서 백업을 남기고 씁니다. Remote Control에서 확인을 받은 뒤, 계정이 MCP 공유에서 빠지거나 다시 들어올 때, 거기에 복사해 둔 서버를 `ccam mcp`가 바꿀 때, `~/.claude`에서 서버를 복사할 때, `ccam mcp import`입니다. `ccam mcp add`는 그룹 전체에 서버를 한 번에 추가합니다.
- 나머지 항목은 그룹 폴더로 가는 링크이므로, 한 계정에서 바꾼 내용이 다른 계정에 바로 보입니다. 실행할 때 복사하는 것은 없습니다.
- 로그인, `.claude.json`, 실행 중 상태는 절대 공유하지 않습니다.

### 모든 변경은 먼저 보여 주고 백업합니다

`ccam group`과 `ccam migrate`는 무엇이든 옮기기 전에 계획을 출력하고 확인을 받습니다. 계정과 그룹의 파일 내용이 다르면 그룹 것을 유지할지, 내 것을 쓸지, JSON을 합칠지 고릅니다. 폴더 안에서는 그룹의 사본을 유지하고 내용이 다른 파일을 계획에서 알려 줍니다. 원본은 `.ccam-backup/<time>/`으로 가고, 삭제한 계정은 로그아웃한 뒤 폴더를 휴지통 폴더로 옮기며, 파일은 이름 바꾸기 한 번으로 교체하므로 쓰다가 끊겨도 이전 파일이 남습니다. `--dry-run`은 실행, 공유, 설정 복사, 단축 명령, 업데이트, 복구가 무엇을 할지 보여 줍니다. `ccam doctor --fix`는 깨진 링크와 권한을 고칩니다.

### 다음 계정에서 같은 대화를

`ccam next --auto --continue`는 모든 계정의 사용량을 한꺼번에 조회해 여유가 가장 많은 계정을 열고 대화를 이어 갑니다. 대화 기록을 공유하면 같은 대화를 그대로 쓰고, 공유하지 않으면 Claude Code가 대화를 새 계정에 복사하며(`--resume <file> --fork-session`), 첫 답에서 다시 읽을 토큰 수를 ccam이 알려 줍니다.

한도 때문에 세션이 멈추면 ccam 플러그인의 훅이 알림을 지원하는 터미널에서 알림을 띄우고, `/ccam:switch`로 대화를 넘길 수 있습니다. 기본적으로는 언제 전환할지 사용자가 정합니다. `auto_switch`를 켜면(Linux, macOS) ccam이 직접 세션을 옮기지만, Claude Code가 한도에서 세션을 멈춘 뒤에만, 그리고 떠나는 계정과 같은 종류의 계정, 즉 같은 조직의 다른 시트나 다른 개인 요금제로만 옮깁니다([자세히](/features/auto-switch)).

백그라운드에서 사용량을 지켜보는 것은 없으며, 기본적으로 사용량에 따른 선택은 ccam이 두 계정의 요금제를 아는 한 같은 Team이나 Enterprise 조직 안, 또는 개인 요금제끼리로 한정되므로 회사 대화가 실수로 개인 계정에 넘어가는 일이 없습니다. `ccam statusline`을 쓰면 계정이 90%에 이르렀을 때 상태 표시줄이 명령을 권합니다.

스크립트는 사용자를 기다릴 수 없으므로 `ccam --fallback work -p "…"`가 대신 전환합니다. 계정이 한도에 걸리면 여유가 가장 많은 계정으로 같은 명령을 다시 실행하고, 끝까지 실행된 쪽의 출력만 내보냅니다. 사용량 한도가 아닌 실패는 그대로 넘깁니다. 병렬 작업에서는 `ccam pick`이 작업자마다 여유 있는 다른 계정을 주며, 둘 다 여유 있는 계정이 하나도 없으면 코드 75로 끝납니다.

### 폴더마다 맞는 계정

`ccam folder work ~/code/company`를 실행하면 그 폴더 안에서 계정 이름 없이 실행할 때마다 `work`를 쓰고, 나머지 프로젝트는 기본 계정을 그대로 씁니다. 이 설정은 실행할 때마다 읽는 바로 그 `config.toml`에 들어 있으므로 시간이 더 들지 않습니다.

### 바이너리 하나, 검증된 다운로드

ccam은 따로 설치할 런타임이 없는 약 12 MB짜리 정적 바이너리이며 Linux, macOS, Windows를 지원합니다. 설치 스크립트(`install.sh`, `install.ps1`)와 `ccam update`는 모든 다운로드를 릴리스의 SHA-256 체크섬으로 확인하며, ccam이 묻지 않고 업데이트하는 일은 없습니다. 텔레메트리도 없습니다. ccam이 보내는 요청은 계정들의 사용량을 Anthropic에 묻는 것(병렬로, 3초 제한, 60초 캐시), 대시보드와 `ccam usage --refresh`에서 만료된 로그인을 갱신하는 것, 대시보드가 열릴 때 GitHub에 새 릴리스를 확인하는 것, 사용자가 요청한 다운로드뿐입니다. `usage_source = "claude"`라면 사용량 조회도 Claude Code를 거치므로 ccam은 토큰을 보내지 않습니다.

## 다른 도구가 더 잘하는 점

- Paradev는 작업 공간 전체입니다. worktree를 만들고, diff와 pull request를 보여 주고, 클라우드에서 에이전트를 실행하며, 휴대폰 앱도 있습니다. ccam은 Claude Code만 실행합니다.
- claude-swap, clauth, CCSwitcher는 계정이 한도에 걸리기 전에 실행 중인 세션 아래의 로그인을 바꿀 수 있고, cux는 기본적으로 다음 계정에서 세션을 다시 시작합니다. ccam은 `-p` 실행은 `--fallback`으로 전환하지만, 대화형 세션은 `auto_switch`를 켰을 때(Linux, macOS)만, 그것도 Claude Code가 한도에서 세션을 멈춘 뒤에만 스스로 옮깁니다. 그렇지 않으면 한도에서 뜨는 알림과 `/ccam:switch`로 사용자가 직접 옮깁니다.
- 개발자 모드가 꺼진 Windows에서 ccam은 폴더는 공유하지만 `settings.json` 같은 파일 하나짜리 항목은 공유할 수 없습니다(이때 첫 `ccam add`는 MCP 서버와 확장 기능만 공유합니다). claude-swap과 CCS는 그런 환경에서 파일을 대신 복사합니다.
- CCSwitcher, Claude Switcher, claude-swap, CCS에는 자체 macOS 메뉴 막대 앱이 있습니다. ccam의 메뉴 막대에는 SwiftBar가 필요합니다.
- Paradev, CCS, clausona, CAAM, clauth, ccswap, Claude Switcher는 Codex 같은 다른 코딩 에이전트도 관리합니다.
- clausona는 계정마다 MCP 서버를 켜고 끌 수 있고(ccam은 그룹으로 정합니다), 로컬 토큰 비용을 직접 집계하며(ccam은 `ccam tokens`로 토큰 수를 세고 비용은 [ccusage](https://ccusage.com)에 맡깁니다: `ccam ccusage`), tmux 등의 터미널에서 작업자 여럿을 돌리는 Claude Code 플러그인도 제공합니다.
- CAAM, CCSwitcher, Claude Switcher는 Homebrew로 설치할 수 있고, clauth와 CAAM은 릴리스 체크섬에 서명합니다. ccam도 Homebrew로 설치할 수 있으며, 체크섬은 확인하지만 서명은 없습니다.

## 어떤 도구가 맞을까요?

모두에게 맞는 도구는 없습니다. 터미널에서 Claude Code 계정 여러 개를 쓰는 데는 ccam을 권하지만, ccam은 저희가 만든 도구이므로 표를 각자의 필요에 맞춰 확인해 보세요.

- **ccam**: 계정을 나란히 쓰고, 설정을 하나로 공유하고, 다음 계정에서 같은 대화를 이어 가고, 기본적으로 Claude Code 옆에서 아무것도 실행되지 않기를 원할 때. 무료이고 가입이 필요 없으며 Linux, macOS, Windows에서 씁니다.
- **Paradev**: macOS에서 worktree와 코드 리뷰를 갖춘 데스크톱 앱 하나로 여러 종류의 에이전트를 쓰고 싶을 때. 로컬 작업은 무료이고, 원격 접속, 휴대폰 앱, 클라우드는 유료입니다.
- **claude-swap, clauth, CCSwitcher**: 한도에 걸리기 전에 실행 중인 세션이 계정을 바꾸기를 원할 때. claude-swap과 clauth는 계정을 나란히 실행할 수도 있고, CCSwitcher는 활성 계정이 하나인 macOS 메뉴 막대 앱입니다.
- **CCS**: Claude 계정과 함께 서드파티·로컬 모델과 Codex를 쓰고 싶을 때.
- **clausona, clauth, CAAM**: Codex 계정까지 터미널에서 관리하고 싶을 때.
- **[그냥 셸 별칭](/compare/aliases)**: 공유할 것 없이 계정 두 개만 쓸 때.

계정을 여러 개 써도 되는지는 각 계정에 적용되는 약관에 따라 다릅니다. 시작하기 전에 약관을 읽어 보세요.

**Team·Enterprise 시트.** 자동 계정 선택(`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, 대시보드의 `n`, 그리고 켜 두었을 때의 [`auto_switch`](/features/auto-switch))은 같은 Claude Team이나 Enterprise 조직의 시트 사이에서도 계정을 바꾸며, 이는 Anthropic의 약관 위반일 수 있습니다. 이 기능에 기대기 전에 [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)를 읽고 소속 조직과 Anthropic에 확인하세요.

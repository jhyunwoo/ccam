---
title: 자주 묻는 질문
metaTitle: "ccam FAQ: Claude Code 여러 계정 쓰기"
description: "ccam, Claude Code 계정, 사용량 한도, 공유, 개인정보, 지원하는 시스템에 관해 자주 묻는 질문과 답입니다."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "8a178916aab6"
---

## ccam은 Anthropic 공식 도구인가요?

아닙니다. ccam은 비공식 오픈 소스 프로젝트이며 Anthropic과 관련이 없고 Anthropic이 보증하지도 않습니다. [Claude Code 문서](https://code.claude.com/docs/en/env-vars)가 여러 계정을 나란히 실행하는 방법으로 안내하는 `CLAUDE_CONFIG_DIR` 설정을 씁니다.

## Claude Code 계정을 여러 개 써도 되나요?

각 계정의 약관과, 회사 계정이라면 소속 조직의 정책에 따라 다릅니다. Pro와 Max는 Anthropic [소비자 약관](https://www.anthropic.com/legal/consumer-terms), Team과 Enterprise는 [상업 약관](https://www.anthropic.com/legal/commercial-terms), 모든 계정에는 [사용 정책](https://www.anthropic.com/legal/aup)이 적용됩니다. 여러 계정을 쓰기 전에 확인하세요. ccam은 계정의 한도를 늘리거나 합치거나 숨기지 않으며, 모든 계정은 여전히 자기 한도에서 멈춥니다. ccam은 요청할 때, 또는 [`auto_switch`](/features/auto-switch)를 켜 두었다면(Linux와 macOS) 한도에서 알아서, 작업을 내 다른 계정으로 옮깁니다. 내 계정에 이것이 허용되는지는 쓰기 전에 확인하세요. 결정은 사용자의 몫입니다.

**Team·Enterprise 시트.** 자동 계정 선택(`ccam next`, `--fallback`, `ccam pick`, [`ccam agent`](/features/agent), 대시보드의 `n`, 그리고 켜 두었을 때의 [`auto_switch`](/features/auto-switch))은 같은 Claude Team이나 Enterprise 조직의 시트 사이에서도 계정을 바꿉니다. Anthropic 도움말 센터에는 "Each seat on a Team plan is assigned to one named individual, and only that person may use it"(Team 요금제의 각 시트는 지정된 한 사람에게 배정되며 그 사람만 쓸 수 있다)와 "Users can't route their work through another user's account to use that user's remaining usage"(다른 사용자의 계정으로 작업을 돌려 그 사용자의 남은 사용량을 쓸 수 없다)라고 적혀 있습니다([Team 요금제](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129). [Enterprise 요금제](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)도 같습니다). 따라서 시트 사이에서 자동 선택을 쓰면 Anthropic의 약관을 어길 수 있습니다. 시트에서 쓸지는 사용자가 정할 일이니, 이 기능에 기대기 전에 소속 조직과 Anthropic에 확인하세요. 개인 요금제(Pro, Max)는 위 문단을 참고하세요.

## ccam으로 사용량 한도를 우회할 수 있나요?

어떤 계정도 자기 한도를 넘지는 못합니다. 계정마다 한도는 그대로이고 거기서 멈추며, ccam은 한도를 늘리거나 합치거나 숨기지 않습니다. ccam은 한도를 보여 주고, 한 계정이 바닥나면 내 다른 계정에서 이어 갈 수 있게 해 줍니다. `auto_switch`를 켜면 이 일을 알아서 합니다(다음 질문 참고). 한 Team이나 Enterprise 조직의 시트 사이에서 다른 시트로 이어 가면 그 시트의 남은 사용량을 쓰게 되는데, Anthropic 도움말 센터는 다른 사용자의 시트를 이렇게 쓰는 것을 금지합니다(위의 Team·Enterprise 시트 참고).

## 세션이 한도에 걸리면 ccam이 알아서 계정을 바꿀 수 있나요?

켜 둘 때만 그렇습니다. `~/.config/ccam/config.toml` 맨 위에 `auto_switch = true`를 두면(Linux와 macOS, 기본값 꺼짐, 실험 기능), Claude Code가 (ccam이 시작한) 대화형 세션을 5시간, 주간, Opus, Sonnet, Fable 한도에서 멈췄을 때 ccam이 세션을 끝내고 여유 있는 내 다른 계정에서 대화를 이어 갑니다. 같은 Team이나 Enterprise 조직의 다른 시트, 또는 다른 개인 요금제(Pro, Max)입니다. 한도 전에는 절대 전환하지 않고, 백그라운드에서 사용량을 지켜보지 않으며, Team이나 Enterprise 조직 밖으로도, 안으로도 작업을 옮기지 않습니다.

시트에서는 작업을 한 시트에서 다른 시트로 옮기므로 Anthropic의 약관을 어길 수 있습니다(위의 Team·Enterprise 시트 참고). 개인 요금제에 대해서는 Anthropic 약관에 분명한 내용이 없습니다. 소비자 약관은 Anthropic이 명시적으로 허락하지 않는 한 "through automated or non-human means"(자동화되거나 사람이 아닌 수단으로) 서비스에 접근하는 것을 금지하며, 전환은 사용자 대신 메시지 하나를 보냅니다. 켤지는 사용자가 정할 일입니다.

모든 조건과 전환에 드는 비용은 [`auto_switch`](/features/auto-switch)에 정리되어 있습니다.

## 컴퓨터 한 대에서 Claude Code 계정 두 개를 쓰려면 어떻게 하나요?

계정마다 `CLAUDE_CONFIG_DIR`로 설정 폴더를 따로 주면 됩니다. ccam이 이 일을 대신합니다. 계정마다 `ccam add`를 실행한 뒤 `ccam personal`과 `ccam work`, 또는 직접 이름을 붙인 `ccwork` 같은 단축 명령으로 시작하세요. [처음 설정하기](/docs/quick-start)가 단계별로 안내하고, [가이드](/guides/multiple-claude-code-accounts)는 직접 설정하는 방법도 보여 줍니다.

## 다른 계정에서 대화를 이어 가려면 어떻게 하나요?

그 폴더에서 `ccam next --continue`를 실행하세요. 폴더의 마지막 대화를 다음 계정으로 넘깁니다(여유가 가장 많은 계정으로 넘기려면 `--auto`). Claude Code 안에서는 [ccam 플러그인](/docs/install#claude-code-plugin)의 `/ccam:switch`가 지금 세션에 대해 같은 일을 합니다. 두 계정이 대화 기록을 공유하면(`ccam group set default --add history`, 또는 두 계정만의 그룹: `ccam group add pair --items history --members work,side`) 새 계정이 바로 그 대화를 열고, 공유하지 않으면 Claude Code가 대화를 새 계정의 대화 기록에 복사합니다. 대화 전체 대신 짧은 요약으로 시작하려면 `--brief`를 붙이세요. 모든 옵션은 [한도에 걸렸을 때 이어 가기](/features/next)에 있습니다.

## ccam이 제 로그인 정보를 보거나 외부로 보내나요?

ccam은 Claude 로그인을 계정끼리 공유하거나 복사하지 않으며, MCP 서버 로그인도 복사하지 않습니다. 계정의 액세스 토큰은 Anthropic의 사용량 엔드포인트에 그 계정의 사용량을 물을 때만 읽습니다. `ccam usage`, 대시보드, `ccam doctor`, 그리고 자동 선택(`ccam next --auto`, `ccam pick`, `ccam agent`, `--fallback`, 세션이 한도에 걸렸을 때의 `auto_switch`)이 여기에 해당합니다. 만료된 토큰은 대시보드와 `ccam usage --refresh`에서만 갱신하며, macOS 키체인에 있는 로그인은 Claude Code가 갱신하게 합니다. `usage_source = "claude"`라면 어디에도 토큰을 보내지 않고, 저장된 로그인(파일이나 macOS 키체인 항목)은 아직 쓸 수 있는지 확인할 때만 읽습니다. `ccam ext`와 `ccam doctor`는 계정의 MCP 로그인 이름만 읽고 토큰은 읽지 않습니다. ccam에는 텔레메트리가 없습니다. 이런 조회 말고 ccam이 스스로 보내는 요청은 대시보드가 GitHub에 새 ccam 릴리스를 확인하는 것뿐이며, 여기에는 사용자나 계정에 관한 정보가 담기지 않습니다.

## 원격 서버에서는 어떻게 로그인하나요?

SSH 세션에서 평소처럼 `ccam add`나 `ccam login <name>`을 실행하세요. Claude Code가 서버에서 로그인을 기다리므로, 내 컴퓨터의 브라우저는 열리지 않는 `http://localhost:<port>/callback?code=…` 페이지에서 멈춥니다. 브라우저에서 그 주소를 복사해 터미널에 붙여 넣으면 ccam이 서버의 Claude Code에 넘겨 로그인을 마칩니다. 주소에는 일회용 코드가 들어 있으니 다른 사람에게 보여 주지 마세요.

## 계정은 어디에 저장되나요?

계정마다 폴더 하나씩 `~/.local/share/ccam/profiles/<name>/`에 저장됩니다. macOS에서는 Claude Code가 로그인 자체를 그 폴더에서 만든 이름으로 키체인에 보관하므로, `ccam rename`이 거기서는 폴더의 이전 이름을 그대로 둡니다.

## 기존 ~/.claude는 어떻게 되나요?

`ccam import`나 `ccam migrate`를 실행하지 않는 한 아무 일도 일어나지 않습니다. import는 폴더를 제자리에 등록하므로 일반 `claude`와 `ccam <name>`이 같은 계정과 설정을 계속 씁니다. `ccam migrate`는 그 폴더의 설정, `CLAUDE.md`, 확장 기능, MCP 서버를 공유 그룹 `default`에 복사하며, 폴더는 읽기만 합니다.

## ccam은 어떤 시스템을 지원하나요?

Linux(Ubuntu, Debian, Fedora, Arch, Alpine 등), macOS, Windows 10과 11을 지원하며, Windows에서는 네이티브로도 WSL 안에서도 쓸 수 있습니다. Windows에서 `settings.json` 같은 파일을 공유하려면 개발자 모드가 필요합니다. 폴더 공유는 개발자 모드 없이도 되며, 개발자 모드가 꺼져 있으면 첫 `ccam add`가 MCP 서버와 확장 기능만 공유하는 `default` 그룹을 만듭니다([Windows에서 공유하기](/features/share#on-windows)).

## MCP 서버가 왜 한 계정에서만 보이나요?

세션 안에서 `claude mcp add`로 추가한 서버는 그 계정에만, `-s user` 없이 추가했다면 지금 폴더에서만 저장됩니다. 다음에 그 계정을 시작하면 ccam이 알려 주고, `ccam mcp list`와 `ccam ext`에서도 보입니다. `ccam mcp import <account> <server>`로 공유 그룹에 옮기세요.

## ccam을 쓰면 Claude Code가 느려지나요?

ccam을 거쳐 Claude Code를 시작하면 약 4밀리초가 더 걸립니다. 노트북에서 `scripts/perf-check.sh`로 잰 값입니다. ccam은 작은 파일 하나를 읽고 공유 링크를 확인한 뒤 자신을 `claude`로 바꾸므로, 기본적으로는 작업하는 동안 실행되고 있지 않습니다. Windows는 프로세스를 바꿀 수 없어서 ccam이 Claude Code를 시작하고 끝날 때까지 기다리며, 그동안 아무것도 하지 않습니다. `relay`나 `auto_switch`를 켜면 다른 계정에서 대화를 이어 갈 수 있도록 ccam이 대화형 세션마다 같은 방식으로 옆에서 계속 실행됩니다.

## ccam은 어떻게 업데이트하나요?

`ccam update`를 실행하세요. 최신 릴리스를 내려받아 체크섬을 확인하고 `ccam` 파일을 교체합니다. `ccam update --check`는 새 릴리스가 있는지만 알려 줍니다. 대시보드도 새 릴리스가 있으면 알려 주며, `U`를 누르면 확인을 받은 뒤 설치합니다. ccam이 알아서 업데이트하는 일은 없습니다. `.deb` 패키지로 설치했다면 새 `.deb`를 apt로 설치하세요. [업데이트](/docs/install#update)를 참고하세요.

## ccam은 어떻게 제거하나요?

`ccam uninstall`을 실행하세요. 지울 것을 보여 주고 먼저 확인을 받은 뒤, 모든 계정(먼저 로그아웃), 단축 명령, `~/.config/ccam`, `~/.local/share/ccam`, `~/.local/state/ccam`, 그리고 `ccam` 명령을 지웁니다. 가져온 `~/.claude`는 그룹에서 공유하던 항목의 사본을 받아 그대로 남습니다. [설치](/docs/install#uninstall)를 참고하세요.

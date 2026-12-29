# ccam — Claude Code Account Manager (Claude Code 다중 계정 관리)

[English](README.md) · **한국어** · 웹사이트: https://ccam.dev

- 회사 계정과 개인 계정을 섞지 않고 컴퓨터 한 대에서 Claude Code를 쓰세요. ccam은 여러 Claude Code 계정을 따로 두고 명령 하나로 바꾸는 무료 오픈소스 명령줄 도구입니다.
- 계정마다 별도의 CLAUDE_CONFIG_DIR에 자기 로그인을 따로 두고, MCP 서버, 설정, CLAUDE.md, 확장 기능, 대화 내역 중 계정끼리 공유할 것을 고릅니다.
- Linux, macOS, Windows에서 명령 하나로 설치한 뒤, 계정마다 ccam add를 실행합니다.
- ccam은 비공식 프로젝트이며 Anthropic과 제휴하거나 Anthropic의 보증을 받은 것이 아닙니다.

![터미널 녹화: ccam add work로 두 번째 계정에 로그인하고, ccwork와 ccam personal로 각 계정의 폴더에서 Claude Code를 시작하고, ccam usage로 두 계정의 사용량을 봅니다](docs/demo.gif)

<sub>예시 계정과 예시 사용량으로 녹화했고, Claude Code 자리에는 대역이 실행됩니다.</sub>

`ccam`은 Linux, macOS, Windows 터미널에서 Claude Code 계정 여러 개를 추가하고 바꿔 쓰게 해 주는 단일 바이너리 도구입니다. 계정마다 `CLAUDE_CONFIG_DIR`을 따로 두어 로그인을 분리하고, MCP 서버·설정·전역 CLAUDE.md·확장 기능·대화 내역은 항목별로 공유할지 고릅니다.

> **이용약관을 먼저 확인하세요.** 계정을 여러 개 쓰는 것이 허용되는지는 각 계정의 Anthropic 이용약관(Pro·Max는 [Consumer Terms](https://www.anthropic.com/legal/consumer-terms), Team·Enterprise는 [Commercial Terms](https://www.anthropic.com/legal/commercial-terms), 모두에게 [Usage Policy](https://www.anthropic.com/legal/aup))과 소속 조직의 정책에 따릅니다. ccam은 계정의 한도를 늘리거나 합치거나 숨기지 않으며, 모든 계정은 자기 한도에서 멈춥니다. ccam은 요청할 때, 또는 `auto_switch`를 켜 두면(Linux, macOS) 한도에서 스스로, 작업을 다른 계정으로 이어 갈 뿐입니다. 그것이 내 계정들에 허용되는지는 사용자가 판단할 일입니다.

> **Team·Enterprise 시트.** 자동 선택(`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, 대시보드의 `n`, 그리고 켜 두었다면 [`auto_switch`](https://ccam.dev/ko/features/next#auto-switch))은 같은 Claude Team이나 Enterprise 조직의 시트 사이에서도 계정을 바꿉니다. Anthropic 고객센터는 "팀 플랜의 각 시트는 한 명의 지정된 개인에게 할당되며, 그 사람만 사용할 수 있습니다", "사용자는 다른 사용자의 계정을 통해 작업을 라우팅하여 해당 사용자의 남은 사용량을 사용할 수 없습니다"라고 안내합니다([Team 플랜](https://support.claude.com/ko/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129), [Enterprise 플랜](https://support.claude.com/ko/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)도 마찬가지). 따라서 시트 사이에서 자동 선택을 쓰면 Anthropic 이용약관을 위반할 수 있습니다. 시트 사이에서 쓸지는 사용자가 판단할 일이니, 이 기능에 기대기 전에 소속 조직과 Anthropic에 확인하세요. 개인 요금제(Pro, Max)는 위의 안내를 따릅니다.

프로그램 출력(메시지, 질문, 도움말)은 모두 영어입니다.

## ccam을 쓰는 이유

- **로그인을 복사하지 않습니다.** 계정마다 자기 폴더에서 한 번 로그인하고, 토큰 갱신은 Claude Code가 그 폴더에서 직접 합니다. 계정을 바꿔도 다른 계정이 로그아웃되지 않고, 여러 계정을 동시에 실행할 수 있습니다.
- **기본으로는 Claude Code 옆에서 돌아가는 프로세스가 없습니다.** ccam은 `exec`로 `claude`가 됩니다. 래퍼·프록시·데몬이 없고, 실행할 때 더해지는 시간은 약 4 ms입니다. (`exec`이 없는 Windows에서는 Claude Code가 끝날 때까지 기다렸다가 종료 코드를 그대로 돌려줍니다.) `config.toml`에 `relay = true`(Linux·macOS에서는 `auto_switch = true`도)를 두면, 대화를 다른 계정으로 이어 갈 수 있도록 ccam이 대화형 세션마다 옆에서 기다립니다.
- **그룹이 공유할 것을 정합니다.** 그룹은 공유할 항목(MCP 서버·설정·CLAUDE.md·확장 기능·대화 내역)과 계정을 정하고, 계정은 여러 그룹에 들 수 있습니다. MCP 서버는 `--mcp-config`로 넘기므로 실행할 때 `.claude.json`을 고치지 않습니다. (계정이 MCP 공유를 그만두거나 다시 시작할 때, `ccam mcp import`, Remote Control에서만 백업을 남기고 고칩니다.)
- **바꾸기 전에 계획을 보여 주고 백업합니다.** 파일을 옮기기 전의 계획 출력(폴더 안에서 서로 다른 파일도 알려 줌), 백업, `--dry-run`, 원자적 쓰기, 그리고 중간에 멈춘 변경까지 마무리하는 `ccam doctor --fix`.
- **스크립트도 한도에 대응합니다.** `ccam --fallback work -p "…"`는 `work`가 한도에 걸리면 여유가 가장 많은 계정으로 같은 명령을 다시 실행하고, `ccam pick`은 병렬 작업자마다 다른 계정을 줍니다. 여유 있는 계정이 없으면 둘 다 종료 코드 75로 끝내거나 `--wait`로 기다립니다. 대화형 세션은 상태줄이 `ccam next --auto --continue`를 알려 주고, `auto_switch = true`(Linux, macOS. 기본은 꺼짐, 실험적 기능)면 Claude Code가 한도에서 멈춘 세션을 ccam이 여유 있는 다른 계정으로 스스로 옮깁니다. 같은 Team이나 Enterprise 조직 안에서는 `auto_switch`를 포함한 이 선택이 작업을 다른 시트로 옮기므로 Anthropic 이용약관 위반이 될 수 있습니다(위의 "Team·Enterprise 시트" 참고).
- **다른 계정에서 도는 subagent.** Claude Code 세션에서 `ccam agent "<작업>"`을 부르면 같은 폴더에서 다른 계정의 `claude -p`가 세션의 권한 모드·effort로 작업을 하고 Claude의 마지막 답을 돌려줍니다. 그래서 긴 작업의 일부가 다른 계정의 사용량을 씁니다. 그 계정이 한도에 걸리면 에이전트의 대화는 다음 계정에서 이어지고, `--resume <id>`로 에이전트에 후속 작업을 줍니다. [herdr](https://github.com/ogulcancelik/herdr)나 Herdr 앱 안에서는 `ccam agent --pane`이 에이전트를 별도 pane(Herdr 앱에서는 도우미 터미널)의 대화형 Claude Code로 띄워, 작업하는 것을 보고 권한 질문에 직접 답할 수 있습니다(부른 세션의 계정도 후보가 됩니다). ccam 플러그인이 Claude Code에 언제 쓰는지 알려 줍니다. 한 Team·Enterprise 조직 안에서는 다른 시트를 쓰므로 위와 같은 주의가 필요합니다.
- **프로젝트마다 맞는 계정.** `ccam folder work ~/code/company`로 그 폴더에서 이름 없이 실행하면 `work`가 열립니다.
- **정적 바이너리 하나입니다.** Linux, macOS, Windows를 지원하고, 설치할 런타임이 없고, 설치와 업데이트는 체크섬을 확인하며, 텔레메트리가 없습니다.

Paradev, claude-swap, CCS, clauth, CAAM, cux 등과의 비교: [ccam.dev/ko/compare/account-switchers](https://ccam.dev/ko/compare/account-switchers).

## 설치

```bash
curl -fsSL https://ccam.dev/install.sh | sh
```

리눅스(우분투·데비안·페도라·아치·알파인 등)와 macOS를 지원합니다. `~/.local/bin/ccam`이 생깁니다. 체크섬을 확인한 뒤 설치하고, `~/.local/bin`이 `PATH`에 없으면 알려 줍니다. 그 밖의 방법:

- Windows 10·11: PowerShell에서 `irm https://ccam.dev/install.ps1 | iex`. 체크섬을 확인한 뒤 `%USERPROFILE%\.local\bin\ccam.exe`를 설치하고 그 폴더를 사용자 `PATH`에 더합니다. 폴더 공유는 그대로 되고, 파일 하나를 공유하려면(`settings.json`, `CLAUDE.md`, `history.jsonl`) 개발자 모드가 필요합니다. Windows는 그 모드(또는 관리자)에서만 파일 링크를 만들게 해 주기 때문입니다. 그래서 개발자 모드가 아니면 첫 `ccam add`가 MCP 서버와 확장 기능만 공유하는 `default` 그룹을 만듭니다. 스크립트를 다시 실행하면 세션이 옛 바이너리로 돌고 있어도 업데이트되고, 하드 링크로 만든 단축 명령도 새 버전으로 바꿉니다.
- Homebrew(macOS, Linux): `brew install jhyunwoo/tap/ccam`, 업데이트는 `brew upgrade ccam`
- `.deb`: [릴리스](https://github.com/jhyunwoo/ccam/releases)에서 받아 `sudo apt install ./ccam_*.deb`
- 소스: `go install github.com/jhyunwoo/ccam/cmd/ccam@latest` (Go 1.26 이상. 릴리스 태그로 빌드하면 그 버전을 알려 주므로 `ccam update`도 됩니다)

Claude Code(`claude`)가 먼저 설치되어 있어야 합니다.

Claude Code 플러그인(Claude Code 2.1.275 이상): `/plugin install ccam --marketplace jhyunwoo/ccam`. 한도에서의 알림과 한도 기록, `/ccam:switch`, `auto_switch`, Claude의 `ccam agent` 사용은 이 플러그인이 있어야 합니다. 플러그인을 설치하면 Claude Code가 사용량을 확인하고, `ccam agent`로 작업의 일부를 다른 계정의 에이전트에 맡기고, `ccam pick`으로 다른 계정에서 작업자를 띄우고, `ccam ext`로 빠진 스킬의 원인을 설명합니다. 플러그인의 스킬 `/ccam:agent-driven-development`는 구현 계획의 작업과 검토를 `ccam agent`로 다른 계정에서 돌립니다. 두 번째 플러그인 `/plugin install ccam-agents --marketplace jhyunwoo/ccam`은 이 세션이 띄운 `ccam agent`(돌리는 계정과 함께)와 Claude Code 자체의 하위 에이전트를 트리로 패널과 상태 줄에 보여 주고, 한도에서 또는 `--resume`으로 이어 간 실행은 이어받은 실행 아래에 둡니다(mod를 돌리는 Claude Code가 필요). 터미널에서는 `ccam agent --list`가 에이전트 목록을 보여 주고, `--session <id>`는 그 세션의 것만 보여 줍니다. 세 번째 플러그인 `/plugin install ccam-herdr --marketplace jhyunwoo/ccam`은 [herdr](https://github.com/ogulcancelik/herdr)나 Herdr 앱을 쓰는 사람용입니다. herdr 사이드바에 에이전트 이름을 `claude · <계정>`으로 보여 주고, Herdr 앱 터미널에는 `ccam.account=<계정>` 라벨을 붙이며, herdr나 Herdr 앱이 재시작되면 각 pane(Herdr 앱에서는 보존한 터미널)의 대화를 같은 계정으로(`ccam run <계정> --resume <id>`, 세션의 시작 플래그·권한 모드·effort와 함께) 다시 엽니다. [안내](https://ccam.dev/ko/guides/herdr)

## 업데이트

```bash
ccam update            # 최신 릴리스 설치
ccam update --check    # 새 릴리스가 있는지 알려 주기만 함
```

`ccam update`는 내 시스템용 릴리스를 받아 릴리스의 `checksums.txt`(SHA-256)로 확인한 뒤, `ccam` 바이너리를 파일 이름 바꾸기 한 번으로 교체합니다. 단축 명령은 이 파일을 가리키는 링크라 함께 새 버전이 됩니다. `--version v0.2.0`은 그 릴리스를 설치하고(이전 버전도 가능), `ccam --dry-run update`는 받을 파일과 바꿀 파일만 보여줍니다. 대시보드(터미널에서 `ccam`)는 열 때마다 GitHub에 최신 릴리스를 묻고, 새 버전이 있으면 알려 줍니다. `U`를 누르고 확인하면 업데이트합니다. 다른 명령은 확인하지 않고, 묻지 않고 업데이트하는 일은 없습니다. `.deb`로 설치했다면 apt에 맡깁니다. [릴리스](https://github.com/jhyunwoo/ccam/releases)에서 새 `.deb`를 받아 `sudo apt install ./ccam_<버전>_linux_<아키텍처>.deb`를 실행하세요. 설치 스크립트를 다시 실행해도 `~/.local/bin`의 ccam이 업데이트됩니다.

## 빠른 시작

```bash
ccam add             # 이름 → 로그인 방식 → 그룹 → 단축 명령? → 요약 → 브라우저 로그인
ccam add work --shortcut ccwork    # 두 번째 계정, 단축 명령 ccwork

ccwork               # 단축 명령으로 work 계정의 Claude Code
ccam work --resume   # 이름으로 열기, 뒤의 인자는 그대로 claude에 전달
ccam                 # 대시보드: 계정·에이전트·시간별 토큰·그룹·폴더·확장 기능·MCP 서버 로그인·점검
ccam folder work ~/code/company   # 그 폴더에서 이름 없이 실행하면 work
ccam usage           # 모든 계정의 5시간·주간·모델별(Fable) 사용률
ccam next --continue # 한도에 걸리면 다음 계정에서 같은 대화 이어가기
ccam --fallback work -p "fix the tests"   # 스크립트: 한도에 걸리면 다른 계정으로 다시 실행
ccam agent "find why TestParse fails"     # Claude Code 안에서: 다른 계정으로 도는 subagent
ccam agents          # 모든 계정의 백그라운드 세션. ccam attach <id>로 열기
```

이미 쓰던 `~/.claude`가 있으면 `ccam import`로 제자리에 등록합니다 (옮기거나 복사하지 않음).

쓰던 설정을 공유 설정의 출발점으로 삼으려면 `ccam migrate`를 실행합니다. `~/.claude`의 settings.json, CLAUDE.md, 확장 기능, MCP 서버를 공유 그룹으로 복사합니다. 원래 폴더는 읽기만 하고, 대화 내역은 `--history`를 줄 때만 복사합니다. 터미널에서는 먼저 복사할 항목을 체크 목록에서 고르고, 그다음 복사할 내용을 보여준 뒤 확인을 받습니다 (`ccam --dry-run migrate`는 보여주기만 함). MCP 서버의 저장된 로그인(OAuth)은 복사하지 않습니다. 복사한 로그인은 다른 쪽을 로그아웃시키기 때문입니다. 대신 `/mcp`로 직접 로그인할 계정을 계획에 알려 줍니다.

SSH로 접속한 원격 서버에서 로그인할 때는 내 컴퓨터의 브라우저가 열리지 않는 `http://localhost:<포트>/callback?code=…` 페이지에서 멈춥니다. 그 주소를 `ccam add`나 `ccam login`이 실행 중인 터미널에 붙여 넣으면 ccam이 서버의 Claude Code에 전달해 로그인을 마칩니다.

## 명령

| 명령 | 하는 일 |
| --- | --- |
| `ccam` | 전체 화면 대시보드 (터미널이 아니면 목록 출력). Tokens 탭은 모든 계정이나 한 계정의 시간별·날짜별 토큰을 차트와 API 정가로 환산한 달러 금액으로 보여 주고, ccam의 상태 폴더에 기록해 둠. Claude Code가 오래된 대화를 지우므로(기본 30일) 빈 곳이 없게 하려면 그보다 자주 이 탭을 열 것 |
| `ccam <이름\|번호> [claude 인자]` | 그 계정으로 `claude` 실행. 인자는 해석하지 않고 그대로 전달 |
| `<단축 명령> [claude 인자]` | 계정에 단축 명령이 있으면 그 이름으로 바로 실행 |
| `ccam add [이름]` | 계정 추가. 터미널에서는 마법사, `--no-login`·`--group <그룹>`·`--no-group`·`--shortcut <명령>`도 가능. `--api --key-from env:NAME\|command:CMD`는 API 키 계정이고, 다른 엔드포인트는 `--base-url`·`--auth bearer`·`--model`로 지정. `--token-from env:NAME\|command:CMD`는 `claude setup-token`의 토큰을 쓰는 계정 |
| `ccam shortcut <이름> [명령] [--remove]` | 계정의 단축 명령 보기·만들기·이름 바꾸기·지우기 |
| `ccam list [--json]` | 계정 목록 |
| `ccam use <이름>` | 기본 계정 (`ccam -p "…"`처럼 이름 없이 실행할 때) |
| `ccam folder [이름] [폴더] [--remove]` | 그 폴더와 하위 폴더에서 이름 없이 실행할 때 쓸 계정. 인자가 없으면 목록 |
| `ccam --fallback [이름] -p …` | 계정이 사용량 한도에 걸리면 여유가 가장 많은 계정으로 다시 실행 (`-p` 실행만) |
| `ccam --no-auto-switch [이름] [claude 인자]` | `auto_switch = true`여도 이 세션은 한도에 걸렸을 때 다른 계정으로 옮기지 않음. 오래 도는 보안 스캔처럼 다시 시작하면 끊기는 작업용 |
| `ccam next [--auto] [--continue [--brief]] [--dsp] [-- claude 인자]` | 다음 계정으로. `--auto`는 사용량으로 고르고 이유를 알려 줌 (`--max-usage`, `--strategy headroom\|expiring\|expiring-weekly\|balance`, `--wait`). `--continue --brief`는 마지막 대화의 요약으로 새 대화를 시작함. `--dsp`는 `--dangerously-skip-permissions`를 붙임. claude 옵션은 `--` 뒤에: `ccam next -c --auto -- --model opus` |
| `ccam pick [--json] [--model m] [--wait]` | 스크립트용으로 여유가 가장 많은 계정 이름 출력. 함께 시작한 작업자는 서로 다른 계정, 없으면 종료 코드 75 |
| `ccam agent [--pane] [--model m] [--resume id] [--json] <작업>` | 이 폴더에서 다른 계정(부른 계정은 제외)으로 `claude -p`를 부른 세션의 권한 모드·effort로 실행하고 Claude의 마지막 답을 출력. herdr나 Herdr 앱 안에서 `--pane`을 주면 대신 새 pane(Herdr 앱에서는 터미널)의 대화형 Claude Code로 띄우고 부른 계정도 후보가 됨. 그 계정이 한도에 걸리면 다른 계정에서 대화를 이어 감. `--resume`은 에이전트의 대화를 이어 감, 여유 있는 계정이 없으면 종료 코드 75 |
| `ccam agents [--all] [--json]` | 모든 계정의 백그라운드 세션과 열린 세션을 한 목록으로. `--all`은 끝난 세션도 포함 |
| `ccam attach <id\|이름> [claude 인자]` | 백그라운드 세션을 그 세션을 시작한 계정으로 열기 (겹치지 않는 id 앞부분이나 이름 일부로도 됨) |
| `ccam ext [이름] [--json]` | 계정마다 로드되는 스킬·명령·플러그인·MCP 서버·훅과 그 출처, 문제 |
| `ccam usage [--watch] [--json] [-v] [--source live\|claude\|cache]` | 사용량 (줄임 `ccam u`). `--source claude`는 Claude Code가 조회하므로 ccam이 토큰을 보내지 않음 |
| `ccam usage --usable-first` | 여유 있는 계정, 한도에 걸린 계정(가장 먼저 풀리는 순), 사용량을 모르는 계정 순으로 표시 |
| `ccam usage import <파일\|-> [--hold 10m]` | 다른 컴퓨터가 잰 사용량을 받아 씀: `ccam usage --json \| ssh laptop ccam usage import - --hold 10m`. 이메일과 조직으로 계정을 맞추고, 로그인은 읽거나 보내지 않음. `--hold`는 그 시간 동안 이 컴퓨터가 조회하지 않게 함 |
| `ccam tokens [--hours 24] [--limit 25] [-a 계정] [--json]` | 이 컴퓨터의 대화로 계정별·프롬프트별 보낸 토큰과 받은 토큰, 그리고 Claude API 정가로 환산한 달러 금액(추정치이며 구독 요금과는 무관). 숫자·시각·모델·폴더 이름만 보여 주고 내용은 보여 주지 않음. 대화 내역을 공유할 때 어느 계정인지 알 수 없는 요청(이 명령이 없던 ccam이 옮긴 대화 등)은 `?`로 셈 |
| `ccam ccusage [-a 이름[,이름…]] [ccusage 인자]` | 모든 계정(또는 `-a`로 고른 계정)의 대화로 [ccusage](https://ccusage.com)의 토큰·비용 보고서. 그룹으로 대화 기록을 공유하는 계정은 그 그룹의 대화가 모두 들어감. ccusage 인자는 그대로 전달되고, 도구를 지정하지 않으면 찾은 다른 코딩 도구(Codex 등)도 함께 셈: `ccam ccusage claude daily`. `blocks`는 5시간 구간이 계정마다 따로라 계정 하나를 지정: `ccam ccusage -a work blocks --active`. PATH에 Bun이 있으면 `bun x --bun ccusage`(설치된 ccusage, 없으면 Bun이 받은 것을 Node.js 없이 실행), 없으면 설치된 ccusage, 그다음 `npx ccusage@latest`로 실행. Bun과 npx는 ccam 자신의 폴더에서 시작하므로 지금 폴더가 실행할 프로그램을 고를 수 없고, `./.ccusage/ccusage.json`이나 상대 경로 `--config`는 전체 경로로 넘김 |
| `ccam config [list\|get\|set\|unset\|path]` | ccam 설정 보기와 바꾸기. 저장하기 전에 값을 검사함 ([설정](#설정)) |
| `ccam desktop [이름] [--delete]` | 실험 기능, macOS와 Windows: 계정마다 따로 쓰는 Claude Desktop 창 ([Claude Desktop](#claude-desktop)) |
| `ccam menubar [install\|uninstall]` | macOS: 메뉴 막대에서 사용량 보기와 계정 작업. [SwiftBar](https://github.com/swiftbar/SwiftBar)(`brew install swiftbar`)로 표시 |
| `ccam group [add\|set\|join\|leave\|show\|rename\|remove]` | 그룹: 계정 여럿이 공유할 것. 바꿀 때는 계획을 보여 주고 확인 후 실행 |
| `ccam share <이름>` | 계정이 무엇을 어느 그룹으로 공유하는지 보기 |
| `ccam mcp add\|add-json\|list\|remove\|import` | 공유 MCP 서버 |
| `ccam login\|logout <이름>` | 다시 로그인 / 로그아웃 (로그인과 MCP 서버 로그인을 지움. 함께 사라지는 것이 있으면 먼저 물어봄). `ccam login --expired`는 로그인이 더는 안 되는 계정을 차례로 모두 로그인 |
| `ccam rename` / `ccam remove` | 이름 변경 / 삭제 (먼저 로그아웃하고, 폴더는 휴지통으로) |
| `ccam import [폴더]` | 기존 폴더 등록 |
| `ccam migrate [폴더]` | 기존 설정(기본 `~/.claude`)을 공유 그룹으로 복사. 원본은 바꾸지 않음. `--group`, 항목 옵션, `--history`, `--yes` |
| `ccam doctor [--fix]` | 링크·권한·로그인·버전·사용량 형식 점검과 수리 |
| `ccam statusline install` | Claude Code 상태줄에 계정과 사용량 막대(5h, 7d, Fable) 표시 |
| `ccam update [--check] [--version vX.Y.Z]` | 최신(또는 지정한) 릴리스로 업데이트, 체크섬 확인 |
| `ccam uninstall` | 모든 계정(먼저 로그아웃), 단축 명령, ccam 폴더, ccam 자신을 지움. 가져온 폴더는 그대로 |
| `ccam shims install` | 단축 명령 링크를 다시 만듦 (ccam을 옮긴 뒤 등) |
| `ccam version` | 버전 출력 (`ccam -v`도 같음) |
| `ccam completion bash\|zsh\|fish\|powershell` | 자동완성 |

앞에 `--dry-run`을 붙이면 실행하지 않고 할 일만 보여줍니다 (`ccam --dry-run work`). 실행(`ccam <이름>`, `run`, `next`, `agent`, `attach`, `ccusage`), `group`, `migrate`, `folder`, `shortcut`, `pick`, `config`, `update`, `uninstall`, `doctor --fix`에서 쓸 수 있습니다. `list`, `usage`, `share`, `ext`처럼 읽기만 하는 명령은 받아들이되 어차피 아무것도 바꾸지 않고, 나머지는 실제로 실행하는 대신 거절합니다.

## 설정

```bash
ccam config                          # 모든 설정과 값
ccam config set auto_max_usage 80    # 자동 선택이 80% 미만인 계정을 먼저 고름
ccam config set auto_max_weekly 97   # 주간·모델별 한도에는 따로 정한 선을 씀
ccam config set work.auto false      # work를 자동 선택에서 뺌
ccam config set work.max_usage 60    # work만의 auto_max_usage
ccam config set work.slot 1          # 번호 바꾸기. 쓰는 번호면 서로 맞바꿈
ccam config unset work.max_usage
```

모든 키는 `ccam config --help`에 있습니다. `auto`를 끈 계정은 `ccam next`, `pick`, `agent`, `--fallback`, `auto_switch`, 대시보드의 `n`이 고르지 않습니다. `ccam work`로는 그대로 열리고, 그 계정의 세션은 한도에 걸리면 전처럼 다른 계정으로 옮깁니다. 대시보드에서는 Accounts 탭의 `t`로 켜고 끕니다. 사용량 선은 선호일 뿐이라 모든 계정이 선을 넘으면 여유가 가장 많은 계정을 고르고, 100%인 계정은 고르지 않습니다.

**setup-token 계정.** `ccam add ci --token-from env:CLAUDE_TOKEN_CI`(또는 `command:pass show claude/ci`)는 `claude setup-token`의 토큰으로 로그인하는 계정을 추가합니다. ccam은 토큰을 저장하지 않고, 실행할 때마다 읽어 `CLAUDE_CODE_OAUTH_TOKEN`으로 Claude Code에 넘깁니다. 사용량 API는 이 토큰에 답하지 않으므로 상태줄과 Claude Code의 한도 메시지가 알린 값을 보여 주고, 그전에는 `usage not known yet`으로 표시합니다. 누구의 구독인지 ccam이 알 수 없으므로 자동 선택은 사용량을 알게 된 뒤에, `--cross-org`(또는 `cross_org = true`)가 있을 때만 이 계정을 고르고, `auto_switch`는 이 계정과 세션을 주고받지 않습니다.

## Claude Desktop

실험 기능이며 macOS와 Windows에서 됩니다. `ccam desktop work`는 평소 쓰는 Claude Desktop과 다른 계정의 창 옆에 work 계정의 창을 따로 엽니다. 설치된 앱을 별도 데이터 폴더(`--user-data-dir`)로 띄우는 방식이라 창마다 한 번씩 로그인합니다. ccam은 로그인을 복사하지 않고, 그 창에 어느 계정으로 로그인했는지 확인하지 않습니다. 평소 쓰는 Claude Desktop은 건드리지 않습니다. Anthropic이 Claude Desktop용으로 문서화한 옵션이 아니라서 앱의 다음 버전에서 안 될 수 있습니다.

`ccam desktop`은 창 목록과 디스크 크기를 보여 줍니다(창 하나가 수백 MB일 수 있음). `ccam remove`는 창 폴더를 휴지통으로 옮기고, `ccam rename`은 이름을 함께 바꾸고, `ccam desktop <이름> --delete`는 지웁니다. 창이 열려 있으면 모두 거절합니다. Windows에서는 사용자용으로 설치한 앱이어야 하고, 창을 닫아도 File > Exit 전까지는 열린 것으로 봅니다.

## 공유

그룹은 정한 항목을 그 그룹의 계정끼리 공유합니다: `ccam group add team --items history --members work,side`. 계정은 여러 그룹에 들 수 있지만 한 항목은 한 그룹에서만 받습니다. 처음 추가한 계정이 `default`(MCP 서버·설정·CLAUDE.md·확장 기능)를 만들고 다음 계정들은 거기에 들어갑니다.

| 항목 | 방식 |
| --- | --- |
| MCP 서버 | 그룹의 `mcp.json`을 실행할 때 `--mcp-config`로 전달 (실행할 때 `.claude.json`은 건드리지 않음. 공유를 그만두는 계정은 그룹 서버를 자기 `.claude.json`에 받음) |
| settings.json, 전역 CLAUDE.md | 그룹 파일로 심볼릭 링크 |
| 에이전트·명령·스킬·플러그인 | `agents/ commands/ skills/ plugins/ output-styles/ rules/` 폴더 링크 |
| 대화 내역 | `projects/`와 `history.jsonl` 링크 → 다른 계정에서 `--continue`/`--resume` |

로그인 파일(`.credentials.json`, `.claude.json`)은 어떤 경우에도 공유되지 않습니다. 그룹을 바꾸면 영향받는 모든 계정을 계획 하나로 옮기고, 원본을 `.ccam-backup/<시각>/`에 남기고, 파일이 서로 다르면 "keep group / use mine / merge JSON" 중에서 고르게 합니다. 그룹 이전의 `config.toml`은 그룹으로 읽고 다음 저장 때 새 형식으로 쓰며, 옛 파일은 `config.toml.bak`으로 남깁니다.

세션 안에서 `claude mcp add`로 넣은 서버는 그 계정에만, `-s user`가 없으면 그 폴더에서만 쓰이게 저장됩니다. 다음 실행 때 ccam이 폴더와 함께 알려 주면 `ccam mcp import <계정> <서버>`로 그룹에 옮기세요. `.claude.json`을 직접 고치는 방식이 필요하면 `config.toml` 맨 위(첫 `[[group]]`, `[[profile]]`, `[[folder]]`보다 위)에 `mcp_strategy = "sync"`를 둡니다. 계정이 따로 가진 같은 이름의 서버는 그대로 둡니다.

대화 내역을 공유하는 두 계정이 같은 폴더에서 동시에 돌면 경고합니다.

## 사용량

```
$ ccam usage
 1 personal  just now
   5-hour   ██████████████░░░░░░  72%  resets in 1h 40m
   Weekly   ████████░░░░░░░░░░░░  41%  resets in 3d 6h
   Fable    ██████████████████░░  88%  resets in 1d 6h
 2 work      just now
   5-hour   ██░░░░░░░░░░░░░░░░░░   8%  resets in 4h 12m
   Weekly   ████░░░░░░░░░░░░░░░░  19%  resets in 5d 2h
 3 side      12m ago (cached)
   5-hour   ████████████████████ 100%  resets in 22m
   Weekly   ██████████████░░░░░░  68%  resets in 1d 9h
→ Most headroom: work   (open it with ccam next --auto)
```

각 계정의 토큰으로 사용량 API를 동시에 조회합니다 (계정당 3초 제한, 60초 캐시). 이 API는 공개 문서가 없어 바뀔 수 있습니다. 실패하면 마지막 값이나 상태줄이 모아 둔 값을 보여주고, `ccam doctor`가 형식 변경을 알려 줍니다. 주간 줄 끝의 `ahead of pace`는 사용률이 그 주의 지나간 비율보다 15%p 이상 높다는 뜻입니다(첫날에는 표시하지 않음). Claude Code가 한도에 걸렸다고 알린 구간은(플러그인 훅이 기록) 초기화될 때까지 100%로 봅니다. 만료된 토큰은 `--refresh`를 쓰거나 대시보드를 열 때만 갱신합니다. macOS 키체인에 있는 로그인은 ccam이 잠깐 띄운 Claude Code가 갱신하고, 나머지는 ccam이 갱신합니다 (30초까지 걸릴 수 있음, Claude Code를 어떻게 시작했든 그 계정이 실행 중이면 갱신하지 않음).

## herdr와 Herdr 앱

[herdr](https://github.com/ogulcancelik/herdr)나 Herdr 앱에서는 각 Claude Code 세션이 어느 계정인지 보이고, 재시작한 뒤에도 같은 계정의 같은 대화로 돌아옵니다. 컴퓨터마다 한 번 설정합니다([전체 가이드](https://ccam.dev/ko/guides/herdr)).

1. **버전.** ccam 0.21.0 이상(herdr만 쓰면 0.20.0으로 충분). herdr는 `herdr status`가 보여 주는 실행 중인 서버 버전이 0.9.2 이상이어야 합니다. Herdr 앱은 0.1.21(herdr-core 0.1.23, `hc --version`)로 확인했습니다.
2. **`PATH`.** 새 패널이나 터미널에서 `command -v ccam`이 경로를 출력해야 합니다. 훅은 `ccam hook herdr`를, 복원은 패널의 셸에서 `ccam run …`을 실행하기 때문입니다. Herdr 앱에서는 `hc`나 `herdr-core`도 그 `PATH`에 있어야 합니다.
3. **플러그인.** ccam으로 시작한 세션 안에서 계정 이름 표시와 복원용으로 `/plugin install ccam-herdr --marketplace jhyunwoo/ccam`을, `ccam agent --pane`으로 다른 계정에 작업을 넘기려면 `/plugin install ccam --marketplace jhyunwoo/ccam`도 설치합니다. 그룹으로 확장 기능을 공유하는 계정은 모두 불러옵니다. `ccam ext`에서 `-`로 표시된 계정은 불러오지 않으므로 그 계정에서도 설치하세요.
4. **herdr 자체의 Claude Code 연동은 쓰지 않기.** `herdr integration install claude`를 쓰면 herdr가 ccam이 아직 보고하지 않은 패널을 `~/.claude`의 그냥 `claude --resume`으로 다시 엽니다. `grep -l herdr-agent-state ~/.local/share/ccam/profiles/*/settings.json`이 이 연동을 불러오는 계정 설정을 보여 주므로(`ccam migrate`가 `~/.claude`에서 복사하기도 함) 거기서 그 `SessionStart` 훅을 지우세요.
5. **세션은 ccam으로 시작하기.** 패널이나 터미널에서 `ccam c2`나 `ccam "$(ccam pick)"`을 실행합니다. 그냥 `claude`, `herdr agent start --kind claude`, Herdr 앱 + 메뉴의 Claude 탭으로 연 세션에는 계정이 없습니다. Herdr 앱에서는 `herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'`로 `ccam c2`를 실행하는 탭을 열 수 있습니다.
6. **확인.** 첫 턴이 끝나면 herdr 사이드바의 패널 이름이 `claude · c2`가 됩니다. Herdr 앱에서는 `hc get $HC_TERMINAL_ID`에 `"ccam.account":"c2"`가 보이고, 재시작한 뒤 돌아오는 터미널이면 `"keep":true`도 보입니다. `herdr server stop` 뒤 `herdr`를 다시 실행하면(herdr 패널의 프로그램이 모두 끝남) 패널이 `ccam run c2 --resume <id> …`로 다시 열립니다. 단 `~/.config/herdr/config.toml`에 `resume_agents_on_restore = false`가 있으면 열리지 않습니다.

## 파일 위치

```
~/.config/ccam/config.toml           계정 목록과 공유 설정
~/.local/share/ccam/profiles/<이름>/  계정별 CLAUDE_CONFIG_DIR
~/.local/share/ccam/groups/<그룹>/    공유 저장소
~/.local/share/ccam/desktop/<이름>/   계정별 Claude Desktop 창 (ccam desktop)
~/.local/state/ccam/                 사용량 캐시, 한도 기록, 마지막 사용 시각, 메모
~/.local/state/ccam/locks/           실행 표시와 잠금 파일
~/.local/bin/<단축 명령>              ccam을 가리키는 링크 (만든 계정만)
```

`CCAM_HOME`을 지정하면 모든 경로가 그 아래로 바뀝니다 (테스트용).

## 성능

`ccam <이름>`은 `config.toml` 하나만 읽고 `lstat`으로 링크를 확인한 뒤 `exec`로 `claude`가 됩니다. 일반 노트북에서 ccam이 더하는 시간은 p95 약 4 ms, 메모리는 12 MB입니다. `exec`이 없는 Windows에서는 같은 콘솔로 `claude.exe`를 띄우고 끝날 때까지 기다리고, `relay = true`나 `auto_switch = true`면 Linux·macOS에서도 대화형 세션을 자식 프로세스로 띄우고 옆에서 기다립니다. `CCAM_TRACE=1`이면 단계별 시간을, `CCAM_PPROF=<파일>`이면 CPU 프로파일을 남깁니다.

## 문제 해결

- 무엇이든 이상하면 `ccam doctor`, 고칠 수 있는 것은 `ccam doctor --fix` (바뀌는 파일은 백업).
- "공유 링크에 문제가 있어 실행을 멈췄습니다" → 공유 항목 자리에 실제 파일이 생긴 경우입니다. `doctor --fix`가 다시 그룹에 링크합니다. 그룹에 사본이 없으면 그 파일이 그룹 사본이 되고, 있으면 그룹 사본을 두고 원본을 백업합니다.
- 로그인 만료 → `ccam login <이름>`. 액세스 토큰만 만료됐다면(`access token expired`) 그 계정을 한 번 실행하면 Claude Code가 갱신합니다.

## 개발

```bash
go build ./cmd/ccam
go test ./...
golangci-lint run
scripts/perf-check.sh            # hyperfine으로 실행 경로 목표 확인
scripts/bench-compare.sh main    # benchstat으로 20% 넘는 회귀 검사
```

설계와 결정 기록은 [docs/PLAN.md](docs/PLAN.md), Claude Code 폴더 조사는 [docs/claude-layout.md](docs/claude-layout.md), 수동 점검표는 [docs/manual-qa.md](docs/manual-qa.md)에 있습니다.

## 라이선스

[MIT](LICENSE). ccam은 비공식 프로젝트이며 Anthropic과 제휴하거나 Anthropic의 보증을 받은 것이 아닙니다.

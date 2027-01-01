---
title: 개인정보 처리방침
metaTitle: ccam 개인정보 처리방침
description: ccam이 컴퓨터에 저장하는 데이터, 보내는 요청과 받는 곳, 데이터를 지우는 방법, ccam.dev 웹사이트가 기록하는 내용을 설명합니다.
updated: 2027-01-01
order: 8
translation: machine
sourceHash: "b77492b0d268"
---

이 방침은 Linux, macOS, Windows용 ccam 프로그램과 ccam의 Claude Code 플러그인, 웹사이트 ccam.dev에 적용됩니다. 2027년 1월 1일부터 시행합니다.

ccam은 사용자의 컴퓨터에서 실행됩니다. ccam 자체 계정도, 데이터를 받는 서버도, 원격 측정도, 광고도 없습니다. ccam 개발자는 사용자의 로그인, 대화, 사용량을 받지 않습니다.

## ccam이 컴퓨터에 저장하는 데이터

ccam은 선택한 계정으로 Claude Code를 시작하고 계정별 사용량을 보여 주기 위해 다음 데이터를 읽고 저장합니다.

- **계정 정보.** 이메일 주소, 계정 ID, 조직의 ID와 이름, 요금제 종류를 Claude Code의 파일에서 `config.toml`로 복사합니다. 계정 목록을 보여 주고, 다른 계정으로 로그인한 것을 알아차리고, 자동 선택이 한 조직을 벗어나지 않게 하는 데 씁니다.
- **로그인.** 계정의 로그인은 Claude Code가 계정 폴더나 시스템의 자격 증명 저장소에 저장합니다. ccam은 사용량을 조회할 때 액세스 토큰을, 만료된 로그인을 갱신할 때 리프레시 토큰을 읽습니다. 직접 갱신한 로그인을 저장할 때만 로그인을 쓰며, 다른 계정으로 복사하지 않습니다.
- **API 키와 setup-token.** 키나 토큰 자체가 아니라 환경 변수 이름처럼 그것을 읽어 올 곳만 저장합니다. 계정을 시작할 때 읽어 그 Claude Code에 넘깁니다.
- **사용량과 활동.** 계정이 한도를 얼마나 썼는지, 토큰 수, 계정을 마지막으로 쓴 시각, 어떤 대화가 다른 계정으로 옮겨 갔는지를 저장합니다.
- **대화.** Claude Code는 대화 기록을 계정 폴더에 저장합니다. ccam은 대화를 이어 가고 토큰을 세기 위해 이 기록을 읽습니다. `--brief`를 쓰면 대화 일부가 담긴 요약을 저장합니다.

각 데이터의 위치와 임시 파일의 보관 기간은 [파일 목록](/docs/commands#files)에 있습니다.

## ccam이 보내는 데이터와 받는 곳

ccam이 직접 보내는 요청은 HTTPS로 다음 서비스에 갑니다.

| 서비스 | 보내는 때 | 보내는 내용 |
| --- | --- | --- |
| Anthropic, `api.anthropic.com` | 명령이나 대시보드가 사용량을 조회할 때, ccam이 사용량을 보고 계정을 고를 때 | 해당 계정의 액세스 토큰 |
| Anthropic, `platform.claude.com` | 대시보드나 `ccam usage --refresh`가 만료된 로그인을 갱신할 때 | 해당 계정의 리프레시 토큰과 로그인 클라이언트 ID |
| GitHub, `github.com` | 대시보드나 `ccam update`가 새 릴리스를 확인할 때, 업데이트를 내려받을 때 | 릴리스 요청. 사용자나 계정에 관한 내용은 없습니다 |

모든 요청이 그렇듯 이 서비스들은 사용자의 IP 주소도 보게 됩니다. Anthropic은 받은 데이터를 자체 [개인정보 처리방침](https://www.anthropic.com/legal/privacy)에 따라, GitHub는 [GitHub 개인정보 보호정책](https://docs.github.com/en/site-policy/privacy-policies/github-privacy-statement)에 따라 처리합니다.

`usage_source = "claude"`로 설정하면 Claude Code가 사용량을 조회하며, ccam은 이를 위해 토큰을 보내지 않습니다. ccam은 데이터를 팔거나 다른 누구에게도 넘기지 않습니다.

## ccam이 시작하는 프로그램

ccam은 사용자를 대신해 다른 프로그램을 시작하며, 각 프로그램은 자체 약관에 따라 데이터를 처리합니다.

- Claude Code와 Claude Desktop은 프롬프트와 파일을 Anthropic이나 계정에 설정한 API 엔드포인트로 보냅니다. ccam은 이 통신을 읽거나 바꾸지 않습니다.
- `ccam ccusage`는 별도 프로젝트인 ccusage를 실행하며, npm에서 내려받을 수 있습니다.
- 사용자가 추가한 MCP 서버, 훅, 플러그인은 Claude Code 안에서 실행됩니다.

## 데이터 보관과 삭제

데이터는 사용자가 지울 때까지 컴퓨터에 남습니다.

- `ccam logout <name>`은 계정을 로그아웃합니다.
- `ccam remove <name>`은 계정을 제거합니다. 계정 폴더는 `~/.local/share/ccam/trash/`로 옮겨지며, 거기서 완전히 지울 수 있습니다. `ccam import`로 등록한 계정은 폴더와 로그인이 그대로 남습니다.
- `ccam uninstall`은 지울 항목을 보여 주고 확인을 받은 뒤 모든 계정과 ccam의 폴더를 지웁니다. 가져온 폴더는 남습니다. Homebrew, winget, `.deb` 패키지로 ccam을 설치했다면 `ccam uninstall`을 먼저 실행한 다음 그쪽에서 프로그램을 제거하세요. 프로그램만 제거하면 데이터가 남습니다.

Claude 계정에 관해 Anthropic이 보유한 데이터는 Anthropic에 문의하세요.

## ccam.dev 웹사이트

- 이 사이트는 Cloudflare가 호스팅하며, Cloudflare는 사이트를 전송하고 보호하기 위해 IP 주소, 브라우저, 페이지 같은 요청의 기술 데이터를 처리합니다. 설치 스크립트 요청도 여기에 포함되며, 그 요청 로그는 개발자가 볼 수 있습니다. 자세한 내용은 Cloudflare의 [개인정보 처리방침](https://www.cloudflare.com/privacypolicy/)에 있습니다.
- 방문 수는 쿠키를 쓰지 않는 Cloudflare Web Analytics로 셉니다.
- 선택한 색 테마와 언어 안내를 닫았는지는 브라우저에 저장됩니다. 사이트로 보내지 않습니다.

## 변경과 문의

이 방침이 바뀌면 이 페이지의 날짜도 바뀌며, 달라진 내용은 GitHub의 [이 페이지 변경 기록](https://github.com/jhyunwoo/ccam/commits/main/site/content/en/docs/privacy.md)에서 볼 수 있습니다. 영어 글이 원본입니다.

개인정보에 관한 질문은 [GitHub 이슈](https://github.com/jhyunwoo/ccam/issues)로 남겨 주세요. 이슈는 공개되므로 토큰과 개인 정보는 적지 마세요.

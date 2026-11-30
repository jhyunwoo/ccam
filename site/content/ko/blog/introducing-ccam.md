---
title: ccam을 소개합니다
description: "ccam을 만든 이유, Claude Code 계정을 여러 개 쓰는 사람에게 ccam이 해 주는 일, 그리고 작업을 방해하지 않도록 만든 방식을 소개합니다."
updated: 2026-11-29
order: 1
translation: reviewed
sourceHash: "1c216080e7ca"
---

ccam은 한 컴퓨터에서 Claude Code 계정을 둘 이상 쓰는 사람을 위한 작은 명령줄 도구입니다. 개인 계정과 회사 계정을 함께 쓰거나, 긴 프로젝트 하나에 계정 여러 개를 쓰는 경우입니다.

## 문제

Claude Code는 [`CLAUDE_CONFIG_DIR`](/guides/claude-config-dir)로 계정을 여러 개 쓸 수 있게 해 줍니다. 계정마다 폴더 하나씩입니다. 그런데 실제로 써 보면 폴더 하나하나가 섬처럼 떨어져 있습니다. 설정, `CLAUDE.md`, MCP 서버, 에이전트, 스킬을 폴더마다 다시 설정하고 손으로 맞춰 줘야 합니다. 대화는 시작한 계정에 묶여 있습니다. 그리고 한 계정이 사용량 한도에 걸렸는지는 직접 써 봐야 알 수 있습니다.

## ccam이 하는 일

- `ccam add`는 폴더를 만들고 로그인을 진행하며, 원하면 `ccwork`처럼 이름을 직접 정한 단축 명령도 붙여 줍니다.
- `ccam work`와 `ccwork`는 그 계정으로 Claude Code를 시작하고 모든 인자를 그대로 넘깁니다.
- MCP 서버, 설정, `CLAUDE.md`, 확장 기능은 항목별로, 계정별로 골라 링크로 공유합니다. 로그인은 절대 공유하지 않습니다.
- `ccam usage`는 모든 계정의 5시간 사용량과 주간 사용량을 보여 주고, `ccam next --continue`는 다음 계정에서 대화를 이어 갑니다.

## 작업을 방해하지 않는 설계

세션을 시작할 때마다 실행하는 도구라면 그 비용을 느낄 수 없어야 합니다. ccam은 설정 파일 하나를 읽고, 공유 링크를 하나당 시스템 콜 한두 번으로 확인한 뒤, 자신을 `claude`로 바꿉니다. 더 걸리는 시간은 약 4밀리초이고, 기본적으로 작업하는 동안에는 실행되고 있지 않습니다.

파일도 조심스럽게 다룹니다. 공유를 바꿀 때마다 시작하기 전에 계획을 보여 주고 원본은 백업 폴더에 남깁니다. `ccam doctor`는 링크, 권한, 로그인을 점검하고 안전하게 고칠 수 있는 것은 고칩니다.

## 직접 써 보기

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add
```

[처음 설정하기](/docs/quick-start)가 계정 두 개를 추가하는 과정을 안내하고, [Claude Code 여러 계정 쓰기](/guides/multiple-claude-code-accounts)는 ccam을 쓸 때와 쓰지 않을 때의 방법을 설명합니다.

ccam은 비공식 오픈 소스 프로젝트이며 Anthropic과 관련이 없고 Anthropic이 보증하지도 않습니다. 계정을 여러 개 써도 되는지는 각 계정에 적용되는 약관에 따라 다릅니다. 의견과 번역은 [GitHub](https://github.com/jhyunwoo/ccam)에서 언제든 환영합니다.

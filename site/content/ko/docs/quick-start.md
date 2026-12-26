---
title: 처음 설정하기
metaTitle: "처음 설정하기: Claude Code 계정 추가와 전환"
description: "ccam을 처음부터 설정합니다. Claude Code 계정을 추가하고, 기존 설정을 가져오고, ccwork 같은 단축 명령을 만들고, 플러그인을 켜고, 사용량을 확인합니다."
updated: 2026-12-26
order: 2
translation: machine
sourceHash: "a786d54356d8"
---

설치를 막 마친 상태에서 시작해, 명령 한 단어로 계정을 바꿔 가며 쓸 수 있을 때까지 안내합니다. 먼저 [ccam을 설치](/docs/install)하세요. Claude Code가 설치되어 있어야 합니다. 이미 Claude Code를 쓰고 있다면 시작하기 전에 이 페이지 끝의 [이미 ~/.claude를 쓰고 있다면](#already-using-claude)을 읽어 보세요.

## 1. 첫 번째 계정 추가

```sh
ccam add
```

마법사가 `personal`이나 `work` 같은 계정 이름, 다른 계정과 공유할 항목, 단축 명령을 만들지(3단계 참고)를 차례로 묻습니다. 그다음 `claude auth login`이 브라우저를 열면 로그인하면 됩니다. 원격 컴퓨터에서는 브라우저가 열리지 않는 `http://localhost:…/callback` 페이지에서 멈출 수 있는데, 그 주소를 터미널에 붙여 넣으면 ccam이 로그인을 마무리합니다. 로그인이 끝나면 다음과 같이 표시됩니다.

```console
✓ personal (me@example.com) added
  no shortcut (add one with `ccam shortcut personal ccpersonal`)
```

## 2. 기존 설정 가져오기

Claude Code를 써 왔다면 설정, `CLAUDE.md`, 확장 기능은 `~/.claude`에, MCP 서버는 `~/.claude.json`에 있습니다. 첫 계정을 추가하고 나면 마법사가 이것들을 공유 그룹인 `default`에 복사할지 묻습니다. 복사하면 모든 계정이 같은 설정을 씁니다. 그때 복사하지 않았거나 마법사 없이 계정을 추가했다면 직접 실행하세요.

```sh
ccam migrate
```

어느 쪽이든 ccam은 무엇을 복사할지 먼저 보여 주고 확인을 받습니다. `~/.claude`는 읽기만 하고, 로그인 정보는 절대 복사하지 않으며, 대화 기록은 `--history`를 붙였을 때만 복사합니다. 자세한 내용은 [기존 설정 복사하기](/features/share#copy-an-existing-setup)를 참고하세요.

## 3. 두 번째 계정 추가

```sh
ccam add work
```

이름은 명령줄에 이미 주었으므로 마법사는 이름을 묻지 않고, `default`가 선택된 상태로 참여할 그룹을 보여 줍니다. 이번에는 `ccwork`처럼 이 계정만의 단축 명령을 만들어 한 단어로 시작할 수 있게 하세요. 그룹을 고르면 마법사가 이렇게 묻습니다.

```console
 Create a shortcut command for work? [y/N]
 A command such as ccwork that opens Claude Code as this account.
```

`y`를 누르고 이름을 입력하거나, 그냥 Enter를 눌러 제안된 이름을 씁니다.

```console
 Shortcut name [ccwork]: █
 a-z, 0-9, '.', '-' and '_'; Enter alone uses ccwork
```

이어서 브라우저에서 다른 계정으로 로그인합니다. ccam이 계정과 단축 명령을 알려 줍니다.

```console
✓ work (work@example.com) added
  shortcut: ccwork
```

## 4. 계정 전환

`ccam work`를 실행하면 work 계정으로 Claude Code가 시작됩니다. 단축 명령 질문을 건너뛰었다면 언제든 추가할 수 있습니다.

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

이제 아래 명령 중 무엇을 실행해도 work 계정으로 Claude Code가 시작됩니다(`2`는 `ccam list`에 나오는 이 계정의 번호입니다).

```sh
ccwork
ccam work
ccam 2
```

`ccam`만 실행하면 [대시보드](/features/dashboard)가 열립니다. 화살표 키나 번호로 계정을 고르고 Enter를 누르세요. 계정으로 시작하는 모든 방법은 [계정 전환](/features/launch)에 정리되어 있습니다.

단축 명령이나 계정 이름 뒤에 쓴 내용은 그대로 Claude Code에 전달되므로, 평소 쓰던 옵션을 그대로 쓰면 됩니다.

```sh
ccwork --resume
ccam work -p "fix the failing test" --output-format json
cat error.log | ccwork -p "what caused this?"
```

## 5. 플러그인과 상태 표시줄 켜기

두 단계만 더 하면 사용량 한도를 다루기가 훨씬 쉬워집니다. 먼저 Claude Code 안에서 ccam 플러그인을 설치합니다.

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

플러그인을 설치하면 세션이 사용량 한도에 걸렸을 때 알려 주고, 그 계정을 너무 일찍 다시 고르지 않도록 한도를 기록합니다. `/ccam:switch`도 생기고, Claude가 `ccam agent`로 작업 일부를 다른 계정에 맡길 수 있게 됩니다. 설치는 한 번이면 됩니다. `default` 그룹이 확장 기능과 `settings.json`을 공유하므로 그룹의 모든 계정에 플러그인이 들어갑니다. 어느 계정이 플러그인을 불러오는지는 `ccam ext`로 확인합니다. 스킬과 명령을 어디에 쓰면 좋은지는 [스킬과 플러그인](/docs/skills)에서 설명합니다.

그다음 Claude Code의 상태 표시줄에 계정 이름과 사용량을 띄웁니다.

```sh
ccam statusline install
```

이제 상태 표시줄에 `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`처럼(한도마다 막대와 초기화까지 남은 시간이 나옵니다) 표시되므로 한도에 갑자기 걸리는 일이 줄어듭니다.

## 6. 공유할 항목 고르기

기본적으로 MCP 서버, `settings.json`, 전역 `CLAUDE.md`, 확장 기능(에이전트, 명령, 스킬, 플러그인)은 `default` 그룹을 통해 모든 계정이 공유합니다. 대화 기록은 공유하지 않습니다. 계정을 바꿔 가며 대화를 이어 가려면 대화 기록을 그룹에 추가하세요.

```sh
ccam group set default --add history
```

ccam은 무엇이든 바꾸기 전에 계정마다 옮길 파일을 먼저 보여 줍니다. 자세한 내용은 [계정 간 공유](/features/share)를 참고하세요.

## 7. 사용량 확인과 한도에서 이어 가기

```sh
ccam usage
ccam next --continue
```

`ccam usage`는 모든 계정의 5시간 사용량과 주간 사용량을 보여 줍니다([모든 계정 사용량 보기](/features/usage)). 계정이 한도에 걸리면 `ccam next --continue`로 같은 대화를 다음 계정에서 열고, Claude Code 안에서는 `/ccam:switch`로 같은 일을 합니다([한도에 걸렸을 때 이어 가기](/features/next)). Linux와 macOS에서는 [계정 자동 전환](/features/auto-switch)을 켜 두면 ccam이 알아서 옮겨 줍니다. 긴 작업이라면 Claude가 [`ccam agent`](/features/agent)로 작업 일부를 다른 계정에 맡길 수도 있습니다.

## 이미 ~/.claude를 쓰고 있다면

다시 로그인하지 말고 기존 폴더를 등록하세요.

```sh
ccam import
```

폴더는 원래 자리에 그대로 있고, 일반 `claude`도 전과 똑같이 동작합니다.

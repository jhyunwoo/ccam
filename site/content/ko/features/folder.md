---
title: 폴더별 계정
description: "ccam folder로 폴더마다 쓸 계정을 정합니다. 계정 이름 없이 Claude Code를 시작하면 그 폴더와 하위 폴더에서는 정한 계정(예: 회사 코드에는 work)이 열립니다."
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "1495a2d4c672"
---

`ccam folder`는 폴더마다 쓸 계정을 정합니다. 예를 들어 회사 코드에는 `work`를 쓰도록 `ccam folder work ~/code/company`를 실행하면, `~/code/company`와 그 하위 폴더에서 계정 이름 없이 실행할 때 Claude Code가 `work`로 시작됩니다. 그 밖의 폴더에서는 전처럼 기본 계정이 시작됩니다. `ccam personal`이나 `ccpersonal` 같은 단축 명령으로 계정을 직접 지정하면 항상 그 계정이 시작됩니다.

## 사용법

```sh
ccam folder work ~/code/company     # use work in ~/code/company and below
ccam folder personal                # use personal in the current folder
ccam folder                         # list the folders and the account used here
ccam folder --remove ~/code/company # stop using an account there
cd ~/code/company/api && ccam -p "summarise the open issues"   # runs as work
```

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

다음 실행은 폴더의 계정을 씁니다.

- `ccam -p "…"`처럼 첫 인자가 Claude Code 옵션인 모든 실행
- 이름 없는 `ccam run`과 `ccam --dry-run`
- `ccam --fallback -p "…"`의 첫 시도
- 대시보드(인자 없는 `ccam`). 심볼릭 링크를 거쳐 폴더에 들어왔어도 폴더의 계정에 커서를 두고 열립니다.

## 옵션

| 옵션 | 동작 | 기본값 |
| --- | --- | --- |
| `<account>` | 쓸 계정의 이름이나 번호 | |
| `[folder]` | 폴더. 상대 경로와 절대 경로 모두 됩니다 | 현재 폴더 |
| `--remove` | 정확히 그 폴더의 항목을 지웁니다 | 꺼짐 |
| `--dry-run` | 지원합니다. 저장하지 않고 바뀔 내용만 출력합니다 | 꺼짐 |

## 동작 방식

폴더 하나가 `~/.config/ccam/config.toml`의 `[[folder]]` 항목 하나입니다. 어차피 실행할 때마다 읽는 파일입니다.

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. `ccam folder`는 폴더를 심볼릭 링크까지 따라간 절대 경로로 바꿔 저장합니다. 같은 폴더를 다시 정하면 계정을 바꿉니다.
2. 이름 없이 실행하면 폴더 항목을 살펴봅니다. 항목이 하나도 없으면 바로 기본 계정을 씁니다.
3. 항목이 있으면 작업 폴더를 각 `path`와 문자열로 비교합니다. 그 폴더 자체이거나 그 아래 폴더일 때만 맞는 것으로 보고, 앞글자만 같은 폴더는 해당하지 않습니다(`/code/company`는 `/code/companyx`를 포함하지 않습니다). 가장 깊은 항목이 이기므로 `~/code`는 `personal`, `~/code/company`는 `work`로 정할 수 있습니다.
4. 작업 폴더가 있는 그대로는 어느 항목과도 맞지 않을 때만, 심볼릭 링크를 따라간 경로로 한 번 더 비교합니다.
5. Windows와 macOS에서는 파일 시스템이 대개 그렇듯 대소문자를 구분하지 않고 비교합니다.

`config.toml` 말고는 아무 파일도 읽지 않으므로, 폴더 안에서 실행해도 측정할 만큼 느려지지 않습니다(항목이 있든 없든 4.0 ms, `hyperfine` 300회).

## 안전장치와 예외 상황

- `ccam rename`은 폴더 항목도 새 이름으로 옮기고, `ccam remove`는 삭제한 계정의 항목을 지웁니다.
- 항목의 계정이 더는 없으면 그 폴더에서 이름 없이 실행할 때 `<folder> is set to account "<name>", which does not exist. Change it with ccam folder`로 멈춥니다. `ccam doctor`는 이런 항목과 폴더가 사라진 항목을 알려 줍니다.
- 상위 폴더의 계정을 물려받는 하위 폴더에서 `ccam folder --remove`를 실행하면, ccam은 상위 폴더를 알려 주고 아무것도 지우지 않습니다.
- `ccam next`는 순서나 사용량으로 고르며 폴더는 보지 않습니다.

## 관련 문서

- [계정 전환](/features/launch)
- [단축 명령](/features/shortcuts)
- [계정 추가](/features/accounts)
- [명령어 레퍼런스](/docs/commands)

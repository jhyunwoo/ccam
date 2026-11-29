---
title: ccam 업데이트
description: "ccam update는 SHA-256을 확인한 뒤 ccam을 GitHub의 최신 릴리스로 바꿉니다. --check는 확인만 하고, --version은 지정한 릴리스 태그를 설치합니다."
updated: 2026-11-29
order: 18
translation: machine
sourceHash: "1324c921768b"
---

`ccam update`는 GitHub에서 ccam 릴리스를 내려받아 릴리스의 `checksums.txt`로 확인한 뒤, 실행 중인 바이너리를 이름 바꾸기 한 번으로 교체합니다. 설치 스크립트나 압축 파일로 ccam을 설치했을 때 쓰세요. [대시보드](/features/dashboard)도 열릴 때마다 GitHub에 최신 릴리스를 물어보고 `U`로 업데이트를 제안하며, 확인을 받은 뒤 같은 단계를 실행합니다. 다른 명령은 GitHub에 접속하지 않으므로 오프라인에서도 똑같이 동작합니다.

## 사용법

```sh
ccam update                    # install the latest release
ccam update --check            # only say whether a newer release exists
ccam update --version v0.3.0   # install that release, even an older one
ccam --dry-run update          # show what would be downloaded and replaced
```

```console
$ ccam update --check
ccam 0.5.0 is available (you have 0.4.0). Run `ccam update`.
$ ccam --dry-run update
Would update ccam 0.4.0 → 0.5.0:
  download  https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
  verify    with https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/checksums.txt
  replace   /home/you/.local/bin/ccam
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.4.0 → 0.5.0 (/home/you/.local/bin/ccam)
```

더 새 릴리스가 없으면 `ccam 0.4.0 is up to date.`를 출력하고 아무것도 바꾸지 않습니다. `--version`으로 지금 버전을 지정하면 `ccam 0.4.0 is already installed.`를 출력합니다.

## 옵션

| 옵션 | 동작 | 기본값 |
| --- | --- | --- |
| `--check` | 더 새 릴리스가 있는지만 알려 줍니다 | 꺼짐 |
| `--version <tag>` | `v0.3.0` 같은 릴리스 태그를 설치합니다. 지금보다 새 버전이든 이전 버전이든 됩니다 | 최신 |
| `--dry-run` | 지원합니다. 최신 태그를 찾고(`--version`을 주지 않았다면), 바이너리에 같은 확인을 거친 뒤, 내려받지 않고 다운로드, 체크섬, 교체 경로만 출력합니다 | 꺼짐 |

`--check`와 `--version`은 함께 쓸 수 없습니다. 태그는 `vMAJOR.MINOR.PATCH` 형식이어야 하며, 사전 릴리스나 빌드 접미사를 붙일 수 있고 앞의 `v`는 생략해도 됩니다. 그 밖의 값은 `--version takes a release tag such as v0.3.0, not "1.2"`처럼 실패합니다.

환경 변수 `CCAM_RELEASES_URL`로 `https://github.com/jhyunwoo/ccam/releases`를 미러나 테스트용 주소로 바꿀 수 있습니다. 구조는 같아야 합니다. `<url>/latest`는 `<url>/tag/<tag>`로 리디렉션되고, 파일은 `<url>/download/<tag>/<asset>`에 있어야 합니다.

## 동작 방식

ccam은 설치된 바이너리를 건드리기 전에 내려받은 파일부터 확인하고, 이름 바꾸기 한 번으로 바이너리를 교체합니다. 이 코드는 Claude Code를 시작할 때는 전혀 실행되지 않습니다.

1. 실행 중인 바이너리를 찾아 심볼릭 링크를 따라간 실제 경로를 구합니다. 교체되는 것은 이 실제 경로입니다.
2. `--version`이 없으면 리디렉션을 따라가지 않고 `<releases>/latest`를 요청해 `Location` 헤더(`…/tag/v0.5.0`)에서 태그를 읽습니다. GitHub API 대신 릴리스 페이지를 쓰므로 API의 시간당 60회 제한에 걸리지 않습니다. 10초가 지나면 조회를 포기합니다.
3. 태그를 엄격한 패턴으로 확인합니다. 태그는 다운로드 주소와 출력되는 셸 명령에 들어가므로 `/`, `%`, 공백, 셸 특수 문자가 들어간 태그는 통과하지 못합니다. 그다음 실행 중인 버전과 비교하며, 사전 릴리스는 정식 릴리스보다 앞선 버전으로 봅니다.
4. 바이너리를 교체해도 되는지 판단합니다(아래 참고).
5. `ccam_<os>_<arch>.tar.gz`(Windows는 `ccam_windows_<arch>.zip`)와 `checksums.txt`를 동시에 내려받으며, 둘을 합쳐 2분까지 기다립니다. 파일마다 256 MB까지만 받습니다.
6. 다른 무엇보다 먼저 압축 파일의 SHA-256이 `checksums.txt`의 해당 줄과 맞아야 합니다. 그 줄이 없거나 체크섬이 다르면 `nothing was changed`와 함께 업데이트를 멈춥니다.
7. 압축 파일을 읽어 `ccam`이라는 이름의 첫 일반 파일(Windows zip에서는 `ccam.exe`)을 꺼냅니다. 디렉터리, 링크 등 다른 항목은 무시하며, 바이너리도 256 MB까지만 받습니다.
8. 새 바이너리를 기존 파일과 같은 권한으로 바이너리 옆의 임시 파일 `.ccam.tmp*`에 쓰고, 디스크에 기록한 뒤 기존 파일 위로 이름을 바꿉니다.

태그 조회부터 이름 바꾸기까지 전체 흐름은 다음과 같습니다.

<!-- motion:update-pipeline -->

압축 파일과 `checksums.txt`는 동시에 내려받으며, 체크섬이 맞을 때까지는 아무것도 쓰지 않습니다. 이름 바꾸기는 원자적이라서 도중에 멈추거나 디스크가 가득 차도 옛 바이너리나 새 바이너리 중 하나가 온전히 남을 뿐, 반쯤 바뀐 파일이 남지 않습니다. `~/.local/bin/ccwork` 같은 단축 명령은 ccam 바이너리를 가리키는 심볼릭 링크이므로 아무것도 바꾸지 않아도 새 버전으로 실행됩니다.

Windows에서는 실행 중인 프로그램 파일을 교체하거나 지울 수 없고 이름만 바꿀 수 있습니다. 그래서 ccam은 새 바이너리를 `ccam.exe.new`에 쓰고, 실행 중인 `ccam.exe`의 이름을 `ccam.exe.old`로 바꾼 뒤, 새 파일의 이름을 `ccam.exe`로 바꿉니다. 마지막 단계에 실패하면 옛 바이너리의 이름을 되돌립니다. 다음 업데이트 때 지울 수 있는 `ccam.exe.old` 파일을 지우며, 이전 `ccam.exe.old`로 실행 중인 세션이 남아 있으면 실행 중인 바이너리의 이름을 대신 `ccam.exe.old-<time>`으로 바꿉니다. 심볼릭 링크가 아닌 하드 링크로 만든 단축 명령([단축 명령](/features/shortcuts))도 바로 새로 만들어 새 버전을 실행하게 합니다. 방금 교체한 바이너리뿐 아니라 ccam이 만든, 이전 버전 ccam을 가리키는 하드 링크도 모두 새로 만듭니다.

### 패키지로 설치한 경우

`.deb`로 설치한 ccam은 apt가 관리하는 파일입니다. apt 몰래 교체하면 패키지 데이터베이스와 실제 파일이 어긋납니다. 그래서 ccam은 내려받기 전에 바이너리를 누가 관리하는지 확인합니다.

<!-- motion:update-managed -->

1. `/usr/bin`, `/bin`, `/usr/sbin`, `/sbin`에 있는 바이너리는 패키지가 관리하는 것으로 봅니다.
2. 그 밖의 위치라도 `dpkg`가 설치되어 있고 `dpkg -S <path>`가 성공하면 패키지가 관리하는 것으로 봅니다.
3. 둘 다 아니면 바이너리 옆에 임시 `.ccam-update-*` 파일을 만들었다 지워 보며 쓸 수 있는 폴더인지 확인합니다.

패키지가 관리하는 바이너리면 ccam은 멈추고 apt로 업데이트하는 방법을 출력합니다.

```console
$ ccam update
ccam: /usr/bin/ccam was installed by a package, so `ccam update` leaves it alone.
To update the .deb, download ccam_0.5.0_linux_amd64.deb from https://github.com/jhyunwoo/ccam/releases/tag/v0.5.0 and run:
  sudo apt install ./ccam_0.5.0_linux_amd64.deb
Or install a copy in ~/.local/bin with the install script:
  curl -fsSL https://ccam.dev/install.sh | sh
```

Linux가 아닌 시스템에서는 설치 스크립트 줄만 출력하며, Windows에서는 `irm https://ccam.dev/install.ps1 | iex`입니다. 폴더에 쓸 수 없으면 ccam을 `~/.local/bin`에 설치하는 설치 스크립트를 다시 실행하라고 안내합니다.

## 안전장치와 예외 상황

- 개발 빌드는 버전을 `dev`로 표시하고 비교할 릴리스가 없으므로 `ccam update`와 `ccam update --check`가 거부합니다. `ccam update --version vX.Y.Z`로 그 위에 릴리스를 설치할 수 있습니다. `go install`로 만든 빌드는 [ccam 설치](/docs/install#other-ways-to-install)를 참고하세요.
- 내려받기 실패, 내 플랫폼용 파일 없음, 체크섬 불일치 중 어느 경우든 설치된 바이너리는 그대로 남습니다.
- 없는 릴리스는 `there is no release <tag>`로 실패합니다. GitHub가 HTTP 403이나 429로 거부하면 요청 한도에 걸렸을 가능성이 높다고 알리고 나중에 다시 시도하라고 안내합니다.
- `--check`는 읽기만 합니다. 바이너리가 패키지 관리 대상인지, 쓸 수 있는지는 확인하지 않습니다.
- 이전 태그로 `--version`을 주면 이전 버전으로 되돌릴 수 있습니다.

## 관련 문서

- [ccam 설치](/docs/install)
- [명령어 레퍼런스](/docs/commands)
- [자주 묻는 질문](/docs/faq)

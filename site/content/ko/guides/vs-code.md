---
title: VS Code에서 Claude Code 계정 여러 개 쓰기
description: "VS Code의 Claude Code 확장에서 폴더마다 다른 Claude 계정을 쓰는 법입니다. ccam 계정마다 VS Code 프로필을 하나씩 만들며, 되는 것과 안 되는 것도 정리했습니다."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "8e72ac43ccec"
---

VS Code의 Claude Code 확장은 ccam에 어떤 계정이 있든 `~/.claude`를 씁니다. 계정마다 VS Code 프로필을 하나씩 만들면 폴더마다 자기 계정으로 열립니다.

- 창 두 개에서 두 계정을 동시에 쓸 수 있습니다.
- VS Code가 폴더의 프로필을 기억하며, 다시 시작해도 그대로입니다.
- 확장은 ccam에 이미 있는 로그인을 씁니다. 다시 로그인하지 않습니다.

VS Code의 통합 터미널에서는 이 설정이 필요 없습니다. 다른 터미널과 똑같이 `ccam work`를 쓰면 됩니다.

## 설정하기

계정마다 한 번만 하면 됩니다. 여기서는 `work` 계정과 `~/code/company` 폴더를 예로 듭니다.

**1. 계정 폴더를 찾습니다.** `ccam list --json`이 `dir`로 보여 줍니다.

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. VS Code 프로필을 만듭니다.** 명령 팔레트를 열어 **Profiles: New Profile…** 명령을 실행하고 이름을 `work`로 정합니다. Default 프로필에서 복사하면 쓰던 확장과 설정이 함께 옵니다.

**3. 프로필에 계정을 지정합니다.** 새 프로필을 쓰는 창에서 **Preferences: Open User Settings (JSON)** 명령을 실행하고, 1단계에서 찾은 경로로 아래 내용을 추가합니다.

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

경로는 전체를 적어야 합니다. 확장은 `~`와 상대 경로를 무시합니다. Windows에서는 백슬래시를 두 번씩 적습니다: `"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`.

**4. 그 프로필로 폴더를 엽니다.**

```sh
code --profile work ~/code/company
```

`--profile`은 처음 한 번만 필요합니다. 그다음부터는 어떻게 열든 VS Code가 그 폴더를 `work` 프로필로 엽니다.

**5. 계정을 확인합니다.** Claude Code 패널에서 `/`를 입력하고 **Status**를 고르면 로그인된 계정이 나옵니다.

## 되는 것과 안 되는 것

| | VS Code에서 |
| --- | --- |
| 로그인 | 그 계정의 로그인. `ccam work`와 같습니다 |
| 공유하는 설정, `CLAUDE.md`, 스킬, 플러그인, 대화 기록 | 됩니다. 계정 폴더에 링크되어 있기 때문입니다([공유](/features/share)) |
| 공유 MCP 서버 | ccam이 계정의 `.claude.json`에 복사한 뒤에만 됩니다. 아래를 보세요 |
| 대화를 다른 계정으로 옮기기 | 안 됩니다. 확장은 2.1.347 버전부터 다른 로그인으로 대화를 이어 가는 것을 [거절하고](https://github.com/anthropics/claude-code/issues/117760) 복사본을 제안합니다 |
| `auto_switch`, `relay`, `ccam folder` | 안 됩니다. ccam이 Claude Code를 시작할 때만 동작합니다 |
| [API 계정](/features/api) | 안 됩니다. ccam이 Claude Code를 시작하면서 설정을 넘기기 때문입니다 |

**MCP 서버.** 공유 서버는 보통 ccam이 Claude Code를 시작하면서 넘기는데, 여기서는 VS Code가 Claude Code를 시작합니다. `~/.config/ccam/config.toml` 맨 위에 `mcp_strategy = "sync"`를 적고, 그 계정의 VS Code 창과 세션을 닫으세요. ccam은 사용 중인 계정에는 쓰지 않습니다. 그런 다음 `ccam work`를 한 번 실행하면 ccam이 공유 서버를 계정의 `.claude.json`에 복사합니다. 공유 서버를 바꾼 뒤에도 똑같이 하면 됩니다.

## 피할 것

- **확장의 Switch account.** 폴더 자체를 다른 계정으로 로그인시키므로 `ccam work`도 그 계정을 쓰게 됩니다. 대신 다른 프로필로 폴더를 여세요.
- **`CLAUDE_CONFIG_DIR=… code <folder>`.** 되는 것처럼 보이지만, 같은 VS Code에서 나중에 여는 폴더도 모두 그 계정이 되고, 다시 시작하면 계정이 사라집니다.
- **`claudeCode.claudeProcessWrapper`.** 래퍼를 쓰면 세션이 기본 권한 모드로 시작하고, 확장에서 세션을 삭제하거나 터미널을 읽을 수 없습니다.
- **프로젝트의 `.vscode/settings.json`.** VS Code는 여기에 적은 `claudeCode.environmentVariables`를 무시합니다.

macOS에서 VS Code 1.151과 Claude Code 확장 2.1.358로 확인했습니다.

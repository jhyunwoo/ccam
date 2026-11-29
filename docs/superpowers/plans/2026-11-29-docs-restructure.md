# ccam.dev 문서 개편 구현 계획

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 사이드바를 자주 쓰는 기능 순서로 바꾸고, 겹치는 페이지를 합치고, 작동 원리·계정 선택·자동 전환 페이지를 새로 쓰고, 30개 언어를 모두 자연스러운 문장으로 다시 쓴다.

**Architecture:** 영어 원문(`site/content/en`)을 먼저 새 구조로 확정하고, 한국어를 직접 새로 쓴 뒤 소유자 확인을 받고, 나머지 28개 언어는 언어마다 번역 에이전트 3개와 검토 에이전트 1개로 다시 쓴다. 사이트 코드는 리다이렉트, 목차, 명령 표 링크, 검사 보강만 바꾼다.

**Tech Stack:** vinext(Next.js API) 정적 사이트, Markdown + front matter, Node 스크립트 검사(`site/scripts/*.ts`), Workflow 도구(28개 언어 단계).

**Spec:** `docs/superpowers/specs/2026-11-29-docs-restructure-design.md`

## Global Constraints

- 작업 브랜치: `docs/site-restructure`(main에서 분기). 작업 디렉터리는 `site/`.
- 번역 검사(`scripts/i18n-check.ts`): 제목 단계 순서, 코드 블록, 인라인 코드 목록, 링크 목록, `<!-- motion:… -->` 순서, 용어집, `metaTitle` 유무, `order`, `sourceHash`가 영어와 같아야 한다. `--strict`에서는 오래된 `sourceHash`도 오류다.
- `sourceHash`는 영어 파일 전체(front matter 포함)의 해시다. 영어의 `updated:`를 먼저 고친 뒤 `node scripts/i18n-check.ts --hash content/en/<section>/<slug>.md`로 만든다.
- 제목 너비: `` `${metaTitle ?? title} | ccam` ``가 60 이하. 설명 너비 70~160. 한중일 문자는 2로 센다(`lib/width.ts`).
- 영어 문체: 미국 철자, 지어낸 문장에 em/en 대시 금지, 필요할 때가 아니면 연속 쉼표 금지, 문단 150단어 이하, 문장의 주어는 ccam. Go 식별자(함수·패키지·타입 이름)는 본문에 쓰지 않는다.
- 사용자가 직접 쓰거나 보는 것(명령, 옵션, 설정 키, 파일 경로, 환경 변수, 종료 코드, CLI 메시지)은 코드 표기 그대로 둔다. 번역에서도 바꾸지 않는다.
- 사실은 `internal/` 코드로 확인한다. 옛 페이지 문장을 근거로 삼지 않는다.
- 규칙 하나는 한 페이지에만 자세히 쓴다. 계정 선택 규칙의 집은 `docs/account-selection`이다.
- Team·Enterprise 좌석 경고(두 문장, `/docs/faq#am-i-allowed-to-use-several-claude-code-accounts` 링크)는 자동 선택을 다루는 페이지(`features/next`, `features/auto-switch`, `features/agent`, `features/pick`, `docs/account-selection`)에만, 첫 사용 예 다음에 둔다.
- 유지할 앵커(영어 제목 문구 고정): `/features/next#auto-switch`, `#continue`, `#brief`, `#inside-claude-code`, `#relay`, `#run-again-at-the-limit`; `/features/usage#the-limit-record`; `/docs/install#claude-code-plugin`, `#other-ways-to-install`, `#update`, `#uninstall`; `/docs/faq`의 모든 질문; `/features/share#on-windows`; `/docs/commands#shortcuts`. 합쳐지는 페이지(`docs/usage-limits`, `docs/sharing`)의 절이 살아남으면 그 제목 문구도 유지한다.
- 커밋은 태스크마다 이 브랜치에 한다(소유자가 계획 승인 때 확인). 푸시와 PR은 마지막에 소유자에게 묻는다.

## Review Focus

1. 옛 주소로 들어오는 사람(README, `ccam doctor` 출력, 검색 결과의 `/docs/usage-limits`, `/docs/sharing#copy-an-existing-setup`, `/features/next/#auto-switch`)은 맞는 페이지의 맞는 절에 도착해야 한다. Task 2와 Task 11, Task 18에서 확인한다.
2. 번역이 영어와 다른 사실을 말하면 안 된다. 숫자(3 points, 2 minutes, 15 minutes, 75, 2.1.214 등)와 주의 문구(좌석 경고, 약관 절)가 빠지거나 바뀌기 쉽다. Task 16의 숫자 비교 도우미와 검토 에이전트의 확인 항목으로 막는다.
3. 계정 선택 페이지가 코드와 다르면 모든 언어로 틀린 규칙이 퍼진다. Task 3에서 규칙마다 코드 위치를 확인하고, Task 11에서 새 검토자가 코드와 대조한다.
4. 어떤 언어의 사이드바에 페이지가 빠지거나 새 그룹 이름(`docs.groups.how`)이 영어로 남는다. Task 18에서 언어별 파일 수(31)와 문자열을 확인한다.
5. 고친 문장에 번역투가 남는다. 한국어는 Task 12~14의 점검표로, 다른 언어는 검토 에이전트로 막고, Task 18에서 언어마다 무작위 문단을 뽑아 확인한다.

---

## 1단계: 검사 도구

### Task 1: 검사 출력 전체 보기와 원문 너비 검사

중간 단계에서는 번역이 끝나지 않은 언어 때문에 검사가 실패하고, `fail()`이 오류를 50개까지만 보여 줘서 영어·한국어 오류가 가려진다. 또 번역 에이전트는 사이트를 빌드하지 않고 제목·설명 너비를 확인할 수 있어야 한다.

**Files:**
- Modify: `site/scripts/lib.ts` (`fail`)
- Modify: `site/scripts/i18n-check.ts`

**Interfaces:**
- Produces: 환경 변수 `CHECK_ALL=1`이면 `fail()`이 모든 오류를 출력한다. `i18n-check`는 모든 언어(영어 포함)의 front matter 너비와 `messages/<locale>.json`의 `docs.hubs.*` 너비를 검사한다.

- [ ] **Step 1:** `i18n-check.ts`에 모든 언어를 도는 너비 검사를 추가한다. 오류 문구: `` `${file}: title is ${w} wide with " | ccam" (max 60)` ``, `` `${file}: description is ${w} wide (70-160)` ``, `` `messages/${code}.json: docs.hubs.${key} is ${w} wide (70-160)` ``. `--locale <code>`이면 그 언어만 검사한다. 너비는 `lib/width.ts`의 `width`와 `TITLE_MAX`를 쓴다.
- [ ] **Step 2:** 영어 설명 하나를 임시로 60자로 줄여 `node scripts/i18n-check.ts --locale en`이 그 파일을 지목하며 실패하는지 확인하고 되돌린다. 기대: `description is … wide (70-160)`.
- [ ] **Step 3:** `fail()`에서 `process.env.CHECK_ALL`이 있으면 `errors.slice(0, 50)` 대신 전부 출력한다.
- [ ] **Step 4:** `node scripts/i18n-check.ts`를 돌려 지금 콘텐츠에 너비 오류가 없는지 확인한다(있으면 기록만 하고 해당 페이지 태스크에서 고친다).
- [ ] **Step 5:** 커밋 `chore(site): check title and description widths in i18n-check`.

### Task 2: 옮긴 페이지의 리다이렉트

**Files:**
- Create: `site/lib/moved.ts`
- Modify: `site/scripts/finalize.ts` (`_redirects` 작성부, 130~158행 근처)
- Modify: `site/scripts/check-static.ts`

**Interfaces:**
- Produces: `export const moved: { from: string; to: string }[] = [{ from: "docs/usage-limits", to: "features/usage" }, { from: "docs/sharing", to: "features/share" }];`

- [ ] **Step 1:** `check-static.ts`에 검사를 추가한다. 빌드된 언어마다, `moved`의 항목마다 `_redirects`에 `/<locale>/<from>/ /<locale>/<to>/ 301`, `/<locale>/<from> /<locale>/<to>/ 301`, `/<locale>/<from>.md /<locale>/<to>.md 301`이 splat보다 앞에 있어야 한다. 그리고 어떤 언어에도 `content/<locale>/<from>.md`가 있으면 안 된다. 오류 문구: `` `_redirects lacks ${rule}` ``, `` `content/${locale}/${from}.md still exists; ${from} moved to ${to}` ``.
- [ ] **Step 2:** `pnpm build && node scripts/check-static.ts`를 돌려 새 검사가 실패하는지 확인한다(규칙 없음, 파일 있음).
- [ ] **Step 3:** `finalize.ts`가 빌드된 모든 언어에 대해 위 세 규칙을 정적 규칙 구역에 쓴다. 영어도 `/en/...` 주소다(`lib/paths.ts`).
- [ ] **Step 4:** 다시 빌드해 규칙 관련 오류가 사라졌는지 확인한다(파일 존재 오류는 Task 6·7과 4단계에서 사라진다). 정적 규칙 수가 2000 이하인지 확인한다.
- [ ] **Step 5:** 커밋 `feat(site): redirect moved docs pages in every language`.

## 2단계: 영어 원문 (직접 작성)

공통: 각 페이지는 "무엇이고 언제 쓰는지"로 시작하고, 가장 흔한 명령과 출력 예, 할 일별 절, `## Options`, `## How it works`(사용자 관점, Go 식별자 없음), `## Safety and edge cases`, `## Related` 순서를 따른다. 기능 페이지의 표준 제목은 이 문구 그대로 쓴다. 페이지를 고칠 때마다 `updated: 2026-11-29`로 바꾼다. 새 페이지는 `published`와 `updated`를 쓴 날로 둔다.

`order` 값(섹션 허브 정렬용): docs: install 1, quick-start 2, how-it-works 3, account-selection 4, commands 5, faq 6. features: accounts 1, launch 2, usage 3, next 4, auto-switch 5, agent 6, share 7, shortcuts 8, folder 9, dashboard 10, mcp 11, migrate 12, pick 13, agents 14, api 15, ext 16, doctor 17, update 18. guides: multiple-claude-code-accounts 1, usage-limit-workflow 2, remote-control 3, claude-config-dir 4. compare·blog는 그대로.

태스크마다 확인: `pnpm build` 후 `CHECK_ALL=1 node scripts/check-links.ts 2>&1 | grep -E '/en/|content/en/'`에 이 태스크가 만든 오류가 없고, `node scripts/i18n-check.ts --locale en`의 너비 검사가 통과한다.

### Task 3: 계정 선택 방식 (`docs/account-selection`, 새 페이지)

**Files:**
- Create: `site/content/en/docs/account-selection.md`
- Modify: `site/content/en/features/next.md` (움직이는 그림 `next-rotate`, `next-auto`를 이 페이지로 옮김)

**Interfaces:**
- Produces: 제목 `How ccam picks an account`, 절과 앵커: `## Which commands choose for you` (#which-commands-choose-for-you), `## Starting without an account name` (#starting-without-an-account-name), `## Taking turns` (#taking-turns), `## Choosing by usage` (#choosing-by-usage), `## Accounts that are never chosen` (#accounts-that-are-never-chosen), `## Staying in one organization` (#staying-in-one-organization), `## Spreading parallel work` (#spreading-parallel-work), `## When no account has room` (#when-no-account-has-room), `## Settings` (#settings), `## Related`. 다른 페이지는 옛 `/features/next#auto` 대신 이 앵커들로 링크한다.

- [ ] **Step 1:** 규칙마다 코드 위치를 확인해 메모한다(페이지에는 쓰지 않음): 이름 없는 실행 `internal/launcher/launcher.go` `HereProfile`; 순서대로 돌기 `internal/next/next.go` `Rotate`; 사용량 선택 `internal/usage/choose.go` `Policy.Choose`(세 단계, 3 points, 전략 세 가지, `balance`의 실행 중 세션 계산), `internal/cli/auto.go` `pickAuto`(`--wait`, 조직, 종료 코드 75); 같은 Claude 계정 제외; `ccam pick`의 2분과 잠금; `ccam agent`의 호출 계정 제외; `--fallback` 순서; `auto_switch`의 추가 조건과 약 6초 제한. 옛 페이지와 코드가 다르면 코드를 따르고 메모에 남긴다.
- [ ] **Step 2:** 첫 절의 표: 행은 이름 없이 실행, `ccam next`, `ccam next --auto`와 대시보드 `n`, `ccam --fallback`, `ccam pick`, `ccam agent`, `auto_switch`, 릴레이의 `/ccam:switch`. 열은 "어떻게 고르는지"와 "다른 조직도 고를 수 있는지".
- [ ] **Step 3:** 나머지 절을 쓴다. `## Taking turns`에 `<!-- motion:next-rotate -->`, `## Choosing by usage`에 `<!-- motion:next-auto -->`를 두고, `features/next.md`에서는 두 표시를 뺀다. 좌석 경고는 첫 표 다음에 둔다. `## Settings`에 `auto_max_usage`, `auto_strategy`, `cross_org` 예(`config.toml`, 최상단에 둔다는 설명 포함).
- [ ] **Step 4:** 확인(공통 명령). `node scripts/motion-preview.ts next-auto`로 그림이 그대로 그려지는지 본다.
- [ ] **Step 5:** 커밋 `docs(site): one page on how ccam picks an account`.

### Task 4: 자동 전환 (`features/auto-switch`, 새 페이지)과 `features/next` 재작성

**Files:**
- Create: `site/content/en/features/auto-switch.md`
- Modify: `site/content/en/features/next.md`

**Interfaces:**
- Consumes: Task 3의 앵커.
- Produces: `features/auto-switch` 제목 `Automatic switching`, 절: `## Turn it on`, `## What happens at a limit`, `## When ccam moves a session`, `## Which account it moves to`, `## When nothing moves`, `## What a move costs`, `## What it never does`, `## Anthropic's terms`, `## Related`. `features/next` 제목 `Continuing at the limit`, 유지 제목: `### --continue`, `### --brief`, `## Inside Claude Code`, `### Relay`, `` ### `auto_switch` ``, `## Run again at the limit`.

- [ ] **Step 1:** `auto-switch.md`: `features/next.md`의 `auto_switch` 절과 약관 절의 사실을 모두 옮긴다. 옮길 조건 8개는 "세션 조건"과 "계정 조건"으로 나눠 목록으로 쓰고, CLI 알림 문구는 코드 표기 그대로 둔다. 고르는 규칙은 두세 문장과 `/docs/account-selection#choosing-by-usage` 링크로 줄인다. `ccam doctor`가 켜진 상태에서 하는 경고(`/features/doctor`)를 `## Turn it on`에 둔다.
- [ ] **Step 2:** `next.md`: 첫 문단은 한도에 걸렸을 때 할 수 있는 네 가지(`ccam next --continue`, `/ccam:switch`, 자동 전환, `--fallback`)와 각 링크. `--auto` 세부 규칙과 조직 규칙은 두세 문장과 `/docs/account-selection` 링크로 줄인다. `` ### `auto_switch` `` 절은 한 문단 요약과 `/features/auto-switch` 링크만 남긴다.
- [ ] **Step 3:** 모든 영어 페이지에서 `/features/next#auto`와 `/features/next#auto-switch` 링크를 새 위치로 바꾼다(`/features/next#auto-switch` 자체는 유효하지만, 자동 전환 설명이 필요한 문맥이면 `/features/auto-switch`로). `grep -rn "features/next#auto)" content/en`이 비어야 한다.
- [ ] **Step 4:** 확인(공통 명령). 빌드된 `dist/client/en/features/next/index.html`에 `id="auto-switch"`가 있는지 확인한다.
- [ ] **Step 5:** 커밋 `docs(site): automatic switching gets its own page`.

### Task 5: 작동 원리 (`docs/how-it-works`, 새 페이지)와 계정 전환(`features/launch`)

**Files:**
- Create: `site/content/en/docs/how-it-works.md`
- Modify: `site/content/en/features/launch.md`, `site/content/en/features/mcp.md`, `site/content/en/guides/remote-control.md`

**Interfaces:**
- Produces: `docs/how-it-works` 제목 `How ccam works`, 절: `## An account is a folder`, `## Starting Claude Code`, `## Sharing through groups`, `## Where usage numbers come from`, `## The Claude Code plugin`, `## When ccam keeps running`, `## What ccam never does`, `## Files ccam keeps`, `## Related`. `features/launch` 제목 `Switching accounts`.

- [ ] **Step 1:** `how-it-works.md`: `features/launch`의 "Why exec", "How a command line is routed", "The 10 ms budget"과 `## How it works`의 단계 설명을 사용자 관점으로 옮긴다. 그림 `launch`, `launch-route`는 `## Starting Claude Code`에 둔다. 공유, 사용량, 플러그인 절은 각 기능 페이지의 요약과 링크로 쓴다. `## Files ccam keeps`는 `docs/commands`의 `## Files`와 겹치지 않게 경로별 역할을 표로 쓰고 그쪽으로 링크한다.
- [ ] **Step 2:** `launch.md`: 원하는 계정으로 여는 모든 방법(이름·번호, 단축 명령, 대시보드, `ccam use`, `ccam folder`, 이름 없이 실행할 때 쓰이는 계정)을 앞에, Claude Code 옵션 넘기기와 `--dry-run`을 다음에 둔다. 공유 MCP 플래그 설명과 그림 `launch-mcp`는 `features/mcp.md`의 `## How it works`로, Remote Control의 MCP 복사 흐름과 그림 `launch-rc`는 `guides/remote-control.md`의 `## What ccam does`로 옮긴다. `/features/launch#remote-control`, `#shared-mcp-servers` 링크는 옮긴 곳으로 바꾼다.
- [ ] **Step 3:** 확인(공통 명령).
- [ ] **Step 4:** 커밋 `docs(site): how ccam works, and launching becomes switching accounts`.

### Task 6: 사용량 페이지 합치기 (`features/usage` ← `docs/usage-limits`)

**Files:**
- Modify: `site/content/en/features/usage.md`
- Delete: `site/content/en/docs/usage-limits.md`

**Interfaces:**
- Produces: 제목 `Usage of every account`. 유지 제목: `## Where the numbers come from`, `## Expired logins`, `## Usage in the status line`(옛 `docs/usage-limits`), `### Usage from Claude Code itself`, `` ## Tokens and costs: `ccam ccusage` ``, `### The limit record`, `### Renewing tokens`, `### The status line collector`.

- [ ] **Step 1:** 출력 읽는 법 → 계속 보기·JSON·출처 → 만료된 로그인 → 상태 표시줄 → `ccam ccusage` → 숫자를 모으는 방법 → 한도 기록 → 토큰 갱신 순서로 합친다. `docs/usage-limits`의 "Switching" 절은 `/features/next`와 `/features/auto-switch` 링크 두 문장으로 줄인다.
- [ ] **Step 2:** `/docs/usage-limits` 링크를 모두 `/features/usage`로 바꾸고 파일을 지운다. `grep -rn "docs/usage-limits" content/en`이 비어야 한다.
- [ ] **Step 3:** 확인(공통 명령).
- [ ] **Step 4:** 커밋 `docs(site): one usage page instead of two`.

### Task 7: 공유 페이지 합치기 (`features/share` ← `docs/sharing`)

**Files:**
- Modify: `site/content/en/features/share.md`, `site/content/en/features/migrate.md`, `site/content/en/features/mcp.md`
- Delete: `site/content/en/docs/sharing.md`

**Interfaces:**
- Produces: 제목 `Sharing between accounts`. 유지 제목: `## What can be shared`, `## Groups`, `## When an account starts sharing`, `## When an account stops sharing`, `## Copy an existing setup`, `## MCP servers`, `## Two accounts in the same folder`, `## When something breaks`, `### On Windows`.

- [ ] **Step 1:** 공유할 수 있는 항목 → `default` 그룹 → 대화 기록 공유 → 그룹 명령과 옵션 → 공유를 시작할 때·멈출 때 → 기존 설정 복사(요약, `/features/migrate`) → MCP 서버(요약, `/features/mcp`) → 같은 폴더에서 두 계정 → 동작 방식 → Windows → 문제가 생겼을 때 순서로 합친다. `features/share`의 "Items"는 "What can be shared"로 합친다. `docs/sharing`의 migrate·MCP 세부 설명 중 `features/migrate`, `features/mcp`에 없는 사실은 그쪽으로 옮긴다.
- [ ] **Step 2:** `/docs/sharing` 링크를 바꾸고(`#copy-an-existing-setup`은 `/features/share#copy-an-existing-setup`) 파일을 지운다. `grep -rn "docs/sharing" content/en`이 비어야 한다.
- [ ] **Step 3:** 확인(공통 명령).
- [ ] **Step 4:** 커밋 `docs(site): one sharing page instead of two`.

### Task 8: 처음 설정, 계정 추가, 설치

**Files:**
- Modify: `site/content/en/docs/quick-start.md`, `site/content/en/features/accounts.md`, `site/content/en/docs/install.md`

**Interfaces:**
- Produces: `docs/quick-start` 제목 `First setup`, `metaTitle: "First setup: add and switch Claude Code accounts"`. `features/accounts` 제목 `Adding accounts`.

- [ ] **Step 1:** `quick-start.md`: 번호 절로 쓴다. 첫 계정 추가 → 기존 설정 가져오기 → 두 번째 계정과 단축 명령 → 계정으로 시작하기 → 플러그인과 상태 표시줄 켜기(`ccam statusline install`, 플러그인이 하는 일 한 문장) → 공유할 항목 → 사용량 확인과 한도에서 할 일. 끝에 `## Already using ~/.claude?`를 유지한다(앵커 `already-using-claude`가 페이지 안에서 쓰임).
- [ ] **Step 2:** `accounts.md`: `ccam add`(마법사, 옵션, 원격 로그인) → `ccam import` → 관리(`list`, `use`, `rename`, `remove`, `login`, `logout`) 순서. `### Signing in on a remote machine`은 유지한다.
- [ ] **Step 3:** `install.md`: `## Claude Code plugin`에서 자동 전환, 한도 기록, `/ccam:switch`, `ccam agent` 안내가 플러그인에 달려 있다는 점을 첫 문장에 둔다. 다른 절과 제목은 유지한다.
- [ ] **Step 4:** 확인(공통 명령).
- [ ] **Step 5:** 커밋 `docs(site): first setup and adding accounts lead with the common path`.

### Task 9: 다른 계정에 작업 맡기기와 부가 기능 11페이지

**Files:**
- Modify: `site/content/en/features/{agent,pick,shortcuts,folder,dashboard,mcp,migrate,agents,api,ext,doctor,update}.md`

- [ ] **Step 1:** 페이지마다: 첫 문단을 "무엇이고 언제 쓰는지"로, 본문에서 Go 식별자를 뺀다(`grep -nE '\`[a-z]+\.[A-Z][A-Za-z]+' `로 찾는다; 경로·명령·설정은 남김), 계정 선택 설명은 `/docs/account-selection`의 해당 앵커로 링크, 좌석 경고는 Global Constraints대로 둔다.
- [ ] **Step 2:** `agent.md`는 Claude Code 안에서 쓰는 법(플러그인 스킬, 말로 요청하기)을 먼저 둔다.
- [ ] **Step 3:** 확인(공통 명령)과 `grep -rnE '\`(cli|launcher|usage|share|profile|mcp|next|session|shim|config|tui|doctor|update)\.[A-Za-z]+' content/en`이 비는지(움직이는 그림 표시 제외).
- [ ] **Step 4:** 커밋 `docs(site): feature pages describe behavior without Go names`.

### Task 10: 가이드, 레퍼런스, 블로그

**Files:**
- Modify: `site/content/en/guides/{multiple-claude-code-accounts,usage-limit-workflow,remote-control,claude-config-dir}.md`, `site/content/en/docs/{commands,faq}.md`, `site/content/en/compare/{aliases,account-switchers}.md`, `site/content/en/blog/introducing-ccam.md`

- [ ] **Step 1:** `usage-limit-workflow`: 가이드 흐름은 유지하고 핵심 기능 페이지와 겹치는 규칙 설명은 링크로 줄인다.
- [ ] **Step 2:** `docs/commands`: 절 순서를 새 목차(시작, 계정 추가, 계정 전환, 사용량, 한도, 자동 전환·agent, 공유, 부가 기능, 유지 관리, 파일)에 맞춘다. `## Shortcuts` 제목은 유지한다.
- [ ] **Step 3:** `docs/faq`: 질문 문구는 그대로, 답과 링크를 새 페이지로.
- [ ] **Step 4:** 나머지 페이지는 링크만 바꾼다. `grep -rnE '/(docs/usage-limits|docs/sharing|features/next#auto\))' content/en`이 비어야 한다.
- [ ] **Step 5:** 확인(공통 명령)과 커밋 `docs(site): guides and reference follow the new pages`.

### Task 11: 목차, 영어 문자열, 명령 표, 영어 전체 확인

**Files:**
- Modify: `site/lib/nav.ts`, `site/messages/*.json`(30개), `site/components/DocPage.tsx`(`commandFeature`)

**Interfaces:**
- Produces: `nav`(아래 그대로), `docs.groups.how`.

```ts
export const nav = [
  { key: "start", pages: ["docs/install", "docs/quick-start"] },
  { key: "core", pages: ["features/accounts", "features/launch", "features/usage", "features/next", "features/auto-switch", "features/agent"] },
  { key: "how", pages: ["docs/how-it-works", "docs/account-selection", "features/share"] },
  { key: "more", pages: ["features/shortcuts", "features/folder", "features/dashboard", "features/mcp", "features/migrate", "features/pick", "features/agents", "features/api", "features/ext", "features/doctor", "features/update"] },
  { key: "guides", pages: ["guides/multiple-claude-code-accounts", "guides/usage-limit-workflow", "guides/remote-control"] },
  { key: "reference", pages: ["docs/commands", "guides/claude-config-dir", "compare/aliases", "compare/account-switchers", "docs/faq"] },
  { key: "blog", pages: ["blog/introducing-ccam"] },
] as const;
```

- [ ] **Step 1:** `nav.ts`를 위와 같이 바꾼다.
- [ ] **Step 2:** `messages/en.json`: `docs.groups.how = "How it works"`(키 순서: start, core, how, more, guides, reference, blog), `docs.hubs.docs`와 `docs.hubs.features`를 새 페이지에 맞게 다시 쓴다(너비 70~160). 다른 29개 파일에는 `docs.groups.how`를 넣는다: `ko`는 `"작동 원리"`, 나머지는 임시로 `"How it works"`(4단계에서 다시 씀).
- [ ] **Step 3:** `commandFeature`에 `agent: "agent"`, `agents: "agents"`, `attach: "agents"`, `pick: "pick"`, `folder: "folder"`, `ext: "ext"`, `group: "share"`, `ccusage: "usage"`를 더한다. `data/commands.json`에 없는 키가 있으면 빼고 그 이유를 커밋 메시지에 적는다.
- [ ] **Step 4:** `pnpm build` 후 `CHECK_ALL=1 node scripts/check-links.ts`, `check-html.ts`, `check-static.ts`, `check-hreflang.ts`의 출력에서 `/en/`·`content/en/` 오류가 0개이고, `node scripts/i18n-check.ts --locale en`이 통과한다. `node scripts/serve.ts`로 띄워 `curl -sI localhost:4321/en/docs/usage-limits/`가 `301`과 `/en/features/usage/`를 돌려주는지, `curl -s localhost:4321/en/features/next/ | grep -c 'id="auto-switch"'`가 1인지 확인한다.
- [ ] **Step 5:** 새 검토자(general-purpose 에이전트)에게 `docs/account-selection`, `features/auto-switch`, `features/next`, `features/usage`, `docs/how-it-works`를 `internal/` 코드와 대조하게 하고, 틀린 사실을 고친다.
- [ ] **Step 6:** 커밋 `feat(site): sidebar follows what people use most`.

## 3단계: 한국어 (직접 작성)

한국어 용어표(모든 페이지에서 같게 쓴다):

| 영어 | 한국어 | 영어 | 한국어 |
| --- | --- | --- | --- |
| account | 계정 | usage limit | 사용량 한도 |
| shortcut command | 단축 명령 | 5-hour / weekly limit | 5시간 한도 / 주간 한도 |
| default account | 기본 계정 | reset | 초기화 |
| group / share | 그룹 / 공유 | room, headroom | 여유 |
| conversation history | 대화 기록 | limit record | 한도 기록 |
| conversation / continue | 대화 / 이어 가기 | status line | 상태 표시줄 |
| session | 세션 | organization / seat | 조직 / 시트 |
| login, sign in | 로그인 | personal plan | 개인 요금제 |
| access / refresh token | 액세스 토큰 / 리프레시 토큰 | renew / expire | 갱신 / 만료 |
| subagent | 서브에이전트 | relay | 릴레이 |
| plugin / hook | 플러그인 / 훅 | dashboard | 대시보드 |
| exit code | 종료 코드 | standard output / error | 표준 출력 / 표준 오류 |

번역투 점검표(페이지마다 다 쓴 뒤 다시 읽으며 확인): 피동(`~에 의해`, `~되어지다`), `~를 통해` 남용, `~하는 것이 가능하다`, `그것`·`이것`, `~에 대한`·`~의`가 이어지는 명사구, have를 옮긴 `가지다`, 문장마다 붙은 `사용자는`·`당신은`, 영어 어순의 긴 관형절, `만약 ~라면`, 불필요한 복수 `~들`. 문단 단위로 뜻을 옮기고 문장은 자유롭게 나누고 합친다. 합니다체.

공통 확인: `node scripts/i18n-check.ts --locale ko --strict`의 오류가 이 태스크 파일에 없다(`CHECK_ALL=1`로 전부 출력). 파일마다 `translation: machine`, `sourceHash`는 영어 최종본의 해시.

### Task 12: 한국어 1 (시작하기, 핵심 기능 8페이지)

**Files:** `site/content/ko/docs/{install,quick-start}.md`, `site/content/ko/features/{accounts,launch,usage,next,auto-switch,agent}.md`

- [ ] **Step 1:** 영어 최종본을 보고 페이지마다 처음부터 쓴다. 제목: 설치는 `ccam 설치`, `처음 설정하기`, `계정 추가`, `계정 전환`, `모든 계정 사용량 보기`, `한도에 걸렸을 때 이어 가기`, `한도 도달 시 자동 전환`, `다른 계정에 작업 맡기기 (ccam agent)`.
- [ ] **Step 2:** 점검표로 다시 읽고 고친다.
- [ ] **Step 3:** 공통 확인과 커밋 `docs(site): Korean core pages rewritten in natural Korean`.

### Task 13: 한국어 2 (작동 원리 3페이지, 부가 기능 11페이지)

**Files:** `site/content/ko/docs/{how-it-works,account-selection}.md`, `site/content/ko/features/{share,shortcuts,folder,dashboard,mcp,migrate,pick,agents,api,ext,doctor,update}.md`

- [ ] **Step 1:** 제목: `ccam 작동 원리`, `계정 선택 방식`, `계정 간 공유`, 나머지는 기능 이름을 그대로 한국어로(예: `단축 명령`, `폴더별 계정`, `대시보드`).
- [ ] **Step 2:** 점검표로 다시 읽고 고친다.
- [ ] **Step 3:** 공통 확인과 커밋 `docs(site): Korean how-it-works and feature pages`.

### Task 14: 한국어 3 (가이드, 레퍼런스, 블로그, UI 문자열)

**Files:** `site/content/ko/guides/*.md`, `site/content/ko/docs/{commands,faq}.md`, `site/content/ko/compare/*.md`, `site/content/ko/blog/*.md`, `site/messages/ko.json`; Delete: `site/content/ko/docs/{usage-limits,sharing}.md`

- [ ] **Step 1:** 페이지를 쓰고 옛 두 파일을 지운다.
- [ ] **Step 2:** `messages/ko.json`의 모든 문자열을 점검표 기준으로 다시 쓴다(ICU 자리표시자는 그대로).
- [ ] **Step 3:** `node scripts/i18n-check.ts --locale ko --strict`가 `i18n: ok`.
- [ ] **Step 4:** 커밋 `docs(site): Korean guides, reference and interface strings`.

### Task 15: 소유자 확인 지점

- [ ] **Step 1:** `pnpm build` 후 `node scripts/serve.ts`로 띄우고 소유자에게 주소를 준다: `http://localhost:4321/ko/docs/quick-start/`, 영어는 `http://localhost:4321/en/docs/quick-start/`. 확인할 순서: 사이드바 → 처음 설정하기 → 핵심 기능 6페이지 → 작동 원리 3페이지.
- [ ] **Step 2:** 멈추고 기다린다. 고칠 점을 반영한다(영어가 바뀌면 한국어도 맞춘다).
- [ ] **Step 3:** 승인되면 소유자가 확인한 한국어 페이지의 front matter를 `translation: reviewed`로 바꾸고 커밋 `docs(site): Korean pages reviewed by the owner`.

### Task 15a: 사용법 섹션 재구성 (2026-11-29 소유자 요청)

- [x] **Step 1:** 영어: features의 accounts, launch, usage, next, agent, agents, pick, share, mcp, shortcuts, folder, migrate, doctor, ext, update와 guides/remote-control의 시작 블록, docs/install의 Uninstall 블록, docs/commands에서 주석 달린 명령 블록을 명령별 `###` 소제목과 설명으로 바꾸고 Options 표를 그 안으로 옮긴다. 확인: 주석 달린 `sh` 블록 0개, `goscan.py`, `verify.sh en`(en 링크·HTML 문제 0).
- [x] **Step 2:** 커밋 `docs(site): explain each command in the usage sections`.
- [x] **Step 3:** 한국어를 같은 구조로 다시 쓰고 sourceHash를 갱신한다. 확인: `node scripts/i18n-check.ts --locale ko --strict`, `verify.sh ko`. 커밋 `docs(site): Korean usage sections explain each command`.
- [ ] **Step 4:** 미리보기를 다시 빌드하고 Task 15 Step 2로 돌아가 소유자 확인을 받는다.

## 4단계: 나머지 28개 언어 (Workflow)

### Task 16: 번역 준비

**Files:**
- Delete: `site/content/<28개 언어>/docs/{usage-limits,sharing}.md`
- Create(스크래치패드, 커밋하지 않음): 번역 지시문, 숫자 비교 도우미

- [ ] **Step 1:** `git log main -- site/content/en`으로 작업 중 main에 들어온 영어 변경이 있는지 확인하고, 있으면 새 구조에 옮겨 반영한 뒤 해당 한국어도 맞춘다.
- [ ] **Step 2:** 28개 언어에서 옮긴 두 페이지를 지운다(옛 번역은 `git show main:site/content/<locale>/…`로 참고할 수 있다).
- [ ] **Step 3:** 숫자 비교 도우미(스크래치패드의 node 스크립트): 영어와 번역 파일의 코드 밖 본문에서 아라비아 숫자 묶음을 모아 비교하고 차이를 경고로 출력한다.
- [ ] **Step 4:** 번역 지시문(영어)을 쓴다. 담을 것: 8절의 지시(그 언어의 숙련된 기술 문서 작성자가 처음부터 쓴 것처럼, 문단 단위, 사실·주의 문구·코드·링크·제목 구조는 그대로), `i18n/style.yaml`의 그 언어 줄, 용어집 규칙, `i18n/keywords/<locale>.yaml`, 그 언어의 UI 문자열 파일을 용어 기준으로 쓸 것, 옛 번역은 용어 참고만 할 것, 쓰기 전에 그 언어의 번역투 패턴 목록을 적고 쓴 뒤 그 목록으로 검토할 것, front matter 규칙(`translation: machine`, `sourceHash`, `order`, `metaTitle` 유무), 검증 명령(`node scripts/i18n-check.ts --locale <code> --strict`가 `i18n: ok`, 숫자 비교 도우미), 자기 작업 폴더 밖에 파일을 만들지 말 것.

### Task 17: 번역 실행

- [ ] **Step 1:** workflow-authoring 스킬을 읽고 스크립트를 쓴다. 언어마다 번역 에이전트 3개를 병렬로 돌린다: A(시작하기·핵심 기능·작동 원리 11페이지), B(부가 기능 11페이지), C(가이드·레퍼런스·블로그 9페이지와 `messages/<locale>.json` 전체). 셋이 끝나면 그 언어의 검토 에이전트 1개가 모든 페이지에서 번역투만 고치고(사실, 코드, 링크, 제목 구조는 그대로), 문단 3개를 영어로 되번역해 뜻이 같은지 확인하고, 검증 명령을 다시 통과시킨다. 에이전트마다 스크래치패드 아래 `<locale>-<batch>/` 작업 폴더를 준다.
- [ ] **Step 2:** 실행하고, 실패한 언어·배치는 원인을 보고 다시 돌린다(resume).
- [ ] **Step 3:** 커밋은 언어별로 `docs(site): <language> pages rewritten for the new structure`.

### Task 18: 전체 확인

- [ ] **Step 1:** 언어마다 페이지 파일이 31개이고 옮긴 두 파일이 없는지, `messages/<locale>.json`의 `docs.groups.how`가 영어가 아닌지 확인한다.
- [ ] **Step 2:** `CHECK_ALL=1 node scripts/i18n-check.ts --strict`가 `i18n: ok`.
- [ ] **Step 3:** `pnpm build && pnpm check`가 모두 `ok`.
- [ ] **Step 4:** 언어마다 무작위 문단 2개를 읽고(필요하면 되번역) 번역투와 사실 차이를 본다. 문제가 있는 언어는 그 페이지만 다시 돌린다.

## 5단계: 마무리

### Task 19: 검토 기록과 결정 기록

**Files:** `docs/antislop-review.md`, `docs/site-decisions.md`, 메모리 `site-translation-subagents.md`

- [ ] **Step 1:** `~/.claude/skills/antislop-copywriting/SKILL.md`를 읽고 바뀐 영어 페이지를 검토해 `## Audit 008, 2026-11-29 (docs restructure)`로 기록하고 고친다.
- [ ] **Step 2:** `docs/site-decisions.md`에 `## Docs restructure, 2026-11-29`: 새 목차와 이유, 합친 페이지와 리다이렉트, Go 식별자를 뺀 이유(2026-10-19의 "feature pages hold … for developers" 결정을 대체), 앵커 유지 범위, 번역 방식.
- [ ] **Step 3:** 메모리에 이번 번역 실행에서 배운 점을 더한다.
- [ ] **Step 4:** `pnpm build && pnpm check`를 다시 돌리고 커밋 `docs: record the docs restructure`.

### Task 20: 브랜치 전체 검토와 넘기기

- [ ] **Step 1:** `git log docs/site-restructure..main -- site/content/en`으로 작업 중 main에 들어온 영어 변경을 다시 확인하고, 있으면 새 구조에 반영해 바뀐 페이지만 30개 언어에서 다시 쓴다.
- [ ] **Step 2:** 새 검토자에게 브랜치 전체(main 대비)를 맡긴다: 링크·앵커, 영어 사실 오류, 한국어 번역투 표본.
- [ ] **Step 3:** 지적 사항을 고치고 검사를 다시 돌린다.
- [ ] **Step 4:** 소유자에게 결과를 보고하고 푸시와 PR 여부를 묻는다.

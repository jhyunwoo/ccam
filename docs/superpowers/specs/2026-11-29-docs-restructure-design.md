# ccam.dev 문서 개편과 30개 언어 자연스러운 번역: 설계

작성 2026-11-29. 대상: `site/content/<locale>/`, `site/lib/nav.ts`, `site/messages/<locale>.json`, 사이트 스크립트 일부.

## 1. 의도

소유자가 한국어 문서를 읽고 "필요한 기능을 찾기 힘들다"고 했다. 영어 원문을 읽어 보니 원인은 세 가지다.

1. 같은 주제의 페이지가 겹친다. 한도는 4페이지(`docs/usage-limits`, `features/usage`, `features/next`, `guides/usage-limit-workflow`), 공유는 2페이지(`docs/sharing`, `features/share`)가 거의 같은 내용을 다룬다.
2. 자주 쓰는 기능이 묻혀 있다. `auto_switch`는 39 KB짜리 `features/next`의 소제목이고, `ccam agent`는 '부가 기능' 4번째다. 계정 선택 규칙은 next, pick, agent, usage 페이지에 흩어져 있다.
3. 페이지가 내부 구현 중심이다. "How it works"가 Go 함수 이름과 시스템 콜을 따라 설명해서, 사용자가 알아야 할 동작이 그 사이에 묻힌다.

여기에 번역문이 번역투로 읽힌다. 한국어뿐 아니라 다른 언어도 같은 방식(영어 문장을 한 문장씩 옮김)으로 만들었다.

성공 기준: 사용자가 사이드바만 보고 자주 하는 일(처음 설정, 계정 추가, 계정 전환, 사용량 보기, 한도에서 이어 가기, 자동 전환, `ccam agent`)을 바로 찾고, ccam이 계정을 어떻게 고르는지와 어떻게 동작하는지를 한 페이지씩 읽고 이해한다. 30개 언어 모두 그 언어로 처음 쓴 문서처럼 읽힌다.

## 2. 목표, 비목표, 피해야 할 결과

목표

- 사이드바를 자주 쓰는 순서로 재배치한다(4절, 2026-11-29 소유자 승인).
- 겹치는 페이지를 합치고, `auto_switch`를 별도 페이지로 나누고, '작동 원리'와 '계정 선택 방식' 페이지를 새로 쓴다.
- 모든 페이지를 "언제 쓰는지 → 가장 흔한 명령 → 할 일별 설명 → 옵션 → 동작 방식 → 문제 해결" 순서로 쓴다.
- 영어 원문을 먼저 고치고, 한국어는 처음부터 한국어로 쓰듯 다시 쓰고, 나머지 28개 언어는 번역투를 없애는 데 집중해 다시 번역한다.
- `pnpm build`와 `pnpm check`(30개 언어 `i18n-check --strict` 포함)가 통과한다. 없어진 주소는 리다이렉트된다.

비목표

- ccam 프로그램의 동작이나 CLI 출력은 바꾸지 않는다.
- 사이트 디자인, 컴포넌트, 언어 목록은 바꾸지 않는다.
- README는 깨지는 링크가 생길 때만 고친다(현재 링크는 모두 유지된다, 7절).

피해야 할 결과

- 짧아졌지만 사용자에게 필요한 사실(옵션, 사용자가 보는 메시지, 종료 코드, 안전장치, 약관 경고)이 빠진 페이지.
- 의미를 바꾸거나 주의 문구를 빠뜨린 번역.
- CLI(`ccam doctor`), README, 플러그인 스킬, 외부 사이트에서 들어오는 링크와 앵커가 깨지는 것.
- 같은 규칙을 여러 페이지에 길게 적어 서로 어긋나는 것. 규칙 하나는 한 페이지에만 자세히 쓰고, 다른 페이지는 한두 문장으로 요약하고 링크한다.

## 3. 제약

- 영어가 원본이다. `scripts/i18n-check.ts`는 번역마다 다음을 영어와 비교한다: 제목 단계의 순서, 코드 블록(문자 그대로), 인라인 코드 목록, 링크 목록, `<!-- motion:… -->` 표시의 순서, 용어집 단어(`i18n/glossary.yaml`), `metaTitle` 유무, `order`, `sourceHash`(`--strict`에서 오류).
- 제목 앵커는 같은 위치의 영어 제목에서 만든다(`lib/content.ts`). 그래서 영어 제목 문구가 곧 모든 언어의 앵커다.
- `lib/nav.ts`는 모든 영어 페이지를 정확히 한 번 나열해야 한다(`check-links`). `messages/<locale>.json`의 `docs.groups` 키는 30개 언어가 같아야 한다.
- `check-html`: 제목 너비(사이트 접미사 포함 60 이하), 설명 너비 70~160(한중일 문자는 2로 계산, `lib/width.ts`).
- 영어 문체(audit 005, 007): 미국 철자, 지어낸 문장에 em/en 대시 금지, 필요할 때가 아니면 연속 쉼표 금지, 문단 150단어 이하, 문장의 주어는 함수가 아니라 ccam.
- 코드 블록, 인라인 코드, CLI 출력은 번역하지 않는다. 언어별 문체는 `i18n/style.yaml`, 검색어는 `i18n/keywords/<locale>.yaml`.
- 사실은 코드(`internal/`)와 맞아야 한다. 규칙을 옮기거나 고쳐 쓸 때는 옛 페이지가 아니라 코드로 확인한다.
- `_redirects`: 정적 규칙은 splat보다 앞에 둔다. Cloudflare 한도는 정적 2000개, splat 뒤 100개(`check-static`).
- 사이트 작업 규칙(`site/CLAUDE.md`): 바뀐 파일을 antislop 스킬(`~/.claude/skills/antislop-copywriting` 등)로 검토해 `docs/antislop-review.md`에 기록하고, 결정은 `docs/site-decisions.md`에 남긴다.

## 4. 접근 방식 (소유자 선택: 2번)

1. 사이드바 재배치 + 새 페이지 + 한국어 문장만 재작성. 다른 28개 언어는 그대로 둔다. 비용은 가장 적지만 겹치는 페이지가 남고 다른 언어의 번역투도 남는다.
2. **선택됨.** 영어 원문부터 구조를 바꾸고(합치기, 나누기, 새 페이지, 페이지 안의 순서), 한국어를 새로 쓰고, 28개 언어를 다시 번역한다. 작업량이 가장 크지만 모든 언어가 같은 구조를 유지한다.
3. 한국어만 따로 구조를 둔다. 사이트 코드(언어별 목차, 검사 예외)를 바꿔야 하고, 앞으로 영어가 바뀔 때마다 한국어를 손으로 맞춰야 해서 제외했다.

## 5. 새 정보 구조 (2026-11-29 승인)

사이드바 그룹과 페이지, 위에서 아래 순서.

| 그룹 키 | 영어 그룹 | 한국어 그룹 | 페이지 (주소 → 영어 제목 / 한국어 제목) |
| --- | --- | --- | --- |
| `start` | Getting started | 시작하기 | `docs/install` → Install ccam / ccam 설치<br>`docs/quick-start` → First setup / 처음 설정하기 |
| `core` | Core features | 핵심 기능 | `features/accounts` → Adding accounts / 계정 추가<br>`features/launch` → Switching accounts / 계정 전환<br>`features/usage` → Usage of every account / 모든 계정 사용량 보기<br>`features/next` → Continuing at the limit / 한도에 걸렸을 때 이어 가기<br>`features/auto-switch` (새) → Automatic switching / 한도 도달 시 자동 전환<br>`features/agent` → Subagents on other accounts / 다른 계정에 작업 맡기기 |
| `how` (새) | How it works | 작동 원리 | `docs/how-it-works` (새) → How ccam works / ccam 작동 원리<br>`docs/account-selection` (새) → How ccam picks an account / 계정 선택 방식<br>`features/share` → Sharing between accounts / 계정 간 공유 |
| `more` | More features | 부가 기능 | `features/shortcuts`, `features/folder`, `features/dashboard`, `features/mcp`, `features/migrate`, `features/pick`, `features/agents`, `features/api`, `features/ext`, `features/doctor`, `features/update` |
| `guides` | Guides | 가이드 | `guides/multiple-claude-code-accounts`, `guides/usage-limit-workflow`, `guides/remote-control` |
| `reference` | Reference | 레퍼런스 | `docs/commands`, `guides/claude-config-dir`, `compare/aliases`, `compare/account-switchers`, `docs/faq` |
| `blog` | Blog | 블로그 | `blog/introducing-ccam` |

없어지는 페이지: `docs/usage-limits`(→ `features/usage`에 합침), `docs/sharing`(→ `features/share`에 합침). 페이지 수는 30에서 31이 된다. 합친 페이지의 주소로 `features/*`를 남기는 이유는 랜딩 페이지(`components/Landing.tsx`의 `flowFeatures`)와 명령 표(`components/DocPage.tsx`의 `commandFeature`)가 `features` 폴더를 전제로 하기 때문이다. 표의 제목 문구는 최종안이 아니며, 너비 검사에 맞춰 다듬는다.

## 6. 페이지별 내용

공통 순서: 첫 문단에서 "이 기능이 무엇이고 언제 쓰는지"를 답한다 → 가장 흔한 명령과 출력 예 → 할 일별 절 → 옵션 표 → 동작 방식(사용자 관점) → 안전장치와 문제 해결 → 관련 문서. 앵커를 유지해야 하는 제목은 영어 문구를 그대로 둔다(7절).

### 시작하기

- `docs/install`: 내용 유지. Claude Code 플러그인 절에 자동 전환, 한도 기록, `ccam agent`가 플러그인을 쓴다는 점을 앞세운다.
- `docs/quick-start` → First setup: 처음부터 끝까지 한 흐름으로 쓴다. 첫 계정 추가 → 기존 설정 가져오기(`ccam migrate`) 또는 기존 `~/.claude` 등록(`ccam import`) → 두 번째 계정과 단축 명령 → 계정으로 시작하기 → 플러그인과 상태 표시줄 켜기 → 공유할 항목(대화 기록) → 사용량 확인과 한도에서 할 일. 단계마다 다음 페이지로 링크한다.

### 핵심 기능

- `features/accounts` → Adding accounts: `ccam add`(마법사, 옵션, 원격 로그인)를 앞에, 기존 폴더 등록(`ccam import`)을 다음에, 관리(`list`, `use`, `rename`, `remove`, `login`, `logout`)를 뒤에 둔다.
- `features/launch` → Switching accounts: 원하는 계정으로 Claude Code를 여는 모든 방법을 한곳에 모은다. 이름과 번호, 단축 명령(자세히는 `features/shortcuts`), 대시보드, 기본 계정(`ccam use`), 폴더별 계정(자세히는 `features/folder`), 이름 없이 실행할 때 쓰이는 계정, Claude Code 옵션 넘기기, `--dry-run`. exec, 명령줄 경로, 10 ms 예산 같은 내부 설명은 `docs/how-it-works`로 옮긴다. MCP 플래그 설명은 `features/mcp`, Remote Control의 MCP 복사 흐름은 `guides/remote-control`로 옮긴다(움직이는 그림 `launch-mcp`, `launch-rc`도 함께).
- `features/usage` → Usage of every account: `docs/usage-limits`를 합친다. 출력 읽는 법 → 계속 보기·JSON·출처 → 만료된 로그인 → 상태 표시줄 → `ccam ccusage` → 숫자를 모으는 방법 → 한도 기록 → 토큰 갱신 → 안전장치. `docs/usage-limits`의 제목 문구("Expired logins", "Usage in the status line" 등)를 살려 옛 앵커가 리다이렉트 뒤에도 맞게 한다.
- `features/next` → Continuing at the limit: 한도에 걸렸을 때 할 수 있는 일(`ccam next --continue`, `/ccam:switch`, 자동 전환, `--fallback`)로 시작한다. 다음 계정을 고르는 규칙은 한두 문장으로 요약하고 `docs/account-selection`으로 링크한다. `--continue`, `--brief`, Inside Claude Code, Relay, Run again at the limit은 남긴다. `auto_switch` 절은 요약과 새 페이지 링크로 줄이되 제목은 유지한다(7절).
- `features/auto-switch` (새) → Automatic switching: `features/next`의 `auto_switch` 절과 약관 절을 옮겨 사용자 관점으로 다시 쓴다. 켜는 법(설정, 플러그인, Claude Code 버전, `ccam doctor` 확인) → 한도에서 일어나는 일(출력 예) → 세션을 옮기는 조건 → 옮길 계정을 고르는 법(요약, 자세히는 `docs/account-selection`) → 옮기지 않을 때의 알림 → 옮길 때 드는 비용 → 절대 하지 않는 일 → Anthropic 약관.
- `features/agent` → Subagents on other accounts: 구조 유지. 계정 선택 설명은 요약하고 `docs/account-selection`으로 링크한다.

### 작동 원리

- `docs/how-it-works` (새) → How ccam works: 계정은 폴더다(`CLAUDE_CONFIG_DIR`, `profiles/<name>`, 로그인은 Claude Code가 둔 자리에 그대로) → Claude Code를 시작하는 과정(exec, 환경 변수, 약 4 ms, Windows는 자식 프로세스; 그림 `launch`, `launch-route`) → 그룹으로 공유하는 원리(링크, 절대 공유하지 않는 파일) → 사용량 숫자의 출처와 한도 기록 → Claude Code 플러그인이 하는 일(훅, `/ccam:switch`, 스킬) → ccam이 세션 옆에 남아 있는 경우(릴레이, `auto_switch`, `--fallback`, `ccam agent`) → ccam이 절대 하지 않는 일 → ccam이 쓰는 파일과 폴더.
- `docs/account-selection` (새) → How ccam picks an account: 흩어진 선택 규칙을 한곳에 모은다. 명령별로 어떤 규칙을 쓰는지 표(이름 없이 실행, `ccam next`, `--auto`와 대시보드 `n`, `--fallback`, `ccam pick`, `ccam agent`, `auto_switch`, 릴레이의 `/ccam:switch`) → 이름 없이 실행할 때(폴더 → 기본 계정 → 가장 낮은 번호) → 순서대로 돌기(그림 `next-rotate`) → 사용량으로 고르기(세 단계, 전략 세 가지, `auto_max_usage`, 모델 창; 그림 `next-auto`) → 아예 후보가 되지 않는 계정(로그인 없음, API 키, 100%와 한도 기록, 다른 조직, 같은 Claude 계정) → 동시에 시작한 작업 나누기(`pick`의 2분, `agent`) → `auto_switch`의 추가 조건 → 여유 있는 계정이 없을 때(종료 코드 75, `--wait`) → 설정(`auto_max_usage`, `auto_strategy`, `cross_org`).
- `features/share` → Sharing between accounts: `docs/sharing`을 합친다. 공유할 수 있는 항목 → `default` 그룹 → 대화 기록 공유(가장 흔한 작업) → 그룹 명령 → 공유를 시작할 때와 멈출 때 → 기존 설정 복사(요약, `features/migrate`) → MCP 서버(요약, `features/mcp`) → 같은 폴더에서 두 계정 → 옵션과 동작 방식 → Windows → 문제가 생겼을 때. `docs/sharing`의 제목 문구를 살려 옛 앵커가 맞게 한다.

### 부가 기능, 가이드, 레퍼런스, 블로그

- 부가 기능 11페이지: 절 구성은 유지하고, 첫 문단을 사용자 관점으로 고치고, 링크를 새 페이지로 바꾸고, 8절의 내부 구현 결정을 적용한다.
- `guides/usage-limit-workflow`: 가이드로 남기되 핵심 기능 페이지와 겹치는 설명은 줄이고 링크한다.
- `guides/remote-control`: `features/launch`에서 옮겨 오는 Remote Control 설명과 그림 `launch-rc`를 받는다.
- `docs/commands`: 절 순서를 새 목차에 맞춘다. `docs/faq`: 질문 문구(앵커)는 유지하고 답과 링크를 고친다. 비교 페이지와 블로그: 링크만 고친다.

## 7. 링크와 주소

- 리다이렉트: `scripts/finalize.ts`가 30개 언어 모두에 `/<locale>/docs/usage-limits/` → `/<locale>/features/usage/`, `/<locale>/docs/sharing/` → `/<locale>/features/share/`를 301로 추가한다(끝 슬래시 없는 주소와 `.md` 사본 포함). 리다이렉트 응답에 프래그먼트가 없으면 브라우저는 원래 프래그먼트를 유지하므로, 합친 페이지가 옛 제목 문구를 쓰면 옛 앵커도 맞는다.
- 유지해야 하는 앵커: `ccam doctor`(`internal/doctor/doctor.go`)와 README, 플러그인 스킬이 `/features/next/#auto-switch`로 링크한다. `features/next`에 제목 `` `auto_switch` ``를 남긴다. `/features/usage#the-limit-record`, `/features/next#continue`, `#brief`, `#relay`, `#inside-claude-code`, `#run-again-at-the-limit`, `/docs/faq`의 질문 앵커도 제목 문구를 유지한다.
- 앵커 유지 범위(작성자 결정): 위에 적은 앵커, 같은 페이지에 남는 절의 제목 문구(기능 페이지의 표준 제목 Usage, How it works, Safety and edge cases, Related 포함. Options는 Task 15a에서 사용법 절로 합쳐 없앴다. 그 앵커로 오는 링크는 없었다), 합쳐지는 페이지의 제목 문구를 유지한다. 다른 페이지로 옮겨 가는 절(예: `/features/launch#remote-control`, `/features/next#auto`)의 옛 앵커는 살리지 않는다. 빈 자리 제목이나 클라이언트 스크립트의 앵커 변환은 두지 않는다. 바깥에서 그런 깊은 링크로 들어오는 일은 드물고, 31페이지 × 30개 언어에 빈 제목을 두면 문서가 지저분해진다.
- 내부 링크는 모두 새 위치로 바꾼다. 번역의 링크 목록은 영어와 같아야 하므로 영어를 먼저 확정한다.
- 명령 표(`commandFeature`): 페이지가 있는데 빠진 명령을 잇는다(`agent`, `agents`, `attach`, `pick`, `folder`, `ext`, `group`, `ccusage`).
- llms.txt, 검색 색인, 사이트맵, OG 이미지는 콘텐츠와 `nav.ts`에서 만들어지므로 따로 고치지 않는다.

## 8. 글쓰기 규칙

### 영어 (원본)

- 3절의 문체 규칙을 따른다. 할 일을 먼저, 참고 정보를 뒤에 쓴다.
- Team·Enterprise 좌석 경고(두 문장, FAQ 링크)는 자동 선택을 다루는 페이지에만 두고, 페이지 맨 위가 아니라 첫 사용 예 다음에 둔다.
- 사용법 섹션(2026-11-29 소유자 요청, Task 15 미리보기 뒤): 명령 여러 개를 주석과 함께 한 블록에 몰아 두지 않는다. 명령 하나, 또는 비슷한 명령 몇 개마다 `###` 소제목을 두고, 주석 없는 작은 코드 블록 다음에 각 명령이 하는 일과 ccam이 각 옵션을 어떻게 처리하는지(기본값, 같이 쓸 수 없는 옵션, 거절할 때의 메시지)를 문장으로 설명한다. 옵션 표는 이 소제목들에 녹이고 따로 두지 않는다. 명령 참조 페이지는 코드 블록 대신 명령마다 한 줄로 설명하는 목록을 쓴다.
- 내부 구현 표기(2026-11-29 소유자 결정): Go 식별자(`cli.pickAuto`, `launcher.Prepare` 같은 함수·패키지·타입 이름)를 모든 페이지 본문에서 뺀다. 사용자가 직접 쓰거나 보는 것(명령, 옵션, 설정 키, 파일 경로, 환경 변수, 종료 코드, 메시지, 시스템 콜 이름 중 동작 설명에 필요한 `exec` 정도)만 남긴다. 동작 설명은 그대로 두되 함수 이름 없이 쓴다. 움직이는 그림 안의 코드 표기는 그대로 둔다(그림은 30개 언어가 공유하는 코드 표기이고, 본문이 그림을 설명한다).

### 한국어

- 합니다체, 개발 문서에서 흔히 쓰는 표현. 영어 문장 단위로 옮기지 않고 문단의 뜻을 한국어 순서로 다시 쓴다.
- 피할 번역투: 피동(`~에 의해`, `~되어지다`), `~를 통해` 남용, `~하는 것이 가능하다`, `그것`·`이것` 같은 대명사, `~에 대한`·`~의`가 이어지는 명사구, `가지다`로 옮긴 have, 주어마다 붙는 `사용자는`·`당신은`, 영어 어순의 긴 관형절.
- 용어는 페이지마다 같게 쓴다(계정, 그룹, 단축 명령, 사용량 한도, 5시간 한도, 주간 한도, 초기화, 대화 기록, 상태 표시줄, 조직, 개인 요금제 등). 구현 계획에서 용어표를 만든다.

### 다른 28개 언어

- 번역자는 영어 페이지, 그 언어의 지금 번역(용어 연속성 참고용, 문장은 따르지 않음), `style.yaml`, 용어집, 검색어, 그 언어의 UI 문자열(`messages/<locale>.json`)을 받는다.
- 지시: 그 언어의 숙련된 기술 문서 작성자가 처음부터 쓴 것처럼 쓴다. 문단 안에서는 문장을 자유롭게 나누고 합치되 사실, 주의 문구, 코드, 링크, 제목 구조는 바꾸지 않는다. 쓰기 전에 그 언어의 흔한 번역투 패턴을 적고, 쓴 뒤 그 목록으로 다시 검토한다.
- 검증: `node scripts/i18n-check.ts --locale <code> --strict`가 `i18n: ok`를 출력하고, 모든 설명이 너비 70~160이다.
- 범위(작성자 결정): 페이지 본문뿐 아니라 `messages/<locale>.json`의 모든 문자열(사이드바 그룹, 허브 설명, 명령 표 설명 32개, 랜딩 문구, UI 문구)도 같은 기준으로 다시 쓴다. 명령 표 설명은 `docs/commands` 페이지에 그대로 들어가므로, 빼면 한 페이지 안에 새 문장과 옛 번역투가 섞인다. 언어당 약 10 KB라 전체 분량에 비해 작다.
- 실행 방식(2026-11-29 소유자 결정): 여러 에이전트로 나눠 실행한다. 언어마다 번역 에이전트 3개가 페이지를 나눠 쓰고(예: 시작하기·핵심 기능·작동 원리 / 부가 기능 / 가이드·레퍼런스·블로그와 `messages`), 그다음 검토 에이전트 1개가 그 언어의 모든 페이지에서 번역투만 골라 고친다(사실, 코드, 링크, 제목 구조는 건드리지 않음). 에이전트마다 작업 폴더를 따로 준다. 모델은 기본값(Opus)을 쓴다.

## 9. 작업 순서

1. 영어 원문: `nav.ts`, `messages/en.json`의 `docs.groups`·`docs.hubs`, 새 페이지 3개, 합치기 2개, 나머지 페이지 재작성, `finalize.ts` 리다이렉트, `commandFeature`. 영어 기준 검사(링크, HTML, 너비)를 통과시킨다.
2. 한국어 31페이지와 `messages/ko.json` 전체. `i18n-check --locale ko --strict` 통과.
   - **확인 지점(2026-11-29 소유자 결정):** 영어와 한국어를 마치면 로컬 미리보기를 드리고 멈춘다. 소유자가 승인하면 3단계를 시작한다. 소유자가 확인한 한국어 페이지는 `translation: reviewed`로 바꾼다.
3. 나머지 28개 언어: 페이지 31개와 `messages/<locale>.json` 전체(새 키 `docs.groups.how` 포함).
4. `pnpm build`, `pnpm check`(30개 언어 `--strict`), antislop 검토 기록, `docs/site-decisions.md` 기록.
5. 커밋과 PR은 소유자에게 물은 뒤에 한다.

중간 단계에서는 번역이 끝나지 않은 언어 때문에 `pnpm check`가 실패한다. 3단계가 끝날 때까지 브랜치 하나에서 작업한다.

main에서 들어오는 변경(작성자 결정): 10월 26일 이후 영어 문서를 바꾼 커밋이 11개다. 작업하는 동안 main에 영어 문서 변경이 들어오면, 3단계를 시작하기 전과 병합하기 전에 `git log main -- site/content/en`으로 확인하고 새 구조의 해당 페이지에 옮겨 반영한다. 3단계가 시작된 뒤에는 영어를 고치지 않는다. 고쳐야 하면 그 페이지만 28개 언어에서 다시 번역한다.

## 10. 작성자에게 맡기는 것

- 영어 문구, 페이지 안의 세부 절 나누기, 사실을 어느 절에 둘지(사실이 빠지거나 코드와 어긋나지 않는 한).
- 움직이는 그림을 어느 페이지 어느 절에 둘지.
- 번역 작업을 나누는 단위.

## 11. 소유자 결정 (2026-11-29)

1. 접근 방식 2번: 영어부터 전면 개편하고 30개 언어를 모두 다시 쓴다.
2. 5절의 새 목차.
3. Go 식별자를 본문에서 뺀다(8절).
4. 28개 언어는 언어마다 번역 에이전트 3개와 검토 에이전트 1개로 다시 번역한다(8절).
5. 영어와 한국어를 마친 뒤 소유자가 확인하고 승인하면 28개 언어 번역을 시작한다(9절).
6. 사용법 섹션은 명령마다 설명한다(8절, Task 15 미리보기 뒤 요청).
7. 한국어 자동 전환 페이지 제목은 `한도 도달 시 계정 자동 전환`, 줄여 부를 때는 `계정 자동 전환`.

## 12. 작성자 결정 (소유자 확인용)

1. 합친 페이지는 `features/usage`, `features/share` 주소를 남긴다(5절).
2. Team·Enterprise 좌석 경고는 자동 선택을 다루는 페이지에만, 첫 사용 예 다음에 둔다(8절).
3. 앵커는 CLI·README·플러그인·FAQ가 쓰는 것과 같은 페이지에 남는 절의 제목만 유지한다(7절).
4. `messages/<locale>.json` 전체도 다시 쓴다(8절).
5. 명령 표에서 빠진 명령 8개를 기능 페이지로 잇는다(7절).
6. 작업 중 main에 들어온 영어 문서 변경은 번역 단계 전과 병합 전에 옮겨 반영한다(9절).

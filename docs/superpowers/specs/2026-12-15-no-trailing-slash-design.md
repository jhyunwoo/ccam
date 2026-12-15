# 사이트 주소 끝의 `/` 없애기 — 짧은 설계

## 의도
ccam.dev의 페이지 주소가 `/`로 끝나지 않게 한다. `ccam.dev/ko/` 대신 `ccam.dev/ko`, `…/features/dashboard/` 대신 `…/features/dashboard`. 사용자 요청(2026-12-15).

## 목표·비목표·반목표
- 목표: 사이트가 만드는 모든 페이지 주소(링크, canonical, hreflang, sitemap, 사이트 검색 색인, llms.txt, OG·JSON-LD url)에서 끝의 `/`를 뺀다. 예전 주소는 301로 새 주소로 보낸다.
- 첫 페이지: 사용자가 추가로 요청(2026-12-15). 사이트가 쓰는 첫 페이지 주소(canonical, hreflang, og:url, JSON-LD, sitemap, llms.txt)는 `https://ccam.dev`로 쓴다. 브라우저는 첫 페이지를 항상 `/`로 요청하므로(`ccam.dev`와 `ccam.dev/`는 같은 주소) 서버 리다이렉트는 없고, 주소창은 원래 `ccam.dev`로 보인다. 사이트 안의 링크 `href="/"`는 경로라서 그대로 둔다.
- 비목표: 빌드 파일 배치, `.md` 사본 주소.
- 반목표: 예전 주소(검색 결과, 외부 링크)가 깨지거나 리다이렉트가 두 번 이상 걸리거나 고리가 생기는 것.

## 접근 (사용자가 1을 골랐다)
1. **파일은 `<경로>/index.html` 그대로, 주소만 바꾼다.** Cloudflare `html_handling: "drop-trailing-slash"`(`/ko`는 `ko/index.html`을 200으로, `/ko/`는 `/ko`로 307), 주소를 만드는 곳(`pagePath`, `homePath`, 변경 기록·언어 목록 페이지, 푸터)에서 `/`를 빼고, `_redirects`의 "슬래시 없는 주소 → 슬래시 주소" 301을 반대 방향으로 바꾼다. ← 선택
2. 빌드가 `ko.html` 같은 파일을 쓰게 한다: 결과 주소는 같지만 `index.html`을 읽는 빌드·검사 스크립트를 모두 바꿔야 하고 얻는 것이 없다.
3. Worker가 요청마다 주소를 고친다: 페이지는 빌드 때 만든 정적 파일만 내보낸다는 사이트 규칙에 어긋난다.

## 정한 것
- 예전 주소 `/<경로>/`는 `_redirects`의 정적 301로 새 주소에 한 번에 간다(Cloudflare의 자체 리다이렉트는 307이라 검색엔진용으로 301을 둔다). 합친 페이지의 옛 주소(`lib/moved.ts`)도 슬래시 유무와 관계없이 새 주소로 한 번에 간다. `/en/`, `/en`은 지금처럼 `/`.
- 검사를 먼저 쓴다: check-links는 `/`로 끝나는 내부 페이지 링크를 막고, check-static은 모든 페이지의 예전 주소 301과 합친 페이지 규칙을 새 형식으로 요구한다. 브라우저 테스트에 예전 주소가 새 주소로 가는지 확인을 더한다.
- 로컬 미리보기 서버(`scripts/serve.ts`)는 drop-trailing-slash처럼 동작한다.
- 사이트 밖 링크(README 두 개, 플러그인 스킬, `ccam doctor` 안내)도 새 주소로 바꾼다(리다이렉트를 한 번 덜 거치게). `ccam doctor`는 다음 릴리스부터 반영된다.
- 예전 301은 `Cache-Control: max-age=0`으로 나갔으므로 브라우저에 남은 `/ko → /ko/`가 새 `/ko/ → /ko`와 고리를 만들지 않는다(2026-12-15 확인).
- 결정 기록은 `docs/site-decisions.md`에 남긴다.
- 브랜치 → 검사 → PR → 병합 → `scripts/site.sh` 배포까지 한다(사용자 승인).

## 빌더에게 맡김
- `next.config.mjs`의 `trailingSlash: true`는 디렉터리형 파일 배치를 위해 유지할지 빌드 결과로 정한다. canonical이 새 주소와 같은지는 check-hreflang이 확인한다.

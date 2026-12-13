#!/bin/sh
# Builds, checks and deploys ccam.dev from this machine (there is no hosted CI).
#   scripts/site.sh              build, checks, unit tests, then deploy
#   scripts/site.sh --full       also the browser tests and Lighthouse (slow)
#   scripts/site.sh --no-deploy  stop after the checks
# Deploying needs `pnpm exec wrangler login` once (in site/), a clean main
# that is pushed, and tells IndexNow only when INDEXNOW_KEY is set.
set -eu
cd "$(dirname "$0")/.."

full= deploy=1
for a; do
  case $a in
  --full) full=1 ;;
  --no-deploy) deploy= ;;
  *) echo "usage: scripts/site.sh [--full] [--no-deploy]" >&2; exit 2 ;;
  esac
done
if [ -n "$deploy" ]; then
  [ "$(git branch --show-current)" = main ] || { echo "site: deploy only from main" >&2; exit 1; }
  [ -z "$(git status --porcelain --untracked-files=no)" ] || { echo "site: uncommitted changes" >&2; exit 1; }
  git fetch -q origin
  [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "site: main differs from origin/main" >&2; exit 1; }
fi

cd site
pnpm install --frozen-lockfile
GITHUB_TOKEN=${GITHUB_TOKEN:-$(gh auth token 2>/dev/null || true)} pnpm build
pnpm check
node --test tests/worker.test.ts tests/trusted.test.ts
if [ -n "$full" ]; then
  pnpm exec playwright install chromium
  pnpm exec playwright test
  npx --yes @lhci/cli@0.15.1 autorun --config=lighthouserc.json
fi
[ -n "$deploy" ] || { echo "site: ok (not deployed)"; exit 0; }

pnpm exec wrangler deploy --config deploy/wrangler.jsonc
pnpm exec wrangler deploy --config deploy/www.jsonc
node scripts/indexnow.ts
echo "site: deployed"

#!/usr/bin/env bash
# Run with bash internal/zupfnoter/bundle.sh [local zupfnoter-ts repository]
set -euo pipefail
revision=eccfce722bfa986dfd41567e528f75bde967382e
out="$(cd "$(dirname "$0")" && pwd)/zupfnoter-cli.min.mjs"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
repo=${1:-"$work/upstream"}
if [[ $# == 0 ]]; then
  git init -q "$repo"
  git -C "$repo" remote add origin https://github.com/bwl21/zupfnoter-ts.git
  git -C "$repo" fetch --depth=1 --filter=blob:none origin "$revision"
fi
mkdir "$work/src"
git -C "$repo" archive "$revision" apps/cli packages/{core,types,harmony,playback} \
  tsconfig.base.json package.json pnpm-lock.yaml pnpm-workspace.yaml | tar -x -C "$work/src"
built=$(git -C "$repo" show -s --format=%cI "$revision")
cd "$work/src"
npm install --prefix "$work/tools" --no-audit --no-fund --ignore-scripts pnpm@10.33.1 esbuild@0.25.9
"$work/tools/node_modules/.bin/pnpm" install --filter @zupfnoter/cli... --prod --frozen-lockfile --ignore-scripts
# Go supplies the module on stdin. Make the entry point unconditional and
# pin metadata instead of reading build-info.json in the user's directory.
node --input-type=module - "$built" "$revision" <<'JS'
import fs from 'node:fs'
const entry = 'apps/cli/src/index.ts'
const src = fs.readFileSync(entry, 'utf8')
const info = { buildIdentifier: JSON.parse(fs.readFileSync('package.json','utf8')).version + '-' + process.argv[3].slice(0,7), buildTime: process.argv[2] }
const marker = 'if (import.meta.url === `file://${process.argv[1]}`) {'
if (!src.includes(marker) || !src.includes('await readCliBuildInfo()')) throw Error('Review upstream CLI entry point')
fs.writeFileSync(entry, src.replace(marker, '{').replace('await readCliBuildInfo()', JSON.stringify(info)))
JS
"$work/tools/node_modules/.bin/esbuild" apps/cli/src/index.ts --bundle --platform=node \
  --conditions=source --format=esm --target=node22 --minify --legal-comments=eof \
  --banner:js='import {createRequire} from "node:module";const require=createRequire(import.meta.url);' \
  --outfile="$work/cli.mjs"
printf "X:1\nT:Smoke\nF:smoke\nK:C\nC |]\n" > "$work/smoke.abc"
node --input-type=module - "$work/smoke.abc" "$work/pdf" --format A3 < "$work/cli.mjs"
test -s "$work/pdf/smoke_alle Stimmen_a3.pdf"
cp "$work/cli.mjs" "$out"

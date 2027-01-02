# Panel screenshots

The README images in [`.github/assets/screens`](../../.github/assets/screens) are the visual regression baselines. Playwright loads the production build from `web/dist` or the directory in `HIKARI_DIST`. It serves local files and demo responses, blocks service workers and rejects unexpected requests. The test needs no running panel, credentials, database or Docker.

## Run locally

Use Node 24 and the pnpm version in `web/package.json`. From the repository root, run

```sh
pnpm --dir web install --frozen-lockfile
pnpm --dir web build
cd scripts/visual
npm ci --ignore-scripts
npx playwright install --only-shell chromium
npm test
```

CI uses Windows Server 2025 and the Chromium headless shell pinned by the npm lockfile. The panel bundles its fonts, but glyph rasterization can still differ across platforms. Use Windows for reference images. On failure, inspect the expected, actual and diff PNGs under `scripts/visual/test-results` or download the `visual-diffs` artifact from Actions.

## Update the gallery

After an intentional UI change, rebuild the panel. In `scripts/visual`, run `npm run update`, review all eight images in both languages and run `npm test` again. Commit the reviewed PNGs with the change. A regular test run never rewrites the baselines.

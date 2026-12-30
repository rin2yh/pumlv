# Changelog

## [v0.5.0](https://github.com/rin2yh/pumlv/compare/v0.4.2...v0.5.0) - 2026-12-30

- Add gomu mutation testing to CI by @rin2yh in https://github.com/rin2yh/pumlv/pull/267
- Adopt go-rinlint and apply it to the Go code by @rin2yh in https://github.com/rin2yh/pumlv/pull/270
- Add tests for the mutants gomu found alive by @rin2yh in https://github.com/rin2yh/pumlv/pull/269
- Update go-rinlint to v0.1.1 and enable nofuncdata by @rin2yh in https://github.com/rin2yh/pumlv/pull/272
- feat: 描画をサーバー側の go-plantuml-wasm2go に置き換える by @rin2yh in https://github.com/rin2yh/pumlv/pull/266

## [v0.4.2](https://github.com/rin2yh/pumlv/compare/v0.4.1...v0.4.2) - 2026-12-23

- build(deps): bump aquasecurity/setup-trivy from 0.2.6 to 0.3.1 in the github-actions group by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/252
- build(deps-dev): bump the npm-dependencies group across 1 directory with 16 updates by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/255
- build(deps): bump the npm-dependencies group in /internal/frontend with 12 updates by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/256
- ci: gate merges on a single CI check and add SECURITY.md by @rin2yh in https://github.com/rin2yh/pumlv/pull/257
- ci: restore paths filter and drop the changes job by @rin2yh in https://github.com/rin2yh/pumlv/pull/258
- build(deps): bump the go-dependencies group with 2 updates by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/259
- build(deps): bump the github-actions group with 2 updates by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/260
- ci: make CI gate require every job to succeed by @rin2yh in https://github.com/rin2yh/pumlv/pull/262
- build(deps-dev): bump the npm-dependencies group in /internal/frontend with 12 updates by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/261
- fix: Markdown 内の @startuml 以外の図が構文エラーになる不具合を直す by @rin2yh in https://github.com/rin2yh/pumlv/pull/263

## [v0.4.1](https://github.com/rin2yh/pumlv/compare/v0.4.0...v0.4.1) - 2026-11-29

- ci: adopt GitHub Actions workflow dependency lockfiles by @rin2yh in https://github.com/rin2yh/pumlv/pull/237
- ci: regenerate GitHub Actions lockfile by @rin2yh in https://github.com/rin2yh/pumlv/pull/241
- ci: add Windows E2E coverage by @rin2yh in https://github.com/rin2yh/pumlv/pull/243
- build(deps): bump Songmu/tagpr from 1.21.4 to 1.22.0 in the github-actions group by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/245
- build(deps): bump the npm-dependencies group in /internal/frontend with 17 updates by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/246
- build(deps): bump github.com/yuin/goldmark from 1.8.6 to 1.8.7 in the go-dependencies group across 1 directory by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/244
- build(deps-dev): bump the npm-dependencies group in /internal/frontend with 13 updates by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/247
- build(deps): bump actions/setup-go from 7.0.0 to 7.1.0 in the github-actions group by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/248
- build(deps): bump the npm-dependencies group in /internal/frontend with 10 updates by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/249
- Show circe recommendations on tagpr release PRs by @rin2yh in https://github.com/rin2yh/pumlv/pull/250
- circe v0.1.1 で SBOM に基づくリリース判定へ切り替える by @rin2yh in https://github.com/rin2yh/pumlv/pull/251

## [v0.4.0](https://github.com/rin2yh/pumlv/compare/v0.3.13...v0.4.0) - 2026-11-04

- build(deps): bump Songmu/tagpr from 1.21.3 to 1.21.4 in the github-actions group by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/227
- build(deps-dev): bump the npm-dependencies group in /internal/frontend with 7 updates by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/228
- feat: Markdown内のPlantUMLコードブロックをプレビューする by @rin2yh in https://github.com/rin2yh/pumlv/pull/213
- build(deps-dev): bump the npm-dependencies group in /internal/frontend with 8 updates by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/230
- feat: Markdown内の複数PlantUMLコードブロックをプレビューする by @rin2yh in https://github.com/rin2yh/pumlv/pull/231
- docs(examples): add Markdown PlantUML sample by @rin2yh in https://github.com/rin2yh/pumlv/pull/235
- build: golangci-lint v2 で Go lint を強化 by @rin2yh in https://github.com/rin2yh/pumlv/pull/234

## [v0.3.13](https://github.com/rin2yh/pumlv/compare/v0.3.12...v0.3.13) - 2026-10-22

- chore: update Go to 1.26.10 for security fixes by @rin2yh in https://github.com/rin2yh/pumlv/pull/225

## [v0.3.12](https://github.com/rin2yh/pumlv/compare/v0.3.11...v0.3.12) - 2026-10-22

- build(deps-dev): bump vite from 8.3.0 to 8.3.4 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/203
- build(deps): bump actions/upload-artifact from 7.0.1 to 7.0.2 by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/204
- build(deps): bump Songmu/tagpr from 1.21.1 to 1.21.2 by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/205
- chore: octocovのカバレッジ下限を60%に変更 by @rin2yh in https://github.com/rin2yh/pumlv/pull/216
- build(deps): bump shiki from 4.4.3 to 4.5.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/206
- build(deps): bump goreleaser/goreleaser-action from 7.2.3 to 7.3.0 by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/217
- build(deps): bump Songmu/tagpr from 1.21.2 to 1.21.3 by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/218
- chore: Dependabot の更新 PR をグループ化する by @rin2yh in https://github.com/rin2yh/pumlv/pull/222
- build(deps): bump the npm-dependencies group in /internal/frontend with 17 updates by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/223
- perf: ファイル監視イベントで Registry を差分更新する by @rin2yh in https://github.com/rin2yh/pumlv/pull/215

## [v0.3.11](https://github.com/rin2yh/pumlv/compare/v0.3.10...v0.3.11) - 2026-10-08

- docs: document built-in shell completion by @rin2yh in https://github.com/rin2yh/pumlv/pull/187
- build(deps): bump Songmu/tagpr from 1.20.3 to 1.21.1 by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/199
- build(deps): bump github.com/k1LoW/donegroup from 1.10.3 to 1.10.4 by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/198
- build(deps-dev): bump @storybook/react-vite from 10.5.8 to 10.5.10 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/193
- build(deps-dev): bump storybook from 10.5.10 to 10.6.1 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/195
- build(deps-dev): bump @babel/core from 8.0.5 to 8.0.6 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/196
- build(deps-dev): bump @types/react-dom from 19.2.7 to 19.3.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/194
- build(deps-dev): bump @rolldown/plugin-babel from 0.2.3 to 0.2.4 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/197
- fix: upgrade gocredits to v1 by @rin2yh in https://github.com/rin2yh/pumlv/pull/201

## [v0.3.10](https://github.com/rin2yh/pumlv/compare/v0.3.9...v0.3.10) - 2026-09-25

- build(deps-dev): bump vite from 8.2.1 to 8.2.2 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/156
- build(deps-dev): bump oxfmt from 0.59.0 to 0.65.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/159
- build(deps): bump Songmu/tagpr from 1.20.1 to 1.20.2 by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/164
- build(deps-dev): bump storybook from 10.5.8 to 10.5.10 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/167
- build(deps-dev): bump @testing-library/react from 16.3.2 to 16.3.3 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/170
- build(deps-dev): bump @types/node from 26.2.0 to 26.4.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/168
- build(deps-dev): bump @types/react-dom from 19.2.4 to 19.2.5 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/169
- build(deps-dev): bump @plantuml/core from 1.2026.6 to 1.2026.7 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/165
- build(deps): bump Songmu/tagpr from 1.20.2 to 1.20.3 by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/171
- build(deps-dev): bump oxlint from 1.79.0 to 1.81.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/173
- build(deps): bump react-zoom-pan-pinch from 4.0.4 to 4.2.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/175
- build(deps-dev): bump @types/react-dom from 19.2.5 to 19.2.7 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/172
- build(deps-dev): bump playwright from 1.62.1 to 1.63.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/174
- build(deps-dev): bump @vitejs/plugin-react from 6.1.0 to 6.1.1 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/176
- build(deps-dev): bump @babel/core from 8.0.1 to 8.0.5 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/181
- build(deps-dev): bump vite from 8.2.2 to 8.3.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/178
- build(deps): bump react and @types/react in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/179
- build(deps-dev): bump @types/node from 26.4.0 to 26.5.1 in /internal/frontend by @rin2yh in https://github.com/rin2yh/pumlv/pull/182
- build(deps-dev): bump oxfmt from 0.65.0 to 0.68.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/186
- build(deps-dev): bump @types/node from 26.5.1 to 26.6.2 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/184
- build(deps-dev): bump @plantuml/core from 1.2026.7 to 1.2026.8 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/180
- build(deps-dev): bump oxlint from 1.81.0 to 1.85.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/183
- build(deps-dev): bump jsdom from 30.0.1 to 30.1.1 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/185

## [v0.3.9](https://github.com/rin2yh/pumlv/compare/v0.3.8...v0.3.9) - 2026-08-28

- ci: restore release generation and verify generated files by @rin2yh in https://github.com/rin2yh/pumlv/pull/161

## [v0.3.8](https://github.com/rin2yh/pumlv/compare/v0.3.7...v0.3.8) - 2026-08-28

- build(deps): bump k1LoW/octocov-action from 1.5.1 to 1.5.2 by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/131
- build(deps-dev): bump oxlint from 1.74.0 to 1.76.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/132
- build(deps-dev): bump @types/node from 26.1.1 to 26.1.2 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/134
- build(deps-dev): bump storybook from 10.5.3 to 10.5.5 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/136
- build(deps-dev): bump @vitejs/plugin-react from 6.0.3 to 6.0.4 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/137
- build(deps): bump react from 19.2.7 to 19.2.8 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/133
- build(deps-dev): bump playwright from 1.61.1 to 1.62.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/135
- build(deps-dev): bump @storybook/react-vite from 10.5.3 to 10.5.5 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/140
- build(deps-dev): bump @vitejs/plugin-react from 6.0.4 to 6.0.5 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/142
- build(deps-dev): bump playwright from 1.62.0 to 1.62.1 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/139
- build(deps-dev): bump @types/react from 19.2.17 to 19.2.18 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/143
- build(deps-dev): bump vite from 8.1.5 to 8.2.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/141
- build(deps-dev): bump jsdom from 29.1.1 to 30.0.1 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/144
- build(deps): bump shiki from 4.3.1 to 4.4.2 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/145
- build(deps-dev): bump vite from 8.2.0 to 8.2.1 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/146
- build(deps-dev): bump oxlint from 1.76.0 to 1.77.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/147
- build(deps-dev): bump storybook from 10.5.5 to 10.5.7 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/148
- build(deps-dev): bump @types/node from 26.1.2 to 26.2.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/149
- build(deps-dev): bump oxlint from 1.77.0 to 1.78.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/151
- build(deps-dev): bump @types/react-dom from 19.2.3 to 19.2.4 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/153
- build(deps): bump react-zoom-pan-pinch from 4.0.3 to 4.0.4 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/152
- build(deps-dev): bump storybook from 10.5.7 to 10.5.8 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/154
- build(deps): bump shiki from 4.4.2 to 4.4.3 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/150
- build(deps-dev): bump @vitejs/plugin-react from 6.0.5 to 6.1.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/155
- build(deps-dev): bump @storybook/react-vite from 10.5.5 to 10.5.8 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/157
- build(deps-dev): bump oxlint from 1.78.0 to 1.79.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/158

## [v0.3.7](https://github.com/rin2yh/pumlv/compare/v0.3.6...v0.3.7) - 2026-07-25

- build(deps-dev): bump oxlint from 1.72.0 to 1.73.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/109
- build(deps-dev): bump oxfmt from 0.55.0 to 0.58.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/110
- build(deps-dev): bump @vitest/browser-playwright from 4.1.9 to 4.1.10 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/111
- build(deps-dev): bump @storybook/react-vite from 10.4.2 to 10.4.6 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/113
- build(deps-dev): bump @tailwindcss/vite from 4.3.0 to 4.3.2 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/112
- build(deps): bump Songmu/tagpr from 1.20.0 to 1.20.1 by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/116
- build(deps-dev): bump vite from 8.0.16 to 8.1.4 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/118
- build(deps-dev): bump typescript from 6.0.3 to 7.0.2 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/117
- build(deps-dev): bump vitest from 4.1.9 to 4.1.10 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/119
- build(deps-dev): bump @types/react from 19.2.15 to 19.2.17 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/120
- build(deps-dev): bump @vitest/browser from 4.1.8 to 4.1.10 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/121
- build(deps-dev): bump oxfmt from 0.58.0 to 0.59.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/128
- build(deps-dev): bump vite from 8.1.4 to 8.1.5 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/124
- build(deps): bump actions/checkout from 7.0.0 to 7.0.1 by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/122
- build(deps): bump actions/setup-go from 6.5.0 to 7.0.0 by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/123
- build(deps-dev): bump storybook from 10.4.6 to 10.5.3 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/125
- build(deps-dev): bump @babel/core from 7.29.7 to 8.0.1 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/127
- Ignore .claude/worktrees/ directory by @rin2yh in https://github.com/rin2yh/pumlv/pull/129
- build(deps-dev): bump @storybook/addon-vitest from 10.4.0 to 10.5.3 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/126
- Vendor plantuml.js from the MIT @plantuml/core package by @rin2yh in https://github.com/rin2yh/pumlv/pull/130

## [v0.3.6](https://github.com/rin2yh/pumlv/compare/v0.3.5...v0.3.6) - 2026-07-02

- build(deps-dev): bump vitest from 4.1.7 to 4.1.8 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/89
- build(deps-dev): bump @storybook/react-vite from 10.4.1 to 10.4.2 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/88
- build(deps): bump shiki from 4.1.0 to 4.2.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/90
- build(deps-dev): bump typescript from 5.9.3 to 6.0.3 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/87
- build(deps-dev): bump @vitejs/plugin-react from 5.2.0 to 6.0.2 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/91
- ci(tagpr): serialize runs to avoid concurrent git-data API 401 by @rin2yh in https://github.com/rin2yh/pumlv/pull/93
- build(deps-dev): bump oxfmt from 0.49.0 to 0.55.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/95
- build(deps-dev): bump storybook from 10.4.0 to 10.4.6 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/96
- build(deps-dev): bump Playwright toolchain (playwright/@playwright/test 1.61.0, @vitest/browser-playwright 4.1.9) by @rin2yh in https://github.com/rin2yh/pumlv/pull/99
- build(deps): bump actions/checkout from 6.0.3 to 7.0.0 by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/100
- build(deps-dev): bump @playwright/test from 1.61.0 to 1.61.1 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/104
- build(deps): bump goreleaser/goreleaser-action from 7.2.2 to 7.2.3 by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/102
- build(deps): bump actions/setup-go from 6.4.0 to 6.5.0 by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/101
- build(deps-dev): bump oxlint from 1.64.0 to 1.72.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/107
- build(deps-dev): bump vitest from 4.1.8 to 4.1.9 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/106
- build(deps-dev): align playwright to 1.61.1 with @playwright/test by @rin2yh in https://github.com/rin2yh/pumlv/pull/108
- build(deps-dev): bump @types/node from 25.9.1 to 26.1.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/105
- build(deps-dev): bump @vitejs/plugin-react from 6.0.2 to 6.0.3 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/103

## [v0.3.5](https://github.com/rin2yh/pumlv/compare/v0.3.4...v0.3.5) - 2026-06-05

- build(deps): bump Songmu/tagpr from 1.19.0 to 1.20.0 by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/78
- build(deps): bump actions/checkout from 6.0.2 to 6.0.3 by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/77
- build(deps-dev): bump @vitest/browser from 4.1.7 to 4.1.8 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/80
- ci(e2e): use bundled Chromium instead of branded Chrome channel by @rin2yh in https://github.com/rin2yh/pumlv/pull/84
- build(deps-dev): bump vite from 6.4.2 to 8.0.16 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/75
- build(deps-dev): bump jsdom from 25.0.1 to 29.1.1 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/79
- build(deps): bump react and react-dom from 19.2.6 to 19.2.7 by @rin2yh in https://github.com/rin2yh/pumlv/pull/85
- build(deps): bump react-zoom-pan-pinch from 3.7.0 to 4.0.3 by @rin2yh in https://github.com/rin2yh/pumlv/pull/86

## [v0.3.4](https://github.com/rin2yh/pumlv/compare/v0.3.3...v0.3.4) - 2026-05-29
- fix(frontend): make plantuml.js dimension-limit patch resilient to minifier changes by @rin2yh in https://github.com/rin2yh/pumlv/pull/73

## [v0.3.3](https://github.com/rin2yh/pumlv/compare/v0.3.2...v0.3.3) - 2026-05-28
- build(deps): bump goreleaser/goreleaser-action from 7.2.1 to 7.2.2 by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/66
- build(deps): bump shiki from 1.29.2 to 4.1.0 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/67
- build(deps-dev): bump @storybook/react-vite from 10.4.0 to 10.4.1 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/71
- build(deps-dev): bump @types/react from 19.2.14 to 19.2.15 in /internal/frontend by @dependabot[bot] in https://github.com/rin2yh/pumlv/pull/69
- build(deps-dev): bump vitest stack to v4 by @rin2yh in https://github.com/rin2yh/pumlv/pull/72

## [v0.3.2](https://github.com/rin2yh/pumlv/compare/v0.3.1...v0.3.2) - 2026-05-21
- feat(frontend): add minimap overlay to the preview by @rin2yh in https://github.com/rin2yh/pumlv/pull/41
- refactor(frontend): standardize filenames to kebab-case by @rin2yh in https://github.com/rin2yh/pumlv/pull/44
- test: drop e2e specs that duplicate unit coverage by @rin2yh in https://github.com/rin2yh/pumlv/pull/42
- test: drop unnecessary react-zoom-pan-pinch and shiki mocks by @rin2yh in https://github.com/rin2yh/pumlv/pull/46
- test(frontend): test custom hooks via @testing-library/react renderHook by @rin2yh in https://github.com/rin2yh/pumlv/pull/47
- test(frontend): add Storybook + addon-vitest with FileRow as prototype by @rin2yh in https://github.com/rin2yh/pumlv/pull/48
- test(frontend): add Storybook play for DirectoryRow by @rin2yh in https://github.com/rin2yh/pumlv/pull/58
- test(frontend): add Storybook play for FileTree by @rin2yh in https://github.com/rin2yh/pumlv/pull/61
- test(frontend): roll out Storybook play for remaining components by @rin2yh in https://github.com/rin2yh/pumlv/pull/64

## [v0.3.1](https://github.com/rin2yh/pumlv/compare/v0.3.0...v0.3.1) - 2026-05-20
- perf(frontend): skip setFiles when fetched list matches current state by @rin2yh in https://github.com/rin2yh/pumlv/pull/35
- refactor(frontend): extract splitLines helper by @rin2yh in https://github.com/rin2yh/pumlv/pull/36
- refactor(frontend): split App.tsx effects into per-responsibility hooks by @rin2yh in https://github.com/rin2yh/pumlv/pull/38
- fix(source-view): indent fold toggles by brace-nesting depth by @rin2yh in https://github.com/rin2yh/pumlv/pull/39

## [v0.3.0](https://github.com/rin2yh/pumlv/compare/v0.2.1...v0.3.0) - 2026-05-20
- docs: add mise GitHub backend installation instructions by @rin2yh in https://github.com/rin2yh/pumlv/pull/20
- feat(preview): use grab/grabbing cursor while panning by @rin2yh in https://github.com/rin2yh/pumlv/pull/22
- feat(preview): pan the diagram with arrow keys by @rin2yh in https://github.com/rin2yh/pumlv/pull/23
- feat(preview): make zoom level numeric display editable by @rin2yh in https://github.com/rin2yh/pumlv/pull/24
- feat(source-view): fold brace-delimited entity blocks by @rin2yh in https://github.com/rin2yh/pumlv/pull/25
- refactor(components): split preview and source-view into directories by @rin2yh in https://github.com/rin2yh/pumlv/pull/26
- docs(readme): trim overview bullets and move Background below Usage by @rin2yh in https://github.com/rin2yh/pumlv/pull/28
- feat(frontend): adopt React Compiler, drop manual memoization by @rin2yh in https://github.com/rin2yh/pumlv/pull/27
- refactor: move server/static/frontend under internal/ and gate CI on paths by @rin2yh in https://github.com/rin2yh/pumlv/pull/30
- feat(frontend): abort in-flight fetch on file switch and unmount by @rin2yh in https://github.com/rin2yh/pumlv/pull/37

## [v0.2.1](https://github.com/rin2yh/pumlv/compare/v0.2.0...v0.2.1) - 2026-05-19
- feat(preview): raise max zoom from 1000% to 5000% by @rin2yh in https://github.com/rin2yh/pumlv/pull/12
- feat(ui): toggle source panel via header button by @rin2yh in https://github.com/rin2yh/pumlv/pull/14
- feat(file-tree): collapsible per-directory toggles by @rin2yh in https://github.com/rin2yh/pumlv/pull/15
- refactor(components): rename Preview/SourceView files to kebab-case by @rin2yh in https://github.com/rin2yh/pumlv/pull/18
- test: extract shared setupRender helper for component tests by @rin2yh in https://github.com/rin2yh/pumlv/pull/19

## [v0.2.0](https://github.com/rin2yh/pumlv/compare/v0.1.0...v0.2.0) - 2026-05-19
- Add zoom/pan support to diagram preview by @rin2yh in https://github.com/rin2yh/pumlv/pull/3
- fix: raise plantuml.js dimension limit from 4096px to 65536px (fixes #9) by @rin2yh in https://github.com/rin2yh/pumlv/pull/10

## [v0.1.0](https://github.com/rin2yh/pumlv/compare/v0.0.1...v0.1.0) - 2026-05-18
- docs: expand Background section with competitive differentiators by @rin2yh in https://github.com/rin2yh/pumlv/pull/4
- Move developer docs from README to CLAUDE.md by @rin2yh in https://github.com/rin2yh/pumlv/pull/6
- ci: pin runner OS versions to specific releases by @rin2yh in https://github.com/rin2yh/pumlv/pull/7
- refactor(renderer): swap CheerpJ for PlantUML TeaVM build by @rin2yh in https://github.com/rin2yh/pumlv/pull/8

## [v0.0.1](https://github.com/rin2yh/pumlv/commits/v0.0.1) - 2026-05-13

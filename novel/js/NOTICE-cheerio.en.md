# cheerio bundle notice

English | [简体中文](NOTICE-cheerio.md)

`cheerio.bundle.js` in this directory is bundled from upstream `cheerio` (MIT License, see [LICENSE-cheerio.txt](LICENSE-cheerio.txt)) using `esbuild` so the `NovelSource` LNReader adapter can provide `require("cheerio")` inside MoeJS.

## Version and rebuild command

- `cheerio`: `197f2e735f5e340973eb6b604a358f15c75cc8b7`, using the source entry for `cheerio/slim` without the Node-only `undici` HTTP client. Use that revision's `package-lock.json`. See [LICENSE-cheerio-deps.txt](LICENSE-cheerio-deps.txt) for dependency licenses.
- `esbuild`: `f6058f8364fe7ab91ca57a83e02577ed74c9cae4`.
- Bundle SHA-256: `8ee90e61842bbe5933ba6857b2de9e37423f58d82cc9c456098bc0f041f03ca6`. Run in an empty directory and compare the output with the file here:

```sh
git clone https://github.com/cheeriojs/cheerio.git cheerio
git -C cheerio checkout --detach 197f2e735f5e340973eb6b604a358f15c75cc8b7
git clone https://github.com/evanw/esbuild.git esbuild
git -C esbuild checkout --detach f6058f8364fe7ab91ca57a83e02577ed74c9cae4
(cd esbuild && GOWORK=off go build -mod=readonly -o ../bundler ./cmd/esbuild)
cd cheerio
npm ci --omit=dev --ignore-scripts --no-audit --no-fund
../bundler src/slim.ts --bundle --format=iife --global-name=__vcCheerio --platform=browser --target=es2020 --minify --outfile=../cheerio.bundle.js
```

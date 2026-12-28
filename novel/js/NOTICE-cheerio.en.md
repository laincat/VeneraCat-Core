# cheerio bundle notice

English | [简体中文](NOTICE-cheerio.md)

`cheerio.bundle.js` in this directory is bundled from upstream `cheerio` (MIT License, see [LICENSE-cheerio.txt](LICENSE-cheerio.txt)) using `esbuild` so the `NovelSource` LNReader adapter can provide `require("cheerio")` inside MoeJS.

## Version and rebuild command

- `cheerio`: `320e1349d5a03d78a230f9c2aa43cbe9e536a207`, using the source entry for `cheerio/slim` without the Node-only `undici` HTTP client. Use that revision's `package-lock.json`. See [LICENSE-cheerio-deps.txt](LICENSE-cheerio-deps.txt) for dependency licenses.
- `esbuild`: `f6058f8364fe7ab91ca57a83e02577ed74c9cae4`.
- Bundle SHA-256: `7c0db5fa668f5f4825442b31493c27218838bdadce7e9bd5c80d0a95844afc15`. Run in an empty directory and compare the output with the file here:

```sh
git clone https://github.com/cheeriojs/cheerio.git cheerio
git -C cheerio checkout --detach 320e1349d5a03d78a230f9c2aa43cbe9e536a207
git clone https://github.com/evanw/esbuild.git esbuild
git -C esbuild checkout --detach f6058f8364fe7ab91ca57a83e02577ed74c9cae4
(cd esbuild && GOWORK=off go build -mod=readonly -o ../bundler ./cmd/esbuild)
cd cheerio
npm ci --omit=dev --ignore-scripts --no-audit --no-fund
../bundler src/slim.ts --bundle --format=iife --global-name=__vcCheerio --platform=browser --target=es2020 --minify --outfile=../cheerio.bundle.js
```

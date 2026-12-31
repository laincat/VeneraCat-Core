# cheerio bundle notice

English | [简体中文](NOTICE-cheerio.md)

`cheerio.bundle.js` in this directory is bundled from upstream `cheerio` (MIT License, see [LICENSE-cheerio.txt](LICENSE-cheerio.txt)) using `esbuild` so the `NovelSource` LNReader adapter can provide `require("cheerio")` inside MoeJS.

## Version and rebuild command

- `cheerio`: `adaa19bc053d4cf9f50631c2eb4fd8d6063fefc2`, using the source entry for `cheerio/slim` without the Node-only `undici` HTTP client. Use that revision's `package-lock.json`. See [LICENSE-cheerio-deps.txt](LICENSE-cheerio-deps.txt) for dependency licenses.
- `esbuild`: `f6058f8364fe7ab91ca57a83e02577ed74c9cae4`.
- Bundle SHA-256: `9ec08fc5152fa109f8a3180ba7a365c85da452a54625bdb28ae491850e85375e`. Run in an empty directory and compare the output with the file here:

```sh
git clone https://github.com/cheeriojs/cheerio.git cheerio
git -C cheerio checkout --detach adaa19bc053d4cf9f50631c2eb4fd8d6063fefc2
git clone https://github.com/evanw/esbuild.git esbuild
git -C esbuild checkout --detach f6058f8364fe7ab91ca57a83e02577ed74c9cae4
(cd esbuild && GOWORK=off go build -mod=readonly -o ../bundler ./cmd/esbuild)
cd cheerio
npm ci --omit=dev --ignore-scripts --no-audit --no-fund
../bundler src/slim.ts --bundle --format=iife --global-name=__vcCheerio --platform=browser --target=es2020 --minify --outfile=../cheerio.bundle.js
```

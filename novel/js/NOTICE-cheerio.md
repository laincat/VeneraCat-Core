# cheerio 打包说明

[English](NOTICE-cheerio.en.md) | 简体中文

本目录的 `cheerio.bundle.js` 由上游 `cheerio`（MIT 许可证，见 [LICENSE-cheerio.txt](LICENSE-cheerio.txt)）通过 `esbuild` 打包生成，供 `NovelSource` 的 LNReader 适配层在 MoeJS 引擎内提供 `require("cheerio")`。

## 版本与复现命令

- `cheerio`：`adaa19bc053d4cf9f50631c2eb4fd8d6063fefc2`，直接打包 `cheerio/slim` 的源码入口，不含 Node 专用 `undici` 网络层。使用该提交的 `package-lock.json`，依赖许可见 [LICENSE-cheerio-deps.txt](LICENSE-cheerio-deps.txt)。
- `esbuild`：`f6058f8364fe7ab91ca57a83e02577ed74c9cae4`。
- 制品 SHA-256：`9ec08fc5152fa109f8a3180ba7a365c85da452a54625bdb28ae491850e85375e`。在空目录运行以下命令，将结果与本目录的文件比对：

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

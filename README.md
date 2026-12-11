# VeneraCat Core

[English](README.en.md) | 简体中文

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/brand/veneracat-core-logo-dark.png">
  <img src="docs/assets/brand/veneracat-core-logo.png" alt="VeneraCat Core" width="720">
</picture>

Nekularity(iOS/iPadOS)与 Nekophage(桌面)共用的核心库,使用 Go 编写,许可证为 LGPL-3.0-or-later(附 App Store / DRM 例外)。

## 快速开始

在仓库根目录运行 Go 测试。

```sh
go test ./...
```

- [功能、目录、构建检查与版本戳记](docs/CORE-GUIDE.md)
- [规格与设计文档](docs/README.md)
- [源 API 级别 1.16.0 → 1.17.0](docs/SOURCE-API-LEVELS.md)：`1.17.0` 没有新增源接口；具体级别与验证范围以客户端的版本和验证记录为准

## 获取发布版本

本仓库维护供客户端集成的 Go 源码，不单独发布面向用户的安装包。App 请从 [Nekularity Releases](https://github.com/laincat/Nekularity/releases) 或 [Nekophage Releases](https://github.com/laincat/Nekophage/releases) 获取。集成时记录客户端实际使用的 Core 修订；默认分支不一定等于已发布的客户端所用的修订。CI 的 `apple-build` 是保留 7 天的构建附件，不是正式发布。

## 依赖维护

Dependabot 每周检查 Go 模块与 Actions,patch/minor 合成一个 PR、major 单独作为一次决定,**不自动合并**,配置见 `.github/dependabot.yml`。

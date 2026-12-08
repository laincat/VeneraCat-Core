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
- [源 API 级别 1.16.0 → 1.17.0](docs/SOURCE-API-LEVELS.md):三个客户端都报 `1.17.0`,这一级没有给源新增接口

## 依赖维护

Dependabot 每周检查 Go 模块与 Actions,patch/minor 合成一个 PR、major 单独作为一次决定,**不自动合并**,配置见 `.github/dependabot.yml`。

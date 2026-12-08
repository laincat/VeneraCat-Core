# VeneraCat Core

English | [简体中文](README.md)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/brand/veneracat-core-logo-dark.png">
  <img src="docs/assets/brand/veneracat-core-logo.png" alt="VeneraCat Core" width="720">
</picture>

The shared core of Nekularity (iOS/iPadOS) and Nekophage (desktop), written in Go and licensed under LGPL-3.0-or-later with the App Store / DRM Exception.

## Quick start

From the repository root, run the Go test suite.

```sh
go test ./...
```

- [Features, package layout, build checks and version stamping](docs/CORE-GUIDE.en.md)
- [Specifications and design documents](docs/README.en.md)
- [Source API levels 1.16.0 → 1.17.0](docs/SOURCE-API-LEVELS.en.md): all three clients report `1.17.0`, and that level adds no source interface

## Dependency maintenance

Dependabot checks the Go modules and Actions weekly, groups patch/minor into one PR, leaves a major version as a decision of its own, and **merges nothing by itself**; configuration is `.github/dependabot.yml`.

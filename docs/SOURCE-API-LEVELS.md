# 源 API 级别：1.16.0 与 1.17.0

[English](SOURCE-API-LEVELS.en.md) | 简体中文

三个客户端现在都向源报告级别 `1.17.0`。这一页回答一个问题：**1.17.0 比 1.16.0 多了什么，凭什么这么说。**
能力面的逐项清单见 [1.16.0 源 API 覆盖表](SOURCE-API-COVERAGE.md)；本页只记两个级别之间的差异。

## 级别是什么

级别是客户端传给 Core 的应用版本（`gohost.Options.AppVersion`）。源的 `minAppVersion` 与它比较，
源自己通过 `APP.version` 读到同一个数。Core 不持有漫画源级别常量：数字由客户端声明，
所以"支持 1.17.0"永远是一句客户端的话，Core 负责让它可被检验。

## 差异

结论：**1.17.0 没有给源增加任何可调用的接口。** 依据来自这三个 `photo_deck` 源的目标宿主
Venera-Next，它同时是源运行时的定义方：

| 检查项 | 结果 |
|---|---|
| 源运行时 `assets/init.js` | v1.16.0 与 v1.17.0 逐字节相同，`sha256 39819cff9a145979e1b7213893dbb5b3dec96adf`，39102 字节 |
| 运行时里最新的接口标注 | `@since 1.5.0`；`@since` 取值只有 1.0.5、1.2.0、1.2.1、1.2.5、1.3.4、1.5.0，没有 1.16.x 或 1.17.x |
| v1.17.0 的 144 个变更文件 | 没有 JS 运行时、数据模型（`models.dart`）或宿主调用表；改动集中在阅读器、同步、分发与源管理界面 |
| 宿主侧 `js_engine.dart` | 新增请求作用域（页面结束时取消在途请求、读取在作用域内重试）与"整次写完才发布"的数据保存，都不新增源接口 |

源能观察到、但不算新接口的差别有两条：

- `APP.version` 从 `1.16.0+225` 变成 `1.17.0+228`，源可以据此分支，三个 `photo_deck` 源不分支；
- 在途请求会随页面结束被取消，`saveData` 在整次写入完成后才发布。

同一版重写的源编写指南把三条早就成立的规则写明，1.17.0 的阅读器依赖它们，所以客户端也必须照做：

- 章节键的顺序就是阅读顺序，宿主不得重排；
- 章节 ID 在历史、下载与追更中保持稳定；
- 无分章作品用 `chapters: null`，`loadEp` 收到的是空章节 ID。

一句话：**1.17.0 的能力面等于 1.16.0 的能力面**，级别号变的是声明与文档，不是接口。

## 怎么复核

以下命令不依赖任何第三方镜像，只读公开仓库：

```sh
gh api "repos/CyrilPeng/Venera-Next/contents/assets/init.js?ref=v1.16.0" --jq .sha
gh api "repos/CyrilPeng/Venera-Next/contents/assets/init.js?ref=v1.17.0" --jq .sha
gh api "repos/CyrilPeng/Venera-Next/compare/v1.16.0...v1.17.0" --jq '.files[].filename'
gh api "repos/CyrilPeng/Venera-Next/contents/assets/init.js?ref=v1.17.0" --jq .content \
  | base64 -d | grep -o '@since [0-9.]*' | sort -u
```

两个 `sha` 相同、文件清单里没有运行时与模型、`@since` 的最大值仍是 `1.5.0`，三条都对上才算复核完成。

## Core 侧对照

级别号不需要 Core 改接口，但它承诺的三条规则要能对上 Core 的实现：

| 规则 | Core 的位置 |
|---|---|
| 章序即阅读顺序 | `gohost.parseDetails` 用 `objectFields` 按文档顺序解码章节，并展开分组；`Details.Chapters` 注释写明保持源顺序 |
| 章节 ID 稳定 | 章节 ID 原样取自源返回的键，不掺下标、不按标题重排；下载与历史按 ID 记 |
| 无分章作品传空章节 | `ChapterImages` 在章节 ID 为空时向 `comic.loadEp` 传 `null` |

三个客户端各自用声明 `1.17.0` 的源跑过安装、搜索、详情、章节、首图下载与解码，
证据记在各仓库的提交与 [验证指南](VERIFICATION.md) 要求的记录里。

## 边界

- 这一页只说明"级别之间没有接口差异"，不等同于"客户端完整兼容 1.17.0"。客户端报的是声明，
  能证明的是它跑通过的源与路径。
- 三个客户端各自验证的源与未验部分写在各自仓库；Core 这一侧不替客户端背书。
- 若将来某个版本真的新增接口，`@since` 与 `init.js` 的差异会先出现，届时按新接口逐项补覆盖表。

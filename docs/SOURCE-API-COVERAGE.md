# 1.16.0 源 API 覆盖表

[English](SOURCE-API-COVERAGE.en.md) | 简体中文

三个客户端都向源报告源 API 级别 `1.16.0`。这个级别是客户端传给 Core 的应用版本（`gohost.Options.AppVersion`），
由源的 `minAppVersion` 与它比较；Core 自己没有漫画源的级别常量。级别说明见
[sendMessage 接口](SENDMESSAGE-SPEC.md) 第 7 节。

本页回答一个更窄的问题：**1.16.0 的哪些能力真的被验过，证据是什么，哪条源。**
它把「契约已定义」「客户端已实现」「已实测」分开写，不把前两层当成第三层。

## 三个层次

| 层次 | 含义 | 本页怎么写 |
|---|---|---|
| 契约已定义 | Core 实现了该源接口，并有离线契约测试（夹具源，不发真实网络请求） | 列 Core 入口 |
| 客户端已实现 | 客户端有真实调用点或界面，能走到该接口 | 列方法或界面所在文件 |
| 已实测 | 在真实网络上用固定版本的源脚本跑通，并留有记录 | 写源、结果与记录位置 |

离线契约测试只能证明「宿主按契约回应夹具源」；它不证明站点今天这样回答。反过来，一条源的实测只覆盖该源实际调用到的路径。

## 契约清单：源接口与 Core 入口

源的调用形如 `ComicSource.sources[key].<path>(args)`。下表是 1.16.0 讨论范围内全部能力点及其 Core 入口。

| 能力点 | 源接口 | Core 入口 |
|---|---|---|
| 安装与版本门槛 | `class ... extends ComicSource`、`minAppVersion` | `gohost.Core.Install`、`InstallComicEntry`；`comic/js/source.go` 的门槛比较 |
| 搜索选项 | `search.optionList` | `gohost.Core.SearchOptions`、`DefaultOptions` |
| 搜索与翻页 | `search.load`、`search.loadNext` | `gohost.Core.Search`（第 2 页起走 `loadNext`） |
| 分类页 | `category.parts` | `gohost.Core.CategoryPage` |
| 分类内容 | `categoryComics.load` | `gohost.Core.CategoryComics` |
| 排行页 | `category.ranking`、`categoryComics.ranking.load` | `gohost.Core.RankingComics` |
| 探索/浏览 | `explore[i].load`、`loadNext` | `gohost.Core.ExplorePages`、`Explore` |
| 标签点击 | `comic.onClickTag` | `gohost.Core.ClickTag` |
| 详情 | `comic.loadInfo` | `gohost.Core.Details` |
| 章节与页地址 | `comic.loadEp` | `gohost.Core.ChapterImages` |
| 图片请求构造 | `comic.onImageLoad`、`comic.onThumbnailLoad` | `gohost.Core.ImageRequest`、`FetchImage`、`FetchThumbnail` |
| 图片响应变换 | `onResponse` | `gohost.Core.ApplyImageResponse`（`doImage` 内） |
| 图片失败重试 | `onLoadFailed` | `gohost.Core.ImageFallback`（`doImage` 内，最多 4 跳） |
| 像素脚本 | 配置里的 `modifyImage` | `gohost.Core.ModifyImage`（`doImage` 内） |
| 设置读取 | `settings` | `gohost.Core.Settings` |
| 设置值读写 | `loadSetting`、`saveSetting` | `gohost.Core.LoadSourceSetting`、`SaveSourceSetting` |
| 设置回调 | 设置项 `callback` | `gohost.Core.CallSettingCallback` |
| 账号能力声明 | `account.login`、`loginWithWebview`、`loginWithCookies`、`logout` | `gohost.Core.AccountSupport` |
| 密码登录 | `account.login` | `gohost.Core.LoginAccount` |
| 网页/Cookie 登录 | `account.loginWithWebview`、`loginWithCookies` | `AccountWebviewLogin`、`WebviewStatus`、`WebviewLoginDone`、`LoginWithCookies` |
| 登出 | `account.logout` | `gohost.Core.LogoutAccount` |
| 收藏声明 | `favorites.multiFolder`、`loadFolders`、`loadComics`、`addOrDelFavorite` | `gohost.Core.FavoritesSupport` |
| 收藏读取 | `favorites.loadFolders`、`loadComics` | `FavoriteFolders`、`FavoriteComics` |
| 收藏写入 | `favorites.addOrDelFavorite` | `gohost.Core.SetFavorite` |
| 评论声明 | `comic.loadComments`、`sendComment`、`likeComment` | `CommentsSupported`、`CanSendComment`、`CanLikeComment` |
| 评论读取 | `comic.loadComments` | `gohost.Core.Comments` |
| 评论写入 | `comic.sendComment` | `gohost.Core.SendComment` |
| 点赞 | `comic.likeComment` | `gohost.Core.LikeComment` |
| 签到 | 无独立接口；由设置回调或源的登录态实现 | `CallSettingCallback`（例如 `jm` 的 `dailyCheckIn`） |

## 读路径覆盖表

`①` 契约已定义，`②` 客户端已实现，`③` 已实测。「—」表示该客户端没有这个入口。
实测一栏只写本次（2026-12-07）或已归档记录里真实跑到的结果；没有记录的写「未验证」。

| 能力点 | ① 契约（Core） | ② Nekophage | ② Nekularity | ② nsgo-pilot | ③ 已实测（源 · 结果） | 层次 |
|---|---|---|---|---|---|---|
| 安装与版本门槛 | `Install`、`InstallComicEntry`、`minAppVersion` | `app/sources.go`、`internal/collections` | `App/SourcesView.swift` | `app/sources.go` | `jm` 1.9.4、`copy_web_routes` 2.3.2、`wnacg` 1.4.2 均在 1.16.0 下安装成功；`picacg` 1.0.6 门槛 1.0.0 | ①②③ |
| 搜索选项 | `SearchOptions`、`DefaultOptions` | `internal/ui/filters.go` | `Core/CoreClient.swift` + 搜索页 | 仅取默认值，无选项界面 | `jm` 1 组 7 值；`picacg` 1 组 4 值；另两条源声明 0 组 | ①②③ |
| 搜索与翻页 | `Search`（第 2 页走 `loadNext`） | `app/comics.go` | `App/SearchView.swift` | `app/comics.go` | `jm` 80 条/10 页，第 2 页 80 条；`copy_web_routes` 16 条/1 页；`wnacg` 24 条/29 页，第 2 页 24 条；`picacg` 匿名被拒（`Not logged in`），带登录路径见 vensrc 巡检 [47297549856](https://github.com/laincat/vensrc/actions/runs/47297549856)：20 项 | ①②③ |
| 分类页 | `CategoryPage` | `internal/ui/app.go` 分类页 | `App/CategoryView.swift` | — | `jm` 6 组；`copy_web_routes` 2 组；`wnacg` 5 组；`picacg` 1 组 | ①②③ |
| 分类内容 | `CategoryComics` | `internal/ui/app.go` | `App/CategoryView.swift` | — | `jm` 80 条/125 页；`copy_web_routes` 3 条/265 页；`wnacg` 20 条/15415 页；`picacg` 匿名读取由源自身报错（需登录） | ①②③ |
| 排行页 | `RankingComics` | `internal/ui/app.go` | `Core/CoreClient.swift` | — | `jm` 總排行 80 条/125 页；`copy_web_routes` 日榜 20 条；`wnacg` Day 20 条/1786 页 | ①②③ |
| 探索/浏览 | `ExplorePages`、`Explore` | `internal/ui/app.go`、`cmd/explorecheck` | `App/BrowseView.swift`、`DiscoverView.swift` | — | `jm` 6 段×30 条；`copy_web_routes` 4 段；`wnacg` 5 段；`picacg` 声明 5 页，匿名读取为 `Not logged in` | ①②③ |
| 标签点击 | `ClickTag` | `internal/ui/app.go` | `App/ComicDetailView.swift` | — | `wnacg`「頁數/33P」返回 search 动作；`jm` 与 `copy_web_routes` 未声明，返回明确错误 | ①②③ |
| 详情 | `Details` | `internal/ui/app.go` | `App/ComicDetailView.swift` | `app/comics.go` | `jm` 1 章/5 组标签；`copy_web_routes` 7 章/2 组；`wnacg` 0 章/2 组（画廊型） | ①②③ |
| 章节与页地址 | `ChapterImages` | `internal/reader`、`internal/ui` | `App/ReaderView.swift` | `app/comics.go` | `jm` 104 页；`copy_web_routes` 6 页；`wnacg` 33 页（空章节 id） | ①②③ |
| 图片请求构造 | `ImageRequest`、`FetchImage` | `internal/ui/app.go`、`internal/reader` | `Library/ImageLoader.swift` | `app/comics.go` | 三条源的首图都经各自 `onImageLoad` 取到；`jm` 的请求带 `onLoadFailed` 句柄与像素脚本 | ①②③ |
| 图片响应变换 | `ApplyImageResponse` | 随 `FetchImage` 生效 | `Library/ImageLoader.swift` | 随 `FetchImage` 生效 | `ccc` 1.0.2：同一张图去掉 `onResponse` 为 315168 字节 `application/octet-stream`，保留后为 236352 字节并解码为 JPEG 1200×2400（差分对照） | ①②③ |
| 图片失败重试 | `ImageFallback` | 随 `FetchImage` 生效 | `Library/ImageLoader.swift` | 随 `FetchImage` 生效 | 未验证：`jm` 声明了 `onLoadFailed`，本次没有触发失败 | ①② |
| 像素脚本 | `ModifyImage` | 随 `FetchImage` 生效 | `Library/ImageLoader.swift` | 随 `FetchImage` 生效 | `jm` 同一张图：去掉脚本得 80928 字节 WebP，保留脚本得 815432 字节 PNG 1280×1601（差分对照） | ①②③ |
| 图片下载与解码 | `FetchImage` / 客户端解码 | 阅读器解码 | `Library/ImageLoader.swift` / 原生解码 | 阅读器解码 | `copy_web_routes` JPEG 825×1300、417413 字节；`wnacg` WebP 1280×1856、119132 字节；`ccc` JPEG 1200×2400；`jm` 见上一行。解码在探针内用 Go 完成，客户端渲染层未单独跑真实源 | ①②③ |
| 设置读取 | `Settings` | `internal/ui/settings.go` | `Library/SourceSettings.swift` | — | `jm` 9 项（4 个回调）、`copy_web_routes` 2 项、`wnacg` 5 项、`picacg` 4 项 | ①②③ |
| 设置值读写 | `LoadSourceSetting`、`SaveSourceSetting` | `internal/ui/settings.go` | `Library/SourceSettings.swift` | — | 未验证：真实源上只读取声明，没有改写设置值 | ①② |
| 设置回调 | `CallSettingCallback` | `internal/ui/settings.go` | `Library/SourceSettings.swift` | — | 2026-11-23 回调探针：`jm.refreshDomains` 110 ms 成功、`wnacg.refreshDomains` 304 ms 成功；`jm.dailyCheckIn` 返回「Please login to check-in」 | ①②③ |
| 账号能力声明 | `AccountSupport` | `internal/ui/settings.go` | `App/SourceSettingsView.swift` | 只读 WebView 声明 | `jm` 密码+登出；`picacg` 密码+登出；`wnacg` 网页+Cookie+登出；`copy_web_routes` 无 | ①②③ |
| 密码登录 | `LoginAccount` | `internal/ui/settings.go` | `App/SourceSettingsView.swift` | — | 未验证：没有可用账号，未提交任何凭据 | ①② |
| 网页/Cookie 登录 | `AccountWebviewLogin`、`LoginWithCookies` | `internal/browser`、`settings.go` | `Platform/WebviewLoginSession.swift` | `app/login.go`、`app/login_cookies.go` | 未验证：真实账号；回环夹具已验 Cookie 交接（2026-11-23、2026-12-07） | ①② |
| 登出 | `LogoutAccount` | `internal/ui/settings.go` | `Core/CoreClient.swift` | — | 未验证：需要已登录会话 | ①② |
| 收藏声明 | `FavoritesSupport` | `internal/ui/favorites.go` | `App/SourceFavoritesView.swift` | — | `jm` 多收藏夹+可列+可读；`wnacg` 同；`picacg` 单收藏夹+可读；`copy_web_routes` 无 | ①②③ |
| 收藏读取 | `FavoriteFolders`、`FavoriteComics` | `internal/ui/favorites.go` | `App/SourceFavoritesView.swift` | — | 只有 `copy_manga_multi_accounts` 1.4.1 实测：`favorites.loadFolders` 对固定样本逐账号回报 0/1，写入前后 0 → 1 → 0，见 vensrc [47858547524](https://github.com/laincat/vensrc/actions/runs/47858547524)。`jm` 在本机与容器都拿不到可用会话（401 / `Login expired`；一次返回 1 个文件夹、0 条收藏，不作为通过）；`wnacg` 仍「会员会话未验证」；带登录的收藏读取只在源层验过，1.16.0 客户端收藏界面仍待真机轮次 | ①②③ |
| 评论声明 | `CommentsSupported` 等 | `internal/ui/comments.go` | `App/ComicCommentsView.swift` | — | `jm` 读+写；`picacg` 读+写+点赞；`wnacg` 与 `copy_web_routes` 未声明 | ①②③ |
| 评论读取 | `Comments` | `internal/ui/comments.go` | `App/ComicCommentsView.swift` | — | `jm` 匿名读到 3 条、maxPage 1（另一次被 500 限流） | ①②③ |
| 签到 | 设置回调 + `isLogged` | `internal/ui/settings.go`（回调按钮） | `App/SourceSettingsView.swift` | — | 仍未验证。白名单里只有 `jm` 实现签到（`settings.dailyCheckIn.callback`）。只读探测：默认域 `www.cdnhjk.net` 的 `POST /login` 回 500；镜像域 `www.cdngwc.net` 回 200 但响应体缺 uid，而源按 `json.uid` 判定登录，所以登录没有成功，但既不是凭据被拒，也不是风控判定，只是登录态无法确认；签到回调随即报 `auth_required`。本轮零写入、零签到记录，因此没有签到证据，也不作可用结论。要验需真实客户端手动一次；签到经服务端记账、不可撤销。证据：vensrc 只读运行 [47871615822](https://github.com/laincat/vensrc/actions/runs/47871615822)，记录见 `reports/WRITE_PROBE.md`（提交 `28984c4`） | ①② |

## 写路径：已实测、未验证与阻塞

本机不执行写路径；账号写入只在 vensrc 的一次性写入任务里跑，且只对能还原的条目开写。收藏写入已实测并还原，评论写入是阻塞而不是待授权，其余项见下表的验证条件。

| 能力点 | ① 契约 | ② 客户端 | 结果、原因与验证条件 |
|---|---|---|---|
| 收藏写入 | `SetFavorite` | Nekophage `internal/ui/favorites.go`；Nekularity `App/ComicDetailView.swift`；nsgo-pilot 无 | **已实测并已还原，仅 `copy_manga_multi_accounts` 1.4.1 一站**，vensrc 运行 [47858547524](https://github.com/laincat/vensrc/actions/runs/47858547524)，记录见 vensrc `reports/WRITE_PROBE.md`：用 `favorites.loadFolders` 逐账号回报 0/1 判定，状态 0 → 1 → 0，加与删均 passed，`read-restored` 确认回到写入前原状。这不等于「全部源已验」。另：`baozi` 增删接口虽在，但写入返回 200 后收藏计数 1→1→1 未变且无状态查询接口，结果不可判定，已停止不再试 |
| 评论写入 | `SendComment` | Nekophage `internal/ui/comments.go`；Nekularity `App/ComicCommentsView.swift`；nsgo-pilot 无 | **阻塞，不再等授权**：接口存在（`comic.sendComment`），但 Core 与白名单内已审阅源都没有删除评论的接口，发出即不可还原；因此不实测、不发送任何评论。vensrc 的一次性写入任务也把它固定记为阻塞，并已把 `comic.sendComment` 从允许写路径里移除 |
| 点赞 | `LikeComment` | Nekophage `internal/ui/comments.go`；Nekularity `App/ComicCommentsView.swift`；nsgo-pilot 无 | 需要账号；选一条自己发的测试评论点赞再取消 |
| 签到执行 | 设置回调 | 两个桌面/移动客户端都有回调按钮 | 仍未验证。白名单里只有 `jm` 实现签到（`settings.dailyCheckIn.callback`）。只读探测：默认域 `www.cdnhjk.net` 的 `POST /login` 回 500；镜像域 `www.cdngwc.net` 回 200 但响应体缺 uid，而源按 `json.uid` 判定登录，所以登录没有成功，但既不是凭据被拒，也不是风控判定，只是登录态无法确认；签到回调随即报 `auth_required`。本轮零写入、零签到记录，因此没有签到证据，也不作可用结论。要验需真实客户端手动一次；签到经服务端记账、不可撤销。证据：vensrc 只读运行 [47871615822](https://github.com/laincat/vensrc/actions/runs/47871615822)，记录见 `reports/WRITE_PROBE.md`（提交 `28984c4`）；也不再重试、不再挂「待授权」|

**为什么只有一站能无损实测。** 收藏写入的前提是「写得进、读得回、删得掉」，白名单里三条都满足的只有拷贝漫画：`ManHuaGui` 的 `addOrDelFavorite` 在 `isAdding=false` 时直接报「暂不支持取消收藏」，只能增不能删；`wnacg` 删除要站点下发的收藏编号，且只支持浏览器 Cookie 登录，探针拿不到这两样；`picacg` 是同一地址的切换式调用，没有状态查询接口，确认不了落在哪个状态；`baozi` 增删接口都在，但写入返回 200 后收藏计数 1→1→1 未变、又没有收藏状态查询接口，结果不可判定，已停止不再试（接口有、报成功，不等于写进去了）；其余 5 站（`qimanwu`、`age_anime`、`dm5`、`18ak`、`hot_manga`）没有审阅构建，不在可写白名单内。写评论则哪一站都做不了：6 个已审阅源都有 `comic.sendComment`，0 站能删评论，`sendComment` 也只回 `ok`、不给评论编号。

## 本次实测记录（2026-12-07）

只读探针，宿主级别 1.16.0，Windows。每条源独立临时资料目录；不写收藏、不发评论、不按签到。
同一源当天分多次运行：站点限流会打断某次的部分步骤，表按当天汇总，逐次原始输出在记录目录里，不把某次的 500 当成能力失败。
脚本按固定批次 `vensrc` `rolling-a24b26e55b1d1951` 或仓库内维护版取用，SHA-256 一并记录，便于复核同一份字节。`ccc` 取自 VeneraCat Sources 的收录副本，SHA-256 与固定上游提交一致，条目也在这批 extended 索引里。
原始输出留在工作区 `local-reports/coverage-1207/`（不入库，因为含源返回的成人内容标题）。`picacg` 一行另引 2026-12-04 的 vensrc 带登录巡检，宿主是 VeneraX，不是 1.16.0 客户端，已在该行注明。

| 源 | 版本 | 脚本 SHA-256（前 12 位） | 通过的能力点 | 未通过或未到达 |
|---|---|---|---|---|
| `jm`（禁漫天堂） | 1.9.4 | `fc26300c3e48` | 安装、设置 9 项、搜索选项、账号声明、收藏声明、评论声明、探索 6 段、分类 6 组、分类内容 80 条、排行 80 条、搜索 80 条与第 2 页、详情、章节 104 页、首图 815432 B PNG 1280×1601（去掉像素脚本则为 80928 B WebP）、匿名评论 3 条 | 收藏读取（`Login expired`）、`onResponse`（源未声明）、`onLoadFailed`（声明了但未触发）、签到与三条写路径 |
| `copy_web_routes`（拷贝漫画） | 2.3.2 | `7a472063e163` | 安装、设置 2 项、探索 4 段、分类 2 组、分类内容 3 条、排行日榜 20 条、搜索 16 条、详情 7 章、章节 6 页、首图 417413 B JPEG 825×1300 | 账号/收藏/评论均未声明；`onResponse`/`onLoadFailed` 未声明 |
| `wnacg`（绅士漫画） | 1.4.2 | `86df16976e3d` | 安装、设置 5 项、探索 5 段、分类 5 组、分类内容 20 条、排行 20 条、搜索 24 条与第 2 页、详情 0 章 2 组、标签点击、章节 33 页、首图 119132 B WebP 1280×1856 | 收藏读取（`会员会话未验证`）、评论未声明 |
| `ccc`（CCC追漫台） | 1.0.2 | `c8db4ef9af1d` | 安装、搜索选项 7 组、探索 6 段、分类 1 组、详情 21 章、标签点击、章节 114 页、首图经 `onResponse` 解密（236352 B，JPEG 1200×2400；去掉钩子为 315168 B `application/octet-stream`）、匿名评论 6 条 | 分类内容被站点返回 HTML（源自身报错）、收藏读取被源自身报错（`Cannot read properties of undefined (reading 'data')`，无账号）、排行未声明 |
| `picacg`（哔咔） | 1.0.6 | `a404719b7f3f` | 本机匿名：安装、设置 4 项、搜索选项、账号声明、收藏声明、评论声明（读+写+赞）、探索声明 5 页、分类 1 组。带登录整链另有 vensrc 巡检 [47297549856](https://github.com/laincat/vensrc/actions/runs/47297549856)（2026-12-04）：搜索 20 项、详情来自搜索、章节来自详情、实下 310051 字节并解码 1280×1870，资格 authenticated / extended | 本机匿名：探索、分类内容、搜索在网络读取处返回 `Not logged in`。那条带登录整链跑在 vensrc 的 VeneraX 上，不是 1.16.0 客户端；客户端带登录界面实跑仍未做 |

## 已归档的其他证据

更早的记录按当时报告的级别写下（2026-11-23 为 `1.6.3`）。这些接口的实现此后未改，但日期与级别仍应按原样读。

| 日期 | 记录 | 说明了什么 | 不说明什么 |
|---|---|---|---|
| 2026-12-07 | `local-reports/vensrc-1.16-level/report.md` 与 `run-*.log` | `jm`、`copy_web_routes` 在 1.16.0 下匿名跑通安装、搜索、详情、章节、首图解码；`1.6.3` 对两条源均为 `too-new`，`1.16.0` 为 `new` | 其余能力；当时未逐项展开设置、分类、排行、评论 |
| 2026-11-23 | Nekophage `build/probes/*.log` 与 `.png` | 客户端界面确实接上了搜索、详情、章节、收藏、评论、浏览、分类：用回环夹具源，收藏 1 条、评论 1 条、浏览 2 段、分类 1 组 2 值 | 真实站点行为；夹具源不验证站点响应 |
| 2026-11-23 | Nekophage `build/probes/callbacks.log` | 真实源的设置回调链路可用：`jm`、`wnacg`、`copy_manga` 等回调有成功记录；`jm.dailyCheckIn` 在未登录时返回源自己的错误 | 登录后的签到成功；写路径授权 |
| 2026-12-07 | vensrc 一次性写入：收藏运行 [47858547524](https://github.com/laincat/vensrc/actions/runs/47858547524)、签到运行 [47860327769](https://github.com/laincat/vensrc/actions/runs/47860327769)、只读登录探测 [47871615822](https://github.com/laincat/vensrc/actions/runs/47871615822) 与 `reports/WRITE_PROBE.md` | 收藏在 `copy_manga_multi_accounts` 上 0 → 1 → 0 并回到写入前原状；签到未写入（默认域 500、镜像 200 但缺 uid，登录态无法确认，回调随即 `auth_required`）；评论一条未发 | 不等于全部源已验证；artifact 只保留 30 天，长期引用 `reports/WRITE_PROBE.md` |
| 2026-12-07 | nsgo-pilot `reports/ui/` | 回环源下的搜索、详情、阅读、登录与图片解码界面流程 | 真实源；该报告自己写明线上源安装未在本机实测 |
| 2026-12-07 | Nekularity `docs/UNVERIFIED.md` | 同一 Core 的桌面路径证据可复用；iOS 侧真实源实跑未做 | iOS 真机与真实账号 |

## 怎么复核

Core 侧契约：

```sh
go vet ./... && go test -count=1 ./... && sh scripts/check-docs.sh
```

本次探针是 Nekophage `build/xprobe-116` 下的一次性程序（`build/` 已 gitignore，不入库）。它用 Nekophage 自己的宿主装配打开 Core，
按客户端级别安装订阅条目，再逐项调用只读接口。复跑时把 `surface` 模式指向同一份脚本与条目即可；
脚本的 SHA-256 必须与上表一致，否则站点没变，字节已经变了。

## 仍未验证与需要决定的事

- 收藏写入已实测并还原，收藏读取只在同一站（`copy_manga_multi_accounts`）随那次写入探针跑通 `loadFolders`；签到仍未验证：只读探测里默认域登录回 500、镜像域回 200 但缺 uid，登录态无法确认，签到回调随即 `auth_required`，零写入，因此无证据；这是登录失败，不是风控判定，不再重试也不再挂「待授权」，要验需真实客户端手动一次。本机不再拿凭据跑账号路径，评论写入是阻塞而不是待验，理由见上表。
- `onLoadFailed`：`jm` 声明了它，但本轮没有触发失败，只有离线契约测试。`onResponse` 已由 `ccc` 的差分对照覆盖。
- 探索的游标翻页与多页浏览：`jm`、`copy_web_routes`、`wnacg`、`ccc` 的浏览都返回 `maxPage 0`、无游标，未实测。
- 客户端渲染层：图片解码在探针内完成；Nekophage、Nekularity、nsgo-pilot 各自渲染层对真实源的首图显示未单独复跑。
- `picacg` 的带登录证据目前只有 vensrc VeneraX 的巡检；1.16.0 客户端的带登录实跑固定为「待真机轮次」——登录链已在源层验过，不在客户端再注一次凭据，等真机轮次手机上已登录时顺手跑。
- 当前没有新的待定项：`onResponse` 已补测，`picacg` 客户端带登录实跑押到真机轮次；收藏写入已回证并还原，收藏读取只有一站跑通，签到要等真实客户端手动一次，评论写入固定阻塞。

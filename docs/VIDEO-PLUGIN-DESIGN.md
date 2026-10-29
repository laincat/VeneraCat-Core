# VeneraCat Core 插件化与视频源设计(草案)

日期:2026-10-29。项目名暂定:**VeneraCat Core**(Go + MoeJS,GPL-3.0)、
**Nekophage**(桌面)、**Nekularity**(iOS/iPadOS)。网络、Cookie、WebView、播放器归客户端。

## 1. 范围

Core 必须兼容官方的两样东西,其余按原 `PROGRAM.md` 规划:

1. **官方备份**(`.venera`):读入、预览、恢复;不能表达的数据原样保留并列出。
2. **漫画订阅源**:legacy `ComicSource` JS(接口见 `SENDMESSAGE-SPEC.md`)和订阅索引。
   订阅索引格式以 `laincat/vensrc` 为准:一个 JSON 数组,每项
   `{name, key, version, fileName, url, minAppVersion, description}`。

新增:插件化,并支持视频源。

## 2. 调研的视频 App(来自 laincat/AltStore)

| App | 许可证 | 源格式 | 视频地址怎么拿 | 对本项目 |
|---|---|---|---|---|
| Kazumi | GPL-3.0 | **声明式 JSON 规则**(XPath 或 API/JSONPath),不执行 JS | 多数靠 **WebView 嗅探** m3u8/mp4 | 规则仓库 `Predidit/KazumiRules` 是 **MIT**,87 条,可直接导入 |
| AniBaka | GPL-3.0 | `anx-rule/2`:按 search/detail/play 三阶段的**操作流水线**(fetch、select、regex、json、crypto、sniff 等 30 余种 op) | 流水线 `videoUrl`,或 `sniff` 回退 WebView;另有 HLS 改写/去广告 | 能力最完整,可作为声明式规则的参考 |
| AnimeFlow | AGPL-3.0 | Kazumi 规则的变体(字段基本一致) | WebView | 只参考,不复制代码 |
| Animeko | AGPL-3.0 | Selector 源(CSS 选择器 + 正则匹配视频 URL),有订阅仓库 | WebView 嗅探 + 正则 | 只参考,不复制代码 |
| AniCh | **无许可证** | — | — | **不得复制任何代码** |
| 真果鉴 guoapp | GPL-3.0 | **Go 原生 provider**,编译进 App,不是运行期脚本 | Go 内置 HLS 代理 | 证明了 **Go `c-archive` 静态链接进 iOS** 可行,并在 Go 里做 HLS 改写 |

结论:
- 视频源**几乎都需要 WebView 嗅探**作为兜底:页面里的播放器经常把真实地址藏在混淆 JS 里。
- 第二个共性是 **HLS 处理**:注入 Referer/Cookie、过滤插播广告、去掉分片前缀、解码加密 manifest。
- 规则生态里最大的是 Kazumi(MIT 规则库),值得直接兼容。

## 3. 插件类型

一个插件 = 一个 `type` + 一份入口文件。订阅索引在 vensrc 格式上**只加一个可选字段 `type`**,
缺省为 `comic`,所以现有的 vensrc 订阅和官方客户端都不受影响。

| `type` | 入口 | 执行方式 | 说明 |
|---|---|---|---|
| `comic` | `*.js`,`class X extends ComicSource` | MoeJS | 官方兼容,不改 |
| `video` | `*.js`,`class X extends VideoSource` | MoeJS | **新**,写法对照漫画源 |
| `kazumi-rule` | Kazumi 规则 `*.json` | Core 内置规则引擎(XPath/JSONPath) | 导入 KazumiRules,不需要 JS |
| `theme` / `layout` / `feature` | 清单 + 资源 | 宿主 | 原规划,后做 |

订阅索引示例(漫画与视频混排):

```json
[
  {"name": "Asura Scans", "key": "asura_scans", "version": "1.3.0",
   "fileName": "asura_scans.js", "url": "https://…/asura_scans.js", "minAppVersion": "1.0.0"},
  {"type": "video", "name": "示例番剧站", "key": "demo_anime", "version": "0.1.0",
   "fileName": "demo_anime.js", "url": "https://…/demo_anime.js", "minCoreVersion": "1.0.0"},
  {"type": "kazumi-rule", "name": "AGE", "key": "kz_age", "version": "1.6",
   "fileName": "AGE.json", "url": "https://raw.githubusercontent.com/Predidit/KazumiRules/main/AGE.json"}
]
```

旧客户端读到 `type: video` 的条目会把它当漫画源导入并失败。为避免这一点,视频源**另发一份索引**
(例如 `video.json`),混排只给新客户端用。

## 4. 视频源 JS 写法(对照漫画源)

沿用同一套全局:`sendMessage`、`Network`、`fetch`、`Convert`、`HtmlDocument`、`UI`、`APP`、`log`。
新增 `VideoSource` 基类和三个数据形状。

```js
class DemoAnime extends VideoSource {
  name = "示例番剧站"
  key = "demo_anime"          // ^[a-zA-Z0-9_]+$,与漫画源同规则
  version = "0.1.0"
  minCoreVersion = "1.0.0"
  url = "https://…/demo_anime.js"   // 更新地址

  search = {
    load: async (keyword, options, page) => ({
      videos: [new Video({id, title, cover, subtitle, tags})],
      maxPage: 3,
    }),
    // 或 loadNext(keyword, options, next) => {videos, next},与漫画源一致
  }

  video = {
    // 详情:多条线路,每条线路一组剧集
    loadInfo: async (id) => new VideoDetails({
      title, cover, description, tags,
      lines: [{id: "line1", name: "线路一", episodes: [{id: "ep1", title: "第 1 集"}]}],
    }),

    // 播放:返回可直接播放的地址,拿不到时交给宿主嗅探
    loadPlay: async (id, lineId, episodeId) => new PlayInfo({
      url: "https://…/index.m3u8",
      format: "hls",                 // hls | mp4 | dash | auto
      headers: {Referer: "https://…"},
      subtitles: [],                 // [{url, lang, format}]
      hls: {filterAds: true},        // 交给 Core 的 HLS 改写
      // 或:sniff: {page: "https://…/play/1", match: "\\.m3u8", timeoutMs: 15000}
    }),
  }

  // 可选:explore、category、settings、account、danmaku,写法与漫画源同名同形
}
```

设计原则:
- **函数签名和返回形状对照漫画源**(`search.load` / `loadNext`、`loadInfo`),
  只把"章节→图片"换成"线路→剧集→播放地址"。会写漫画源的人能直接写视频源。
- `loadPlay` 不能拿到地址时,返回 `sniff`,由宿主开 WebView 嗅探;源脚本不直接操作 WebView。
- 弹幕和 Bangumi 绑定做成独立插件(`type: danmaku`、`type: tracker`),不塞进视频源。

## 5. 新增的宿主能力(客户端实现)

| 能力 | 消息 | 说明 |
|---|---|---|
| WebView 嗅探 | `sniff` | 打开页面,按正则拦截媒体请求,返回 `{url, headers}`;可选跟随 iframe |
| 播放 | 不经 sendMessage | 宿主拿到 `PlayInfo` 后交给播放器(iOS 用 AVPlayer;桌面用 mpv/libVLC 等) |
| 本地 HLS 代理 | 不经 sendMessage | 注入 Referer/Cookie 必须走本地代理,因为 AVPlayer 不能给每个分片加自定义头 |

**Core 负责的纯函数部分**(不联网):
- m3u8 解析与改写:过滤插播广告(编码参数与主体不一致的分片)、去分片前缀、master 选一路、
  把分片地址改写到宿主代理。宿主代理把每个请求交回 Core 改写,再自己发网络请求。
- Kazumi 规则引擎:XPath(`antchfx/htmlquery`)与 JSONPath;输入 HTML/JSON 文本,输出结构化结果。

## 6. 插件化分层(落实原规划)

```
VeneraCat Core (Go)
├─ plugin       插件包、清单、版本、摘要、依赖、启用/停用/回退
├─ subscription 订阅索引(vensrc 格式 + type)、刷新、更新检查
├─ runtime      MoeJS runtime 池、sendMessage 分发、超时/内存上限
├─ compat       init.js(重写版)、ComicSource / VideoSource 基类
├─ hostapi      convert / html / image / storage / settings(Core 内实现)
├─ rules        Kazumi 规则引擎
├─ media        m3u8 改写、PlayInfo 规范化
├─ backup       .venera 读入/预览/恢复
└─ bridge       Swift(gomobile 或 c-archive)与 Go 直接调用
宿主接口(客户端实现):Transport(http/cookie)、Sniffer、UIHandler、Storage 落盘、Clipboard
```

## 7. 待确认

1. 视频源单独一份索引(`video.json`),还是和漫画源混排?建议单独。
2. 是否直接兼容 KazumiRules(87 条,MIT)?建议兼容,这是现成内容最多的生态。
3. AniBaka 的 `anx-rule/2` 流水线规则要不要也兼容?能力最强,但 op 多达 30 余种,工作量大。建议第二阶段再看。
4. 弹幕来源(弹弹 Play、Bangumi 等)放到第二阶段。

## 8. 作者与主页(所有插件)

所有插件都可以声明作者和主页,两项都**可选**:缺失时客户端在界面上提示"未提供作者/主页",不拒绝安装。

写在脚本里(漫画源与视频源相同):

```js
class Demo extends VideoSource {
  name = "Demo"; key = "demo"; version = "1.0.0"
  author = [{name: "Alice", url: "https://github.com/alice"}, "Bob"]   // 字符串、对象或二者组成的数组
  homepage = "https://github.com/alice/demo-source"
}
```

写在订阅条目里(漫画 `index.json` 与 `vcvideo.json` 的插件条目都支持,`vcvideo.json` 顶层也可以写订阅维护者):

```json
{"name": "Demo", "key": "demo", "version": "1.0.0", "fileName": "demo.js",
 "author": {"name": "Alice", "url": "https://github.com/alice"},
 "homepage": "https://github.com/alice/demo-source"}
```

Kazumi 规则文件里也可以加 `author`、`homepage`;Kazumi 会忽略未知字段,规则仍然兼容 Kazumi。

规则:

- 脚本(或规则)里声明的优先,缺的部分用订阅条目补齐;作者和主页分别合并。
- `url` 和 `homepage` 只接受 http(s),不能带账号密码;不合法的部分丢弃并给出警告,不影响安装。
- 最多 16 位作者,名字最长 100 个字符。
- 内置源注明其改写来源,例如红果短剧注明 Xanerix 的真果鉴。

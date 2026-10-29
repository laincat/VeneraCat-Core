# VeneraCat Core 状态

更新:2026-10-29。所有结论均为 **Windows 本机** 证据;Apple 平台尚未编译验证。

## 已实现

| 包 | 内容 |
|---|---|
| `host` | 客户端接口:Transport、Verifier、Sniffer;URL 与 header 校验 |
| `challenge` | Cloudflare 检测(403/429/503 + 标记,或 `cf-mitigated`),验证后用 WebView UA 重试,按分区隔离 |
| `comic/js` | MoeJS 运行时,**每个源一个独立引擎**;官方 sendMessage 全集;LoadSource/Call;VideoSource 插件 |
| `comic/js/init.js` | 按接口规格净室重写的官方前导库 |
| `comic/hostapi` | http/cookie 宿主接口,`CloudflareException:` 兼容格式 |
| `comic/hostapi/convert` | utf8/gbk/base64/哈希/HMAC/AES(ECB/CBC/CFB-N/OFB-N)/RSA 解密 |
| `comic/html` | DOM 句柄协议(21 个函数) |
| `comic/image` | modifyImage 像素缓冲 |
| `comic/version` | 官方版本比较规则(含 beta/hotfix) |
| `backup` | 官方 `.venera` 读入、Dart 类型哈希反查、可选择的恢复计划 |
| `subscription` | 漫画 `index.json`(官方 URL 规则)与视频 `vcvideo.json` |
| `video` | 视频数据模型;Play 结果校验 |
| `video/kazumi` | Kazumi 规则引擎(XPath/API),85/86 条公开规则可导入 |
| `video/builtin/hongguo` | 红果短剧网页路径(不含 App 签名、设备注册、DRM 密钥) |
| `video/hls` | m3u8 解析、改写、去广告、AES-128 解密 |
| `plugin` | 统一插件注册表:漫画源、JS 视频源、Kazumi 规则、内置源 |
| `mobile` | gomobile 接口(JSON 进出)、宿主桥、panic 保护、取消传递 |

## 验证

- `gofmt`、`go vet`、`go test -race`:14 个包全部通过。
- 真实数据:wnacg 漫画源离线全链路;vensrc 主/扩展订阅、官方 venera-configs 索引全部解析。
- `GOOS=darwin GOARCH=arm64` 纯 Go 构建通过;`gobind` 在 Windows 生成的 Objective-C 头文件确认接口可导出。
- 每个源引擎的开销:约 0.9 ms 加载、112 KiB 内存。

## 安全审查(2026-10-29)

独立审查发现 12 项问题(4 高、5 中、3 低),**全部修复并加回归测试**。最严重的是
源之间可互相读取 Cookie 与存储,已复现并通过"每源一引擎"修复,见 `docs/JS-ISOLATION.md`。

## 未验证 / 待办

1. **Apple 平台编译与运行**:需要 Mac 跑 `scripts/build-apple.sh`,量 xcframework 体积,真机测启动与内存。
2. **Dart 哈希真机对拍**:`print('wnacg'.hashCode)` 应为 `823512256`。
3. wnacg 源无许可证,不能放进仓库;CI 需要自有测试源。
4. 视频下载 / 离线缓存、弹幕、Bangumi:未做(第二阶段)。
5. AniBaka `anx-rule/2` 流水线规则:未做(第二阶段)。

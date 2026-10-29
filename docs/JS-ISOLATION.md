# comic/js 隔离重构(2026-10-29)

## 问题

审查与复现确认:所有源共用一个 MoeJS runtime,分区来自全局 `activeKey`,存储
key 来自脚本自报的 `msg.key`。一个源可以在构造函数里读取另一个源的 Cookie 和
存储数据(复现:`TestCrossSourceIsolation`)。`activeKey` 在 `await` 之后也可能
已经变成别的源。并发 `LoadSource` 共享 `globalThis.__vcPending`。

## 方案:每个源一个 engine

- `Runtime` 变成**管理者**,持有 `map[key]*engine`。每个 `engine` 有自己的
  `moejs.Runtime`、event loop、`html.Store`、`image.Store`,固定绑定一个 key。
- `sendMessage` 是 engine 的方法:分区、存储、设置一律用 **engine 绑定的 key**,
  忽略消息里的 `key` 字段。
- `LoadSource` 先在**新建的临时 engine** 里求值并读元数据,校验通过后才以该 key
  注册;失败直接关闭临时 engine。临时 engine 求值期间的网络和存储请求使用
  `pending:` 分区和只读空存储,不会碰到任何已安装源的数据。
- 公开 API(`New`、`LoadSource`、`Call`、`Has`、`Unload`、`Sources`、`Eval`、
  `VideoProvider`、`Close`)保持签名不变;`Eval` 在一个不属于任何源的
  "global" engine 上运行(测试与调试用)。
- `runAs`/`activeKey` 删除。

## 一并修复(审查发现)

- UI 回调在 loop 上同步触发时自锁:回调改为在 loop 上异步投递,不阻塞等待。
- `Close` 先 `cancel()` 再取锁,避免等待超时。
- `http` 使用调用的 context 而不是 runtime 的 context,`Cancel(callID)` 能生效。
- 视频 Play 结果:校验 URL 协议(只允许 http/https)与 header 名值。

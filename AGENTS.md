# VeneraCat Core

Shared core for Nekularity (iOS/iPadOS) and Nekophage (desktop). Go, GPL-3.0.

Read before changing code:

- Core never opens network connections, WebViews or players. Clients implement
  `host.Transport`, `host.Verifier` and `host.Sniffer`. Core only builds
  requests and parses responses.
- JavaScript engine: MoeJS (github.com/MoeForge/moejs, latest main / previews).
- Compatibility targets: official Venera `.venera` backups and legacy
  `ComicSource` scripts with their subscription index. Everything else follows
  the plugin plan in `docs/`.
- Video subscriptions use `vcvideo.json` with `"$schema": "vcvideo/1"`; repos
  should add the GitHub topic `vcvideo`.
- Do not copy code from AGPL projects (Animeko, AnimeFlow) or from projects
  without a license (AniCh). Kazumi is GPL-3.0 and KazumiRules is MIT; rewrite
  behaviour, do not translate source line by line.
- Do not ship third-party credentials, accounts or site secrets. Signing keys
  embedded in other apps are not ours to redistribute.
- Keep JSON numbers as `json.Number`/`json.RawMessage`; never round IDs through
  float64.

Checks (run from the repo root):

```
gofmt -l .        # must print nothing
go vet ./...
go test -race ./...
```

On this Windows host set `GOTMPDIR=E:\Temp\VeneraCatCore-go\scratch` and
`GOCACHE=E:\Temp\VeneraCatCore-go\go-cache`. Tests never use the network:
use fake `host.Transport` implementations.

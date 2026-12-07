# 1.16.0 source API coverage

[简体中文](SOURCE-API-COVERAGE.md) | English

All three clients report source API level `1.16.0` to sources. That level is the application version a client hands to Core
(`gohost.Options.AppVersion`), which is compared with a source's `minAppVersion`; Core has no comic-source level constant of
its own. The level itself is described in section 7 of the [sendMessage specification](SENDMESSAGE-SPEC.en.md).

This page answers a narrower question: **which 1.16.0 capabilities have actually been verified, with what evidence, from which
source.** It keeps "contract defined", "client implemented" and "measured" apart, and never treats the first two as the third.

## The three layers

| Layer | Meaning | How this page records it |
|---|---|---|
| Contract defined | Core implements the source interface and has an offline contract test (fixture source, no real network) | Names the Core entry |
| Client implemented | The client has a real call site or screen that reaches the interface | Names the file holding the method or screen |
| Measured | Ran against the real network with a pinned source script, with a record left behind | Names the source, the result and where the record lives |

An offline contract test only shows the host answers a fixture source per contract; it does not show what a site answers today.
Conversely, one source's run covers only the paths that source actually called.

## Contract inventory: source interface and Core entry

A source calls `ComicSource.sources[key].<path>(args)`. The table lists every capability in the 1.16.0 discussion and its Core entry.

| Capability | Source interface | Core entry |
|---|---|---|
| Install and version gate | `class ... extends ComicSource`, `minAppVersion` | `gohost.Core.Install`, `InstallComicEntry`; the gate lives in `comic/js/source.go` |
| Search options | `search.optionList` | `gohost.Core.SearchOptions`, `DefaultOptions` |
| Search and paging | `search.load`, `search.loadNext` | `gohost.Core.Search` (page 2 onward uses `loadNext`) |
| Category page | `category.parts` | `gohost.Core.CategoryPage` |
| Category comics | `categoryComics.load` | `gohost.Core.CategoryComics` |
| Ranking | `category.ranking`, `categoryComics.ranking.load` | `gohost.Core.RankingComics` |
| Browse | `explore[i].load`, `loadNext` | `gohost.Core.ExplorePages`, `Explore` |
| Tag press | `comic.onClickTag` | `gohost.Core.ClickTag` |
| Details | `comic.loadInfo` | `gohost.Core.Details` |
| Chapters and page URLs | `comic.loadEp` | `gohost.Core.ChapterImages` |
| Image request | `comic.onImageLoad`, `comic.onThumbnailLoad` | `gohost.Core.ImageRequest`, `FetchImage`, `FetchThumbnail` |
| Image response transform | `onResponse` | `gohost.Core.ApplyImageResponse` (inside `doImage`) |
| Image retry | `onLoadFailed` | `gohost.Core.ImageFallback` (inside `doImage`, at most 4 hops) |
| Pixel script | `modifyImage` in the config | `gohost.Core.ModifyImage` (inside `doImage`) |
| Settings read | `settings` | `gohost.Core.Settings` |
| Setting values | `loadSetting`, `saveSetting` | `gohost.Core.LoadSourceSetting`, `SaveSourceSetting` |
| Setting callback | a setting of type `callback` | `gohost.Core.CallSettingCallback` |
| Account declarations | `account.login`, `loginWithWebview`, `loginWithCookies`, `logout` | `gohost.Core.AccountSupport` |
| Password login | `account.login` | `gohost.Core.LoginAccount` |
| Webview/cookie login | `account.loginWithWebview`, `loginWithCookies` | `AccountWebviewLogin`, `WebviewStatus`, `WebviewLoginDone`, `LoginWithCookies` |
| Logout | `account.logout` | `gohost.Core.LogoutAccount` |
| Favorites declarations | `favorites.multiFolder`, `loadFolders`, `loadComics`, `addOrDelFavorite` | `gohost.Core.FavoritesSupport` |
| Favorites read | `favorites.loadFolders`, `loadComics` | `FavoriteFolders`, `FavoriteComics` |
| Favorites write | `favorites.addOrDelFavorite` | `gohost.Core.SetFavorite` |
| Comment declarations | `comic.loadComments`, `sendComment`, `likeComment` | `CommentsSupported`, `CanSendComment`, `CanLikeComment` |
| Comment read | `comic.loadComments` | `gohost.Core.Comments` |
| Comment write | `comic.sendComment` | `gohost.Core.SendComment` |
| Like | `comic.likeComment` | `gohost.Core.LikeComment` |
| Check-in | no interface of its own; a setting callback or the source's login state | `CallSettingCallback` (for example `jm`'s `dailyCheckIn`) |

## Read path coverage

`①` contract defined, `②` client implemented, `③` measured. "—" means the client has no such entry.
The measured column records only what the 2026-12-07 runs or the archived records actually reached; anything without a
record says "not verified".

| Capability | ① Contract (Core) | ② Nekophage | ② Nekularity | ② nsgo-pilot | ③ Measured (source · result) | Layer |
|---|---|---|---|---|---|---|
| Install and version gate | `Install`, `InstallComicEntry`, `minAppVersion` | `app/sources.go`, `internal/collections` | `App/SourcesView.swift` | `app/sources.go` | `jm` 1.9.4, `copy_web_routes` 2.3.2 and `wnacg` 1.4.2 installed at 1.16.0; `picacg` 1.0.6 gates on 1.0.0 | ①②③ |
| Search options | `SearchOptions`, `DefaultOptions` | `internal/ui/filters.go` | `Core/CoreClient.swift` + search screen | default values only, no option UI | `jm` 1 group of 7; `picacg` 1 group of 4; the other two declare none | ①②③ |
| Search and paging | `Search` (page 2 uses `loadNext`) | `app/comics.go` | `App/SearchView.swift` | `app/comics.go` | `jm` 80 comics/10 pages, page 2 returns 80; `copy_web_routes` 16/1; `wnacg` 24/29, page 2 returns 24; `picacg` refuses anonymously (`Not logged in`), and the signed-in path is in vensrc run [47297549856](https://github.com/laincat/vensrc/actions/runs/47297549856): 20 comics | ①②③ |
| Category page | `CategoryPage` | `internal/ui/app.go` | `App/CategoryView.swift` | — | `jm` 6 parts; `copy_web_routes` 2; `wnacg` 5; `picacg` 1 | ①②③ |
| Category comics | `CategoryComics` | `internal/ui/app.go` | `App/CategoryView.swift` | — | `jm` 80 comics/125 pages; `copy_web_routes` 3/265; `wnacg` 20/15415; `picacg` fails anonymously inside the source (login) | ①②③ |
| Ranking | `RankingComics` | `internal/ui/app.go` | `Core/CoreClient.swift` | — | `jm` overall ranking 80/125; `copy_web_routes` daily 20; `wnacg` Day 20/1786 | ①②③ |
| Browse | `ExplorePages`, `Explore` | `internal/ui/app.go`, `cmd/explorecheck` | `App/BrowseView.swift`, `DiscoverView.swift` | — | `jm` 6 sections ×30; `copy_web_routes` 4 sections; `wnacg` 5 sections; `picacg` declares 5 pages and answers `Not logged in` anonymously | ①②③ |
| Tag press | `ClickTag` | `internal/ui/app.go` | `App/ComicDetailView.swift` | — | `wnacg` "頁數/33P" answers a search action; `jm` and `copy_web_routes` declare none and get an explicit error | ①②③ |
| Details | `Details` | `internal/ui/app.go` | `App/ComicDetailView.swift` | `app/comics.go` | `jm` 1 chapter/5 tag groups; `copy_web_routes` 7/2; `wnacg` 0 chapters/2 groups (gallery) | ①②③ |
| Chapters and page URLs | `ChapterImages` | `internal/reader`, `internal/ui` | `App/ReaderView.swift` | `app/comics.go` | `jm` 104 pages; `copy_web_routes` 6; `wnacg` 33 (empty chapter id) | ①②③ |
| Image request | `ImageRequest`, `FetchImage` | `internal/ui/app.go`, `internal/reader` | `Library/ImageLoader.swift` | `app/comics.go` | all three sources' first image arrived through their own `onImageLoad`; `jm`'s request carries an `onLoadFailed` handle and a pixel script | ①②③ |
| Image response transform | `ApplyImageResponse` | through `FetchImage` | `Library/ImageLoader.swift` | through `FetchImage` | `ccc` 1.0.2: the same image without `onResponse` is 315168 bytes of `application/octet-stream`, with it 236352 bytes decoded as JPEG 1200×2400 (differential check) | ①②③ |
| Image retry | `ImageFallback` | through `FetchImage` | `Library/ImageLoader.swift` | through `FetchImage` | not verified: `jm` declares `onLoadFailed` but this run never failed | ①② |
| Pixel script | `ModifyImage` | through `FetchImage` | `Library/ImageLoader.swift` | through `FetchImage` | `jm`, same image: without the script 80928-byte WebP, with it an 815432-byte PNG 1280×1601 (differential check) | ①②③ |
| Image download and decode | `FetchImage` / client decode | reader decodes | `Library/ImageLoader.swift` / native decode | reader decodes | `copy_web_routes` JPEG 825×1300, 417413 bytes; `wnacg` WebP 1280×1856, 119132 bytes; `ccc` JPEG 1200×2400; `jm` as above. Decoding happened in the probe with Go; no client rendering layer ran this against a real source | ①②③ |
| Settings read | `Settings` | `internal/ui/settings.go` | `Library/SourceSettings.swift` | — | `jm` 9 items (4 callbacks), `copy_web_routes` 2, `wnacg` 5, `picacg` 4 | ①②③ |
| Setting values | `LoadSourceSetting`, `SaveSourceSetting` | `internal/ui/settings.go` | `Library/SourceSettings.swift` | — | not verified: the run read declarations only and changed no value | ①② |
| Setting callback | `CallSettingCallback` | `internal/ui/settings.go` | `Library/SourceSettings.swift` | — | 2026-11-23 callback probe: `jm.refreshDomains` succeeded in 110 ms, `wnacg.refreshDomains` in 304 ms; `jm.dailyCheckIn` answered "Please login to check-in" | ①②③ |
| Account declarations | `AccountSupport` | `internal/ui/settings.go` | `App/SourceSettingsView.swift` | reads the WebView declaration only | `jm` password+logout; `picacg` password+logout; `wnacg` webview+cookies+logout; `copy_web_routes` none | ①②③ |
| Password login | `LoginAccount` | `internal/ui/settings.go` | `App/SourceSettingsView.swift` | — | not verified: no usable account, no credential submitted | ①② |
| Webview/cookie login | `AccountWebviewLogin`, `LoginWithCookies` | `internal/browser`, `settings.go` | `Platform/WebviewLoginSession.swift` | `app/login.go`, `app/login_cookies.go` | not verified with a real account; a loopback fixture checked cookie handoff (2026-11-23, 2026-12-07) | ①② |
| Logout | `LogoutAccount` | `internal/ui/settings.go` | `Core/CoreClient.swift` | — | not verified: needs a signed-in session | ①② |
| Favorites declarations | `FavoritesSupport` | `internal/ui/favorites.go` | `App/SourceFavoritesView.swift` | — | `jm` multi-folder, listable, readable; `wnacg` the same; `picacg` single folder, readable; `copy_web_routes` none | ①②③ |
| Favorites read | `FavoriteFolders`, `FavoriteComics` | `internal/ui/favorites.go` | `App/SourceFavoritesView.swift` | — | measured on `copy_manga_multi_accounts` 1.4.1 only: `favorites.loadFolders` reports 0/1 for a fixed sample account by account, 0 → 1 → 0 across the write probe, vensrc run [47858547524](https://github.com/laincat/vensrc/actions/runs/47858547524). `jm` gets no usable session on this machine or in the container (401 / `Login expired`; one run returned 1 folder and 0 comics, which is not a pass); `wnacg` still answers "member session not verified"; signed-in favorites are verified only at the source layer, and the 1.16.0 client's favorites screens still await the device round | ①②③ |
| Comment declarations | `CommentsSupported` and friends | `internal/ui/comments.go` | `App/ComicCommentsView.swift` | — | `jm` read+write; `picacg` read+write+like; `wnacg` and `copy_web_routes` declare none | ①②③ |
| Comment read | `Comments` | `internal/ui/comments.go` | `App/ComicCommentsView.swift` | — | `jm` anonymously returned 3 comments, maxPage 1 (another run was throttled with 500) | ①②③ |
| Check-in | setting callback + `isLogged` | `internal/ui/settings.go` (callback button) | `App/SourceSettingsView.swift` | — | Still unverified. `jm` is the only source in the whitelist with a check-in (`settings.dailyCheckIn.callback`). Read-only probe: `POST /login` on the default domain `www.cdnhjk.net` returns 500; the mirror `www.cdngwc.net` returns 200 but the body carries no uid, and the source decides login by `json.uid`, so login did not succeed - not a credential rejection and not a risk-control decision, only an unconfirmed session; the check-in callback then answered `auth_required` at once. Nothing was written and no check-in was recorded, so there is no check-in evidence and it is not reported as usable. Verifying it needs one manual run in a real client; the server books a check-in and it cannot be undone. Evidence: vensrc read-only run [47871615822](https://github.com/laincat/vensrc/actions/runs/47871615822), recorded in `reports/WRITE_PROBE.md` (commit `28984c4`) | ①② |

## Write paths: measured, unverified or blocked

No write path runs on this machine; account writes happen only in vensrc's one-shot write task, and only for entries that can be undone. Favorites write is measured and restored, comment write is blocked rather than awaiting authorization, and the rest states what verifying needs.

| Capability | ① Contract | ② Client | Result, reason and what verifying needs |
|---|---|---|---|
| Favorites write | `SetFavorite` | Nekophage `internal/ui/favorites.go`; Nekularity `App/ComicDetailView.swift`; nsgo-pilot none | **Measured and restored, on one source only**: `copy_manga_multi_accounts` 1.4.1, vensrc run [47858547524](https://github.com/laincat/vensrc/actions/runs/47858547524), recorded in vensrc `reports/WRITE_PROBE.md`. `favorites.loadFolders` reports a precise 0/1 account by account, so the state 0 → 1 → 0; add and remove both passed, and `read-restored` confirmed the state before the write. This does not mean every source is verified. Separately, `baozi` does have add and delete, but a write returns 200 while the favorites count stays 1 → 1 → 1 and it exposes no state query, so the result cannot be judged; that line was stopped and is not retried |
| Comment write | `SendComment` | Nekophage `internal/ui/comments.go`; Nekularity `App/ComicCommentsView.swift`; nsgo-pilot none | **Blocked, not awaiting authorization**: the interface exists (`comic.sendComment`), but neither Core nor any reviewed source in the whitelist has an interface to delete a comment, so posting cannot be undone. It is not tested and no comment is sent; vensrc's one-shot write task records it as blocked for the same reason and has removed `comic.sendComment` from its allowed write paths |
| Like | `LikeComment` | Nekophage `internal/ui/comments.go`; Nekularity `App/ComicCommentsView.swift`; nsgo-pilot none | Needs an account; like and unlike one test comment of your own |
| Check-in run | setting callback | both desktop and mobile clients have the callback button | Still unverified. `jm` is the only source in the whitelist with a check-in (`settings.dailyCheckIn.callback`). Read-only probe: `POST /login` on the default domain `www.cdnhjk.net` returns 500; the mirror `www.cdngwc.net` returns 200 but the body carries no uid, and the source decides login by `json.uid`, so login did not succeed - not a credential rejection and not a risk-control decision, only an unconfirmed session; the check-in callback then answered `auth_required` at once. Nothing was written and no check-in was recorded, so there is no check-in evidence and it is not reported as usable. Verifying it needs one manual run in a real client; the server books a check-in and it cannot be undone. Evidence: vensrc read-only run [47871615822](https://github.com/laincat/vensrc/actions/runs/47871615822), recorded in `reports/WRITE_PROBE.md` (commit `28984c4`); it is not retried and no longer listed as awaiting authorization|

**Why only one source can be measured without losing state.** A favorites write needs three things: it can be written, read back and removed. Only copy manga has all three: `ManHuaGui`'s `addOrDelFavorite` throws "removing favorites is not supported yet" when `isAdding=false`, so it can only add; `wnacg` needs a site-issued favorite id for a removal and supports browser-cookie login only, so the probe can obtain neither; `picacg` calls one address in toggle style and exposes no state query, so there is no way to confirm which state it landed in; `baozi` has both add and delete, but a write returns 200 while the favorites count stays 1 → 1 → 1 and it exposes no favorites state query, so the result cannot be judged and that line was stopped and is not retried (an interface that exists and reports success has not necessarily written anything); the other 5 sources (`qimanwu`, `age_anime`, `dm5`, `18ak`, `hot_manga`) have no reviewed build and are not in the write whitelist. Comment write is impossible everywhere: all 6 reviewed sources have `comic.sendComment`, 0 can delete a comment, and `sendComment` answers `ok` without a comment id.

## Run record from 2026-12-07

Read-only probe, host level 1.16.0, Windows. Each source got its own temporary profile; nothing was favorited, commented or
checked in. A source was run several times on the same day: site throttling interrupts some steps in one run, the table
aggregates the day, and each run's raw output is in the record directory, so one 500 is not counted as a capability failure.
Scripts came from the pinned `vensrc` batch `rolling-a24b26e55b1d1951` or the maintained copy in the repository, with SHA-256
recorded so the same bytes can be rechecked. `ccc` comes from the VeneraCat Sources collection; its SHA-256 matches the pinned
upstream commit, and its entry is in the same batch's extended index. Raw output stays in the workspace under
`local-reports/coverage-1207/` and is not committed, because it contains adult titles returned by the sources. The `picacg`
row also cites a signed-in vensrc run from 2026-12-04 whose host is VeneraX, not a 1.16.0 client; the row says so.

| Source | Version | Script SHA-256 (first 12) | Capabilities that passed | Not passed or not reached |
|---|---|---|---|---|
| `jm` (禁漫天堂) | 1.9.4 | `fc26300c3e48` | install, 9 settings, search options, account declarations, favorites declarations, comment declarations, browse 6 sections, category 6 parts, 80 category comics, 80 ranking comics, 80 search results and page 2, details, 104 chapter pages, first image 815432 B PNG 1280×1601 (80928 B WebP without the pixel script), 3 anonymous comments | favorites read (`Login expired`), `onResponse` (not declared), `onLoadFailed` (declared but never triggered), check-in and all three writes |
| `copy_web_routes` (拷贝漫画) | 2.3.2 | `7a472063e163` | install, 2 settings, browse 4 sections, category 2 parts, 3 category comics, daily ranking 20, search 16, details 7 chapters, 6 chapter pages, first image 417413 B JPEG 825×1300 | no account/favorites/comments declared; no `onResponse`/`onLoadFailed` declared |
| `wnacg` (绅士漫画) | 1.4.2 | `86df16976e3d` | install, 5 settings, browse 5 sections, category 5 parts, 20 category comics, ranking 20, search 24 and page 2, details 0 chapters/2 groups, tag press, 33 chapter pages, first image 119132 B WebP 1280×1856 | favorites read ("member session not verified"), no comments declared |
| `ccc` (CCC追漫台) | 1.0.2 | `c8db4ef9af1d` | install, 7 search option groups, 6 browse sections, 1 category part, 21 chapters, tag press, 114 chapter pages, first image decrypted by `onResponse` (236352 B, JPEG 1200×2400; 315168 B `application/octet-stream` without the hook), 6 anonymous comments | category comics returned HTML from the site (the source's own error), favorites read fails inside the source (`Cannot read properties of undefined (reading 'data')`, no account), no ranking declared |
| `picacg` (哔咔) | 1.0.6 | `a404719b7f3f` | locally anonymous: install, 4 settings, search options, account declarations, favorites declarations, comment declarations (read+write+like), 5 declared browse pages, 1 category part. The signed-in chain has separate evidence in vensrc run [47297549856](https://github.com/laincat/vensrc/actions/runs/47297549856) (2026-12-04): 20 search results, details from search, chapters from details, 310051 bytes downloaded and decoded at 1280×1870, entitlement authenticated / extended | locally anonymous: browse, category comics and search stop at `Not logged in`. That signed-in chain ran on vensrc's VeneraX, not a 1.16.0 client; the client's signed-in screens have not run it yet |

## Other archived evidence

Older records carry the level reported at the time (2026-11-23 was `1.6.3`). Those interfaces have not changed since, but the
date and the level should still be read as written.

| Date | Record | What it shows | What it does not show |
|---|---|---|---|
| 2026-12-07 | `local-reports/vensrc-1.16-level/report.md` and `run-*.log` | `jm` and `copy_web_routes` completed install, search, details, chapters and first-image decode anonymously at 1.16.0; `1.6.3` marked both `too-new`, `1.16.0` marked them `new` | the other capabilities; that run did not expand settings, category, ranking or comments |
| 2026-11-23 | Nekophage `build/probes/*.log` and `.png` | the client screens really reach search, details, chapters, favorites, comments, browse and category: with a loopback fixture, 1 favorite, 1 comment, 2 browse sections, 1 category part with 2 values | real site behaviour; a fixture source does not verify site answers |
| 2026-11-23 | Nekophage `build/probes/callbacks.log` | the real-source setting callback path works: `jm`, `wnacg`, `copy_manga` and others have successful calls; `jm.dailyCheckIn` returns the source's own error when signed out | a successful check-in after signing in; any write authorization |
| 2026-12-07 | vensrc one-shot writes: favorites run [47858547524](https://github.com/laincat/vensrc/actions/runs/47858547524), check-in run [47860327769](https://github.com/laincat/vensrc/actions/runs/47860327769), read-only login probe [47871615822](https://github.com/laincat/vensrc/actions/runs/47871615822) and `reports/WRITE_PROBE.md` | favorites went 0 → 1 → 0 on `copy_manga_multi_accounts` and returned to the state before the write; no check-in was written (500 from the default domain, 200 without a uid from the mirror, so the session cannot be confirmed, and the callback answered `auth_required`); no comment was sent | it does not verify every source; the artifact is kept 30 days, so cite `reports/WRITE_PROBE.md` for the long term |
| 2026-12-07 | nsgo-pilot `reports/ui/` | search, details, reading, login and image decode screens against a loopback source | real sources; the report itself says installing online sources was not measured on that machine |
| 2026-12-07 | Nekularity `docs/UNVERIFIED.md` | the same Core's desktop path can be cited; a real-source run on iOS has not been done | iOS devices and real accounts |

## How to recheck

Core contract:

```sh
go vet ./... && go test -count=1 ./... && sh scripts/check-docs.sh
```

The probe is a throwaway program under Nekophage `build/xprobe-116` (`build/` is gitignored and not committed). It opens Core
through Nekophage's own host wiring, installs a subscription entry at the client's level, then calls the read-only interfaces
one by one. Re-running it means pointing `surface` at the same script and entry; the script's SHA-256 must match the table
above, otherwise the site may be unchanged while the bytes are not.

## Still unverified, and what needs a decision

- Favorites write is measured and restored; favorites read passed only on the same source (`copy_manga_multi_accounts`), alongside that write probe's `loadFolders`. Check-in is still unverified: the read-only probe got 500 from the default domain and 200 without a uid from the mirror, so the session cannot be confirmed and the callback answered `auth_required` with nothing written, so there is no check-in evidence and no usable result; this is a login failure, not a risk-control decision. It is not retried and is no longer listed as awaiting authorization, and verifying it needs one manual run in a real client. This machine no longer runs credential paths, and comment write is blocked rather than pending, for the reason in the table above.
- `onLoadFailed`: `jm` declares it but nothing failed in these runs, so only offline contract tests cover it. `onResponse` is
  now covered by the `ccc` differential check.
- Browse cursor paging and multi-page browses: `jm`, `copy_web_routes`, `wnacg` and `ccc` all returned `maxPage 0` with no
  cursor, so they were not measured.
- Client rendering: image decode happened inside the probe; Nekophage, Nekularity and nsgo-pilot did not each re-run their own
  rendering layer against a real source's first image.
- `picacg` signed-in evidence exists only from vensrc's VeneraX run; a signed-in run inside a 1.16.0 client is fixed as
  "deferred to the device round" — the login chain is already verified at the source layer, so no credential is injected into
  a client for it; it will run on a phone that is already signed in.
- No new decisions are open: `onResponse` is measured, the `picacg` client-side signed-in run waits for the device round,
  favorites write is measured and restored, favorites read passed on one source only, check-in needs one manual run in a real
  client, and comment write stays blocked.

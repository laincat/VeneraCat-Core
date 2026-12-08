# Source API levels: 1.16.0 and 1.17.0

English | [简体中文](SOURCE-API-LEVELS.md)

All three clients now report source API level `1.17.0`. This page answers one question: **what 1.17.0 has
that 1.16.0 does not, and on what evidence.** The capability-by-capability table lives in the
[1.16.0 source API coverage](SOURCE-API-COVERAGE.en.md); this page records only the difference between two levels.

## What the level is

The level is the application version a client hands to Core (`gohost.Options.AppVersion`). A source's
`minAppVersion` is compared with it, and the source reads the same number through `APP.version`. Core holds
no comic source level constant: the number is the client's declaration, so "supports 1.17.0" is always a
client's sentence, and Core's job is to keep that sentence checkable.

## The difference

In short: **1.17.0 adds no callable interface for sources.** The evidence comes from Venera-Next, the target
host of these three `photo_deck` sources and the party that defines the runtime they run in:

| Check | Result |
|---|---|
| The source runtime, `assets/init.js` | byte-identical at v1.16.0 and v1.17.0, `sha256 39819cff9a145979e1b7213893dbb5b3dec96adf`, 39102 bytes |
| The newest annotation inside it | `@since 1.5.0`; the values present are 1.0.5, 1.2.0, 1.2.1, 1.2.5, 1.3.4 and 1.5.0, with no 1.16.x or 1.17.x |
| The 144 files v1.17.0 changes | no JS runtime, no data model (`models.dart`) and no host call table; the changes are reader, sync, distribution and source-management UI |
| The host side, `js_engine.dart` | adds request scoping (a request in flight is cancelled when its page ends; reads retry inside the scope) and a data write that is published only once whole — neither adds an interface |

Two differences a source can observe, neither of them an interface:

- `APP.version` reads `1.17.0+228` instead of `1.16.0+225`, so a source can branch on it; the three `photo_deck` sources do not;
- a request in flight is cancelled with the page, and `saveData` publishes only after a complete write.

The source guide rewritten in the same release writes down three rules that already held, and the 1.17.0
reader relies on them, so a client has to keep them too:

- chapter key order is reading order, and the host must not re-sort it;
- chapter ids stay stable across history, downloads and follow-updates;
- a comic without chapters uses `chapters: null`, and `loadEp` receives an empty chapter id.

One sentence: **the 1.17.0 surface equals the 1.16.0 surface**; the number changed a declaration and its
documentation, not the interface.

## How to re-check

These commands depend on no third-party mirror and read only the public repository:

```sh
gh api "repos/CyrilPeng/Venera-Next/contents/assets/init.js?ref=v1.16.0" --jq .sha
gh api "repos/CyrilPeng/Venera-Next/contents/assets/init.js?ref=v1.17.0" --jq .sha
gh api "repos/CyrilPeng/Venera-Next/compare/v1.16.0...v1.17.0" --jq '.files[].filename'
gh api "repos/CyrilPeng/Venera-Next/contents/assets/init.js?ref=v1.17.0" --jq .content \
  | base64 -d | grep -o '@since [0-9.]*' | sort -u
```

The check is complete when both `sha` values match, the file list carries neither the runtime nor the model,
and the largest `@since` is still `1.5.0`.

## The Core side

The number needs no Core interface change, but the three rules it promises have to line up with what Core
does:

| Rule | Where Core keeps it |
|---|---|
| Chapter order is reading order | `gohost.parseDetails` decodes chapters with `objectFields` in document order and expands groups; `Details.Chapters` says it keeps the source's order |
| Chapter ids stay stable | the id is the key the source returned, taken as it is — no index, no title re-sort; downloads and history key by id |
| A comic without chapters passes an empty one | `ChapterImages` hands `null` to `comic.loadEp` when the chapter id is empty |

Each client ran the sources that declare `1.17.0` through install, search, details, chapters, a first image
download and decode; the evidence sits in each repository's commit and in the records the
[verification guide](VERIFICATION.en.md) asks for.

## Boundaries

- This page says "there is no interface difference between the levels". It does not say "a client is fully
  compatible with 1.17.0": a client declares a level, and what it can prove is the sources and paths it ran.
- Which sources each client verified, and what it did not, lives in that client's repository; Core does not
  vouch for a client here.
- If a future release really adds an interface, the `@since` values and the `init.js` diff will show it first;
  the coverage table gets the new rows then.

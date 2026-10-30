# CoreSmoke

English | [简体中文](README.md)

Links `build/VeneraCatCore.xcframework` (built by `scripts/mac-verify.sh`) and calls Core from Swift: it installs a comic source, runs a search through a fake host, checks exact BigInt storage, MD5 and error handling, and measures per-source install time.

```sh
cd apple/CoreSmoke
swift test                       # macOS slice
xcodebuild test -scheme CoreSmoke \
  -destination 'platform=iOS Simulator,name=iPhone 17'   # iOS simulator slice
```

The Swift names (`MobileHostProtocol`, `MobileNew`, method labels) follow the Objective-C header gobind generated on Windows; the first macOS build confirms them. If the compiler reports a different spelling, follow the generated `VeneraCatCore.framework/Headers/Mobile.objc.h`.

# CoreSmoke

Links `build/VeneraCatCore.xcframework` (made by `scripts/mac-verify.sh`) and
calls Core from Swift: installs a comic source, runs a search through a fake
host, checks exact BigInt storage, MD5, error handling and per-source install
time.

The Swift names (`MobileHostProtocol`, `MobileNew`, method labels) follow the
Objective-C header that gobind generated on Windows; the first macOS build
confirms them. If the compiler reports a different spelling, follow the
generated `VeneraCatCore.framework/Headers/Mobile.objc.h`.

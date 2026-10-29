#!/bin/sh
# Build and measure the Apple framework on macOS (needs Xcode).
#
#   ./scripts/build-apple.sh            # xcframework into build/
#   ./scripts/build-apple.sh --check    # also run the Go tests first
#
# Output: build/VeneraCatCore.xcframework and a size report.
set -eu
cd "$(dirname "$0")/.."

if [ "${1:-}" = "--check" ]; then
	gofmt -l . | (! grep .)
	go vet ./...
	go test -race ./...
fi

command -v xcodebuild >/dev/null || { echo "Xcode is required" >&2; exit 1; }
export PATH="$PATH:$(go env GOPATH)/bin"
if ! command -v gomobile >/dev/null; then
	go install golang.org/x/mobile/cmd/gomobile@latest
	go install golang.org/x/mobile/cmd/gobind@latest
fi
gomobile init

mkdir -p build
rm -rf build/VeneraCatCore.xcframework
gomobile bind -v -trimpath -ldflags="-s -w" \
	-target=ios,iossimulator,macos -iosversion=16 \
	-o build/VeneraCatCore.xcframework ./mobile

echo "== sizes"
du -sh build/VeneraCatCore.xcframework
for slice in build/VeneraCatCore.xcframework/*/; do
	bin=$(find "$slice" -type f -name VeneraCatCore | head -1)
	[ -n "$bin" ] && printf '%-60s %s\n' "$slice" "$(du -h "$bin" | cut -f1)"
done

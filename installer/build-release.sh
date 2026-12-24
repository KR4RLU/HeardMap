#!/bin/sh
# Builds the files for a GitHub release into dist/release:
#   HeardMap-<version>-macOS.zip            (Apple silicon and Intel)
#   HeardMap-<version>-windows-amd64.zip    HeardMap-<version>-windows-arm64.zip
#   HeardMap-<version>-linux-amd64.tar.gz   HeardMap-<version>-linux-arm64.tar.gz
#   SHA256SUMS.txt
# The macOS zip needs a Mac (lipo, codesign, ditto). Run from the repository folder.
set -e
cd "$(dirname "$0")/.."
V=$(sed -n 's/.*appVersion = "\([0-9.]*\)".*/\1/p' main.go)
R=dist/release
rm -rf "$R" && mkdir -p "$R/work"
if [ "$(uname)" = Darwin ]; then
	sh installer/macos/build-app.sh
	ditto -c -k --norsrc --noextattr --noqtn --keepParent dist/HeardMap.app "$R/HeardMap-$V-macOS.zip"
fi
for t in windows/amd64 windows/arm64 linux/amd64 linux/arm64; do
	os=${t%/*} arch=${t#*/}
	w="$R/work/HeardMap-$V-$os-$arch"
	mkdir -p "$w"
	ext= flags="-s -w"
	if [ "$os" = windows ]; then ext=.exe flags="-s -w -H=windowsgui"; fi # no console window
	GOOS=$os GOARCH=$arch CGO_ENABLED=0 go build -trimpath -ldflags "$flags" -o "$w/HeardMap$ext" .
	cp README.md LICENSE "$w/"
done
cd "$R/work"
for d in HeardMap-$V-windows-*; do zip -qr "../$d.zip" "$d"; done
for d in HeardMap-$V-linux-*; do COPYFILE_DISABLE=1 tar -czf "../$d.tar.gz" "$d"; done
cd .. && rm -rf work
shasum -a 256 HeardMap-* > SHA256SUMS.txt
ls -l

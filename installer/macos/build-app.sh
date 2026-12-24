#!/bin/sh
# Builds dist/HeardMap.app for macOS (Apple silicon and Intel).
# Run from the repository folder: sh installer/macos/build-app.sh
set -e
cd "$(dirname "$0")/../.."
VERSION=$(sed -n 's/.*appVersion = "\([0-9.]*\)".*/\1/p' main.go)
APP=dist/HeardMap.app
rm -rf "$APP" dist/icon.iconset
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources" dist/icon.iconset
GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o dist/hm-arm64 .
GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o dist/hm-amd64 .
lipo -create -output "$APP/Contents/MacOS/HeardMap" dist/hm-arm64 dist/hm-amd64
rm dist/hm-arm64 dist/hm-amd64
for s in 16 32 128 256 512; do
	sips -s format png -z $s $s installer/macos/icon-1024.png --out dist/icon.iconset/icon_${s}x${s}.png >/dev/null
	d=$((s * 2))
	sips -s format png -z $d $d installer/macos/icon-1024.png --out dist/icon.iconset/icon_${s}x${s}@2x.png >/dev/null
done
iconutil -c icns dist/icon.iconset -o "$APP/Contents/Resources/HeardMap.icns"
rm -rf dist/icon.iconset
cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleName</key><string>HeardMap</string>
	<key>CFBundleDisplayName</key><string>HeardMap</string>
	<key>CFBundleIdentifier</key><string>io.github.kr4rlu.heardmap</string>
	<key>CFBundleVersion</key><string>$VERSION</string>
	<key>CFBundleShortVersionString</key><string>$VERSION</string>
	<key>CFBundleExecutable</key><string>HeardMap</string>
	<key>CFBundleIconFile</key><string>HeardMap</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>LSMinimumSystemVersion</key><string>11.0</string>
	<key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
PLIST
xattr -cr "$APP"
codesign --force --deep --sign - "$APP"
echo "Built $APP ($VERSION)"

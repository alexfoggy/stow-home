#!/bin/bash
set -euo pipefail
trap 'echo "Mac packaging failed on line $LINENO" >&2' ERR
export MACOSX_DEPLOYMENT_TARGET=13.0
version=${1:-0.1.0}
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]
tmp=$(mktemp -d)
app="$tmp/disk/STOW Home.app"
contents="$app/Contents"
mkdir -p "$contents/MacOS" "$contents/Resources" "$tmp/icon.iconset" dist
for arch in arm64 amd64; do
  echo "Building $arch"
  GOARCH="$arch" CGO_ENABLED=1 go build -mod=readonly -tags ts_omit_logtail -trimpath -ldflags="-s -w" -o "$tmp/$arch" .
done
lipo -create "$tmp/arm64" "$tmp/amd64" -output "$contents/MacOS/STOWHome"
for size in 16 32 128 256 512; do
  sips -z "$size" "$size" build/icon.png --out "$tmp/icon.iconset/icon_${size}x$size.png" >/dev/null
  sips -z "$((size*2))" "$((size*2))" build/icon.png --out "$tmp/icon.iconset/icon_${size}x$size@2x.png" >/dev/null
done
iconutil -c icns "$tmp/icon.iconset" -o "$contents/Resources/icon.icns"
cat > "$contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleName</key><string>STOW Home</string>
<key>CFBundleIdentifier</key><string>com.stowfolder.home</string>
<key>CFBundleExecutable</key><string>STOWHome</string>
<key>CFBundleIconFile</key><string>icon</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleVersion</key><string>$version</string>
<key>CFBundleShortVersionString</key><string>$version</string>
<key>LSMinimumSystemVersion</key><string>13.0</string>
<key>LSUIElement</key><true/>
</dict></plist>
PLIST
python3 build/notices.py
cp -X LICENSE dist/Notices.txt "$contents/Resources/"
codesign --force --sign - "$app"
codesign --verify --deep --strict "$app"
for arch in arm64 x86_64; do
  lipo "$contents/MacOS/STOWHome" -verify_arch "$arch"
  minimum=$(otool -arch "$arch" -l "$contents/MacOS/STOWHome" | awk '/ minos /{print $2}')
  echo "Minimum macOS for $arch: $minimum"
  [[ "$minimum" == 13.0* ]]
done
ln -s /Applications "$tmp/disk/Applications"
# Disk arbitration can briefly hold a new image on a hosted Mac.
for delay in 0 3 10; do
  sleep "$delay"
  if hdiutil create -ov -fs HFS+ -volname 'STOW Home' -srcfolder "$tmp/disk" -format UDZO "$tmp/STOW-Home-macOS.dmg" &&
     hdiutil verify "$tmp/STOW-Home-macOS.dmg"; then
    break
  fi
  if [[ "$delay" == 10 ]]; then exit 1; fi
done
cp "$tmp/STOW-Home-macOS.dmg" dist/

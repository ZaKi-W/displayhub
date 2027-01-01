#!/usr/bin/env bash
# Build DisplayHub.app (LSUIElement menu bar app) on macOS.
set -euo pipefail

cd "$(dirname "$0")/.."
OUT=build/DisplayHub.app
BIN=build/DisplayHub

go build -trimpath -ldflags "-s -w" -o "$BIN" .
mkdir -p "$OUT/Contents/MacOS"
cp "$BIN" "$OUT/Contents/MacOS/DisplayHub"
cp internal/app/assets/icon.png "$OUT/Contents/Resources/icon.png" 2>/dev/null || true

cat > "$OUT/Contents/Info.plist" <<'EOF'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key><string>DisplayHub</string>
  <key>CFBundleDisplayName</key><string>DisplayHub</string>
  <key>CFBundleIdentifier</key><string>com.displayhub.app</string>
  <key>CFBundleExecutable</key><string>DisplayHub</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>0.1.0</string>
  <key>LSUIElement</key><true/>
  <key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
EOF

echo "built $OUT"

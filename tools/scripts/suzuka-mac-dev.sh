#!/bin/bash
# Local macOS dev bundle. Requires bin/server.mjs and the dev Go backend.
set -eu
cd "$(dirname "$0")/../../apps/desktop"
out=build/suzuka-dev
app="$out/Suzuka.app"
test -x "$out/alma-server"
test -f ../../bin/server.mjs
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
cp ../../assets/app-icons/alma.icns "$app/Contents/Resources/Suzuka.icns"
ln -sfn "$(node -p process.execPath)" "$out/node"
go build -tags suzuka_dev -ldflags '-X github.com/egoist/mygo.packageIdentifier=dev.midou.suzuka -X github.com/egoist/mygo.packageName=Suzuka' -o "$app/Contents/MacOS/Suzuka" .
cat > "$app/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>dev.midou.suzuka</string>
<key>CFBundleExecutable</key><string>Suzuka</string>
<key>CFBundleName</key><string>Suzuka</string>
<key>CFBundleIconFile</key><string>Suzuka.icns</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleVersion</key><string>1</string>
<key>NSMicrophoneUsageDescription</key><string>Suzuka uses the microphone for dictation.</string>
</dict></plist>
PLIST
codesign --force --sign - "$app"
cat > "$out/Suzuka.command" <<'CMD'
#!/bin/bash
exec open "$(dirname "$0")/Suzuka.app"
CMD
chmod +x "$out/Suzuka.command"

#!/usr/bin/env bash
set -e

FYNE_CROSS="$HOME/go/bin/fyne-cross"

echo "==> Building macOS ARM64 (M1/M2/M3)..."
"$FYNE_CROSS" darwin -arch arm64 -macosx-sdk-path bundled -image fyneio/fyne-cross-images:darwin

echo "==> Building macOS AMD64 (Intel)..."
"$FYNE_CROSS" darwin -arch amd64 -macosx-sdk-path bundled -image fyneio/fyne-cross-images:darwin

echo ""
echo "Done! Output:"
ls -lh fyne-cross/dist/darwin-arm64/ fyne-cross/dist/darwin-amd64/

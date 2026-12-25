#!/bin/bash
set -eu
cd "$(dirname "$0")"
mode=${1:-package}
app="bin/Notadin.app"
case "$mode" in
  dev|run) app="bin/NotadinDev.app" ;;
  build|package|test) ;;
  *) echo "Usage: $0 [dev|run|build|package|test]" >&2; exit 2 ;;
esac
exe="$app/Contents/MacOS/Notadin"
if [[ $mode == run ]]; then
  # Wails sets a Vite URL, but this project embeds its frontend.
  unset FRONTEND_DEVSERVER_URL
  exec "$exe"
fi
prefix=$(brew --prefix)
export MACOSX_DEPLOYMENT_TARGET=26.0
export CGO_CFLAGS="-I$prefix/include -Wno-deprecated-declarations"
export CGO_LDFLAGS=""
for lib in tesseract leptonica png16 jpeg openjp2 gif tiff webpmux webp sharpyuv zstd lzma; do
 export CGO_LDFLAGS="$CGO_LDFLAGS $prefix/lib/lib$lib.a"
done
export TESSDATA_PREFIX="$prefix/share/tessdata"
if [[ $mode == test ]]; then go test -ldflags="-extldflags=-mmacosx-version-min=26.0" ./...; exit; fi
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources/tessdata"
cp "$TESSDATA_PREFIX"/{ind.traineddata,eng.traineddata,LICENSE} "$app/Contents/Resources/tessdata/"
cp assets/Notadin.icns "$app/Contents/Resources/"
cp Info.plist "$app/Contents/"
if [[ $mode == dev ]]; then
  plutil -replace CFBundleIdentifier -string id.notadin.desktop.dev "$app/Contents/Info.plist"
  go build -ldflags="-X main.dataFolder=NotadinDev -extldflags=-mmacosx-version-min=26.0" -o "$exe" .
  exit
fi
licenses="$app/Contents/Resources/Licenses"
mkdir -p "$licenses"
for lib in tesseract leptonica libpng jpeg-turbo openjpeg giflib libtiff webp zstd xz; do
 for license in "$prefix/opt/$lib"/{LICENSE*,COPYING*,README.md}; do
   if [[ -f "$license" ]]; then cp "$license" "$licenses/$lib-$(basename "$license")"; fi
 done
done
go build -tags production -ldflags="-s -w -extldflags=-mmacosx-version-min=26.0" -o "$exe" .
if otool -L "$exe" | grep -E 'homebrew|/usr/local'; then exit 1; fi
codesign --force -s - "$app"
codesign --verify --deep --strict "$app"
if [[ $mode == package ]]; then
  ditto -c -k --keepParent "$app" bin/Notadin.zip
fi

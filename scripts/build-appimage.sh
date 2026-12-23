#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN_PATH="${BIN_PATH:-$ROOT_DIR/bin/mrw-overlay-poe2}"
OUT_PATH="${OUT_PATH:-$ROOT_DIR/bin/mrw-overlay-poe2-linux-x86_64.AppImage}"
BUNDLE_LUAJIT="${BUNDLE_LUAJIT:-1}"
BUNDLE_TESSERACT="${BUNDLE_TESSERACT:-1}"
APPIMAGETOOL="${APPIMAGETOOL:-}"

if [ ! -x "$BIN_PATH" ]; then
  echo "Error: executable not found at $BIN_PATH" >&2
  echo "Build it first with: go build -o bin/mrw-overlay-poe2 ." >&2
  exit 1
fi

APPDIR="$(mktemp -d)"
chmod 0755 "$APPDIR"
trap 'rm -rf "$APPDIR"' EXIT

mkdir -p "$APPDIR/usr/bin" "$APPDIR/usr/lib" "$APPDIR/usr/share/icons/hicolor/256x256/apps"
cp -f "$BIN_PATH" "$APPDIR/usr/bin/mrw-overlay-poe2"
chmod 0755 "$APPDIR/usr/bin/mrw-overlay-poe2"

ICON_SRC="$ROOT_DIR/internal/assets/tray.png"
if [ -f "$ICON_SRC" ]; then
  cp -f "$ICON_SRC" "$APPDIR/mrw-overlay-poe2.png"
  cp -f "$ICON_SRC" "$APPDIR/.DirIcon"
  cp -f "$ICON_SRC" "$APPDIR/usr/share/icons/hicolor/256x256/apps/mrw-overlay-poe2.png"
fi

cat > "$APPDIR/mrw-overlay-poe2.desktop" <<'EOF'
[Desktop Entry]
Name=MrW Overlay for POE 2
Comment=Path of Exile 2 loot filter, price check, and build overlay
Exec=mrw-overlay-poe2 --show
Icon=mrw-overlay-poe2
Terminal=false
Type=Application
Categories=Game;
Keywords=poe2;path of exile 2;overlay;filter;trade;
StartupWMClass=mrw-overlay-poe2
EOF

if [ "$BUNDLE_LUAJIT" = "1" ]; then
  LUAJIT_SO=""
  if command -v ldconfig >/dev/null 2>&1; then
    LUAJIT_SO="$(ldconfig -p | awk '/libluajit-5\.1\.so\.2/{print $NF; exit}' || true)"
  fi
  for candidate in "$LUAJIT_SO" /usr/lib/x86_64-linux-gnu/libluajit-5.1.so.2 /usr/lib64/libluajit-5.1.so.2 /usr/lib/libluajit-5.1.so.2; do
    if [ -n "$candidate" ] && [ -f "$candidate" ]; then
      cp -L "$candidate" "$APPDIR/usr/lib/libluajit-5.1.so.2"
      chmod 0755 "$APPDIR/usr/lib/libluajit-5.1.so.2"
      break
    fi
  done
fi

if [ "$BUNDLE_TESSERACT" = "1" ] && command -v tesseract >/dev/null 2>&1; then
  TESS_BIN="$(command -v tesseract)"
  mkdir -p "$APPDIR/usr/lib/tesseract" "$APPDIR/usr/share/tessdata"
  cp -L "$TESS_BIN" "$APPDIR/usr/lib/tesseract/tesseract"
  chmod 0755 "$APPDIR/usr/lib/tesseract/tesseract"

  # Isolate Tesseract's shared libraries so they do not shadow host GTK4/WebKitGTK.
  while IFS= read -r libpath; do
    [ -f "$libpath" ] || continue
    cp -L "$libpath" "$APPDIR/usr/lib/tesseract/$(basename "$libpath")"
  done < <(ldd "$TESS_BIN" | awk '/lib(tesseract|leptonica|lept)\.so/ && $3 ~ /^\// {print $3}')

  for td in /usr/share/tessdata/eng.traineddata /usr/share/tesseract-ocr/*/tessdata/eng.traineddata /usr/share/tesseract/tessdata/eng.traineddata; do
    if [ -f "$td" ]; then
      cp -L "$td" "$APPDIR/usr/share/tessdata/eng.traineddata"
      break
    fi
  done

  cat > "$APPDIR/usr/bin/tesseract" <<'EOF'
#!/usr/bin/env bash
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
export LD_LIBRARY_PATH="$HERE/usr/lib/tesseract${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
if [ -d "$HERE/usr/share/tessdata" ]; then
  export TESSDATA_PREFIX="$HERE/usr/share/tessdata"
fi
exec "$HERE/usr/lib/tesseract/tesseract" "$@"
EOF
  chmod 0755 "$APPDIR/usr/bin/tesseract"
fi

cat > "$APPDIR/AppRun" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export PATH="$HERE/usr/bin${PATH:+:$PATH}"
export LD_LIBRARY_PATH="$HERE/usr/lib${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
if [ -d "$HERE/usr/share/tessdata" ]; then
  export TESSDATA_PREFIX="$HERE/usr/share/tessdata"
fi
exec "$HERE/usr/bin/mrw-overlay-poe2" "$@"
EOF
chmod 0755 "$APPDIR/AppRun"

if [ -z "$APPIMAGETOOL" ]; then
  if command -v appimagetool >/dev/null 2>&1; then
    APPIMAGETOOL="$(command -v appimagetool)"
  else
    APPIMAGETOOL="/tmp/appimagetool-x86_64.AppImage"
    if [ ! -x "$APPIMAGETOOL" ]; then
      echo "Downloading appimagetool to $APPIMAGETOOL..."
      curl -fsSL -o "$APPIMAGETOOL" \
        "https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-x86_64.AppImage"
      chmod 0755 "$APPIMAGETOOL"
    fi
  fi
fi

mkdir -p "$(dirname "$OUT_PATH")"
ARCH=x86_64 "$APPIMAGETOOL" --appimage-extract-and-run "$APPDIR" "$OUT_PATH"
chmod 0755 "$OUT_PATH"
echo "AppImage created: $OUT_PATH"

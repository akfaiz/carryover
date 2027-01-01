#!/usr/bin/env bash
# Builds carryover-linux-amd64.AppImage from a Linux build of Carryover.
# Linux only (appimagetool); on Windows run it in WSL or on the Steam Deck.
#
#   packaging/linux/make-appimage.sh [path/to/carryover]
#
# The binary defaults to a plain Linux build
# (dist/linux/carryover). The AppImage is written to
# dist/carryover-linux-amd64.AppImage (override with OUT=...).
#
# Needs appimagetool on PATH:
#   https://github.com/AppImage/appimagetool/releases
# Without FUSE (e.g. in a container) run with APPIMAGE_EXTRACT_AND_RUN=1.
#
# RUNTIME_FILE=... is the AppImage runtime to start the file with
# (https://github.com/AppImage/type2-runtime/releases). Without it appimagetool
# downloads the newest one. The Dockerfile sets a pinned one.
#
# UPDATE_INFO=... embeds update information so AppImageUpdate / Gear Lever can
# update the AppImage in place, and writes <out>.zsync next to it (needs
# zsyncmake, from the zsync package). The release workflow sets it.
set -euo pipefail

cd "$(dirname "$0")/../.."
bin="${1:-dist/linux/carryover}"
out="${OUT:-dist/carryover-linux-amd64.AppImage}"

[ -f "$bin" ] || { echo "binary not found: $bin (build it first, see README)" >&2; exit 1; }
command -v appimagetool >/dev/null || { echo "appimagetool not found on PATH (see the header of this script)" >&2; exit 1; }

appdir="$(mktemp -d)/Carryover.AppDir"
trap 'rm -rf "$(dirname "$appdir")"' EXIT

mkdir -p "$appdir/usr/bin"
install -m755 "$bin" "$appdir/usr/bin/carryover"
# The desktop file is named after the AppStream ID: appimagetool only picks up
# usr/share/metainfo/<desktop file name>.appdata.xml.
install -Dm644 packaging/linux/com.akfaiz.carryover.desktop "$appdir/usr/share/applications/com.akfaiz.carryover.desktop"
ln -s usr/share/applications/com.akfaiz.carryover.desktop "$appdir/com.akfaiz.carryover.desktop"
install -m644 ui/assets/appicon.png "$appdir/carryover.png"
install -Dm644 ui/assets/appicon.svg "$appdir/usr/share/icons/hicolor/scalable/apps/carryover.svg"
install -Dm644 packaging/linux/com.akfaiz.carryover.appdata.xml   "$appdir/usr/share/metainfo/com.akfaiz.carryover.appdata.xml"
ln -s carryover.png "$appdir/.DirIcon"
ln -s usr/bin/carryover "$appdir/AppRun"

update=()
if [ -n "${UPDATE_INFO:-}" ]; then
  command -v zsyncmake >/dev/null || { echo "UPDATE_INFO is set but zsyncmake is not on PATH (install zsync)" >&2; exit 1; }
  update=(-u "$UPDATE_INFO")
fi

runtime=()
if [ -n "${RUNTIME_FILE:-}" ]; then
  [ -f "$RUNTIME_FILE" ] || { echo "runtime not found: $RUNTIME_FILE" >&2; exit 1; }
  runtime=(--runtime-file "$(realpath "$RUNTIME_FILE")") # appimagetool runs in another directory
fi

mkdir -p "$(dirname "$out")"
# appimagetool writes the .zsync file into the current directory.
(cd "$(dirname "$out")" && ARCH=x86_64 appimagetool "${runtime[@]}" "${update[@]}" "$appdir" "$(basename "$out")")
echo "wrote $out"

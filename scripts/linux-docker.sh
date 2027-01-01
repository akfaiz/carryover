#!/usr/bin/env bash
# Build and run the Linux version of Carryover in Docker on Linux or macOS.
# Counterpart of linux-docker.ps1 (Windows).
#
#   scripts/linux-docker.sh build          # build the image
#   scripts/linux-docker.sh run [args]     # open the GUI (builds first if needed); args go to carryover
#   scripts/linux-docker.sh shell          # bash inside the image
#   scripts/linux-docker.sh export         # copy the Linux binary to dist/linux/carryover
#   scripts/linux-docker.sh appimage       # build dist/carryover-linux-amd64.AppImage
#
# GUI display:
#   Linux: uses your X11/XWayland session (DISPLAY). Access is granted with `xhost` if it is installed.
#   macOS: install XQuartz, enable "Allow connections from network clients" in its Security
#          settings, restart it, then run this script.
# Data lives in .docker-data/ (git-ignored), never in your real Carryover config.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
image=carryover-linux
data="$root/.docker-data"
dockerfile="$root/packaging/linux/Dockerfile"
cmd="${1:-run}"
[ $# -gt 0 ] && shift

build_image() { docker build -f "$dockerfile" -t "$image" "$root"; }
ensure_image() { docker image inspect "$image" >/dev/null 2>&1 || build_image; }

# Fills run_args with the docker run flags that connect the container to the host display.
display_args() {
    mkdir -p "$data"
    run_args=(--rm -it -v "$data:/data" -e LIBGL_ALWAYS_SOFTWARE=1)
    if [ "$(uname -s)" = Darwin ]; then
        command -v xhost >/dev/null || { echo "XQuartz not found (brew install --cask xquartz)" >&2; exit 1; }
        open -a XQuartz
        xhost +localhost >/dev/null
        run_args+=(-e DISPLAY=host.docker.internal:0)
    else
        [ -n "${DISPLAY:-}" ] || { echo "DISPLAY is not set: start an X11 or XWayland session" >&2; exit 1; }
        command -v xhost >/dev/null && xhost +local:docker >/dev/null
        run_args+=(-e "DISPLAY=$DISPLAY" -v /tmp/.X11-unix:/tmp/.X11-unix)
    fi
}

case "$cmd" in
    build) build_image ;;
    run)
        ensure_image
        display_args
        docker run "${run_args[@]}" "$image" "$@"
        ;;
    shell)
        ensure_image
        display_args
        docker run "${run_args[@]}" --entrypoint bash "$image"
        ;;
    export)
        # Always amd64 (Steam Deck), even on Apple Silicon, so not the host-arch run image.
        mkdir -p "$root/dist/linux"
        docker build -f "$dockerfile" --platform linux/amd64 --target binary-out --output "type=local,dest=$root/dist/linux" "$root"
        echo "wrote $root/dist/linux/carryover"
        ;;
    appimage)
        # Always amd64 (Steam Deck): appimagetool is x86-64 only, so an arm64 build on Apple Silicon fails.
        docker build -f "$dockerfile" --platform linux/amd64 --target appimage-out --output "type=local,dest=$root/dist" "$root"
        chmod +x "$root/dist/carryover-linux-amd64.AppImage"
        echo "wrote $root/dist/carryover-linux-amd64.AppImage"
        ;;
    *)
        echo "usage: $0 {build|run|shell|export|appimage}" >&2
        exit 2
        ;;
esac

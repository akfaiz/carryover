# syntax=docker/dockerfile:1
#
# Builds the Linux (Steam Deck / desktop Linux) version of Carryover and
# packages it into an image that can display its window on a Windows host
# through WSLg. Use scripts/linux-docker.ps1 (or .sh) rather than calling this
# directly. The build context is the repository root, so by hand it is
#   docker build -f packaging/linux/Dockerfile .
# What stays out of the context is in Dockerfile.dockerignore, beside this file.

FROM golang:1.27-trixie AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/carryover .

# The AppImage tools, in a stage of their own: it doesn't depend on the sources,
# so the packages and appimagetool are installed once and stay cached when the
# code changes (they used to be reinstalled after every `COPY . .`).
FROM debian:trixie-slim AS appimage-tools
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates file desktop-file-utils zsync appstream \
    && rm -rf /var/lib/apt/lists/*
# Both downloads are pinned by SHA-256, so change a URL and its checksum together.
# The runtime is the start of every AppImage, which mounts and runs the rest.
# Without one given, appimagetool downloads whatever is newest while it builds.
ADD --checksum=sha256:ed4ce84f0d9caff66f50bcca6ff6f35aae54ce8135408b3fa33abfc3cb384eb0 --chmod=755 \
    https://github.com/AppImage/appimagetool/releases/download/1.9.1/appimagetool-x86_64.AppImage /usr/local/bin/appimagetool
ADD --checksum=sha256:2fca8b443c92510f1483a883f60061ad09b46b978b2631c807cd873a47ec260d \
    https://github.com/AppImage/type2-runtime/releases/download/20251108/runtime-x86_64 /usr/local/lib/appimage-runtime
ENV RUNTIME_FILE=/usr/local/lib/appimage-runtime
RUN dd if=/dev/zero of=/usr/local/bin/appimagetool bs=1 count=3 seek=8 conv=notrunc
# The dd above zeroes the AppImage magic ("AI\x02", ELF header bytes 8-10): QEMU's binfmt
# handler rejects non-zero padding, so appimagetool fails with "Exec format error" when this
# builds under emulation (arm64 host). Harmless on a native x86-64 host.
# No FUSE inside a build container: let appimagetool unpack itself.
ENV APPIMAGE_EXTRACT_AND_RUN=1

# AppImage packaging (see make-appimage.sh beside this file): the tools, the binary
# and only the files the script reads. Built on demand:
#   docker build -f packaging/linux/Dockerfile --target appimage-out --output type=local,dest=dist .
FROM appimage-tools AS appimage
WORKDIR /src
COPY packaging/linux/ packaging/linux/
COPY ui/assets/appicon.png ui/assets/appicon.svg ui/assets/
COPY --from=build /out/carryover /out/carryover
# Update information for AppImageUpdate / Gear Lever (empty for local builds);
# when set, <APPIMAGE>.zsync is written next to the AppImage. Releases set
# APPIMAGE to the versioned name: the .zsync file refers to the AppImage by name.
ARG UPDATE_INFO=""
ARG APPIMAGE=carryover-linux-amd64.AppImage
RUN UPDATE_INFO="$UPDATE_INFO" OUT="/appimage/$APPIMAGE" bash packaging/linux/make-appimage.sh /out/carryover

FROM scratch AS appimage-out
COPY --from=appimage /appimage/ /

# The bare binary, for the release tarball:
#   docker build -f packaging/linux/Dockerfile --target binary-out --output type=local,dest=dist/linux .
FROM scratch AS binary-out
COPY --from=build /out/carryover /carryover

FROM debian:trixie-slim
# MyGo loads GTK 3 and OpenGL at run time (no cgo): the packages the window needs.
RUN apt-get update && apt-get install -y --no-install-recommends \
        libgtk-3-0t64 libgl1 libgl1-mesa-dri libegl1 fontconfig fonts-dejavu-core ca-certificates xdg-utils \
    && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/carryover /usr/local/bin/carryover
# Keep settings, library, rclone.conf and state in a volume, away from any real config.
ENV CARRYOVER_HOME=/data
VOLUME /data
ENTRYPOINT ["carryover"]

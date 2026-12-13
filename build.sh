#!/bin/sh
# Builds Sidecar into dist/. The portable CLI targets need only Go.
#   ./build.sh            all systems
#   ./build.sh native     only this computer, as dist/sidecar
#   ./build.sh desktop    native window for this computer (see README for prerequisites)
set -e
cd "$(dirname "$0")"
mkdir -p dist
flags="-s -w"
if [ "$1" = "desktop" ]; then
  tags=desktop,production
  case "$(go env GOOS)" in
    darwin)
      bundle="dist/Disk Sidecar.app/Contents"
      mkdir -p "$bundle/MacOS"
      cp cmd/sidecar/Info.plist "$bundle/Info.plist"
      out="$bundle/MacOS/sidecar" ;;
    windows) flags="$flags -H windowsgui"; out="dist/Disk Sidecar.exe" ;;
    linux) tags="$tags,webkit2_41"; out="dist/disk-sidecar" ;;
    *) echo "Unsupported desktop" >&2; exit 1 ;;
  esac
  go build -tags "$tags" -trimpath -ldflags "$flags" -o "$out" ./cmd/sidecar
  echo "built $out"
  exit 0
fi
if [ "$1" = "native" ]; then
  go build -trimpath -ldflags "$flags" -o dist/sidecar ./cmd/sidecar
  echo "built dist/sidecar ($(dist/sidecar version))"
  exit 0
fi
for target in darwin/arm64 darwin/amd64 linux/amd64 linux/arm64 windows/amd64 windows/arm64; do
  os=${target%/*}; arch=${target#*/}
  out="dist/sidecar-$os-$arch"; [ "$os" = windows ] && out="$out.exe"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "$flags" -o "$out" ./cmd/sidecar
  echo "built $out"
done
ls -l dist | awk 'NR>1 {printf "%-34s %5.1f MB\n", $9, $5/1e6}'

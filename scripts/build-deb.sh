#!/usr/bin/env bash
# Пакет для Ubuntu и Debian: dist/star-typing-ubuntu-<архитектура>.deb
# scripts/build-deb.sh 1.2.3 [amd64|arm64]
set -euo pipefail
cd "$(dirname "$0")/.."
version="${1:?нужна версия, например 1.2.3}"
arch="${2:-amd64}"
root=$(mktemp -d)
trap 'rm -rf "$root"' EXIT

mkdir -p dist "$root/DEBIAN" "$root/opt/star-typing" "$root/usr/bin" "$root/usr/share/applications" \
    "$root/usr/share/icons/hicolor/256x256/apps"
CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -ldflags "-s -w" -o "$root/opt/star-typing/startyping-desktop" ./cmd/startyping-desktop
install -m 755 packaging/linux/star-typing "$root/usr/bin/star-typing"
install -m 644 packaging/linux/star-typing.desktop "$root/usr/share/applications/star-typing.desktop"
install -m 644 packaging/linux/star-typing.png "$root/usr/share/icons/hicolor/256x256/apps/star-typing.png"
chmod 755 "$root/opt/star-typing/startyping-desktop"
cat > "$root/DEBIAN/control" <<CONTROL
Package: star-typing
Version: $version
Architecture: $arch
Maintainer: Star Typing <noreply@github.com>
Installed-Size: $(du -sk "$root/opt" | cut -f1)
Depends: xdg-utils, python3, python3-venv, ca-certificates, procps
Section: education
Priority: optional
Homepage: https://github.com/Teslyar75/Star_Typing_GO_Version
Description: Star Typing — слепая печать, языки, скорочтение и курсы
 Словари, уроки и база уже внутри, интернет нужен только для радио,
 каталога книг, перевода и живых голосов.
CONTROL
dpkg-deb --root-owner-group --build "$root" "dist/star-typing-ubuntu-$arch.deb"

#!/usr/bin/env bash
# Пакет для Fedora: dist/star-typing-fedora-<архитектура>.rpm
# scripts/build-rpm.sh 1.2.3 [amd64|arm64]     нужен rpmbuild
set -euo pipefail
cd "$(dirname "$0")/.."
version="${1:?нужна версия, например 1.2.3}"
arch="${2:-amd64}"
case "$arch" in amd64) target=x86_64 ;; arm64) target=aarch64 ;; *) echo "архитектура: amd64 или arm64" >&2; exit 1 ;; esac
top=$(mktemp -d)
trap 'rm -rf "$top"' EXIT

mkdir -p dist "$top/files"
CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -ldflags "-s -w" -o "$top/files/startyping-desktop" ./cmd/startyping-desktop
cp packaging/linux/star-typing packaging/linux/star-typing.desktop packaging/linux/star-typing.png "$top/files/"
# В Fedora (и в её неизменяемых выпусках) место таких программ — /usr/libexec, а не /opt.
sed -i 's#/opt/star-typing/#/usr/libexec/star-typing/#' "$top/files/star-typing"
grep -q '/usr/libexec/star-typing/startyping-desktop' "$top/files/star-typing"
rpmbuild -bb --quiet --target "$target" --define "_topdir $top/rpm" --define "app_version $version" --define "app_files $top/files" \
    packaging/linux/star-typing.spec
cp "$top/rpm/RPMS/$target/"star-typing-*.rpm "dist/star-typing-fedora-$target.rpm"

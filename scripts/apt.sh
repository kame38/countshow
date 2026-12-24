#!/usr/bin/env bash
# Make a flat, signed repository suitable for static HTTPS hosting.
set -euo pipefail
if [[ $# != 3 ]]; then
  echo 'Usage: scripts/apt.sh dist/v0.2.1 output-directory signing-key-fingerprint' >&2
  exit 2
fi
umask 022
mkdir "$2"
cp "$1"/countshow_*.deb "$2/"
cd "$2"
dpkg-scanpackages --multiversion . /dev/null > Packages
gzip -9nc Packages > Packages.gz
{
  echo 'Origin: countshow'
  echo 'Label: countshow'
  echo 'Architectures: amd64 arm64'
  echo "Date: $(LC_ALL=C date -Ru)"
  echo 'SHA256:'
  for file in Packages Packages.gz; do
    printf ' %s %16s %s\n' "$(sha256sum "$file" | cut -d' ' -f1)" "$(stat -c%s "$file")" "$file"
  done
} > Release
gpg --batch --export-options export-minimal --export "$3" > countshow.gpg
test -s countshow.gpg
gpg --local-user "$3" --digest-algo SHA256 --clearsign --output InRelease Release
gpg --no-default-keyring --keyring "$PWD/countshow.gpg" --verify InRelease

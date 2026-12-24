#!/usr/bin/env bash
# Make a flat, signed repository suitable for static HTTPS hosting.
set -euo pipefail
if [[ $# != 4 ]]; then
  echo 'Usage: scripts/apt.sh package-directory output-directory signing-key-fingerprint repository-url' >&2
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
# APT 2.4 and later support a repository-specific key in the source file.
{
  printf 'Types: deb\nURIs: %s\nSuites: ./\nArchitectures: amd64 arm64\nSigned-By:\n' "$4"
  gpg --batch --armor --export-options export-minimal --export "$3" | sed -e 's/^$/./' -e 's/^/ /'
} > countshow.sources

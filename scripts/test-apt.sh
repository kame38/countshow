#!/usr/bin/env bash
# Build a local repository and test installation in a disposable Debian container.
set -euo pipefail
work=$(mktemp -d)
export GNUPGHOME="$work/gnupg"
mkdir -m 700 "$GNUPGHOME"
trap 'gpgconf --kill gpg-agent; rm -rf "$work"' EXIT
gpg --batch --pinentry-mode loopback --passphrase '' --quick-generate-key \
  'countshow CI <ci@localhost>' rsa3072 sign 1d
fingerprint=$(gpg --list-secret-keys --with-colons | awk -F: '$1=="fpr"{print $10; exit}')
scripts/apt.sh "$1" "$work/apt" "$fingerprint" file:/repo
docker run --rm -v "$work/apt:/repo:ro" debian:bookworm-slim sh -ec '
  rm -f /etc/apt/sources.list /etc/apt/sources.list.d/debian.sources
  cp /repo/countshow.sources /etc/apt/sources.list.d/
  apt-get update
  apt install -y countshow
  countshow --version
  test "$(countshow --birthday --at "$(date +%m/%d)" --plain)" = "HAPPY BIRTHDAY"
'

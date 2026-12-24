#!/usr/bin/env bash
# Exercise the generated formula on a disposable macOS runner.
set -euo pipefail
work=$(mktemp -d)
export HOMEBREW_NO_AUTO_UPDATE=1
export HOMEBREW_NO_INSTALL_CLEANUP=1
export XDG_CONFIG_HOME="$work/config"
tap=countshow-ci/local
mkdir -p "$work/tap/Formula"
tar -czf "$work/native.tar.gz" countshow LICENSE README.md THIRD_PARTY_LICENSE
PYTHONPATH=scripts python3 - "$work" <<'PY'
import hashlib
from pathlib import Path
import sys
from homebrew import formula

root = Path(sys.argv[1])
archive = root / "native.tar.gz"
checksum = hashlib.sha256(archive.read_bytes()).hexdigest()
files = {f"countshow_{os}_{arch}.tar.gz": checksum
         for os in ("darwin", "linux") for arch in ("amd64", "arm64")}
text = formula("kame38/countshow", "v0.0.0", files)
for name in files:
    url = "https://github.com/kame38/countshow/releases/download/v0.0.0/" + name
    assert text.count(url) == 1
    text = text.replace(url, archive.as_uri())
(root / "tap/Formula/countshow.rb").write_text(text)
PY
git -C "$work/tap" init -q
git -C "$work/tap" add Formula/countshow.rb
git -C "$work/tap" -c user.name=CI -c user.email=ci@localhost commit -qm "Test local formula"
brew tap "$tap" "$work/tap"
if brew help trust >/dev/null 2>&1; then
  brew trust --formula "$tap/countshow"
fi
brew install countshow
brew test countshow

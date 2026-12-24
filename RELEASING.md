# Releasing countshow

Keep package testing separate from publishing. A push to main runs all tests without a release.
Before tagging, check the copyright notice and Debian maintainer contact in
`scripts/release.py`.

## GitHub Releases

1. Push the tested changes to `main` on [kame38/countshow](https://github.com/kame38/countshow).
2. Check the GitHub Actions results on all three operating systems. Run
   `countshow --birthday --at MM/DD HH:MM:SS` with a local time 15 seconds
   ahead. Check the last ten seconds and screen restoration. Run it again
   with the same time to check immediate playback. On macOS, repeat with
   `-s` and a future time to check the background animation panel.
3. Push a tag matching vMAJOR.MINOR.PATCH. The workflow reruns the tests and
   publishes a release when they pass.

~~~sh
git push -u origin main
# After verifying the tests
git tag v0.4.0
git push origin v0.4.0
~~~

A release includes six archives, two Debian packages, the APT index, SHA256SUMS
and a Homebrew formula. The workflow does not sign or notarize executables. If you add signing,
complete it before packaging and calculating checksums.

## Build locally

Use Linux with Go 1.23 or later, Python 3.9 or later and dpkg-dev.
Start with an empty or absent dist/v0.4.0 directory.

~~~sh
go test ./...
go vet ./...
go build .
python3 scripts/smoke.py ./countshow
GITHUB_REPOSITORY=kame38/countshow python3 scripts/release.py v0.4.0
(cd dist/v0.4.0 && sha256sum -c SHA256SUMS)
~~~

Omit GITHUB_REPOSITORY to skip formula generation. Always distribute the
checksums and formula with the archives from the same build.

## Homebrew

After a release, verify `countshow.rb` against that release's SHA256SUMS.
Copy it to `Formula/countshow.rb` on the main branch of this repository.
The two-argument tap command lets this repository double as the tap.
Check the download URLs before committing the formula.

Once the formula is live, users can add the tap and trust just this formula.
Skip the trust command on older Homebrew versions without `brew trust`.

~~~sh
brew tap kame38/countshow https://github.com/kame38/countshow.git
brew trust --formula kame38/countshow/countshow
brew install countshow
brew test countshow
~~~

The macOS CI job tests the same installation with a local archive and tap.
Homebrew/core inclusion requires a separate submission.

## Signed APT repository

Download both Debian packages, `Packages` and `SHA256SUMS` from the release.
Verify the index and both packages before signing. Use GnuPG, gzip and shasum
on macOS or Linux. Set SIGNING_KEY_FINGERPRINT to the full fingerprint of
the dedicated signing key. Keep GNUPGHOME outside Git.

~~~sh
export APT_URL=https://raw.githubusercontent.com/kame38/countshow/apt
(cd dist/v0.4.0 && grep -E '([.]deb|  Packages)$' SHA256SUMS | shasum -a 256 -c -)
scripts/apt.sh dist/v0.4.0 dist/apt-v0.4.0 "$SIGNING_KEY_FINGERPRINT" "$APT_URL"
shasum -a 256 dist/apt-v0.4.0/countshow.sources
~~~

Commit the generated files together to the root of the `apt` branch. Keep its
installation workflow and retain previous package files during updates.
The workflow tests public installs on Debian and Ubuntu for amd64 and arm64.

Reuse the signing key for updates. Its public fingerprint is
`357B 5937 F5C4 5B67 0008  93C1 0CB2 B3C1 C5A5 9959`.
If the source file changes, update the checksum in the README and distribute
it through a separate trusted channel. The pre-release CI test uses a
disposable key and a local repository.

For APT 2.4 or later, replace APT_URL with the published URL and verify the
checksum before installing the source file. Its embedded key is scoped to
this repository. Only add a repository you trust to supply system packages.

~~~sh
curl -fsSLo countshow.sources "$APT_URL/countshow.sources"
sha256sum countshow.sources
# Compare the checksum before continuing.
sudo install -m 644 countshow.sources /etc/apt/sources.list.d/countshow.sources
sudo apt update
sudo apt install countshow
~~~

Check the public downloads and installation tests after each update.

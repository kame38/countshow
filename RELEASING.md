# Releasing countshow

Keep package testing separate from publishing. A push to main runs all tests without a release.
Check the copyright notice and set a working Debian maintainer address in
`scripts/release.py`. The default address is a placeholder.

## GitHub Releases

1. Push the tested changes to `main` on [kame38/countshow](https://github.com/kame38/countshow).
2. Check the GitHub Actions results on all three operating systems. Run
   `countshow --in 5s` and `countshow --christmas -s --in 3s` in a terminal
   on each platform. Verify the local clock and screen restoration. On macOS,
   check that the second command returns immediately and opens a separate
   animation panel after three seconds without taking keyboard focus.
3. Push a tag matching vMAJOR.MINOR.PATCH. The workflow reruns the tests and
   publishes a release when they pass.

~~~sh
git push -u origin main
# After verifying the tests
git tag v0.4.0
git push origin v0.4.0
~~~

A release includes six archives, two Debian packages, SHA256SUMS and a Homebrew
formula. The workflow does not sign or notarize executables. If you add signing,
complete it before packaging and calculating checksums.

## Build locally

Use Linux with Go 1.23 or later, Python 3.9 or later and dpkg-deb.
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

After a release, download both Debian packages and SHA256SUMS from it.
On Debian or Ubuntu, install dpkg-dev, gnupg and gzip. Set APT_URL to the
actual HTTPS directory that will serve the files. Set SIGNING_KEY_FINGERPRINT
to the full fingerprint of a dedicated signing key kept outside Git.

~~~sh
(cd dist/v0.4.0 && grep '[.]deb$' SHA256SUMS | sha256sum -c -)
scripts/apt.sh dist/v0.4.0 dist/apt-v0.4.0 "$SIGNING_KEY_FINGERPRINT" "$APT_URL"
sha256sum dist/apt-v0.4.0/countshow.sources
~~~

Publish the contents of the output directory together and distribute the
source file checksum through a separate trusted channel. Reuse the signing
key for updates. The CI test uses a disposable key and a local repository.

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

Move the user commands into the README only after testing the live channels.

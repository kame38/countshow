# Releasing countshow

Replace the hosting URLs and signing fingerprints before publishing packages.
Check the copyright notice and set a working Debian maintainer address in
`scripts/release.py`. The default address is a placeholder.

## GitHub Releases

1. Push the tested changes to `main` on [kame38/countshow](https://github.com/kame38/countshow).
2. Check the GitHub Actions results on all three operating systems. Run
   `countshow --in 5s` and `countshow --christmas -s --in 3s` in a terminal
   on each platform. Verify the local clock and screen restoration.
3. Push a tag matching vMAJOR.MINOR.PATCH. The workflow reruns the tests and
   publishes a release when they pass.

~~~sh
git push -u origin main
# After verifying the tests
git tag v0.3.0
git push origin v0.3.0
~~~

A release includes six archives, two Debian packages, SHA256SUMS and a Homebrew
formula. The workflow does not sign or notarize executables. If you add signing,
complete it before packaging and calculating checksums.

## Build locally

Use Linux with Go 1.23 or later, Python 3.9 or later and dpkg-deb.
Start with an empty or absent dist/v0.3.0 directory.

~~~sh
go test ./...
go vet ./...
go build .
python3 scripts/smoke.py ./countshow
GITHUB_REPOSITORY=kame38/countshow python3 scripts/release.py v0.3.0
(cd dist/v0.3.0 && sha256sum -c SHA256SUMS)
~~~

Omit GITHUB_REPOSITORY to skip formula generation. Always distribute the
checksums and formula with the archives from the same build.

## Homebrew

Create kame38/homebrew-tap or use an existing tap. For each release, save the
attached countshow.rb as Formula/countshow.rb in the tap and push the change.
Users can then install and test the package.

~~~sh
brew install kame38/tap/countshow
brew test kame38/tap/countshow
~~~

Homebrew/core has a separate review process.

## Signed APT repository

The [README](README.md) covers standalone deb installation. To provide updates
through APT, keep a dedicated signing key outside Git and the public directory.

1. Download both deb packages and SHA256SUMS from the same trusted release.
2. On Debian or Ubuntu, install dpkg-dev, gnupg and gzip. Run the commands
   below with the fingerprint of your signing key and a new output directory.
3. Serve the output directory over HTTPS. Publish the public key fingerprint
   through a separate trusted channel. For updates, sign with the same key and
   replace the hosted directory atomically.

~~~sh
(cd dist/v0.3.0 && grep '[.]deb$' SHA256SUMS | sha256sum -c -)
scripts/apt.sh dist/v0.3.0 dist/apt-v0.3.0 SIGNING_KEY_FINGERPRINT
~~~

Replace the example URL below with the actual repository URL. Users should
verify the downloaded key fingerprint before installing the key.

~~~sh
curl -fsSLO https://example.org/apt/countshow.gpg
gpg --show-keys --fingerprint countshow.gpg
# After confirming the fingerprint
sudo install -Dm644 countshow.gpg /etc/apt/keyrings/countshow.gpg
echo 'deb [signed-by=/etc/apt/keyrings/countshow.gpg] https://example.org/apt/ ./' | sudo tee /etc/apt/sources.list.d/countshow.list
sudo apt update
sudo apt install countshow
~~~

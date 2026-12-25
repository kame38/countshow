# countshow

Count down to special days with animated ASCII art in your terminal.

[![New Year fireworks and a birthday countdown with simulated times](demo.gif)](https://github.com/kame38/countshow/raw/refs/heads/main/demo.mp4)

## Install

### Homebrew · macOS and Linux

~~~sh
brew install kame38/countshow/countshow
~~~

If Homebrew asks, confirm that you trust the countshow formula.

### APT · Debian and Ubuntu

~~~sh
curl -fsSL https://raw.githubusercontent.com/kame38/countshow/31d6e5874711886d44b4168af470eba56bce79aa/scripts/install-apt.sh | sh
~~~

The [installer](https://github.com/kame38/countshow/blob/31d6e5874711886d44b4168af470eba56bce79aa/scripts/install-apt.sh) verifies the repository configuration, adds the signed repository and installs countshow. Requires APT 2.4+ and curl.

[Windows and standalone downloads](https://github.com/kame38/countshow/releases/latest) · Intel/AMD 64-bit and ARM64

## Try it

~~~sh
countshow --newyear
countshow --birthday --at 07/15 10:00
countshow --halloween
countshow --christmas -s
countshow --valentine
countshow --help
~~~

Birthdays use `--at MM/DD` and an optional local time such as `2:41` or `14:30:15`.
The default is midnight. If today's event time has passed, the celebration starts immediately.

In a local macOS terminal, `-s` returns the prompt and opens a small animation
window at the scheduled time. Use the printed cancellation command to stop it
before then. The schedule lasts until logout. Elsewhere, `-s` waits silently
in the foreground.

## Monthly events (development build)

The development build adds `--sakura`, `--earthday`, `--koinobori`, `--oceans`,
`--tanabata`, `--catday`, `--pirate` and `--origami`. It also accepts birthdays like `7/15`.

Preview the cherry blossoms now with Go 1.23+ from the project directory on macOS or Linux.

~~~sh
go build .
./countshow --help
./countshow --sakura --at "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
~~~

[MIT License](LICENSE) · [Third-party notices](THIRD_PARTY_LICENSE)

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

## Development build

Try `--lunarnewyear`, `--pi`, `--404`, `--earthday`, `--tanabata`,
`--thanksgiving`, `--unix` or `--halley`. Birthdays also accept `7/15`.

`--newyear` adds special displays for years divisible by 10, 100 or 1,000.
`--unix` counts down to 2,000,000,000 Unix seconds (May 18, 2033 at 03:33:20 UTC).

Lunar New Year follows the [Chinese calendar](https://www.hko.gov.hk/en/gts/time/conversion.htm) through 2100.
Thanksgiving follows the US calendar. Halley counts down to local midnight on
July 28, 2061, the predicted date of perihelion.

Preview an animation now on macOS or Linux with Go 1.23+.

~~~sh
go build .
./countshow --help
./countshow --halley --at "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
~~~

[MIT License](LICENSE) · [Third-party notices](THIRD_PARTY_LICENSE)

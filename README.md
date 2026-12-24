# countshow

Count down to a special day with fireworks, snow, bats, hearts or balloons in your terminal.

[![New Year fireworks and a birthday countdown with simulated times](demo.gif)](https://github.com/kame38/countshow/raw/refs/heads/main/demo.mp4)

## Install

### Homebrew · macOS and Linux

Add the tap once. Skip the second command if your Homebrew version lacks `brew trust`.

~~~sh
brew tap kame38/countshow https://github.com/kame38/countshow.git
brew trust --formula kame38/countshow/countshow
brew install countshow
~~~

### APT · Debian and Ubuntu

With APT 2.4 or later, add the signed repository once and install countshow.

~~~sh
curl -fsSLO https://raw.githubusercontent.com/kame38/countshow/apt/countshow.sources &&
echo 'eb6cb01e6bd102005436106bb26a03d0bb377f4777d867c6138add9ea890df2d  countshow.sources' | sha256sum -c - &&
sudo install -m 644 countshow.sources /etc/apt/sources.list.d/countshow.sources &&
sudo apt update &&
sudo apt install countshow
~~~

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

[MIT License](LICENSE) · [Third-party notices](THIRD_PARTY_LICENSE)

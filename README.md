# countshow

Count down to a special date in your terminal. Watch fireworks, falling snow,
bats, hearts or balloons when the clock strikes midnight.

Windows, macOS and Linux on x86-64 and ARM64.

![Preview of all five celebrations](events.gif)

[Watch the New Year fireworks with the earlier countdown layout](demo.gif)

## Try it

With Go 1.23 or later, clone the repository and try the fireworks.

~~~sh
git clone https://github.com/kame38/countshow.git
cd countshow
go run . --in 5s
go install .
~~~

Add `GOBIN` to your PATH. If unset, it normally defaults to the bin directory
under `go env GOPATH`.

## Choose an event

~~~sh
countshow --newyear          # Fireworks on January 1
countshow --valentine        # Floating hearts on February 14
countshow --halloween        # Pumpkin and bats on October 31
countshow --christmas        # Tree and snow on December 25
countshow --birthday 07-15   # Cake and balloons on July 15
~~~

Each event starts at the next local midnight on its date. A February 29
birthday waits for the next leap day. The last ten seconds use larger digits
and the celebration lasts 12 seconds by default. Press Ctrl+C to stop.

The countdown shows days, hours, minutes and seconds. The day field disappears
when the remaining time drops below one day.

~~~text
01:00:00:00 until NEWYEAR
23:59:59 until NEWYEAR
~~~

The **LOCAL** clock shows the current date, 24-hour time and UTC offset during
both the countdown and the celebration. Add `--show-target` to display the
scheduled local date and time on a separate **TARGET** line during the countdown.
For the full display, use an ANSI terminal with at least 80 columns and 24 rows.

## Control the timing

~~~sh
countshow --newyear --show-target  # Show the scheduled local time
countshow --newyear -s             # Wait silently, then show the fireworks
countshow --christmas --in 5s      # Preview the tree after five seconds
countshow --birthday 07-15 --in 5s # Preview the birthday animation
countshow --in 30s                 # Fireworks after 30 seconds
countshow --in 0 --length 20s      # Start now and celebrate for 20 seconds
countshow --at 2030-01-01T00:00:00+09:00
~~~

Use either `--in` for a delay or `--at` for a specific timestamp. A timestamp
is converted to the local time zone. The New Year greeting uses the year of
the scheduled local time.

With `-s`, even the clock stays hidden until the event starts. Keep the terminal
open. If the computer sleeps through the event, the celebration starts on resume.
Set `NO_COLOR=1` to disable color. With `--plain`, redirected output or an
unsupported terminal, countshow prints the remaining time once if the event is
in the future, followed by the greeting when it starts. Use `--show-target`
to include the scheduled time. Silent mode prints only the greeting.

## Help

~~~sh
countshow                 # Show all options
countshow help            # Also available as -h and --help
countshow help birthday   # Look up an option and see an example
countshow --version
countshow --license
~~~

Errors go to standard error and return exit status 2. Suggestions are never
run automatically.

~~~console
$ countshow --newyaer
Unknown option "--newyaer".
Did you mean --newyear?
See all options with countshow --help
~~~

## Install a packaged build

When a [release](https://github.com/kame38/countshow/releases) is available,
choose the archive matching your OS and CPU. Use amd64 for Intel or AMD
and arm64 for Apple Silicon or other 64-bit ARM systems. No Go installation
is required for packaged builds.

- **Windows** — Extract the Windows ZIP and run `.\countshow.exe --in 5s` in
  PowerShell. Add the extracted directory to PATH for use from other folders.
- **macOS and Linux** — Extract the darwin or linux tar.gz and run
  `./countshow --in 5s`. The binaries are unsigned. If macOS blocks a download,
  build from source using the instructions above.
- **Debian and Ubuntu** — Run the following command in the download directory.

~~~sh
sudo apt install ./countshow_0.3.0_$(dpkg --print-architecture).deb
~~~

See [Releasing](RELEASING.md) for GitHub Releases, Homebrew tap and signed APT
repository setup. These channels require separate publication.

### Optional alias

Homebrew already provides a [different countdown command](https://formulae.brew.sh/formula/countdown).
If you want to use that name for countshow, add `alias countdown=countshow`
to your bash or zsh configuration, or `Set-Alias countdown countshow` to
your PowerShell profile. This hides any existing command with the same name.

## Related projects

[antonmedv/countdown](https://github.com/antonmedv/countdown) supports durations
and target times. [newyear-fireworks](https://github.com/hoangleitvn/newyear-fireworks)
celebrates New Year and Lunar New Year with terminal fireworks.

## License

Copyright (c) 2026 Kohki Amemiya

Released under the [MIT License](LICENSE). Keep the copyright and permission
notice with redistributed copies. See [third-party notices](THIRD_PARTY_LICENSE)
for Go, golang.org/x/sys and golang.org/x/term.

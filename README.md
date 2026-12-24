# countshow

Count down to a special day with fireworks, snow, bats, hearts or balloons in your terminal.

[![New Year fireworks and a birthday countdown with simulated times](demo.gif)](https://github.com/kame38/countshow/raw/refs/heads/main/demo.mp4)

## Install

Install from source with Go 1.23 or later on macOS, Linux or Windows.

~~~sh
git clone https://github.com/kame38/countshow.git
cd countshow
go install .
~~~

Add Go's bin directory to your PATH, or run `go run . --newyear` from the project folder.

## Try it

~~~sh
countshow --newyear
countshow --birthday --at 07/15 10:00
countshow --halloween
countshow --christmas -s
countshow --valentine
countshow --help
~~~

Birthdays require `--at MM/DD` with an optional local time such as `2:41`, `02:41` or `14:30:15`.
The default is midnight. If today's event time has passed, the celebration starts immediately.

In a local macOS terminal, `-s` returns the prompt and opens a small animation
window at the scheduled time. Use the printed cancellation command to stop it
before then. The schedule lasts until logout. Elsewhere, `-s` waits silently
in the foreground.

[MIT License](LICENSE) · [Third-party notices](THIRD_PARTY_LICENSE)

# countshow

Count down to a special day with fireworks, snow, bats, hearts or balloons in your terminal.

[![Run countshow and preview all five celebrations](demo.gif)](https://github.com/kame38/countshow/raw/refs/heads/main/demo.mp4)

## Install

Install from source with Go 1.23 or later on macOS, Linux or Windows.

~~~sh
git clone https://github.com/kame38/countshow.git
cd countshow
go install .
~~~

Add Go's bin directory to your PATH, or run `go run . --in 5s` from the project folder.

## Try it

~~~sh
countshow --halloween --in 3s   # Preview the pumpkin and bats
countshow --newyear             # Count down to January 1
countshow --christmas -s        # Wait silently until Christmas
countshow --valentine --in 0    # Show hearts now
countshow --birthday 07-15      # Celebrate on July 15
countshow --help
~~~

[MIT License](LICENSE) · [Third-party notices](THIRD_PARTY_LICENSE)

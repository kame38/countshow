#!/bin/sh
# Install countshow from its signed APT repository on Debian and Ubuntu.
set -eu

as_root() {
    if [ "$(id -u)" -eq 0 ]; then
        "$@"
    else
        sudo "$@"
    fi
}

install_countshow() {
    case "$(dpkg --print-architecture)" in
        amd64|arm64) ;;
        *) echo "countshow requires amd64 or arm64." >&2; exit 1 ;;
    esac
    if ! dpkg --compare-versions "$(dpkg-query -W -f='${Version}' apt)" ge 2.4; then
        echo "countshow requires APT 2.4 or later." >&2
        exit 1
    fi

    work=$(mktemp -d)
    trap 'rm -rf "$work"' EXIT
    url=https://raw.githubusercontent.com/kame38/countshow/apt/countshow.sources
    checksum=eb6cb01e6bd102005436106bb26a03d0bb377f4777d867c6138add9ea890df2d
    curl -fsSL --retry 3 "$url" -o "$work/countshow.sources"
    (cd "$work" && printf '%s  countshow.sources\n' "$checksum" | sha256sum -c -)

    source_file=/etc/apt/sources.list.d/countshow.sources
    if [ -e "$source_file" ]; then
        if ! cmp -s "$work/countshow.sources" "$source_file"; then
            echo "A different $source_file already exists. Review it before installing." >&2
            exit 1
        fi
    else
        as_root install -m 644 "$work/countshow.sources" "$source_file"
    fi

    # Refresh only countshow and leave other repositories' cached lists intact.
    as_root apt-get -o Dir::Etc::sourcelist="$source_file" -o Dir::Etc::sourceparts=- \
        -o APT::Get::List-Cleanup=0 -o APT::Update::Error-Mode=any update
    as_root apt-get install -y countshow
    countshow --version
}

# Wait for the entire function definition before running a piped download.
install_countshow

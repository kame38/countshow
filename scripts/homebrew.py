"""Render the binary formula for a countshow release."""


def formula(repo, tag, checksums):
    version = tag[1:]
    site = "https://github.com/" + repo
    lines = [f'''class Countshow < Formula
  desc "Terminal countdown with seasonal animations and fireworks"
  homepage "{site}"
  version "{version}"
  license "MIT"''']
    for system, os_name in (("darwin", "macos"), ("linux", "linux")):
        lines.append(f"\n  on_{os_name} do")
        for arch, cpu in (("arm64", "arm"), ("amd64", "intel")):
            filename = f"countshow_{system}_{arch}.tar.gz"
            lines.append(f'''    on_{cpu} do
      url "{site}/releases/download/{tag}/{filename}"
      sha256 "{checksums[filename]}"
    end''')
        lines.append("  end")
    lines.append('''
  def install
    bin.install "countshow"
  end

  test do
    today = Time.now.strftime("%m/%d")
    assert_match "HAPPY BIRTHDAY", shell_output("#{bin}/countshow --birthday --at #{today} --plain")
  end
end
''')
    return "\n".join(lines)

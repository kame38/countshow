class Countshow < Formula
  desc "Terminal countdown with seasonal animations and fireworks"
  homepage "https://github.com/kame38/countshow"
  version "0.4.0"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/kame38/countshow/releases/download/v0.4.0/countshow_darwin_arm64.tar.gz"
      sha256 "c2540f6ff1895a20d1ef5c25190e32fc3df35536c0091921c59a9fe548597972"
    end
    on_intel do
      url "https://github.com/kame38/countshow/releases/download/v0.4.0/countshow_darwin_amd64.tar.gz"
      sha256 "476165b29be38e5bc00c3dc47c2f94ccb922291f2d30c49647c421cdef4bfb7f"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/kame38/countshow/releases/download/v0.4.0/countshow_linux_arm64.tar.gz"
      sha256 "e2072e4945ce9ecf7b98141a54d9bbd3102c4ff4276a2281780cf8dd7d7042ee"
    end
    on_intel do
      url "https://github.com/kame38/countshow/releases/download/v0.4.0/countshow_linux_amd64.tar.gz"
      sha256 "e66ccf059c4d8ea6ff8f7e0b33a979ab0d21e0ff3ad3caea758d8f5d6f2d0e57"
    end
  end

  def install
    bin.install "countshow"
  end

  test do
    today = Time.now.strftime("%m/%d")
    assert_match "HAPPY BIRTHDAY", shell_output("#{bin}/countshow --birthday --at #{today} --plain")
  end
end

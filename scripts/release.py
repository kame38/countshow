"""Build all archives, Debian packages and an optional Homebrew formula on Linux."""
import hashlib
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tarfile
import tempfile
import zipfile

tag = sys.argv[1]
if not re.fullmatch(r"v[0-9]+\.[0-9]+\.[0-9]+", tag):
    sys.exit("Expected vMAJOR.MINOR.PATCH")
version = tag[1:]
repo = os.getenv("GITHUB_REPOSITORY")
if repo and not re.fullmatch(r"[\w.-]+/[\w.-]+", repo):
    sys.exit("Invalid repository slug")
out = Path("dist", tag)
out.mkdir(parents=True, exist_ok=True)
if any(out.iterdir()):
    sys.exit(f"{out} must be empty")
name = "countdown-fx"
docs = ["LICENSE", "THIRD_PARTY_LICENSE", "README.md"]

def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

def deb(binary, arch, root):
    bindir = root / "usr/bin"
    docdir = root / "usr/share/doc" / name
    control = root / "DEBIAN"
    for d in (bindir, docdir, control):
        d.mkdir(parents=True)
    shutil.copy(binary, bindir)
    (docdir / "copyright").write_text(
        "\n".join(Path(f).read_text() for f in docs[:2]))
    (control / "control").write_text(f"""Package: {name}
Version: {version}
Architecture: {arch}
Section: games
Priority: optional
Maintainer: countdown-fx contributors <countdown-fx@users.noreply.github.com>
Description: Terminal countdown with seasonal animations and fireworks
""")
    subprocess.run(["dpkg-deb", "--root-owner-group", "--build", str(root),
                    str(out / f"{name}_{version}_{arch}.deb")], check=True)

def archive(system, arch):
    with tempfile.TemporaryDirectory() as directory:
        root = Path(directory)
        win = system == "windows"
        binary = root / (name + (".exe" if win else ""))
        subprocess.run(["go", "build", "-trimpath", "-buildvcs=false",
                        "-ldflags", f"-s -w -X main.version={tag}", "-o", str(binary), "."],
                       env=dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED="0"),
                       check=True)
        base = f"{name}_{system}_{arch}"
        files = [binary, *map(Path, docs)]
        if win:
            with zipfile.ZipFile(out / (base+".zip"), "w", zipfile.ZIP_DEFLATED) as z:
                for path in files:
                    z.write(path, path.name)
        else:
            with tarfile.open(out / (base+".tar.gz"), "w:gz") as tar:
                for path in files:
                    info = tar.gettarinfo(str(path), path.name)
                    info.uid = info.gid = 0
                    info.uname = info.gname = "root"
                    info.mode = 0o755 if path == binary else 0o644
                    with path.open("rb") as stream:
                        tar.addfile(info, stream)
        if system == "linux":
            deb(binary, arch, root / "pkg")

def formula():
    site = "https://github.com/" + repo
    lines = [f'''class CountdownFx < Formula
  desc "Terminal countdown with seasonal animations and fireworks"
  homepage "{site}"
  version "{version}"
  license "MIT"''']
    for system, os_name in (("darwin", "macos"), ("linux", "linux")):
        lines.append(f"\n  on_{os_name} do")
        for arch, cpu in (("arm64", "arm"), ("amd64", "intel")):
            filename = f"{name}_{system}_{arch}.tar.gz"
            lines.append(f'''    on_{cpu} do
      url "{site}/releases/download/{tag}/{filename}"
      sha256 "{digest(out / filename)}"
    end''')
        lines.append("  end")
    lines.append('''
  def install
    bin.install "countdown-fx"
  end

  test do
    assert_match "CELEBRATE!", shell_output("#{bin}/countdown-fx --in 0 --plain")
  end
end
''')
    (out / (name+".rb")).write_text("\n".join(lines))

os.umask(0o022)
for system in ("linux", "darwin", "windows"):
    for arch in ("amd64", "arm64"):
        archive(system, arch)
if repo:
    formula()
(out / "SHA256SUMS").write_text(
    "".join(f"{digest(p)}  {p.name}\n" for p in sorted(out.iterdir())))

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

from homebrew import formula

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
name = "countshow"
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
Maintainer: Kohki Amemiya <144120249+kame38@users.noreply.github.com>
Homepage: https://github.com/kame38/countshow
Bugs: https://github.com/kame38/countshow/issues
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

os.umask(0o022)
for system in ("linux", "darwin", "windows"):
    for arch in ("amd64", "arm64"):
        archive(system, arch)
# Keep the package index with the artifacts so signing needs no Linux host.
with (out / "Packages").open("wb") as index:
    subprocess.run(["dpkg-scanpackages", "--multiversion", ".", "/dev/null"],
                   cwd=out, stdout=index, check=True)
if repo:
    checksums = {p.name: digest(p) for p in out.glob("*.tar.gz")}
    (out / "countshow.rb").write_text(formula(repo, tag, checksums))
(out / "SHA256SUMS").write_text(
    "".join(f"{digest(p)}  {p.name}\n" for p in sorted(out.iterdir())))

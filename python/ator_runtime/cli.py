import os
import platform
import stat
import subprocess
import sys
import tarfile
import tempfile
import urllib.request
import urllib.error
from importlib.metadata import PackageNotFoundError, version as distribution_version
import zipfile
from pathlib import Path

def _package_version():
    override = os.environ.get("ATOR_VERSION")
    if override:
        return override
    try:
        return distribution_version("ator")
    except PackageNotFoundError:
        # Source checkouts do not have installed package metadata.
        return "0.1.2"


VERSION = _package_version()


def _target():
    system = platform.system().lower()
    machine = platform.machine().lower()
    if system == "darwin":
        system = "darwin"
    elif system == "windows":
        system = "windows"
    elif system == "linux":
        system = "linux"
    else:
        raise RuntimeError(f"unsupported operating system: {system}")
    if machine in ("x86_64", "amd64"):
        machine = "amd64"
    elif machine in ("aarch64", "arm64"):
        machine = "arm64"
    else:
        raise RuntimeError(f"unsupported CPU architecture: {machine}")
    return system, machine


def _binary_path():
    name = "ator.exe" if platform.system().lower() == "windows" else "ator"
    root = Path(os.environ.get("ATOR_HOME", Path.home() / ".ator"))
    target = root / "bin" / name
    if target.exists():
        return target
    bundled = Path(__file__).resolve().parent / "bin" / name
    if bundled.exists():
        return bundled
    # A source checkout can use its already-built binary without a download.
    here = Path(__file__).resolve()
    for parent in here.parents:
        candidate = parent / "bin" / name
        if candidate.exists():
            return candidate
    return _download(target)


def _download(target):
    system, machine = _target()
    base = os.environ.get(
        "ATOR_RELEASE_BASE_URL",
        f"https://github.com/Vijaydaswani/AToR/releases/download/v{VERSION}",
    ).rstrip("/")
    archive = f"ator_{VERSION}_{system}_{machine}." + ("zip" if system == "windows" else "tar.gz")
    url = f"{base}/{archive}"
    target.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        downloaded = Path(tmp) / archive
        urllib.request.urlretrieve(url, downloaded)
        extract = Path(tmp) / "extract"
        extract.mkdir()
        if archive.endswith(".zip"):
            with zipfile.ZipFile(downloaded) as bundle:
                bundle.extractall(extract)
        else:
            with tarfile.open(downloaded, "r:gz") as bundle:
                for member in bundle.getmembers():
                    destination = (extract / member.name).resolve()
                    if extract.resolve() not in destination.parents and destination != extract.resolve():
                        raise RuntimeError("release archive contains an unsafe path")
                bundle.extractall(extract)
        matches = list(extract.rglob("ator.exe" if system == "windows" else "ator"))
        if not matches:
            raise RuntimeError(f"release archive did not contain {archive}")
        target.write_bytes(matches[0].read_bytes())
    if system != "windows":
        target.chmod(target.stat().st_mode | stat.S_IXUSR | stat.S_IXGRP | stat.S_IXOTH)
    return target


def main():
    # Report the launcher/distribution version before downloading a native binary.
    # This keeps `ator --version` usable even when the cache is empty.
    if len(sys.argv) == 2 and sys.argv[1] in {"--version", "-v"}:
        print(f"ator version {VERSION}")
        return
    try:
        binary = _binary_path()
        raise SystemExit(subprocess.call([str(binary), *sys.argv[1:]]))
    except (OSError, RuntimeError, urllib.error.URLError) as exc:
        print(f"ator: {exc}", file=sys.stderr)
        raise SystemExit(1)

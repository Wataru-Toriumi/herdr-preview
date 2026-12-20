"""Install optional WebView dependencies next to this script."""
import base64
import hashlib
from pathlib import Path
import subprocess
import tarfile
import tempfile
import urllib.request
import venv

ENV = Path(__file__).resolve().parent / ".venv"
URL = "https://registry.npmjs.org/mermaid/-/mermaid-13.0.0.tgz"
SHA512 = "0Uk8PJOpT+swi1Pl+tuja0rpeBFNpC8KXNQwFqyBvggxR3ywmM6fA4JJDSJCTjFvPHSjlly7dsuedjHZR4GGIQ=="


def install_mermaid(dest):
    with tempfile.TemporaryDirectory() as tmp:
        archive = Path(tmp) / "mermaid.tgz"
        urllib.request.urlretrieve(URL, archive)
        if hashlib.sha512(archive.read_bytes()).digest() != base64.b64decode(SHA512):
            raise RuntimeError("Mermaid checksum mismatch")
        with tarfile.open(archive) as tar:
            for src, name in [("dist/mermaid.min.js", "mermaid.min.js"), ("LICENSE", "mermaid.LICENSE")]:
                (dest / name).write_bytes(tar.extractfile("package/" + src).read())


if __name__ == "__main__":
    venv.create(ENV, with_pip=True)
    subprocess.run([ENV / "bin/python", "-I", "-m", "pip", "install",
                    "PySide6-WebEngine==6.12.1.140"], check=True)
    install_mermaid(ENV)

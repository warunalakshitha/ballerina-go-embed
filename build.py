#!/usr/bin/env python3
"""Build one self-contained executable from the Ballerina code in bal/ and
the Go code in go/.

  1. Compile bal/ to BIR (go/calc/program.bir) with the go/cmd/balc tool.
  2. go build, which embeds program.bir into the binary via go:embed.

Usage:
  python3 build.py                              # -> bin/calc
  python3 build.py --goos linux --goarch amd64  # cross-compile
"""

import argparse
import os
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent
GO_DIR = ROOT / "go"


def run(cmd, env=None):
    print("+", " ".join(cmd), flush=True)
    subprocess.run(cmd, cwd=GO_DIR, env=env, check=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--goos", help="target OS (default: host)")
    parser.add_argument("--goarch", help="target architecture (default: host)")
    parser.add_argument("-o", "--output", help="output binary path (default: bin/calc[.exe])")
    args = parser.parse_args()

    # Step 1: always for the host, since balc runs here. BIR is platform independent.
    run(["go", "run", "./cmd/balc", "-o", "calc/program.bir", str(ROOT / "bal")])

    # Step 2: build for the requested target.
    env = dict(os.environ)
    if args.goos:
        env["GOOS"] = args.goos
    if args.goarch:
        env["GOARCH"] = args.goarch
    target_os = args.goos or subprocess.run(
        ["go", "env", "GOOS"], cwd=GO_DIR, capture_output=True, text=True, check=True
    ).stdout.strip()
    exe = "calc.exe" if target_os == "windows" else "calc"
    output = Path(args.output).resolve() if args.output else ROOT / "bin" / exe
    output.parent.mkdir(parents=True, exist_ok=True)
    run(["go", "build", "-trimpath", "-o", str(output), "."], env=env)

    print(f"built {output}")


if __name__ == "__main__":
    try:
        main()
    except subprocess.CalledProcessError as e:
        sys.exit(e.returncode)

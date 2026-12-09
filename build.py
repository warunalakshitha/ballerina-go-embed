#!/usr/bin/env python3
"""Build bin/calc: compile bal/ to BIR, then go build, which embeds it.
Cross-compile by setting GOOS/GOARCH; BIR is platform independent."""

import os
import subprocess
from pathlib import Path

root = Path(__file__).resolve().parent
go_dir = root / "go"
host = {k: v for k, v in os.environ.items() if k not in ("GOOS", "GOARCH")}
target_os = os.environ.get("GOOS") or ("windows" if os.name == "nt" else "")
exe = "calc.exe" if target_os == "windows" else "calc"

subprocess.run(["go", "run", "./cmd/balc", "-o", "calc/program.bir", str(root / "bal")], cwd=go_dir, env=host, check=True)
subprocess.run(["go", "build", "-trimpath", "-o", str(root / "bin" / exe), "."], cwd=go_dir, check=True)
print(f"built bin/{exe}")

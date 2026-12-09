#!/usr/bin/env python3
"""Build bin/calc:
  1. bal build compiles bal/ (needs Ballerina Nutcracker 0.7.0; set BAL to
     its bal binary if another bal is first on PATH).
  2. birextract copies the compiled program (BIR) out to go/calc/program.bir.
  3. go build embeds it.
Cross-compile by setting GOOS/GOARCH; BIR is platform independent."""

import os
import subprocess
import sys
from pathlib import Path

root = Path(__file__).resolve().parent
go_dir = root / "go"
bal = os.environ.get("BAL", "bal")
host = {k: v for k, v in os.environ.items() if k not in ("GOOS", "GOARCH")}
target_os = os.environ.get("GOOS") or ("windows" if os.name == "nt" else "")
exe = "calc.exe" if target_os == "windows" else "calc"
bal_exe = root / "bal" / "target" / "bin" / ("calc.exe" if os.name == "nt" else "calc")

version = subprocess.run([bal, "version"], capture_output=True, text=True).stdout
if "Nutcracker" not in version:
    sys.exit(f"{bal} is not Ballerina Nutcracker; install 0.7.0 and set BAL to its bal binary")

subprocess.run([bal, "build", "-o", str(bal_exe), str(root / "bal")], env=host, check=True)
subprocess.run(["go", "run", "./cmd/birextract", str(bal_exe), "calc/program.bir"], cwd=go_dir, env=host, check=True)
subprocess.run(["go", "build", "-trimpath", "-o", str(root / "bin" / exe), "."], cwd=go_dir, check=True)
print(f"built bin/{exe}")

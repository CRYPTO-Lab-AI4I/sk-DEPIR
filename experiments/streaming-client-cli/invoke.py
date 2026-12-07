#!/usr/bin/env python3
"""Keep the command's JSON stdout separate from its bounded/native stderr logs."""
import os
from pathlib import Path
import subprocess
import sys

if __name__=='__main__':
    report=Path(sys.argv[1])
    with report.open('x')as output:
        child=subprocess.run(sys.argv[2:],stdout=output,check=False)
        output.flush();os.fsync(output.fileno())
    raise SystemExit(child.returncode)

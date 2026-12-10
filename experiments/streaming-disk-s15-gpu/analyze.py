#!/usr/bin/env python3
"""Verify s15 using shared receipt/source/payload/commit/recovery checks."""
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]

if __name__ == '__main__':
    config = runpy.run_path(str(HERE / 'run.py'))['CONFIG']
    runpy.run_path(str(ROOT / 'experiments/streaming-client-cli/analyze.py'))['analyze'](
        HERE, 'disk-01', '94536', config)

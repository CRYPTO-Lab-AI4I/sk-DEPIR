#!/usr/bin/env python3
"""Audit the full s17 saved evidence with the shared CPU-only verifier.

The 252-GiB readback is about 4.6 times the audited s16 inventory. Allow
30 minutes of work plus scheduler headroom, within the admitted full-s17
resource ceilings; no GPU or numerical encoding is required.
"""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
COMMON='experiments/streaming-s16-gpu/verify.py'
FILES=(COMMON,'experiments/streaming-s17-gpu/verify.py',
    'experiments/streaming-s17-gpu/verify.sbatch','experiments/streaming-s17-gpu/analyze.py',
    'experiments/streaming-client-cli/analyze.py','experiments/streaming-s17-gpu/run.py')


def main():
    audit=runpy.run_path(str(ROOT/COMMON))
    audit['LIMITS'].update(worker_seconds=1800,scheduler_seconds=2400)
    audit['main'](HERE,FILES)


if __name__=='__main__':main()

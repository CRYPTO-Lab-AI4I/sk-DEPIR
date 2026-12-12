#!/usr/bin/env python3
"""Reuse the CPU-only saved-evidence audit for the full s16 block pair."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
COMMON='experiments/streaming-s16-gpu/verify.py'
FILES=(COMMON,'experiments/streaming-s16-blocks/verify.py',
    'experiments/streaming-s16-blocks/verify.sbatch','experiments/streaming-s16-blocks/analyze.py',
    'experiments/streaming-client-cli/analyze.py','experiments/streaming-s16-blocks/run.py')

if __name__=='__main__':
    runpy.run_path(str(ROOT/COMMON))['main'](HERE,FILES)

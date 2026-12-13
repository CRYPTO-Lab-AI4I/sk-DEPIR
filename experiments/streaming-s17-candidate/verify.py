#!/usr/bin/env python3
"""Reuse the CPU-only full-file audit with isolated CPU/GPU receipts and outputs."""
import argparse
from pathlib import Path
import runpy
import sys

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
COMMON='experiments/streaming-s16-gpu/verify.py'
FILES=(COMMON,'experiments/streaming-s17-candidate/verify.py',
    'experiments/streaming-s17-candidate/verify.sbatch','experiments/streaming-s17-candidate/analyze.py',
    'experiments/streaming-client-cli/analyze.py','experiments/streaming-s17-candidate/run.py',
    'experiments/streaming-s17-gpu/run.py')

if __name__=='__main__':
    parser=argparse.ArgumentParser(add_help=False);parser.add_argument('--backend',required=True,choices=['cpu','cuda'])
    args,remaining=parser.parse_known_args();sys.argv=[sys.argv[0]]+remaining
    audit=runpy.run_path(str(ROOT/COMMON))
    audit['LIMITS'].update(worker_seconds=1800,scheduler_seconds=2400)
    audit['main'](HERE,FILES,receipt_name='submission-'+args.backend+'-01.json',
        output_name='verification-'+args.backend,analyzer_args=(args.backend,))

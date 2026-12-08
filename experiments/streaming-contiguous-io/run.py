#!/usr/bin/env python3
"""Reuse retained s10 complete CLI validation with whole-matrix transpose tiles."""
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
S10=runpy.run_path(str(ROOT/'experiments/streaming-client-s10/run.py'))
CLI=S10['CLI']
CONFIG=dict(S10['CONFIG'],tile_bytes=4<<20,transpose_edge=1024)
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['HERE']=HERE
if __name__=='__main__':CLI['BASE']['main'](CLI['workload'])

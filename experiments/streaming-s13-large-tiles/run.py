#!/usr/bin/env python3
"""Explicit larger host/device buffers to reduce dominant s13 Taylor work."""
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
GPU=runpy.run_path(str(ROOT/'experiments/streaming-client-s13-gpu/run.py'))
CLI=GPU['CLI']
CONFIG=dict(GPU['CONFIG'],tile_bytes=64<<20,transpose_edge=4096,
 prefix_fuse_levels=12,fuse_levels=11,host_limit=512<<20)
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['HERE']=HERE
if __name__=='__main__':CLI['BASE']['main'](CLI['workload'])

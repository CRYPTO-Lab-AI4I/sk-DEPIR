#!/usr/bin/env python3
"""Compare8/10 fused Taylor levels on the same retained complete s10 workload."""
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
IO=runpy.run_path(str(ROOT/'experiments/streaming-contiguous-io/run.py'))
CLI=IO['CLI']
CONFIG=dict(IO['CONFIG'],schedules=[dict(prefix='f8-',fuse_levels=8),dict(prefix='f10-',fuse_levels=10)])
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['HERE']=HERE
if __name__=='__main__':CLI['BASE']['main'](CLI['workload'])

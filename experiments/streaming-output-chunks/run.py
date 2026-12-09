#!/usr/bin/env python3
"""Measure an existing chunk/RAM choice before investing in denser codecs."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-byte-fields/run.py'))
CLI=PREVIOUS['CLI']
CONFIG=dict(PREVIOUS['CONFIG'],schedules=[dict(prefix=label+'-',disk_mode='reuse',record_packing='byte',field_packing='byte',bucket_bytes=size,fuse_levels=10)for label,size in [('small-a',4096),('large-a',32768),('large-b',32768),('small-b',4096)]])
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['HERE']=HERE

if __name__=='__main__':CLI['BASE']['main'](CLI['workload'])

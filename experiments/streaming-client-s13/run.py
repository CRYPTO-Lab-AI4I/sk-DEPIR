#!/usr/bin/env python3
"""CPU streaming s13 with retained laptop preprocessing and resident native reference."""
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
IO=runpy.run_path(str(ROOT/'experiments/streaming-contiguous-io/run.py'))
CLI=IO['CLI']
CONFIG=dict(IO['CONFIG'],s=13,t=5,k=11926435,n=67108864,support_width=0,
 code_sha256='f9992fa0a354d1154e73ccf110899abd96fb3f08b532fc2ae8a8aa1cfb0b7c47',
 support_sha256='',origin='local-resources/7554a29d6de9f793',code_name='s13-online.bin',cache_prefix='',
 provenance='local-calibration/resources/results.json',reference='resident-cpp',
 backends=['cpu'],tile_bytes=4<<20,transpose_edge=1024,prefix_fuse_levels=8,fuse_levels=7,
 reference_seconds=300,cli_seconds=600)
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['HERE']=HERE
CLI['BASE']['main'].__globals__['BUDGET']=dict(CLI['BASE']['main'].__globals__['BUDGET'],GPUs=0)
if __name__=='__main__':CLI['BASE']['main'](CLI['workload'])

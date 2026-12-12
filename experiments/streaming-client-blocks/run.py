#!/usr/bin/env python3
"""Complete s10 CLI/recovery validation of explicit GPU fused blocks."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-client-s10/run.py'))
CLI=PREVIOUS['CLI']
CONFIG=dict(PREVIOUS['CONFIG'],backends=['cuda'],
 fixture_checks='^TestStreaming(PublicGPUBlocks|PublicRecovery|PublicBackendAdmission)$',
 schedules=[dict(prefix=label+'-',fuse_levels=8,gpu_blocks=enabled)
     for label,enabled in [('cpu-blocks',False),('gpu-blocks',True)]])
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['HERE']=HERE

if __name__=='__main__':CLI['BASE']['main'](CLI['workload'])

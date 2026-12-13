#!/usr/bin/env python3
"""Complete compact/coalesced CPU/GPU client with explicit scalar/native layout."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-client-s10/run.py'))
CLI=PREVIOUS['CLI']
CONFIG=dict(PREVIOUS['CONFIG'],backends=['cpu','cuda'],
 fixture_checks='^TestStreaming(PublicVectorLayout|PublicRecovery|PublicBackendAdmission)$',
 schedules=[dict(prefix=layout+'-',backends=[backend],vector_layout=layout,
     gpu_blocks=backend=='cuda',cuda_library='libliftrs-cuda.so',fuse_levels=8,
     disk_mode='reuse',record_packing='byte',field_packing='byte',taylor_reads='coalesced')
     for layout in ('scalar','native') for backend in ('cpu','cuda')])
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['HERE']=HERE

if __name__=='__main__':CLI['BASE']['main'](CLI['workload'])

#!/usr/bin/env python3
"""Larger complete disk-saving CPU/CUDA validation using retained s13 evidence."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-client-s13/run.py'))
CLI=PREVIOUS['CLI']
CONFIG=dict(PREVIOUS['CONFIG'],host_limit=64<<20,backends=['cpu','cuda'],
    reference_results='streaming-client-s13/runs/cpu-01/results.json',
    reference_results_sha256='a0b3efdb2922588bcc16647585faa06c19d370c34adb1d73c2f864e931929453',
    reference_job_id='94092',reference_profile_sha256='fe2b020eec07d98cfa1399395735d0f52080c0f6c696e8db0dd3d9d083d1924b',
    schedules=[dict(prefix='conservative-',disk_mode='reuse',record_packing='byte',field_packing='native',bucket_bytes=32768,tag_bytes=65536,fuse_levels=7),
               dict(prefix='batched-',disk_mode='reuse',record_packing='byte',field_packing='native',bucket_bytes=131072,tag_bytes=4<<20,fuse_levels=7)])
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['HERE']=HERE
CLI['BASE']['main'].__globals__['BUDGET']=dict(CLI['BASE']['main'].__globals__['BUDGET'],GPUs=1)

if __name__=='__main__':CLI['BASE']['main'](CLI['workload'])

#!/usr/bin/env python3
"""GPU-only compact s14 within the old new-data/deadline limits, borrowing code."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-client-s14/run.py'))
CLI=PREVIOUS['CLI']
CONFIG=dict(PREVIOUS['CONFIG'],backends=['cuda'],borrow_code=True,cli_seconds=600,
    fixture_checks='^TestStreaming(SeededPacking|HistoricalPackedFixture|BorrowedPackedFixture)$',
    schedules=[dict(prefix='disk-',disk_mode='reuse',record_packing='byte',field_packing='native',bucket_bits=12,bucket_bytes=65536,tag_bytes=4<<20,fuse_levels=10)])
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['HERE']=HERE
CLI['BASE']['main'].__globals__['BUDGET']=dict(CLI['BASE']['main'].__globals__['BUDGET'],GPUs=1,cache_GiB=2,worker_seconds=600,controller_seconds=1200,scheduler_seconds=1800)

if __name__=='__main__':CLI['BASE']['main'](CLI['workload'])

#!/usr/bin/env python3
"""Prepared complete s15 GPU streaming; new storage/deadline admission required."""
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
PREVIOUS = runpy.run_path(str(ROOT / 'experiments/streaming-disk-s14-gpu/run.py'))
CLI = PREVIOUS['CLI']
CONFIG = dict(PREVIOUS['CONFIG'], s=15, k=216914047, n=1073741824,
    code_sha256='59f223d593a3706de5d6692bff9b8378b34a07936a7bf33d4fca2382e20335a3',
    origin='parallel-s15/s15-m2-t5', provenance='parallel-s15/initial/results.json',
    oracle_sha256='bddc120cd9fc2d8c29743a2f9b83a17cb104f256d7e2fbc7e809533658373a2e',
    fixture_checks='^TestStreamingSeededPacking$', host_limit=2<<30, cli_seconds=3600,
    prefix_fuse_levels=10,
    schedules=[dict(prefix='disk-', disk_mode='reuse', record_packing='byte',
        field_packing='native', bucket_bits=12, bucket_bytes=256<<10,
        tag_bytes=4<<20, fuse_levels=9)])
CLI['workload'].__globals__['CONFIG'] = CONFIG
CLI['BASE']['main'].__globals__['HERE'] = HERE
CLI['BASE']['main'].__globals__['BUDGET'] = dict(
    CLI['BASE']['main'].__globals__['BUDGET'], cache_GiB=12,
    worker_seconds=3600, controller_seconds=4500, scheduler_seconds=5400)

if __name__ == '__main__':
    CLI['BASE']['main'](CLI['workload'])

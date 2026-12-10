#!/usr/bin/env python3
"""Prepared complete s15 CPU streaming; longer deadline admission required."""
from pathlib import Path
import runpy
import shutil

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
PREVIOUS = runpy.run_path(str(ROOT / 'experiments/streaming-s15-integration/run.py'))
CLI = PREVIOUS['CLI']
CONFIG = dict(PREVIOUS['CONFIG'], backends=['cpu'], cli_seconds=10800,
    schedules=[dict(prefix='disk-', disk_mode='reuse', record_packing='byte',
        field_packing='native', bucket_bits=12, bucket_bytes=256<<10,
        tag_bytes=4<<20, fuse_levels=9)])
CLI['workload'].__globals__['CONFIG'] = CONFIG
CLI['BASE']['main'].__globals__['HERE'] = HERE
CLI['BASE']['main'].__globals__['BUDGET'] = dict(
    CLI['BASE']['main'].__globals__['BUDGET'], GPUs=0,
    worker_seconds=10800, controller_seconds=14400, scheduler_seconds=18000)


def workload(run, source, cache, out, record, env, go):
    assert shutil.disk_usage(cache).free >= 12<<30, 'free cache space below proposed cap'
    CLI['workload'](run, source, cache, out, record, env, go)
    record['scope'] = 'Complete profiled s15 CPU-only streaming encoding and ordinary-build recovery, sealed 94536 input/oracle/profile reused, original code borrowed read-only. Same disk/tile/bucket options as GPU integration94621. Historical native oracle shares arithmetic. Warm HPC NFS, no CUDA build/allocation, no preprocessing/reference encoding/input generation, no full s16-18/laptop/SSD/physical-peak result.'


if __name__ == '__main__':
    CLI['BASE']['main'](workload)

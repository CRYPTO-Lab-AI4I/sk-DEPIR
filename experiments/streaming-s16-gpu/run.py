#!/usr/bin/env python3
"""Prepared complete s16 GPU streaming; expanded disk/time admission required."""
from pathlib import Path
import runpy
import shutil

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
PREVIOUS = runpy.run_path(str(ROOT / 'experiments/streaming-disk-s15-gpu/run.py'))
CLI = PREVIOUS['CLI']
CONFIG = dict(PREVIOUS['CONFIG'], s=16, k=918672421, n=4294967296,
    code_sha256='f33dc66cb3b616697866a298ad04dd3d4853fb98bf840f3c81976955bc895874',
    origin='gpu-preparation/s16-m2-t5', provenance='gpu-preparation/runs/actual-01/results.json',
    oracle_name=None, oracle_sha256='1c68bfe60f3914b06e31995afc67d5bb3d0a6776c4750af836f8c9794ee18bb9',
    oracle_source=dict(results='cached-s16-encoding/runs/encoding-01/results.json',
        results_sha256='5f7e0162b0e4dad82dbb3869b3fc3e1f58eb20bc36ef4fff2247deef70b4e9a7',
        path='cached-s16-encoding/encoding-01/encoding/word-packed.bin', cache_key='encoding/word-packed.bin'),
    reference_environment='HPC', reference_seconds=900, cli_seconds=14400,
    fixture_checks='^TestStreaming(SeededPacking.*|HistoricalPackedFixture|BorrowedPackedFixture)$',
    prefix_fuse_levels=9,
    schedules=[dict(prefix='disk-', disk_mode='reuse', record_packing='byte',
        field_packing='native', bucket_bits=12, bucket_bytes=256<<10,
        tag_bytes=4<<20, fuse_levels=8, cuda_library='libliftrs-cuda.so')])
CLI['workload'].__globals__['CONFIG'] = CONFIG
CLI['BASE']['main'].__globals__['HERE'] = HERE
CLI['BASE']['main'].__globals__['BUDGET'] = dict(
    CLI['BASE']['main'].__globals__['BUDGET'], cache_GiB=48,
    worker_seconds=14400, controller_seconds=18000, scheduler_seconds=21600)


def workload(run, source, cache, out, record, env, go):
    assert shutil.disk_usage(cache).free >= 48<<30, 'free cache space below proposed cap'
    CLI['workload'](run, source, cache, out, record, env, go)
    record['scope'] = 'Complete profiled s16 GPU streaming encoding and ordinary-build recovery, existing HPC code borrowed and separately sealed historical native output copied as benchmark oracle. Seed71 input generated in bounded buffers, no preprocessing/reference encoding. Warm HPC NFS, shared native arithmetic oracle; no CPU full s16 streaming/laptop/SSD/physical-peak result.'


if __name__ == '__main__':
    CLI['BASE']['main'](workload)

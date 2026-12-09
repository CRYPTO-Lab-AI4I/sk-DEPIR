#!/usr/bin/env python3
"""Larger output chunks at unchanged queue RAM, serialized slots and work bound."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-disk-s14-gpu/run.py'))
CLI=PREVIOUS['CLI']
CONFIG=dict(PREVIOUS['CONFIG'],fixture_checks=None,oracle_name=None,
    reference_results='streaming-disk-s14-gpu/runs/disk-01/results.json',
    reference_results_sha256='8137048ad78ea66c329ee2ff504170feab11c6f76428b1119c5cc23b3c96f4b5',
    reference_job_id='94483',reference_profile_sha256='1c80d0b48f87e074ff9be8edf40c8ad30657750cd8de86d5a088758ca0c08f45',
    reference_profile_kind='Historical retained-output checks and seeded-input preparation; no reference encoding or current-job allocation',
    schedules=[dict(prefix='b10-',disk_mode='reuse',record_packing='byte',field_packing='native',bucket_bits=10,bucket_bytes=256<<10,tag_bytes=4<<20,fuse_levels=10)])
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['HERE']=HERE

if __name__=='__main__':CLI['BASE']['main'](CLI['workload'])

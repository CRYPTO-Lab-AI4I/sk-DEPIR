#!/usr/bin/env python3
"""Inspect the genuine s15 header with the shared retained ordinary CLI check."""
import json
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]

if __name__ == '__main__':
    result = runpy.run_path(str(ROOT / 'experiments/streaming-disk-s14-gpu/preflight.py'))['check'](HERE / 'run.py')
    p = result['plan']
    assert p['WorkspaceBytes'] == 5<<30 and p['PackedOutputBytes'] == 1920<<20
    (HERE / 'preflight.json').write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(host_MiB=p['EncodingHostBytes']/2**20, work_GiB=p['WorkspaceBytes']/2**30, device_plan_MiB=p['DeviceBytes']/2**20)))

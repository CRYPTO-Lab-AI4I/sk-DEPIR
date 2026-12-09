#!/usr/bin/env python3
"""Reuse the verified s14 header-only capacity check for the new bucket preset."""
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]

if __name__=='__main__':
    result=runpy.run_path(str(ROOT/'experiments/streaming-disk-s14-gpu/preflight.py'))['check'](HERE/'run.py')
    p=result['plan'];assert p['Options']['Output']['BucketBits']==10 and p['Options']['Output']['BucketBytes']==256<<10
    (HERE/'preflight.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(dict(host_MiB=p['EncodingHostBytes']/2**20,work_GiB=p['WorkspaceBytes']/2**30,device_plan_MiB=p['DeviceBytes']/2**20)))

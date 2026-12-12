#!/usr/bin/env python3
"""Verify s17 source/plugin/packed output/recovery with the selected preset."""
from pathlib import Path
import hashlib
import json
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]

if __name__=='__main__':
    receipt=json.loads((HERE/'submission.json').read_text())
    study=runpy.run_path(str(HERE/'run.py'))
    study['configure'](packed=receipt['field_packing']=='byte',gpu_blocks=receipt.get('gpu_blocks',False))
    r=json.loads((HERE/'runs'/receipt['name']/'results.json').read_text())
    for item in r['libraries'].values():
        path=Path(item['path'])
        assert path.stat().st_size==item['bytes'] and item['source_revision']==r['revision']
        with path.open('rb') as stream:assert hashlib.file_digest(stream,'sha256').hexdigest()==item['sha256']
    runpy.run_path(str(ROOT/'experiments/streaming-client-cli/analyze.py'))['analyze'](
        HERE,receipt['name'],receipt['job_id'],study['CONFIG'])

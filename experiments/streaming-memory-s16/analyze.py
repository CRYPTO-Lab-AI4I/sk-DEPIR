#!/usr/bin/env python3
"""Independent complete source/file/output audit for the selected backend."""
import argparse
import hashlib
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('backend',choices=['cpu','cuda']);args=p.parse_args()
    receipt=json.loads((HERE/('submission-'+args.backend+'-01.json')).read_text())
    study=runpy.run_path(str(HERE/'run.py'));study['configure'](args.backend)
    record=json.loads((HERE/'runs'/receipt['name']/'results.json').read_text())
    for item in record.get('libraries',{}).values():
        path=Path(item['path']);assert path.stat().st_size==item['bytes'] and item['source_revision']==record['revision']
        with path.open('rb') as f:assert hashlib.file_digest(f,'sha256').hexdigest()==item['sha256']
    runpy.run_path(str(ROOT/'experiments/streaming-client-cli/analyze.py'))['analyze'](HERE,receipt['name'],receipt['job_id'],study['CONFIG'])

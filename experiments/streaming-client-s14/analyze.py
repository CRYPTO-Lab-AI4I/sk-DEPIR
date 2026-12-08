#!/usr/bin/env python3
"""Verify CPU or GPU s14 with the shared source/oracle/commit/guard evidence analyzer."""
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
if __name__=='__main__':
    import json,sys
    name=sys.argv[1] if len(sys.argv)>1 else "cpu-01"
    receipt=json.loads((HERE/('submission-'+name+'.json')).read_text())
    config=runpy.run_path(str(HERE/('run-gpu.py'if name.startswith('gpu')else 'run.py')))['CONFIG']
    runpy.run_path(str(ROOT/'experiments/streaming-client-cli/analyze.py'))['analyze'](HERE,name,receipt['job_id'],config)

#!/usr/bin/env python3
"""Verify fused s10 schedules with the shared source/oracle/commit/guard evidence analyzer."""
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
if __name__=='__main__':
    import json
    receipt=json.loads((HERE/'submission-fusion-01.json').read_text())
    config=runpy.run_path(str(HERE/'run.py'))['CONFIG']
    runpy.run_path(str(ROOT/'experiments/streaming-client-cli/analyze.py'))['analyze'](HERE,'fusion-01',receipt['job_id'],config)

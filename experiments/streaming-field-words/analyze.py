#!/usr/bin/env python3
"""Use shared paired-source/work/payload checks for the typed-field experiment."""
from pathlib import Path
import json
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]

if __name__ == '__main__':
    job = json.loads((HERE / 'submission.json').read_text())['job_id']
    assert 'PASS: TestStreamingFieldWordsIO' in (HERE / 'runs/words-01/codec-checks.log').read_text()
    runpy.run_path(str(ROOT / 'experiments/streaming-field-codec/analyze.py'))['analyze'](HERE, 'words-01', job)

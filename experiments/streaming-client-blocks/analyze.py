#!/usr/bin/env python3
"""Verify complete codeword/source/recipe/commit/recovery and selected block mode."""
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]

if __name__=='__main__':
 receipt=json.loads((HERE/'submission.json').read_text())
 config=runpy.run_path(str(HERE/'run.py'))['CONFIG']
 runpy.run_path(str(ROOT/'experiments/streaming-client-cli/analyze.py'))['analyze'](HERE,receipt['name'],receipt['job_id'],config)

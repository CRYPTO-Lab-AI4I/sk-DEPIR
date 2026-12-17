#!/usr/bin/env python3
"""Check shared immutable sources/plugin/payload seals and paired window evidence."""
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
if __name__ == '__main__':
    suite = runpy.run_path(str(HERE / 'run.py'))
    shared = runpy.run_path(str(HERE.parents[1] / 'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    shared.__globals__.update(HERE=HERE, summarize=suite['summarize'])
    shared(limitations='Window assembly/update clocks include CPU checks and GPU transfers;no private-file/decode/full-transform/full-encoding timing. Two opposite-order samples are not a statistical bound. Explicit union API only,existing encoder defaults unchanged.')

#!/usr/bin/env python3
"""Verify configuration selection evidence and unchanged encoding integration."""
import hashlib
import json
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]


def main():
    receipt = json.loads((HERE / 'submission.json').read_text())
    out = ROOT / receipt['results']
    record = json.loads((out / 'results.json').read_text())
    suite = runpy.run_path(str(HERE / 'run.py'))
    path = out / 'forecast-selection.json'
    assert hashlib.sha256(path.read_bytes()).hexdigest() == record['forecast_selection_sha256']
    for name, digest in record['forecast_inputs'].items():
        assert hashlib.sha256(Path(name).read_bytes()).hexdigest() == digest
    refs = json.loads((suite['FORECAST'] / 'codec-selection.json').read_text())
    rows = suite['verify_forecast'](json.loads(path.read_text()), refs)
    assert rows == record['forecast_selection']
    shared = runpy.run_path(str(ROOT / 'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    shared.__globals__.update(HERE=HERE, summarize=lambda rows, labels: suite['verify'](rows))
    shared(limitations='Shared selection,30 existing forecast metadata replays and tiny independent CPU/GPU streamed output. Encoding arithmetic unchanged;synthetic cache fixture timings are validation costs,not full-size runtime/RSS evidence.')


if __name__ == '__main__':
    main()

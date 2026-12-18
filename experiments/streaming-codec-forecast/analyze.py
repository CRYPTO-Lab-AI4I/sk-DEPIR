#!/usr/bin/env python3
"""Verify frozen forecast arithmetic, exported configurations and saved controls."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]


def main():
    receipt = json.loads((HERE / 'submission.json').read_text())
    out = ROOT / receipt['results']
    result = json.loads((out / 'results.json').read_text())
    assert result['status'] == 'passed' and result['job_id'] == receipt['job_id']
    assert result['revision'] == receipt['revision']
    assert len(result['commands']) == 6
    assert all(c['exit_code'] == 0 and c['guard'] is None for c in result['commands'])
    assert hashlib.sha256(Path(result['binary']['path']).read_bytes()).hexdigest() == result['binary']['sha256']
    snapshot = runpy.run_path(str(ROOT / 'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory() as temp:
        assert snapshot(result['revision'], Path(temp)) == result['source_sha256']
    for path, digest in result['payloads'].items():
        assert hashlib.sha256((out / path).read_bytes()).hexdigest() == digest, path
    suite = runpy.run_path(str(HERE / 'run.py'))
    grids = {name: json.loads((out / 'runs' / name / 'grid.json').read_text())
             for name, *_ in suite['COHORTS']}
    old_path = ROOT / 'experiments/streaming-complete-forecast/runs/forecast-08/grid.json'
    assert hashlib.sha256(old_path.read_bytes()).hexdigest() == result['go_control_sha256']
    rows = suite['compare'](grids, json.loads(old_path.read_text()))
    assert rows == json.loads((out / 'comparison.json').read_text())
    assert suite['select_cohorts'](out) == json.loads((out / 'codec-selection.json').read_text())
    for name in grids:
        record = json.loads((out / 'runs' / name / 'results.json').read_text())
        assert record['revision'] == result['revision'] and record['status'] == 'passed'
        for path, digest in record['source_sha256'].items():
            assert digest == result['source_sha256'][path]
        for path, seal in record['sources'].items():
            blob = (ROOT / path).read_bytes()
            assert len(blob) == seal['bytes'] and hashlib.sha256(blob).hexdigest() == seal['sha256']
    analysis = dict(status='verified', job_id=result['job_id'], revision=result['revision'],
        rows=rows, controller_seconds=result['elapsed_seconds'],
        source_files=len(result['source_sha256']), sealed_payloads=len(result['payloads']),
        go_control_rows=135, zero_gain_control_rows=27,
        scope='Conditional Taylor-only codec forecasts and exact config replay,not measured encoding speedups.')
    (out / 'analysis.json').write_text(json.dumps(analysis, indent=2) + '\n')
    print(json.dumps(analysis, indent=2))


if __name__ == '__main__':
    main()

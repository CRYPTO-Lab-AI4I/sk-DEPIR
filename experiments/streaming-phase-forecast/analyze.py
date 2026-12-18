#!/usr/bin/env python3
"""Verify scenario controls, immutable models and retained configuration choices."""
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
    assert all(c['exit_code'] == 0 and c['guard'] is None for c in result['commands'])
    snapshot = runpy.run_path(str(ROOT / 'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory() as temp:
        assert snapshot(result['revision'], Path(temp)) == result['source_sha256']
    assert hashlib.sha256(Path(result['binary']['path']).read_bytes()).hexdigest() == result['binary']['sha256']
    for path, digest in result['payloads'].items():
        assert hashlib.sha256((out / path).read_bytes()).hexdigest() == digest, path
    for group in ('phase_evidence', 'old_grids'):
        for path, digest in result[group].items():
            assert hashlib.sha256(Path(path).read_bytes()).hexdigest() == digest
    suite = runpy.run_path(str(HERE / 'run.py'))
    grids = {name: json.loads((out / 'runs' / name / 'grid.json').read_text()) for name, *_ in suite['COHORTS']}
    previous = ROOT / 'experiments/streaming-codec-forecast/runs/cohorts-01/runs'
    old = {name: json.loads((previous / name / 'grid.json').read_text()) for name in ('go', 'native', 'native-decode')}
    assert suite['controls'](grids, old) == result['controls']
    for name in grids:
        record = json.loads((out / 'runs' / name / 'results.json').read_text())
        assert record['revision'] == result['revision'] and record['status'] == 'passed'
        for path, digest in record['source_sha256'].items():
            assert digest == result['source_sha256'][path]
        for path, seal in record['sources'].items():
            blob = (ROOT / path).read_bytes()
            assert len(blob) == seal['bytes'] and hashlib.sha256(blob).hexdigest() == seal['sha256']
    rows = json.loads((out / 'forecast-selection.json').read_text())
    assert len(rows) == 30
    analysis = dict(status='verified', job_id=result['job_id'], revision=result['revision'],
        source_files=len(result['source_sha256']), sealed_payloads=len(result['payloads']),
        controller_seconds=result['elapsed_seconds'], controls=result['controls'], rows=rows,
        scope='Component-informed explicit scenarios/exact configuration replay;not full encoding measurements or confidence bounds.')
    (out / 'analysis.json').write_text(json.dumps(analysis, indent=2) + '\n')
    print(json.dumps(analysis, indent=2))


if __name__ == '__main__':
    main()

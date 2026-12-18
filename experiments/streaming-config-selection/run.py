#!/usr/bin/env python3
"""Retain calibrated smaller-RAM plans; verify metadata and tiny CPU/GPU output."""
import hashlib
import json
from pathlib import Path
import runpy
import sys

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
COMMON = runpy.run_path(str(ROOT / 'experiments/streaming-taylor-sources/run.py'))
BASE = COMMON['BASE']
FORECAST = ROOT / 'experiments/streaming-codec-forecast/runs/cohorts-01'
QUICK = '^TestStreamingRange(ConfigSelection(Errors)?|Configuration.*|PolicyErrors|MemoryRanking)$'
NUMERICAL = 'TestStreamingRangeConfigSelectionGate'


def verify(rows):
    assert len(rows) == 2 and [r['backend'] for r in rows] == ['cpu', 'cuda']
    assert len({r['sha256'] for r in rows}) == 1
    for r in rows:
        assert r['selected_configuration'] == 1 and r['selected_pool_bytes'] == 384
        assert r['committed'] and r['canonical_matches']
        assert r['selection_seconds'] > 0 and r['api_seconds'] >= r['encoding_seconds'] > 0
        assert 0 <= r['owned_device_bytes'] <= 512 << 20
        assert (r['owned_device_bytes'] == 0) == (r['backend'] == 'cpu')
    return rows


def verify_forecast(rows, references):
    assert len(rows) == 30
    reference = {(r['group'], r['available']): r['choices'][0]['seconds'] for r in references}
    previous = {}
    for r, key in zip(rows, [(s, a, ram) for s in (16, 17, 18)
                             for a in ('cpu-only', 'gpu-available') for ram in (16, 24, 32, 48, 64)]):
        assert (r['s'], r['available'], r['RAM_GiB']) == key and r['configurations'] == 15
        seconds = r['choice']['Estimate']['Seconds']
        group = f's{r["s"]}-{r["RAM_GiB"]}GiB', r['available']
        assert 0 < seconds <= reference[group] + 1e-8
        assert seconds <= previous.get(key[:2], float('inf')) + 1e-8
        previous[key[:2]] = seconds
        plan = r['choice']['Plan']
        budget = r['choice']['Budget']
        assert budget['Memory']['TotalBytes'] == r['RAM_GiB'] << 30
        assert plan['HostBytes'] + budget['Memory']['HeadroomBytes'] + budget['TransportBytes'] <= budget['Memory']['TotalBytes']
        if budget['LocalFileBytes']:
            assert plan['LocalFileBytes'] <= budget['LocalFileBytes']
        if r['available'] == 'cpu-only':
            assert plan['Numerical']['Options']['Backend'] == 'cpu'
    return rows


def before(run, source, cache, out, record, env, go, binary):
    run('forecast-evidence', [sys.executable, '-B', ROOT / 'experiments/streaming-codec-forecast/analyze.py'], ROOT, 30)
    paths = [FORECAST / 'results.json', FORECAST / 'codec-selection.json',
             *FORECAST.glob('runs/*/selection-s*.json')]
    record['forecast_inputs'] = {str(p): hashlib.sha256(p.read_bytes()).hexdigest() for p in paths}
    env.update(PIR_SELECTION_FORECAST_DIR=str(FORECAST), PIR_SELECTION_FORECAST_OUT=str(out))
    run('forecast-selection', [go, 'test', './encoding/liftrs-shared', '-run',
        '^TestStreamingRangeConfigSelectionForecast$', '-count=1', '-timeout=90s', '-v'], source, 120)
    references = json.loads((FORECAST / 'codec-selection.json').read_text())
    path = out / 'forecast-selection.json'
    record['forecast_selection'] = verify_forecast(json.loads(path.read_text()), references)
    record['forecast_selection_sha256'] = hashlib.sha256(path.read_bytes()).hexdigest()
    for name, digest in record['forecast_inputs'].items():
        assert hashlib.sha256(Path(name).read_bytes()).hexdigest() == digest, name


COMMON['workload'].__globals__.update(QUICK=QUICK, ORDINARY=QUICK, verify=verify,
    NUMERICAL=NUMERICAL, NUMERICAL_SECONDS=45, LABEL='config-selection', BEFORE_NUMERICAL=before)
BASE['main'].__globals__['HERE'] = HERE


def workload(run, source, cache, out, record, env, go):
    COMMON['workload'](run, source, cache, out, record, env, go)
    record['scope'] = ('Shared explicit SelectStreamingRangeClient compares15 trusted forecast configs '
        'under current RAM/headroom/transport/disk while retaining prior principal caps. '
        '30 CPU-only/GPU-available budget cases must preserve faster known fitting prices. '
        'Two tiny independent CPU/GPU canonical streamed outputs exercise actual selected-client '
        'encoding,commit and unchanged caps/models. Arithmetic/upload protocol unchanged; '
        'no new full encoding,performance claim or API default.')


if __name__ == '__main__':
    COMMON['CHECK'](QUICK, QUICK, NUMERICAL)
    BASE['main'](workload)

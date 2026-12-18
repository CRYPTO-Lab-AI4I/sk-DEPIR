#!/usr/bin/env python3
"""Compose verified phase evidence into separate, explicit forecast scenarios."""
import datetime
import hashlib
import json
from pathlib import Path
import runpy
import sys

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
BASE = runpy.run_path(str(ROOT / 'experiments/streaming-batch-cpu/run.py'))
BASE['main'].__globals__.update(HERE=HERE, BUDGET=dict(BASE['BUDGET'], cpus=4))
CODEC = runpy.run_path(str(ROOT / 'experiments/streaming-codec-forecast/run.py'))
RAM = [16, 24, 32, 48, 64]
# Native scalar remains a control. Native layout must dominate its matched
# resource/cost choices before the three-cohort,15-config portfolio excludes it.
COHORTS = (
    ('legacy-go', 'go', .5, 'scalar', .5, 'legacy', [24]),
    ('legacy-native', 'native', .5, 'scalar', .5, 'legacy', [24]),
    ('go', 'go', .93, 'scalar', .5, 'residual-native', RAM),
    ('native-scalar', 'native', .93, 'scalar', .5, 'residual-native', RAM),
    ('native-decode', 'native-decode', .93, 'scalar', .5, 'residual-native', RAM),
    ('native', 'native', .93, 'native', .5, 'residual-native', RAM),
    ('layout-zero', 'native', .93, 'native', 0, 'residual-native', [24]),
)


def controls(grids, old):
    key = lambda r: (r['s'], r['backend'], r['family'], r['RAM_GiB'], r['reserve_percent'])
    seconds = lambda r: r['nominal_choice']['Estimate']['Seconds']
    for name, previous in (('legacy-go', 'go'), ('legacy-native', 'native')):
        prior = {key(r): r for r in old[previous]}
        assert len(grids[name]) == 27
        for r in grids[name]:
            assert abs(seconds(r)-seconds(prior[key(r)])) < 1e-8, (name, key(r))
    scalar = {key(r): r for r in grids['native-scalar']}
    assert len(scalar) == len(grids['native']) == 135
    for r in grids['native']:
        base = scalar[key(r)]
        assert seconds(r) <= seconds(base)+1e-8
        a, b = r['nominal_choice']['Plan'], base['nominal_choice']['Plan']
        assert a['HostBytes'] == b['HostBytes'] and a['LocalFileBytes'] == b['LocalFileBytes']
        assert a['Numerical']['DeviceBytes'] == b['Numerical']['DeviceBytes']
        if r['s'] == 16 or r['family'] == 'native':
            assert abs(seconds(r)-seconds(base)) < 1e-8
        else:
            assert a['Numerical']['Options']['VectorLayout'] == 'native'
        assert r['layout_full_gain_seconds'] <= seconds(r)+1e-8 <= r['layout_zero_gain_seconds']+1e-8
    assert len(grids['layout-zero']) == 27
    for r in grids['layout-zero']:
        assert abs(seconds(r)-seconds(scalar[key(r)])) < 1e-8
    # Scalar GPU costs do not inherit CPU native-share/cache-composition changes.
    for cohort, previous in (('go', 'go'), ('native-scalar', 'native'), ('native-decode', 'native-decode')):
        prior = {key(r): r for r in old[previous]}
        for r in grids[cohort]:
            if r['backend'] == 'cuda' or r['s'] == 16:
                assert abs(seconds(r)-seconds(prior[key(r)])) < 1e-8
    return dict(legacy_rows=54, zero_layout_rows=27, dominance_rows=135,
                scope='Exact model/resource controls,not measured full encoding or unconditional layout dominance.')


def workload(run, source, cache, out, record, env, go):
    env.update(CGO_ENABLED='0', GOMAXPROCS='2')
    def unchanged_sources():
        for name, digest in record['source_sha256'].items():
            assert hashlib.sha256((ROOT / name).read_bytes()).hexdigest() == digest, name
    unchanged_sources()
    record['phase_evidence'] = {}
    for experiment, name in (('streaming-vector-phase', 'phases-01'), ('streaming-vector-layout', 'layout-01')):
        run(experiment, [sys.executable, '-B', ROOT / 'experiments' / experiment / 'analyze.py'], ROOT, 30)
        p = ROOT / 'experiments' / experiment / 'runs' / name / 'results.json'
        record['phase_evidence'][str(p)] = hashlib.sha256(p.read_bytes()).hexdigest()
        if experiment == 'streaming-vector-phase':
            cases = json.loads(p.read_text())['cases']
            shares = {}
            for s in (17, 18):
                samples = [v['file_phase'] for r in cases if r['s'] == s and r['cpu_arithmetic'] == 'portable'
                           for v in r['samples'] if v['backend'] == 'cpu']
                shares[s] = sum(v['callback_seconds'] for v in samples) / sum(v['phase_seconds'] for v in samples)
            assert .93 <= min(shares.values())
            record['reference_native_shares'] = shares
    run('model-tests', [sys.executable, '-B', '-m', 'unittest', 'discover', '-s',
        source / 'experiments/streaming-complete-forecast', '-p', 'test_model.py'], source, 30)
    binary = cache / 'forecast.test'
    run('model-build', [go, 'test', '-c', '-o', binary, './encoding/liftrs-shared'], source, 180)
    record['binary'] = dict(path=str(binary), sha256=hashlib.sha256(binary.read_bytes()).hexdigest())
    record['cohorts'] = []
    for index, (name, codec, share, layout, transfer, composition, ram) in enumerate(COHORTS):
        unchanged_sources()
        run(name, [sys.executable, '-B', source / 'experiments/streaming-codec-forecast/invoke.py',
            '--source', source, '--data', ROOT, '--output', out, '--revision', record['revision'],
            '--cohort', name, '--codec', codec, '--native-phase-share', share,
            '--layout', layout, '--layout-transfer', transfer, '--cache-composition', composition,
            '--ram-gib', *ram], source, 180)
        unchanged_sources()
        record['cohorts'].append(name)
        (out / 'results.json').write_text(json.dumps(record, indent=2) + '\n')
        print(json.dumps(dict(utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),
            phase='phase-forecast', event='progress', completed=index+1, total=len(COHORTS), unit='cohorts')), flush=True)
    grids = {name: json.loads((out / 'runs' / name / 'grid.json').read_text()) for name, *_ in COHORTS}
    previous = ROOT / 'experiments/streaming-codec-forecast/runs/cohorts-01/runs'
    old = {name: json.loads((previous / name / 'grid.json').read_text()) for name in ('go', 'native', 'native-decode')}
    record['controls'] = controls(grids, old)
    record['old_grids'] = {str(previous / name / 'grid.json'): hashlib.sha256((previous / name / 'grid.json').read_bytes()).hexdigest() for name in old}
    selected = CODEC['select_cohorts'](out)
    (out / 'cohort-selection.json').write_text(json.dumps(selected, indent=2) + '\n')
    env.update(PIR_SELECTION_FORECAST_DIR=str(out), PIR_SELECTION_FORECAST_OUT=str(out),
               PIR_SELECTION_FORECAST_COHORTS='go,native,native-decode')
    run('retained-selection', [go, 'test', './encoding/liftrs-shared', '-run',
        '^TestStreamingRangeConfigSelectionForecast$', '-count=1', '-timeout=90s', '-v'], source, 120)
    rows = json.loads((out / 'forecast-selection.json').read_text())
    assert len(rows) == 30
    reference = {(r['group'], r['available']): r['choices'][0]['seconds'] for r in selected}
    for r in rows:
        assert r['choice']['Estimate']['Seconds'] <= reference[(f's{r["s"]}-{r["RAM_GiB"]}GiB', r['available'])]+1e-8
    for name, *_ in COHORTS:
        for p in (out / 'runs' / name).glob('selection-s*.json'):
            c = json.loads(p.read_text())
            assert len(c['Variants']) <= 16 and len(c['Model']['Cases']) <= 128
    record['scope'] = ('621 offline scenarios;legacy50% controls,residual-native93% warm component-informed '
        'CPU scenario and half-transferred64MiB layout-only gains. Scalar native control retained;'
        'modeled dominance required before15-config portfolio selection. 30 admitted retained '
        'CPU/GPU-available budget choices. No numerical encoding,GPU allocation or API default.')
    record['payloads'] = {str(p.relative_to(out)): hashlib.sha256(p.read_bytes()).hexdigest()
        for p in out.rglob('*') if p.is_file() and p.name not in ('results.json', 'progress.jsonl')}


if __name__ == '__main__':
    BASE['main'](workload)

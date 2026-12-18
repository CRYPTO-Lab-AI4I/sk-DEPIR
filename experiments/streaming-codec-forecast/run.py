#!/usr/bin/env python3
"""Offline codec/RAM hypotheses and exact public configuration replay; no GPU."""
import hashlib
import datetime
import json
from pathlib import Path
import runpy
import sys

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
BASE = runpy.run_path(str(ROOT / 'experiments/streaming-batch-cpu/run.py'))
BASE['main'].__globals__.update(HERE=HERE, BUDGET=dict(BASE['BUDGET'], cpus=4))
COHORTS = (('go', 'go', .5, [16, 24, 32, 48, 64]),
           ('native', 'native', .5, [16, 24, 32, 48, 64]),
           ('native-decode', 'native-decode', .5, [16, 24, 32, 48, 64]),
           ('native-zero', 'native', 0, [24]))


def compare(grids, earlier):
    """Keep old-price and zero-gain controls; never turn a hypothesis into a run."""
    key = lambda r: (r['s'], r['backend'], r['family'], r['RAM_GiB'], r['reserve_percent'])
    old = {key(r): r for r in earlier}
    control = {key(r): r for r in grids['go']}
    assert len(control) == len(old) == 135
    seconds = lambda r: r['nominal_choice']['Estimate']['Seconds']
    for k, row in control.items():
        assert abs(seconds(row) - seconds(old[k])) < 1e-8, ('Go control', k)
    assert len(grids['native-zero']) == 27
    for row in grids['native-zero']:
        assert abs(seconds(row) - seconds(control[key(row)])) < 1e-8, ('zero codec control', key(row))
    output = []
    for mode in ('native', 'native-decode'):
        assert len(grids[mode]) == 135
        for row in grids[mode]:
            base = control[key(row)]
            assert row['budget'] == base['budget']
            chosen = row['nominal_choice']['Plan']
            previous = base['nominal_choice']['Plan']
            assert chosen['LocalFileBytes'] == previous['LocalFileBytes']
            assert chosen['HostBytes'] == previous['HostBytes']
            if row['s'] == 16 or row['family'] == 'native':
                assert seconds(row) == seconds(base), ('unmeasured path gained', key(row))
                assert not chosen['Numerical']['Options'].get('FieldCodec')
            else:
                assert chosen['Numerical']['Options']['FieldCodec'] == mode
                assert row['codec_full_gain_seconds'] <= seconds(row) <= row['codec_zero_gain_seconds']
            if row['reserve_percent'] == 20:
                output.append(dict(s=row['s'], backend=row['backend'], family=row['family'],
                    RAM_GiB=row['RAM_GiB'], codec=mode,
                    go_seconds=seconds(base), nominal_seconds=seconds(row),
                    codec_zero_seconds=row['codec_zero_gain_seconds'],
                    codec_full_seconds=row['codec_full_gain_seconds'],
                    phase_ratio=row['codec_phase_ratio'],
                    private_work_bytes=chosen['LocalFileBytes']))
    return output


def select_cohorts(out, cohorts=('go', 'native', 'native-decode')):
    """Compare fixed-budget public configs without enlarging runtime search caps.

    Each cohort already used the same public planner/ranker. Choosing among its
    completed fixed-budget results preserves exact mode keys and the existing
    16-variant/128-case limits. This remains an opt-in projected recommendation.
    """
    groups = {}
    for mode in cohorts:
        rows = json.loads((out / 'runs' / mode / 'selection.json').read_text())
        assert len(rows) == 30
        for row in rows:
            key = row['group'], row['available']
            groups.setdefault(key, []).append(dict(
                cohort=mode, config='runs/' + mode + '/' + row['config'],
                seconds=row['choice']['Estimate']['Seconds']))
    assert len(groups) == 30 and all(len(v) == 3 for v in groups.values())
    return [dict(group=group, available=available, choices=sorted(values, key=lambda x: x['seconds']),
                 scope='Opt-in fixed-budget projection,not measured fastest hardware configuration.')
            for (group, available), values in sorted(groups.items())]


def workload(run, source, cache, out, record, env, go):
    env.update(CGO_ENABLED='0', GOMAXPROCS='2')
    # Numerical/model execution uses the snapshot. The established analyzers need
    # the live shared evidence tree and Git object store; reject changed analyzer
    # sources before/after each cohort rather than silently mixing revisions.
    def check_sources():
        for name, digest in record['source_sha256'].items():
            assert hashlib.sha256((ROOT / name).read_bytes()).hexdigest() == digest, name
    check_sources()
    run('model-tests', [sys.executable, '-B', '-m', 'unittest', 'discover', '-s',
        source / 'experiments/streaming-complete-forecast', '-p', 'test_model.py'], source, 30)
    # Warm the ordinary Go toolchain/package cache under a build-sized deadline.
    # Each subsequent forecast's short test timeout then covers metadata work,
    # rather than accidentally imposing that timeout on a cold compiler build.
    binary = cache / 'forecast.test'
    run('model-build', [go, 'test', '-c', '-o', binary, './encoding/liftrs-shared'], source, 180)
    record['binary'] = dict(path=str(binary), sha256=hashlib.sha256(binary.read_bytes()).hexdigest())
    record['cohorts'] = []
    for index, (name, codec, transfer, ram) in enumerate(COHORTS):
        check_sources()
        run(name, [sys.executable, '-B', source / 'experiments/streaming-codec-forecast/invoke.py',
            '--source', source, '--data', ROOT, '--output', out, '--revision', record['revision'],
            '--cohort', name, '--codec', codec, '--transfer', transfer, '--ram-gib', *ram], source, 180)
        check_sources()
        record['cohorts'].append(name)
        (out / 'results.json').write_text(json.dumps(record, indent=2) + '\n')
        print(json.dumps(dict(utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),
                             phase='codec-forecast', event='progress', completed=index+1,
                             total=len(COHORTS), unit='cohorts')), flush=True)
    grids = {name: json.loads((out / 'runs' / name / 'grid.json').read_text()) for name, *_ in COHORTS}
    old_path = ROOT / 'experiments/streaming-complete-forecast/runs/forecast-08/grid.json'
    record['go_control_sha256'] = hashlib.sha256(old_path.read_bytes()).hexdigest()
    rows = compare(grids, json.loads(old_path.read_text()))
    for name, *_ in COHORTS:
        configs = list((out / 'runs' / name).glob('selection-s*.json'))
        assert len(configs) == (6 if name == 'native-zero' else 30)
        for path in configs:
            c = json.loads(path.read_text())
            assert len(c['Variants']) <= 16 and len(c['Model']['Cases']) <= 128
    (out / 'comparison.json').write_text(json.dumps(rows, indent=2) + '\n')
    (out / 'codec-selection.json').write_text(json.dumps(select_cohorts(out), indent=2) + '\n')
    record['scope'] = ('Offline frozen-source codec cohorts using96926 Taylor-only ratios after '
        'union/cache assumptions;96928 integration evidence,Go135-row and zero-gain27-row controls. '
        'No numerical encoding,CUDA initialization,new GPU allocation or default promotion. '
        'Exact admission/config replay remains distinct from projected latency.')
    record['payloads'] = {str(p.relative_to(out)): hashlib.sha256(p.read_bytes()).hexdigest()
                          for p in out.rglob('*') if p.is_file() and
                          p.name not in ('results.json', 'progress.jsonl')}


if __name__ == '__main__':
    BASE['main'](workload)

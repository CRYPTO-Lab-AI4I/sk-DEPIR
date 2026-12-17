#!/usr/bin/env python3
"""True-domain Taylor payload audit plus shared CPU/GPU snapshot correctness."""
import hashlib
import json
from pathlib import Path
import runpy
import subprocess

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
OLD = runpy.run_path(str(ROOT / 'experiments/streaming-coupled-cache/run.py'))
COMMON, BASE = OLD['COMMON'], OLD['BASE']
QUICK = '^TestStreaming(CoalescedTaylor|CoalescedAdmission|SnapshotPadding|TaylorTransferCounts|TaylorTargetReturn|Coupled(Fixture|GPU)Reference|ArithmeticBackends)$'
ORDINARY = '^TestStreaming(CoalescedTaylor|CoalescedAdmission|SnapshotPadding|TaylorTransferCounts)$'
NUMERICAL = 'TestStreamingTaylorTransferAudit'
SOURCE_PLANS = 'experiments/streaming-complete-forecast/runs/forecast-06/grid.json'


def select_plans(rows):
    selected = [r['nominal_choice']['Plan']['Numerical'] for r in rows
                if r['s'] in (17, 18) and r['RAM_GiB'] == 24
                and r['reserve_percent'] == 20 and r['family'] == 'compact']
    assert len(selected) == 4
    assert {(p['Header']['Spec']['FieldDegree'], p['Options']['Backend'])
            for p in selected} == {(s, b) for s in (17, 18) for b in ('cpu', 'cuda')}
    return selected


def verify(rows):
    assert len(rows) == 4
    for row in rows:
        s, backend = row['s'], row['backend']
        assert s in (17, 18) and backend in ('cpu', 'cuda')
        assert row['plan']['Header']['N'] == 1 << (2*s)
        assert row['owned_device_bytes'] <= 512 << 20
        assert (row['owned_device_bytes'] == 0) == (backend == 'cpu')
        assert row['counts']['UnionWords'] <= row['counts']['PackedWords']
        assert row['packed_Taylor_input_bytes'] >= row['union_Taylor_input_bytes'] > 0
        assert row['Taylor_target_return_bytes'] > 0
        assert [p['multiplicity'] for p in row['transforms']] == [3, 2]
        for phase in row['transforms']:
            assert phase['passes']
            assert all(p['counts']['UnionWords'] <= p['counts']['PackedWords']
                       for p in phase['passes'])
    return rows


def summarize(rows, labels=None):
    verify(rows)
    return [{k: row[k] for k in ('s', 'backend', 'counts',
             'packed_Taylor_input_bytes', 'union_Taylor_input_bytes',
             'Taylor_target_return_bytes', 'input_payload_reduction_percent',
             'owned_device_bytes', 'owned_host_metadata_bytes', 'scope')}
            for row in rows]


def before(run, source, cache, out, record, env, go, binary):
    run('cpu-hardware', ['lscpu'], source, 15)
    raw = subprocess.check_output(['git', 'show', record['revision'] + ':' + SOURCE_PLANS], cwd=ROOT)
    plans = select_plans(json.loads(raw))
    path = out / 'input-plans.json'
    encoded = json.dumps(plans, indent=2) + '\n'
    path.write_text(encoded)
    env['PIR_TAYLOR_TRANSFER_INPUT'] = str(path)
    record['input_plans'] = dict(path=str(path), sha256=hashlib.sha256(encoded.encode()).hexdigest(),
                                source=SOURCE_PLANS, source_sha256=hashlib.sha256(raw).hexdigest(),
                                source_revision=record['revision'])


COMMON['workload'].__globals__.update(QUICK=QUICK, ORDINARY=ORDINARY, verify=verify,
    NUMERICAL=NUMERICAL, NUMERICAL_SECONDS=120, LABEL='Taylor-transfer', BEFORE_NUMERICAL=before)
BASE['main'].__globals__['HERE'] = HERE


def workload(run, source, cache, out, record, env, go):
    COMMON['workload'](run, source, cache, out, record, env, go)
    record['scope'] = ('Metadata-only true s17/s18 CPU/GPU schedules, shared source intersections/union '
        'and weighted ticket counts validated against exhaustive small cursors. Both backends verify '
        'degree metadata, tiny coalesced/padded/direct-Go and canonical numerical correctness first. '
        'No domain data allocation/FFT/encoding benchmark; indexed source interface unimplemented. '
        'Counts omit future map metadata, extra transfer calls and kernel indexing cost. '
        'No observed runtime/space saving is inferred. Profiles cover fixture/metadata setup only.')


if __name__ == '__main__':
    COMMON['CHECK'](QUICK, ORDINARY, NUMERICAL)
    BASE['main'](workload)

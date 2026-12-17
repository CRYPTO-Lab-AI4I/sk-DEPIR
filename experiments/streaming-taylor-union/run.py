#!/usr/bin/env python3
"""Packed versus compact-union Taylor snapshot assembly and CPU/GPU update."""
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
OLD = runpy.run_path(str(ROOT / 'experiments/streaming-coupled-cache/run.py'))
COMMON, BASE = OLD['COMMON'], OLD['BASE']
QUICK = '^TestStreaming(TaylorUnion(CPU|GPU|Snapshot)|CoalescedTaylor|CoalescedAdmission|SnapshotPadding|TaylorTransferCounts|ArithmeticBackends|Coupled(Fixture|GPU)Reference)$'
ORDINARY = '^TestStreaming(TaylorUnionSnapshot|CoalescedTaylor|CoalescedAdmission|SnapshotPadding|TaylorTransferCounts)$'
NUMERICAL = 'TestStreamingTaylorUnionProfile'


def verify(rows):
    expected = [(s, dim, level, q, position)
                for s in (16, 17, 18) for dim in (2*s-1, 2*s)
                for level in ((dim-dim//2)//2, dim-dim//2-1)
                for q in (False, True) for position in (0, 1)]
    assert len(rows) == len(expected) == 48
    for row, key in zip(rows, expected):
        assert (row['s'], row['dimension'], row['level'], row['quotient'], row['position']) == key
        assert row['capacity_words'] == 1 << 20
        assert 0 < row['count'] < row['packed_words'] <= row['capacity_words']
        assert row['cpu_arithmetic'] in ('portable', 'clmul')
        assert 0 < row['owned_device_bytes'] <= 512 << 20
        samples = row['samples']
        assert len(samples) == 8
        assert {(r['backend'], r['union'], r['repeat']) for r in samples} == {
            (b, u, repeat) for b in ('cpu', 'cuda') for u in (False, True) for repeat in (0, 1)}
        assert len({r['sha256'] for r in samples}) == 1
        width = 4 if row['s'] == 16 else 8
        for r in samples:
            assert r['source_preserved'] and r['target_words'] == row['count']
            assert r['assembly_seconds'] >= 0 and r['apply_seconds'] > 0
            assert abs(r['total_seconds'] - r['assembly_seconds'] - r['apply_seconds']) < 1e-8
            assert r['input_payload_bytes'] == r['input_words'] * width
            assert r['output_payload_bytes'] == row['count'] * width
            if r['union']:
                assert row['count'] < r['input_words'] <= row['packed_words']
            else:
                assert r['input_words'] == row['packed_words']
    return rows


def summarize(rows, labels=None):
    verify(rows)
    results = []
    for row in rows:
        for backend in ('cpu', 'cuda'):
            samples = [r for r in row['samples'] if r['backend'] == backend]
            groups = {u: [r for r in samples if r['union'] == u] for u in (False, True)}
            sums = {u: sum(r['total_seconds'] for r in group) for u, group in groups.items()}
            results.append(dict(s=row['s'], dimension=row['dimension'], level=row['level'],
                quotient=row['quotient'], position=row['position'], backend=backend,
                portable_or_fast_cpu_policy=row['cpu_arithmetic'], packed_seconds=sums[False],
                union_seconds=sums[True], change_percent=100*(sums[True]/sums[False]-1),
                packed_input_bytes=groups[False][0]['input_payload_bytes'],
                union_input_bytes=groups[True][0]['input_payload_bytes'],
                scope='Two opposite-order window samples,not a statistical bound or full FFT/database speedup.'))
    return results


COMMON['workload'].__globals__.update(QUICK=QUICK, ORDINARY=ORDINARY, verify=verify,
    NUMERICAL=NUMERICAL, NUMERICAL_SECONDS=450, LABEL='Taylor-union')
BASE['main'].__globals__['HERE'] = HERE


def workload(run, source, cache, out, record, env, go):
    env['CGO_CXXFLAGS'] = '-O2 -g -DLIFTRS_FIELD_SHORTCUTS=0 -DLIFTRS_PRODUCT_BITS=4 -DLIFTRS_FIELD_CLMUL=0'
    record['CGO_CXXFLAGS'] = env['CGO_CXXFLAGS']
    COMMON['workload'](run, source, cache, out, record, env, go)
    record['scope'] = ('Explicit packed/union Taylor snapshots at actual s16/s17/s18 prefix/full '
        'dimensions,mid/high levels,quotient/remainder,first/tail positions and high global blocks. '
        '384 paired CPU/GPU calls including assembly/validation/transfers/arithmetic;two opposite '
        'orders,portable CPU full oracle,scalar Go target spots,source preservation and malformed '
        'shape/field rejection. No private file/decode/FFT/database timing or default promotion. '
        'Profiles cover setup/oracles/hashes too;small expected targets retained,inputs regenerated.')


if __name__ == '__main__':
    COMMON['CHECK'](QUICK, ORDINARY, NUMERICAL)
    BASE['main'](workload)

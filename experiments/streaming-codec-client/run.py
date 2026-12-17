#!/usr/bin/env python3
"""Focused explicit codec-option output/recovery and wide private-I/O gate."""
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
OLD = runpy.run_path(str(ROOT / 'experiments/streaming-coupled-cache/run.py'))
COMMON, BASE = OLD['COMMON'], OLD['BASE']
QUICK = '^TestStreaming(Codec(Plan|CostKeys|OrdinaryRecovery)|FieldCodec(FiveBytes|Callbacks)|CoalescedTaylor|SnapshotPadding)$'
ORDINARY = '^TestStreaming(Codec(Plan|CostKeys|OrdinaryRecovery|SavedRecovery)|FieldCodecCallbacks)$'
NUMERICAL = 'TestStreamingCodecClientGate'


def verify(rows):
    expected = [(b, c) for b in ('cpu', 'cuda') for c in ('go', 'native', 'native-decode')]
    assert len(rows) == 6
    assert len({c['sha256'] for r in rows for c in r['canonical']}) == 1
    for row, key in zip(rows, expected):
        assert (row['backend'], row['codec']) == key and row['seconds'] > 0
        assert len(row['canonical']) == 4 and len(row['wide']) == 6
        for canonical in row['canonical']:
            assert canonical['backend'] == row['backend'] and canonical['codec'] == row['codec']
            assert canonical['canonical_matches'] and canonical['recovered']
            assert canonical['api_seconds'] >= canonical['encoding_seconds'] > 0
            assert canonical['recovery_seconds'] > 0
            assert 0 <= canonical['owned_device_bytes'] <= 512 << 20
            assert (canonical['owned_device_bytes'] == 0) == (row['backend'] == 'cpu')
        for wide in row['wide']:
            assert wide['s'] in (17, 18) and wide['dimension'] == 8
            assert wide['field_codec'] == row['codec'] and wide['taylor_snapshot'] == 'union'
            assert wide['backend'] == row['backend']
            assert (wide['codec_decode_calls'] > 0) == (row['codec'] != 'go')
            assert (wide['codec_encode_calls'] > 0) == (row['codec'] == 'native')
            assert 0 <= wide['owned_device_bytes'] <= 512 << 20
            assert (wide['owned_device_bytes'] == 0) == (row['backend'] == 'cpu')
    for s in (17, 18):
        assert len({w['coefficient_sha256'] for r in rows for w in r['wide'] if w['s'] == s}) == 1
    return rows


def summarize(rows, labels=None):
    verify(rows)
    return [dict(backend=r['backend'], codec=r['codec'], canonical_checks=4, recoveries=4,
                 wide_coefficient_checks=6, validation_seconds=r['seconds'],
                 max_owned_device_bytes=max([c['owned_device_bytes'] for c in r['canonical']] +
                                            [w['owned_device_bytes'] for w in r['wide']]),
                 scope='Focused integration checks,not full-size runtime/default promotion.')
            for r in rows]


def before(run, source, cache, out, record, env, go, binary):
    env['PIR_CODEC_GATE_RESULTS'] = str(out / 'cases.json')
    run('cpu-hardware', ['lscpu'], source, 15)
    run('cli-codec-plan', [go, 'test', './cmd/pir-encode', '-run',
                          '^TestCommandFieldCodecOverride$', '-count=1', '-timeout=15s'], source, 120)


COMMON['workload'].__globals__.update(QUICK=QUICK, ORDINARY=ORDINARY, verify=verify,
    NUMERICAL=NUMERICAL, NUMERICAL_SECONDS=120, LABEL='codec-client', BEFORE_NUMERICAL=before)
BASE['main'].__globals__['HERE'] = HERE


def workload(run, source, cache, out, record, env, go):
    COMMON['workload'](run, source, cache, out, record, env, go)
    record['scope'] = ('Explicit shared FieldCodec go/native/native-decode integration on CPU/GPU. '
        '24 tiny canonical outputs/recoveries with independent Go oracle and36 forced-unfused '
        'wide five-byte private coefficient/cache checks with actual callback proofs. '
        'Same production codec factory/readers and exact range/transform keys,CLI/admission and '
        'ordinary recovery checked. Narrow canonical fixtures use generic conversion;wide '
        'fixtures independently prove native execution. Numerical profiles cover validation, '
        'setup/references too. No repeat of24-case performance study/full-size benchmark, '
        'new buffer/device/disk use,default or forecast promotion.')


if __name__ == '__main__':
    COMMON['CHECK'](QUICK, ORDINARY, NUMERICAL)
    BASE['main'](workload)

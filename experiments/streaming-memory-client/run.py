#!/usr/bin/env python3
"""Complete CPU/GPU client with planner-selected tile/fusion settings."""
import copy
import json
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
PREVIOUS = runpy.run_path(str(ROOT / 'experiments/streaming-client-s10/run.py'))
CLI = PREVIOUS['CLI']
CONFIG = dict(PREVIOUS['CONFIG'], backends=['cpu', 'cuda'],
    fixture_checks='^TestStreaming(MemoryPlans.*|MemoryClientSchedules|PublicRecovery|PublicBackendAdmission)$',
    schedules=[dict(prefix=label+'-', backends=[backend], tile_bytes=tile, fuse_levels=fused,
        gpu_blocks=backend=='cuda', cuda_library='libliftrs-cuda.so', disk_mode='reuse',
        record_packing='byte', field_packing='byte', taylor_reads='coalesced')
        for label, tile, fused in [('baseline', 1<<20, 8), ('tile', 2<<20, 8), ('fused', 2<<20, 9)]
        for backend in ('cpu', 'cuda')])
CLI['workload'].__globals__['CONFIG'] = CONFIG
CLI['BASE']['main'].__globals__['HERE'] = HERE


def verify_plans(record, out):
    plans = json.loads((out / 'memory-plans.json').read_text())
    assert [row['backend'] for row in plans] == ['cpu', 'cuda']
    cases = {row['label']: row for row in record['cases']}
    assert len(cases) == 6
    for row in plans:
        assert len(row['plans']) == 3
        for label, expected in zip(('baseline', 'tile', 'fused'), row['plans']):
            actual = cases[label+'-'+row['backend']]['fresh']['plan']
            # Trusted plugin path is experiment-local; every scheduling/resource
            # field must otherwise equal the public planner's returned plan.
            a, b = copy.deepcopy(actual), copy.deepcopy(expected)
            a['Options']['CUDAPath'] = b['Options']['CUDAPath'] = ''
            assert a == b, (label, row['backend'])
    catalogue = json.loads((out / 'memory-catalogue.json').read_text())
    assert len(catalogue) == 24
    assert {(r['s'], r['backend'], r['host_budget_GiB']) for r in catalogue} == {(s, b, g) for s in (16,17,18) for b in ('cpu','cuda') for g in (2,4,8,16)}
    for row in catalogue:
        assert row['s'] in (16, 17, 18) and row['host_budget_GiB'] in (2, 4, 8, 16)
        for plan in row['plans']:
            assert plan['Options']['Workers'] == 4 and plan['Options']['Backend'] == row['backend']
            assert plan['Options']['HostBufferLimit'] == row['host_budget_GiB'] << 30
            assert plan['EncodingHostBytes'] + plan['ManagedHostReserveBytes'] <= row['host_budget_GiB'] << 30
            assert plan['DeviceBytes'] <= 512 << 20
            assert plan['WorkspaceBytes'] == row['plans'][0]['WorkspaceBytes']
    return dict(execution_plans=len(cases), capacity_rows=len(catalogue),
        scope='s16-18 rows are header/resource-only;no full-size runtime or physical-memory validation')


def workload(run, source, cache, out, record, env, go):
    CLI['workload'](run, source, cache, out, record, env, go)
    record['memory_plans_verified'] = verify_plans(record, out)
    record['scope'] = 'Six complete genuine s10 compact/coalesced CPU/GPU cases from shared public memory planner:baseline,larger tiles,same larger tiles+fusion. Four workers,identical input/output/storage;ordinary recovery/profiles/guards. Header-only s16-18 resource catalogue,not full-size timing or a default promotion.'


if __name__ == '__main__':
    CLI['BASE']['main'](workload)

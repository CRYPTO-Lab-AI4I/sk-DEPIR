#!/usr/bin/env python3
"""Verify a complete retry or94774's explicitly incomplete baseline evidence."""
import argparse
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]


def analyze_failure():
    receipt = json.loads((HERE / 'submission.json').read_text())
    out = HERE / 'runs' / receipt['name']
    r = json.loads((out / 'results.json').read_text())
    assert r['status'] == 'failed' and r['job_id'] == receipt['job_id'] == '94774'
    assert r['revision'] == receipt['revision']
    assert r['error'] == "RuntimeError('codec-checks failed')"
    assert all(c['guard'] is None for c in r['commands'])
    assert [(c['label'],c['exit_code']) for c in r['commands'] if c['exit_code']] == [('codec-checks',1)]
    assert not (out / 'candidate' / 'cases.json').exists()
    snapshot = runpy.run_path(str(ROOT / 'experiments/gpu-staged-transport/run.py'))['snapshot']
    for revision, expected in [(r['revision'], r['source_sha256']), (r['baseline_revision'], r['baseline_source_sha256'])]:
        with tempfile.TemporaryDirectory() as temporary:
            assert snapshot(revision, Path(temporary)) == expected
    fixture = r['baseline_fixture']
    assert fixture['source_revision'] == r['revision'] and fixture['path'] not in r['baseline_source_sha256']
    assert fixture['sha256'] == r['source_sha256'][fixture['path']]
    library = r['shared_library']
    def digest(path):
        with path.open('rb') as stream: return hashlib.file_digest(stream,'sha256').hexdigest()
    assert library['source_revision'] == r['revision']
    assert Path(library['path']).stat().st_size == library['bytes']
    assert digest(Path(library['path'])) == library['sha256']
    log = (out / 'codec-checks.log').read_text()
    assert '--- FAIL: TestStreamingNativeIOProfile' in log and 'file exists' in log
    assert '--- PASS: TestStreamingNativeIOErrors' in log and '--- PASS: TestStreamingNativeIO (' in log
    study = runpy.run_path(str(HERE / 'run.py'))
    rows = study['verify'](json.loads((out / 'baseline' / 'cases.json').read_text()))
    cache = Path(r['cache']) / 'baseline'
    assert cache.is_relative_to(ROOT / '.cache' / 'liftrs')
    payloads = {str(p):dict(bytes=p.stat().st_size,sha256=digest(p)) for p in cache.rglob('*') if p.is_file()}
    for row in rows:
        folder = cache / row['label'] / ('s%d-dim%d' % (row['s'],row['dimension']))
        for name,expected in [('input.bin',row['input_sha256']),('oracle.bin',row['forward_sha256']),('cpu-forward.bin',row['forward_sha256']),('cuda-hybrid-forward.bin',row['forward_sha256'])]:
            assert payloads[str(folder / name)]['sha256'] == expected
    assert (out / 'baseline' / 'cpu.pprof').stat().st_size > 0
    result = dict(status='failed',job_id=r['job_id'],revision=r['revision'],
        baseline_revision=r['baseline_revision'],partial_baseline='verified',
        source_files=len(r['source_sha256']),baseline_source_files=len(r['baseline_source_sha256']),
        baseline_samples=sum(len(row['samples']) for row in rows),payloads=payloads,
        candidate_numerical='not run',candidate_focused_io_tests='passed',
        failure='Quick-check NativeIO.* selected stateful benchmark using baseline fixture environment.',
        controller_seconds=r['elapsed_seconds'],
        limitations='Overall failure, no baseline/candidate speedup comparison; compact inverse payload checks were performed by worker, retained files hashed here. No full-size encoding result.')
    (out / 'partial-analysis.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps({k:v for k,v in result.items() if k!='payloads'},indent=2))
    return result


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--partial',action='store_true')
    parser.add_argument('--receipt',default='submission-io-02.json')
    args = parser.parse_args()
    if args.partial:
        analyze_failure()
    else:
        receipt = json.loads((HERE / args.receipt).read_text())
        runpy.run_path(str(ROOT / 'experiments/streaming-field-codec/analyze.py'))['analyze'](
            HERE,receipt['name'],receipt['job_id'],check='TestStreamingNativeIOErrors',receipt_name=args.receipt)

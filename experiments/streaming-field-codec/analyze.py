#!/usr/bin/env python3
"""Verify paired conversion measurements, including both source snapshots."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]


def analyze(here=HERE, name='codec-01', job='94603', check='TestStreamingFieldCodecFiveBytes', receipt_name='submission.json'):
    out = here / 'runs' / name
    r = json.loads((out / 'results.json').read_text())
    receipt = json.loads((here / receipt_name).read_text())
    study = runpy.run_path(str(here / 'run.py'))
    assert r['status'] == 'passed' and r['job_id'] == receipt['job_id'] == job
    assert r['revision'] == receipt['revision'] and r['baseline_revision'] == study['BASELINE']
    assert all(c['exit_code'] == 0 and c['guard'] is None for c in r['commands'])
    snapshot = runpy.run_path(str(ROOT / 'experiments/gpu-staged-transport/run.py'))['snapshot']
    for revision, expected in [(r['revision'], r['source_sha256']), (r['baseline_revision'], r['baseline_source_sha256'])]:
        with tempfile.TemporaryDirectory() as temporary:
            assert snapshot(revision, Path(temporary)) == expected
    if r.get('baseline_fixture'):
        fixture=r['baseline_fixture']
        assert fixture['source_revision']==r['revision'] and fixture['path'] not in r['baseline_source_sha256']
        assert r['source_sha256'][fixture['path']]==fixture['sha256']
    if r.get('shared_library'):
        library=r['shared_library'];path=Path(library['path'])
        assert library['source_revision']==r['revision'] and path.stat().st_size==library['bytes']
        with path.open('rb') as stream:assert hashlib.file_digest(stream,'sha256').hexdigest()==library['sha256']
    assert study['compare'](r['cases']) == r['cases']
    for version in ('baseline', 'candidate'):
        assert r['cases'][version] == json.loads((out / version / 'cases.json').read_text())
        assert (out / version / 'cpu.pprof').stat().st_size > 0
    for name, item in r['payloads'].items():
        p = Path(name)
        assert p.stat().st_size == item['bytes']
        with p.open('rb') as stream:
            assert hashlib.file_digest(stream, 'sha256').hexdigest() == item['sha256']
    assert 'PASS: '+check in (out / 'codec-checks.log').read_text()
    summaries = []
    for a, b in zip(r['cases']['baseline'], r['cases']['candidate']):
        for backend in ('cpu', 'cuda-hybrid'):
            old = sum(x['total_seconds'] for x in a['samples'] if x['backend'] == backend)/2
            new = sum(x['total_seconds'] for x in b['samples'] if x['backend'] == backend)/2
            summaries.append(dict(label=a['label'], backend=backend, baseline_seconds=old, candidate_seconds=new, reduction_percent=100*(1-new/old)))
    result = dict(status='verified', job_id=job, revision=r['revision'], baseline_revision=r['baseline_revision'], source_files=len(r['source_sha256']), baseline_source_files=len(r['baseline_source_sha256']), payloads=len(r['payloads']), controller_seconds=r['elapsed_seconds'], sampled_group_RSS_MiB={c['label']:c['peak_RSS_bytes']/2**20 for c in r['commands'] if c['label'] in ('baseline','candidate')}, rows=summaries, limitations='One forward+inverse per backend/version in fixed order; profiled warm HPC NFS subdomains, native shared oracle. Not statistical/full-size/laptop/SSD/physical peak evidence.')
    (out / 'analysis.json').write_text(json.dumps(result, indent=2)+'\n')
    print(json.dumps(result, indent=2))
    return result


if __name__ == '__main__':
    analyze()

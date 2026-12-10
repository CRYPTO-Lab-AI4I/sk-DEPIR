#!/usr/bin/env python3
"""Verify terminal coefficient-profile source, payloads, counters and guards."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]


def analyze():
    out = HERE / 'runs/profile-01'
    result = json.loads((out / 'results.json').read_text())
    receipt = json.loads((HERE / 'submission.json').read_text())
    assert result['status'] == 'passed' and result['job_id'] == receipt['job_id'] == '94581'
    assert result['revision'] == receipt['revision']
    assert all(c['exit_code'] == 0 and c['guard'] is None for c in result['commands'])
    snapshot = runpy.run_path(str(ROOT / 'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory() as temporary:
        assert snapshot(result['revision'], Path(temporary)) == result['source_sha256']
    rows = json.loads((out / 'cases.json').read_text())
    assert runpy.run_path(str(HERE / 'run.py'))['verify'](rows) == result['cases']
    for name, item in result['payloads'].items():
        p = Path(name)
        assert p.stat().st_size == item['bytes']
        with p.open('rb') as stream:
            assert hashlib.file_digest(stream, 'sha256').hexdigest() == item['sha256']
    assert 'PASS: TestStreamingCallbackProfile' in (out / 'instrumentation-check.log').read_text()
    assert (out / 'cpu.pprof').stat().st_size > 0
    summaries = []
    for row in rows:
        for backend in ('cpu', 'cuda-hybrid'):
            samples = [a for a in row['samples'] if a['backend'] == backend]
            summaries.append(dict(label=row['label'], backend=backend,
                mean_seconds=sum(a['total_seconds'] for a in samples)/2,
                mean_CPU_fused_seconds=sum(a['callbacks']['CPU_fused_blocks']['seconds'] for a in samples)/2,
                mean_window_seconds=sum(a['callbacks']['windows']['seconds'] for a in samples)/2,
                mean_vector_seconds=sum(a['callbacks']['vectors']['seconds'] for a in samples)/2,
                serialized_bytes_per_direction=samples[0]['read_bytes']+samples[0]['write_bytes'],
                owned_device_MiB=samples[0]['owned_device_bytes']/2**20))
    return dict(status='verified', job_id=result['job_id'], revision=result['revision'],
        source_files=len(result['source_sha256']), payloads=len(result['payloads']),
        controller_seconds=result['elapsed_seconds'],
        sampled_worker_RSS_MiB=next(c['peak_RSS_bytes']/2**20 for c in result['commands'] if c['label']=='coefficients'),
        rows=summaries,
        limitations='Means pool one forward and one inverse, not repeated latency trials; fixed-order profiled warm HPC NFS subdomains, native shared oracle. No full-size geometry/runtime or exact physical peak.')


if __name__ == '__main__':
    result = analyze()
    (HERE / 'runs/profile-01/analysis.json').write_text(json.dumps(result, indent=2)+'\n')
    print(json.dumps(result, indent=2))

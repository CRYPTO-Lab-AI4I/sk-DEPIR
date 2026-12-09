#!/usr/bin/env python3
"""Verify completed s14 bucket evidence and compare the retained preceding run."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]


def analyze():
    out = HERE / 'runs/b10-01'
    result = json.loads((out / 'results.json').read_text())
    receipt = json.loads((HERE / 'submission.json').read_text())
    assert result['status'] == 'passed'
    assert result['job_id'] == receipt['job_id'] == '94484'
    assert result['revision'] == receipt['revision']
    assert all(c['exit_code'] == 0 and c['guard'] is None for c in result['commands'])
    snapshot = runpy.run_path(str(ROOT / 'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory() as temporary:
        assert snapshot(result['revision'], Path(temporary)) == result['source_sha256']
    study = runpy.run_path(str(HERE / 'run.py'))
    assert study['CONFIG'] == json.loads((out / 'fixture-spec.json').read_text())
    assert study['CLI']['verify'](result['fixture'], result['cases']) == result['cases']
    files = {**result['payloads'], **result['preprocessing_source']['files'],
             **result['reference_source']['files']}
    for name, item in files.items():
        path = Path(name)
        assert path.stat().st_size == item['bytes']
        with path.open('rb') as stream:
            assert hashlib.file_digest(stream, 'sha256').hexdigest() == item['sha256']
    reference = result['reference_source']
    assert hashlib.sha256(Path(reference['results']).read_bytes()).hexdigest() == reference['results_sha256']
    assert result['borrowed_code']['sha256'] == result['fixture']['code_sha256']
    case = result['cases'][0]
    for mode in ('dry', 'fresh', 'reuse'):
        assert case[mode] == json.loads((out / f'b10-cuda-{mode}.json').read_text())
    data = Path(result['cache']) / 'data/b10-cuda-session'
    binding = json.loads((data / 'source.json').read_text())
    commit = json.loads((data / 'commit.json').read_text())
    assert commit == json.loads((data / 'output-ready.json').read_text())
    assert binding['Revision'] == result['revision']
    assert binding['CodeSHA256'] == result['fixture']['code_sha256']
    assert binding['MessageSHA256'] == result['fixture']['input_sha256']
    assert commit['SourceSHA256'] == result['payloads'][str(data / 'source.json')]['sha256']
    assert commit['OutputSHA256'] == result['fixture']['output_sha256']
    assert all(p.stat().st_size > 0 for p in out.glob('*.pprof'))
    a = case['fresh']['result']; e = a['Encoding']; o = e['Output']
    assert o['PeakWorkAndOutputBytes'] == 1 << 30
    previous = json.loads(Path(reference['results']).read_text())['cases'][0]['fresh']['result']['Encoding']
    return dict(status='verified', job_id=result['job_id'], revision=result['revision'],
                verified_source_files=len(result['source_sha256']), verified_payloads=len(result['payloads']),
                controller_seconds=result['elapsed_seconds'], CLI_seconds=case['fresh']['wall_seconds'],
                encoding_seconds=e['TotalSeconds'], coefficients_seconds=e['CoefficientSeconds'],
                output_seconds=e['OutputSeconds'], output_file_calls=o['ReadCalls'] + o['WriteCalls'],
                sampled_group_RSS_MiB=next(c['peak_RSS_bytes'] / 2**20 for c in result['commands'] if c['label'] == 'b10-cuda-fresh'),
                principal_host_MiB=a['Plan']['EncodingHostBytes'] / 2**20,
                owned_GPU_MiB=a['BackendOwnedDeviceBytes'] / 2**20,
                work_plus_output_GiB=o['PeakWorkAndOutputBytes'] / 2**30,
                serialized_read_write_bytes=sum(e[p][k] for p in ('Coefficients', 'Output') for k in ('ReadBytes', 'WriteBytes')),
                encoding_reduction_percent=100 * (1 - e['TotalSeconds'] / previous['TotalSeconds']),
                output_reduction_percent=100 * (1 - e['OutputSeconds'] / previous['OutputSeconds']),
                output_sha256=a['SHA256'],
                limitations='Separate single profiled warm HPC NFS runs; shared native reference arithmetic. No statistical, laptop/SSD, physical-peak or full-size claim.')


if __name__ == '__main__':
    result = analyze()
    (HERE / 'runs/b10-01/analysis.json').write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(result, indent=2))

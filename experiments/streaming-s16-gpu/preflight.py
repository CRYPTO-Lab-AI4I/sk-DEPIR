#!/usr/bin/env python3
"""Header-only s16 capacity/source-manifest check; no payload/GPU/work scan."""
import hashlib
import json
from pathlib import Path
import runpy
import subprocess
import tempfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]

def check():
    study = runpy.run_path(str(HERE / 'run.py'))
    c = study['CONFIG']
    receipt = json.loads((ROOT / 'experiments/streaming-s15-integration/submission.json').read_text())
    binary = ROOT / receipt['cache'] / 'pir-encode-ordinary'
    with binary.open('rb') as stream:
        digest = hashlib.file_digest(stream, 'sha256').hexdigest()
    recipe = json.loads((ROOT / receipt['results'] / 'target-cuda-recipe.json').read_text())
    code = ROOT / '.cache/liftrs' / c['origin'] / 'online.bin'
    previous = json.loads((ROOT / 'experiments' / c['provenance']).read_text())
    assert previous['status'] == 'passed' and previous['cache_sha256']['online.bin'] == c['code_sha256']
    oracle = c['oracle_source']; manifest = ROOT / 'experiments' / oracle['results']
    assert hashlib.sha256(manifest.read_bytes()).hexdigest() == oracle['results_sha256']
    prior = json.loads(manifest.read_text())
    assert prior['status'] == 'passed' and prior['cache_sha256'][oracle['cache_key']] == c['oracle_sha256']
    assert (ROOT / '.cache/liftrs' / oracle['path']).stat().st_size == 8<<30
    recipe['files'].update(CodePath=str(code), CodeSHA256=c['code_sha256'], CodeLimits=dict(MaxElements=c['n'], MaxPayloadBytes=8*c['n']))
    future = ROOT / '.cache/liftrs/streaming-s16-gpu/gpu-01'
    recipe['files']['MessagePath'] = str(future / 'data/message-packed.bin')
    recipe['options']['CUDAPath'] = str(future / 'libliftrs-cuda.so')
    recipe['options']['Prefix']['FuseLevels'] = c['prefix_fuse_levels']
    recipe['options']['Full']['FuseLevels'] = c['schedules'][0]['fuse_levels']
    with tempfile.TemporaryDirectory() as temporary:
        recipe['files']['Directory'] = str(Path(temporary) / 'unused-session')
        path = Path(temporary) / 'recipe.json'; path.write_text(json.dumps(recipe))
        report = json.loads(subprocess.check_output([binary, '-config', path, '-dry-run'], cwd=ROOT, text=True, timeout=10))
        plan = report['plan']
        assert report['header_only_unverified'] and 'result' not in report
        assert report['implementation_revision'] == receipt['revision']
        assert plan['Header']['K'] == c['k'] and plan['Header']['N'] == c['n']
        assert plan['WorkspaceBytes'] == 20<<30 and plan['DeviceBytes'] <= 512<<20
        assert plan['EncodingHostBytes'] + plan['ManagedHostReserveBytes'] <= 2<<30
        assert not Path(recipe['files']['Directory']).exists()
    peak = 20*(1<<30) + c['n']*16//8 + (c['k']*16+7)//8
    assert peak + (1<<30) < 48<<30
    return dict(status='passed_capacity_only', binary_source_revision=receipt['revision'], binary_sha256=digest,
        code_file_bytes=code.stat().st_size, oracle_file_bytes=8<<30,
        plan=plan, projected_peak_new_payload_bytes=peak,
        limitations='Retained 94621 header planner and prior HPC checksum manifests, not a current full-file checksum reread/numerical encoding. No payload/GPU/work allocation. Approved worker must hash both large retained sources and repeat current-source planning before work.')

if __name__ == '__main__':
    result = check()
    (HERE / 'preflight.json').write_text(json.dumps(result, indent=2)+'\n')
    print(json.dumps(dict(status=result['status'], peak_new_payload_GiB=result['projected_peak_new_payload_bytes']/2**30, planned_host_MiB=(result['plan']['EncodingHostBytes']+result['plan']['ManagedHostReserveBytes'])/2**20, planned_device_MiB=result['plan']['DeviceBytes']/2**20)))

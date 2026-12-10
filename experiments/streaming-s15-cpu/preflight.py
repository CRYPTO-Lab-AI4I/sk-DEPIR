#!/usr/bin/env python3
"""CPU header-capacity check using the retained integration CLI; no work."""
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
    receipt = json.loads((ROOT / 'experiments/streaming-s15-integration/submission.json').read_text())
    binary = ROOT / receipt['cache'] / 'pir-encode-ordinary'
    with binary.open('rb') as stream:
        digest = hashlib.file_digest(stream, 'sha256').hexdigest()
    recipe = json.loads((ROOT / receipt['results'] / 'target-cuda-recipe.json').read_text())
    options = recipe['options']
    options.update(Backend='cpu', CUDAPath='', DeviceMemoryLimit=0, DeviceReserve=0)
    with tempfile.TemporaryDirectory() as temporary:
        recipe['files']['Directory'] = str(Path(temporary) / 'unused-session')
        path = Path(temporary) / 'recipe.json'
        path.write_text(json.dumps(recipe))
        report = json.loads(subprocess.check_output([binary, '-config', path, '-dry-run'], cwd=ROOT, text=True, timeout=10))
        plan = report['plan']
        assert report['header_only_unverified'] and 'result' not in report
        assert report['implementation_revision'] == receipt['revision']
        assert plan['Header']['K'] == study['CONFIG']['k'] and plan['Header']['N'] == study['CONFIG']['n']
        assert plan['WorkspaceBytes'] == 5<<30 and plan['DeviceBytes'] == 0
        assert plan['EncodingHostBytes'] + plan['ManagedHostReserveBytes'] <= 2<<30
        assert not Path(recipe['files']['Directory']).exists()
    peak = 5*(1<<30) + study['CONFIG']['n']*15//8 + (study['CONFIG']['k']*15+7)//8
    assert peak + (512<<20) < 12<<30
    return dict(status='passed_capacity_only', binary_source_revision=receipt['revision'], binary_sha256=digest,
        plan=plan, projected_peak_new_payload_bytes=peak,
        limitations='Retained 94621 header planner, not a CPU numerical encoding or current-source build. No work files/GPU allocated. Shared worker repeats dry planning before encoding.')

if __name__ == '__main__':
    result = check()
    (HERE / 'preflight.json').write_text(json.dumps(result, indent=2)+'\n')
    print(json.dumps(dict(status=result['status'], peak_new_payload_GiB=result['projected_peak_new_payload_bytes']/2**30)))

#!/usr/bin/env python3
"""Capacity-only header check with retained s15 ordinary CLI; no GPU or work."""
import copy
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
    old = json.loads((ROOT / 'experiments/streaming-disk-s15-gpu/submission.json').read_text())
    binary = ROOT / old['cache'] / 'pir-encode-ordinary'
    with binary.open('rb') as stream: digest = hashlib.file_digest(stream, 'sha256').hexdigest()
    template = json.loads((ROOT / 'experiments/streaming-disk-s15-gpu/runs/disk-01/disk-cuda-recipe.json').read_text())
    plans = []
    with tempfile.TemporaryDirectory() as temporary:
        for schedule, backend, label in study['CLI']['case_schedule']():
            assert backend == 'cuda'
            recipe = copy.deepcopy(template)
            recipe['files']['Directory'] = str(Path(temporary) / label)
            recipe['options']['CUDAPath'] = str(ROOT / '.cache/liftrs/streaming-s15-integration/paired-01' / schedule['cuda_library'])
            path = Path(temporary) / (label + '.json')
            path.write_text(json.dumps(recipe))
            report = json.loads(subprocess.check_output([binary, '-config', path, '-dry-run'], cwd=ROOT, text=True, timeout=10))
            p = report['plan']
            assert report['header_only_unverified'] and 'result' not in report
            assert p['WorkspaceBytes'] == 5<<30 and p['DeviceBytes'] == 320<<20
            assert p['Header']['N']==study['CONFIG']['n'] and p['Header']['K']==study['CONFIG']['k']
            assert p['EncodingHostBytes'] + p['ManagedHostReserveBytes'] <= 2<<30
            assert Path(p['Options']['CUDAPath']).name == schedule['cuda_library']
            assert not Path(recipe['files']['Directory']).exists()
            plans.append(dict(label=label, plan=p))
    input_bytes = (study['CONFIG']['k']*15+7)//8
    output_bytes = study['CONFIG']['n']*15//8
    peak = 5*(1<<30) + 2*output_bytes + input_bytes
    assert peak + (512<<20) < 12<<30
    return dict(status='passed_capacity_only', binary_source_revision=old['revision'], binary_sha256=digest,
        plans=plans, projected_peak_new_payload_bytes=peak,
        limitations='Retained 94536 planner on the same s15 shape/options, not current numerical/source/backend verification. No GPU context or work allocation. Borrowed original code remains real existing storage; final candidate output overlaps consumed workspace. Worker repeats dry planning with the current source before each fresh encoding.')


if __name__ == '__main__':
    result=check()
    (HERE / 'preflight.json').write_text(json.dumps(result, indent=2)+'\n')
    print(json.dumps(dict(status=result['status'], peak_new_payload_GiB=result['projected_peak_new_payload_bytes']/2**30, cases=len(result['plans']))))

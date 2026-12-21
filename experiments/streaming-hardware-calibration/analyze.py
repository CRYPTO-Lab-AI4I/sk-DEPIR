#!/usr/bin/env python3
"""Verify a notified terminal receipt and retained profile without scheduler polling."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile
import subprocess
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]


def main():
    receipt=json.loads((HERE/'submission.json').read_text())
    out=ROOT/receipt['results'];record=json.loads((out/'results.json').read_text())
    assert record['status']=='passed' and record['job_id']==receipt['job_id']
    assert record['revision']==receipt['revision']
    assert all(c['exit_code']==0 and c['guard'] is None for c in record['commands'])
    snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory() as temp:assert snapshot(record['revision'],Path(temp))==record['source_sha256']
    for name,seal in record['model_inputs_sha256'].items():
        data=subprocess.check_output(['git','show',record['revision']+':'+name],cwd=ROOT)
        assert hashlib.sha256(data).hexdigest()==seal
    profile=runpy.run_path(str(ROOT/'experiments/streaming-local-config/hardware_profile.py'))['Profile'](out/'profile.json')
    runpy.run_path(str(HERE/'run.py'))['verify'](profile)
    assert profile.digest==record['profile_sha256']
    library=record['library'];assert hashlib.sha256(Path(library['path']).read_bytes()).hexdigest()==library['sha256']
    assert (out/'cpu.pprof').stat().st_size>0
    assert len(json.loads((out/'selection.json').read_text()))==14
    result=dict(status='verified',job_id=receipt['job_id'],revision=record['revision'],profile_sha256=profile.digest,
                seconds=record['elapsed_seconds'],calibration_points=len(profile.data['Points']),
                kernel_points=sum(p['Backend']!='host' for p in profile.data['Points']),
                service_points=sum(p['Backend']=='host' for p in profile.data['Points']),
                commands=record['commands'],limitations=record['scope'])
    (out/'analysis.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(result,indent=2))


if __name__=='__main__':main()

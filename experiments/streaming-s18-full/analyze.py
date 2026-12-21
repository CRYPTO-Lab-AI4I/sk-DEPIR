#!/usr/bin/env python3
"""Verify only the notified role's terminal evidence;never query Slurm."""
import argparse
import hashlib
import json
from pathlib import Path
import runpy
import subprocess
import tempfile
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]


def analyze(role):
    receipt=json.loads((HERE/('submission-'+role+'.json')).read_text())
    out=ROOT/receipt['results'];r=json.loads((out/'results.json').read_text())
    assert r['status']=='passed' and r['job_id']==receipt['job_id'] and r['revision']==receipt['revision']
    assert all(c['exit_code']==0 and c['guard'] is None for c in r['commands'])
    snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory() as temp:assert snapshot(r['revision'],Path(temp))==r['source_sha256']
    for name,digest in r.get('model_inputs_sha256',{}).items():
        data=subprocess.check_output(['git','show',r['revision']+':'+name],cwd=ROOT)
        assert hashlib.sha256(data).hexdigest()==digest
    assert (out/'cpu.pprof').stat().st_size>0
    if role=='prepare':
        common=ROOT/'.cache/liftrs/streaming-s18-full/prepare-01/inputs'
        for name,digest in r['input_manifests_sha256'].items():assert hashlib.sha256((common/name).read_bytes()).hexdigest()==digest
        ready=json.loads((common/'ready.json').read_text())
        assert ready['Header']['N']==1<<36 and ready['Header']['K']==16300262095
        result=dict(status='verified',role=role,job_id=r['job_id'],seconds=r['elapsed_seconds'],code_sha256=ready['Code']['SHA256'],message_sha256=ready['Message']['SHA256'],message_bytes=ready['Message']['Bytes'])
    else:
        enc=json.loads((out/'encoding.json').read_text());result=enc['result']['Encoding']['Result']
        commit=json.loads((out/'commit.json').read_text());readback=json.loads((out/'readback.json').read_text())
        assert result['Committed'] and enc['error']=='<nil>' and commit==result['Commit']
        assert commit['Bytes']==144<<30 and readback['bytes']==commit['Bytes']
        assert readback['sha256']==commit['OutputSHA256']
        assert Path(r['packed_output']).stat().st_size==commit['Bytes']
        assert result['Plan']['LocalFileBytes']==384<<30 and result['Plan']['HostBytes']<=2<<30
        assert result['BackendOwnedDeviceBytes']<=512<<20
        assert result['Plan']['Numerical']['Options']['Backend']==role
        result=dict(status='verified',role=role,job_id=r['job_id'],encoder_seconds=enc['seconds'],client_total_seconds=enc['client_total_seconds'],source_admission_seconds=enc['source_admission_seconds'],workflow_seconds=r['elapsed_seconds'],sha256=commit['OutputSHA256'],output_bytes=commit['Bytes'],plan=enc['result']['Selection']['Choice']['Plan'],readback=readback,commands=r['commands'],peak_local_logical_bytes=r.get('peak_local_logical_bytes'),limitations=r['scope'])
    (out/'analysis.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(result,indent=2))


if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('role',choices=('prepare','cpu','cuda'));analyze(p.parse_args().role)

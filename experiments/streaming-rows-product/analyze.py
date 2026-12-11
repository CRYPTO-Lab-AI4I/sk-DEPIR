#!/usr/bin/env python3
"""Verify source/plugin/payload/complete transform evidence for both read modes."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]


def analyze():
    receipt=json.loads((HERE/'submission.json').read_text())
    out=HERE/'runs'/receipt['name']
    r=json.loads((out/'results.json').read_text())
    assert r['status']=='passed' and r['job_id']==receipt['job_id']
    assert r['revision']==receipt['revision']
    assert all(c['exit_code']==0 and c['guard'] is None for c in r['commands'])
    snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory() as temporary:assert snapshot(r['revision'],Path(temporary))==r['source_sha256']
    def digest(path):
        with path.open('rb') as stream:return hashlib.file_digest(stream,'sha256').hexdigest()
    library=r['library'];assert Path(library['path']).stat().st_size==library['bytes']
    assert digest(Path(library['path']))==library['sha256']
    rows=runpy.run_path(str(HERE/'run.py'))['verify'](r['cases'])
    assert rows==json.loads((out/'cases.json').read_text())
    assert (out/'cpu.pprof').stat().st_size>0
    for name,item in r['payloads'].items():
        path=Path(name);assert path.stat().st_size==item['bytes']
        assert digest(path)==item['sha256']
    for row in rows:
        mode='fused' if row['row_fusion'] else 'separate'
        folder=Path(r['cache'])/'data'/mode/row['label']/('s%d-dim%d'%(row['s'],row['dimension']))
        for name,key in [('input.bin','input_sha256'),('oracle.bin','oracle_sha256'),('spectrum-section.bin','spectrum_section_sha256')]:
            assert r['payloads'][str(folder/name)]['sha256']==row[key]
        if row['field_storage_bits']==0:
            for backend in ('cpu','cuda-hybrid'):
                assert r['payloads'][str(folder/(backend+'-work.bin'))]['sha256']==row['oracle_sha256']
    summaries=[]
    for a,b in zip(rows[:3],rows[3:]):
        for x,y in zip(a['samples'],b['samples']):
            old,new=x['total_seconds'],y['total_seconds']
            summaries.append(dict(label=a['label'],backend=x['backend'],separate_seconds=old,fused_seconds=new,
                reduction_percent=100*(1-new/old),saved_read_MiB=(x['fft_read_bytes']-y['fft_read_bytes'])/2**20,
                saved_write_MiB=(x['fft_write_bytes']-y['fft_write_bytes'])/2**20,
                product_phase_tiles_before=a['pointwise_host_payload_bytes']/a['tile_words']/a['width'],
                product_phase_tiles_after=b['pointwise_host_payload_bytes']/b['tile_words']/b['width']))
    result=dict(status='verified',job_id=r['job_id'],revision=r['revision'],source_files=len(r['source_sha256']),
        payloads=len(r['payloads']),controller_seconds=r['elapsed_seconds'],rows=summaries,
        limitations='Fixed-order separate then fused, one complete product per case/backend, profiled warm HPC NFS dimension20; no full-size/statistical/SSD/consumer-GPU ETA or physical-memory minimum.')
    (out/'analysis.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(result,indent=2))
    return result


if __name__=='__main__':analyze()

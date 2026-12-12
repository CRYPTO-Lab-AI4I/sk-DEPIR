#!/usr/bin/env python3
"""Verify full s16 GPU-block selection/output/source/plugin/recovery evidence."""
from pathlib import Path
import sys
import subprocess
import tempfile
import hashlib
import json
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]

def metadata_review():
    """Check worker/source metadata only; full retained payload hashes await audit."""
    receipt=json.loads((HERE/'submission.json').read_text())
    out=HERE/'runs'/receipt['name']
    raw=(out/'results.json').read_bytes();r=json.loads(raw)
    assert r['status']=='passed' and r['job_id']==receipt['job_id']
    assert r['revision']==receipt['revision']
    assert all(c['exit_code']==0 and c['guard'] is None for c in r['commands'])
    snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory() as temporary:assert snapshot(r['revision'],Path(temporary))==r['source_sha256']
    source=subprocess.check_output(['git','show',r['revision']+':experiments/streaming-client-cli/run.py'],cwd=ROOT,text=True)
    scope={'__file__':str(ROOT/'experiments/streaming-client-cli/run.py'),'__name__':'metadata_review'}
    exec(compile(source,'producing-cli-runner','exec'),scope)
    config=runpy.run_path(str(HERE/'run.py'))['CONFIG']
    scope['verify'].__globals__['CONFIG']=config
    assert scope['verify'](r['fixture'],r['cases'])==json.loads((out/'cases.json').read_text())
    for item in r['libraries'].values():
        path=Path(item['path']);assert path.stat().st_size==item['bytes'] and item['source_revision']==r['revision']
        with path.open('rb') as stream:assert hashlib.file_digest(stream,'sha256').hexdigest()==item['sha256']
    data=Path(r['cache'])/'data'
    rows=[]
    for row in r['cases']:
        label=row['label'];a=row['fresh']['result'];p=a['Plan'];e=a['Encoding']
        for mode in ('dry','fresh','reuse'):
            assert row[mode]==json.loads((out/(label+'-'+mode+'.json')).read_text())
        for mode in ('fresh','reuse'):assert (out/(label+'-'+mode+'.pprof')).stat().st_size>0
        session=data/(label+'-session')
        binding=json.loads((session/'source.json').read_text());commit=json.loads((session/'commit.json').read_text())
        assert commit==json.loads((session/'output-ready.json').read_text())
        assert binding['Revision']==r['revision'] and binding['CodeSHA256']==config['code_sha256']
        assert commit['OutputSHA256']==r['fixture']['output_sha256']
        assert commit['SourceSHA256']==hashlib.sha256((session/'source.json').read_bytes()).hexdigest()
        rows.append(dict(label=label,GPUBlocks=p['Options'].get('GPUBlocks',False),encoding_seconds=e['TotalSeconds'],
            coefficient_seconds=e['CoefficientSeconds'],output_seconds=e['OutputSeconds'],CLI_seconds=row['fresh']['wall_seconds'],
            recovery_CLI_seconds=row['reuse']['wall_seconds'],owned_GPU_MiB=a['BackendOwnedDeviceBytes']/2**20,
            sampled_RSS_MiB=next(c['peak_RSS_bytes']for c in r['commands']if c['label']==label+'-fresh')/2**20,
            work_GiB=p['WorkspaceBytes']/2**30,sha256=a['SHA256']))
    x,y=[row['fresh']['result']['Encoding']['Coefficients']for row in r['cases']]
    for key in ('ReadCalls','WriteCalls','ReadBytes','WriteBytes'):assert x[key]==y[key]
    items={**r['payloads'],**r['preprocessing_source']['files'],**r['reference_source']['files']}
    result=dict(status='worker_metadata_passed_audit_pending',job_id=r['job_id'],revision=r['revision'],
        source_files=len(r['source_sha256']),results_sha256=hashlib.sha256(raw).hexdigest(),
        readback_bytes=sum(x['bytes']for x in items.values()),controller_seconds=r['elapsed_seconds'],rows=rows,
        encoding_reduction_percent=100*(1-rows[1]['encoding_seconds']/rows[0]['encoding_seconds']),
        limitations='Source snapshots/plugin and worker/options/commit/profile metadata checked; large payload hashes and completed-output source binding await independent CPU audit. No full-size s17/s18 forecast or statistical claim.')
    (out/'worker-review.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(result,indent=2));return result


if __name__=='__main__':
    # The inherited audit executes this file with its own --revision argv.
    if '--metadata-only' in sys.argv[1:]:
        metadata_review()
    else:
        receipt=json.loads((HERE/'submission.json').read_text())
        r=json.loads((HERE/'runs'/receipt['name']/'results.json').read_text())
        for item in r['libraries'].values():
            path=Path(item['path'])
            assert path.stat().st_size==item['bytes'] and item['source_revision']==r['revision']
            with path.open('rb') as stream:assert hashlib.file_digest(stream,'sha256').hexdigest()==item['sha256']
        runpy.run_path(str(ROOT/'experiments/streaming-client-cli/analyze.py'))['analyze'](
            HERE,receipt['name'],receipt['job_id'],runpy.run_path(str(HERE/'run.py'))['CONFIG'])

#!/usr/bin/env python3
"""Recheck retained CLI source, oracle, commit, file, profile and guard evidence."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile
import datetime
import time
import resource
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]

def verify_files(items,phase="saved-payload-checksums"):
    """Keep exact extent/SHA checks observable during large streaming rereads."""
    total=sum(item['bytes'] for item in items.values())
    done=0;began=last=time.monotonic()
    def event(kind,path=''):
        print(json.dumps(dict(utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),
            phase=phase,event=kind,path=str(path),completed_bytes=done,
            total_bytes=total,elapsed_seconds=time.monotonic()-began,
            peak_RSS_bytes=resource.getrusage(resource.RUSAGE_SELF).ru_maxrss*1024)),flush=True)
    event('started')
    for name,item in items.items():
        path=Path(name)
        assert path.stat().st_size==item['bytes']
        digest=hashlib.sha256();count=0
        with path.open('rb') as stream:
            while block:=stream.read(8<<20):
                digest.update(block);count+=len(block);done+=len(block)
                if time.monotonic()-last>=30:
                    event('progress',path);last=time.monotonic()
        assert count==item['bytes'] and digest.hexdigest()==item['sha256']
    assert done==total
    event('completed')


def analyze(here=HERE,name='cli-01',job='91430',config=None):
    run=here/'runs'/name
    r=json.loads((run/'results.json').read_text())
    receipt_path=here/('submission-'+name+'.json')
    if not receipt_path.exists():receipt_path=here/'submission.json'
    receipt=json.loads(receipt_path.read_text())
    assert r['status']=='passed' and r['job_id']==receipt['job_id']==job
    assert r['revision']==receipt['revision']
    snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory() as d:
        assert snapshot(r['revision'],Path(d))==r['source_sha256']
    if 'source_preflight_inputs' in receipt:
        assert len(r['source_sha256'])==receipt['source_preflight_inputs']
    assert all(c['exit_code']==0 and c['guard']is None for c in r['commands'])
    verify_files({**r['payloads'],**r['preprocessing_source']['files'],**r.get('reference_source',{}).get('files',{}),**r.get('oracle_source',{}).get('files',{})})
    # Use the producing verifier, rather than a subsequently changed workload.
    source=__import__('subprocess').check_output(['git','show',r['revision']+':experiments/streaming-client-cli/run.py'],cwd=ROOT,text=True)
    scope={'__file__':str(ROOT/'experiments/streaming-client-cli/run.py'),'__name__':'review'}
    exec(compile(source,'producing-cli-runner','exec'),scope)
    if config is not None:
        assert json.loads((run/'fixture-spec.json').read_text())==config
        scope['verify'].__globals__['CONFIG']=config
    assert scope['verify'](r['fixture'],json.loads((run/'cases.json').read_text()))==r['cases']
    data=Path(r['cache'])/'data'
    for row in r['cases']:
        backend=row['backend'];label=row.get('label',backend);fresh=row['fresh'];reuse=row['reuse']
        for mode,report in (('fresh',fresh),('reuse',reuse)):
            assert report==json.loads((run/(label+'-'+mode+'.json')).read_text())
            assert report['implementation_revision']==r['revision']
            assert Path(report['cpu_profile']).stat().st_size>0
        session=data/(label+'-session')
        binding=json.loads((session/'source.json').read_text())
        commit=json.loads((session/'commit.json').read_text())
        assert commit==json.loads((session/'output-ready.json').read_text())
        assert binding['Revision']==r['revision'] and binding['CodeSHA256']==r['fixture']['code_sha256']
        assert binding['MessageSHA256']==r['payloads'][str(data/'message-packed.bin')]['sha256']
        assert commit['SourceSHA256']==r['payloads'][str(session/'source.json')]['sha256']
        assert commit['OutputSHA256']==r['fixture']['output_sha256']
    if r.get('reference_source'):
        ref=r['reference_source']
        assert hashlib.sha256(Path(ref['results']).read_bytes()).hexdigest()==ref['results_sha256']
        assert 'fixture'not in [c['label']for c in r['commands']]
    if r.get('oracle_source'):
        ref=r['oracle_source']
        assert hashlib.sha256(Path(ref['results']).read_bytes()).hexdigest()==ref['results_sha256']
    assert (run/'fixture.pprof').stat().st_size>0
    result=dict(status='passed',job_id=job,revision=r['revision'],source_files_verified=len(r['source_sha256']),retained_payload_bytes=sum(x['bytes']for x in r['payloads'].values()),controller_seconds=r['elapsed_seconds'],cases=[dict(backend=row['backend'],label=row.get('label',row['backend']),CLI_seconds=row['fresh']['wall_seconds'],API_seconds=row['fresh']['result']['TotalSeconds'],encoding_seconds=row['fresh']['result']['Encoding']['TotalSeconds'],setup_seconds=row['fresh']['result']['BackendSetupSeconds'],recovery_CLI_seconds=row['reuse']['wall_seconds'],owned_host_bytes=row['fresh']['result']['BackendOwnedHostBytes'],owned_device_bytes=row['fresh']['result']['BackendOwnedDeviceBytes'],peak_RSS_bytes=next(c['peak_RSS_bytes']for c in r['commands']if c['label']==row.get('label',row['backend'])+'-fresh'))for row in r['cases']],evidence_sha256={p.name:hashlib.sha256(p.read_bytes()).hexdigest()for p in run.iterdir()if p.is_file()and p.name!='analysis.json'},scope=r['scope'],reference_source=r.get('reference_source'),oracle_source=r.get('oracle_source'))
    (run/'analysis.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps({k:v for k,v in result.items()if k!='evidence_sha256'},indent=2))
if __name__=='__main__':analyze()

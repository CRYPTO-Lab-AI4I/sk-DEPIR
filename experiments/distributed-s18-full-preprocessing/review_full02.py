#!/usr/bin/env python3
"""Review84805's node-interrupted partials;large payload verification is in resume."""
import hashlib,json,runpy,tempfile
from pathlib import Path
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
BASE=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))
P=HERE/'runs/full-02'
r=json.loads((P/'results.json').read_text())
receipt=json.loads((HERE/'submission-full-02.json').read_text())
assert r['job_id']==receipt['job_id']=='84805'
assert r['revision']==receipt['source_revision'] and r['status']=='failed'
with tempfile.TemporaryDirectory() as temporary:
    assert BASE['snapshot'](r['revision'],Path(temporary))==r['source_sha256']
assert not (P/'checkpoint-stop.json').exists()
assert 'Node failure on gnode10' in (P/'s18.log').read_text()
assert 'DUE TO NODE FAILURE' in (P/'checkpoint-stop.log').read_text()
cache=Path(r['cache']);directory=cache/'s18'
source,digest=runpy.run_path(str(HERE/'stop_at_checkpoint.py'))['source_binding'](directory)
assert not (directory/'s18-root-commit.json').exists()
expected=runpy.run_path(str(HERE.parent/'distributed-host-admission/reference.py'))['REFERENCE']
for item in r['s8_publication']['files']:
    data=(cache/'s8'/item['name']).read_bytes()
    assert item==expected['files'][item['name']]
    assert len(data)==item['bytes'] and hashlib.sha256(data).hexdigest()==item['sha256']
workers=[]
for rank in range(16):
    rows=[json.loads(line) for line in (P/f's18-{rank}.stdout.log').read_text().splitlines()]
    samples=[v for v in rows if v.get('kind')=='discovery-sample']
    assert len(samples)==2 and samples[-1]['global_count']==source['header']['K']
    last=[v for v in rows if v.get('kind') in ['workflow-progress','workflow-phase','root-admission']]
    workers.append(dict(rank=rank,maximum_logged_RSS_GiB=max(v.get('peak_rss_bytes',0) for v in rows)/(1<<30),
        samples=[dict(sample=v['sample'],seconds=v['elapsed_seconds'],global_count=v['global_count']) for v in samples],
        last_root_events=last[-2:],profile_bytes=(P/f's18-{rank}.pprof').stat().st_size))
recovery=dict(resume_directory=str(directory),source_sha256=digest,known_prefix=0)
analysis=dict(status='node-interrupted partial pass;no full result',job_id='84805',revision=r['revision'],
 source_files_verified=len(r['source_sha256']),controller_seconds=r['elapsed_seconds'],
 s8_native_canonical_match=True,discovery_checkpoint_metadata_and_size_verified=True,
 source=source,recovery=recovery,workers=workers,
 root_checkpoint=False,intentional_stop=False,
 failure='gnode10 reboot/node failure;automatic cold requeue then refused existing output namespace',
 checksum_boundary='No extra130GB rehash in this review;native coordinator verifies complete archive digest before resumed numerical work',
 node_restart_cause='unknown;requires administrator logs',
 memory_scope='Partial discovery/local-root observations only;not complete pipeline peak or four-node proof')
(P/'analysis.json').write_text(json.dumps(analysis,indent=2)+'\n')
(HERE/'recovery-full-03.json').write_text(json.dumps(recovery,indent=2)+'\n')
print(json.dumps({k:v for k,v in analysis.items() if k not in ['source','workers']},indent=2))

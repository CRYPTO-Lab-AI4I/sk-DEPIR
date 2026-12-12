#!/usr/bin/env python3
"""Current retained CLI header plans; no large payload reads/GPU/work allocation."""
import hashlib
import json
from pathlib import Path
import runpy
import subprocess
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]


def check():
 study=runpy.run_path(str(HERE/'run.py'));c=study['CONFIG']
 receipt=json.loads((ROOT/'experiments/streaming-client-blocks/submission.json').read_text())
 binary=ROOT/receipt['cache']/'pir-encode-ordinary'
 with binary.open('rb') as stream:binary_sha=hashlib.file_digest(stream,'sha256').hexdigest()
 recipe=json.loads((ROOT/receipt['results']/'gpu-blocks-cuda-recipe.json').read_text())
 code=ROOT/'.cache/liftrs'/c['origin']/'online.bin'
 previous=json.loads((ROOT/'experiments'/c['provenance']).read_text())
 assert previous['status']=='passed' and previous['cache_sha256']['online.bin']==c['code_sha256']
 reference=ROOT/'experiments'/c['reference_results'];raw=reference.read_bytes()
 assert hashlib.sha256(raw).hexdigest()==c['reference_results_sha256']
 prior=json.loads(raw);assert prior['status']=='passed' and prior['job_id']==c['reference_job_id']
 data=Path(prior['cache'])/'data'
 for name in ('message-packed.bin','oracle-packed.bin'):
  item=prior['payloads'][str(data/name)];assert (data/name).stat().st_size==item['bytes']
 assert prior['fixture']['output_sha256']==c['oracle_sha256']
 assert hashlib.sha256((reference.parent/'fixture.pprof').read_bytes()).hexdigest()==c['reference_profile_sha256']
 plans=[]
 for schedule,backend,label in study['CLI']['case_schedule']():
  recipe['files'].update(CodePath=str(code),CodeSHA256=c['code_sha256'],MessagePath=str(data/'message-packed.bin'),CodeLimits=study['CLI']['code_limits']())
  o=recipe['options']
  o.update(DiskMode='reuse',FieldPacking='native',GPUBlocks=schedule['gpu_blocks'],HostBufferLimit=c['host_limit'],BackendHostReserve=c.get('backend_host_reserve',8<<20))
  for axis,levels in [('Prefix',schedule['prefix_fuse_levels']),('Full',schedule['fuse_levels'])]:
   o[axis].update(TileBytes=schedule['tile_bytes'],TransposeEdge=schedule['transpose_edge'],FuseLevels=levels,TaylorWords=1<<20,TaylorReads='packed')
  o['Output'].update(RecordPacking='byte',BucketBits=schedule['bucket_bits'],BucketBytes=schedule['bucket_bytes'],TagBytes=schedule['tag_bytes'])
  with tempfile.TemporaryDirectory() as temporary:
   recipe['files']['Directory']=str(Path(temporary)/'unused-session')
   path=Path(temporary)/'recipe.json';path.write_text(json.dumps(recipe))
   report=json.loads(subprocess.check_output([binary,'-config',path,'-dry-run'],cwd=ROOT,text=True,timeout=10))
   plan=report['plan']
   assert report['header_only_unverified'] and 'result' not in report
   assert plan['Header']['K']==c['k'] and plan['Header']['N']==c['n']
   assert plan['Options'].get('GPUBlocks',False)==schedule['gpu_blocks']
   assert plan['WorkspaceBytes']==20<<30 and plan['DeviceBytes']<=512<<20
   assert plan['EncodingHostBytes']+plan['ManagedHostReserveBytes']<=2<<30
   assert not Path(recipe['files']['Directory']).exists()
   plans.append(dict(label=label,plan=plan))
 for k in ('EncodingHostBytes','ManagedHostReserveBytes','DeviceBytes','WorkspaceBytes'):
  assert plans[0]['plan'][k]==plans[1]['plan'][k]
 peak=(20<<30)+(c['k']*16+7)//8+2*c['n']*16//8
 assert peak+(1<<30)<48<<30
 result=dict(status='header_plans_passed',binary_source_revision=receipt['revision'],binary_sha256=binary_sha,
  projected_peak_new_payload_bytes=peak,plans=plans,
  limitations='Header-only retained current94838 CLI and producer manifests; no large source SHA reread,current future-revision build,GPU context/numerical/full-size peak validation. Worker repeats source hashes/planning before encoding.')
 (HERE/'preflight.json').write_text(json.dumps(result,indent=2)+'\n')
 print(json.dumps(dict(status=result['status'],projected_peak_new_payload_GiB=peak/2**30,
  principal_host_with_reserve_MiB=(plans[0]['plan']['EncodingHostBytes']+plans[0]['plan']['ManagedHostReserveBytes'])/2**20,device_plan_MiB=plans[0]['plan']['DeviceBytes']/2**20)))
 return result

if __name__=='__main__':check()

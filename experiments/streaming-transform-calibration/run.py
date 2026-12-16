#!/usr/bin/env python3
"""Import verified CPU/GPU kernel curves,with no new encoding or GPU run."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
SOURCES=(('streaming-resident-width','width-01'),('streaming-memory-spectrum','spectrum-01'))


def main():
 p=argparse.ArgumentParser(description=__doc__);p.add_argument('name');args=p.parse_args();assert args.name.replace('-','').isalnum()
 out=HERE/'runs'/args.name;out.mkdir(parents=True,exist_ok=False)
 models=[];seals={}
 for experiment,name in SOURCES:
  analysis=subprocess.run(['python3','-B',f'experiments/{experiment}/analyze.py'],cwd=ROOT,text=True,capture_output=True,timeout=20)
  (out/(experiment+'-verification.log')).write_text(analysis.stdout+analysis.stderr);assert analysis.returncode==0
  path=ROOT/'experiments'/experiment/'runs'/name/'results.json';raw=path.read_bytes();r=json.loads(raw);assert r['status']=='passed'
  seals[str(path)]=dict(bytes=len(raw),sha256=hashlib.sha256(raw).hexdigest(),revision=r['revision'],job_id=r['job_id'])
  groups={}
  for row in r['cases']:groups.setdefault((row['s'],row['dimension']),[]).append(row)
  for (s,dimension),rows in groups.items():
   for backend in ('cpu','cuda'):
    first=rows[0];points=[]
    for row in rows:
     samples={v['inverse']:v for v in row['samples']if v['backend']==('cpu'if backend=='cpu'else'cuda-hybrid')}
     points.append(dict(ResidentBytes=row['resident_bytes'],ForwardSeconds=samples[False]['total_seconds'],InverseSeconds=samples[True]['total_seconds']))
    models.append(dict(Version=1,Boundary='file-transform',Environment=f'HPC-4workers-warmNFS/profile-{r["job_id"]}',Shape=dict(FieldDegree=s,Dimension=dimension,Workers=4,Backend=backend,Tile=dict(TileBytes=first['tile_words']*first['width'],TransposeEdge=first['transpose_edge'],FuseLevels=first['fused_levels'],TaylorReads=first['taylor_read_mode'],VectorWords=first['vector_words']),FieldPacking='byte',VectorLayout='scalar',InPlace=True,GPUBlocks=backend=='cuda'),Points=points,Provenance=f'{path}; source {r["revision"]}; complete transform incl preload/flush/fsync',Uncertainty='Profiled fixed-order warm HPC NFS,one forward/inverse sample per point;exact geometry only;not pipeline/native cache,complete encoding,consumer storage or confidence bound.'))
 assert len(models)==6
 (out/'models.json').write_text(json.dumps(models,indent=2)+'\n')
 go=ROOT/'.cache/liftrs/toolchains/go1.27.3-linux-amd64/go/bin/go'
 env=dict(os.environ,GOTOOLCHAIN='local',CGO_ENABLED='0',GOMAXPROCS='2',GOPROXY='off',GOSUMDB='off',GOCACHE='/tmp/sk-depir-go-cache',PIR_TRANSFORM_MODELS=str(out/'models.json'),PIR_TRANSFORM_MODEL_OUT=str(out))
 cmd=[str(go),'test','./encoding/liftrs-shared','-run','^TestStreamingTransformCalibration(Replay)?$','-count=1','-timeout=15s','-v']
 c=subprocess.run(cmd,cwd=ROOT,env=env,capture_output=True,text=True,timeout=25);(out/'tests.log').write_text(c.stdout+c.stderr);assert c.returncode==0,(c.stdout,c.stderr)
 result=dict(status='passed',revision=subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip(),command=cmd,sources=seals,models_sha256=hashlib.sha256((out/'models.json').read_bytes()).hexdigest(),models=len(models),heldout=json.loads((out/'heldout.json').read_text()),scope='Offline exact-geometry independent serialized per-transform CPU/GPU cache curves;not complete-client/range forecasts or native/pipeline-cache interpolation. No encoding,GPU allocation or new performance measurement.')
 (out/'results.json').write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(dict(status='passed',models=len(models),results=str(out))))


if __name__=='__main__':main()

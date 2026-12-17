#!/usr/bin/env python3
"""Complete cost hypotheses across host RAM budgets;no numerical encoding."""
import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import subprocess
import model

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
ANCHORS={
 'cpu15':'experiments/streaming-s15-cpu/runs/cpu-01/disk-cpu-fresh.json',
 'cpu17':'experiments/streaming-s17-candidate/runs/cpu-01/candidate-cpu-fresh.json',
 'gpu16':'experiments/streaming-s16-blocks/runs/paired-01/gpu-blocks-cuda-fresh.json',
 'gpu17':'experiments/streaming-s17-candidate/runs/cuda-01/candidate-cuda-fresh.json',
 'gpu17native':'experiments/streaming-s17-gpu/runs/native-gpu-blocks-01/native-gpu-blocks-cuda-fresh.json',
}
WORKSPACE='experiments/streaming-workspace/runs/workspace-01/cases.json'
NATIVE='experiments/streaming-native-workspace/runs/native-01/cases.json'
WIDE='experiments/streaming-coupled-cache/runs/coupled-01/cases.json'
S18_CODE=ROOT/'.cache/liftrs/distributed-s18-full-preprocessing/full-03/s18/s18-code.bin'


def main():
 p=argparse.ArgumentParser(description=__doc__);p.add_argument('name');p.add_argument('--curve-source',choices=('wide','s10'),default='wide');p.add_argument('--allow-projection-configs',action='store_true',help='Explicitly export hypothesis-based configurations;does not execute them.');a=p.parse_args();assert a.name.replace('-','').isalnum()
 out=HERE/'runs'/a.name;out.mkdir(parents=True,exist_ok=False)
 seals={}
 def load(name):
  path=ROOT/name;raw=path.read_bytes();seals[name]=dict(bytes=len(raw),sha256=hashlib.sha256(raw).hexdigest());return json.loads(raw)
 anchors={key:load(path)for key,path in ANCHORS.items()}
 workspace,native=load(WORKSPACE),load(NATIVE)
 wide=load(WIDE)if a.curve_source=='wide'else None
 # Original analyzers verify coupled fixtures,profiles,immutable source and library.
 for experiment in (('streaming-coupled-cache',)if wide is not None else('streaming-workspace','streaming-native-workspace')):
  c=subprocess.run(['python3','-B',f'experiments/{experiment}/analyze.py'],cwd=ROOT,text=True,capture_output=True,timeout=20)
  (out/(experiment+'-verification.log')).write_text(c.stdout+c.stderr);assert c.returncode==0
 items=[]
 for s in (16,17,18):
  for backend in ('cpu','cuda'):
   for family in ('compact','native'):
    if backend=='cpu'and family=='native':continue # No complete matching CPU native/packed baseline.
    source=('cpu15'if s==16 else'cpu17')if backend=='cpu'else('gpu16'if s==16 and family=='native'else'gpu17native'if family=='native'else'gpu17')
    seed=('cpu17'if backend=='cpu'else source)
    r=anchors[seed]['result'];options=copy.deepcopy(r['Plan']['Options'])
    options['HostBufferLimit']=0
    if family=='compact':options['FieldPacking']='byte'
    header=anchors['gpu16'if s==16 else'cpu17']['result']['Plan']['Header']
    curve_s,curves=model.measured_width_curves(wide,s,backend)if wide is not None else(10,model.coupled_curves(workspace,native,backend))
    curve_source=WIDE if wide is not None else WORKSPACE+' and '+NATIVE
    items.append(dict(S=s,Backend=backend,Family=family,Header=header,HeaderPath=str(S18_CODE)if s==18 else'',Options=options,Baseline=model.baseline(anchors[source],s,ANCHORS[source]),Curves=curves,CurveSourceS=curve_s,CurveProvenance=curve_source+f';field s={curve_s},synthetic coupled profile'if wide is not None else curve_source+';s10 coupled coverage hypothesis'))
 revision=subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip()
 manifest=dict(Items=items,AllowProjectionConfigs=a.allow_projection_configs,Revision=revision)
 (out/'input.json').write_text(json.dumps(manifest,indent=2)+'\n')
 env=dict(os.environ,GOTOOLCHAIN='local',CGO_ENABLED='0',GOMAXPROCS='2',GOPROXY='off',GOSUMDB='off',GOCACHE='/tmp/sk-depir-go-cache',PIR_COMPLETE_FORECAST_INPUT=str(out/'input.json'),PIR_COMPLETE_FORECAST_OUT=str(out))
 go=ROOT/'.cache/liftrs/toolchains/go1.27.3-linux-amd64/go/bin/go'
 cmd=[str(go),'test','./encoding/liftrs-shared','-run','^TestStreamingCompleteForecast(Grid|Response)$','-count=1','-timeout=20s','-v']
 c=subprocess.run(cmd,cwd=ROOT,env=env,text=True,capture_output=True,timeout=25);(out/'tests.log').write_text(c.stdout+c.stderr);assert c.returncode==0,(c.stdout,c.stderr)
 rows=json.loads((out/'grid.json').read_text());assert len(rows)==135
 checks=model.prediction_checks(anchors)
 for row in rows:
  p=row['nominal_choice']['Plan'];b=row['budget']
  assert p['HostBytes']+b['Memory']['HeadroomBytes']+b['TransportBytes']<=b['Memory']['TotalBytes']
  assert row['s']in(16,17,18)and row['RAM_GiB']in(16,24,32,48,64)
  if row['family']=='native':assert p['Numerical'].get('ResidentPoolBytes',0)==0
 record=dict(status='passed',revision=revision,command=cmd,sources=seals,source_s18_header=dict(path=str(S18_CODE),bytes=S18_CODE.stat().st_size,scope='Read canonical53-byte header/extent only;whole artifact verification remains published85695 evidence,not repeated here.'),historical_checks=checks,curve_source=a.curve_source,rows=len(rows),projection_configs=a.allow_projection_configs,scope='Exact resource/traffic plans plus explicit coupled coverage/NlogN hypotheses and hypothetical serial transport. Not measured target RAM speedups,consumer predictions,default promotion or a conservative runtime bound.')
 (out/'results.json').write_text(json.dumps(record,indent=2)+'\n')
 summary=['# Complete forecast grid','', 'All times below are hypotheses in hours. Coupled curve source: '+a.curve_source+'. Four CPU workers;one H200 for CUDA.20% headroom(min2 GiB),256 MiB transport reserve,4-MiB verified chunks,assumed100 MiB/s input/output +5 ms/fetch +50-ms commit.','', '|s|Backend / family|RAM GiB|Nominal cache GiB / format|Peak work GiB|No cache-response hours|Nominal hours|','|---|---|---|---|---|---|---|']
 for row in rows:
  if row['reserve_percent']!=20:continue
  choice=row['nominal_choice'];p=choice['Plan'];o=p['Numerical']['Options'];summary.append(f'|{row["s"]}|{row["backend"]} / {row["family"]}|{row["RAM_GiB"]}|{p["Numerical"].get("ResidentPoolBytes",0)/model.GIB:.2f} / {o.get("ResidentFormat")or"none"}|{p["LocalFileBytes"]/model.GIB:.2f}|{row["baseline_complete_seconds"]/3600:.2f}|{choice["Estimate"]["Seconds"]/3600:.2f}|')
 (out/'summary.md').write_text('\n'.join(summary)+'\n');print(json.dumps(dict(status='passed',rows=len(rows),projection_configs=len(list(out.glob('projection-*.json'))),results=str(out))))


if __name__=='__main__':main()

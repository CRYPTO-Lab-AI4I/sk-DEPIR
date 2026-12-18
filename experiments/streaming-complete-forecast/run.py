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
SOURCE=ROOT # A caller may freeze executable/model sources separately from saved evidence.
SOURCE_REVISION=None
ANCHORS={
 'cpu15':'experiments/streaming-s15-cpu/runs/cpu-01/disk-cpu-fresh.json',
 'cpu17':'experiments/streaming-s17-candidate/runs/cpu-01/candidate-cpu-fresh.json',
 'gpu16':'experiments/streaming-s16-blocks/runs/paired-01/gpu-blocks-cuda-fresh.json',
 'gpu17':'experiments/streaming-s17-candidate/runs/cuda-01/candidate-cuda-fresh.json',
 'gpu17native':'experiments/streaming-s17-gpu/runs/native-gpu-blocks-01/native-gpu-blocks-cuda-fresh.json',
}
WORKSPACE='experiments/streaming-workspace/runs/workspace-01/cases.json'
NATIVE='experiments/streaming-native-workspace/runs/native-01/cases.json'
DIRECT='experiments/streaming-coupled-s17/runs/s17-01/cases.json'
WIDE='experiments/streaming-coupled-cache/runs/coupled-01/cases.json'
UNION='experiments/streaming-union-client/runs/client-01/analysis.json'
CODEC='experiments/streaming-union-codec/runs/codec-01/analysis.json'
CODEC_GATE='experiments/streaming-codec-client/runs/client-01/analysis.json'
LAYOUT='experiments/streaming-vector-layout/runs/layout-01/cases.json'
ARITHMETIC='experiments/streaming-runtime-arithmetic/runs/runtime-01/analysis.json'
S18_CODE=ROOT/'.cache/liftrs/distributed-s18-full-preprocessing/full-03/s18/s18-code.bin'


def arguments():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('name')
    p.add_argument('--curve-source', choices=('verified', 'wide', 's10'), default='verified')
    p.add_argument('--ram-gib', type=int, nargs='+', default=[16, 24, 32, 48, 64],
                   help='Total host RAM allowances; planning only.')
    p.add_argument('--disk-gib', type=int, default=0,
                   help='Optional private workspace cap; zero leaves it uncapped.')
    p.add_argument('--allow-projection-configs', action='store_true',
                   help='Explicitly export hypothesis-based configurations; never execute them.')
    p.add_argument('--cpu-arithmetic', choices=('portable', 'compare'), default='compare',
                   help='Compare explicit HPC clmul choices where verified, or retain portable only.')
    p.add_argument('--native-phase-share', type=float, default=.5,
                   help='Assumed native share of row/column phase clocks; 0..1, not a measurement.')
    p.add_argument('--taylor-snapshot', choices=('packed', 'compare'), default='compare',
                   help='Compare explicit compact union choices; no API default change.')
    p.add_argument('--taylor-gain-transfer', type=float, default=.5,
                   help='Assumed transfer fraction for small-geometry Taylor gains, 0..1.')
    p.add_argument('--field-codec', choices=('go', 'native', 'native-decode'), default='go',
                   help='Explicit codec cohort for union/clmul compact choices; Go controls separate.')
    p.add_argument('--codec-gain-transfer', type=float, default=.5,
                   help='Assumed transfer fraction of matched codec Taylor gain, 0..1.')
    p.add_argument('--vector-layout', choices=('scalar', 'native'), default='scalar',
                   help='Explicit layout cohort; native prices only measured64-MiB clmul/native-codec choices.')
    p.add_argument('--layout-gain-transfer', type=float, default=.5,
                   help='Assumed transfer of layout-only phase gain,0..1;prefix/cache transfer remains unknown.')
    p.add_argument('--cache-composition', choices=('legacy', 'residual-native'), default='legacy',
                   help='Residual mode applies cache response only outside modeled CPU callbacks.')
    return p.parse_args()


def main():
 a=arguments();assert a.name.replace('-','').isalnum()
 assert all(16<=r<=128 for r in a.ram_gib)and len(set(a.ram_gib))==len(a.ram_gib)and 0<=a.disk_gib<=4096
 assert 0<=a.native_phase_share<=1 and 0<=a.taylor_gain_transfer<=1 and 0<=a.codec_gain_transfer<=1 and 0<=a.layout_gain_transfer<=1
 out=HERE/'runs'/a.name;out.mkdir(parents=True,exist_ok=False)
 seals={}
 def load(name):
  path=ROOT/name;raw=path.read_bytes();seals[name]=dict(bytes=len(raw),sha256=hashlib.sha256(raw).hexdigest());return json.loads(raw)
 anchors={key:load(path)for key,path in ANCHORS.items()}
 workspace,native=load(WORKSPACE),load(NATIVE)
 arithmetic=load(ARITHMETIC)if a.cpu_arithmetic=='compare'else None
 if arithmetic is not None:
  c=subprocess.run(['python3','-B','experiments/streaming-runtime-arithmetic/analyze.py'],cwd=ROOT,text=True,capture_output=True,timeout=20)
  (out/'arithmetic-verification.log').write_text(c.stdout+c.stderr);assert c.returncode==0
  arithmetic=load(ARITHMETIC)
  assert arithmetic['status']=='verified'and arithmetic['candidate_acceleration_active']
 union=load(UNION)if a.taylor_snapshot=='compare'and a.cpu_arithmetic=='compare'else None
 if union is not None:
  c=subprocess.run(['python3','-B','experiments/streaming-union-client/analyze.py'],cwd=ROOT,text=True,capture_output=True,timeout=20)
  (out/'union-verification.log').write_text(c.stdout+c.stderr);assert c.returncode==0
  union=load(UNION)
  assert union['status']=='verified'and union['job_id']=='96922'
 codec=None
 if a.field_codec!='go':
  assert union is not None,'native codec projections require union/clmul evidence'
  for experiment,path,job in (('streaming-union-codec',CODEC,'96926'),('streaming-codec-client',CODEC_GATE,'96928')):
   c=subprocess.run(['python3','-B',f'experiments/{experiment}/analyze.py'],cwd=ROOT,text=True,capture_output=True,timeout=20)
   (out/(experiment+'-verification.log')).write_text(c.stdout+c.stderr);assert c.returncode==0
   verified=load(path);assert verified['status']=='verified'and verified['job_id']==job
  codec=load(CODEC)
 layout=None
 if a.vector_layout=='native':
  assert a.field_codec=='native'and union is not None,'layout evidence needs native codec and union/clmul cohort'
  c=subprocess.run(['python3','-B','experiments/streaming-vector-layout/analyze.py'],cwd=ROOT,text=True,capture_output=True,timeout=20)
  (out/'layout-verification.log').write_text(c.stdout+c.stderr);assert c.returncode==0
  layout=load(LAYOUT)
 wide=load(WIDE)if a.curve_source!='s10'else None
 if a.curve_source=='verified':
  wide,evidence=model.combined_width_evidence(wide,load(DIRECT))
  (out/'response-evidence.json').write_text(json.dumps(evidence,indent=2)+'\n')
 # Original analyzers verify coupled fixtures,profiles,immutable source and library.
 for experiment in (('streaming-coupled-cache','streaming-coupled-s17')if a.curve_source=='verified'else('streaming-coupled-cache',)if wide is not None else('streaming-workspace','streaming-native-workspace')):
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
    curve_source=(WIDE+' and '+DIRECT if a.curve_source=='verified'else WIDE) if wide is not None else WORKSPACE+' and '+NATIVE
    arithmetic_phases=model.arithmetic_phase_evidence(anchors['cpu17'],s,arithmetic)if backend=='cpu'and s>=17 and arithmetic is not None else dict(EligibleSeconds=0,ArithmeticSavingsSeconds=0,Evidence=[])
    union_phases=model.union_phase_evidence(anchors[source],s,backend,union)if s>=17 and family=='compact'and union is not None else dict(EligibleSeconds=0,SavingsSeconds=0,Evidence=[])
    codec_phases=model.codec_phase_evidence(s,backend,a.field_codec,codec)if union_phases['SavingsSeconds']>0 and codec is not None else dict(Ratio=0,Evidence=[])
    layout_phases=model.layout_phase_evidence(anchors[source],s,backend,arithmetic_phases,layout)if s>=17 and family=='compact'and layout is not None else []
    items.append(dict(Layout=layout_phases,Codec=codec_phases,Union=union_phases,Arithmetic=arithmetic_phases,S=s,Backend=backend,Family=family,Header=header,HeaderPath=str(S18_CODE)if s==18 else'',Options=options,Baseline=model.baseline(anchors[source],s,ANCHORS[source]),Curves=curves,CurveSourceS=curve_s,CurveProvenance=curve_source+f';field s={curve_s},synthetic coupled profile'if wide is not None else curve_source+';s10 coupled coverage hypothesis'))
 revision=SOURCE_REVISION or subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip()
 source_paths=['experiments/streaming-complete-forecast/'+p for p in('run.py','model.py','test_model.py')]+['encoding/liftrs-shared/streaming_complete_forecast_test.go']
 source_sha256={p:hashlib.sha256((SOURCE/p).read_bytes()).hexdigest()for p in source_paths}
 working_tree_changes=subprocess.check_output(['git','diff','--name-only','HEAD'],cwd=ROOT,text=True).splitlines()
 manifest=dict(CacheComposition=a.cache_composition,VectorLayout=a.vector_layout,LayoutGainTransfer=a.layout_gain_transfer,FieldCodec=a.field_codec,CodecGainTransfer=a.codec_gain_transfer,TaylorGainTransfer=a.taylor_gain_transfer,NativePhaseShare=a.native_phase_share,SourceSHA256=source_sha256,RAMGiB=a.ram_gib,CombinedFileBytes=a.disk_gib<<30,Items=items,AllowProjectionConfigs=a.allow_projection_configs,Revision=revision)
 (out/'input.json').write_text(json.dumps(manifest,indent=2)+'\n')
 env=dict(os.environ,GOTOOLCHAIN='local',CGO_ENABLED='0',GOMAXPROCS='2',GOPROXY='off',GOSUMDB='off',GOCACHE=os.environ.get('GOCACHE','/tmp/sk-depir-go-cache'),PIR_COMPLETE_FORECAST_INPUT=str(out/'input.json'),PIR_COMPLETE_FORECAST_OUT=str(out))
 go=ROOT/'.cache/liftrs/toolchains/go1.27.3-linux-amd64/go/bin/go'
 cmd=[str(go),'test','./encoding/liftrs-shared','-run','^TestStreamingCompleteForecast(Grid|Response)$','-count=1','-timeout=20s','-v']
 c=subprocess.run(cmd,cwd=SOURCE,env=env,text=True,capture_output=True,timeout=25);(out/'tests.log').write_text(c.stdout+c.stderr);assert c.returncode==0,(c.stdout,c.stderr)
 rows=json.loads((out/'grid.json').read_text());assert len(rows)==27*len(a.ram_gib)
 checks=model.prediction_checks(anchors)
 for row in rows:
  p=row['nominal_choice']['Plan'];b=row['budget']
  assert p['HostBytes']+b['Memory']['HeadroomBytes']+b['TransportBytes']<=b['Memory']['TotalBytes']
  assert row['s']in(16,17,18)and row['RAM_GiB']in a.ram_gib
  if row['family']=='native':assert p['Numerical'].get('ResidentPoolBytes',0)==0
 record=dict(status='passed',revision=revision,source_sha256=source_sha256,working_tree_changes=working_tree_changes,command=cmd,sources=seals,source_s18_header=dict(path=str(S18_CODE),bytes=S18_CODE.stat().st_size,scope='Read canonical53-byte header/extent only;whole artifact verification remains published85695 evidence,not repeated here.'),historical_checks=checks,curve_source=a.curve_source,cpu_arithmetic=a.cpu_arithmetic,native_phase_share=a.native_phase_share,taylor_snapshot=a.taylor_snapshot,taylor_gain_transfer=a.taylor_gain_transfer,vector_layout=a.vector_layout,layout_gain_transfer=a.layout_gain_transfer,cache_composition=a.cache_composition,field_codec=a.field_codec,codec_gain_transfer=a.codec_gain_transfer,rows=len(rows),projection_configs=a.allow_projection_configs,scope='Exact resource/traffic plans plus explicit coupled coverage/NlogN hypotheses and hypothetical serial transport. Not measured target RAM speedups,consumer predictions,default promotion or a conservative runtime bound.')
 if a.allow_projection_configs:
  selections=json.loads((out/'selection.json').read_text());assert len(selections)==6*len(a.ram_gib)
  record['selection_configs']=len(selections)
  record['combined_private_disk_cap_bytes']=a.disk_gib<<30
 (out/'results.json').write_text(json.dumps(record,indent=2)+'\n')
 summary=['# Complete forecast grid','', 'All times below are hypotheses in hours. Coupled curve source: '+a.curve_source+'. Four CPU workers;one H200 for CUDA.20% headroom(min2 GiB),256 MiB transport reserve,4-MiB verified chunks,assumed100 MiB/s input/output +5 ms/fetch +50-ms commit.','', 'Native row/column phase share assumed '+str(a.native_phase_share)+'. CPU clmul uses verified field-matched callbacks;cache interaction and complete phase compute share remain unmeasured. Portable-only/no-gain sensitivities retained. No GPU arithmetic gain assumed.','', 'Cache composition '+a.cache_composition+';layout cohort '+a.vector_layout+';layout transfer '+str(a.layout_gain_transfer)+'. Native callback work is not cacheable in residual mode. Layout gains touch only measured row/column layout at64MiB,not callback/I/O/output.', '', 'Explicit codec cohort '+a.field_codec+';codec Taylor gain transfer '+str(a.codec_gain_transfer)+'. Native codec ratios apply only to residual union Taylor,not original packed time. Go cohort and zero/full sensitivities remain independent;no codec gain outside measured compact union/clmul.', '', 'Taylor-only gain transfer fraction assumed '+str(a.taylor_gain_transfer)+'. Native-file/s16/portable-CPU union costs excluded;packed alternatives and zero/full transfer sensitivities retained.','', '|s|Backend / family / CPU arithmetic / snapshot / codec / layout|RAM GiB|Nominal cache GiB / format|Peak work GiB|No cache-response hours|Nominal hours|','|---|---|---|---|---|---|---|']
 for row in rows:
  if row['reserve_percent']!=20:continue
  choice=row['nominal_choice'];p=choice['Plan'];o=p['Numerical']['Options'];summary.append(f'|{row["s"]}|{row["backend"]} / {row["family"]} / {o.get("CPUArithmetic")or"portable"} / {o.get("Prefix",{}).get("TaylorSnapshot")or"packed"} / {o.get("FieldCodec")or"go"} / {o.get("VectorLayout")or"scalar"}|{row["RAM_GiB"]}|{p["Numerical"].get("ResidentPoolBytes",0)/model.GIB:.2f} / {o.get("ResidentFormat")or"none"}|{p["LocalFileBytes"]/model.GIB:.2f}|{row["baseline_complete_seconds"]/3600:.2f}|{choice["Estimate"]["Seconds"]/3600:.2f}|')
 (out/'summary.md').write_text('\n'.join(summary)+'\n');print(json.dumps(dict(status='passed',rows=len(rows),projection_configs=len(list(out.glob('projection-*.json'))),results=str(out))))


if __name__=='__main__':main()

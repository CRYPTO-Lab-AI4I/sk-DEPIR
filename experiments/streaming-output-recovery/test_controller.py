#!/usr/bin/env python3
"""Pure managed-commit/reuse coverage atop existing full-pipeline invariants."""
import copy
from pathlib import Path
import runpy
m=runpy.run_path(str(Path(__file__).with_name('run.py')))
g=m['BASE']['main'].__globals__
assert g['HERE']==Path(__file__).resolve().parent and g['BUDGET']['GPUs']==1 and g['BUDGET']['cpus']==4
rows=runpy.run_path(str(m['ROOT']/'experiments/streaming-local-client/test_controller.py'))['rows'][1:]
for row in rows:
 for s in row['samples']:
  s['plan']['Options']['HostLimit']=32<<20
  s['encode_calls']=1
  s['managed']=dict(HostReserveBytes=1<<20,MetadataDiskBytes=6*65536,Path='/session/encoded.bin',Recovered=False,RepairedCommitMetadata=False,Stats=s['stats'],TotalSeconds=5,BindingSeconds=1,RecoverySeconds=0,PublicationSeconds=.2)
  s['recovery']=dict(s['managed'],Recovered=True,TotalSeconds=2,RecoverySeconds=.5)
assert m['verify'](rows)==rows
for mutate in (lambda r:r[0]['samples'][0].update(encode_calls=2),lambda r:r[0]['samples'][1]['recovery'].update(Recovered=False),lambda r:r[0]['samples'][0]['managed'].update(Path='/session/encoded.partial'),lambda r:r[0]['samples'][0]['managed'].update(TotalSeconds=1)):
 bad=copy.deepcopy(rows);mutate(bad)
 try:m['verify'](bad)
 except AssertionError:pass
 else:raise AssertionError('invalid managed reuse accepted')
print('Managed publication/reuse/clock/callback coverage checks passed')

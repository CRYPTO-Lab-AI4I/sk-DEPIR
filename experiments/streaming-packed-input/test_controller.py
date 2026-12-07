#!/usr/bin/env python3
"""Packed source extent/staging/physical-byte checks atop shared canonical evidence."""
import copy
from pathlib import Path
import runpy
m=runpy.run_path(str(Path(__file__).with_name('run.py')))
g=m['BASE']['main'].__globals__
assert g['HERE']==Path(__file__).resolve().parent and g['BUDGET']['GPUs']==1 and g['BUDGET']['cpus']==4
rows=runpy.run_path(str(m['ROOT']/'experiments/streaming-canonical-output/test_controller.py'))['rows']
for r in rows:
    r.update(packed_input=True,input_bytes=(r['k']*r['s']+7)//8,input_staging_bytes=(min(r['k'],256)*r['s']+7)//8+1)
    for s in r['samples']:
        s.update(packed_input_read_calls=(r['k']+255)//256,packed_input_read_bytes=r['input_bytes'])
assert m['verify'](rows)==rows
for mutate in (lambda r:r.pop(),lambda r:r[0].update(packed_input=False),lambda r:r[1].update(input_bytes=4*r[1]['k']),lambda r:r[1].update(input_staging_bytes=0),lambda r:r[0]['samples'][1].update(packed_input_read_bytes=0),lambda r:r[1]['samples'][0].update(packed_input_read_calls=0)):
    bad=copy.deepcopy(rows);mutate(bad)
    try:m['verify'](bad)
    except AssertionError:pass
    else:raise AssertionError('invalid packed-source evidence accepted')
print('Packed-input namespace/staging/physical-read/canonical checks passed')

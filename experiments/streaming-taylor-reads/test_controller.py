#!/usr/bin/env python3
"""No-device regression: matched source-read savings cannot hide changed GPU/I/O work."""
import copy
from pathlib import Path
import runpy
m=runpy.run_path(str(Path(__file__).with_name('run.py')))
g=m['BASE']['main'].__globals__
assert g['HERE']==Path(__file__).resolve().parent and g['BUDGET']['GPUs']==1 and g['BUDGET']['cpus']==4
# Reuse the established FFT fixture rather than maintain another sample schema.
fixture=runpy.run_path(str(m['ROOT']/'experiments/streaming-file-fft/test_controller.py'))['rows'][2:]
rows=[]
for mode in ('packed','coalesced'):
    group=copy.deepcopy(fixture)
    for r in group:
        r['taylor_read_mode']=mode
        r['taylor_scratch_bytes']=r['tile_words']*r['width']if mode=='coalesced'else 0
        r['storage_host_payload_bytes']+=r['taylor_scratch_bytes']
        for s in r['samples']:
            s['read_calls']=10 if mode=='packed'else 5
            s['read_bytes']*=2 if mode=='packed'else 1
    rows+=group
assert m['verify'](rows)==rows
for mutate in (lambda r:r.pop(),lambda r:r[2].update(taylor_scratch_bytes=0),lambda r:r[2]['samples'][0].update(read_calls=10),lambda r:r[2]['samples'][0].update(output_sha256='wrong'),lambda r:r[3]['samples'][2].update(gpu_tile_calls=100),lambda r:r[3]['samples'][0].update(write_bytes=1)):
    bad=copy.deepcopy(rows);mutate(bad)
    try:m['verify'](bad)
    except AssertionError:pass
    else:raise AssertionError('changed/incomplete comparison accepted')
print('Taylor-read namespace/resource/oracle/paired-I/O/GPU invariants passed')

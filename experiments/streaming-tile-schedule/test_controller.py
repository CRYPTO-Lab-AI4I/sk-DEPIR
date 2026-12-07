#!/usr/bin/env python3
"""Pure namespace/budget/hash/shape/monotonic-work regression, no GPU or scheduler."""
import copy
from pathlib import Path
import runpy
m=runpy.run_path(str(Path(__file__).with_name('run.py')))
g=m['BASE']['main'].__globals__
assert g['HERE']==Path(__file__).resolve().parent and g['BUDGET']['GPUs']==1 and g['BUDGET']['cpus']==4
fixture=runpy.run_path(str(m['ROOT']/'experiments/streaming-file-fft/test_controller.py'))['rows'][2:]
rows=[]
for i,(tile,fused,edge)in enumerate(((8192,3,64),(65536,6,128),(262144,8,256))):
    group=copy.deepcopy(fixture)
    for r in group:
        r.update(tile_words=tile,fused_levels=fused,transpose_edge=edge,taylor_read_mode='packed',taylor_scratch_bytes=0,storage_host_payload_bytes=4*tile*r['width'])
        for s in r['samples']:
            s.update(read_calls=30-5*i,write_calls=30-5*i,read_bytes=(30-5*i)*r['elements']*r['width'],write_bytes=(10-i)*r['elements']*r['width'])
            if s['backend']=='cuda-hybrid':
                s.update(gpu_tile_calls=10-i,gpu_H2D_payload_bytes=100-20*i,gpu_D2H_payload_bytes=100-20*i)
    rows+=group
assert m['verify'](rows)==rows
for mutate in (lambda r:r.pop(),lambda r:r[2].update(fused_levels=9),lambda r:r[4].update(storage_host_payload_bytes=1),lambda r:r[2]['samples'][2].update(gpu_tile_calls=10),lambda r:r[3]['samples'][0].update(output_sha256='wrong'),lambda r:r[4]['samples'][0].update(read_bytes=r[2]['samples'][0]['read_bytes'])):
    bad=copy.deepcopy(rows);mutate(bad)
    try:m['verify'](bad)
    except AssertionError:pass
    else:raise AssertionError('invalid coupled schedule accepted')
print('Tile/fusion schedule budget/shape/hash/file/GPU workload checks passed')

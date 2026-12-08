#!/usr/bin/env python3
"""Ensure the shared runner uses the explicitly admitted wider schedule."""
from pathlib import Path
import runpy
m=runpy.run_path(str(Path(__file__).with_name('run.py')))
c=m['CONFIG'];cli=m['CLI'];g=cli['BASE']['main'].__globals__
assert g['HERE']==Path(__file__).resolve().parent
assert cli['verify'].__globals__['CONFIG']==c
assert (c['s'],c['k'],c['n'])==(10,146641,1048576)
assert c['tile_bytes']==4<<20 and c['transpose_edge']==1024 and c['fuse_levels']==8
assert c['code_sha256']==m['S10']['CONFIG']['code_sha256']
assert g['BUDGET']['GPUs']==1 and g['BUDGET']['cpus']==4 and g['BUDGET']['cache_GiB']==2
# Both full and prefix transpose shapes fit without any submatrix I/O gaps.
assert 1024*1024*4<=c['tile_bytes'] and 1024*512*4<=c['tile_bytes']
print('Shared retained s10 namespace/schedule/capacity checks passed')

#!/usr/bin/env python3
"""Check explicit larger tile/fusion settings within unchanged allocation caps."""
from pathlib import Path
import runpy
m=runpy.run_path(str(Path(__file__).with_name('run.py')));cli=m['CLI'];c=m['CONFIG'];g=cli['BASE']['main'].__globals__
assert g['HERE']==Path(__file__).resolve().parent and g['BUDGET']['GPUs']==1
assert len(cli['case_schedule']())==1 and cli['case_schedule']()[0][1:]==('cuda','cuda')
assert c['host_limit']==512<<20 and c['tile_bytes']==64<<20
assert c['transpose_edge']==4096 and 4096*4096*4==c['tile_bytes']
assert 4096<<c['prefix_fuse_levels']==c['tile_bytes']//4
assert 8192<<c['fuse_levels']==c['tile_bytes']//4
assert 4*c['tile_bytes']+(64<<20)==320<<20 and 320<<20<512<<20
assert c['reference_results_sha256']==m['GPU']['CONFIG']['reference_results_sha256']
assert c['reference_job_id']=='94092' and g['BUDGET']['cache_GiB']==2
print('Larger explicit s13 host/tile/fusion/device plans fit existing allocation caps')

"""Reject incorrect cache lifetime counters before a numerical allocation."""
import copy
import json
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
STUDY=runpy.run_path(str(HERE/'run.py'))


class ControllerTests(unittest.TestCase):
    def test_workspace_accounting(self):
        saved=json.loads(STUDY['SOURCE'].read_text())
        rows=[]
        for name in STUDY['EXPECTED']:
            for backend in ('cpu','cuda'):
                fresh=next(x['fresh']for x in saved['cases']if x['label']=='baseline-'+backend)
                p=copy.deepcopy(fresh['plan']);stats=copy.deepcopy(fresh['result']['Encoding']['Coefficients'])
                if name.startswith('pipeline'):
                    capacity=(1<<20)if name.endswith('partial')else(3<<20)
                    p['ResidentPoolBytes']=capacity
                    stats['Resident']=dict(ResidentBytes=capacity,ReadBytes=0,WriteBytes=capacity,LoadBytes=0,FlushBytes=capacity,CachedReadBytes=100,CachedWriteBytes=100)
                elif name.startswith('transform'):
                    stats['Resident']=dict(LoadBytes=100,FlushBytes=100)
                rows.append(dict(case=name,backend=backend,seconds=1,setup_seconds=1,plan=p,stats=stats,coefficient_sha256='0'*64,output_sha256=saved['fixture']['output_sha256'],owned_device_bytes=fresh['result']['BackendOwnedDeviceBytes']))
        STUDY['verify'](rows)
        rows[-1]['stats']['Resident']['LoadBytes']=1
        with self.assertRaises(AssertionError):STUDY['verify'](rows)

    def test_unchanged_budget(self):
        b=STUDY['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB']),(1,4,16,12,2))
        self.assertTrue((ROOT/'.cache/liftrs/toolchains/go1.27.3-linux-amd64/go/bin/go').is_file())


if __name__=='__main__':unittest.main()

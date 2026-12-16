"""Equal RAM/coverage accounting and new worker selection/budget controls."""
import copy
import json
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
S=runpy.run_path(str(HERE/'run.py'))


class ControllerTests(unittest.TestCase):
    def test_native_accounting(self):
        saved=json.loads(S['PREVIOUS']['SOURCE'].read_text());rows=[]
        for name,fmt,capacity in S['CHOICES']:
            for backend in ('cpu','cuda'):
                fresh=next(x['fresh']for x in saved['cases']if x['label']=='baseline-'+backend)
                p=copy.deepcopy(fresh['plan']);stats=copy.deepcopy(fresh['result']['Encoding']['Coefficients'])
                p['Options']['ResidentScope']='pipeline';p['Options']['ResidentFormat']=fmt;p['ResidentPoolBytes']=capacity
                flushed=capacity//4*3 if fmt=='native' else capacity
                stats['Resident']=dict(ResidentBytes=capacity,ReadBytes=0,WriteBytes=flushed,LoadBytes=0,FlushBytes=flushed)
                rows.append(dict(case=name,backend=backend,seconds=1,setup_seconds=1,plan=p,stats=stats,coefficient_sha256='0'*64,output_sha256=saved['fixture']['output_sha256'],owned_device_bytes=fresh['result']['BackendOwnedDeviceBytes']))
        S['verify'](rows)
        rows[-1]['stats']['Resident']['FlushBytes']+=1
        with self.assertRaises(AssertionError):S['verify'](rows)

    def test_budget_and_selection(self):
        b=S['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB']),(1,4,16,12,2))
        g=S['PREVIOUS']['workload'].__globals__
        self.assertEqual(g['NUMERICAL'],'TestStreamingNativeWorkspaceCoefficientProfile')
        import re
        self.assertFalse(re.search(g['QUICK'],g['NUMERICAL']))
        self.assertTrue(re.search(g['QUICK'],'TestStreamingNativeWorkspace'))


if __name__=='__main__':unittest.main()

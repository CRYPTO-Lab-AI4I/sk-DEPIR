"""Reject incorrect accounting and accidental profile/race selectors."""
import copy
import json
from pathlib import Path
import re
import runpy
import unittest

HERE=Path(__file__).resolve().parent
S=runpy.run_path(str(HERE/'run.py'))

class ControllerTests(unittest.TestCase):
    def test_accounting(self):
        rows=json.loads(S['OLD'].read_text())['cases']
        S['verify'](rows)
        rows=copy.deepcopy(rows);rows[-1]['plan']['ResidentPoolBytes']+=1
        with self.assertRaises(AssertionError):S['verify'](rows)

    def test_cross_job_library_path(self):
        compare=runpy.run_path(str(HERE/'analyze.py'))['comparable_plan']
        plan=dict(Options=dict(Backend='cuda',CUDAPath='/run/a',Workers=4),DeviceBytes=123)
        changed=copy.deepcopy(plan);changed['Options']['CUDAPath']='/run/b'
        self.assertEqual(compare(plan),compare(changed))
        self.assertEqual(plan['Options']['CUDAPath'],'/run/a')
        changed['Options']['Workers']=8
        self.assertNotEqual(compare(plan),compare(changed))

    def test_budget_and_selectors(self):
        b=S['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB']),(1,4,16,12,2))
        g=S['PREVIOUS']['PREVIOUS']['workload'].__globals__
        for name in ('TestStreamingVectorScratch','TestStreamingVectorReadAhead','TestStreamingWorkspacePrefixReference'):
            self.assertTrue(re.search(g['QUICK'],name))
        self.assertFalse(re.search(g['QUICK'],g['NUMERICAL']))
        self.assertTrue(re.search(g['RACE'],'TestStreamingVectorReadAheadErrors'))
        self.assertFalse(re.search(g['RACE'],'TestStreamingVectorScratch'))

if __name__=='__main__':unittest.main()

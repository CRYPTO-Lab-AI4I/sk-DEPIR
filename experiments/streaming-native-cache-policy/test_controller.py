"""Focused schema/admission regression,not invented performance measurements."""
import copy
import json
from pathlib import Path
import runpy
import unittest
HERE=Path(__file__).resolve().parent
SUITE=runpy.run_path(str(HERE/'run.py'))


class PolicyProofs(unittest.TestCase):
    def test_equal_budget_and_policy_binding(self):
        root=HERE.parents[1]
        seeds=json.loads((root/'experiments/streaming-coefficient-workers/runs/workers-01/cases.json').read_text())
        rows=[]
        for s in (17,18):
            for fmt,percent in SUITE['CHOICES']:
                for backend in ('cpu','cuda'):
                    r=copy.deepcopy(next(r for r in seeds if r['s']==s and r['backend']==backend and r['workers']==4 and r['coverage_percent']==0))
                    r.update(format=fmt,coverage_percent=percent,cache_bytes=((1<<22)*percent//100)*(8 if fmt=='native' else 5))
                    if percent:
                        r['stats']['Resident']=dict(ResidentBytes=r['cache_bytes'],LoadBytes=0,FlushBytes=((1<<22)*percent//100)*5,ReadBytes=0,WriteBytes=(1<<22)*5)
                    rows.append(r)
        SUITE['verify'](rows)
        self.assertEqual(len(SUITE['summarize'](rows)),24)
        for key,value in (('cache_bytes',1),('field_codec','go')):
            broken=copy.deepcopy(rows);broken[-1][key]=value
            with self.assertRaises(AssertionError):SUITE['verify'](broken)
        budget=SUITE['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((budget['cpus'],budget['GPUs'],budget['host_GiB']),(4,1,16))


if __name__=='__main__':unittest.main()

"""Accounting assertions and workload-selection regression before allocation."""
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
        data=json.loads((HERE.parents[1]/'experiments/streaming-native-workspace/runs/native-01/cases.json').read_text())
        rows=[]
        for name,capacity,borrow in S['CHOICES']:
            for backend in ('cpu','cuda'):
                case='native-partial-coverage' if name.startswith('partial') else 'native-full-coverage'
                row=copy.deepcopy(next(r for r in data if r['case']==case and r['backend']==backend))
                row['case']=name;row['plan']['Options']['ResidentBorrow']=borrow
                if borrow:row['stats']['Resident'].update(BorrowedCalls=1,BorrowedValues=1)
                rows.append(row)
        S['verify'](rows)
        rows[-1]['stats']['Resident']['ReadBytes']+=1
        with self.assertRaises(AssertionError):S['verify'](rows)

    def test_selection_and_budget(self):
        b=S['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB']),(1,4,16,12,2))
        g=S['PREVIOUS']['workload'].__globals__
        self.assertFalse(re.search(g['QUICK'],g['NUMERICAL']))
        for name in ('TestStreamingNativeBorrow','TestStreamingNativeBorrowAdmission','TestStreamingWorkspacePrefixReference'):
            self.assertTrue(re.search(g['QUICK'],name))
        self.assertTrue(re.search(g['RACE'],'TestStreamingNativeWorkspaceRace'))

if __name__=='__main__':unittest.main()

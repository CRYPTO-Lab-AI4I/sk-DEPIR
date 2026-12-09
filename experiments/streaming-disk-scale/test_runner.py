"""Offline regressions for shared old/new CLI schedule and disk ledgers."""
import copy
import json
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]

class RunnerTests(unittest.TestCase):
    def test_existing_schedule_still_verifies(self):
        previous=runpy.run_path(str(ROOT/'experiments/streaming-taylor-schedules/run.py'))
        record=json.loads((ROOT/'experiments/streaming-taylor-schedules/runs/fusion-01/results.json').read_text())
        previous['CLI']['verify'](record['fixture'],record['cases'])

    def test_reuse_ledger_is_required(self):
        study=runpy.run_path(str(HERE/'run.py'));cli=study['CLI']
        previous=json.loads((ROOT/'experiments/streaming-taylor-schedules/runs/fusion-01/results.json').read_text())
        originals={c['backend']:c for c in previous['cases']if c['label'].startswith('f10-')}
        cases=[]
        for schedule,backend,label in cli['case_schedule']():
            row=copy.deepcopy(originals[backend]);row['label']=label
            for key in ('fresh','reuse'):
                plan=row[key]['result']['Plan'];plan['Options']['DiskMode']=schedule['disk_mode']
                plan['WorkspaceBytes']=(8 if schedule['disk_mode']=='reuse'else 16)*study['CONFIG']['n']
                if schedule['disk_mode']=='reuse':
                    row[key]['result']['Encoding']['Output'].update(PeakWorkBytes=8*study['CONFIG']['n'],PeakWorkAndOutputBytes=8*study['CONFIG']['n'])
            cases.append(row)
        self.assertEqual(len(cases),8)
        cli['verify'](previous['fixture'],cases)
        bad=copy.deepcopy(cases)
        reuse=next(r for r in bad if r['label'].startswith('reuse-'))
        reuse['fresh']['result']['Plan']['WorkspaceBytes']*=2
        with self.assertRaises(AssertionError):cli['verify'](previous['fixture'],bad)

if __name__=='__main__':unittest.main()

"""Keep resource/worker counts fixed while tile/fusion settings change."""
from pathlib import Path
import copy
import json
import runpy
import tempfile
import unittest

STUDY = runpy.run_path(str(Path(__file__).with_name('run.py')))


class ControllerTests(unittest.TestCase):
    def test_schedules_and_existing_budget(self):
        cases = STUDY['CLI']['case_schedule']()
        self.assertEqual(len(cases), 6)
        for (schedule, backend, label), (kind, tile, fused) in zip(cases, [(k,t,f) for k,t,f in [('baseline',1<<20,8),('tile',2<<20,8),('fused',2<<20,9)] for _ in range(2)]):
            self.assertEqual((schedule['tile_bytes'], schedule['fuse_levels']), (tile, fused))
            self.assertEqual(label, kind+'-'+backend)
            self.assertEqual(schedule['gpu_blocks'], backend == 'cuda')
            self.assertEqual((schedule['disk_mode'], schedule['field_packing'], schedule['record_packing'], schedule['taylor_reads']), ('reuse','byte','byte','coalesced'))
        budget = STUDY['CLI']['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((budget['GPUs'],budget['cpus'],budget['host_GiB'],budget['rss_GiB'],budget['cache_GiB']), (1,4,16,12,2))

    def test_returned_plan_binding_and_catalogue_drift(self):
        here = Path(__file__).parent
        plans = json.loads((here/'preflight/memory-plans.json').read_text())
        catalogue = json.loads((here/'preflight/memory-catalogue.json').read_text())
        record = dict(cases=[dict(label=label+'-'+row['backend'], fresh=dict(plan=copy.deepcopy(plan)))
            for row in plans for label,plan in zip(('baseline','tile','fused'),row['plans'])])
        with tempfile.TemporaryDirectory() as d:
            out = Path(d)
            (out/'memory-plans.json').write_text(json.dumps(plans))
            (out/'memory-catalogue.json').write_text(json.dumps(catalogue))
            self.assertEqual(STUDY['verify_plans'](record,out)['execution_plans'],6)
            broken = copy.deepcopy(record)
            broken['cases'][0]['fresh']['plan']['Options']['Workers'] = 8
            with self.assertRaises(AssertionError): STUDY['verify_plans'](broken,out)
            catalogue[-1] = catalogue[0]
            (out/'memory-catalogue.json').write_text(json.dumps(catalogue))
            with self.assertRaises(AssertionError): STUDY['verify_plans'](record,out)


if __name__ == '__main__':
    unittest.main()

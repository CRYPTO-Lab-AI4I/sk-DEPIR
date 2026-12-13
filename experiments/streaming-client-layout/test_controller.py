"""Matched explicit layout/backends and no accidental GPU-block CPU recipe."""
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
STUDY=runpy.run_path(str(HERE/'run.py'))


class ControllerTests(unittest.TestCase):
    def test_explicit_pairing_and_budget(self):
        cases=STUDY['CLI']['case_schedule']()
        self.assertEqual([(s['vector_layout'],b,label)for s,b,label in cases],[(layout,b,layout+'-'+b)for layout in ('scalar','native')for b in ('cpu','cuda')])
        for s,b,_ in cases:
            self.assertEqual(s['gpu_blocks'],b=='cuda')
            self.assertEqual((s['field_packing'],s['record_packing'],s['disk_mode'],s['taylor_reads']),('byte','byte','reuse','coalesced'))
        budget=STUDY['CLI']['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((budget['GPUs'],budget['cpus'],budget['host_GiB'],budget['cache_GiB']),(1,4,16,2))
        self.assertEqual(STUDY['CLI']['BASE']['main'].__globals__['HERE'],HERE)


if __name__=='__main__':unittest.main()

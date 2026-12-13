"""Matched schedules, backend isolation and resource-headroom checks."""
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
STUDY=runpy.run_path(str(HERE/'run.py'))


class ControllerTests(unittest.TestCase):
    def test_candidate_presets_and_cpu_isolation(self):
        for backend,hours in [('cuda',(36,40,48)),('cpu',(84,88,96))]:
            STUDY['configure'](backend)
            c=STUDY['CONFIG'];b=STUDY['BASE']['main'].__globals__['BUDGET']
            cases=STUDY['CLI']['case_schedule']()
            self.assertEqual(len(cases),1)
            s,selected,label=cases[0]
            self.assertEqual((selected,label),(backend,'candidate-'+backend))
            self.assertEqual((s['field_packing'],s['disk_mode'],s['record_packing'],s['taylor_reads']),('byte','reuse','byte','coalesced'))
            self.assertEqual(s.get('gpu_blocks',False),backend=='cuda')
            self.assertEqual((c['cli_seconds'],b['controller_seconds'],b['scheduler_seconds']),tuple(x*3600 for x in hours))
            self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB']),(int(backend=='cuda'),4,16,12,192))
            self.assertEqual(STUDY['BASE']['main'].__globals__['HERE'],HERE)
        with self.assertRaises(AssertionError):STUDY['configure']('auto')


if __name__=='__main__':unittest.main()

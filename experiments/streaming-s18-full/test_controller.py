"""Full-run admission/launcher contracts without numerical encoding."""
from pathlib import Path
import runpy
import unittest
RUN=runpy.run_path(str(Path(__file__).with_name('run.py')))


class FullRunTests(unittest.TestCase):
    def test_role_budgets_and_deadlines(self):
        for role,cpus,gpus in (('prepare',4,0),('cpu',16,0),('cuda',4,1)):
            b=RUN['configure'](role)
            self.assertEqual((b['cpus'],b['GPUs']),(cpus,gpus))
            self.assertLessEqual(b['worker_seconds']+3600,b['controller_seconds'])
            self.assertLess(b['controller_seconds'],b['scheduler_seconds'])
            self.assertLessEqual(b['scheduler_seconds'],100*3600)
            text=Path(__file__).with_name(role+'.sbatch').read_text()
            self.assertIn('--cpus-per-task='+str(cpus),text)
            self.assertIn('--role '+role,text)
            self.assertEqual('gres=gpu:h200:1' in text,bool(gpus))
            if role!='prepare':self.assertGreaterEqual(b['scratch_GiB'],384+64)

    def test_parallel_ssd_admission(self):
        gib=1<<30;fits=RUN['local_ssd_fits']
        self.assertTrue(fits(1700*gib,[(512*gib,0)]))
        self.assertFalse(fits(800*gib,[(512*gib,0)]))
        self.assertTrue(fits(1000*gib,[(512*gib,384*gib)]))

    def test_immutable_code_and_common_paths(self):
        self.assertTrue(str(RUN['CODE']).endswith('full-03/s18/s18-code.bin'))
        self.assertEqual(len(RUN['SHA']),64)
        self.assertTrue(str(RUN['COMMON']).endswith('prepare-01/inputs'))
        with self.assertRaises(ValueError):RUN['configure']('auto')


if __name__=='__main__':unittest.main()

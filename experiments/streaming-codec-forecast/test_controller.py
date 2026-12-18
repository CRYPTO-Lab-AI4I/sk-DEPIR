"""Freeze/resource/cohort regressions; numerical benefits are not asserted here."""
from pathlib import Path
import runpy
import unittest

HERE = Path(__file__).resolve().parent


class ControllerTests(unittest.TestCase):
    def test_existing_budget_and_separate_cohorts(self):
        suite = runpy.run_path(str(HERE / 'run.py'))
        budget = suite['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((budget['cpus'], budget['GPUs'], budget['host_GiB']), (4, 0, 16))
        self.assertEqual([x[1] for x in suite['COHORTS']], ['go', 'native', 'native-decode', 'native'])
        self.assertEqual(suite['COHORTS'][-1][2:], (0, [24]))
        sbatch = (HERE / 'run.sbatch').read_text()
        self.assertNotIn('--gres', sbatch)
        self.assertIn('--no-requeue', sbatch)

    def test_frozen_sources_separate_from_evidence(self):
        text = (HERE / 'invoke.py').read_text()
        self.assertIn('SOURCE=source', text)
        self.assertIn('ROOT=data', text)
        self.assertIn('SOURCE_REVISION=a.revision', text)


if __name__ == '__main__':
    unittest.main()

"""Scenario isolation and declared metadata-only admission."""
from pathlib import Path
import copy
import json
import runpy
import unittest

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]


class ControllerTests(unittest.TestCase):
    def test_controls_reject_unpriced_gpu_changes(self):
        suite = runpy.run_path(str(HERE / 'run.py'))
        previous = ROOT / 'experiments/streaming-codec-forecast/runs/cohorts-01/runs'
        old = {name: json.loads((previous / name / 'grid.json').read_text())
               for name in ('go', 'native', 'native-decode')}
        grids = {name: copy.deepcopy(old[base]) for name, base in
                 (('go', 'go'), ('native-scalar', 'native'), ('native-decode', 'native-decode'), ('native', 'native'))}
        for name, base in (('legacy-go', 'go'), ('legacy-native', 'native'), ('layout-zero', 'native')):
            grids[name] = copy.deepcopy([r for r in old[base] if r['RAM_GiB'] == 24])
        for r in grids['native']:
            old_seconds = r['nominal_choice']['Estimate']['Seconds']
            if r['s'] >= 17 and r['family'] == 'compact':
                r['nominal_choice']['Plan']['Numerical']['Options']['VectorLayout'] = 'native'
                r['nominal_choice']['Estimate']['Seconds'] -= 1
            r['layout_zero_gain_seconds'] = old_seconds
            r['layout_full_gain_seconds'] = r['nominal_choice']['Estimate']['Seconds']
        self.assertEqual(suite['controls'](grids, old)['dominance_rows'], 135)
        r = next(r for r in grids['go'] if r['backend'] == 'cuda')
        r['nominal_choice']['Estimate']['Seconds'] -= 1
        with self.assertRaises(AssertionError):
            suite['controls'](grids, old)

    def test_scenarios_are_separate_and_scalar_control_retained(self):
        suite = runpy.run_path(str(HERE / 'run.py'))
        rows = {r[0]: r for r in suite['COHORTS']}
        self.assertEqual(len(rows), 7)
        self.assertEqual(sum(27*len(r[-1]) for r in rows.values()), 621)
        self.assertEqual(rows['legacy-native'][2:6], (.5, 'scalar', .5, 'legacy'))
        self.assertEqual(rows['native'][2:6], (.93, 'native', .5, 'residual-native'))
        self.assertEqual(rows['native-scalar'][2:6], (.93, 'scalar', .5, 'residual-native'))
        self.assertEqual(rows['layout-zero'][4], 0)
        budget = suite['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((budget['cpus'], budget['GPUs'], budget['host_GiB']), (4, 0, 16))
        self.assertNotIn('--gres', (HERE / 'run.sbatch').read_text())


if __name__ == '__main__':
    unittest.main()

"""Resource admission and expected-fault policy checks before native execution."""
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
S=runpy.run_path(str(HERE/'run.py'))
class ControllerTests(unittest.TestCase):
    def test_budget(self):
        b=S['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB']),(1,4,16,12,2))
        self.assertEqual(S['BASE']['main'].__globals__['HERE'],HERE)
    def test_modes_and_rejection(self):
        self.assertEqual(S['MODES'],('serialized','native','code-corrupt','input-corrupt','write-failure','commit-failure'))
        with self.assertRaises(AssertionError):S['verify_ranges']([],[])
if __name__=='__main__':unittest.main()

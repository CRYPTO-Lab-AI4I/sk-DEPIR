"""Preserve historical verification and account for odd-domain row flags."""
import copy
import json
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
STUDY=runpy.run_path(str(HERE/'run.py'))


class ControllerTests(unittest.TestCase):
    def test_old_cases_and_odd_domain_accounting(self):
        rows=json.loads((ROOT/'experiments/streaming-coefficient-profile/runs/profile-01/cases.json').read_text())
        verify=STUDY['PROFILE']['verify']
        verify(rows)  # Original dimension22 default is unchanged.
        wide=copy.deepcopy(rows[-1])
        wide.update(dimension=25,elements=1<<25,in_place=True)
        wide['storage_host_payload_bytes']+=8192
        verify([wide],expected=(('s18-byte',18,5,36),),dimension=25)
        wide['storage_host_payload_bytes']-=8192
        with self.assertRaises(AssertionError):verify([wide],expected=(('s18-byte',18,5,36),),dimension=25)

    def test_existing_budget_and_retention(self):
        budget=STUDY['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((budget['GPUs'],budget['cpus'],budget['host_GiB'],budget['rss_GiB'],budget['cache_GiB']),(1,4,16,12,2))
        # Four native arrays persisted (input/oracle/CPU+GPU forward), two packed
        # inverse workfiles. Identical fixtures are overwritten across choices.
        payload=4*(1<<25)*8+2*(1<<25)*5
        self.assertEqual(payload,1344<<20)
        self.assertLess(payload+(256<<20),2<<30)
        self.assertLess(5*(128<<20)+(8<<20)+8192,2<<30)
        self.assertEqual(STUDY['BASE']['main'].__globals__['HERE'],HERE)


if __name__=='__main__':unittest.main()

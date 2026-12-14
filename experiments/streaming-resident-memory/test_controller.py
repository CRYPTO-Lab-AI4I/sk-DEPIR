"""Old profile compatibility and exact retention/flush arithmetic controls."""
import copy
import json
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
STUDY=runpy.run_path(str(HERE/'run.py'))


class ControllerTests(unittest.TestCase):
    def test_retention_ledger_and_corruption(self):
        previous=json.loads((ROOT/'experiments/streaming-field-codec-choice/runs/choice-01/cases.json').read_text())
        base=copy.deepcopy(previous[1])
        rows=[]
        for capacity in STUDY['CAPACITIES']:
            row=copy.deepcopy(base);row['resident_bytes']=capacity;row['vector_words']=1<<20;row['in_place']=True
            row['storage_host_payload_bytes']+=capacity
            for x in row['samples']:
                if capacity:
                    x['resident_io']=dict(ResidentBytes=capacity,ReadBytes=capacity,WriteBytes=capacity,CachedReadBytes=x['read_bytes'],CachedWriteBytes=x['write_bytes'],LoadBytes=capacity,FlushBytes=capacity,Load=1,Flush=1)
            rows.append(row)
        STUDY['verify'](rows)
        rows[-1]['samples'][0]['resident_io']['FlushBytes']-=1
        with self.assertRaises(AssertionError):STUDY['verify'](rows)

    def test_existing_budget_and_legacy_verifier(self):
        b=STUDY['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB']),(1,4,16,12,2))
        old=json.loads((ROOT/'experiments/streaming-coefficient-profile/runs/profile-01/cases.json').read_text())
        STUDY['PROFILE']['verify'](old)
        self.assertLess((168+256)<<20,2<<30)


if __name__=='__main__':unittest.main()

"""Check preserved old controls and reject drift in vector-only comparisons."""
import copy
import json
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
STUDY=runpy.run_path(str(HERE/'run.py'))


class ControllerTests(unittest.TestCase):
    def test_exact_vector_delta(self):
        old=json.loads((ROOT/'experiments/streaming-memory-width/runs/width-01/cases.json').read_text())
        rows=[copy.deepcopy(old[i]) for i in (0,2,2)]
        for row,label,limit in zip(rows,('baseline','large','limited'),(0,0,8<<20)):
            row['memory_schedule']=label;row['vector_words']=limit
        for x,z in zip(rows[0]['samples'],rows[2]['samples']):
            before=z['callbacks']['vectors']['calls']
            z['callbacks']['vectors']['calls']=x['callbacks']['vectors']['calls']
            if z['backend']=='cuda-hybrid':z['gpu_tile_calls']+=z['callbacks']['vectors']['calls']-before
        STUDY['verify'](rows)
        rows[2]['samples'][0]['read_bytes']+=1
        with self.assertRaises(AssertionError):STUDY['verify'](rows)

    def test_unchanged_budget(self):
        b=STUDY['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB']),(1,4,16,12,2))


if __name__=='__main__':unittest.main()

"""Metadata proof/admission regression using retained baseline records."""
import copy
import json
from pathlib import Path
import runpy
import unittest
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
SUITE=runpy.run_path(str(HERE/'run.py'))


class WorkerScalingProofs(unittest.TestCase):
    def test_worker_binding_and_backward_geometry(self):
        old=json.loads((ROOT/'experiments/streaming-coefficient-workers/runs/workers-01/cases.json').read_text())
        baseline=[r for r in old if r['workers']==4]
        vectors=json.loads((ROOT/'experiments/streaming-runtime-arithmetic/runs/runtime-01/cases.json').read_text())
        baseline_vectors=[r for r in vectors if r['cpu_arithmetic']=='clmul' and r['words']==1<<23]
        rows=[];geometry=[]
        for workers in SUITE['WORKERS']:
            part=copy.deepcopy(baseline);v=copy.deepcopy(baseline_vectors)
            for row in part+v:row['workers']=workers
            rows.extend(part);geometry.extend(v)
        SUITE['verify'](rows);SUITE['verify_vectors'](geometry)
        rows[-1]['workers']=4
        with self.assertRaises(AssertionError):SUITE['verify'](rows)
        geometry[-1]['samples'][0]['sha256']='wrong'
        with self.assertRaises(AssertionError):SUITE['verify_vectors'](geometry)
        self.assertEqual(SUITE['BASE']['main'].__globals__['BUDGET']['cpus'],16)
        self.assertEqual(SUITE['BASE']['main'].__globals__['BUDGET']['GPUs'],1)


if __name__=='__main__':unittest.main()

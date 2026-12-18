import copy
import json
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
SUITE=runpy.run_path(str(HERE/'run.py'))


class ReaderControls(unittest.TestCase):
    def test_explicit_option_binding(self):
        base=json.loads((HERE.parents[1]/'experiments/streaming-workspace-filesystem/runs/filesystems-01/cases.json').read_text())[8:16]
        rows=[]
        for _,n in SUITE['MODES']:
            part=copy.deepcopy(base)
            for r in part:r.update(transpose_readers=n,transpose_read_bytes=100 if n else 0)
            rows.extend(part)
        SUITE['verify'](rows)
        self.assertEqual(len(SUITE['summarize'](rows)),24)
        rows[-1]['transpose_readers']=0
        with self.assertRaises(AssertionError):SUITE['verify'](rows)
        self.assertEqual(SUITE['LABEL'],SUITE['OLD']['storage_workload'].__globals__['LABEL'])


if __name__=='__main__':unittest.main()

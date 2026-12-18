import copy
import json
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
SUITE=runpy.run_path(str(HERE/'run.py'))


class BufferControls(unittest.TestCase):
    def test_exact_patch(self):
        original=(HERE.parents[1]/SUITE['SOURCE_FILE']).read_text()
        self.assertEqual(SUITE['patched'](original,'candidate'),original)
        changed=SUITE['patched'](original,'baseline')
        self.assertEqual(changed.replace(SUITE['CONTROL'],SUITE['ALLOCATION']),original)
        with self.assertRaises(AssertionError):SUITE['patched'](original+SUITE['ALLOCATION'],'baseline')

    def test_hash_and_worker_binding(self):
        rows=json.loads((HERE.parents[1]/'experiments/streaming-square-transpose/runs/transpose-01/cases.json').read_text())[8:16]
        for r in rows:r.update(allocation_bytes=1000000,allocation_count=100)
        paired=copy.deepcopy(rows+rows)
        SUITE['verify'](paired)
        self.assertEqual(len(SUITE['summarize'](paired)),8)
        paired[-1]['coefficient_sha256']='bad'
        with self.assertRaises(AssertionError):SUITE['verify'](paired)


if __name__=='__main__':unittest.main()

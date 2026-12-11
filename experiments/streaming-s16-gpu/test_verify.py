"""The reused audit must bind the supplied receipt/job/case, not a fixed job."""
import json
from pathlib import Path
import runpy
import tempfile
import unittest

MODULE=runpy.run_path(str(Path(__file__).with_name('verify.py')))

class TargetTests(unittest.TestCase):
    def test_receipt_context_and_case_bounds(self):
        with tempfile.TemporaryDirectory() as temporary:
            here=Path(temporary);receipt=here/'submission.json'
            receipt.write_text(json.dumps(dict(job_id='999',name='paired-01')))
            r,p=MODULE['audit_target'](here)
            self.assertEqual(r['job_id'],'999')
            self.assertEqual(p,here/'runs/paired-01/analysis.json')
            for name in ('../escape','..',''):
                receipt.write_text(json.dumps(dict(job_id='999',name=name)))
                with self.assertRaises(AssertionError):MODULE['audit_target'](here)

if __name__=='__main__':unittest.main()

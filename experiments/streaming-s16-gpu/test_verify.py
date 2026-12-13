"""The reused audit must bind the supplied receipt/job/case, not a fixed job."""
import json
from pathlib import Path
import runpy
import tempfile
import unittest
import sys
from unittest.mock import patch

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

    def test_named_receipt_isolated_backend(self):
        with tempfile.TemporaryDirectory() as temporary:
            here=Path(temporary)
            (here/'submission-cuda-01.json').write_text(json.dumps(dict(job_id='94946',name='cuda-01')))
            receipt,path=MODULE['audit_target'](here,'submission-cuda-01.json')
            self.assertEqual((receipt['job_id'],path),('94946',here/'runs/cuda-01/analysis.json'))
            for name in ('../escape.json','..',''):
                with self.assertRaises(AssertionError):MODULE['audit_target'](here,name)

    def test_analyzer_argv_and_error_restore(self):
        saved=sys.argv
        def fail(path,run_name):
            self.assertEqual(sys.argv,['/tmp/audit/analyze.py','cuda'])
            self.assertEqual(run_name,'__main__')
            raise RuntimeError('sentinel')
        with patch.object(MODULE['runpy'],'run_path',side_effect=fail):
            with self.assertRaises(RuntimeError):MODULE['run_analyzer'](Path('/tmp/audit'),('cuda',))
        self.assertIs(sys.argv,saved)

    def test_revision_resolved_once_to_immutable_object(self):
        with patch.object(MODULE['subprocess'],'check_output',return_value='a'*40+'\n') as command:
            self.assertEqual(MODULE['resolve_revision']('HEAD'),'a'*40)
            self.assertEqual(command.call_count,1)
            self.assertEqual(command.call_args.args[0],['git','rev-parse','--verify','HEAD^{commit}'])
        with patch.object(MODULE['subprocess'],'check_output',return_value='HEAD'):
            with self.assertRaises(ValueError):MODULE['resolve_revision']('HEAD')

if __name__=='__main__':unittest.main()

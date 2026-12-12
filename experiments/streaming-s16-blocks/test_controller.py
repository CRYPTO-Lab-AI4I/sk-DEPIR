"""Full s16 reused input/oracle,explicit block selection and unchanged admission."""
from pathlib import Path
import runpy
import unittest
import json
import tempfile
from unittest.mock import Mock,patch

HERE=Path(__file__).resolve().parent
STUDY=runpy.run_path(str(HERE/'run.py'))

class ControllerTests(unittest.TestCase):
 def test_full_analyzer_keeps_audit_arguments(self):
  # The CPU audit uses runpy and leaves --revision in argv. No local parser
  # may consume/reject that audit argument before the full checker runs.
  source=(HERE/'analyze.py').read_text()
  with tempfile.TemporaryDirectory() as temporary:
   here=Path(temporary)/'experiments'/'study';out=here/'runs'/'pair';out.mkdir(parents=True)
   (here/'submission.json').write_text(json.dumps(dict(name='pair',job_id='123')))
   (out/'results.json').write_text(json.dumps(dict(libraries={})))
   full=Mock()
   with patch('sys.argv',['verify.py','--revision','a'*40]),patch('runpy.run_path',return_value=dict(analyze=full,CONFIG={})):
    exec(compile(source,'analyzer','exec'),dict(__file__=str(here/'analyze.py'),__name__='__main__'))
   full.assert_called_once_with(here,'pair','123',{})

 def test_parameters_and_budget(self):
  c,cli=STUDY['CONFIG'],STUDY['CLI']
  b=cli['BASE']['main'].__globals__['BUDGET']
  self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB'],b['scratch_GiB']),(1,4,16,12,48,4))
  self.assertEqual((c['cli_seconds'],b['worker_seconds'],b['controller_seconds'],b['scheduler_seconds']),(14400,14400,18000,21600))
  self.assertEqual((c['s'],c['k'],c['n']),(16,918672421,4294967296))
  self.assertTrue(c['borrow_code']);self.assertEqual(c['reference_job_id'],'94747')
  for key in ('oracle_source','oracle_name','fixture_checks'):self.assertIsNone(c[key])
  cases=cli['case_schedule']()
  self.assertEqual([(b,label,s['gpu_blocks'])for s,b,label in cases],[('cuda','cpu-blocks-cuda',False),('cuda','gpu-blocks-cuda',True)])
  for s,_,_ in cases:
   self.assertEqual((s['taylor_words'],s['prefix_fuse_levels'],s['fuse_levels'],s['tile_bytes']),(1<<20,9,8,64<<20))
   self.assertEqual((s['disk_mode'],s['record_packing'],s['field_packing']),('reuse','byte','native'))
  peak=(20<<30)+(c['k']*16+7)//8+2*c['n']*16//8
  self.assertLess(peak+(1<<30),b['cache_GiB']<<30)
  self.assertEqual(cli['BASE']['main'].__globals__['HERE'],HERE)

if __name__=='__main__':unittest.main()

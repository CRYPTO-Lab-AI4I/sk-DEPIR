"""Resource admission and expected-fault policy checks before native execution."""
from pathlib import Path
import runpy
import tempfile
import json
import unittest

HERE=Path(__file__).resolve().parent
S=runpy.run_path(str(HERE/'run.py'))
class ControllerTests(unittest.TestCase):
    def test_budget(self):
        b=S['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB']),(1,4,16,12,2))
        self.assertEqual(S['BASE']['main'].__globals__['HERE'],HERE)
    def test_local_checkpoint_survives_later_failure(self):
        with tempfile.TemporaryDirectory()as d:
            out=Path(d)/'out';data=Path(d)/'data';out.mkdir();data.mkdir()
            (out/'cases.json').write_text('[{"saved":true}]')
            (data/'encoded.bin').write_bytes(b'verified')
            record=dict(status='running')
            original=S['checkpoint_local'].__globals__['LOCAL']['verify']
            try:
                S['checkpoint_local'].__globals__['LOCAL']['verify']=lambda rows:rows
                S['checkpoint_local'](out,data,record)
            finally:S['checkpoint_local'].__globals__['LOCAL']['verify']=original
            # A later native command can fail without erasing this phase's seal.
            saved=json.loads((out/'results.json').read_text())
            self.assertEqual(saved['local_status'],'passed')
            self.assertEqual(saved['cases'],[dict(saved=True)])
            self.assertEqual(saved['payloads'][str(data/'encoded.bin')]['bytes'],8)

    def test_modes_and_rejection(self):
        self.assertEqual(S['MODES'],('serialized','native','code-corrupt','input-corrupt','write-failure','commit-failure'))
        with self.assertRaises(AssertionError):S['verify_ranges']([],[])
if __name__=='__main__':unittest.main()

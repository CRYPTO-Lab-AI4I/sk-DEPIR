import hashlib
from pathlib import Path
import runpy
import tempfile
import unittest

HERE=Path(__file__).resolve().parent
SUITE=runpy.run_path(str(HERE/'run.py'))


class StoragePlacement(unittest.TestCase):
    def test_guarded_override(self):
        helper=SUITE['COMMON']['private_data_directory']
        with tempfile.TemporaryDirectory()as d:
            root=Path(d)
            self.assertEqual(helper(root,{}),root/'data')
            env=dict(TMPDIR=str(root),PIR_STREAM_PRIVATE_DATA=str(root/'local'))
            self.assertEqual(helper(root/'retained',env),root/'local')
            for path in (root,root.parent,root/'..'/'outside'):
                env['PIR_STREAM_PRIVATE_DATA']=str(path)
                with self.assertRaises(ValueError):helper(root,env)

    def test_persistence_and_shared_metadata(self):
        with tempfile.TemporaryDirectory()as d:
            root=Path(d);measured=root/'local';measured.mkdir();p=measured/'one';p.write_bytes(b'checked payload')
            item=dict(bytes=p.stat().st_size,sha256=hashlib.sha256(p.read_bytes()).hexdigest())
            result=SUITE['durable_payloads']({str(p):item},measured,root/'durable')
            self.assertEqual(result,{str(root/'durable/one'):item})
            p.unlink()
            self.assertEqual((root/'durable/one').read_bytes(),b'checked payload')
        self.assertEqual(SUITE['NUMERICAL'],SUITE['ORIGINAL_COMMON'].__globals__['NUMERICAL'])
        self.assertEqual(SUITE['LABEL'],SUITE['ORIGINAL_COMMON'].__globals__['LABEL'])
        paired=SUITE['PAIRED'].__globals__
        self.assertIsNone(paired['MODE_PREFLIGHT'])
        self.assertEqual([x[0]for x in paired['VARIANTS']],['baseline','candidate'])


if __name__=='__main__':unittest.main()

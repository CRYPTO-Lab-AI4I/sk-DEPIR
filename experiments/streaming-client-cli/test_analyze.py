"""Saved-file checks must reject corruption, wrong extents and truncation."""
import contextlib
import hashlib
import io
import json
from pathlib import Path
import runpy
import tempfile
import unittest

VERIFY=runpy.run_path(str(Path(__file__).with_name('analyze.py')))['verify_files']

class FileChecks(unittest.TestCase):
    def test_hash_extent_and_progress(self):
        with tempfile.TemporaryDirectory() as temporary:
            path=Path(temporary)/'payload';payload=bytes(range(256))*257
            path.write_bytes(payload)
            item=dict(bytes=len(payload),sha256=hashlib.sha256(payload).hexdigest())
            with contextlib.redirect_stdout(io.StringIO()) as events:
                VERIFY({str(path):item})
            final=json.loads(events.getvalue().splitlines()[-1])
            self.assertEqual((final['event'],final['completed_bytes'],final['total_bytes']),('completed',len(payload),len(payload)))
            for changed in (payload[:-1],bytes(reversed(payload))):
                path.write_bytes(changed)
                with contextlib.redirect_stdout(io.StringIO()),self.assertRaises(AssertionError):
                    VERIFY({str(path):item})
            path.write_bytes(b'')
            with contextlib.redirect_stdout(io.StringIO()):
                VERIFY({str(path):dict(bytes=0,sha256=hashlib.sha256(b'').hexdigest())})

if __name__=='__main__':unittest.main()

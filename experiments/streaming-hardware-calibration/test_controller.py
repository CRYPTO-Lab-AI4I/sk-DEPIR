"""Prevent frozen-source metadata jobs from missing their small cost inputs."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile
import unittest
from unittest.mock import patch

COPY=runpy.run_path(str(Path(__file__).with_name('run.py')))['copy_model_inputs']


class ModelInputTests(unittest.TestCase):
    def test_pinned_input_and_seal(self):
        name='experiments/example/runs/example/input.json';data=b'{"test":1}\n'
        def output(command,**kwargs):
            self.assertEqual(command[:2],['git','show'])
            self.assertTrue(command[2].startswith('a'*40+':'))
            return data if command[2].endswith(name) else json.dumps([name]).encode()
        with tempfile.TemporaryDirectory() as temp,patch('subprocess.check_output',side_effect=output):
            self.assertEqual(COPY('a'*40,Path(temp)),{name:hashlib.sha256(data).hexdigest()})
            self.assertEqual((Path(temp)/name).read_bytes(),data)

    def test_reject_escape_before_reading_payload(self):
        for name in ('/tmp/a.json','experiments/../a.json','experiments/source.go'):
            with tempfile.TemporaryDirectory() as temp,patch('subprocess.check_output',return_value=json.dumps([name]).encode()) as mocked:
                with self.assertRaises(ValueError):COPY('a'*40,Path(temp))
                self.assertEqual(mocked.call_count,1)


if __name__=='__main__':unittest.main()

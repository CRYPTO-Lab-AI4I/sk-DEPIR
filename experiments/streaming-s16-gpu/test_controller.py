"""Offline shape/resource and separate-oracle provenance regressions."""
import contextlib
import hashlib
import io
import json
from pathlib import Path
import runpy
import tempfile
import unittest

HERE = Path(__file__).resolve().parent

class ControllerTests(unittest.TestCase):
    def test_schedule_and_capacity(self):
        study = runpy.run_path(str(HERE / 'run.py'))
        c, cli = study['CONFIG'], study['CLI']
        budget = cli['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((c['s'], c['k'], c['n']), (16, 918672421, 1<<32))
        self.assertEqual((budget['GPUs'], budget['cpus'], budget['host_GiB'], budget['rss_GiB'], budget['cache_GiB']), (1, 4, 16, 12, 48))
        self.assertEqual((c['cli_seconds'], budget['worker_seconds'], budget['controller_seconds'], budget['scheduler_seconds']), (14400, 14400, 18000, 21600))
        self.assertTrue(c['borrow_code']); self.assertIsNone(c['oracle_name'])
        self.assertEqual(c['reference_environment'], 'HPC')
        cases = cli['case_schedule']()
        self.assertEqual([(b, label) for _, b, label in cases], [('cuda', 'disk-cuda')])
        schedule = cases[0][0]
        self.assertEqual((schedule['prefix_fuse_levels'], schedule['fuse_levels'], schedule['tile_bytes']), (9, 8, 64<<20))
        self.assertEqual((3*c['s']-schedule['bucket_bits']+7)//8, 5)
        peak = 20*(1<<30) + c['n']*16//8 + (c['k']*16+7)//8
        self.assertLess(peak+(1<<30), budget['cache_GiB']<<30)
        wrapper = (HERE / 'run.sbatch').read_text()
        self.assertIn('--time=06:00:00', wrapper); self.assertIn('--gres=gpu:h200:1', wrapper)

    def test_separate_oracle_seals_and_no_overwrite(self):
        study = runpy.run_path(str(HERE / 'run.py'))
        copy = study['CLI']['copy_retained_oracle']
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            (root/'experiments').mkdir(); (root/'.cache/liftrs').mkdir(parents=True)
            data = root/'owned'; data.mkdir()
            payload = bytes(range(16)); digest = hashlib.sha256(payload).hexdigest()
            source = root/'.cache/liftrs/prior.bin'; source.write_bytes(payload)
            manifest = root/'experiments/prior.json'
            manifest.write_text(json.dumps(dict(status='passed', job_id='1', revision='prior', cache_sha256={'output':digest})))
            spec = dict(results='prior.json', results_sha256=hashlib.sha256(manifest.read_bytes()).hexdigest(), path='prior.bin', cache_key='output')
            copy.__globals__.update(ROOT=root, CONFIG=dict(s=16, n=8, oracle_sha256=digest, oracle_source=spec))
            record = {}
            with contextlib.redirect_stdout(io.StringIO()) as events:
                copy(data, record)
            self.assertEqual((data/'oracle-packed.bin').read_bytes(), payload)
            self.assertEqual(record['oracle_source']['files'][str(source)]['sha256'], digest)
            self.assertEqual(json.loads(events.getvalue().splitlines()[-1])['completed_bytes'], 16)
            with contextlib.redirect_stdout(io.StringIO()), self.assertRaises(FileExistsError):
                copy(data, {})
            self.assertEqual(source.read_bytes(), payload)
            (data/'oracle-packed.bin').unlink()
            spec['results_sha256'] = '0'*64
            with self.assertRaises(AssertionError): copy(data, {})
            self.assertFalse((data/'oracle-packed.bin').exists())
            spec['results_sha256'] = hashlib.sha256(manifest.read_bytes()).hexdigest()
            source.write_bytes(bytes(reversed(payload)))
            with contextlib.redirect_stdout(io.StringIO()), self.assertRaises(AssertionError): copy(data, {})
            self.assertNotEqual((data/'oracle-packed.bin').read_bytes(), payload)

if __name__ == '__main__':
    unittest.main()

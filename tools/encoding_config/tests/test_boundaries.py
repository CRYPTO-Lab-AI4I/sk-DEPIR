"""Preserve numeric controls and prove tools deploy without experiment sources."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest

from tools.encoding_config import config, data, hardware


class BoundaryTests(unittest.TestCase):
    def test_exact_legacy_controls(self):
        fixture = json.loads(Path(__file__).with_name('legacy-controls.json').read_text())
        profile = hardware.Profile(data.path('reference.json'))

        def seal(value):
            raw = json.dumps(value, sort_keys=True, separators=(',', ':'), allow_nan=False)
            return hashlib.sha256(raw.encode()).hexdigest()

        for row in fixture['rows']:
            with self.subTest(s=row['s'], backend=row['backend'], state=row['state'], workers=row['workers'], cache=row['cache_policy']):
                result, ledger, _ = config.make_config(
                    row['s'], row['backend'], 32, row['state'], 'a' * 40,
                    '/trusted/plugin', workers=row['workers'], cache_policy=row['cache_policy'])
                self.assertEqual(seal(result), row['config_sha256'])
                self.assertEqual(seal(ledger), row['ledger_sha256'])
                if 'hardware_config_sha256' in row:
                    result, ledger = hardware.rebase(
                        result, ledger, profile, profile, row['s'], row['backend'], 4, 24, row['state'])
                    self.assertEqual(seal(result), row['hardware_config_sha256'])
                    self.assertEqual(seal(ledger), row['hardware_ledger_sha256'])

    def test_isolated_export_and_integrity_failure(self):
        # Only the tools package is present;no Git metadata,Go sources,benchmarks,
        # MPI/CUDA libraries or experiment results are available to this process.
        package = Path(config.__file__).resolve().parent
        with tempfile.TemporaryDirectory() as name:
            root = Path(name)
            (root / 'tools').mkdir()
            shutil.copyfile(package.parent / '__init__.py', root / 'tools/__init__.py')
            shutil.copytree(package, root / 'tools/encoding_config', ignore=shutil.ignore_patterns('__pycache__'))
            env = dict(os.environ)
            env.pop('PYTHONPATH', None)
            env['PYTHONDONTWRITEBYTECODE'] = '1'
            profile = root / 'tools/encoding_config/data/hpc/reference.json'
            args = [sys.executable, '-B', '-m', 'tools.encoding_config', '--revision', 'a' * 40,
                    '--s', '18', '--ram-gib', '24', '--cpu-workers', '16', '--backend', 'both',
                    '--cuda-path', '/trusted/plugin', '--hardware-profile', str(profile),
                    '--reference-profile', str(profile), '--output', str(root / 'configs')]
            result = subprocess.run(args, cwd=root, env=env, capture_output=True, text=True, timeout=20)
            self.assertEqual(result.returncode, 0, result.stderr)
            manifest = json.loads((root / 'configs/manifest.json').read_text())
            self.assertEqual(len(manifest['configurations']), 6)
            self.assertTrue(all(not path.startswith('experiments/') for path in manifest['sources']))
            source = root / 'tools/encoding_config/data/hpc/stride.json'
            source.write_bytes(source.read_bytes() + b' ')
            args[-1] = str(root / 'must-not-exist')
            result = subprocess.run(args, cwd=root, env=env, capture_output=True, text=True, timeout=20)
            self.assertNotEqual(result.returncode, 0)
            self.assertIn('checksum mismatch', result.stderr)
            self.assertFalse((root / 'must-not-exist').exists())


if __name__ == '__main__':
    unittest.main()

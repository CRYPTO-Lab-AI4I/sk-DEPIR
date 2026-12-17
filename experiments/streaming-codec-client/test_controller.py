"""Keep the integration gate separate from historical performance profiles."""
from pathlib import Path
import re
import runpy
import unittest

S = runpy.run_path(str(Path(__file__).with_name('run.py')))

class ControllerTests(unittest.TestCase):
    def test_selectors_and_budget(self):
        S['COMMON']['CHECK'](S['QUICK'], S['ORDINARY'], S['NUMERICAL'])
        for selector in (S['QUICK'], S['ORDINARY']):
            for name in ('TestStreamingCompleteForecastGrid', 'TestStreamingFieldCodecChoiceProfile',
                         'TestStreamingArithmeticProfile', 'TestStreamingTaylorUnionProfile', S['NUMERICAL']):
                self.assertFalse(re.search(selector, name), name)
        self.assertTrue(re.search(S['ORDINARY'], 'TestStreamingCodecOrdinaryRecovery'))
        self.assertEqual(S['COMMON']['workload'].__globals__['NUMERICAL_SECONDS'], 120)
        budget = S['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((budget['GPUs'], budget['cpus'], budget['host_GiB'], budget['rss_GiB']), (1, 4, 16, 12))
        with self.assertRaises(AssertionError):
            S['verify']([])

    def test_integration_shape_and_negative_callback_proof(self):
        rows = []
        for backend in ('cpu', 'cuda'):
            for codec in ('go', 'native', 'native-decode'):
                owned = 0 if backend == 'cpu' else 1
                canonical = [dict(backend=backend, codec=codec, canonical_matches=True,
                                  recovered=True, api_seconds=2, encoding_seconds=1,
                                  recovery_seconds=.1, owned_device_bytes=owned, sha256='same')
                             for _ in range(4)]
                wide = [dict(s=s, dimension=8, field_codec=codec, taylor_snapshot='union',
                             backend=backend, codec_decode_calls=0 if codec == 'go' else 1,
                             codec_encode_calls=1 if codec == 'native' else 0,
                             owned_device_bytes=owned, coefficient_sha256=str(s))
                        for s in (17, 18) for _ in range(3)]
                rows.append(dict(backend=backend, codec=codec, seconds=3,
                                 canonical=canonical, wide=wide))
        self.assertEqual(len(S['summarize'](rows)), 6)
        rows[1]['wide'][0]['codec_decode_calls'] = 0
        with self.assertRaises(AssertionError):
            S['verify'](rows)

if __name__ == '__main__':
    unittest.main()

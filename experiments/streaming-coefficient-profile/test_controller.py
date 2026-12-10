"""Offline evidence/resource checks, including rejected incomplete diagnostics."""
import copy
from pathlib import Path
import runpy
import unittest

HERE = Path(__file__).resolve().parent
STUDY = runpy.run_path(str(HERE / 'run.py'))


def fixture():
    rows = []
    for label, s, fused, bits in [('s15-native', 15, 9, 0), ('s18-native', 18, 5, 0), ('s18-byte', 18, 5, 36)]:
        width = 4 if s == 15 else 8
        row = dict(label=label, s=s, fused_levels=fused, field_storage_bits=bits, dimension=22, elements=1<<22, width=width, tile_words=1<<20, stored_width=5 if bits else width, storage_host_payload_bytes=(4+bool(bits))*(1<<20)*width, input_sha256='input', forward_sha256='forward', samples=[])
        for backend in ('cpu', 'cuda-hybrid'):
            for inverse in (False, True):
                row['samples'].append(dict(backend=backend, inverse=inverse, oracle_matches=True, output_sha256='input' if inverse else 'forward', callbacks={name:dict(calls=2, words=100, seconds=0.1) for name in ('vectors', 'windows', 'CPU_fused_blocks')}, total_seconds=2, taylor_seconds=.5, rows_seconds=.3, columns_seconds=.3, transpose_seconds=.5, read_calls=4, write_calls=4, read_bytes=1000, write_bytes=1000, owned_device_bytes=0 if backend=='cpu' else 1<<20, gpu_tile_calls=0 if backend=='cpu' else 4, gpu_H2D_payload_bytes=0 if backend=='cpu' else 200*width, gpu_D2H_payload_bytes=0 if backend=='cpu' else 200*width))
        rows.append(row)
    return rows


class ControllerTests(unittest.TestCase):
    def test_budget_and_evidence(self):
        b = STUDY['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['cpus'], b['GPUs'], b['cache_GiB'], b['host_GiB'], b['rss_GiB']), (4,1,2,16,12))
        self.assertEqual((b['worker_seconds'], b['controller_seconds'], b['scheduler_seconds']), (600,1200,1800))
        self.assertLess(8*(1<<22)*(4+8+8) + (256<<20), 2<<30)
        self.assertEqual(STUDY['verify'](fixture()), fixture())
        for mutate in [lambda r:r.pop(), lambda r:r[0]['samples'].pop(), lambda r:r[1]['samples'][0]['callbacks'].pop('windows'), lambda r:r[2]['samples'][2].update(gpu_tile_calls=5), lambda r:r[1]['samples'][2].update(owned_device_bytes=513<<20), lambda r:r[0]['samples'][0].update(output_sha256='bad')]:
            bad = copy.deepcopy(fixture()); mutate(bad)
            with self.assertRaises(AssertionError): STUDY['verify'](bad)


if __name__ == '__main__':
    unittest.main()

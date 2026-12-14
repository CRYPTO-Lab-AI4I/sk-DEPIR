"""Check leaf accounting, mapping isolation and gaps without real profiles."""
from pathlib import Path
import runpy
import unittest

MODULE = runpy.run_path(str(Path(__file__).with_name('run.py')))


class ProfileTests(unittest.TestCase):
    def test_leaf_accounting_mapping_and_exact_symbol_extent(self):
        raw = '''Period: 10000000
Samples:
samples/count cpu/nanoseconds
 2 20000000: 1 4
 3 30000000: 2
 5 50000000: 3
 7 70000000: 4
 11 110000000: 5
 13 130000000: 6
Locations
 1: 0x100 M=1  :0:0 s=0
 2: 0x110 M=1  :0:0 s=0
 3: 0x100 M=2  :0:0 s=0
 4: 0x101 M=1 runtime.cgocall /source.go:1:0 s=1
 5: 0x102 M=1  :0:0 s=0
 6: 0x100  :0:0 s=0
Mappings
1: 0x100/0x200/0x0 /binary abc
'''
        weights, pcs, _ = MODULE['parse_profile'](raw)
        symbols = MODULE['parse_symbols']('00000100 00000010 T first function\n00000200 00000010 D data')
        groups, gaps = MODULE['aggregate'](weights, pcs, symbols, 1)
        self.assertEqual(groups, {'first function': 130000000})
        self.assertEqual(gaps, 30000000)  # End is exclusive; no nearest-symbol guess.
        self.assertEqual(sum(weights.values()), 410000000)
        with self.assertRaises(AssertionError):
            MODULE['parse_profile'](raw.replace('2 20000000:', '2 1:'))


if __name__ == '__main__':
    unittest.main()

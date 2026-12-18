from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
SUITE=runpy.run_path(str(HERE/'run.py'))
MODEL=runpy.run_path(str(HERE/'sensitivity.py'))


class ReadControls(unittest.TestCase):
    def test_strict_worker_coverage(self):
        rows=[]
        for s in (17,18):
            for mode in ('warm','advised-eviction'):
                for n in (1,4,16):
                    sample=dict(inverse=False,read_seconds=1.,layout_seconds=1.,write_seconds=1.,flush_seconds=1.,coordinates_match=True,read_calls=4096,write_calls=4096,read_bytes=2*2048*2048*5,write_bytes=2*2048*2048*5,advice_errno=0)
                    rows.append(dict(s=s,mode=mode,readers=n,read_staging_bytes=n*2048*5,edge=2048,stride_slots=1<<s,stride_bytes=(1<<s)*5,sparse_extent_bytes=2048*(1<<s)*5,active_bytes=2*2048*2048*5,tile_bytes=2*2048*2048*8,staging_bytes=2048*5,samples=[sample,dict(sample,inverse=True)]))
        SUITE['verify'](rows)
        rows[-1]['readers']=4
        with self.assertRaises(AssertionError):SUITE['verify'](rows)

    def test_transpose_accounting(self):
        sample=dict(read_seconds=1.,layout_seconds=2.,write_seconds=3.)
        # N64,prefix32:seven full-domain tile passes plus three shuffle passes.
        cost=MODEL['transpose_cost'](64,9,2,sample)
        self.assertEqual(cost['prefix_elements'],32)
        self.assertEqual(cost['tile_pair_equivalents'],56)
        self.assertEqual(cost['tile_seconds'],336)
        self.assertEqual(cost['shuffle_proxy_seconds'],96)
        # A square prefix has no row shuffle.
        self.assertEqual(MODEL['transpose_cost'](64,5,2,sample)['shuffle_proxy_seconds'],0)


if __name__=='__main__':unittest.main()

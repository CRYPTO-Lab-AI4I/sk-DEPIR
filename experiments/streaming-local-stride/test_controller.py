from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
SUITE=runpy.run_path(str(HERE/'run.py'))


class StrideControls(unittest.TestCase):
    def test_exact_stride_and_extent(self):
        rows=[]
        for s in (17,18):
            for mode in ('warm','advised-eviction'):
                sample=dict(inverse=False,read_seconds=1.,layout_seconds=1.,write_seconds=1.,flush_seconds=1.,coordinates_match=True,read_calls=4096,write_calls=4096,read_bytes=2*2048*2048*5,write_bytes=2*2048*2048*5,advice_errno=0)
                rows.append(dict(s=s,mode=mode,edge=2048,stride_slots=1<<s,stride_bytes=(1<<s)*5,sparse_extent_bytes=2048*(1<<s)*5,active_bytes=2*2048*2048*5,tile_bytes=2*2048*2048*8,staging_bytes=2048*5,samples=[sample,dict(sample,inverse=True)]))
        SUITE['verify'](rows)
        rows[-1]['stride_slots']=1<<17
        with self.assertRaises(AssertionError):SUITE['verify'](rows)


if __name__=='__main__':unittest.main()

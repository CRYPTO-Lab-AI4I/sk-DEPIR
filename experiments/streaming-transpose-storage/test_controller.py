import copy
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
SUITE=runpy.run_path(str(HERE/'run.py'))


class StorageControls(unittest.TestCase):
    def test_exact_counters_and_clocks(self):
        rows=[]
        for a,b in ((4096,4096),(2048,4096)):
            for edge in (256,min(a,b)//2):
                for bits in (0,36):
                    for pct in (0,16):
                        size=a*b*(5 if bits else 8)
                        calls=a*b//edge+(2*min(a,b)if a!=b else 0)
                        samples=[]
                        for enabled in (False,True):
                            for inverse in (False,True):
                                stat=dict(ReadCalls=calls,WriteCalls=calls,ReadBytes=size*(1 if a==b else 2),WriteBytes=size*(1 if a==b else 2),Tiles=1,Read=int(enabled),Write=int(enabled),Layout=int(enabled))
                                samples.append(dict(observed=enabled,inverse=inverse,seconds=1.,flush_seconds=.1,persisted_coordinates_match=True,stats=stat,resident=dict(ResidentBytes=size*pct//100)))
                        rows.append(dict(rows=a,columns=b,edge=edge,field_bits=bits,cache_percent=pct,stored_bytes=size,tile_buffer_bytes=2*edge*edge*8,samples=samples))
        SUITE['verify'](rows)
        broken=copy.deepcopy(rows);broken[-1]['samples'][0]['stats']['ReadBytes']+=1
        with self.assertRaises(AssertionError):SUITE['verify'](broken)
        broken=copy.deepcopy(rows);broken[-1]['samples'][0]['stats']['Read']=1
        with self.assertRaises(AssertionError):SUITE['verify'](broken)


if __name__=='__main__':unittest.main()

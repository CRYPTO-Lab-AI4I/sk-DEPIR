"""Exact backend isolation,per-phase sizes and long-job storage/time headroom."""
import copy
import json
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
STUDY=runpy.run_path(str(HERE/'run.py'))


class ControllerTests(unittest.TestCase):
    def test_planned_schedules_and_resources(self):
        for backend,hours in [('cpu',(12,30,36)),('cuda',(6,16,20))]:
            STUDY['configure'](backend);cases=STUDY['CLI']['case_schedule']()
            self.assertEqual(len(cases),2)
            for (s,b,label),tile,fused in zip(cases,(64<<20,128<<20),(8,9)):
                self.assertEqual((b,s['prefix_tile_bytes'],s['tile_bytes'],s['prefix_fuse_levels'],s['fuse_levels'],s['vector_words']),(backend,64<<20,tile,9,fused,16<<20))
                self.assertEqual(s['gpu_blocks'],backend=='cuda')
                split=copy.deepcopy(s);split['prefix_vector_words']=8<<20
                options=STUDY['CLI']['client_options'](split,backend,Path('/planned/libliftrs-cuda.so'))
                self.assertEqual((options['Prefix']['VectorWords'],options['Full']['VectorWords']),(8<<20,16<<20))
            c=STUDY['CONFIG'];budget=STUDY['CLI']['BASE']['main'].__globals__['BUDGET']
            self.assertEqual((c['cli_seconds'],budget['controller_seconds'],budget['scheduler_seconds']),tuple(v*3600 for v in hours))
            self.assertEqual((budget['GPUs'],budget['cpus'],budget['host_GiB'],budget['cache_GiB']),(int(backend=='cuda'),4,16,48))
            self.assertEqual(STUDY['CLI']['BASE']['main'].__globals__['HERE'],HERE)
        peak=2*8*(1<<30)+(918672421*16+7)//8+20*(1<<30)
        self.assertLess(peak+(1<<30),48<<30)

    def test_historical_verifier_defaults_and_new_fields(self):
        previous=ROOT/'experiments/streaming-memory-client/runs/memory-01'
        old=runpy.run_path(str(ROOT/'experiments/streaming-memory-client/run.py'))
        rows=json.loads((previous/'cases.json').read_text());fixture=json.loads((previous/'fixture.json').read_text())
        old['CLI']['verify'](fixture,rows)
        for schedule,backend,label in old['CLI']['case_schedule']():
            recipe=json.loads((previous/(label+'-recipe.json')).read_text())
            generated=old['CLI']['client_options'](schedule,backend,Path(recipe['options']['CUDAPath']))
            self.assertEqual(generated,recipe['options'])
        broken=copy.deepcopy(rows);broken[0]['fresh']['result']['Plan']['Options']['Prefix']['TileBytes']*=2
        with self.assertRaises(AssertionError):old['CLI']['verify'](fixture,broken)
        broken=copy.deepcopy(rows);broken[0]['fresh']['result']['Plan']['Options']['Full']['VectorWords']=17
        with self.assertRaises(AssertionError):old['CLI']['verify'](fixture,broken)


if __name__=='__main__':unittest.main()

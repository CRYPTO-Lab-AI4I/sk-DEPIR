"""Offline exact payload/provenance/preset/resource regression."""
import copy
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]

class ControllerTests(unittest.TestCase):
    def test_exact_payload_and_presets(self):
        study=runpy.run_path(str(HERE/'run.py'))
        for packed,cap,work in [(False,256,128),(True,192,80)]:
            study['configure'](packed)
            c,cli=study['CONFIG'],study['CLI'];b=cli['BASE']['main'].__globals__['BUDGET']
            self.assertEqual((c['s'],c['k'],c['n']),(17,3876566203,1<<34))
            self.assertEqual(cli['code_limits'](),dict(MaxElements=1<<34,MaxPayloadBytes=152945218288))
            self.assertGreater(cli['code_limits']()['MaxPayloadBytes'],8*c['n'])
            self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB']),(1,4,16,12,cap))
            self.assertEqual((c['cli_seconds'],b['worker_seconds'],b['controller_seconds'],b['scheduler_seconds']),(129600,129600,144000,172800))
            self.assertEqual(c['backend_host_reserve'],32<<20)
            schedule,backend,label=cli['case_schedule']()[0]
            self.assertEqual(backend,'cuda');self.assertEqual(schedule['field_packing'],'byte' if packed else 'native')
            self.assertEqual((schedule['prefix_fuse_levels'],schedule['fuse_levels'],schedule.get('taylor_words',0)),(7,6,0))
            self.assertEqual(label,'byte-cuda' if packed else 'native-cuda')
            self.assertEqual(schedule['transpose_edge'],2048)
            self.assertLess((work<<30)+34*(1<<30)+(c['k']*17+7)//8+(1<<30),cap<<30)
        # Narrow fields also include P; changing the bound must not relax it to an arbitrary huge cap.
        cli['code_limits'].__globals__['CONFIG']=dict(s=16,k=918672421,n=1<<32)
        self.assertEqual(cli['code_limits']()['MaxPayloadBytes'],20854558872)

    def test_gpu_blocks_are_explicit_and_do_not_change_budget(self):
        study=runpy.run_path(str(HERE/'run.py'))
        for packed,cap in [(False,256),(True,192)]:
            study['configure'](packed,gpu_blocks=True)
            c,cli=study['CONFIG'],study['CLI']
            schedule,backend,label=cli['case_schedule']()[0]
            self.assertTrue(schedule['gpu_blocks'])
            self.assertEqual(label,('byte' if packed else 'native')+'-gpu-blocks-cuda')
            b=cli['BASE']['main'].__globals__['BUDGET']
            self.assertEqual((b['cache_GiB'],b['controller_seconds'],b['scheduler_seconds']),(cap,144000,172800))
            self.assertEqual((schedule['prefix_fuse_levels'],schedule['fuse_levels'],schedule['tile_bytes']),(7,6,64<<20))
        study['configure']()
        self.assertNotIn('gpu_blocks',study['CONFIG']['schedules'][0])

    def test_explicit_source_digest_paths(self):
        study=runpy.run_path(str(HERE/'run.py'));select=study['CLI']['recorded_sha256']
        expected='a'*64
        producer=dict(cache_sha256={'online.bin':expected},stage_manifests={'code':{'files':{'online.bin':{'sha256':expected}}}})
        self.assertEqual(select(producer,'online.bin'),expected)
        path=['stage_manifests','code','files','online.bin','sha256']
        self.assertEqual(select(producer,sha_path=path),expected)
        broken=copy.deepcopy(producer);broken['stage_manifests']['code']['files'].clear()
        with self.assertRaises(KeyError):select(broken,sha_path=path)
        self.assertEqual(select({'phases':{'packed':{'sha256':expected}}},sha_path=['phases','packed','sha256']),expected)

if __name__=='__main__':unittest.main()

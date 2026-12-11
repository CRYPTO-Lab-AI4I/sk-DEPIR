"""Reject wrong fused boundaries, payloads, dispatch or resource assumptions."""
import copy
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
STUDY=runpy.run_path(str(HERE/'run.py'))


def fixture():
    rows=[]
    for fused in (False,True):
        for label,s,width,bits in [('s16-native',16,4,0),('s18-native',18,8,0),('s18-byte',18,8,36)]:
            n=1<<20;tile=1<<16;stored=5 if bits else width
            row=dict(label=label,s=s,width=width,dimension=20,elements=n,field_storage_bits=bits,
                row_fusion=fused,in_place=True,tile_words=tile,section_offset=53,stored_width=stored,
                storage_host_payload_bytes=(4+bool(bits))*tile*width,
                pointwise_host_payload_bytes=(3+bool(bits)+fused)*tile*width,input_sha256="input",oracle_sha256="oracle",spectrum_section_sha256="spectrum",samples=[])
            for backend in ('cpu','cuda-hybrid'):
                c={name:dict(calls=2,words=100,target_words=20 if name=='windows' else 100) for name in ('vectors','windows','CPU_fused_blocks')}
                gpu=backend!='cpu'
                row['samples'].append(dict(backend=backend,oracle_matches=True,total_seconds=3,
                    output_sha256='oracle',pointwise_seconds=0 if fused else .5,fused_rows_product_seconds=.7 if fused else 0,
                    pointwise_read_calls=32,pointwise_write_calls=16,pointwise_read_bytes=n*(width+stored),pointwise_write_bytes=n*stored,
                    fft_read_calls=100-(32 if fused else 0),fft_write_calls=100-(32 if fused else 0),
                    fft_read_bytes=(10-2*fused)*n*stored,fft_write_bytes=(10-2*fused)*n*stored,
                    product_calls=16,product_words=n,callbacks=c,
                    owned_device_bytes=(1<<20) if gpu else 0,gpu_tile_calls=20 if gpu else 0,
                    gpu_H2D_payload_bytes=width*(200+2*n) if gpu else 0,
                    gpu_D2H_payload_bytes=width*(120+n) if gpu else 0,
                    gpu_taylor_source_return_bytes_saved=80*width if gpu else 0))
            rows.append(row)
    return rows


class ControllerTests(unittest.TestCase):
    def test_budget_and_selection(self):
        b=STUDY['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB'],b['scratch_GiB']),(1,4,16,12,2,4))
        self.assertEqual((b['worker_seconds'],b['controller_seconds'],b['scheduler_seconds']),(600,1200,1800))
        STUDY['CHECK'](STUDY['QUICK'],STUDY['ORDINARY'],STUDY['NUMERICAL'])
        self.assertEqual(STUDY['BASE']['main'].__globals__['HERE'],HERE)
        self.assertLess(2*7*(1<<20)*(4+8+8)+(256<<20),2<<30)
        self.assertEqual(STUDY['PREVIOUS']['workload'].__globals__['LABEL'],'row-product')

    def test_exact_row_io_and_transfer_work(self):
        self.assertEqual(STUDY['verify'](fixture()),fixture())
        for mutate in [lambda r:r.pop(),lambda r:r[3]['samples'][0].update(fft_read_bytes=1),
                       lambda r:r[4]['samples'][0].update(fft_write_calls=1),
                       lambda r:r[5].update(pointwise_host_payload_bytes=1),
                       lambda r:r[3]['samples'][1].update(gpu_H2D_payload_bytes=1),
                       lambda r:r[3]['samples'][0].update(output_sha256='wrong'),
                       lambda r:r[4]['samples'][1]['callbacks']['vectors'].update(words=1)]:
            rows=fixture();mutate(rows)
            with self.assertRaises(AssertionError):STUDY['verify'](rows)
        neutral=fixture()
        for a,b in zip(neutral[:3],neutral[3:]):
            for x,y in zip(a['samples'],b['samples']):y['total_seconds']=x['total_seconds']
        self.assertEqual(STUDY['verify'](neutral),neutral)


if __name__=='__main__':unittest.main()

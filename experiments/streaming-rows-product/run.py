#!/usr/bin/env python3
"""Compose FFT/product/inverse with separate or fused boundary rows."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/run.py'))
BASE,CHECK=PREVIOUS['BASE'],PREVIOUS['CHECK']
QUICK='^TestStreaming(SpectrumRows(Fusion|Errors|Plan|CPU)|FilePointwise.*|ByteFieldsProductCPU|FileProductCPU|FileFFTCPU|DiskReuseFFTCPU|ByteFieldsFFTCPU|FileCoefficientsCPU)$'
ORDINARY='^TestStreaming(SpectrumRows(Fusion|Errors|Plan)|FilePointwise.*)$'
NUMERICAL='TestStreamingRowsProductProfile'


def verify(rows):
    assert len(rows)==6
    specs=[('s16-native',16,4,0),('s18-native',18,8,0),('s18-byte',18,8,36)]
    for group,fused in ((rows[:3],False),(rows[3:],True)):
        for r,(label,s,width,bits) in zip(group,specs):
            assert (r['label'],r['s'],r['dimension'],r['elements'],r['width'],r['field_storage_bits'])==(label,s,20,1<<20,width,bits)
            assert r['row_fusion']==fused and r['in_place']
            assert r['tile_words']==1<<16 and r['section_offset']==53
            stored=5 if bits else width
            assert r['stored_width']==stored
            assert r['storage_host_payload_bytes']==(4+bool(bits))*(1<<16)*width
            assert r['pointwise_host_payload_bytes']==(3+bool(bits)+fused)*(1<<16)*width
            assert len(r['samples'])==2 and [x['backend'] for x in r['samples']]==['cpu','cuda-hybrid']
            assert len({x['output_sha256'] for x in r['samples']})==1
            for x in r['samples']:
                assert x['oracle_matches'] and x['output_sha256']==r['oracle_sha256'] and x['total_seconds']>0
                assert x['pointwise_read_calls']==32 and x['pointwise_write_calls']==16
                assert x['pointwise_read_bytes']==r['elements']*(width+stored)
                assert x['pointwise_write_bytes']==r['elements']*stored
                assert x['product_calls']==16 and x['product_words']==r['elements']
                assert set(x['callbacks'])=={'vectors','windows','CPU_fused_blocks'}
                assert all(y['calls']>0 and y['words']>0 for y in x['callbacks'].values())
                if fused:
                    assert x['pointwise_seconds']==0 and 0<x['fused_rows_product_seconds']<=x['total_seconds']
                else: assert 0<x['pointwise_seconds']<=x['total_seconds']
                assert 0<=x['owned_device_bytes']<=512<<20
                if x['backend']=='cpu':
                    assert x['owned_device_bytes']==x['gpu_tile_calls']==x['gpu_H2D_payload_bytes']==x['gpu_D2H_payload_bytes']==0
                else:
                    assert x['owned_device_bytes']>0
                    assert x['gpu_H2D_payload_bytes']-x['gpu_D2H_payload_bytes']==r['elements']*width+x['gpu_taylor_source_return_bytes_saved']
                    c=x['callbacks']
                    assert x['gpu_tile_calls']==c['vectors']['calls']+c['windows']['calls']+x['product_calls']
                    assert x['gpu_H2D_payload_bytes']==width*(c['vectors']['words']+c['windows']['words']+2*x['product_words'])
                    assert x['gpu_D2H_payload_bytes']==width*(c['vectors']['words']+c['windows']['target_words']+x['product_words'])
                    assert x['gpu_taylor_source_return_bytes_saved']==width*(c['windows']['words']-c['windows']['target_words'])
    for a,b in zip(rows[:3],rows[3:]):
        for key in ('input_sha256','oracle_sha256','spectrum_section_sha256'):assert a[key]==b[key],key
        saved=2*a['elements']*a['stored_width']
        for x,y in zip(a['samples'],b['samples']):
            for k in ('backend','output_sha256','owned_device_bytes','gpu_tile_calls','gpu_H2D_payload_bytes','gpu_D2H_payload_bytes','gpu_taylor_source_return_bytes_saved','product_calls','product_words','pointwise_read_bytes','pointwise_write_bytes'):
                assert x[k]==y[k],k
            assert x['fft_read_bytes']-y['fft_read_bytes']==saved
            assert x['fft_write_bytes']-y['fft_write_bytes']==saved
            assert x['fft_read_calls']-y['fft_read_calls']==32
            assert x['fft_write_calls']-y['fft_write_calls']==32
            for name in x['callbacks']:
                for k in ('calls','words','target_words'):assert x['callbacks'][name][k]==y['callbacks'][name][k]
    return rows

PREVIOUS['workload'].__globals__.update(verify=verify,QUICK=QUICK,ORDINARY=ORDINARY,NUMERICAL=NUMERICAL,LABEL='row-product')


def workload(run,source,cache,out,record,env,go):
    PREVIOUS['workload'](run,source,cache,out,record,env,go)
    record['scope']='Single-source fixed-order separate/fused forward-rows/product/inverse-rows, scalar sparse convolution oracle, CPU/hybrid, native s16/s18 and five-byte s18 dimension20. Same arithmetic/GPU transfers/storage, exact2*N stored bytes removed from reads and writes. Product principal payload+one existing row tile, overall FFT peak unchanged; actual RSS measured. Internal prototype, no default/client integration or full-size/statistical/SSD/consumer-GPU ETA claim.'

BASE['main'].__globals__['HERE']=HERE
if __name__=='__main__':
    CHECK(QUICK,ORDINARY,NUMERICAL)
    BASE['main'](workload)

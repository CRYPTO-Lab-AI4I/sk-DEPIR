#!/usr/bin/env python3
"""Size/traffic projections for a proposed CPU streaming encoder; no benchmark."""
import json
import math
from pathlib import Path

HERE = Path(__file__).resolve().parent
GIB = 1 << 30
TIB = 1 << 40
COUNTS = {16: 918672421, 17: 3876566203, 18: 16300262095}
# Measured s16 disk run74253; logical counters, not physical storage transfers.
BASE_READ_TIB = 3.878
BASE_WRITE_TIB = 0.808
BASE_SECONDS = 36759.871


def estimate(s):
    n, k = 1 << (2*s), COUNTS[s]
    width = 4 if s <= 16 else 8
    code = (33 if s == 16 else 53) + 4*(k+1) + width*n
    packed = n*s//8
    message = (k*s+7)//8
    # 64-bit tagged records hold (canonical position << s) | base-field value.
    # The transform's two files are reused for radix ordering; no third N-array.
    assert 3*s <= 64
    work = 2*max(width, 8)*n
    local = work + code + packed + message
    scale = (n/(1 << 32))*(width/4)
    ordering_passes = math.ceil((2*s)/8)
    ordering_read = width*n + ordering_passes*8*n + 8*n
    ordering_write = 8*n + ordering_passes*8*n + packed
    network = code + packed
    return dict(s=s, k=k, n=n, extension_bytes=width,
        packed_plaintext_GiB=message/GIB, encoding_artifact_GiB=code/GIB,
        packed_output_GiB=packed/GIB, two_reused_work_files_GiB=work/GIB,
        local_storage_GiB=local/GIB, local_storage_with_20_percent_margin_GiB=1.2*local/GIB,
        cold_network_GiB=network/GIB,
        network_floor_hours_100_Mbit=network*8/100e6/3600,
        network_floor_hours_1_Gbit=network*8/1e9/3600,
        radix_ordering_passes=ordering_passes,
        ordering_logical_read_TiB=ordering_read/TIB,
        ordering_logical_write_TiB=ordering_write/TIB,
        naive_transform_logical_read_TiB=BASE_READ_TIB*scale,
        naive_transform_logical_write_TiB=BASE_WRITE_TIB*scale,
        naive_plus_ordering_logical_TiB=(BASE_READ_TIB+BASE_WRITE_TIB)*scale+(ordering_read+ordering_write)/TIB,
        # Illustrative volume/stage scaling only, not a client ETA or bound.
        naive_16_worker_encoding_hours=BASE_SECONDS/3600*scale*(2*s/32))


def main():
    rows = [estimate(s) for s in COUNTS]
    assert rows[0]['packed_output_GiB'] == 8
    assert rows[1]['packed_output_GiB'] == 34
    assert rows[2]['packed_output_GiB'] == 144
    assert [r['two_reused_work_files_GiB'] for r in rows] == [64, 256, 1024]
    assert abs(rows[2]['encoding_artifact_GiB']-572.7232082979754) < 1e-10
    # Boundary round trips for proposed tags; ordering preserves all value bits.
    for s in COUNTS:
        for position in (0, (1 << (2*s))-1):
            value = (1 << s)-1
            tag = (position << s) | value
            assert tag < 1 << 64
            assert (tag >> s, tag & ((1 << s)-1)) == (position, value)
    cuda = dict(owned_device_cap_MiB=512, tile_payload_MiB=64,
                device_payload_buffers=4, pinned_host_staging_MiB=128,
                host_native_pool_GiB=4, target_process_RSS_GiB=8,
                status='Proposed CUDA profile, not measured or resource-admitted; context/driver device memory extra; pinned staging included in host pool')
    assert cuda['device_payload_buffers']*cuda['tile_payload_MiB'] < cuda['owned_device_cap_MiB']
    assert cuda['pinned_host_staging_MiB'] < cuda['host_native_pool_GiB']*1024
    result = dict(status='projection only; no streaming-client benchmark',
        initial_backends=['cpu', 'cuda'], cuda_design_profile=cuda,
        backend_scope='Shared SSD storage/logical schedule/output; GPU transfer volume and runtime unmeasured. Metal is a later backend. Unified GPU memory must fit shared host budget.',
        measured_reference='experiments/encoding-table/runs/fill-02/cpu-disk-s16',
        method='Exact cardinalities/representation sizes; 20% storage allowance is a planning choice. Naive I/O scales measured rounded s16 counters by N*extension width; timing also scales by transform dimension. Sorting counts include proposed tagging, radix passes and packed local staging.',
        limitations='No laptop timing or physical I/O prediction. CPU, cache, tile size, compiler, thermal limits and new scheduling can dominate. Input snapshot, retries and optional duplicate outputs need extra space. Not resource admission.',
        rows=rows)
    (HERE/'estimates.json').write_text(json.dumps(result, indent=2)+'\n')
    for r in rows:
        print('s={s}: SSD with margin {local_storage_with_20_percent_margin_GiB:.1f} GiB; cold transfer {cold_network_GiB:.1f} GiB; naive I/O plus ordering {naive_plus_ordering_logical_TiB:.1f} TiB; naive same-worker time {naive_16_worker_encoding_hours:.1f} h'.format(**r))


if __name__ == '__main__':
    main()

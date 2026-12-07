#!/usr/bin/env python3
"""Audit retained CPU/GPU evidence, not a new benchmark or scheduler inspection."""
import hashlib
import json
from pathlib import Path
import subprocess

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
CPU = ROOT/'experiments/encoding-table/runs/fill-02/cpu-disk-s16'
GPU = ROOT/'experiments/gpu-host-encoding/runs/online-01'


def main():
    record = json.loads((CPU/'results.json').read_text())
    assert record['status'] == 'passed' and record['job_id'] == '74253'
    # The measured version predates the split into disk_matrix/disk_online/file_io.
    source = {}
    for name in ('encoding/liftrs-cpp/disk.hpp', 'encoding/liftrs-cpp/transform.hpp'):
        blob = subprocess.check_output(['git', 'show', record['revision']+':'+name], cwd=ROOT)
        assert hashlib.sha256(blob).hexdigest() == record['source_sha256'][name]
        source[name] = dict(revision=record['revision'], sha256=record['source_sha256'][name])
    phases = CPU/'workflow/disk/phases.json'
    profile = CPU/'workflow/disk/encode-0.pprof'
    for name in (str(phases.relative_to(CPU)), str(profile.relative_to(CPU))):
        assert hashlib.sha256((CPU/name).read_bytes()).hexdigest() == record['evidence_sha256'][name]
    encode = next(r for r in json.loads(phases.read_text()) if r['phase'] == 'encode-0')
    stats = encode['disk_stats']
    seconds = encode['elapsed_ns']/1e9
    cpu_seconds = (encode['native_after']['process_cpu_ns']-encode['native_before']['process_cpu_ns'])/1e9
    timing = {k: dict(seconds=stats[k]/1e9, fraction=stats[k]/encode['elapsed_ns'])
              for k in ('taylor_ns', 'columns_transposes_ns', 'rows_ns', 'buffer_ns', 'pointwise_ns', 'assembly_ns')}
    io_seconds = (stats['ReadNS']+stats['WriteNS'])/1e9
    # Full dimension32 split16 and tile65536 recorded by the historical harness.
    # A row/column vector itself has65536 words, leaving only one job per batch.
    tile_words = 65536
    vector_words = 1 << 16
    assert stats['BufferBytes'] == 16*tile_words+2*65536
    old_batch = tile_words//vector_words
    candidate_words = 64*(1 << 20)//4
    gpu = json.loads((GPU/'analysis.json').read_text())
    assert gpu['status'] == 'passed' and gpu['job_id'] == '74129'
    g = gpu['workflow']['cuda']['encoding'][0]['cuda_stages']
    result = dict(status='retained-evidence audit; no new performance measurement',
        cpu_job='74253', cpu_revision=record['revision'], source=source,
        evidence_sha256={str(phases.relative_to(CPU)):record['evidence_sha256'][str(phases.relative_to(CPU))],
                         str(profile.relative_to(CPU)):record['evidence_sha256'][str(profile.relative_to(CPU))]},
        cpu_encoding_seconds=seconds, process_cpu_seconds=cpu_seconds,
        average_process_CPU_cores=cpu_seconds/seconds,
        configured_native_workers=16, allocated_CPU_cores=32,
        phase_timings=timing, nested_IO_seconds=io_seconds,
        nested_IO_fraction=io_seconds/seconds,
        IO_only_zero_cost_illustration=1/(1-io_seconds/seconds),
        read_calls=stats['ReadCalls'], write_calls=stats['WriteCalls'],
        read_bytes=stats['ReadBytes'], write_bytes=stats['WriteBytes'],
        mean_read_bytes=stats['ReadBytes']/stats['ReadCalls'],
        mean_write_bytes=stats['WriteBytes']/stats['WriteCalls'],
        current_tile_bytes=tile_words*4, full_vector_words=vector_words,
        full_vectors_per_batch=old_batch,
        candidate_64_MiB_vectors_per_batch=candidate_words//vector_words,
        candidate_64_MiB_four_host_tile_bytes=4*candidate_words*4+2*65536,
        gpu_small_job='74129', gpu_small_host_backed_seconds=gpu['workflow']['cuda']['encode_seconds'],
        cpu_matched_small_seconds=gpu['workflow']['cpu']['encode_seconds'],
        gpu_small_first_transfer_seconds=(g['host_to_device_ns']+g['device_to_host_ns'])/1e9,
        gpu_small_H2D_bytes=g['host_to_device_bytes'], gpu_small_D2H_bytes=g['device_to_host_bytes'],
        gpu_small_transfers_per_output_byte=(g['host_to_device_bytes']+g['device_to_host_bytes'])/encode_output_bytes(gpu),
        limitations='Process CPU/wall is not a hardware counter. Phase I/O timers overlap phase clocks and include serialization/validation. Cgo pprof has no detailed native attribution. Batch analysis proves available jobs, not speedup. GPU small host-backed run is neither SSD-backed nor a consumer GPU benchmark.')
    (HERE/'analysis.json').write_text(json.dumps(result, indent=2)+'\n')
    print(json.dumps({k:v for k,v in result.items() if k not in ('phase_timings','source','evidence_sha256')}, indent=2))


def encode_output_bytes(gpu):
    return gpu['workflow']['cuda']['encoding'][0]['output_bytes']


if __name__ == '__main__':
    main()

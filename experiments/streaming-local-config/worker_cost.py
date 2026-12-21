"""Worker-only deltas over the existing four-worker phase model.

This is not another resource planner or whole-client speed-ratio model. The Go
planner still admits exact workers/buffers. No worker credit goes to transpose,
layout,output or transport;Taylor retains its own inclusive phase response.
"""
import hashlib
import json
import math
from pathlib import Path
ROOT = Path(__file__).resolve().parents[2]
RESPONSES = ROOT/'experiments/streaming-worker-scaling/runs/scaling-01/worker-response.json'
PHASES = ROOT/'experiments/streaming-phase-forecast/runs/phases-01/runs/native/input.json'


def worker_cost(s, backend, workers, transfer, nontranspose_seconds):
    if workers not in (4,8,16) or not math.isfinite(transfer) or not 0 <= transfer <= 1:
        raise ValueError('worker choices4/8/16 and gain transfer0..1 required')
    if backend == 'cuda':
        if workers != 4:
            raise ValueError('GPU policy retains four host workers;no priced larger-worker benefit')
        return 0., dict(workers=4,delta_seconds=0.,policy='GPU worker timings are flat;retain4,no worker gain credited.')
    if backend != 'cpu':
        raise ValueError('known CPU/GPU backend required')
    response = json.loads(RESPONSES.read_text())
    if response['job_id'] != '97677':
        raise ValueError('verified97677 worker response required')
    for name,digest in response['source_sha256'].items():
        if hashlib.sha256((RESPONSES.parent/name).read_bytes()).hexdigest() != digest:
            raise ValueError('worker evidence changed;verify and republish before generation')
    manifest = json.loads(PHASES.read_text())
    item = next(i for i in manifest['Items'] if
                (i['S'],i['Backend'],i['Family']) == (s,'cpu','compact'))
    ratios = next(i for i in response['responses'] if
                  (i['s'],i['backend'],i['workers']) == (s,'cpu',workers))
    # These are the same already-reduced clmul callback floors reserved outside
    # cache/layout gains in the phase-informed model. Do not scale whole rows.
    budgets = {stage['Evidence']['phase']:
               manifest['NativePhaseShare']*max(0.,stage['EligibleSeconds']-stage['ArithmeticSavingsSeconds'])
               for stage in item['Layout']}
    # Taylor evidence measures its whole phase,not an isolated native callback.
    # Apply its separate response only after the existing union/codec reductions.
    union = item['Union']
    taylor = union['EligibleSeconds']-min(union['EligibleSeconds'],
                                         union['SavingsSeconds']*manifest['TaylorGainTransfer'])
    budgets['Taylor'] = taylor*(1-(1-item['Codec']['Ratio'])*manifest['CodecGainTransfer'])
    if not all(math.isfinite(x) and x >= 0 for x in budgets.values()) or sum(budgets.values()) > nontranspose_seconds:
        raise ValueError('worker phase budgets exceed the unchanged nontranspose cost')
    names = dict(Rows='RowsCallbackRatio',Columns='ColumnsCallbackRatio',Taylor='TaylorPhaseRatio')
    deltas = {phase:seconds*transfer*(ratios[names[phase]]-1) for phase,seconds in budgets.items()}
    return sum(deltas.values()), dict(workers=workers,gain_transfer=transfer,
        phase_budget_seconds=budgets,response=ratios,phase_delta_seconds=deltas,
        delta_seconds=sum(deltas.values()),
        provenance='97677 matched worker responses over97080 existing clmul native floors and residual union/codec Taylor.',
        uncertainty='Phase budget/native-share and half transfer remain hypotheses. Taylor ratio includes I/O;prefix/full-domain and fixed16-core-to-client transfer unmeasured. No transpose/layout/setup/output/transport gain;no whole-client worker ratio.')

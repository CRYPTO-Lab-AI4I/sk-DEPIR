#!/usr/bin/env python3
"""Command wrapper plus retained genuine s8 complete CPU/CUDA encoding."""
import hashlib
import json
from pathlib import Path
import runpy
import shutil
import sys
import time
import datetime

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
BASE=runpy.run_path(str(ROOT/'experiments/streaming-batch-cpu/run.py'))
VERIFY_FILES=runpy.run_path(str(Path(__file__).with_name('analyze.py')))['verify_files']
GLOBALS=BASE['main'].__globals__
GLOBALS['HERE']=HERE
GLOBALS['BUDGET']=dict(BASE['BUDGET'],cpus=4,GPUs=1)
CODE_SHA='703fc47eb7cb3d085334b8c3cf48abb0bfbf700ca031aea087dcc4b293b78526'
SUPPORT_SHA='4649f219d7fc33861e425fc33e399a780fe12ddb09a11c92144c242410277d32'

# Explicit experiment parameters; the shared runner never discovers new code.
CONFIG=dict(s=8,t=5,k=7381,n=65536,support_width=4,code_sha256=CODE_SHA,
 support_sha256=SUPPORT_SHA,origin='distributed-command/command-01/cold',
 provenance='distributed-command/runs/command-01/results.json',
 tile_bytes=65536,transpose_edge=128,fuse_levels=6)


def recorded_sha256(result,cache_key=None,sha_path=None):
    """Select a pinned producer's explicit file/phase seal, never infer a digest."""
    value=result
    for key in (sha_path or ('cache_sha256',cache_key)):
        value=value[key]
    return value


def code_limits():
    """The artifact contains base-field P plus the width-dependent spectrum."""
    width=4 if CONFIG['s']<=16 else 8
    return dict(MaxElements=CONFIG['n'],MaxPayloadBytes=4*(CONFIG['k']+1)+width*CONFIG['n'])


def case_schedule():
    """One shared build/reference; each explicit schedule owns separate files."""
    choices=CONFIG.get('schedules',[dict(prefix='',fuse_levels=CONFIG['fuse_levels'])])
    cases=[(dict(CONFIG,**choice),backend,choice.get('prefix','')+backend)
           for choice in choices for backend in choice.get('backends',CONFIG.get('backends',('cpu','cuda')))]
    assert len({label for _,_,label in cases})==len(cases), 'duplicate output namespace'
    return cases


def case_cuda_library(cache,schedule):
    """Keep experiment plugin variants inside their admitted cache namespace."""
    name=schedule.get('cuda_library','libliftrs-cuda.so')
    assert Path(name).name==name and name.endswith('.so'), 'owned CUDA library filename'
    return cache/name


def client_options(schedule,backend,library):
    """One recipe/resource mapping for execution and allocation-free preflight."""
    options=dict(
        Backend=backend, Workers=4,
        Prefix=dict(
            TileBytes=schedule.get('prefix_tile_bytes',schedule['tile_bytes']),
            TransposeEdge=schedule['transpose_edge'],
            FuseLevels=schedule.get('prefix_fuse_levels',schedule['fuse_levels']),
            TaylorReads=schedule.get('taylor_reads','packed')),
        Full=dict(
            TileBytes=schedule['tile_bytes'], TransposeEdge=schedule['transpose_edge'],
            FuseLevels=schedule['fuse_levels'], TaylorReads=schedule.get('taylor_reads','packed')),
        Output=dict(
            Mode='bucket', BucketBits=schedule.get('bucket_bits',8),
            TagBytes=schedule.get('tag_bytes',65536), BucketBytes=schedule.get('bucket_bytes',4096),
            ChunkBytes=65536),
        HostBufferLimit=CONFIG.get('host_limit',32<<20),
        BackendHostReserve=CONFIG.get('backend_host_reserve',8<<20),
        DeviceMemoryLimit=512<<20 if backend=='cuda' else 0,
        DeviceReserve=64<<20 if backend=='cuda' else 0,
        CUDAPath=str(library) if backend=='cuda' else '', CUDADevice=0)
    for phase in ('Prefix','Full'):
        value=schedule.get('prefix_resident_bytes',schedule.get('resident_bytes',0)) if phase=='Prefix' else schedule.get('resident_bytes',0)
        if value:options[phase]['ResidentBytes']=value
    if schedule.get('prefix_vector_words',schedule.get('vector_words',0)):
        options['Prefix']['VectorWords']=schedule.get('prefix_vector_words',schedule.get('vector_words',0))
    if schedule.get('vector_words'):
        options['Full']['VectorWords']=schedule['vector_words']
    if schedule.get('prefix_taylor_words',schedule.get('taylor_words',0)):
        options['Prefix']['TaylorWords']=schedule.get('prefix_taylor_words',schedule.get('taylor_words',0))
    if schedule.get('taylor_words'):
        options['Full']['TaylorWords']=schedule['taylor_words']
    if schedule.get('disk_mode'):options['DiskMode']=schedule['disk_mode']
    if schedule.get('field_packing'):options['FieldPacking']=schedule['field_packing']
    if schedule.get('vector_layout'):options['VectorLayout']=schedule['vector_layout']
    if schedule.get('gpu_blocks'):options['GPUBlocks']=True
    if schedule.get('record_packing'):options['Output']['RecordPacking']=schedule['record_packing']
    return options


def verify(fixture,cases):
    assert tuple(fixture[k]for k in ('s','t','k','n'))==tuple(CONFIG[k]for k in ('s','t','k','n'))
    packed_input=(CONFIG['k']*CONFIG['s']+7)//8;packed_output=CONFIG['n']*CONFIG['s']//8
    assert fixture['code_sha256']==CONFIG['code_sha256'] and fixture['support_sha256']==CONFIG['support_sha256']
    assert fixture['input_bytes']==packed_input and fixture['packed_output_bytes']==packed_output
    if CONFIG.get('reference'):
        assert fixture['reference']==CONFIG['reference']
        if CONFIG['reference']=='resident-cpp':assert 0<fixture['reference_workspace_bytes']<=4<<30
        elif CONFIG['reference']=='historical-packed':assert fixture['reference_workspace_bytes']==0 and fixture['reference_seconds']==0
    expected=case_schedule()
    assert len(cases)==len(expected)
    for row,(schedule,backend,label) in zip(cases,expected):
        assert row['backend']==backend and row.get('label',backend)==label
        dry,fresh,reuse=row['dry'],row['fresh'],row['reuse']
        assert dry['mode']=='dry-run' and dry['header_only_unverified'] and 'cpu_profile'not in dry and 'result'not in dry
        a,b=fresh['result'],reuse['result'];p=a['Plan']
        assert fresh['mode']=='encoded' and reuse['mode']=='recovered'
        assert not a['Recovered'] and b['Recovered']
        assert a['SHA256']==b['SHA256']==fixture['output_sha256']
        assert a['Encoding']==b['Encoding'] and a['OutputPath']==b['OutputPath']
        assert a['Encoding']['PackedInputReadBytes']==packed_input and a['Encoding']['Output']['PackedBytes']==packed_output
        assert a['BackendSetupSeconds']>0 and b['BackendSetupSeconds']==b['BackendOwnedHostBytes']==b['BackendOwnedDeviceBytes']==0
        assert 0<a['BackendOwnedHostBytes']<=p['Options']['BackendHostReserve']
        assert p['EncodingHostBytes']+p['ManagedHostReserveBytes']<=p['Options']['HostBufferLimit']
        assert p['Options']['Prefix']['FuseLevels']==schedule.get('prefix_fuse_levels',schedule['fuse_levels']) and p['Options']['Full']['FuseLevels']==schedule['fuse_levels']
        assert p['Options']['Prefix'].get('TaylorWords',0)==schedule.get('prefix_taylor_words',schedule.get('taylor_words',0))
        assert p['Options']['Full'].get('TaylorWords',0)==schedule.get('taylor_words',0)
        disk_mode=schedule.get('disk_mode','')
        assert p['Options'].get('DiskMode','')==disk_mode
        packing=schedule.get('record_packing','')
        assert p['Options']['Output'].get('RecordPacking','')==packing
        assert p['Options']['Output']['BucketBits']==schedule.get('bucket_bits',8)
        assert p['Options']['Output']['BucketBytes']==schedule.get('bucket_bytes',4096)
        assert p['Options']['Output']['TagBytes']==schedule.get('tag_bytes',65536)
        if backend=='cuda' and schedule.get('cuda_library'):
            assert Path(p['Options']['CUDAPath']).name==schedule['cuda_library']
        record_width=(3*CONFIG['s']-p['Options']['Output']['BucketBits']+7)//8 if packing=='byte'else 8
        field_packing=schedule.get('field_packing','')
        assert p['Options'].get('FieldPacking','')==field_packing
        assert p['Options'].get('VectorLayout','')==schedule.get('vector_layout','')
        assert p['Options'].get('GPUBlocks',False)==schedule.get('gpu_blocks',False)
        field_width=(2*CONFIG['s']+7)//8 if field_packing=='byte'else p['Header']['ExtensionBytes']
        work=(max(field_width,record_width)if disk_mode=='reuse'else 16)*CONFIG['n']
        assert p['Options']['Prefix']['TileBytes']==schedule.get('prefix_tile_bytes',schedule['tile_bytes'])
        assert p['Options']['Full']['TileBytes']==schedule['tile_bytes'] and p['WorkspaceBytes']==work
        assert p['Options']['Prefix'].get('VectorWords',0)==schedule.get('prefix_vector_words',schedule.get('vector_words',0))
        assert p['Options']['Full'].get('VectorWords',0)==schedule.get('vector_words',0)
        assert p['Options']['Prefix'].get('ResidentBytes',0)==schedule.get('prefix_resident_bytes',schedule.get('resident_bytes',0))
        assert p['Options']['Full'].get('ResidentBytes',0)==schedule.get('resident_bytes',0)
        if disk_mode=='reuse':
            output=a['Encoding']['Output']
            assert 0<output['PeakWorkBytes']<=work and output['PeakWorkAndOutputBytes']<=work
        assert 0<=a['BackendOwnedDeviceBytes']<=p['DeviceBytes']<=512<<20
        if row['backend']=='cpu':assert a['BackendOwnedDeviceBytes']==0
        else:assert a['BackendOwnedDeviceBytes']>0
        assert fresh['wall_seconds']>=a['TotalSeconds'] and reuse['wall_seconds']>=b['TotalSeconds']
    return cases


def reuse_reference(data,out,record):
    """Copy trusted completed input/oracle, retaining its original provenance."""
    path=ROOT/'experiments'/CONFIG['reference_results']
    raw=path.read_bytes()
    assert hashlib.sha256(raw).hexdigest()==CONFIG['reference_results_sha256']
    previous=json.loads(raw)
    assert previous['status']=='passed' and previous['job_id']==CONFIG['reference_job_id']
    fixture=previous['fixture']
    assert tuple(fixture[k]for k in ('s','t','k','n'))==tuple(CONFIG[k]for k in ('s','t','k','n'))
    assert fixture['code_sha256']==CONFIG['code_sha256']
    if CONFIG.get('reference'):assert fixture.get('reference')==CONFIG['reference']
    source=Path(previous['cache'])/'data'
    provenance=dict(results=str(path),results_sha256=CONFIG['reference_results_sha256'],job_id=previous['job_id'],revision=previous['revision'],profile_kind=CONFIG.get('reference_profile_kind','historical '+fixture.get('reference','independent-go')+' reference, not rerun or current-job allocation'),files={})
    for name in ('message-packed.bin','oracle-packed.bin'):
        origin=source/name;expected=previous['payloads'][str(origin)]
        assert origin.stat().st_size==expected['bytes']
        with origin.open('rb')as f:assert hashlib.file_digest(f,'sha256').hexdigest()==expected['sha256']
        if name=='oracle-packed.bin':assert expected['sha256']==fixture['output_sha256']
        shutil.copyfile(origin,data/name)
        with (data/name).open('rb')as f:assert hashlib.file_digest(f,'sha256').hexdigest()==expected['sha256']
        provenance['files'][str(origin)]=expected
    profile=path.parent/'fixture.pprof'
    digest=hashlib.sha256(profile.read_bytes()).hexdigest()
    assert digest==CONFIG['reference_profile_sha256']
    shutil.copyfile(profile,out/'fixture.pprof')
    provenance['files'][str(profile)]=dict(bytes=profile.stat().st_size,sha256=digest)
    record['reference_source']=provenance
    (out/'fixture.json').write_text(json.dumps(fixture,indent=2)+'\n')



def copy_retained_oracle(data,record):
    """Seal an oracle produced separately from code preprocessing; copy once.

    This is benchmark data, not a client input or another reference encoding.
    Hash while copying in bounded chunks and report actual byte progress.
    """
    spec=CONFIG['oracle_source']
    manifest=ROOT/'experiments'/spec['results']
    raw=manifest.read_bytes()
    assert hashlib.sha256(raw).hexdigest()==spec['results_sha256']
    previous=json.loads(raw)
    expected=CONFIG['oracle_sha256']
    assert previous['status']=='passed' and recorded_sha256(previous,spec.get('cache_key'),spec.get('sha_path'))==expected
    path=ROOT/'.cache/liftrs'/spec['path']
    size=path.stat().st_size
    assert size==CONFIG['n']*CONFIG['s']//8
    digest=hashlib.sha256();done=0;began=last=time.monotonic()
    def progress(kind):
        print(json.dumps(dict(utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),
            phase='retained-oracle-copy',event=kind,completed_bytes=done,total_bytes=size,
            elapsed_seconds=time.monotonic()-began)),flush=True)
    progress('started')
    with path.open('rb') as source, (data/'oracle-packed.bin').open('xb') as target:
        while block:=source.read(8<<20):
            target.write(block);digest.update(block);done+=len(block)
            if time.monotonic()-last>=30:
                progress('progress');last=time.monotonic()
    assert done==size and digest.hexdigest()==expected
    record['oracle_source']=dict(results=str(manifest),results_sha256=spec['results_sha256'],
        revision=previous['revision'],job_id=previous['job_id'],
        files={str(path):dict(bytes=size,sha256=expected)})
    progress('completed')


def workload(run,source,cache,out,record,env,go):
    use_cuda=any(backend=='cuda' for _,backend,_ in case_schedule())
    if use_cuda:assert shutil.which('nvcc')
    data=cache/'data';data.mkdir()
    provenance=ROOT/'experiments'/CONFIG['provenance']
    raw=provenance.read_bytes()
    if CONFIG.get('provenance_sha256'):assert hashlib.sha256(raw).hexdigest()==CONFIG['provenance_sha256']
    previous=json.loads(raw);assert previous['status']=='passed'
    origin=ROOT/'.cache/liftrs'/CONFIG['origin']
    record['preprocessing_source']=dict(report='experiments/'+CONFIG['provenance'].split('/')[0]+'/report.md',results=str(provenance),revision=previous['revision'],files={})
    code_path=data/'online.bin'
    originals=[(CONFIG.get('code_name',f"s{CONFIG['s']}-code.bin"),'online.bin',CONFIG['code_sha256'])]
    if CONFIG.get('oracle_name'):originals.append((CONFIG['oracle_name'],'oracle-packed.bin',CONFIG['oracle_sha256']))
    if CONFIG['support_sha256']:originals.append((f"s{CONFIG['s']}-support.bin",'support.bin',CONFIG['support_sha256']))
    for original,target,expected in originals:
        path=origin/original
        key=CONFIG.get('cache_prefix',origin.name+'/')+original
        assert recorded_sha256(previous,key,CONFIG.get('code_sha_path') if target=='online.bin' else None)==expected
        VERIFY_FILES({str(path):dict(bytes=path.stat().st_size,sha256=expected)},phase='preprocessing-source-checksums')
        digest=expected
        if target=='online.bin'and CONFIG.get('borrow_code'):
            code_path=path.resolve()
            record['borrowed_code']=dict(path=str(code_path),bytes=path.stat().st_size,sha256=digest,scope='Existing immutable preprocessing, read in place, no new copy or exemption for newly allocated data')
        else:shutil.copyfile(path,data/target)
        record['preprocessing_source']['files'][str(path)]=dict(bytes=path.stat().st_size,sha256=digest)
    if CONFIG.get('oracle_source'):
        assert not CONFIG.get('oracle_name') and not CONFIG.get('reference_results')
        copy_retained_oracle(data,record)
    reused=bool(CONFIG.get('reference_results'))
    assert not (reused and CONFIG.get('fixture_checks')), 'fixture checks require its build'
    if reused:reuse_reference(data,out,record)
    library=cache/'libliftrs-cuda.so';binary=cache/'pir-encode';plain=cache/'pir-encode-ordinary';fixture=cache/'fixture.test'
    env['GOMAXPROCS']='4'
    if use_cuda:run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library],source,180)
    if use_cuda and any(s.get('cuda_library') for s,_,_ in case_schedule()):
        record['libraries']={}
        for schedule,backend,_ in case_schedule():
            if backend!='cuda':continue
            path=case_cuda_library(cache,schedule)
            with path.open('rb') as stream:digest=hashlib.file_digest(stream,'sha256').hexdigest()
            record['libraries'][path.name]=dict(path=str(path),bytes=path.stat().st_size,sha256=digest,source_revision=record.get('library_source_revisions',{}).get(path.name,record['revision']))

    linked='-X main.sourceRevision='+record['revision']
    run('build',[go,'build','-tags','liftrs_cpp,liftrs_cuda'if use_cuda else 'liftrs_cpp','-ldflags',linked,'-o',binary,'./cmd/pir-encode'],source,420)
    env['CGO_ENABLED']='0'
    run('ordinary-build',[go,'build','-ldflags',linked,'-o',plain,'./cmd/pir-encode'],source,420)
    native_reference=CONFIG.get('reference')=='resident-cpp'
    env['CGO_ENABLED']='1'if native_reference else '0'
    if not reused:run('fixture-build',[go,'test',*(['-tags','liftrs_cpp']if native_reference else []),'-c','-o',fixture,'./encoding/liftrs-shared'],source,180)
    run('filesystem',['df','-T',cache],source,15)
    manifest=out/'fixture-spec.json';manifest.write_text(json.dumps(CONFIG,indent=2)+'\n')
    env.update(PIR_STREAM_CLI_DATA=str(data),PIR_STREAM_OUTPUT_OUT=str(out),PIR_STREAM_CLI_FIXTURE=str(manifest),PIR_STREAM_CLI_CODE=str(code_path))
    env['LIFTRS_CPU_PROGRESS']='1'
    reference_seconds=CONFIG.get('reference_seconds',120)
    if CONFIG.get('fixture_checks'):run('fixture-checks',[fixture,'-test.run='+CONFIG['fixture_checks'],'-test.v','-test.timeout=60s','-test.cpuprofile='+str(out/'fixture-checks.pprof')],source,75)
    if not reused:run('fixture',[fixture,'-test.run=^'+CONFIG.get('fixture_test','TestStreamingCLIReferenceFixture')+'$','-test.v','-test.timeout='+str(reference_seconds)+'s','-test.cpuprofile='+str(out/'fixture.pprof')],source,reference_seconds+15)
    record['fixture']=json.loads((out/'fixture.json').read_text());record['cases']=[]
    invoke=source/'experiments/streaming-client-cli/invoke.py'
    for schedule,backend,label in case_schedule():
        options=client_options(schedule,backend,case_cuda_library(cache,schedule) if backend=='cuda' else library)
        recipe=dict(version=1,memory_mode='disk-stream',files=dict(CodePath=str(code_path),CodeSHA256=CONFIG['code_sha256'],MessagePath=str(data/'message-packed.bin'),Directory=str(data/(label+'-session')),Revision=record['revision'],CodeLimits=code_limits()),options=options)
        config=out/(label+'-recipe.json');config.write_text(json.dumps(recipe,indent=2)+'\n')
        outputs={}
        for mode,executable,args in (('dry',plain,['-dry-run']),('fresh',binary,[]),('reuse',plain,['-resume'])):
            path=out/(label+'-'+mode+'.json')
            profile=[] if mode=='dry'else ['-profile',str(out/(label+'-'+mode+'.pprof'))]
            run(label+'-'+mode,[sys.executable,invoke,path,executable,'-config',config,*args,*profile],source,CONFIG.get('cli_seconds',300))
            outputs[mode]=json.loads(path.read_text())
            assert outputs[mode]['implementation_revision']==record['revision'] and outputs[mode]['memory_mode']=='disk-stream'
            if mode=='dry':assert not (data/(label+'-session')).exists()
            else:assert Path(outputs[mode]['cpu_profile']).stat().st_size>0
        record['cases'].append(dict(backend=backend,label=label,**outputs))
        (out/'cases.json').write_text(json.dumps(record['cases'],indent=2)+'\n')
    record['cases']=verify(record['fixture'],record['cases'])
    record['payloads']={}
    for p in data.rglob('*'):
        if not p.is_file():continue

        with p.open('rb')as f:digest=hashlib.file_digest(f,'sha256').hexdigest()
        size=p.stat().st_size
        if p.name=='online.bin':assert digest==CONFIG['code_sha256']
        elif p.name=='support.bin':assert digest==CONFIG['support_sha256']
        elif p.name in ('encoded.bin','oracle-packed.bin'):assert digest==record['fixture']['output_sha256']and size==CONFIG['n']*CONFIG['s']//8
        elif p.name=='message-packed.bin':
            assert size==(CONFIG['k']*CONFIG['s']+7)//8
            if record['fixture'].get('input_sha256'):assert digest==record['fixture']['input_sha256']
        elif p.name.startswith('work-'):
            schedule=next(schedule for schedule,backend,label in case_schedule()if p.parent.name==label+'-session')
            assert size==(0 if schedule.get('disk_mode')=='reuse'else 8*CONFIG['n'])
        elif p.name=='owner.lock':assert size==0
        else:assert p.name in ('source.json','output-ready.json','commit.json')and size<=65536
        record['payloads'][str(p)]=dict(bytes=size,sha256=digest)
    for row in record['cases']:
        session=data/(row['label']+'-session');binding=json.loads((session/'source.json').read_text());commit=json.loads((session/'commit.json').read_text())
        assert commit==json.loads((session/'output-ready.json').read_text())
        assert binding['Revision']==record['revision']and binding['CodeSHA256']==CONFIG['code_sha256']
        assert binding['MessageSHA256']==record['payloads'][str(data/'message-packed.bin')]['sha256']
        assert commit['SourceSHA256']==record['payloads'][str(session/'source.json')]['sha256']
        assert commit['OutputSHA256']==record['fixture']['output_sha256']
    run('profile',[go,'tool','pprof','-top','-nodecount=25',binary,out/(record['cases'][-1]['label']+'-fresh.pprof')],source,60)
    record['scope']=f"Public CLI, strict explicit recipe/header-only plan, retained genuine s{CONFIG['s']}/t{CONFIG['t']} preprocessing reused read-only, reference={CONFIG.get('reference','independent-go')}, retained-reference={reused or bool(CONFIG.get('oracle_name'))}, explicit backend fresh then CGO-disabled CLI recovery. Profiled warm HPC NFS; changed size/curve/tiling/message versus s6, no isolated speedup/full s18 or laptop/SSD baseline."


if __name__=='__main__':BASE['main'](workload)

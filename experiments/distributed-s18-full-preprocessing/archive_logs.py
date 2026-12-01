#!/usr/bin/env python3
"""Keep large raw logs outside Git and losslessly compress reviewable evidence."""
import gzip
import hashlib
import json
from pathlib import Path
import shutil

HERE=Path(__file__).resolve().parent
p=HERE/'runs/full-01'
record=json.loads((p/'results.json').read_text())
raw=Path(record['cache'])/'raw-evidence'
raw.mkdir(exist_ok=True)
manifest=json.loads((p/'log-archive.json').read_text()) if (p/'log-archive.json').exists() else {}
for path in sorted(p.glob('*.log')):
    if path.stat().st_size<1<<20: continue
    destination=raw/path.name
    if destination.exists(): raise RuntimeError('raw evidence already exists:'+str(destination))
    temporary=path.with_suffix(path.suffix+'.gz.tmp'); output=path.with_suffix(path.suffix+'.gz')
    digest=hashlib.sha256()
    with path.open('rb') as source,temporary.open('wb') as sink,gzip.GzipFile(fileobj=sink,mode='wb',mtime=0) as zipped:
        while block:=source.read(1<<20): digest.update(block);zipped.write(block)
    actual=hashlib.sha256()
    with gzip.open(temporary,'rb') as source:
        while block:=source.read(1<<20): actual.update(block)
    assert actual.digest()==digest.digest()
    temporary.replace(output)
    manifest[path.name]=dict(raw_sha256=digest.hexdigest(),raw_bytes=path.stat().st_size,
        compressed_bytes=output.stat().st_size,compressed_sha256=hashlib.sha256(output.read_bytes()).hexdigest(),
        retained_raw=str(destination))
    shutil.move(path,destination)
(p/'log-archive.json').write_text(json.dumps(manifest,indent=2)+'\n')
print('Preserved and compressed',len(manifest),'large logs;raw input bytes unchanged')

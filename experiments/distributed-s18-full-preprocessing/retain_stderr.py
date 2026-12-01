#!/usr/bin/env python3
"""After84805 is terminal,retain closed large diagnostics outside Git,plus excerpts."""
import hashlib,json,shutil
from pathlib import Path
HERE=Path(__file__).resolve().parent
p=HERE/'runs/full-02'
r=json.loads((p/'results.json').read_text())
if r['status']=='running':raise RuntimeError('refuse to move active diagnostics')
raw=Path(r['cache'])/'raw-evidence';raw.mkdir(exist_ok=True)
manifest_path=p/'native-stderr.json'
manifest=json.loads(manifest_path.read_text()) if manifest_path.exists() else {}
for rank in range(16):
    name=f's18-{rank}.stderr.log'
    if name in manifest:continue
    file=p/name;destination=raw/name
    if destination.exists():raise RuntimeError('refuse raw evidence overwrite')
    size=file.stat().st_size
    with file.open('rb') as stream:
        head=stream.read(4096);stream.seek(max(0,size-(256<<10)));tail=stream.read()
    entry=dict(retained_raw=str(destination),bytes=size,full_digest='not reread:large diagnostic-only stream;raw bytes preserved',
        head_sha256=hashlib.sha256(head).hexdigest(),tail_sha256=hashlib.sha256(tail).hexdigest())
    (p/(name+'.head')).write_bytes(head);(p/(name+'.tail')).write_bytes(tail)
    shutil.move(file,destination)
    file.write_text(json.dumps(dict(kind='retained-native-diagnostics',**entry))+'\n')
    manifest[name]=entry
manifest_path.write_text(json.dumps(manifest,indent=2)+'\n')
print('Preserved raw native diagnostics outside Git;no payloads or profiles removed')

"""Explicit maintainer operation:copy calibration inputs from a pinned Git tree.

Normal configuration generation does not import this module or use experiment
files. This command preserves source provenance;it does not validate new models,
refresh numeric controls or replace the installed bundle automatically.
"""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess

from . import data


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--repository', type=Path, required=True)
    parser.add_argument('--revision', required=True)
    parser.add_argument('--output', type=Path, required=True, help='Fresh review directory')
    args = parser.parse_args()
    revision = subprocess.check_output(
        ['git', 'rev-parse', args.revision + '^{commit}'], cwd=args.repository, text=True).strip()
    manifest = json.loads((data.DIRECTORY / 'manifest.json').read_text())
    payloads = []
    for item in manifest['files']:
        raw = subprocess.check_output(
            ['git', 'show', revision + ':' + item['source']], cwd=args.repository)
        json.loads(raw)
        payloads.append((item, raw))
    args.output.mkdir(parents=True, exist_ok=False)
    for item, raw in payloads:
        # Installed registry validation constrains destination names;source names
        # are Git object paths,never shell arguments or filesystem destinations.
        data.path(item['path'])
        target = args.output / item['path']
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(raw)
        item.update(sha256=hashlib.sha256(raw).hexdigest(), source_snapshot_revision=revision)
    (args.output / 'manifest.json').write_text(json.dumps(manifest, indent=2) + '\n')
    print(str(args.output))


if __name__ == '__main__':
    main()

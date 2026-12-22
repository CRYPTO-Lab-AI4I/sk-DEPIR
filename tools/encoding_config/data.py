"""Verified immutable calibration inputs and their historical provenance.

Checksums detect incomplete/changed installations. They do not authenticate an
untrusted distribution or prove the underlying performance assumptions.
"""
import hashlib
import json
from functools import lru_cache
from pathlib import Path

DIRECTORY = Path(__file__).resolve().parent / "data" / "hpc"


@lru_cache(maxsize=1)
def records():
    manifest = json.loads((DIRECTORY / "manifest.json").read_text())
    if manifest.get("version") != 1:
        raise ValueError("unsupported calibration bundle version")
    result = {}
    for item in manifest["files"]:
        relative = Path(item["path"])
        if relative.is_absolute() or ".." in relative.parts or relative.suffix != ".json":
            raise ValueError("calibration input must stay inside the data bundle")
        if item["path"] in result:
            raise ValueError("duplicate calibration input")
        result[item["path"]] = item
    return result


def path(name):
    """Resolve one known input after checking its recorded SHA256."""
    item = records()[name]
    result = DIRECTORY / name
    if hashlib.sha256(result.read_bytes()).hexdigest() != item["sha256"]:
        raise ValueError("calibration input checksum mismatch: " + name)
    return result


def verify_bundle():
    """Check every input before publishing a configuration portfolio."""
    for name in records():
        path(name)


def source_hashes():
    """Logical install-relative names,independent of checkout/cache locations."""
    return {
        "tools/encoding_config/data/hpc/" + name: item["sha256"]
        for name, item in records().items()
    }

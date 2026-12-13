#!/usr/bin/env python3
"""Subset the GSFC1 catalog from the published Glasmio AAR after Android merges assets."""

import gzip
import json
from pathlib import Path
import re
import sys
from zipfile import ZipFile


LITERAL = re.compile(rb'"([a-z0-9.]+)"')
CATALOG = 'symbols/index.json'
SELECTION = 'symbols/resource-selection.json.sfgz'
SHARD_SIZE = 1024 * 1024


def referenced_names(sources):
    # Match Glasmio's source selection, including enum values and names returned by menu helpers.
    literals = set()
    for path in sources:
        if path.suffix == '.jar':
            with ZipFile(path) as archive:
                for entry in archive.namelist():
                    if entry.endswith(('.kt', '.java')) and not entry.endswith('/SfSymbolCatalog.kt'):
                        literals.update(LITERAL.findall(archive.read(entry)))
        else:
            literals.update(LITERAL.findall(path.read_bytes()))
    return {name.decode('ascii') for name in literals}


def encode(document):
    return gzip.compress(json.dumps(document, separators=(',', ':')).encode(), mtime=0)


def subset(source, output, requested):
    header, *records = gzip.decompress((source / 'index.sfc').read_bytes()).decode().splitlines()
    if header != 'GSFC1':
        raise ValueError(f'Unsupported Glasmio asset format {header}')
    slices = dict(line.split('\t', 1) for line in records)

    def read(path):
        shard, offset, length = map(int, slices[path].split('\t'))
        with (source / f'{shard}.sfc').open('rb') as stream:
            stream.seek(offset)
            data = stream.read(length)
        if len(data) != length:
            raise ValueError(f'Truncated Glasmio asset {path}')
        return data

    aliases = gzip.decompress((source / 'names.sfc').read_bytes()).decode().splitlines()
    names = {line.split('\t')[0]: line.split('\t')[-1] for line in aliases}
    catalog = json.loads(gzip.decompress(read(CATALOG)))
    selection = json.loads(gzip.decompress(read(SELECTION)))
    selected = {names[name] for name in requested if name in names}
    if not selected or len(selected) == len(catalog['symbols']):
        raise ValueError('Expected a nonempty subset of Glasmio symbols')
    rtl = selection['rightToLeftNames']
    selected.update(rtl[name] for name in selected.intersection(rtl))
    selection['rightToLeftNames'] = {key: value for key, value in rtl.items() if key in selected}
    catalog['symbols'] = sorted(selected)

    # Preserve compressed vectors byte-for-byte, including alternate appearances and localized forms.
    payloads = {path: read(path) for path in slices if path.startswith('symbols/fill-images/')}
    variants = set()
    for name in sorted(selected):
        path = f'symbols/{name}.json'
        payloads[path] = read(path)
        for variant in json.loads(gzip.decompress(payloads[path]))['systemVariants']:
            variants.add(variant['id'])
            asset = variant['asset']
            if asset and asset not in payloads:
                payloads[asset] = read(asset)
    selection['flippableVariants'] = sorted(variants.intersection(selection['flippableVariants']))
    payloads[CATALOG] = encode(catalog)
    payloads[SELECTION] = encode(selection)

    output.mkdir(parents=True, exist_ok=True)
    lookup = '\n'.join(line for line in aliases if line.split('\t')[-1] in selected)
    (output / 'names.sfc').write_bytes(gzip.compress(lookup.encode(), mtime=0))
    index = [header]
    shard = 0
    buffer = bytearray()
    for path, data in payloads.items():
        if len(buffer) + len(data) > SHARD_SIZE:
            (output / f'{shard}.sfc').write_bytes(buffer)
            buffer.clear()
            shard += 1
        index.append(f'{path}\t{shard}\t{len(buffer)}\t{len(data)}')
        buffer.extend(data)
    (output / f'{shard}.sfc').write_bytes(buffer)
    (output / 'index.sfc').write_bytes(gzip.compress('\n'.join(index).encode(), mtime=0))
    print(f'Glasmio: retained {len(selected)} symbols in {shard + 1} shards')


if __name__ == '__main__':
    source, output, manifest = map(Path, sys.argv[1:])
    sources = map(Path, manifest.read_text(encoding='utf-8').splitlines())
    subset(source, output, referenced_names(sources))

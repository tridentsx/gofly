"""Bake Comrade1280's Generic passenger car pack for Kaiju.

Requires NumPy and Pillow. Usage, from the repository root:

    python3 tools/bake_cars.py "$GOFLY_RC_ASSETS/generic_passenger_car_pack.zip"

Each car is moved to its own frame: wheels on y = 0, centred on its
wheelbase, nose toward -Z and in metres. Every triangle becomes a 40-byte
record (group, RGB, three corners), the same layout as cessna.mesh.gz. The
group byte is car * 4 + part, where part is 0 body, 1 glass, 2 lights and
3 wheels. Colours are sampled from the base colour texture at each
triangle's UV centre.
"""
import gzip, hashlib, io, json, struct, sys, zipfile
from pathlib import Path

import numpy as np
from PIL import Image

EXPECTED = 'a2d97d1a437d1e6dd6f02c4b0d879b7ccdac28993b056bd4b99896476dd96d4a'
# Output order. Keep in step with carNames in desktop/kaiju/cars.go.
BODIES = ['Hatchback Body', 'Sedan Body', 'Wagon Body', 'SUV Body', 'Compact Body',
          'Pickup Body', 'minivan body', 'Offroad Body', 'Coupe Body', 'Sport body']

source = Path(sys.argv[1]).read_bytes()
if hashlib.sha256(source).hexdigest() != EXPECTED:
    raise ValueError('expected the car pack listed in docs/validation/assets.sha256')
z = zipfile.ZipFile(io.BytesIO(source))
d = json.loads(z.read('scene.gltf'))
raw = z.read('scene.bin')


def read(i):
    a = d['accessors'][i]
    v = d['bufferViews'][a['bufferView']]
    n = {'VEC4': 4, 'VEC3': 3, 'VEC2': 2, 'SCALAR': 1}[a['type']]
    dtype = {5126: '<f4', 5123: '<u2', 5125: '<u4'}[a['componentType']]
    return np.frombuffer(raw, dtype=dtype, count=a['count'] * n,
                         offset=v.get('byteOffset', 0) + a.get('byteOffset', 0)).reshape(-1, n)


images = {}


def texture(material):
    pbr = material.get('pbrMetallicRoughness', {})
    if 'baseColorTexture' not in pbr:
        return None
    uri = d['images'][d['textures'][pbr['baseColorTexture']['index']]['source']]['uri']
    if uri not in images:
        images[uri] = np.asarray(Image.open(io.BytesIO(z.read(uri))).convert('RGB'))
    return images[uri]


# Collect every primitive in world space with its top-level node name.
parts = []


def walk(i, parent, top):
    n = d['nodes'][i]
    m = np.array(n.get('matrix', np.eye(4).flatten()), dtype=float).reshape(4, 4).T
    m = parent @ m
    if top is None and i > 2:
        top = n.get('name', '')
    if 'mesh' in n:
        for p in d['meshes'][n['mesh']]['primitives']:
            a = p['attributes']
            pos = read(a['POSITION']) @ m[:3, :3].T + m[:3, 3]
            mat = d['materials'][p['material']]
            uv = read(a['TEXCOORD_0']) if 'TEXCOORD_0' in a else None
            parts.append(dict(top=top, pos=pos, idx=read(p['indices']).reshape(-1, 3), mat=mat, uv=uv))
    for c in n.get('children', []):
        walk(c, m, top)


walk(0, np.eye(4), None)


def colours(part):
    mat, idx = part['mat'], part['idx']
    name = mat['name']
    if name.startswith('Glass'):
        return np.tile([24, 31, 38], (len(idx), 1))
    tex = texture(mat)
    if tex is None or part['uv'] is None:
        return np.tile([60, 60, 62], (len(idx), 1))
    uv = part['uv'][idx].mean(axis=1) % 1
    h, w = tex.shape[:2]
    return tex[(uv[:, 1] * h).astype(int).clip(0, h - 1), (uv[:, 0] * w).astype(int).clip(0, w - 1)]


bodies = {b: [p for p in parts if p['top'] == b] for b in BODIES}
missing = [b for b, ps in bodies.items() if not ps]
if missing:
    raise ValueError(f'car pack layout changed: {missing}')
centres = {b: np.concatenate([p['pos'] for p in ps])[:, [0, 2]].mean(axis=0) for b, ps in bodies.items()}
for p in parts:
    if p['top'].startswith('Wheel'):
        c = p['pos'][:, [0, 2]].mean(axis=0)
        owner = min(BODIES, key=lambda b: np.linalg.norm(centres[b] - c))
        bodies[owner].append(dict(p, wheel=True))

out = bytearray()
summary = []
for car, name in enumerate(BODIES):
    ps = bodies[name]
    wheels = [p for p in ps if p.get('wheel')]
    if len(wheels) < 4:
        raise ValueError(f'{name}: found {len(wheels)} wheel parts')
    # Length axis from the wheel layout, which is symmetric about the car.
    hubs = np.array([p['pos'][:, [0, 2]].mean(axis=0) for p in wheels])
    centre = hubs.mean(axis=0)
    _, _, vt = np.linalg.svd(hubs - centre)
    axis = vt[0]
    # Tail lights are the red optics; the nose points away from them.
    lights = [p for p in ps if p['mat']['name'].startswith('Optics')]
    tail = []
    for p in lights:
        rgb = colours(p).astype(float)
        red = (rgb[:, 0] > 120) & (rgb[:, 0] > 1.8 * rgb[:, 1])
        tail.append(p['pos'][p['idx'][red]].reshape(-1, 3)[:, [0, 2]])
    tail = np.concatenate(tail)
    if len(tail) == 0:
        raise ValueError(f'{name}: no tail lights')
    forward = -axis if (tail.mean(axis=0) - centre) @ axis > 0 else axis
    back = np.array([-forward[0], 0, -forward[1]])
    right = np.cross([0, 1, 0], back)
    ground = min(p['pos'][:, 1].min() for p in wheels)
    origin = np.array([centre[0], ground, centre[1]])
    frame = np.stack([right, [0, 1, 0], back])
    lo, hi = np.full(3, np.inf), np.full(3, -np.inf)
    count = 0
    for p in ps:
        kind = 3 if p.get('wheel') else 1 if p['mat']['name'].startswith('Glass') else 2 if p['mat']['name'].startswith('Optics') else 0
        local = (p['pos'] - origin) @ frame.T
        lo, hi = np.minimum(lo, local.min(axis=0)), np.maximum(hi, local.max(axis=0))
        for face, rgb in zip(p['idx'], colours(p)):
            out += struct.pack('<4B9f', car * 4 + kind, *[int(c) for c in rgb], *local[face].flatten())
            count += 1
    summary.append(f'{name:15s} {count:6d} triangles  size {np.round(hi - lo, 2)}  nose z {lo[2]:.2f}')

Path('desktop/kaiju/cars.mesh.gz').write_bytes(gzip.compress(bytes(out), mtime=0))
print('\n'.join(summary))

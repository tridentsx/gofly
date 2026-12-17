"""Bake the verified NLM Cessna download for Kaiju. Requires NumPy and Pillow."""
import hashlib,sys,json,zipfile,gzip,struct,io
from pathlib import Path
import numpy as np
from PIL import Image
source=Path(sys.argv[1]).read_bytes()
if hashlib.sha256(source).hexdigest()!='5b9525f00a6ed5dd8236e65ef7e532233c78bba7fb862b569deebab05e439893':
 raise ValueError('expected the NLM archive in docs/validation/assets.sha256')
z=zipfile.ZipFile(io.BytesIO(source))
d=json.loads(z.read('scene.gltf'));raw=z.read('scene.bin')
def read(i):
 a=d['accessors'][i];v=d['bufferViews'][a['bufferView']];n={'VEC3':3,'VEC2':2,'SCALAR':1}[a['type']]
 return np.frombuffer(raw,dtype={5126:'f',5123:'H',5125:'I'}[a['componentType']],count=a['count']*n,offset=v.get('byteOffset',0)+a.get('byteOffset',0)).reshape(-1,n)
meshes={}
def node(i,M):
 n=d['nodes'][i];m=np.array(n.get('matrix',np.eye(4).flatten())).reshape(4,4).T.copy();m[:3,3]+=n.get('translation',0);m=M@m
 if 'mesh' in n:
  k=n['mesh'];p=d['meshes'][k]['primitives'][0];a=p['attributes'];pos=read(a['POSITION'])@m[:3,:3].T+m[:3,3];mat=d['materials'][p['material']]
  meshes[k]=(pos,read(a['NORMAL'])@m[:3,:3].T,read(p['indices']).flatten(),mat,read(a['TEXCOORD_0']) if 'TEXCOORD_0' in a else None)
 for c in n.get('children',[]):node(c,m)
node(0,np.eye(4))
# Use exterior primitives only. Kaiju supplies the propeller and sprung gear.
paint=np.array(Image.open(io.BytesIO(z.read('textures/Body_baseColor.png'))).convert('RGB'))
out=bytearray()
for k in [0,1,2,3,4,5,12,13,15,17,19,22,23,24,26,27,28,61,65,68]:
 v,n,idx,mat,uv=meshes[k]
 for mirror in ([False,True] if k==61 else [False]):
  for face in idx.reshape(-1,3):
   xyz=v[face].copy()
   if mirror:
    xyz[:,0]*=-1
    xyz=xyz[::-1]
   group={13:3,2:4}.get(k,0)
   if k==24:group=1 if xyz[:,0].mean()>0 else 2
   rgb=[28,57,78]
   if mat['name']=='Body':
    u,t=uv[face].mean(axis=0)%1
    rgb=paint[int(t*len(paint)),int(u*paint.shape[1])]
   if k==3 and xyz[:,0].mean()>1.7:rgb=[255,205,32]
   if k==5:rgb=[50,56,61]
   out+=struct.pack('<4B9f',group,*rgb,*xyz.flatten())
Path('desktop/kaiju/cessna.mesh.gz').write_bytes(gzip.compress(out,mtime=0))

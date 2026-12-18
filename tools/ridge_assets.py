"""Prepare Pine Ridge HD lighting and surface inputs from Poly Haven's CC0
Rural Asphalt Road HDRI by Alexander Scholten (Linux/WSL)."""
import ctypes as c
import gzip
import hashlib
import os
import sys
from pathlib import Path

import numpy as np

lib = c.CDLL("libfreeimage.so.3")
ptr = c.c_void_p


def api(name, result, *args):
    fn = getattr(lib, "FreeImage_" + name)
    fn.restype, fn.argtypes = result, args
    return fn


load = api("Load", ptr, c.c_int, c.c_char_p, c.c_int)
unload = api("Unload", None, ptr)
width = api("GetWidth", c.c_uint, ptr)
height = api("GetHeight", c.c_uint, ptr)
bits = api("GetBits", ptr, ptr)
pitch = api("GetPitch", c.c_uint, ptr)
kind = api("GetImageType", c.c_int, ptr)
save = api("Save", c.c_int, c.c_int, ptr, c.c_char_p, c.c_int)
convert = api("ConvertToRGBF", ptr, ptr)
rescale = api("Rescale", ptr, ptr, c.c_int, c.c_int, c.c_int)


def read(path):
    data = load(29, os.fsencode(path), 0)
    if not data:
        raise ValueError(path)
    if kind(data) != 11:
        rgb = convert(data)
        unload(data)
        data = rgb
    if not data or width(data) != 4096 or height(data) != 2048 or pitch(data) != 4096*12:
        raise ValueError("expected a 4K RGB float panorama")
    return data


def rgb(data):
    buf = (c.c_float * (4096*2048*3)).from_address(bits(data))
    return np.ctypeslib.as_array(buf).reshape(2048,4096,3)[::-1]


def bake(root):
    # Project the nadir onto a flat road, sample the grassy verge separately.
    path = root / "rural_asphalt_road_4k.exr"
    if hashlib.sha256(path.read_bytes()).hexdigest() != "a820bef6cb51df003b4c279b43f3e3b6a748088d17b0bc91de65783659f6a793":
        raise ValueError("expected rural_asphalt_road_4k.exr from assets.sha256")
    data = read(path)
    try:
        if not save(26, data, b"bin/ridge-sky.hdr", 0):
            raise ValueError("could not encode Radiance HDR")
        # The build embeds a 1K Lanczos copy (desktop/kaiju/ridge_hd.go).
        small = rescale(data, 1024, 512, 5)
        try:
            if not small or not save(26, small, b"desktop/kaiju/surface/sky.hdr", 0):
                raise ValueError("could not encode the 1K sky")
        finally:
            if small:
                unload(small)
        env = rgb(data)
        y, x = np.mgrid[-384:384, -384:384]
        u = ((np.arctan2(y, x)/(2*np.pi)+.5)*4096).astype(int)%4096
        v = 2047-(np.arctan(np.hypot(x,y)/760)*2048/np.pi).astype(int)
        road = env[v,u]
        grass = env[1112:1240,2880:3008]
        for key, sample in (("road",road),("grass",grass)):
            # Keep photographic detail while removing the photograph's exposure.
            normalized = sample / np.maximum(.0001,np.median(sample,axis=(0,1)))
            tile = np.clip(normalized*128,20,235).astype(np.uint8)
            tile.tofile(f"bin/ridge-{key}.rgb")
            # The build embeds these copies (desktop/kaiju/ridge_surface.go).
            Path(f"desktop/kaiju/surface/{key}.rgb.gz").write_bytes(gzip.compress(tile.tobytes(), 9, mtime=0))
    finally:
        unload(data)


if __name__ == "__main__":
    bake(Path(sys.argv[1]))

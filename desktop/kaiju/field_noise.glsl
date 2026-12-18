float fieldNoise(vec2 p) {
    vec2 i=floor(p), f=fract(p);
    f=f*f*(3.-2.*f);
    vec4 h=i.x+vec4(0,1,0,1)+157.*(i.y+vec4(0,0,1,1));
    h=fract(h*.1031);
    h*=h+33.33;
    h=fract((h+h)*h);
    return mix(mix(h.x,h.y,f.x),mix(h.z,h.w,f.x),f.y)-.5;
}

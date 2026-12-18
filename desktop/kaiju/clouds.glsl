float ridgeNoise(vec2 p) {
    vec2 i=floor(p), f=fract(p);
    f=f*f*(3.0-2.0*f);
    vec4 x=i.x+vec4(0,1,0,1), y=i.y+vec4(0,0,1,1);
    x=fract(x*0.1031); y=fract(y*0.11369);
    vec4 h=fract((x+y+19.19)*(x*y+7.13)*17.0);
    return mix(mix(h.x,h.y,f.x),mix(h.z,h.w,f.x),f.y);
}

// Intersect both camera and sun rays with the same horizontal layer.
// Coordinates are in metres, including the camera offset in chase views.
const float deckHeight = 720.0;
vec2 ridgeDeck(vec3 origin, vec3 dir) {
    vec2 at = origin.xz + dir.xz * ((deckHeight-origin.y)/dir.y);
    return at * vec2(1.35,1.85)/deckHeight;
}

const mat2 octave=mat2(1.65,1.24,-1.24,1.65);
float ridgeMass(vec2 p) {
    return 0.53*ridgeNoise(p)+0.27*ridgeNoise(octave*p+13.0);
}

void ridgeWeather(inout vec4 scene, inout vec3 sky, inout vec3 disc,
                  bool hit, vec3 pos, vec3 eye, vec3 ray, float mu) {
    if (hit) {
        if (sceneSun.y <= 0.045 || pos.y >= deckHeight) return;
        // Average out fine wisps in the penumbra. The combine pass already
        // contains indirect light, so retain most of the surface radiance.
        float mass = ridgeMass(ridgeDeck(pos,sceneSun.xyz)) + 0.10;
        float shade = smoothstep(0.49,0.72,mass)*smoothstep(0.0,80.0,deckHeight-pos.y);
        scene.rgb *= mix(vec3(1.0),vec3(0.72,0.76,0.82),shade);
        return;
    }
    if (ray.y <= 0.045 || eye.y >= deckHeight) return;
    vec2 p = ridgeDeck(eye,ray);
    vec2 q = octave*(octave*p+13.0)+7.0;
    // Small turbulent billows fade as the projected layer approaches the horizon.
    vec2 r = octave*q;
    float breakup = ridgeNoise(octave*r)-0.5;
    float billows = ridgeNoise(r+breakup*0.68)-0.5;
    float n = ridgeMass(p)+0.10+0.14*(ridgeNoise(q+billows*0.5)-0.5)
              +smoothstep(0.05,0.16,ray.y)*(0.085*billows+0.045*breakup);
    float above = ridgeMass(p+sceneSun.xz*0.24)+0.1;
    float rim = max(0.0,n-above);
    float coverage = smoothstep(0.485,0.66,n)*smoothstep(0.045,0.19,ray.y);
    coverage *= smoothstep(0.0,80.0,deckHeight-eye.y);
    // Sample toward the sun to distinguish illuminated edges from shaded bases.
    float slope = n - (ridgeMass(p+0.105*sceneSun.xz)+0.10);
    float edge = 1.0-smoothstep(0.54,0.74,n);
    float forward = pow(max(mu,0.0),12.0);
    vec3 tint = mix(vec3(1.0,0.73,0.53),vec3(1.0),smoothstep(0.12,0.8,sceneSun.y));
    vec3 base = vec3(0.245,0.315,0.42) + 0.12*sky;
    vec3 light = tint*(0.27+0.61*edge+2.15*rim+clamp(3.2*slope,-0.26,0.48)+forward*(0.3+edge));
    sky = mix(sky,base+light,coverage*0.93);
    disc *= 1.0-0.98*coverage;
}

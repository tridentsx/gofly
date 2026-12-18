#include "field_noise.glsl"

// Three octaves of value noise, roughly -0.5 to 0.5.
float fieldFbm(vec2 p) {
    return .55*fieldNoise(p)+.3*fieldNoise(p*2.03+vec2(3.1,-1.7))+.15*fieldNoise(p*4.07+vec2(-2.3,5.9));
}

// Continuous world-space detail. The opaque pass has no transparency, so
// vertex alpha identifies the terrain without adding texture descriptors.
void fieldSurface(inout vec3 albedo, inout vec3 n, inout float roughness,
                  vec3 p, vec3 up, float kind, float footprint) {
    if (kind<1.5) return;
    // Restrict small features to the distances at which they resolve.
    float fine=1.-smoothstep(.10,1.1,footprint);
    float nearField=1.-smoothstep(.012,.15,footprint);
    if (kind>5.5) {
        // Snow roller passes and granular tracks, or boards with longitudinal grain.
        if (kind<6.5) {
            float packed=fieldNoise(p.xz*vec2(2.4,.22));
            float ribs=fieldNoise(p.xz*vec2(57.,1.4));
            albedo*=.91+.22*packed+.28*ribs*nearField;
            roughness=.63+.13*packed;
        } else if (p.y<.32 && abs(p.z-11.)<1.3 && p.x<12.2) {
            vec2 wood=p.xz+vec2(.016*fieldNoise(p.xz*4.),0.);
            float grain=fieldNoise(wood*vec2(108.,2.1));
            float weather=fieldNoise(wood*vec2(8.,.73));
            albedo=mix(albedo,vec3(.18,.16,.13),.43+weather*.46);
            albedo*=.77+.53*grain*nearField+.28*weather;
            roughness=.78+.15*grain;
        }
        return;
    }
    // Oblique projection keeps steep faces detailed without stretching the
    // horizontal turf UVs over a cliff. Bedding planes dip across the valley.
    vec2 q=vec2(p.x*.78+p.z*.63,p.z*.78-p.x*.63);
    vec2 wall=vec2(q.x+.33*q.y,p.y+.23*q.x);
    float a=fieldNoise(q*.045);
    float b=fieldNoise(wall*.147+1.6*a);
    float c=fieldNoise(q*.48+vec2(b,-b)*.83);
    float d=fieldNoise(vec2(q.y,p.y-q.x*.43)*1.38+.6*c);
    float crag=.85*a+.61*b+.37*c+.24*d*fine;
    float ravine=fieldNoise(vec2(.059*q.y+.41*a,.013*p.y+.007*q.x));
    float slope=1.-clamp(up.y,0.,1.);
    float rise=p.y+24.*a+13.*b;
    bool winter=abs(kind-3.)<.4, lake=abs(kind-4.)<.4;
    float stone=smoothstep(.07,.32,slope+.29*crag);
    if (!winter) stone=max(stone,smoothstep(26.,68.,rise+.42*p.y+38.*slope));
    float snow=winter ? 1. : smoothstep(94.,128.,rise);
    snow*=1.-smoothstep(.065,.43,slope+(.37*crag+.14*d)*smoothstep(.018,.14,slope));
    float bed=fieldNoise(vec2(q.x*.16,(p.y+.21*p.x-.12*p.z)*.68+4.*a+1.4*b));
    float face=clamp(.86+.5*crag+.22*bed+.4*ravine,.35,1.3);
    // Rock reads as rock from bedding bands that follow height, dark water
    // streaks running down the faces and grain that only resolves up close,
    // not from blotches or a crack network.
    float wobble=7.*fieldNoise(q*.011)+2.5*b;
    float bands=fieldFbm(vec2(q.x*.008,(p.y+wobble)*.42));
    float layers=.5+.5*sin((p.y+wobble)*1.9+3.*bands);
    float streak=fieldFbm(vec2(q.x*.55+.3*q.y,p.y*.045));
    float stain=smoothstep(.02,.3,streak)*smoothstep(.15,.55,slope);
    float grain=fine>0. ? fieldNoise(vec2(q.x,p.y)*3.1)*fine : 0.;
    float tone=clamp(.52+.55*a+.45*bands+.12*layers+.3*grain,0.,1.);
    vec3 rock=mix(vec3(.058,.056,.057),vec3(.205,.188,.168),tone);
    rock=mix(rock,vec3(.045,.045,.05),.55*stain);
    rock*=.9+.2*ravine;
    vec3 meadow=albedo*(.88+.54*crag+.25*c+.16*fine*d);
    // Patches of dry ground and shaded gullies break up large uniform fields.
    meadow*=mix(vec3(.71,.89,.88),vec3(1.15,1.,.83),smoothstep(-.34,.36,a+.5*b));
    if (winter) meadow=mix(meadow,vec3(.105,.128,.063)*face,.72);
    if (lake) {
        // Conifer forest clothes the lower slopes up to a ragged tree line,
        // thinning on steep ground and in clearings.
        float clearing=fieldNoise(q*.035+3.7);
        float treeline=58.+22.*b+14.*a;
        float forest=smoothstep(2.5,9.,p.y)*(1.-smoothstep(treeline-10.,treeline+6.,p.y))
                    *(1.-smoothstep(.45,.75,slope))*smoothstep(-.18,.08,clearing);
        vec3 canopy=vec3(.03,.055,.032)*(.8+.5*d*fine+.35*c);
        meadow=mix(meadow,canopy,forest);
        stone*=1.-.85*forest;
        float strand=1.-smoothstep(.48,1.35,p.y+.26*b);
        // Dark patches of scrub and gravel along the far, shallow bank.
        float scrub=smoothstep(180.,220.,length(p.xz))*(1.-smoothstep(.5,8.,p.y));
        meadow*=1.-scrub*.38;
        float grit=fieldNoise(p.xz*13.)*nearField;
        float wet=1.-smoothstep(.02,.32,p.y+.045*c);
        vec3 sand=mix(vec3(.28,.217,.132),vec3(.078,.058,.043),wet);
        sand*=mix(vec3(1.),vec3(.26,.42,.24),scrub*smoothstep(-.44,.12,crag));
        meadow=mix(meadow,sand*(.86+.46*b+.35*d+.53*grit),strand);
        roughness=mix(roughness,.39,wet);
    }
    vec3 powder=vec3(.425,.54,.708)*(.9+.20*a+.13*b+.075*c);
    float flutes=fieldNoise(p.xz*vec2(1.75,.24)+a*3.);
    powder*=1.+.105*flutes*fine;
    albedo=mix(mix(meadow,rock,stone),powder,snow);
    roughness=mix(roughness,.79+.17*c,stone);
    roughness=mix(roughness,.88+.08*d,snow);
    vec3 facet=vec3(b+d*fine*.52,bed*.42,c+a*.6);
    n=normalize(n+facet*mix(.045,.3,stone)*(1.-snow*.86));
}

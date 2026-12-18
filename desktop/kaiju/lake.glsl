#include "field_noise.glsl"

// Kaiju supplies waves, wind ripples, the light list and specular glints.
// UVs carry the local skyline slope and bed elevation in metres.
vec3 lakeSurface(vec3 water, vec3 N, vec3 V, float fresnel, float crest) {
    vec3 ray=reflect(-V,N);
    float elevation=ray.y/max(.05,length(ray.xz));
    float ridge=fragTexCoords.x;
    // Vertical ripple deflection breaks the mirrored ridgeline into bands.
    vec2 waves=fragPos.xz;
    vec2 drift=vec2(time*.56,-time*.8);
    float riffle=fieldNoise(waves*vec2(3.,7.)+drift+crest*.84);
    float ripple=fieldNoise(waves*vec2(7.,17.)-drift+riffle*1.5);
    elevation+=(.063*riffle+.042*ripple)*(1.-smoothstep(7.,20.,length(waves)));
    float sky=smoothstep(ridge-.062,ridge+.05,elevation);
    float depth=max(0.,fragPos.y-fragTexCoords.y);
    float shallows=1.-smoothstep(0.,1.35,depth);
    vec3 bed=mix(vec3(.027,.143,.133),vec3(.26,.21,.121),exp(-depth*4.));
    vec3 body=mix(water*vec3(.85,.83,1.07),bed,shallows);
    vec3 air=mix(vec3(.34,.51,.69),vec3(.105,.255,.49),smoothstep(.12,.87,elevation));
    // The mirrored range: dark forest along the shore, grey rock above and
    // snow near the high summits, softened by the same haze as the real one.
    float t=clamp((elevation+.075*crest)/max(ridge,.02),0.,1.);
    vec3 hill=mix(vec3(.018,.05,.034),vec3(.15,.152,.165),smoothstep(.1,.42,t));
    hill=mix(hill,vec3(.42,.47,.55),smoothstep(.82,.98,t)*smoothstep(.1,.22,ridge));
    hill=mix(hill,air*.85,.3);
    vec3 reflected=mix(hill,air,sky);
    float f=clamp(.22+.65*fresnel,.22,.85);
    // Soft contact shade under the pier, aligned with lakeDock.
    vec2 edge=max(abs(waves-vec2(7.,11.))-vec2(5.,1.2),vec2(0.));
    float pier=smoothstep(0.,.78,length(edge));
    return mix(body,reflected,f)*(.88+.24*crest)*mix(.44,1.,pier);
}

// Apply only to the scene attachment. Keep the HUD at native resolution.
vec3 goflyEdges(vec3 center, vec2 uv) {
    vec2 stepUV = 1.0 / vec2(textureSize(textures[0], 0));
    vec2 lo = stepUV * 0.5, hi = 1.0 - lo;
    const vec3 luma = vec3(0.2126, 0.7152, 0.0722);
    vec3 left = textureLod(textures[0], clamp(uv - vec2(stepUV.x,0),lo,hi), 0).rgb;
    vec3 right = textureLod(textures[0], clamp(uv + vec2(stepUV.x,0),lo,hi), 0).rgb;
    vec3 above = textureLod(textures[0], clamp(uv - vec2(0,stepUV.y),lo,hi), 0).rgb;
    vec3 below = textureLod(textures[0], clamp(uv + vec2(0,stepUV.y),lo,hi), 0).rgb;
    vec4 levels = vec4(dot(left,luma),dot(right,luma),dot(above,luma),dot(below,luma));
    float mid = dot(center,luma);
    float peak = max(mid,max(max(levels.x,levels.y),max(levels.z,levels.w)));
    float floorLevel = min(mid,min(min(levels.x,levels.y),min(levels.z,levels.w)));
    float contrast = peak - floorLevel;
    if (contrast < max(0.04, peak * 0.14)) return center;

    // Sample along the edge tangent. Skip straight axis-aligned boundaries
    // and isolated thin features such as a distant wing.
    vec2 gradient = vec2(levels.y-levels.x, levels.w-levels.z);
    float diagonal = min(abs(gradient.x),abs(gradient.y)) / contrast;
    if (diagonal < 0.08) return center;
    vec2 tangent = normalize(vec2(-gradient.y,gradient.x))*stepUV;
    vec3 a = textureLod(textures[0],clamp(uv-0.7*tangent,lo,hi),0).rgb;
    vec3 b = textureLod(textures[0],clamp(uv+0.7*tangent,lo,hi),0).rgb;
    return mix(center,0.5*(a+b),0.68*smoothstep(0.08,0.65,diagonal));
}

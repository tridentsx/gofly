#!/bin/sh
# Compile a local variant of the pinned scene pass, keeping upstream files intact.
set -eu
cd "$(dirname "$0")/.."
src=$(./desktop/engine-dir.sh)/editor/editor_embedded_content/editor_content/renderer/src
compiler=${GLSLANG_VALIDATOR:-glslangValidator}
if ! command -v "$compiler" >/dev/null 2>&1; then
    compiler="$HOME/.local/glslang/bin/glslangValidator"
fi
if [ ! -x "$compiler" ] && ! command -v "$compiler" >/dev/null 2>&1; then
    echo "Set GLSLANG_VALIDATOR to glslangValidator, or omit -aa." >&2
    exit 1
fi
tmp=$(mktemp -d bin/aa.XXXXXXXX)
trap 'rm -rf "$tmp"' EXIT
mode=${1:-aa}
case "$mode" in
    aa|clouds|aa-clouds) ;;
    *) exit 2 ;;
esac
case "$mode" in
    *clouds)
        awk '
        /vec3 atmosphereScene\(/ {print "#include \"clouds.glsl\""}
        {print}
        /vec3 disc = sceneSunRadiance.rgb/ {
            print "ridgeWeather(scene,sky,disc,hit,position.xyz,eye,ray,mu);"
            inserted++
        }
        END {if(inserted!=1) exit 1}
        ' "$src/atmosphere.glsl" > "$tmp/atmosphere.glsl"
        ;;
esac
# GoFly never sets the editor selection flag. Drop the 5x5 outline scan
# but keep the centre G-buffer sample for sky, shadows and compositing.
awk -v mode="$mode" '
NR==1 {print; print "#extension GL_GOOGLE_include_directive : require"; next}
/uint centerKey = selectionKey\(gBufferFlags\(centerPos\)\);/ {skip=1; outlines++}
skip && /innerCoverage\);/ {print "float outlineAlpha = 0.0;"; skip=0; ends++; next}
skip {next}
/^void main\(\)/ {if(mode!="clouds") print "#include \"edges.glsl\""; header++}
/vec4 sceneColor = texture/ {ready=1}
{print}
ready && /if \(fragColor.a > 1.5\) \{/ {if(mode!="clouds") print "sceneColor.rgb = goflyEdges(sceneColor.rgb, fragTexCoords);"; scene++}
END {if(header!=1 || scene!=1 || outlines!=1 || ends!=1 || skip) exit 1}
' "$src/combine.frag" > "$tmp/scene.frag"
"$compiler" -V -I"$src" -Idesktop/kaiju "$tmp/scene.frag" -o "$tmp/scene.spv"
mv "$tmp/scene.spv" "bin/gofly-$mode.spv"

# Solid field materials store roughness in the unused diffuse alpha channel.
awk '
NR==1 {print; print "#extension GL_GOOGLE_include_directive : require"; next}
/^void main\(\)/ {print "#include \"landscape.glsl\""}
/vec3 N = pbrNormal/ {
 print
 print "fieldSurface(albedo,N,roughness,fragPos,geometricNormal,fragColor.a,max(length(dpdx),length(dpdy)));"
 surface++; next
}
/float alpha = clamp\(baseSample.a \* fragColor.a,/ {
 print "float alpha = clamp(fragColor.a, 0.0, 1.0);"
 opaque++; next
}
/vec4 mrSample = textureGrad\(textures\[2\], fragTexCoords, duvdx, duvdy\);/ {
 print "vec4 mrSample = vec4(1.0, baseSample.a, 0.0, 1.0);"
 packed++; next
}
{print}
END {if(packed!=1 || opaque!=1 || surface!=1) exit 1}
' "$src/pbr.frag" > "$tmp/ground.frag"
"$compiler" -V -DKAIJU_OPAQUE -I"$src" -Idesktop/kaiju "$tmp/ground.frag" -o "$tmp/ground.spv"
mv "$tmp/ground.spv" bin/gofly-ground.spv

# Preserve the upstream ocean descriptors and lighting pass.
awk '
NR==1 {print; print "#extension GL_GOOGLE_include_directive : require"; next}
/^void main\(\)/ {print "#include \"lake.glsl\""}
/color = applyOceanBrushOverlay/ {
 print "color = lakeSurface(color,N,V,fresnel,crest);"
 inserted++
}
{print}
END {if(inserted!=1) exit 1}
' "$src/ocean.frag" > "$tmp/lake.frag"
"$compiler" -V -I"$src" -Idesktop/kaiju "$tmp/lake.frag" -o "$tmp/lake.spv"
mv "$tmp/lake.spv" bin/gofly-lake.spv

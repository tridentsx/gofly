-- Generate rows in Kaiju coordinates (+X east, +Z south), in 1/512 m units.
local params=kaiju.params()
local rows={}
-- Fold oblique rock bands into sharp divides. Warp their axes so they
-- meet at unequal angles and break into smaller spurs near the summits.
local function ridges(x,z)
 local u=x+36*math.sin(z*.014+x*.003)
 local v=z+27*math.cos(x*.018-z*.004)
 local spine=math.abs(math.sin(.019*u+.013*v))
 local spur=math.abs(math.sin(.038*v-.021*u+.75*math.sin(.028*u)))
 local crag=math.abs(math.sin(.074*u+.052*v+.9*math.sin(.049*v)))
 return 1-.52*spine-.31*spur-.17*crag
end
for j=params.first,params.last do
 local row={}
 for i=-96,96 do
  local x,z=i*10,j*10
  local r=math.sqrt(x*x+z*z)
  local a=math.atan(z,x)
  local t=math.max(0,math.min(1,(r-205)/480))
  local crest=64+25*math.sin(5*a+0.003*r)+14*math.cos(9*a-0.009*r)+9*math.sin(21*a)
  local detail=7*math.sin(x*.039+z*.024)+4*math.cos(z*.068-x*.05)+2*math.sin(z*.13+x*.11)
  local h=t*t*(3-2*t)*math.max(7,crest+detail)
  -- Preserve the airfield and the entire forest. Above the foothills
  -- carve saddles and raise the divides within the unsigned 16-bit range.
  if r>450 and h>20 then
   local weight=math.min(1,(r-450)/105)*math.min(1,(h-20)/35)
   local k=ridges(x,z)
   h=h+weight*((k-.38)*44-math.max(0,h-92)*.72)
  end
  row[#row+1]=math.floor(h*512+.5)
 end
 rows[#rows+1]=row
end
return rows

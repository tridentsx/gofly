# A short pull in a steady glide

Watch the gold interval in the [response plot](glide.png). The nose rises
while the model continues to lose height. At release the pitch is −3.05°
and the body angle of attack is +2.73°. The flight path is therefore about
5.78° below horizontal. Pitch alone cannot tell the pilot whether the
model is climbing.

## What balances in a glide?

At 12 m/s the [trim solver](../../internal/sim/trim.go) finds a descent
angle γ of 8.555°. Weight is 1.5 × 9.80665 = 14.71 N. Along the path,
weight supplies about 2.19 N (weight × sin γ) to balance drag. Normal to
the path, lift must supply about 14.55 N (weight × cos γ). Pitch moment
about the centre of gravity must also vanish.

For each trial angle the solver bisects elevator travel to cancel pitch
moment. It searches body angles from −4° to 10° in half-degree increments
to bracket the weight crossing on the rising wing curve, then bisects
again. In still air the force magnitude is independent of flight-path
direction at fixed angle of attack. Setting this magnitude equal to
weight and choosing γ = atan2(drag, lift) balances both components.
The two bisections each allow 40 halvings. Numerical targets of 1e−10 N·m
and 1e−8 N keep solver error small compared with the 1% acceptance limits.
A failed bracket means no solution was found in this search.

## Synthetic glider v1

[Glider.Loads](../../internal/sim/glider.go) computes local airspeed at
each surface including rotation about the CG. Drag opposes motion and
lift acts perpendicular to it. Below 1e−9 m/s the force is negligible and
its direction is skipped. Glider.Step recalculates forces at the midpoint.
Only forward and vertical motion and pitch are enabled.

- The brief supplies 1.5 kg, 0.30 m² and air density 1.2 kg/m³. A 0.20 m
  mean chord represents a rectangular 1.5 m span. A +2° wing incidence
  lets the wing generate lift at modest body angles.
- The wing force acts at station zero. A 0.06 m² tail (one fifth of the
  wing area) sits 0.70 m aft, giving a 3.5-chord lever arm. The default
  CG is 0.02 m forward. The ±0.05 m CG range explores a quarter chord
  either way without moving the surfaces.
- The [M03 wing](polar.md) and symmetric tail are treated as whole-surface
  fixtures with total drag. No extra induced drag is added. Tail CL goes
  from zero to ±0.9 at ±12°, easing to ±0.8 at ±22° to represent separation.
  CD rises from 0.02 through 0.09 to 0.25 to penalize high angles.
  Outside either table the flight stops. Fuselage drag uses an equivalent
  flat plate of 0.012 m² (4% of wing area) with unit CD at station zero.
- A positive elevator command reduces effective tail incidence by half
  the deflection, representing a partial-chord control. Travel is limited
  to ±20°. A pull should reduce upward tail force and pitch the nose up.
  If it pitches down, check the elevator sign and tail offset.
- Pitch inertia 0.18 kg·m² represents a radius of gyration near 0.35 m.
  Roll and yaw inertias of 0.12 and 0.24 kg·m² are unused placeholders.
  Inertia stays fixed during CG comparisons to isolate the lever-arm change.
- The 50 m start leaves room for the default ten-second trace. One second
  of trim precedes a small 3° half-second pull so the response after
  release is easy to see. No ground, wind, downwash or propulsion is modeled.

All geometry, coefficients and control choices are illustrative. The
response has no measured aircraft or pilot validation.

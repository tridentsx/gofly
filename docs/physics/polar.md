# Why lift can fall as the nose rises

A pilot pulling into a tight turn can reach a high angle of attack even
with plenty of speed. As airflow separates from more of the wing, lift
can fall while drag grows. In this stationary lab the relative flow is
horizontal, so wing incidence sets the angle of attack directly. In flight
the direction of travel through the air also matters.

## A synthetic stall

The [v1 polar](../../cmd/rcsim/sweep.go) is a teaching table of dimensionless
lift and drag coefficients against angle. The 4° row recreates the wind
tunnel example. The negative rows illustrate reversed lift, the positive
lift at 0° illustrates camber, and a deliberately visible peak at 12°
followed by falling CL and rising CD illustrates stall. These angles and
values were chosen for the exercise. No real stall angle is inferred.

At 10 m/s with 1.2 kg/m³ air and 0.30 m² of wing, the force scale is 18 N.
The 1.5 kg comparison mass weighs about 14.71 N.

| Synthetic v1 angle | CL | CD | Lift | Drag |
|---|---|---|---|---|
| 12° | 1.20 | 0.10 | 21.60 N | 1.80 N |
| 20° | 0.75 | 0.31 | 13.50 N | 5.58 N |

Doubling speed quadruples both rows' forces. The fractional loss of lift
between the rows stays the same because this table depends only on angle.
The weight line alone cannot diagnose a stall.

[Polar.Lookup](../../internal/aero/polar.go) uses radians and interpolates
linearly. At 6°, halfway between 4° and 8°, CL is (0.6 + 1.0) / 2 = 0.8.
Beyond −20° or 24° it holds the nearest endpoint and flags the fallback.
A jump at a knot suggests a lookup or unit error. Lift continuing to grow
above 12° at constant positive speed would contradict this fixture.

The speed and area sliders span teaching examples. There is no Reynolds
number, finite-wing or control-deflection correction here. At rest the
selected coefficients remain visible but both aerodynamic forces vanish.

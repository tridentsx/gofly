# What happens when you double airspeed?

A pilot on approach may notice that the wing needs a higher lift coefficient
to support the same weight as the model slows. At half the speed, the wing
needs four times the lift coefficient. A real wing can reach its lift limit
before that happens.

In [aero.Evaluate](../../internal/aero/tunnel.go), dynamic pressure is
`q = ½ ρ v²`. The factor ½ comes from kinetic energy per unit volume.
Air density ρ is in kg/m³ and airspeed v is in m/s. Doubling v multiplies
both copies of v by two, so q increases by 2 × 2 = 4.

Multiply q in pascals (N/m²) by wing area in m² to get a force scale in
newtons. Multiply that scale by the dimensionless lift or drag coefficient
to get each force. With density 1.2 kg/m³, area 0.30 m², CL 0.60 and CD 0.04
held fixed, the arithmetic is as follows.

| Airspeed | Pressure | Force scale | Lift | Drag |
|---|---|---|---|---|
| 10 m/s | 60 Pa | 18 N | 10.8 N | 0.72 N |
| 20 m/s | 240 Pa | 72 N | 43.2 N | 2.88 N |

At 10 m/s the lift falls short of a 1.5 kg model's weight of 14.709975 N
(1.5 kg × standard gravity of 9.80665 m/s²). With horizontal airflow,
wings level and no vertical thrust, it accelerates downward.

If doubling speed only doubles both forces, check for a missing speed
factor in q. The coefficients here are illustrative. Actual coefficients
change with flight conditions, and this calculation cannot predict a stall.

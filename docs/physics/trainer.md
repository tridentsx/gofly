# Flying the synthetic electric trainer

In a steady crosswind the pilot sees the aircraft drift even with wings
level. At 12 m/s north through air moving east at 3 m/s, groundspeed is
√(12² + 3²) = 12.369 m/s. After five seconds the aircraft is 15 m east
of the calm-air track. If the trim changes simply because that same
velocity was added to both aircraft and wind, check the wind subtraction
in [Trainer.Evaluate](../../internal/sim/trainer.go).

## What moves the aircraft

The [definition](../../internal/aircraft/trainer.json) extends the
[glider fixture](glide.md). All parameters are synthetic. No measured
or fitted aircraft data is available. All positions use metres from the
wing root quarter-chord, with x forward, y right and z down. Surface
origins are force centres, except the wing origin marks the strip root.
Span points right on both wings and tail, and down on the fin.

- The 1.5 m developed wing span and 0.2 m chord give 0.30 m². Each of 12
  equal strips covers 0.025 m². A modest 4° dihedral raises both tips and
  couples sideslip to roll. At each midpoint, remove spanwise motion from
  the local velocity including rotation about the CG. Drag opposes the
  result. Span crossed with motion gives positive lift. Both wings must
  lift upwards. Right stick reduces right lift and raises left lift.
- The 0.5 × 0.12 m tail preserves the glider's area. The symmetric fin
  uses the same polar on a 0.24 × 0.15 m vertical surface, half a span
  above the datum and 0.65 m aft for yaw leverage. Right rudder pushes
  the tail left. The glider's illustrative principal inertias are now
  active on all three axes. Fuselage drag acts at the datum.
- The wing and tail tables are effective whole-surface coefficients
  including drag. No extra induced drag is added. Strip loads approximate
  local variation. Stall progression and spins remain unvalidated. Wing
  angles outside −20° to 24° and tail or fin angles outside ±22° clamp.
- The hinge fraction measures distance from the leading edge divided by
  chord. Effective incidence changes by deflection times the square root
  of movable chord fraction, an illustrative gain. The rear quarter gives
  half effectiveness. The rudder uses 30% for more yaw authority. Travel
  limits of 18°, 20° and 25° give progressively more aileron, elevator
  and rudder travel. Full half-wing ailerons simplify this first model.

## Power and response

[Trainer.Step](../../internal/sim/trainer.go) holds normalized input for
each tick. Servos and motor approach their targets exponentially, covering
about 63% of the gap in 70 ms and 180 ms respectively. These example
time constants make motor response slower than surface motion. The solver
samples both at the midpoint and advances them once per accepted step.

The motor sits 0.28 m forward on the centreline for a nose-mounted
installation. The synthetic maximum static thrust of 12 N is about 82%
of weight. Multiply by motor fraction and by 1 − axial airspeed / 28 m/s,
bounded to [0,1]. The illustrative cutoff gives thrust reserve at 12 m/s.
Optional propwash adds up to 6 m/s forward local airspeed at both tail
surfaces, scaled by the square root of thrust fraction. This half-cruise
increment illustrates increased control authority. No swirl or motor
reaction torque is modeled.

[LevelTrim](../../internal/sim/powered.go) balances forward and vertical
forces and pitching moment using pitch, elevator and throttle. The
symmetric model has no lateral trim inputs. The initial guess rounds
the glider's cruise attitude and elevator and assumes 30% throttle.
The solver uses 1e−6 perturbations, rejects near-singular determinants
below 1e−12 and allows 25 iterations. It stays within the glider's
−4° to 10° pitch range and actuator limits. Residual limits of 1e−7 N
and 1e−8 N·m keep drift small over the five-second check.

The scripted commands use a cosine envelope with two roll and yaw
cycles and one pitch cycle. Amplitudes of 8%, 6% and 5% of travel and a
6 percentage point throttle bump exercise all axes near trim. Compare
the same physical times across tick rates. The largest position and
orientation discrepancies are recorded in [progress](../progress.md).

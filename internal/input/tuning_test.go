package input

import (
	"math"
	"testing"
)

func TestTuningDefaultIsIdentity(t *testing.T) {
	d := DefaultTuning()
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, u := range []Command{{}, {1, -1, .5, 1}, {-.3, .7, -1, .2}} {
		if got := d.Apply(u); got != u {
			t.Fatal(u, got)
		}
	}
	if (Tuning{}).Validate() == nil {
		t.Fatal("zero rates accepted")
	}
}

func TestTuningShaping(t *testing.T) {
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	tu := DefaultTuning()
	tu.Trim = [3]float64{.1, -.05, 0}
	tu.Rate[0] = .5
	tu.Expo[1] = .5
	u := tu.Apply(Command{Roll: 1, Pitch: .5})
	if !near(u.Roll, .6) || !near(u.Pitch, .5*.5+.5*.125-.05) {
		t.Fatal(u)
	}
	if u = tu.Apply(Command{}); !near(u.Roll, .1) || !near(u.Pitch, -.05) {
		t.Fatal("trim lost at center", u)
	}
	if u = tu.Apply(Command{Pitch: 1}); !near(u.Pitch, .95) {
		t.Fatal("expo changed endpoint", u)
	}
	tu.Trim[0] = .25
	if u = tu.Apply(Command{Roll: 1}); u.Roll > 1 {
		t.Fatal("output not clamped", u)
	}
}

func TestTuningMixes(t *testing.T) {
	for _, c := range []struct {
		mix  Mix
		in   Command
		want Command
	}{
		{MixAileronRudder, Command{Roll: .8}, Command{Roll: .8, Yaw: .4}},
		{MixRudderAileron, Command{Yaw: -.6}, Command{Roll: -.3, Yaw: -.6}},
		{MixThrottleElevator, Command{Throttle: 1}, Command{Pitch: .5, Throttle: 1}},
	} {
		tu := DefaultTuning()
		tu.Mix, tu.Amount = c.mix, .5
		if err := tu.Validate(); err != nil {
			t.Fatal(err)
		}
		if got := tu.Apply(c.in); got != c.want {
			t.Fatal(MixNames[c.mix], got)
		}
	}
	bad := DefaultTuning()
	bad.Mix = MixCount
	if bad.Validate() == nil {
		t.Fatal("unknown mix accepted")
	}
}

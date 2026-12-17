package input

import "testing"

func TestProfile(t *testing.T) {
	var p Profile
	for i := range p {
		a, b := make([]int, 4), make([]int, 4)
		a[i], b[i] = -20000, 30000
		c, err := Discover(make([]int, 4), a, b, i == 3)
		if err != nil || !c.Reverse || c.Axis != i {
			t.Fatal(c, err)
		}
		p[i] = c
	}
	v, err := p.Read([]int{-32768, 32767, 400, 30000})
	if err != nil || v != (Command{1, -1, 0, 0}) {
		t.Fatal(v, err)
	}
	v, err = p.Read([]int{0, 0, 0, -20000})
	if err != nil || v.Throttle != 1 {
		t.Fatal(v, err)
	}
	if _, err = p.Read(nil); err == nil {
		t.Fatal("accepted missing axes")
	}
	p[1] = p[0]
	if p.Validate(4) == nil {
		t.Fatal("accepted duplicate")
	}
}
func TestDisconnect(t *testing.T) {
	var g Gate
	if g.Allow(false, true, 0) || g.Allow(true, false, 0) || g.Allow(true, true, .6) || !g.Allow(true, true, .01) {
		t.Fatal("unsafe resume")
	}
}

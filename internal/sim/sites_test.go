package sim

import (
	"example.com/rcsim/internal/field"
	"testing"
)

func TestFloatLoads(t *testing.T) {
	g := GrassGear()
	g.Site = field.Lake
	f := Flight{State: g.RunwayState()}
	if g.Contact(f).Supported() {
		t.Fatal("dry floats")
	}
	f.Position.Z += .03
	a := g.Contact(f)
	if !a.Supported() || a.Crashed || a.Loads.Force.Z >= 0 || a.Loads.Moment.Length() > 1e-8 {
		t.Fatal(a)
	}
	f.Velocity = Vec{X: 8, Y: 1}
	b := g.Contact(f)
	if b.Loads.Force.Z >= a.Loads.Force.Z || b.Loads.Force.X >= 0 || b.Loads.Force.Y >= 0 {
		t.Fatal(b)
	}
	f.Velocity.Z = 4
	if !g.Contact(f).Crashed {
		t.Fatal("hard impact")
	}
	f.State = g.RunwayState()
	f.Position.Y = 22
	if g.hitScenery(f.State) {
		t.Fatal("water start")
	}
	f.Position.Y = 1
	if !g.hitScenery(f.State) {
		t.Fatal("shore")
	}
}

// Package aircraft decodes the synthetic trainer fixture into SI units.
package aircraft

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
)

//go:embed trainer.json
var fixture []byte

type Triple [3]float64

func (v *Triple) UnmarshalJSON(data []byte) error {
	var a []*float64
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	if len(a) != 3 || a[0] == nil || a[1] == nil || a[2] == nil {
		return errors.New("expected three numbers")
	}
	for i, x := range a {
		v[i] = *x
	}
	return nil
}

type Surface struct {
	Origin    Triple  `json:"origin_m"`
	Span      float64 `json:"span_m"`
	Chord     float64 `json:"chord_m"`
	Incidence float64 `json:"incidence_deg"`
	Dihedral  float64 `json:"dihedral_deg"`
	Polar     string  `json:"polar"`
	Hinge     float64 `json:"hinge_fraction"`
	Limit     float64 `json:"limit_deg"`
}

// Installation records pilot-reported hardware independently of the thrust curve.
type Installation struct {
	IdleRPM  float64 `json:"idle_rpm"`
	RatedRPM float64 `json:"rated_rpm"`
	Inertia  float64 `json:"rotor_inertia_kg_m2"`
	Engine   string  `json:"engine"`
	Diameter float64 `json:"prop_diameter_m"`
	Pitch    float64 `json:"prop_pitch_m"`
}

type Motor struct {
	Installation Installation `json:"installation"`
	Origin       Triple       `json:"origin_m"`
	Axis         Triple       `json:"axis"`
	Static       float64      `json:"static_n"`
	Cutoff       float64      `json:"cutoff_m_s"`
	Tau          float64      `json:"tau_s"`
	Wash         float64      `json:"wash_m_s"`
}
type Model struct {
	Washout     float64 `json:"washout_deg"`
	AileronDown float64 `json:"aileron_down_ratio"`
	Version     int     `json:"version"`
	Source      string  `json:"source"`
	Datum       string  `json:"datum"`
	Mass        float64 `json:"mass_kg"`
	Inertia     Triple  `json:"inertia_kg_m2"`
	CG          Triple  `json:"cg_m"`
	Wing        Surface `json:"wing"`
	Tail        Surface `json:"tail"`
	Fin         Surface `json:"fin"`
	DragArea    float64 `json:"drag_area_m2"`
	ServoTau    float64 `json:"servo_tau_s"`
	Motor       Motor   `json:"motor"`
}

func Default() (Model, error) { return Decode(bytes.NewReader(fixture)) }

// Decode each required key exactly once. encoding/json otherwise accepts
// duplicates, case variants and missing fields without an error.
func object(d *json.Decoder, dst reflect.Value) error {
	tok, err := d.Token()
	if err != nil {
		return err
	}
	if tok != json.Delim('{') {
		return errors.New("expected aircraft object")
	}
	fields := map[string]reflect.Value{}
	for i := 0; i < dst.NumField(); i++ {
		fields[dst.Type().Field(i).Tag.Get("json")] = dst.Field(i)
	}
	for d.More() {
		key, err := d.Token()
		if err != nil {
			return err
		}
		name, ok := key.(string)
		field := fields[name]
		if !ok || !field.IsValid() {
			return fmt.Errorf("unknown or repeated field %v", key)
		}
		delete(fields, name)
		if field.Kind() == reflect.Struct {
			err = object(d, field)
		} else {
			var raw json.RawMessage
			if err = d.Decode(&raw); err == nil {
				if string(raw) == "null" {
					return fmt.Errorf("null %s", name)
				}
				err = json.Unmarshal(raw, field.Addr().Interface())
			}
		}
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	if _, err := d.Token(); err != nil {
		return err
	}
	if dst.Type() == reflect.TypeOf(Model{}) {
		delete(fields, "washout_deg")
		delete(fields, "aileron_down_ratio")
	}
	if dst.Type() == reflect.TypeOf(Motor{}) {
		delete(fields, "installation")
	}
	if dst.Type() == reflect.TypeOf(Installation{}) {
		p := dst.Interface().(Installation)
		delete(fields, "idle_rpm")
		delete(fields, "rated_rpm")
		delete(fields, "rotor_inertia_kg_m2")
		if (p.RatedRPM != 0 || p.IdleRPM != 0 || p.Inertia != 0) && (p.IdleRPM <= 0 || p.RatedRPM <= p.IdleRPM || p.Inertia <= 0) {
			return errors.New("invalid engine speeds or rotating inertia")
		}
		if p.Engine == "" || p.Diameter <= 0 || p.Pitch <= 0 {
			return errors.New("invalid engine or propeller dimensions")
		}
	}
	for name := range fields {
		return fmt.Errorf("missing %s", name)
	}
	return nil
}

// Decode converts angular fields from degrees to radians once.
func Decode(r io.Reader) (Model, error) {
	d := json.NewDecoder(r)

	m := Model{AileronDown: 1}
	if err := object(d, reflect.ValueOf(&m).Elem()); err != nil {
		return Model{}, err
	}
	if d.Decode(new(any)) != io.EOF {
		return Model{}, errors.New("trailing aircraft data")
	}
	if m.Version != 1 || (m.Source != "synthetic-v1" && m.Source != "pt60-experimental-v1" && m.Source != "swift-v1" && m.Source != "meadow-v1" && m.Source != "cessna172-rc-v1" && m.Source != "cub-rc-v1") || m.Datum != "wing-root-quarter-chord" {
		return Model{}, errors.New("unsupported aircraft version, source or datum")
	}
	if m.Washout < 0 || m.Washout > 10 || m.AileronDown <= 0 || m.AileronDown > 1 {
		return Model{}, errors.New("invalid washout or aileron differential")
	}
	m.Washout *= math.Pi / 180
	if m.Mass <= 0 || m.DragArea <= 0 || m.ServoTau <= 0 || m.Inertia[0] <= 0 || m.Inertia[1] <= 0 || m.Inertia[2] <= 0 {
		return Model{}, errors.New("invalid mass, inertia, drag area or servo time")
	}
	for _, s := range []*Surface{&m.Wing, &m.Tail, &m.Fin} {
		if s.Span <= 0 || s.Chord <= 0 || s.Hinge <= 0 || s.Hinge >= 1 || s.Limit <= 0 || s.Limit > 90 || math.Abs(s.Incidence) > 45 || math.Abs(s.Dihedral) >= 90 {
			return Model{}, errors.New("invalid surface geometry or travel")
		}
		want := "symmetric-v1"
		if s == &m.Wing {
			want = "wing-v1"
		} else if s.Dihedral != 0 {
			return Model{}, errors.New("only wing dihedral supported")
		}
		if s.Polar != want {
			return Model{}, fmt.Errorf("unsupported polar %q", s.Polar)
		}
		s.Incidence *= math.Pi / 180
		s.Dihedral *= math.Pi / 180
		s.Limit *= math.Pi / 180
	}
	p := m.Motor
	a := p.Axis
	if p.Static <= 0 || p.Cutoff <= 0 || p.Tau <= 0 || p.Wash < 0 || math.Abs(a[0]*a[0]+a[1]*a[1]+a[2]*a[2]-1) > 1e-9 {
		return Model{}, errors.New("invalid motor or non-unit axis")
	}
	return m, nil
}

// FixtureHash identifies the exact embedded aircraft definition used in replay.
func FixtureHash() [32]byte { return sha256.Sum256(fixture) }

//go:embed pt60.json
var pt60 []byte

// PT60 combines kit specifications and pilot recollections. See docs/validation/pt60.md.
func PT60() (Model, error) { return Decode(bytes.NewReader(pt60)) }
func PT60Hash() [32]byte   { return sha256.Sum256(pt60) }

//go:embed swift.json
var swift []byte

//go:embed cessna.json
var cessna []byte

//go:embed cub.json
var cub []byte

//go:embed meadow.json
var meadow []byte

// Profile pairs the flight model with its exact replay identity.
func Profile(id string) (Model, [32]byte, error) {
	var data []byte
	switch id {
	case "trainer":
		data = fixture
	case "pt60":
		data = pt60
	case "swift":
		data = swift
	case "cessna":
		data = cessna
	case "cub":
		data = cub
	case "meadow":
		data = meadow
	default:
		return Model{}, [32]byte{}, fmt.Errorf("unknown aircraft %q", id)
	}
	m, err := Decode(bytes.NewReader(data))
	return m, sha256.Sum256(data), err
}

package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"io"
	"math"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestLabSweep(t *testing.T) {
	h := labHandler()
	for _, url := range []string{"/", "/api/sweep?angle=NaN", "/api/sweep?mass=0", "/api/sweep?axis=x", "/api/sweep?speed=no", "/api/sweep?area=-1"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", url, nil))
		if url == "/" {
			if w.Code != 200 || !strings.Contains(w.Body.String(), "Run stall demo") {
				t.Fatal("missing lab")
			}
		} else if w.Code != 400 {
			t.Errorf("accepted %s", url)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/sweep?axis=speed&angle=6&speed=20&area=0.4&mass=2", nil))
	var e experiment
	if err := json.Unmarshal(w.Body.Bytes(), &e); err != nil {
		t.Fatal(err)
	}
	if len(e.Curve) != 41 || e.Curve[0].Lift != 0 || e.Curve[0].Drag != 0 || e.Current != e.Curve[20] || math.Abs(e.Current.Lift-76.8) > 1e-9 || e.Current.Weight != 19.6133 {
		t.Fatal(e.Current)
	}
	var out bytes.Buffer
	err := run(strings.Fields("sweep -axis speed -angle 6 -area 0.4 -mass 2"), &out, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&out).ReadAll()
	if err != nil || len(rows) != 42 {
		t.Fatal(err)
	}
	for i, p := range e.Curve {
		for j, want := range []float64{p.Angle, p.Speed, p.CL, p.CD, p.Pressure, p.Lift, p.Drag, p.Weight} {
			got, err := strconv.ParseFloat(rows[i+1][j+1], 64)
			if err != nil || got != want {
				t.Fatalf("row %d column %d", i, j)
			}
		}
	}
}

func TestStallAndFallback(t *testing.T) {
	e, err := calculate(defaults())
	if err != nil {
		t.Fatal(err)
	}
	peak := e.Curve[32]
	if peak.Angle != 12 || math.Abs(peak.Lift-21.6) > 1e-9 {
		t.Fatal(peak)
	}
	for _, p := range e.Curve {
		if p.Speed != 10 || p.Clamped || p.Angle != 12 && p.Lift >= peak.Lift {
			t.Fatal(p)
		}
	}
	var diag bytes.Buffer
	if err := run(strings.Fields("sweep -axis speed -angle 30"), io.Discard, &diag); err != nil || !strings.Contains(diag.String(), "warning") {
		t.Fatal(err, diag.String())
	}
}

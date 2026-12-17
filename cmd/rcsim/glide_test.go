package main

import (
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"io"
	"strings"
	"testing"
)

func TestGlideOutputs(t *testing.T) {
	var out bytes.Buffer
	if err := glide([]string{"-csv"}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&out).ReadAll()
	if err != nil || len(rows) != 2502 {
		t.Fatal(len(rows), err)
	}
	for i, row := range rows[1:] {
		want := "0"
		if i >= 250 && i < 375 {
			want = "3"
		}
		if row[1] != want {
			t.Fatal(i, row)
		}
	}
	out.Reset()
	if err := glide([]string{"-svg"}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	var fig struct {
		Panels []struct {
			Line string `xml:"polyline"`
		} `xml:"g"`
	}
	if err := xml.Unmarshal(out.Bytes(), &fig); err != nil || len(fig.Panels) != 4 || strings.Count(out.String(), "<polyline") != 4 {
		t.Fatal("invalid plot", err)
	}
	out.Reset()
	if err := glide([]string{"-speed", "2"}, &out, io.Discard); err == nil || out.Len() != 0 {
		t.Fatal("expected failed trim")
	}
	if err := glide([]string{"-trim"}, &out, io.Discard); err != nil || !strings.Contains(out.String(), "Residuals") {
		t.Fatal(err)
	}
}

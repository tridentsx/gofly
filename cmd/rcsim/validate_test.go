package main

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func TestValidationTraces(t *testing.T) {
	for _, profile := range []string{"pt60", "baseline"} {
		args := []string{"validate", "-trace"}
		if profile == "baseline" {
			args = append(args, "-baseline")
		}
		var out bytes.Buffer
		if err := run(args, &out, io.Discard); err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile("../../docs/validation/" + profile + ".csv")
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(out.Bytes(), want) {
			t.Errorf("%s trace changed, review the flight comparison", profile)
		}
	}
}

package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"time"
)

//go:embed web/index.html
var page []byte

func labHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	mux.HandleFunc("GET /api/sweep", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		s := defaults()
		if q.Has("axis") {
			s.Axis = q.Get("axis")
		}
		for name, dst := range map[string]*float64{"angle": &s.Angle, "speed": &s.Speed, "area": &s.Area, "mass": &s.Mass} {
			if q.Has(name) {
				v, err := strconv.ParseFloat(q.Get(name), 64)
				if err != nil {
					http.Error(w, "invalid "+name, 400)
					return
				}
				*dst = v
			}
		}
		e, err := calculate(s)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(e)
	})
	return mux
}

func lab(args []string, out, diag io.Writer) error {
	f := flag.NewFlagSet("lab", flag.ContinueOnError)
	f.SetOutput(diag)
	port := f.Int("port", 8080, "loopback port (0 selects a free port)")
	if err := f.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if f.NArg() != 0 {
		return errors.New("usage: rcsim lab [-port number]")
	}
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Open http://%s/  (Ctrl+C to stop)\n", l.Addr())
	server := http.Server{Handler: labHandler(), ReadHeaderTimeout: 5 * time.Second}
	return server.Serve(l)
}

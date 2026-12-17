package main

import (
	"encoding/json"
	"io"
	"math"
	"sync"
	"time"

	"example.com/rcsim/internal/input"
)

// Preserve brief disconnects even if the device returns between frames.
type receiver struct {
	mu   sync.Mutex
	last input.Sample
	lost bool
}

func (r *receiver) publish(s input.Sample) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !s.Connected || s.UnixMillis-r.last.UnixMillis > 200 {
		r.lost = true
	}
	r.last = s
}
func (r *receiver) read(src io.Reader) {
	d := json.NewDecoder(src)
	defer r.publish(input.Sample{})
	for {
		var s input.Sample
		if d.Decode(&s) != nil {
			return
		}
		r.publish(s)
	}
}
func (r *receiver) poll(now time.Time) (input.Command, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	age := now.UnixMilli() - r.last.UnixMillis
	ready := r.last.Connected && !r.lost && age >= 0 && age <= 200
	r.lost = false
	u := r.last.Command
	if !ready || !(math.Abs(u.Roll) <= 1 && math.Abs(u.Pitch) <= 1 && math.Abs(u.Yaw) <= 1 && u.Throttle >= 0 && u.Throttle <= 1) {
		return input.Command{}, false
	}
	return u, true
}

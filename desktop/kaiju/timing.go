package main

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"kaijuengine.com/rendering"
)

// Wall-clock intervals between updates include engine waits. They cannot
// measure when a compositor actually scans a frame out to the display.
type timing struct {
	temporalRequested     bool
	view                  *rendering.RenderView
	gpu                   *rendering.GPUDevice
	profile               bool
	passes                map[string][]time.Duration
	counts                [4]uint64
	profiles, full, pages int
	sequence              uint64
	gpuTimes, recordTimes []time.Duration
	last                  time.Time
	samples               []time.Duration
	elapsed               time.Duration
	flight                func() string // optional simulation line for each report
}

func (t *timing) record(now time.Time, out io.Writer) {
	if t.gpu != nil {
		t.observe(t.gpu.GPUTiming())
	}
	previous := t.last
	t.last = now
	if previous.IsZero() {
		return
	}
	dt := now.Sub(previous)
	t.samples = append(t.samples, dt)
	t.elapsed += dt
	if t.elapsed < 5*time.Second {
		return
	}
	slices.Sort(t.samples)
	n := len(t.samples)
	ms := func(p int) float64 { return float64(t.samples[(n*p-1)/100]) / float64(time.Millisecond) }
	fmt.Fprintf(out, "Kaiju updates: %.1f/s | median %.2f ms | p95 %.2f ms | p99 %.2f ms | max %.2f ms\n", float64(n)/t.elapsed.Seconds(), ms(50), ms(95), ms(99), ms(100))
	if t.flight != nil {
		fmt.Fprintln(out, t.flight())
	}
	if t.gpu != nil {
		t.reportGPU(out)
		if t.view != nil {
			s := t.view.GeometryStats().Static
			fmt.Fprintf(out, "Kaiju static geometry (latest) | %d range draws | %d triangles culled by ranges | %d selected | %d masked instances\n", s.Subranges, s.ClippedTriangles, s.Triangles, s.MaskedInstances)
		}
	}
	t.elapsed = 0
	t.samples = t.samples[:0]
}

// Vulkan publishes completed frames asynchronously. Ignore repeated reads
// and never stall the render thread to wait for a timestamp.
func (t *timing) observe(f rendering.GPUFrameTiming) {
	if !f.Supported || f.Sequence <= t.sequence || f.Duration <= 0 || f.Dropped > 0 {
		return
	}
	t.sequence = f.Sequence
	if t.passes == nil {
		t.passes = make(map[string][]time.Duration)
	}
	// Repeated scopes can overlap. Keep the longest occurrence per frame.
	for i, p := range f.Passes[:f.Count] {
		seen := false
		for _, prev := range f.Passes[:i] {
			if prev.Name == p.Name {
				seen = true
				break
			}
		}
		values := t.passes[p.Name]
		if seen {
			values[len(values)-1] = max(values[len(values)-1], p.Duration)
		} else {
			t.passes[p.Name] = append(values, p.Duration)
		}
	}
	t.full += f.FullCascades
	t.pages += f.ShadowPagesUpdated
	if s := f.Statistics; t.profile && s.Supported && s.Dropped == 0 && s.Queries > 0 {
		t.profiles++
		t.counts[0] += s.EarlySolid.Fragment + s.LateSolid.Fragment
		t.counts[1] += s.EarlyMasked.Fragment + s.LateMasked.Fragment
		t.counts[2] += s.ShadowSolid.Fragment
		t.counts[3] += s.ShadowMasked.Fragment
	}
	t.gpuTimes = append(t.gpuTimes, f.Duration)
	t.recordTimes = append(t.recordTimes, f.CPU.Record)
}
func (t *timing) reportGPU(out io.Writer) {
	n := len(t.gpuTimes)
	if n == 0 {
		fmt.Fprintln(out, "Vulkan timing unavailable for this interval")
		return
	}
	slices.Sort(t.gpuTimes)
	slices.Sort(t.recordTimes)
	ms := func(v time.Duration) float64 { return float64(v) / float64(time.Millisecond) }
	fmt.Fprintf(out, "GPU passes: median %.2f ms | p95 %.2f ms | CPU render recording median %.2f ms | %d frames\n", ms(t.gpuTimes[(n-1)/2]), ms(t.gpuTimes[(95*n-1)/100]), ms(t.recordTimes[(n-1)/2]), n)
	type scope struct {
		name        string
		median, p95 time.Duration
	}
	if t.temporalRequested {
		v := t.passes["temporal"]
		fmt.Fprintf(out, "TAA pass | %d/%d timed frames", len(v), n)
		if len(v) > 0 {
			slices.Sort(v)
			fmt.Fprintf(out, " | median %.2f ms | p95 %.2f ms", ms(v[(len(v)-1)/2]), ms(v[(95*len(v)-1)/100]))
		}
		fmt.Fprintln(out)
		t.passes["temporal"] = v[:0]
	}
	var scopes []scope
	for name, v := range t.passes {
		if len(v) == 0 {
			continue
		}
		slices.Sort(v)
		scopes = append(scopes, scope{name, v[(len(v)-1)/2], v[(95*len(v)-1)/100]})
		t.passes[name] = v[:0]
	}
	slices.SortFunc(scopes, func(a, b scope) int {
		if a.p95 == b.p95 {
			return strings.Compare(a.name, b.name)
		}
		return cmp.Compare(b.p95, a.p95)
	})
	if len(scopes) > 0 {
		fmt.Fprint(out, "GPU median/p95 ms")
		for _, s := range scopes[:min(5, len(scopes))] {
			fmt.Fprintf(out, " | %s %.2f/%.2f", s.name, ms(s.median), ms(s.p95))
		}
		fmt.Fprintln(out)
	}
	over, _ := slices.BinarySearch(t.gpuTimes, time.Second/60+1)
	fmt.Fprintf(out, "GPU over 16.67 ms %.1f%% | shadow cascades redrawn/frame %.2f | pages updated/frame %.2f\n", 100*float64(n-over)/float64(n), float64(t.full)/float64(n), float64(t.pages)/float64(n))
	if t.profile {
		if t.profiles == 0 {
			fmt.Fprintln(out, "Vulkan pipeline counters unavailable for this interval")
		} else {
			scale := 1e-6 / float64(t.profiles)
			fmt.Fprintf(out, "Fragment shader calls (million/frame) | solid %.2f | masked %.2f | shadow solid %.2f | shadow masked %.2f | samples %d\n", float64(t.counts[0])*scale, float64(t.counts[1])*scale, float64(t.counts[2])*scale, float64(t.counts[3])*scale, t.profiles)
		}
	}
	t.full, t.pages, t.profiles, t.counts = 0, 0, 0, [4]uint64{}
	t.gpuTimes = t.gpuTimes[:0]
	t.recordTimes = t.recordTimes[:0]
}

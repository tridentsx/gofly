package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"kaijuengine.com/rendering"
)

func TestVulkanIntervals(t *testing.T) {
	var stats timing
	var out bytes.Buffer
	stats.reportGPU(&out)
	if !strings.Contains(out.String(), "unavailable") {
		t.Fatal(out.String())
	}
	for i := 1; i <= 20; i++ {
		f := rendering.GPUFrameTiming{Supported: true, Sequence: uint64(i), Duration: time.Duration(21-i) * time.Millisecond}
		f.CPU.Record = 2 * time.Millisecond
		stats.observe(f)
		stats.observe(f)
		f.Dropped = 1
		f.Sequence++
		stats.observe(f)
	}
	stats.reportGPU(&out)
	if !strings.Contains(out.String(), "median 10.00 ms | p95 19.00 ms | CPU render recording median 2.00 ms | 20 frames") || len(stats.gpuTimes) != 0 {
		t.Fatal(out.String())
	}
}

func TestPassProfile(t *testing.T) {
	stats := timing{profile: true}
	f := rendering.GPUFrameTiming{Supported: true, Sequence: 1, Duration: 17 * time.Millisecond, Count: 3, FullCascades: 2}
	f.Passes[0] = rendering.GPUPassTiming{Name: "opaque", Duration: time.Millisecond}
	f.Passes[1] = rendering.GPUPassTiming{Name: "shadow", Duration: 2 * time.Millisecond}
	f.Passes[2] = rendering.GPUPassTiming{Name: "opaque", Duration: 3 * time.Millisecond}
	f.Statistics.Supported = true
	f.Statistics.Queries = 2
	f.Statistics.EarlyMasked.Fragment = 1000000
	f.Statistics.LateMasked.Fragment = 500000
	stats.observe(f)
	stats.observe(f)
	f.Sequence++
	f.Duration = 15 * time.Millisecond
	f.Count = 0
	f.Statistics.Dropped = 1
	stats.observe(f)
	var out bytes.Buffer
	stats.reportGPU(&out)
	for _, want := range []string{"opaque 3.00/3.00 | shadow 2.00/2.00", "50.0%", "masked 1.50", "| samples 1"} {
		if !strings.Contains(out.String(), want) {
			t.Fatal(out.String())
		}
	}
	out.Reset()
	f.Sequence++
	stats.observe(f)
	stats.reportGPU(&out)
	if strings.Contains(out.String(), "opaque") || !strings.Contains(out.String(), "counters unavailable") {
		t.Fatal(out.String())
	}
}

func TestTemporalCoverage(t *testing.T) {
	stats := timing{temporalRequested: true}
	f := rendering.GPUFrameTiming{Supported: true, Sequence: 1, Duration: 15 * time.Millisecond, Count: 7}
	for i, name := range []string{"opaque", "opaque-early", "shadow", "combine", "terrain", "temporal", "temporal"} {
		f.Passes[i] = rendering.GPUPassTiming{Name: name, Duration: time.Duration(8-i) * time.Millisecond}
	}
	stats.observe(f)
	stats.observe(f)
	f.Sequence++
	f.Count = 5
	stats.observe(f)
	var out bytes.Buffer
	stats.reportGPU(&out)
	if !strings.Contains(out.String(), "TAA pass | 1/2 timed frames | median 3.00 ms | p95 3.00 ms") {
		t.Fatal(out.String())
	}
	out.Reset()
	f.Sequence++
	stats.observe(f)
	stats.reportGPU(&out)
	if !strings.Contains(out.String(), "TAA pass | 0/1 timed frames") {
		t.Fatal(out.String())
	}
}

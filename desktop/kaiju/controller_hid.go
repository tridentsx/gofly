package main

import (
	"math"
	"slices"
)

// HID helpers used by the macOS backend, kept untagged so they are tested everywhere.

// hidAxis is one analog input element and its logical range.
type hidAxis struct {
	element  uintptr // IOHIDElementRef on macOS
	page     uint32
	usage    uint32
	min, max int64
}

// scaleHID maps a logical value onto the -32768..32767 range WinMM and Linux use.
func scaleHID(v, lo, hi int64) int {
	if hi <= lo {
		return 0
	}
	x := float64(min(hi, max(lo, v))-lo) / float64(hi-lo)
	return int(math.Round(x*65535)) - 32768
}

// sortAxes orders desktop axes (X, Y, Z, ...) before simulation controls and
// drops repeated usages, so the axis numbers stay stable between sessions.
func sortAxes(found []hidAxis) []hidAxis {
	slices.SortStableFunc(found, func(a, b hidAxis) int {
		if a.page != b.page {
			return int(a.page) - int(b.page)
		}
		return int(a.usage) - int(b.usage)
	})
	found = slices.CompactFunc(found, func(a, b hidAxis) bool { return a.page == b.page && a.usage == b.usage })
	return found[:min(len(found), len(axes{}))]
}

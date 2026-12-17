package main

import (
	"bytes"
	"fmt"
	"io"
	"math"
)

func plotFlight(out io.Writer, rows []sample, cg, speed float64) error {
	var b bytes.Buffer
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 960 820" font-family="sans-serif" fill="#163749">
<title>Synthetic glider v1 elevator response</title>
<rect width="960" height="820" fill="#f6f9fa"/>
<text x="36" y="43" font-size="26" font-weight="bold">Synthetic glider v1 · Elevator response</text>
<text x="36" y="72">Trim %.1f m/s · CG %+.3f m</text>
<rect x="560" y="58" width="18" height="18" fill="#ffdf9d"/>
<text x="590" y="72">+3° pull from 1.0 to 1.5 seconds</text>`, speed, cg)
	for j, label := range []string{"Pitch (°)", "Body angle of attack (°)", "Height (m)", "Airspeed (m/s)"} {
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, r := range rows {
			lo = min(lo, r.values[j])
			hi = max(hi, r.values[j])
		}
		pad := max((hi-lo)*.08, .01)
		lo -= pad
		hi += pad
		fmt.Fprintf(&b, `<g transform="translate(100 %d)"><text y="-12" font-weight="bold">%s</text>
 <rect width="820" height="120" fill="white"/><rect x="82" width="41" height="120" fill="#ffdf9d"/>`, 118+170*j, label)
		for k := 0; k <= 2; k++ {
			fmt.Fprintf(&b, `<path d="M0 %d h820" stroke="#d2e1e7"/><text x="-12" y="%d" text-anchor="end">%.2f</text>`, 60*k, 60*k+5, hi-float64(k)*(hi-lo)/2)
		}
		for k := 0; k <= 10; k++ {
			fmt.Fprintf(&b, `<path d="M%d 0 v120" stroke="#d2e1e7"/>`, 82*k)
			if j == 3 {
				fmt.Fprintf(&b, `<text x="%d" y="145" text-anchor="middle">%d</text>`, 82*k, k)
			}
		}
		b.WriteString(`<polyline stroke="#007578" stroke-width="2.5" fill="none" points="`)
		for _, r := range rows {
			fmt.Fprintf(&b, "%.2f,%.2f ", 82*r.time, 120*(hi-r.values[j])/(hi-lo))
		}
		b.WriteString(`"/></g>`)
	}
	b.WriteString(`<text x="510" y="805" text-anchor="middle">Time (s)</text></svg>`)
	_, err := b.WriteTo(out)
	return err
}

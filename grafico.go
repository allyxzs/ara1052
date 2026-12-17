package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders used-vs-capacity bars per point, deterministic.
func ChartSVG(points []Point, origin Origin) string {
	s, err := Analyze(points, origin)
	if err != nil {
		return ""
	}
	maxCap := 0.0
	for _, p := range s.Points {
		if p.CapacityT > maxCap {
			maxCap = p.CapacityT
		}
	}
	colors := map[string]string{"ok": "#35d3f4", "busy": "#facc15", "full": "#ff5a5a"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 520" role="img" aria-label="Capacity used per collection point">` + "\n")
	b.WriteString(`<rect width="880" height="520" fill="#04121c"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#e8f7fd">ARA 1052 — Capacity used per point (t)</text>` + "\n")
	for i, p := range s.Points {
		y := 82 + i*60
		capW := p.CapacityT / maxCap * 400
		usedW := p.UsedT / maxCap * 400
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="15" fill="#bfe9f7">%s</text>`, y+22, p.Name))
		b.WriteString(fmt.Sprintf(`<rect x="300" y="%d" width="%.1f" height="32" rx="9" fill="#12303f"/>`, y, capW))
		b.WriteString(fmt.Sprintf(`<rect x="300" y="%d" width="%.1f" height="32" rx="9" fill="%s"/>`, y, usedW, colors[p.Status]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="15" font-weight="700" fill="#ffffff">%.0f%% %s</text>`+"\n",
			312+capW, y+22, p.FillPct, p.Status))
	}
	b.WriteString("</svg>\n")
	return b.String()
}

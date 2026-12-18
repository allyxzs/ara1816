package main

import (
	"fmt"
	"strings"
)

func graficoSVG() string {
	r := demoResult()
	var b strings.Builder
	h := 120 + len(r.Cities)*66
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 %d"><rect width="880" height="%d" rx="18" fill="#0a101c"/>`, h, h)
	b.WriteString(`<text x="36" y="46" fill="#e8eef7" font-size="24" font-weight="bold" font-family="sans-serif">ARA 1816 · Time Zone Meeting Travel</text>`)
	fmt.Fprintf(&b, `<text x="36" y="72" fill="#38bdf8" font-size="15" font-family="sans-serif">base 10:00 UTC-3 · %d/%d in working hours · best base hour %02d:00</text>`, r.WorkingCount, len(r.Cities), r.BestHour)
	for i, c := range r.Cities {
		y := 96 + i*66
		x := 210 + float64(c.LocalHour)/24*560
		fmt.Fprintf(&b, `<text x="36" y="%d" fill="#e8eef7" font-size="16" font-family="sans-serif">%s</text>`, y+20, c.Name)
		fmt.Fprintf(&b, `<rect x="210" y="%d" width="560" height="18" rx="9" fill="#16283f"/>`, y)
		fmt.Fprintf(&b, `<rect x="%.1f" y="%d" width="5" height="28" rx="2" fill="#38bdf8"/>`, x, y-5)
		fmt.Fprintf(&b, `<text x="786" y="%d" fill="#9fb0c3" font-size="14" font-family="sans-serif">%02d:00 %s</text>`, y+16, c.LocalHour, c.Band)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

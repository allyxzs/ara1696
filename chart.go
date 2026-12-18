package main

import (
	"fmt"
	"html"
	"strings"
)

func Chart() string {
	d := Demo()
	var b strings.Builder
	h := 90 + len(d.Items)*44
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"860\" height=\"%d\" viewBox=\"0 0 860 %d\"><rect width=\"860\" height=\"%d\" fill=\"#0b1220\"/><text x=\"36\" y=\"48\" font-family=\"sans-serif\" font-size=\"28\" font-weight=\"bold\" fill=\"#fff\">ARA 1696 · entry completeness %%</text>", h, h, h)
	for i, it := range d.Items {
		y := 78 + i*44
		w := it.Score / 100 * 520
		fmt.Fprintf(&b, "<text x=\"36\" y=\"%d\" font-family=\"sans-serif\" font-size=\"16\" fill=\"#cbd5e1\">%s</text><rect x=\"300\" y=\"%d\" width=\"%.0f\" height=\"24\" rx=\"8\" fill=\"#22d3ee\"/><text x=\"%.0f\" y=\"%d\" font-family=\"sans-serif\" font-size=\"16\" fill=\"#fff\">%.0f</text>", y+17, html.EscapeString(it.Name), y, w, 312+w, y+17, it.Score)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

package main

import (
	"fmt"
	"math"
	"strings"
)

func xmlEsc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

// ChartSVG renders the heritage constellation: pieces as magenta stars on a
// circle, connections as lines whose opacity grows with weight.
// Deterministic byte-for-byte for the same input.
func ChartSVG(pieces []Piece) string {
	s, err := Explore(pieces)
	if err != nil {
		s = Summary{Pieces: pieces}
	}
	const W, H = 880, 560
	cx, cy, radius := 440.0, 300.0, 190.0
	pos := map[string][2]float64{}
	degree := map[string]int{}
	for _, h := range s.Hubs {
		degree[h.ID] = h.Degree
	}
	n := len(pieces)
	for i, p := range pieces {
		ang := -math.Pi/2 + 2*math.Pi*float64(i)/float64(n)
		pos[p.ID] = [2]float64{cx + radius*math.Cos(ang), cy + radius*math.Sin(ang)}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 560" role="img" aria-label="Heritage constellation">` + "\n")
	b.WriteString(`<rect width="880" height="560" fill="#160a1c"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#ffe4f7">ARA 1308 — Heritage constellation</text>` + "\n")
	// faint background stars, fixed pattern
	for i := 0; i < 40; i++ {
		x := (i*197+53)%840 + 20
		y := (i*131+89)%470 + 70
		b.WriteString(fmt.Sprintf(`<circle cx="%d" cy="%d" r="1.6" fill="#f9a8d4" opacity="0.35"/>`, x, y))
	}
	b.WriteString("\n")
	for _, e := range s.Edges {
		a, bb := pos[e.A], pos[e.B]
		op := 0.25 + float64(e.Weight)*0.07
		if op > 0.95 {
			op = 0.95
		}
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#ec4899" stroke-width="%d" opacity="%.2f"/>`+"\n",
			a[0], a[1], bb[0], bb[1], 1+e.Weight/3, op))
	}
	for _, p := range pieces {
		pt := pos[p.ID]
		r := 9 + degree[p.ID]*2
		fill := "#f472b6"
		if degree[p.ID] == 0 {
			fill = "#6b7280"
		}
		b.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="%d" fill="%s" stroke="#ffe4f7" stroke-width="2"/>`,
			pt[0], pt[1], r, fill))
		anchor := "middle"
		lx := pt[0]
		if pt[0] < cx-40 {
			anchor, lx = "end", pt[0]-float64(r)-6
		} else if pt[0] > cx+40 {
			anchor, lx = "start", pt[0]+float64(r)+6
		}
		ly := pt[1] + 5
		if anchor == "middle" && pt[1] < cy {
			ly = pt[1] - float64(r) - 8
		} else if anchor == "middle" {
			ly = pt[1] + float64(r) + 18
		}
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" text-anchor="%s" font-family="monospace" font-size="14" fill="#fbcfe8">%s</text>`+"\n",
			lx, ly, anchor, xmlEsc(p.Title)))
	}
	b.WriteString(fmt.Sprintf(`<text x="40" y="532" font-family="monospace" font-size="14" fill="#f9a8d4">%d pieces · %d connections · %d curious pairs · %d isolated</text>`+"\n",
		s.Count, len(s.Edges), len(s.Curious), len(s.Isolated)))
	b.WriteString("</svg>\n")
	return b.String()
}

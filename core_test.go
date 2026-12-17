package main

import (
	"os"
	"strings"
	"testing"
)

func TestExploreDemo(t *testing.T) {
	s, err := Explore(DemoPieces())
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 8 || len(s.Edges) == 0 || s.Components != 2 {
		t.Fatalf("count=%d edges=%d components=%d", s.Count, len(s.Edges), s.Components)
	}
	if s.Hubs[0].ID != "astrolabe" {
		t.Fatalf("top hub = %s, want astrolabe", s.Hubs[0].ID)
	}
	if len(s.Isolated) != 1 || s.Isolated[0].ID != "millstone" {
		t.Fatalf("isolated = %+v", s.Isolated)
	}
	if s.Strongest == nil || s.Strongest.Weight < 7 {
		t.Fatalf("strongest = %+v", s.Strongest)
	}
	if s.Density <= 0 || s.Density > 1 || s.AverageDegree <= 0 {
		t.Fatalf("density=%v avg=%v", s.Density, s.AverageDegree)
	}
}

func TestCuriousPairs(t *testing.T) {
	s, _ := Explore(DemoPieces())
	if len(s.Curious) == 0 {
		t.Fatal("expected curious pairs")
	}
	found := false
	for _, c := range s.Curious {
		if c.Weight < 4 || len(c.Explanation) < 2 || c.Explanation[0] != "strong_link" {
			t.Fatalf("bad curious pair %+v", c)
		}
		// clay tablet (1800 BCE) x astrolabe: distant periods and places
		if (c.A == "astrolabe" && c.B == "clay-tablet") || (c.A == "clay-tablet" && c.B == "astrolabe") {
			found = true
			if c.YearGap != 3340 {
				t.Fatalf("year gap = %d, want 3340", c.YearGap)
			}
		}
	}
	if !found {
		t.Fatal("astrolabe x clay-tablet should be a curious pair")
	}
	// same place + same period strong link is NOT curious
	same, err := Explore([]Piece{
		{ID: "a", Title: "A", Period: "16th century", Place: "Lisbon", Material: "brass", Tags: []string{"navigation"}},
		{ID: "b", Title: "B", Period: "16th century", Place: "Lisbon", Material: "brass", Tags: []string{"navigation"}},
	})
	if err != nil || len(same.Curious) != 0 {
		t.Fatalf("same place/period should not be curious: %+v %v", same.Curious, err)
	}
}

func TestConnectionWeights(t *testing.T) {
	a := Piece{ID: "a", Title: "A", Period: "16th century", Place: "Lisbon", Material: "Brass", Tags: []string{"Navigation", "trade"}}
	b := Piece{ID: "b", Title: "B", Period: "16th century", Place: "lisbon", Material: "brass", Tags: []string{"navigation", "ritual"}}
	w, reasons := connection(a, b)
	if w != 3+3+2+2 {
		t.Fatalf("weight=%d reasons=%v", w, reasons)
	}
	c := Piece{ID: "c", Title: "C", Period: "20th century", Place: "Oslo", Material: "granite", Tags: []string{"milling"}}
	if w, _ := connection(a, c); w != 0 {
		t.Fatalf("unrelated weight=%d", w)
	}
}

func TestEstimateYear(t *testing.T) {
	cases := []struct {
		p    Piece
		want int
		ok   bool
	}{
		{Piece{Period: "16th century"}, 1550, true},
		{Piece{Period: "século XVI"}, 1550, true},
		{Piece{Period: "siglo XVIII"}, 1750, true},
		{Piece{Period: "1800 BCE"}, -1800, true},
		{Piece{Period: "1500-1600"}, 1550, true},
		{Piece{Period: "unknown"}, 0, false},
		{Piece{Period: "16th century", Year: intPtr(1540)}, 1540, true},
	}
	for _, c := range cases {
		y, ok := EstimateYear(c.p)
		if ok != c.ok || (ok && y != c.want) {
			t.Errorf("%q: got %d,%v want %d,%v", c.p.Period, y, ok, c.want, c.ok)
		}
	}
}

func TestExploreErrors(t *testing.T) {
	if _, err := Explore(nil); err == nil {
		t.Fatal("empty should fail")
	}
	if _, err := Explore([]Piece{{ID: "a", Title: "A"}}); err == nil {
		t.Fatal("single piece should fail")
	}
	dup := []Piece{{ID: "a", Title: "A"}, {ID: "a", Title: "B"}}
	if _, err := Explore(dup); err == nil {
		t.Fatal("duplicate id should fail")
	}
	noTitle := []Piece{{ID: "a"}, {ID: "b", Title: "B"}}
	if _, err := Explore(noTitle); err == nil {
		t.Fatal("missing title should fail")
	}
}

func TestPortugueseJSON(t *testing.T) {
	raw := []byte(`{"pecas":[{"id":"a","titulo":"Astrolábio","periodo":"século XVI","lugar":"Lisboa","material":"latão","temas":["navegação"]},{"id":"b","titulo":"Carta","periodo":"século XVI","lugar":"Lisboa","material":"seda","temas":["navegação"]}]}`)
	pieces, err := parsePieces(raw)
	if err != nil || len(pieces) != 2 || pieces[0].Title != "Astrolábio" || pieces[1].Place != "Lisboa" {
		t.Fatalf("%+v %v", pieces, err)
	}
	s, err := Explore(pieces)
	if err != nil || len(s.Edges) != 1 || s.Edges[0].Weight != 7 {
		t.Fatalf("%+v %v", s.Edges, err)
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoPieces()), ChartSVG(DemoPieces())
	if a != b || !strings.Contains(a, "Brass astrolabe") || !strings.Contains(a, "#ec4899") {
		t.Fatal("chart not deterministic or missing content")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1308-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "document.documentElement.lang"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	// same key set in the three dictionaries: each key appears 3 times as "key:\""
	keys := []string{"title", "subtitle", "constellation", "hint", "pieces", "connections", "curious", "isolated", "density", "components", "hublist", "curiouslist", "isolatedlist", "none", "degree", "weighted", "weight", "yeargap", "selected", "period", "place", "material", "tags", "neighbors", "strong_link", "distant_periods", "distant_places", "try", "tryhint", "explore", "ok", "err", "limits"}
	for _, key := range keys {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "13080"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}

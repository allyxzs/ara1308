package main

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Piece is one cultural-heritage object. JSON accepts English or Portuguese
// field names (title/titulo, period/periodo, place/lugar, tags/temas).
type Piece struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Period   string   `json:"period"`
	Place    string   `json:"place"`
	Material string   `json:"material"`
	Tags     []string `json:"tags"`
	Year     *int     `json:"year,omitempty"` // optional signed year estimate (negative = BCE)
}

func (p *Piece) UnmarshalJSON(raw []byte) error {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return err
	}
	get := func(keys ...string) string {
		for _, k := range keys {
			if v, ok := m[k]; ok {
				var s string
				if json.Unmarshal(v, &s) == nil {
					return s
				}
			}
		}
		return ""
	}
	p.ID = get("id")
	p.Title = get("title", "titulo", "título")
	p.Period = get("period", "periodo", "período")
	p.Place = get("place", "lugar", "local")
	p.Material = get("material")
	for _, k := range []string{"tags", "temas", "themes"} {
		if v, ok := m[k]; ok {
			_ = json.Unmarshal(v, &p.Tags)
			break
		}
	}
	if v, ok := m["year"]; ok {
		var y int
		if json.Unmarshal(v, &y) == nil {
			p.Year = &y
		}
	}
	if v, ok := m["ano"]; ok && p.Year == nil {
		var y int
		if json.Unmarshal(v, &y) == nil {
			p.Year = &y
		}
	}
	return nil
}

// Edge is a weighted connection between two pieces.
type Edge struct {
	A       string   `json:"a"`
	B       string   `json:"b"`
	TitleA  string   `json:"title_a"`
	TitleB  string   `json:"title_b"`
	Weight  int      `json:"weight"`
	Reasons []string `json:"reasons"` // e.g. "material:brass", "tag:astronomy"
}

// Hub ranks a piece by how connected it is.
type Hub struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	Degree         int    `json:"degree"`
	WeightedDegree int    `json:"weighted_degree"`
}

// CuriousPair is a strong connection across distant periods or places.
type CuriousPair struct {
	Edge
	YearGap     int      `json:"year_gap"` // -1 when a year is unknown
	SamePlace   bool     `json:"same_place"`
	Explanation []string `json:"explanation"` // rule codes: strong_link, distant_periods, distant_places
}

// Summary is the full exploration result.
type Summary struct {
	Count         int           `json:"count"`
	Pieces        []Piece       `json:"pieces"`
	Edges         []Edge        `json:"edges"`
	Hubs          []Hub         `json:"hubs"`
	Isolated      []Piece       `json:"isolated"`
	Curious       []CuriousPair `json:"curious_pairs"`
	Components    int           `json:"components"`
	Density       float64       `json:"density"` // edges / possible edges, 0..1
	AverageDegree float64       `json:"average_degree"`
	Strongest     *Edge         `json:"strongest,omitempty"`
	ReferenceDate string        `json:"reference_date"`
}

func norm(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

var (
	numRe     = regexp.MustCompile(`\d+`)
	centuryRe = regexp.MustCompile(`(?i)(century|século|seculo|siglo)`)
	romanRe   = regexp.MustCompile(`(?i)\b(XVIII|XVII|XVI|XIX|XV|XIV|XIII|XII|XI|X|IX|VIII|VII|VI|IV|V|III|II|I|XXI|XX)\b`)
)

var romanVals = map[string]int{"I": 1, "II": 2, "III": 3, "IV": 4, "V": 5, "VI": 6, "VII": 7, "VIII": 8, "IX": 9, "X": 10, "XI": 11, "XII": 12, "XIII": 13, "XIV": 14, "XV": 15, "XVI": 16, "XVII": 17, "XVIII": 18, "XIX": 19, "XX": 20, "XXI": 21}

// EstimateYear derives a signed year from the piece: explicit year wins,
// then "16th century"/"século XVI", then plain years (range = midpoint),
// with BCE/BC/a.C. negating. ok=false when nothing parseable.
func EstimateYear(p Piece) (int, bool) {
	if p.Year != nil {
		return *p.Year, true
	}
	s := p.Period
	if strings.TrimSpace(s) == "" {
		return 0, false
	}
	bce := false
	low := norm(s)
	for _, marker := range []string{"bce", "bc", "a.c", "a. c", "antes de cristo"} {
		if strings.Contains(low, norm(marker)) {
			bce = true
		}
	}
	if centuryRe.MatchString(s) {
		if m := romanRe.FindString(s); m != "" {
			if n, ok := romanVals[strings.ToUpper(m)]; ok {
				y := (n-1)*100 + 50
				if bce {
					y = -y
				}
				return y, true
			}
		}
		if m := numRe.FindString(s); m != "" {
			n, _ := strconv.Atoi(m)
			if n >= 1 && n <= 21 {
				y := (n-1)*100 + 50
				if bce {
					y = -y
				}
				return y, true
			}
		}
		return 0, false
	}
	nums := numRe.FindAllString(s, -1)
	if len(nums) == 0 {
		return 0, false
	}
	vals := make([]int, 0, len(nums))
	for _, n := range nums {
		v, _ := strconv.Atoi(n)
		vals = append(vals, v)
	}
	y := vals[0]
	if len(vals) >= 2 {
		y = (vals[0] + vals[1]) / 2
	}
	if bce {
		y = -y
	}
	return y, true
}

// connection weighs shared attributes: material 3, place 3, period 2,
// each shared tag 2. An edge exists when weight >= 2.
func connection(a, b Piece) (int, []string) {
	weight := 0
	var reasons []string
	if norm(a.Material) != "" && norm(a.Material) == norm(b.Material) {
		weight += 3
		reasons = append(reasons, "material:"+norm(a.Material))
	}
	if norm(a.Place) != "" && norm(a.Place) == norm(b.Place) {
		weight += 3
		reasons = append(reasons, "place:"+norm(a.Place))
	}
	if norm(a.Period) != "" && norm(a.Period) == norm(b.Period) {
		weight += 2
		reasons = append(reasons, "period:"+norm(a.Period))
	}
	bTags := map[string]bool{}
	for _, t := range b.Tags {
		bTags[norm(t)] = true
	}
	seen := map[string]bool{}
	var shared []string
	for _, t := range a.Tags {
		if bTags[norm(t)] && !seen[norm(t)] {
			seen[norm(t)] = true
			shared = append(shared, norm(t))
		}
	}
	sort.Strings(shared)
	for _, t := range shared {
		weight += 2
		reasons = append(reasons, "tag:"+t)
	}
	sort.Strings(reasons)
	return weight, reasons
}

// Explore builds the connection graph and derives hubs, isolated pieces
// and curious pairs (strong links across distant periods/places).
func Explore(pieces []Piece) (Summary, error) {
	if len(pieces) < 2 {
		return Summary{}, fmt.Errorf("need at least 2 pieces, got %d", len(pieces))
	}
	if len(pieces) > 500 {
		return Summary{}, fmt.Errorf("too many pieces: %d (max 500)", len(pieces))
	}
	ids := map[string]bool{}
	for i, p := range pieces {
		if strings.TrimSpace(p.ID) == "" {
			return Summary{}, fmt.Errorf("piece %d: missing id", i)
		}
		if strings.TrimSpace(p.Title) == "" {
			return Summary{}, fmt.Errorf("piece %s: missing title", p.ID)
		}
		if ids[p.ID] {
			return Summary{}, fmt.Errorf("duplicate id: %s", p.ID)
		}
		ids[p.ID] = true
	}

	s := Summary{Count: len(pieces), Pieces: pieces, ReferenceDate: "2026-12-17",
		Edges: []Edge{}, Hubs: []Hub{}, Isolated: []Piece{}, Curious: []CuriousPair{}}
	degree := map[string]int{}
	weighted := map[string]int{}
	adj := map[string][]string{}

	for i := 0; i < len(pieces); i++ {
		for j := i + 1; j < len(pieces); j++ {
			a, b := pieces[i], pieces[j]
			w, reasons := connection(a, b)
			if w < 2 {
				continue
			}
			e := Edge{A: a.ID, B: b.ID, TitleA: a.Title, TitleB: b.Title, Weight: w, Reasons: reasons}
			s.Edges = append(s.Edges, e)
			degree[a.ID]++
			degree[b.ID]++
			weighted[a.ID] += w
			weighted[b.ID] += w
			adj[a.ID] = append(adj[a.ID], b.ID)
			adj[b.ID] = append(adj[b.ID], a.ID)

			// Curious: strong link, yet far apart in time or place.
			ya, oka := EstimateYear(a)
			yb, okb := EstimateYear(b)
			gap := -1
			if oka && okb {
				gap = int(math.Abs(float64(ya - yb)))
			}
			samePlace := norm(a.Place) != "" && norm(a.Place) == norm(b.Place)
			if w >= 4 && (gap >= 500 || !samePlace) {
				expl := []string{"strong_link"}
				if gap >= 500 {
					expl = append(expl, "distant_periods")
				}
				if !samePlace {
					expl = append(expl, "distant_places")
				}
				s.Curious = append(s.Curious, CuriousPair{Edge: e, YearGap: gap, SamePlace: samePlace, Explanation: expl})
			}
		}
	}
	sort.SliceStable(s.Edges, func(i, j int) bool {
		if s.Edges[i].Weight != s.Edges[j].Weight {
			return s.Edges[i].Weight > s.Edges[j].Weight
		}
		if s.Edges[i].A != s.Edges[j].A {
			return s.Edges[i].A < s.Edges[j].A
		}
		return s.Edges[i].B < s.Edges[j].B
	})
	sort.SliceStable(s.Curious, func(i, j int) bool {
		if s.Curious[i].Weight != s.Curious[j].Weight {
			return s.Curious[i].Weight > s.Curious[j].Weight
		}
		if s.Curious[i].YearGap != s.Curious[j].YearGap {
			return s.Curious[i].YearGap > s.Curious[j].YearGap
		}
		return s.Curious[i].A < s.Curious[j].A
	})
	if len(s.Edges) > 0 {
		strongest := s.Edges[0]
		s.Strongest = &strongest
	}

	for _, p := range pieces {
		s.Hubs = append(s.Hubs, Hub{ID: p.ID, Title: p.Title, Degree: degree[p.ID], WeightedDegree: weighted[p.ID]})
		if degree[p.ID] == 0 {
			s.Isolated = append(s.Isolated, p)
		}
	}
	sort.SliceStable(s.Hubs, func(i, j int) bool {
		if s.Hubs[i].WeightedDegree != s.Hubs[j].WeightedDegree {
			return s.Hubs[i].WeightedDegree > s.Hubs[j].WeightedDegree
		}
		if s.Hubs[i].Degree != s.Hubs[j].Degree {
			return s.Hubs[i].Degree > s.Hubs[j].Degree
		}
		return s.Hubs[i].ID < s.Hubs[j].ID
	})

	// Connected components (isolated pieces count as their own).
	visited := map[string]bool{}
	for _, p := range pieces {
		if visited[p.ID] {
			continue
		}
		s.Components++
		queue := []string{p.ID}
		visited[p.ID] = true
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for _, nb := range adj[cur] {
				if !visited[nb] {
					visited[nb] = true
					queue = append(queue, nb)
				}
			}
		}
	}
	possible := len(pieces) * (len(pieces) - 1) / 2
	if possible > 0 {
		s.Density = math.Round(float64(len(s.Edges))/float64(possible)*1000) / 1000
	}
	s.AverageDegree = math.Round(2*float64(len(s.Edges))/float64(len(pieces))*100) / 100
	return s, nil
}

func intPtr(v int) *int { return &v }

// DemoPieces returns fixed fictional heritage pieces (offline, deterministic).
func DemoPieces() []Piece {
	return []Piece{
		{ID: "astrolabe", Title: "Brass astrolabe", Period: "16th century", Place: "Lisbon", Material: "brass", Tags: []string{"navigation", "astronomy", "trade"}, Year: intPtr(1540)},
		{ID: "silk-map", Title: "Silk sea chart", Period: "16th century", Place: "Lisbon", Material: "silk", Tags: []string{"navigation", "trade", "cartography"}, Year: intPtr(1580)},
		{ID: "clay-tablet", Title: "Clay star tablet", Period: "1800 BCE", Place: "Babylon", Material: "clay", Tags: []string{"astronomy", "trade", "writing"}, Year: intPtr(-1800)},
		{ID: "telescope", Title: "Brass telescope", Period: "18th century", Place: "London", Material: "brass", Tags: []string{"astronomy", "navigation"}, Year: intPtr(1760)},
		{ID: "silk-banner", Title: "Silk festival banner", Period: "17th century", Place: "Kyoto", Material: "silk", Tags: []string{"ritual", "trade", "textile"}, Year: intPtr(1650)},
		{ID: "stone-calendar", Title: "Stone calendar disc", Period: "15th century", Place: "Tenochtitlan", Material: "stone", Tags: []string{"astronomy", "ritual"}, Year: intPtr(1450)},
		{ID: "wooden-mask", Title: "Wooden dance mask", Period: "19th century", Place: "Benin City", Material: "wood", Tags: []string{"ritual", "music"}, Year: intPtr(1850)},
		{ID: "millstone", Title: "Granite millstone", Period: "20th century", Place: "Faroe Islands", Material: "granite", Tags: []string{"milling"}, Year: intPtr(1920)},
	}
}

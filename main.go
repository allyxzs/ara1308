package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1308 — Cultural Heritage Explorer (2026-12-17)",
		"pt": "ARA 1308 — Explorador de Patrimônio Cultural (2026-12-17)",
		"es": "ARA 1308 — Explorador del Patrimonio Cultural (2026-12-17)",
	}
	labels := map[string][8]string{
		"en": {"pieces", "connections", "hub", "isolated", "curious pair", "density", "avg degree", "components"},
		"pt": {"peças", "conexões", "peça-centro", "isolada", "par curioso", "densidade", "grau médio", "componentes"},
		"es": {"piezas", "conexiones", "pieza central", "aislada", "par curioso", "densidad", "grado medio", "componentes"},
	}
	l := labels[lang]
	fmt.Println(titles[lang])
	fmt.Printf("%d %s · %d %s · %s %.3f · %s %.2f · %d %s\n",
		s.Count, l[0], len(s.Edges), l[1], l[5], s.Density, l[6], s.AverageDegree, s.Components, l[7])
	for i, h := range s.Hubs {
		if i >= 3 || h.Degree == 0 {
			break
		}
		fmt.Printf("- %s: %s (degree %d, weighted %d)\n", l[2], h.Title, h.Degree, h.WeightedDegree)
	}
	for _, p := range s.Isolated {
		fmt.Printf("- %s: %s (%s, %s)\n", l[3], p.Title, p.Place, p.Period)
	}
	for _, c := range s.Curious {
		fmt.Printf("- %s: %s × %s (weight %d, year gap %d, %s) [%s]\n",
			l[4], c.TitleA, c.TitleB, c.Weight, c.YearGap,
			strings.Join(c.Reasons, ", "), strings.Join(c.Explanation, "+"))
	}
	if s.Strongest != nil {
		fmt.Printf("strongest: %s × %s (weight %d)\n", s.Strongest.TitleA, s.Strongest.TitleB, s.Strongest.Weight)
	}
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1308 1.0.0")
	case "demo":
		s, err := Explore(DemoPieces())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "explore", "explorar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1308 explore exemplo/pecas.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		pieces, err := parsePieces(raw)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Explore(pieces)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoPieces())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | explore <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}

// parsePieces accepts {"pieces":[...]}, {"pecas":[...]} or a bare array.
func parsePieces(raw []byte) ([]Piece, error) {
	var arr []Piece
	if err := json.Unmarshal(raw, &arr); err == nil {
		return arr, nil
	}
	var req exploreRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return nil, err
	}
	if len(req.Pieces) > 0 {
		return req.Pieces, nil
	}
	return req.Pecas, nil
}

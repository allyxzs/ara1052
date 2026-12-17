package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1052 — Waste Atlas (demo, 2026-12-17)",
		"pt": "ARA 1052 — Atlas de Resíduos (demo, 2026-12-17)",
		"es": "ARA 1052 — Atlas de Residuos (demo, 2026-12-17)",
	}
	fmt.Println(titles[lang])
	for _, p := range s.Points {
		fmt.Printf("- %-24s %-12s %-10s %5.2f km  fill %5.1f%%  %-5s free %.1f t\n",
			p.Name, p.Neighborhood, p.Type, p.DistanceKm, p.FillPct, p.Status, p.FreeT)
	}
	types := make([]string, 0, len(s.NearestByType))
	for k := range s.NearestByType {
		types = append(types, k)
	}
	sort.Strings(types)
	for _, k := range types {
		n := s.NearestByType[k]
		fmt.Printf("nearest %-10s %s (%.2f km)\n", k, n.Name, n.DistanceKm)
	}
	fmt.Printf("%d points · mean %.2f km · %.1f t free · %d full\n",
		s.Count, s.MeanDistanceKm, s.TotalFreeT, s.FullCount)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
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
		fmt.Println("ara1052 1.0.0")
	case "demo":
		pts, origin := DemoPoints()
		s, err := Analyze(pts, origin)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "atlas":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1052 atlas exemplo/pontos.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req atlasRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Analyze(req.Points, req.Origin)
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
		pts, origin := DemoPoints()
		if err := os.WriteFile(out, []byte(ChartSVG(pts, origin)), 0o644); err != nil {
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
		fmt.Fprintln(os.Stderr, "commands: demo | atlas <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}

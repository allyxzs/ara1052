package main

import (
	"math"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestDistanceAndStatus(t *testing.T) {
	s, err := Analyze([]Point{
		{Name: "A", Neighborhood: "N", Type: "recycling", XKm: 3, YKm: 4, CapacityT: 10, UsedT: 9.6},
		{Name: "B", Neighborhood: "N", Type: "compost", XKm: 0, YKm: 1, CapacityT: 10, UsedT: 2},
	}, Origin{})
	if err != nil {
		t.Fatal(err)
	}
	if s.Points[0].Name != "B" || math.Abs(s.Points[1].DistanceKm-5) > 1e-9 {
		t.Fatalf("ranking/distance wrong: %+v", s.Points)
	}
	if s.Points[1].Status != "full" || s.FullCount != 1 {
		t.Fatalf("status wrong: %+v", s.Points[1])
	}
	if math.Abs(s.TotalFreeT-8.4) > 1e-9 {
		t.Fatalf("free wrong: %v", s.TotalFreeT)
	}
}

func TestNearestByType(t *testing.T) {
	pts, origin := DemoPoints()
	s, err := Analyze(pts, origin)
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 7 || len(s.NearestByType) != 4 {
		t.Fatalf("count/types: %d %d", s.Count, len(s.NearestByType))
	}
	if s.NearestByType["recycling"].Name != "Central Recycling" {
		t.Fatalf("nearest recycling: %s", s.NearestByType["recycling"].Name)
	}
	for i := 1; i < len(s.Points); i++ {
		if s.Points[i].DistanceKm < s.Points[i-1].DistanceKm {
			t.Fatal("not sorted nearest-first")
		}
	}
}

func TestRejectsInvalid(t *testing.T) {
	if _, err := Analyze(nil, Origin{}); err == nil {
		t.Fatal("empty should fail")
	}
	bad := []Point{{Name: "X", Type: "landfill", CapacityT: 1}}
	if _, err := Analyze(bad, Origin{}); err == nil {
		t.Fatal("unknown type should fail")
	}
	bad = []Point{{Name: "X", Type: "reuse", CapacityT: 0}}
	if _, err := Analyze(bad, Origin{}); err == nil {
		t.Fatal("zero capacity should fail")
	}
}

func TestChartDeterministic(t *testing.T) {
	pts, origin := DemoPoints()
	a, b := ChartSVG(pts, origin), ChartSVG(pts, origin)
	if a != b || !strings.HasPrefix(a, "<svg") || !strings.Contains(a, "ARA 1052") {
		t.Fatal("chart not deterministic svg")
	}
}

func keysOf(block string) []string {
	re := regexp.MustCompile(`"([a-z_]+)":`)
	var keys []string
	for _, m := range re.FindAllStringSubmatch(block, -1) {
		keys = append(keys, m[1])
	}
	sort.Strings(keys)
	return keys
}

func TestPageTrilingualSameKeys(t *testing.T) {
	if !strings.Contains(pageHTML, `localStorage.getItem("ara1052-lang")`) {
		t.Fatal("missing saved language preference")
	}
	for _, l := range []string{"en", "pt", "es"} {
		if !strings.Contains(pageHTML, `data-lang="`+l+`"`) {
			t.Fatalf("missing selector %s", l)
		}
	}
	en := strings.Split(strings.Split(pageHTML, `"en":{`)[1], `"pt":{`)[0]
	pt := strings.Split(strings.Split(pageHTML, `"pt":{`)[1], `"es":{`)[0]
	es := strings.Split(strings.Split(pageHTML, `"es":{`)[1], "};")[0]
	ke, kp, ks := keysOf(en), keysOf(pt), keysOf(es)
	if len(ke) < 20 || strings.Join(ke, ",") != strings.Join(kp, ",") ||
		strings.Join(ke, ",") != strings.Join(ks, ",") {
		t.Fatalf("i18n keys differ: %v %v %v", ke, kp, ks)
	}
}

func TestReadmesLinkEachOther(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s := string(raw)
		if !strings.Contains(s, "README.pt-BR.md") || !strings.Contains(s, "README.es.md") ||
			!strings.Contains(s, "assets/demo.gif") {
			t.Fatalf("%s missing links/demo", f)
		}
	}
}

package main

import (
	"errors"
	"math"
	"sort"
)

// Point is a waste collection point on a schematic km grid.
type Point struct {
	Name         string  `json:"name"`
	Neighborhood string  `json:"neighborhood"`
	Type         string  `json:"type"` // recycling | compost | hazardous | reuse
	XKm          float64 `json:"x_km"`
	YKm          float64 `json:"y_km"`
	CapacityT    float64 `json:"capacity_t"`
	UsedT        float64 `json:"used_t"`
}

type Origin struct {
	XKm float64 `json:"x_km"`
	YKm float64 `json:"y_km"`
}

type PointReport struct {
	Point
	DistanceKm float64 `json:"distance_km"`
	FillPct    float64 `json:"fill_pct"`
	FreeT      float64 `json:"free_t"`
	Status     string  `json:"status"` // ok | busy | full
}

type Summary struct {
	Origin         Origin                 `json:"origin"`
	Points         []PointReport          `json:"points"`
	NearestByType  map[string]PointReport `json:"nearest_by_type"`
	Count          int                    `json:"count"`
	MeanDistanceKm float64                `json:"mean_distance_km"`
	TotalFreeT     float64                `json:"total_free_t"`
	FullCount      int                    `json:"full_count"`
}

var validTypes = map[string]bool{
	"recycling": true, "compost": true, "hazardous": true, "reuse": true,
}

func statusFor(fillPct float64) string {
	switch {
	case fillPct >= 95:
		return "full"
	case fillPct >= 75:
		return "busy"
	default:
		return "ok"
	}
}

// Analyze ranks points nearest-first and finds the nearest of each type.
func Analyze(points []Point, origin Origin) (Summary, error) {
	if len(points) == 0 {
		return Summary{}, errors.New("no points")
	}
	reports := make([]PointReport, 0, len(points))
	for _, p := range points {
		if p.Name == "" {
			return Summary{}, errors.New("point name is empty")
		}
		if !validTypes[p.Type] {
			return Summary{}, errors.New("unknown type for " + p.Name + ": " + p.Type)
		}
		if p.CapacityT <= 0 || p.UsedT < 0 {
			return Summary{}, errors.New("capacity/used out of range for " + p.Name)
		}
		fill := p.UsedT / p.CapacityT * 100
		reports = append(reports, PointReport{
			Point:      p,
			DistanceKm: math.Hypot(p.XKm-origin.XKm, p.YKm-origin.YKm),
			FillPct:    fill,
			FreeT:      math.Max(0, p.CapacityT-p.UsedT),
			Status:     statusFor(fill),
		})
	}
	sort.SliceStable(reports, func(i, j int) bool {
		if reports[i].DistanceKm != reports[j].DistanceKm {
			return reports[i].DistanceKm < reports[j].DistanceKm
		}
		return reports[i].Name < reports[j].Name
	})
	s := Summary{Origin: origin, Points: reports, Count: len(reports),
		NearestByType: map[string]PointReport{}}
	for _, r := range reports {
		s.MeanDistanceKm += r.DistanceKm
		s.TotalFreeT += r.FreeT
		if r.Status == "full" {
			s.FullCount++
		}
		if _, seen := s.NearestByType[r.Type]; !seen {
			s.NearestByType[r.Type] = r
		}
	}
	s.MeanDistanceKm /= float64(len(reports))
	return s, nil
}

func DemoPoints() ([]Point, Origin) {
	return []Point{
		{Name: "Central Recycling", Neighborhood: "Downtown", Type: "recycling", XKm: 1.2, YKm: 0.8, CapacityT: 40, UsedT: 25},
		{Name: "Riverside Compost", Neighborhood: "Riverside", Type: "compost", XKm: -2.4, YKm: 1.6, CapacityT: 18, UsedT: 7},
		{Name: "North Hazardous Depot", Neighborhood: "North Gate", Type: "hazardous", XKm: 3.8, YKm: 4.2, CapacityT: 10, UsedT: 9.6},
		{Name: "Reuse Warehouse", Neighborhood: "Old Market", Type: "reuse", XKm: -1.1, YKm: -1.9, CapacityT: 25, UsedT: 12},
		{Name: "East Recycling", Neighborhood: "East Hills", Type: "recycling", XKm: 4.6, YKm: -0.7, CapacityT: 35, UsedT: 30},
		{Name: "Garden Compost", Neighborhood: "Botanical", Type: "compost", XKm: 0.9, YKm: -3.1, CapacityT: 12, UsedT: 11.8},
		{Name: "South Reuse Hub", Neighborhood: "South Fields", Type: "reuse", XKm: -3.9, YKm: -2.8, CapacityT: 20, UsedT: 5},
	}, Origin{XKm: 0, YKm: 0}
}

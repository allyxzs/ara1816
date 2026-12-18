package main

import (
	"errors"
	"math"
)

type CityInput struct {
	Name   string  `json:"name"`
	Offset float64 `json:"offset"`
}

type ConvertInput struct {
	BaseOffset float64     `json:"baseOffset"`
	Hour       float64     `json:"hour"`
	Cities     []CityInput `json:"cities"`
}

type CityResult struct {
	Name      string  `json:"name"`
	Offset    float64 `json:"offset"`
	LocalHour int     `json:"localHour"`
	DayShift  string  `json:"dayShift"`
	Band      string  `json:"band"`
	Working   bool    `json:"working"`
}

type ConvertResult struct {
	BaseOffset   float64      `json:"baseOffset"`
	Hour         float64      `json:"hour"`
	Cities       []CityResult `json:"cities"`
	WorkingCount int          `json:"workingCount"`
	BestHour     int          `json:"bestHour"`
	BestWorking  int          `json:"bestWorking"`
	Verdict      string       `json:"verdict"`
	Recommend    []string     `json:"recommendations"`
}

func localHour(baseOffset, hour, offset float64) (int, string) {
	raw := hour + offset - baseOffset
	shift := "sameDay"
	if raw >= 24 {
		shift = "nextDay"
	} else if raw < 0 {
		shift = "prevDay"
	}
	h := int(math.Floor(math.Mod(math.Mod(raw, 24)+24, 24)))
	return h, shift
}

func bandOf(h int) string {
	if h >= 9 && h < 18 {
		return "working"
	}
	if h >= 7 && h < 23 {
		return "awake"
	}
	return "night"
}

func convertZones(in ConvertInput) (ConvertResult, error) {
	if len(in.Cities) == 0 {
		return ConvertResult{}, errors.New("cities required")
	}
	if in.Hour < 0 || in.Hour >= 24 {
		return ConvertResult{}, errors.New("hour must be between 0 and 23")
	}
	res := ConvertResult{BaseOffset: in.BaseOffset, Hour: in.Hour}
	for _, c := range in.Cities {
		if c.Name == "" || c.Offset < -12 || c.Offset > 14 {
			return ConvertResult{}, errors.New("invalid city")
		}
		h, shift := localHour(in.BaseOffset, in.Hour, c.Offset)
		band := bandOf(h)
		if band == "working" {
			res.WorkingCount++
		}
		res.Cities = append(res.Cities, CityResult{c.Name, c.Offset, h, shift, band, band == "working"})
	}
	bestScore, bestAwake := -1, -1
	for try := 0; try < 24; try++ {
		working, awake := 0, 0
		for _, c := range in.Cities {
			h, _ := localHour(in.BaseOffset, float64(try), c.Offset)
			switch bandOf(h) {
			case "working":
				working++
				awake++
			case "awake":
				awake++
			}
		}
		if working > bestScore || (working == bestScore && awake > bestAwake) {
			bestScore, bestAwake, res.BestHour = working, awake, try
		}
	}
	res.BestWorking = bestScore
	switch {
	case res.WorkingCount == len(in.Cities):
		res.Verdict = "all"
	case res.WorkingCount*2 >= len(in.Cities):
		res.Verdict = "some"
	default:
		res.Verdict = "few"
	}
	if res.Verdict == "all" {
		res.Recommend = []string{"ok", "dst"}
	} else {
		res.Recommend = []string{"best", "dst"}
	}
	return res, nil
}

var demoInput = ConvertInput{BaseOffset: -3, Hour: 10, Cities: []CityInput{
	{"Sao Paulo", -3}, {"New York", -4}, {"Lisbon", 1}, {"Tokyo", 9},
}}

func demoResult() ConvertResult {
	r, _ := convertZones(demoInput)
	return r
}

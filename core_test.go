package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemo(t *testing.T) {
	r := demoResult()
	want := []int{10, 9, 14, 22}
	for i, c := range r.Cities {
		if c.LocalHour != want[i] {
			t.Fatalf("city %s hour %d, want %d", c.Name, c.LocalHour, want[i])
		}
	}
	if r.WorkingCount != 3 || r.Verdict != "some" {
		t.Fatalf("working=%d verdict=%s", r.WorkingCount, r.Verdict)
	}
	if r.BestWorking < 3 {
		t.Fatalf("bestWorking=%d", r.BestWorking)
	}
}

func TestDayShiftAndValidation(t *testing.T) {
	r, err := convertZones(ConvertInput{BaseOffset: 9, Hour: 2, Cities: []CityInput{{"Home", -3}}})
	if err != nil || r.Cities[0].DayShift != "prevDay" || r.Cities[0].LocalHour != 14 {
		t.Fatalf("shift=%+v err=%v", r.Cities, err)
	}
	if _, err := convertZones(ConvertInput{Hour: 25, Cities: []CityInput{{"X", 0}}}); err == nil {
		t.Fatal("expected hour validation error")
	}
	if _, err := convertZones(ConvertInput{Hour: 1}); err == nil {
		t.Fatal("expected cities validation error")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "Tokyo") {
		t.Fatal("chart not deterministic")
	}
}

func TestTrilingualPageAndReadmes(t *testing.T) {
	for _, needle := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"localStorage.getItem('ara1816-lang')||'en'", `"subtitle"`, "Faixas de relógio", "Bandas de reloj"} {
		if !strings.Contains(pagina, needle) {
			t.Fatalf("page missing %q", needle)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("missing %s", f)
		}
		if !strings.Contains(string(data), "README.pt-BR.md") || !strings.Contains(string(data), "assets/demo.gif") {
			t.Fatalf("%s missing links/demo", f)
		}
	}
}

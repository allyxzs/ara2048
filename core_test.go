package main

import (
	"os"
	"sort"
	"strings"
	"testing"
)

func TestDemoDeterministic(t *testing.T) {
	a, b := DemoResult(), DemoResult()
	if a.Summary.Count != 6 || a.Summary.Average != b.Summary.Average {
		t.Fatalf("demo not deterministic: %+v vs %+v", a.Summary, b.Summary)
	}
}

func TestBands(t *testing.T) {
	cases := map[float64]string{80: "excellent", 65: "good", 50: "watch", 49.9: "critical"}
	for score, want := range cases {
		if BandOf(score) != want {
			t.Errorf("BandOf(%v) = %s, want %s", score, BandOf(score), want)
		}
	}
}

func TestScoreBoundsAndInvalid(t *testing.T) {
	hi := map[string]any{"name": "hi"}
	lo := map[string]any{"name": "lo"}
	for _, m := range Metrics {
		hi[m.Key] = 100.0
		lo[m.Key] = 0.0
	}
	hs, err := ScoreItem(hi)
	if err != nil || hs.Score < 0 || hs.Score > 100 {
		t.Fatalf("hi score %v err %v", hs.Score, err)
	}
	ls, _ := ScoreItem(lo)
	if ls.Score == hs.Score {
		t.Fatal("hi and lo must differ")
	}
	if _, err := ScoreItem(map[string]any{"name": "x"}); err == nil {
		t.Fatal("missing metrics must error")
	}
	if _, err := Analyze(nil); err == nil {
		t.Fatal("empty items must error")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "#f472b6") {
		t.Fatal("grafico must be deterministic with accent")
	}
}

func TestI18nSameKeys(t *testing.T) {
	keys := func(lang string) []string {
		out := []string{}
		for k, v := range I18N[lang] {
			if v == "" {
				t.Errorf("empty %s.%s", lang, k)
			}
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}
	en := strings.Join(keys("en"), ",")
	if strings.Join(keys("pt"), ",") != en || strings.Join(keys("es"), ",") != en {
		t.Fatal("i18n key sets differ")
	}
	html := PaginaHTML()
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara2048-lang", `<html lang="en">`} {
		if !strings.Contains(html, s) {
			t.Errorf("page missing %s", s)
		}
	}
}

func TestReadmesLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		if _, err := os.Stat(f); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	data, _ := os.ReadFile("README.md")
	if !strings.Contains(string(data), "README.pt-BR.md") || !strings.Contains(string(data), "README.es.md") {
		t.Fatal("README.md must link PT and ES")
	}
}

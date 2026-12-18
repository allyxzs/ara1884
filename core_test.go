package main

import (
	"math"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemoJournal(t *testing.T) {
	res := DemoResult()
	if res.Entries != 6 || res.Places != 3 || res.SpanDays != 11 {
		t.Fatalf("totals: %+v", res)
	}
	if res.TotalExpense != 239 || math.Abs(res.PerDay-21.727272) > 0.001 {
		t.Fatalf("expense %v per day %v", res.TotalExpense, res.PerDay)
	}
	if math.Abs(res.AverageRating-4.666666) > 0.001 {
		t.Fatalf("rating %v", res.AverageRating)
	}
	if res.TopPlace != "Lisbon" || res.TopCategory != "lodging" || res.Rows[0].Value != 148 {
		t.Fatalf("tops: %+v rows %+v", res, res.Rows)
	}
}

func TestBadDateRejected(t *testing.T) {
	bad := []byte(`{"entries":[{"date":"12/11/2026","place":"X","category":"food","expense":1,"rating":5}]}`)
	if _, err := Analyze(bad); err == nil {
		t.Fatal("expected date error")
	}
}

func TestAnalyzeRejectsEmpty(t *testing.T) {
	if _, err := Analyze([]byte(`{"entries":[]}`)); err == nil {
		t.Fatal("expected error")
	}
}

func TestTrilingualPageAndReadmes(t *testing.T) {
	sets := map[string]map[string]bool{}
	for _, lang := range []string{"en", "pt", "es"} {
		re := regexp.MustCompile(lang + `: \{([^}]*)\}`)
		m := re.FindStringSubmatch(pageHTML)
		if m == nil {
			t.Fatalf("missing dictionary %s", lang)
		}
		keys := map[string]bool{}
		for _, km := range regexp.MustCompile(`(\w+):`).FindAllStringSubmatch(m[1], -1) {
			keys[km[1]] = true
		}
		sets[lang] = keys
	}
	for k := range sets["en"] {
		if !sets["pt"][k] || !sets["es"][k] {
			t.Fatalf("key %s missing in pt/es", k)
		}
	}
	if len(sets["en"]) != len(sets["pt"]) || len(sets["en"]) != len(sets["es"]) {
		t.Fatal("dictionary sizes differ")
	}
	for _, s := range []string{"localStorage", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, s) {
			t.Fatalf("page missing %s", s)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(data), link) {
				t.Fatalf("%s missing link %s", f, link)
			}
		}
	}
}

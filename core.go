package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

type Row struct {
	Label  string  `json:"label"`
	Value  float64 `json:"value"`
	Status string  `json:"status"`
	Detail string  `json:"detail"`
}

type Result struct {
	Agent         string  `json:"agent"`
	Rows          []Row   `json:"rows"`
	Summary       string  `json:"summary"`
	Entries       int     `json:"entries"`
	Places        int     `json:"places"`
	TotalExpense  float64 `json:"total_expense"`
	SpanDays      int     `json:"span_days"`
	PerDay        float64 `json:"per_day"`
	AverageRating float64 `json:"average_rating"`
	TopPlace      string  `json:"top_place"`
	TopCategory   string  `json:"top_category"`
}

type Entry struct {
	Date     string  `json:"date"`
	Place    string  `json:"place"`
	Category string  `json:"category"`
	Expense  float64 `json:"expense"`
	Rating   int     `json:"rating"`
}

type journalInput struct {
	Entries []Entry `json:"entries"`
}

func Analyze(data []byte) (Result, error) {
	var in journalInput
	if err := json.Unmarshal(data, &in); err != nil {
		return Result{}, err
	}
	if len(in.Entries) == 0 {
		return Result{}, fmt.Errorf("no entries provided")
	}
	entries := append([]Entry(nil), in.Entries...)
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].Date < entries[j].Date })
	res := Result{Agent: "ara1884", Entries: len(entries)}
	type placeAgg struct {
		expense float64
		count   int
		ratings int
		first   string
		last    string
	}
	places := map[string]*placeAgg{}
	categories := map[string]float64{}
	var first, last time.Time
	ratingSum := 0
	for i, e := range entries {
		d, err := time.Parse("2006-01-02", e.Date)
		if err != nil {
			return Result{}, fmt.Errorf("entry %d: bad date %q", i, e.Date)
		}
		if i == 0 {
			first = d
		}
		last = d
		res.TotalExpense += e.Expense
		ratingSum += e.Rating
		categories[e.Category] += e.Expense
		p := places[e.Place]
		if p == nil {
			p = &placeAgg{first: e.Date}
			places[e.Place] = p
		}
		p.expense += e.Expense
		p.count++
		p.ratings += e.Rating
		p.last = e.Date
	}
	res.Places = len(places)
	res.SpanDays = int(last.Sub(first).Hours()/24) + 1
	res.PerDay = res.TotalExpense / float64(res.SpanDays)
	res.AverageRating = float64(ratingSum) / float64(len(entries))
	names := make([]string, 0, len(places))
	for name := range places {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		if places[names[i]].expense != places[names[j]].expense {
			return places[names[i]].expense > places[names[j]].expense
		}
		return names[i] < names[j]
	})
	res.TopPlace = names[0]
	for cat, v := range categories {
		if res.TopCategory == "" || v > categories[res.TopCategory] {
			res.TopCategory = cat
		}
	}
	for _, name := range names {
		p := places[name]
		avg := float64(p.ratings) / float64(p.count)
		status := "good"
		if avg < 4.5 {
			status = "warn"
		}
		if avg < 3.5 {
			status = "bad"
		}
		res.Rows = append(res.Rows, Row{
			Label:  name,
			Value:  p.expense,
			Status: status,
			Detail: fmt.Sprintf("%d entries, %s to %s, average rating %.2f", p.count, p.first, p.last, avg),
		})
	}
	var stamps []string
	for _, e := range entries {
		stamps = append(stamps, e.Date+" "+e.Place)
	}
	res.Summary = fmt.Sprintf("%d entries · %d places · total %.2f over %d days (%.2f/day) · average rating %.2f · top place %s · top category %s · stamps: %s",
		res.Entries, res.Places, res.TotalExpense, res.SpanDays, res.PerDay, res.AverageRating,
		res.TopPlace, res.TopCategory, strings.Join(stamps, " → "))
	return res, nil
}

const demoJSON = `{"entries": [{"date": "2026-11-02", "place": "Lisbon", "category": "lodging", "expense": 84, "rating": 5}, {"date": "2026-11-03", "place": "Lisbon", "category": "food", "expense": 46, "rating": 5}, {"date": "2026-11-05", "place": "Porto", "category": "transport", "expense": 38, "rating": 4}, {"date": "2026-11-06", "place": "Porto", "category": "culture", "expense": 22, "rating": 5}, {"date": "2026-11-09", "place": "Coimbra", "category": "food", "expense": 31, "rating": 4}, {"date": "2026-11-12", "place": "Lisbon", "category": "culture", "expense": 18, "rating": 5}]}`

func DemoResult() Result {
	res, err := Analyze([]byte(demoJSON))
	if err != nil {
		panic(err)
	}
	return res
}

func DemoText() string {
	res := DemoResult()
	var b strings.Builder
	b.WriteString("ARA 1884 — Travel Journal Keeper (demo, 2026-12-18)\n")
	for _, r := range res.Rows {
		fmt.Fprintf(&b, "- %-18s expense %6.2f  %-5s %s\n", r.Label, r.Value, r.Status, r.Detail)
	}
	b.WriteString(res.Summary + "\n")
	return b.String()
}

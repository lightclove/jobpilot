package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRank(t *testing.T) {
	p, _ := profile(t.TempDir())
	j := rankWith([]Job{{"ML Engineer", "https://hh.ru/vacancy/123", "", nil, 0}, {"Python Backend", "https://spb.hh.ru/vacancy/22?token=x", "", nil, 0}, {"Python", "https://hh.ru.example.org/vacancy/42", "", nil, 0}, {"Python", "javascript:alert(1)", "", nil, 0}, {"HTML", "https://hh.ru/vacancy/21", "", nil, 0}, {"Marketing", "https://hh.ru/vacancy/999", "", nil, 0}}, p)
	if len(j) != 2 || j[0].URL != "https://spb.hh.ru/vacancy/22" {
		t.Fatal(j)
	}
}
func TestJournal(t *testing.T) {
	t.Setenv("JOBPILOT_TOKEN", "")
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "drafts.json"), []byte(`[{"Question":"Docker?","Answer":"draft"}]`), 0600); err != nil {
		t.Fatal(err)
	}
	call := func(action, site, answer string) Reply {
		r, e := handle(d, Request{Action: action, Site: site, Question: " Docker? ", Answer: answer})
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	if call("ask", "A", "SECRET").Draft != "draft" {
		t.Fatal("draft")
	}
	call("save", "A", "old")
	call("save", "A", "mine")
	if call("ask", "A", "").Draft != "mine" || call("ask", "B", "").Draft != "draft" {
		t.Fatal("scope")
	}
	call("stop", "A", "SECRET")
	b, _ := os.ReadFile(filepath.Join(d, "events.jsonl"))
	if strings.Contains(string(b), "SECRET") {
		t.Fatal("leak")
	}
}

func TestProfileAndHistory(t *testing.T) {
	d := t.TempDir()
	p := Profile{Topics: []Topic{{Name: "Containers", Terms: []string{"docker", "контейнеризация"}, Weight: 2, Answer: "Example."}}}
	if suggest("Контейнеризация?", p) != "Example." || suggest("Unknown", p) != "" {
		t.Fatal("suggestion")
	}
	jobs := []Job{{Title: "Engineer", Description: "Docker", URL: "https://hh.ru/vacancy/1"}, {Title: "Developer", URL: "https://hh.ru/vacancy/2"}}
	if len(rankWith(jobs, p)) != 1 || len(rankWith(jobs, p, 0, 0.8)) != 2 {
		t.Fatal("ranking")
	}
	if cosine([]float64{1, 0}, []float64{1, 0}) != 1 || cosine(nil, nil) != 0 {
		t.Fatal("cosine")
	}
	_, e := handle(d, Request{Action: "track", Site: jobs[0].URL + "?secret=1", Reason: "Отклик"})
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(d, "applications.jsonl"))
	if e != nil || strings.Contains(string(b), "secret") {
		t.Fatal("history")
	}
}

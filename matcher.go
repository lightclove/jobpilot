package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

type Topic struct {
	Name   string
	Terms  []string
	Weight int
	Answer string
}
type Profile struct {
	Summary, Model string
	Search         string
	Topics         []Topic
}

func profile(dir string) (Profile, error) {
	var p Profile
	b, e := os.ReadFile(filepath.Join(dir, "profile.json"))
	if os.IsNotExist(e) {
		return Profile{"", "", "Python OR FastAPI OR Backend OR ML", []Topic{
			{"Python", []string{"python", "питон", "fastapi", "django"}, 3, ""},
			{"Backend", []string{"backend", "back end", "бэкенд", "бекенд", "server side"}, 2, ""},
			{"ML", []string{"ml", "machine learning", "машинное обучение", "computer vision", "ai", "llm", "rag", "nlp"}, 2, ""},
			{"Go", []string{"golang", "go"}, 1, ""},
		}}, nil
	}
	if e != nil {
		return p, e
	}
	e = json.Unmarshal(b, &p)
	return p, e
}
func words(s string) string {
	return " " + strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '+' && r != '#' }), " ") + " "
}
func matches(text string, t Topic) bool {
	for _, term := range t.Terms {
		if k := words(term); k != "  " && strings.Contains(text, k) {
			return true
		}
	}
	return false
}
func suggest(q string, p Profile) string {
	var answers []string
	for _, t := range p.Topics {
		if strings.TrimSpace(t.Answer) != "" && matches(words(q), t) {
			answers = append(answers, t.Answer)
			if len(answers) == 2 {
				break
			}
		}
	}
	return strings.Join(answers, " ")
}

var vacancy = regexp.MustCompile(`^https://(?:[a-z0-9-]+\.)*hh\.ru/vacancy/([0-9]+)/?(?:[?#].*)?$`)

func rankWith(jobs []Job, p Profile, scores ...float64) []Job {
	seen := map[string]bool{}
	var result []Job
	for i, j := range jobs {
		m := vacancy.FindStringSubmatch(j.URL)
		if m == nil || seen[m[1]] {
			continue
		}
		j.Score = 0
		j.Matches = nil
		title, body := words(j.Title), words(j.Description)
		for _, t := range p.Topics {
			factor := 0
			if matches(title, t) {
				factor = 3
			} else if matches(body, t) {
				factor = 1
			}
			if factor > 0 {
				j.Score += factor * t.Weight
				j.Matches = append(j.Matches, t.Name)
			}
		}
		if i < len(scores) && scores[i] >= 0.55 {
			j.Score += int(scores[i] * 10)
			j.Matches = append(j.Matches, "по смыслу")
		}
		if j.Score <= 0 {
			continue
		}
		seen[m[1]] = true
		j.URL = strings.SplitN(strings.SplitN(j.URL, "?", 2)[0], "#", 2)[0]
		j.Description = ""
		result = append(result, j)
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].Score > result[j].Score })
	if len(result) > 30 {
		return result[:30]
	}
	return result
}

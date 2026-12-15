package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Job struct {
	Title, URL, Description string
	Matches                 []string
	Score                   int
}
type Request struct {
	Action, Site, Question, Answer, Reason string
	Jobs                                   []Job
}
type Reply struct {
	Jobs                  []Job
	Draft, Source, Status string
}
type Pair struct{ Question, Answer string }
type Event struct {
	At                                     time.Time
	Action, Site, Question, Answer, Reason string
}

func norm(s string) string { return strings.Join(strings.Fields(s), " ") }

func notify(reason string) string {
	token, id := os.Getenv("JOBPILOT_TOKEN"), os.Getenv("JOBPILOT_CHAT_ID")
	if token == "" || !regexp.MustCompile(`^[1-9][0-9]*$`).MatchString(id) {
		return "Telegram не настроен"
	}
	client := http.Client{Timeout: 6 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, e := client.PostForm("https://api.telegram.org/bot"+token+"/sendMessage", url.Values{"chat_id": {id}, "text": {"JobPilot • " + reason + " • Проверьте вкладку вручную."}})
	if e == nil {
		defer r.Body.Close()
		var result struct{ Ok bool }
		if json.NewDecoder(r.Body).Decode(&result) == nil && result.Ok {
			return "Уведомление отправлено"
		}
	}
	return "Ошибка Telegram"
}
func handle(dir string, r Request) (Reply, error) {
	var res Reply
	if r.Action == "rank" || r.Action == "search" {
		p, e := profile(dir)
		if e != nil {
			return res, e
		}
		res.Status = p.Search
		if r.Action == "rank" {
			res.Status = ""
			var scores []float64
			if p.Model != "" && p.Summary != "" {
				scores, e = semantic(r.Jobs, p, localModel())
				if e != nil {
					res.Status = "Модель недоступна. Поиск по темам"
				}
			}
			res.Jobs = rankWith(r.Jobs, p, scores...)
		}
		return res, nil
	}
	if r.Action == "track" {
		return track(dir, r)
	}
	if r.Action != "ask" && r.Action != "save" && r.Action != "stop" {
		return res, errors.New("action")
	}
	r.Question = norm(r.Question)
	if r.Action == "stop" {
		r.Question = ""
		r.Reason = "Проверка доступа"
	} else if r.Question == "" || len(r.Question) > 12000 {
		return res, errors.New("question")
	}
	if r.Action != "save" {
		r.Answer = ""
	} else if norm(r.Answer) == "" {
		return res, errors.New("empty")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return res, err
	}
	path := filepath.Join(dir, "events.jsonl")
	if r.Action == "ask" {
		b, e := os.ReadFile(path)
		if e != nil && !os.IsNotExist(e) {
			return res, e
		}
		for _, line := range bytes.Split(b, []byte("\n")) {
			var ev Event
			if len(line) == 0 {
				continue
			}
			if e := json.Unmarshal(line, &ev); e != nil {
				return res, e
			}
			if ev.Action == "save" && ev.Question == r.Question && ev.Site == r.Site {
				res.Draft = ev.Answer
				res.Source = "Ваш сохранённый ответ"
			}
		}
		if res.Draft == "" {
			var pairs []Pair
			b, e = os.ReadFile(filepath.Join(dir, "drafts.json"))
			if e == nil {
				if err := json.Unmarshal(b, &pairs); err != nil {
					return res, err
				}
			} else if !os.IsNotExist(e) {
				return res, e
			}
			for _, p := range pairs {
				if norm(p.Question) == r.Question {
					res.Draft = p.Answer
					res.Source = "Черновик • проверьте факты"
				}
			}
		}
	}
	if r.Action == "ask" && res.Draft == "" {
		p, e := profile(dir)
		if e != nil {
			return res, e
		}
		res.Draft = suggest(r.Question, p)
		if res.Draft != "" {
			res.Source = "Из профиля • проверьте ответ"
		}
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		return res, e
	}
	e = json.NewEncoder(f).Encode(Event{time.Now().UTC(), r.Action, r.Site, r.Question, r.Answer, r.Reason})
	ce := f.Close()
	if e != nil {
		return res, e
	}
	if ce != nil {
		return res, ce
	}
	if r.Action == "stop" {
		res.Status = notify("Проверка доступа")
	} else if r.Action == "ask" && res.Source != "Ваш сохранённый ответ" {
		res.Status = notify("Нужен ответ")
	} else {
		res.Status = "Записано локально"
	}
	return res, nil
}
func run(dir string) Reply {
	var n uint32
	var req Request
	if binary.Read(os.Stdin, binary.LittleEndian, &n) == nil && n <= 512000 {
		b := make([]byte, n)
		if _, e := io.ReadFull(os.Stdin, b); e == nil && json.Unmarshal(b, &req) == nil {
			if res, e := handle(dir, req); e == nil {
				return res
			}
		}
	}
	return Reply{Status: "Ошибка данных или журнала"}
}
func main() {
	exe, _ := os.Executable()
	dir := filepath.Join(filepath.Dir(exe), "private")
	b, _ := json.Marshal(run(dir))
	binary.Write(os.Stdout, binary.LittleEndian, uint32(len(b)))
	os.Stdout.Write(b)
}

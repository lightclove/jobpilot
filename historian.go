package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

func track(dir string, r Request) (Reply, error) {
	m := vacancy.FindStringSubmatch(r.Site)
	if m == nil {
		return Reply{}, errors.New("invalid vacancy")
	}
	switch r.Reason {
	case "Сохранена", "Отклик", "Интервью", "Отказ", "Оффер":
	default:
		return Reply{}, errors.New("invalid status")
	}
	if e := os.MkdirAll(dir, 0700); e != nil {
		return Reply{}, e
	}
	f, e := os.OpenFile(filepath.Join(dir, "applications.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		return Reply{}, e
	}
	defer f.Close()
	e = json.NewEncoder(f).Encode(Event{At: time.Now().UTC(), Action: "track", Site: "https://hh.ru/vacancy/" + m[1], Reason: r.Reason})
	return Reply{Status: "Статус записан • " + r.Reason}, e
}

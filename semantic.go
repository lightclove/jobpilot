package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"time"
)

func cosine(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0
	}
	var ab, aa, bb float64
	for i, x := range a {
		ab += x * b[i]
		aa += x * x
		bb += b[i] * b[i]
	}
	if aa == 0 || bb == 0 {
		return 0
	}
	return ab / math.Sqrt(aa*bb)
}
func semantic(jobs []Job, p Profile, client *http.Client) ([]float64, error) {
	input := []string{p.Summary}
	for _, j := range jobs {
		input = append(input, j.Title+" "+j.Description)
	}
	b, e := json.Marshal(map[string]any{"model": p.Model, "input": input})
	if e != nil {
		return nil, e
	}
	r, e := client.Post("http://127.0.0.1:11434/api/embed", "application/json", bytes.NewReader(b))
	if e != nil {
		return nil, e
	}
	defer r.Body.Close()
	var data struct{ Embeddings [][]float64 }
	if r.StatusCode != 200 || json.NewDecoder(io.LimitReader(r.Body, 32<<20)).Decode(&data) != nil || len(data.Embeddings) != len(input) {
		return nil, errors.New("embedding response")
	}
	var scores []float64
	for _, v := range data.Embeddings[1:] {
		scores = append(scores, cosine(data.Embeddings[0], v))
	}
	return scores, nil
}
func localModel() *http.Client {
	return &http.Client{Timeout: 15 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

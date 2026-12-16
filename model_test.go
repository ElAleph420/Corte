package main

import (
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func studio(t *testing.T) *Studio { s, e := load(t.TempDir()); must(t, e); return s }
func create(t *testing.T, s *Studio, k int) string {
	must(t, s.change(Action{Rev: s.rev, Op: "create", Kind: k, Steps: templates[k], Name: "Proyecto"}))
	return s.book.Projects[0].ID
}
func TestFlows(t *testing.T) {
	for k, template := range templates {
		s := studio(t)
		id := create(t, s, k)
		action := func(op string, idx int, amount int64) error {
			return s.change(Action{Op: op, Rev: s.rev, ID: id, Index: idx, Amount: amount})
		}
		if action("finish", 0, 90) == nil || action("done", 2, 0) == nil {
			t.Fatal("out of order")
		}
		for i, key := range template {
			p := s.book.find(id)
			if p.Steps[p.next()].Key != key || quote(p) != nil {
				t.Fatal("incorrect phase or premature quote")
			}
			if key == 9 {
				if action("finish", i, 0) == nil {
					t.Fatal("missing duration")
				}
				must(t, action("finish", i, 90))
				break
			}
			must(t, action("done", i, 0))
		}
		if quote(s.book.find(id)) == nil {
			t.Fatal("quote missing")
		}
		must(t, action("publish", 0, 0))
		if s.book.find(id).Status != published || quote(s.book.find(id)) == nil {
			t.Fatal("published quote")
		}
		must(t, action("reopen", 0, 0))
		must(t, action("back", 0, 0))
		if s.book.find(id).next() != len(template)-2 {
			t.Fatal("wrong undo")
		}
	}
}
func TestTimerSwitchAndExit(t *testing.T) {
	s := studio(t)
	id := create(t, s, 0)
	b := create(t, s, 1)
	if !s.observe("45") || s.observe("45") {
		t.Fatal("launch transition")
	}
	must(t, s.change(Action{Rev: s.rev, ID: id, Op: "start"}))
	s.tick(s.last.Add(3200 * time.Millisecond))
	must(t, s.change(Action{Rev: s.rev, ID: id, Op: "done", Index: 0}))
	s.tick(s.last.Add(2 * time.Second))
	must(t, s.change(Action{Rev: s.rev, ID: b, Op: "start"}))
	s.tick(s.last.Add(8 * time.Second))
	if s.observe("") || s.book.running() != nil {
		t.Fatal("did not pause")
	}
	s.tick(s.last.Add(time.Hour))
	p := s.book.find(id)
	if p.Status != paused || p.Steps[0].Ms != 3200 || p.Steps[1].Ms != 2000 || s.book.find(b).Steps[0].Ms != 8000 {
		t.Fatal("drift or double counted")
	}
	if !s.observe("56") || s.book.running() != nil {
		t.Fatal("unwanted restart")
	}
	must(t, s.change(Action{Rev: s.rev, ID: b, Op: "start"}))
	s.tick(s.last.Add(time.Hour))
	if s.book.running() != nil || s.book.find(b).Steps[0].Ms != 8000 {
		t.Fatal("sleep")
	}
}
func TestPricing(t *testing.T) {
	s := studio(t)
	id := create(t, s, 2)
	// 30 minutes at 15/h, 90 minutes at 20/h. Effects omitted.
	must(t, s.change(Action{Rev: s.rev, Op: "steps", ID: id, Steps: []int{0, 2, 4, 9}}))
	for i, ms := range []int64{1800000, 5400000, 120000} {
		must(t, s.change(Action{Rev: s.rev, ID: id, Op: "time", Index: i, Amount: ms}))
		op := "done"
		if i == 2 {
			op = "skip"
		}
		must(t, s.change(Action{Rev: s.rev, ID: id, Op: op, Index: i}))
	}
	must(t, s.change(Action{Rev: s.rev, ID: id, Op: "finish", Amount: 90}))
	q := quote(s.book.find(id))
	if q.Hour != 3750 || q.Minute != 1050 || q.Lines[2] != (Price{}) {
		t.Fatal(q)
	}
	newRates := slices.Clone(s.book.Rates)
	newRates[0].Hour = 7500
	must(t, s.change(Action{Rev: s.rev, Op: "rates", Rates: newRates}))
	if quote(s.book.find(id)).Hour != 3750 {
		t.Fatal("retroactive pricing")
	}
}
func TestSaveRecover(t *testing.T) {
	dir := t.TempDir()
	s, e := load(dir)
	must(t, e)
	id := create(t, s, 1)
	must(t, s.change(Action{Rev: s.rev, ID: id, Op: "start"}))
	for range 24 {
		s.tick(s.last.Add(time.Second))
	}
	c, e := load(dir)
	must(t, e)
	if c.book.find(id).Steps[0].Ms != 20000 || c.book.running() != nil {
		t.Fatal("crash checkpoint")
	}
	must(t, c.change(Action{Rev: c.rev, ID: id, Op: "note", Note: "avión 🎵"}))
	d, e := load(dir)
	must(t, e)
	if d.book.find(id).Note != "avión 🎵" {
		t.Fatal("note persistence")
	}
	must(t, os.WriteFile(d.path, []byte("!!!"), 0600))
	d, e = load(dir)
	must(t, e)
	if d.book.find(id) == nil {
		t.Fatal("recovery")
	}
}
func TestValidation(t *testing.T) {
	s := studio(t)
	id := create(t, s, 1)
	must(t, s.change(Action{Rev: s.rev, ID: id, Op: "drop"}))
	if s.change(Action{Rev: s.rev, ID: id, Op: "start"}) == nil {
		t.Fatal("started abandoned")
	}
	must(t, s.change(Action{Rev: s.rev, ID: id, Op: "recover"}))
	bad := s.book.clone()
	bad.Projects[0].Steps[0].Key = 200
	if s.change(Action{Rev: s.rev, Op: "restore", Data: &bad}) == nil {
		t.Fatal("invalid import")
	}
	if s.change(Action{Rev: 0, ID: id, Op: "start"}) == nil {
		t.Fatal("stale revision")
	}
	if s.change(Action{Rev: s.rev, ID: id, Op: "steps", Steps: []int{0, 4, 2, 9}}) == nil {
		t.Fatal("bad order")
	}
	if s.book.find(id).Status != paused {
		t.Fatal("corrupt")
	}
}
func TestHTTP(t *testing.T) {
	s := studio(t)
	h := s.handler("127.0.0.1:8080", "token")
	for _, test := range []struct {
		host, key, origin string
		code              int
	}{{"localhost", "token", "", 403}, {"127.0.0.1:8080", "", "", 403}, {"127.0.0.1:8080", "token", "https://example.org", 403}, {"127.0.0.1:8080", "token", "", 200}} {
		r := httptest.NewRequest("POST", "http://"+test.host+"/api", strings.NewReader(`{"Op":"state"}`))
		r.Header.Set("X-Corte", test.key)
		r.Header.Set("Origin", test.origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != test.code {
			t.Fatal(w.Code)
		}
	}
}

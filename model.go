package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

const (
	planned   = "Planificado"
	active    = "En producción"
	paused    = "En pausa"
	finished  = "Finalizado"
	published = "Publicado"
	dropped   = "Abandonado"
)

var phaseNames = []string{"Corte bruto", "Estructura musical", "Montaje", "Música", "Efectos", "Subtítulos", "Color", "Sonido", "Revisión", "Renderizado"}
var types = []string{"Montaje musical", "Montaje gaming", "Vídeo corto"}
var templates = [][]int{{0, 1, 2, 4, 6, 7, 8, 9}, {0, 2, 3, 4, 5, 7, 8, 9}, {0, 2, 4, 5, 7, 9}}
var statuses = []string{planned, active, paused, finished, published, dropped}

type Price struct{ Hour, Minute int64 } // cents per hour worked and per minute delivered
type Phase struct {
	Key    int
	Result string
	Ms     int64
}
type Project struct {
	ID, Name, Status, Note string
	Kind                   int
	Steps                  []Phase
	Seconds                int64
	Prices                 []Price
	Updated                int64
}
type Book struct {
	Version  int
	Projects []*Project
	Rates    []Price
}

func initial() Book {
	return Book{1, []*Project{}, []Price{{1500, 200}, {1800, 150}, {2000, 500}, {1800, 100}, {3000, 600}, {2000, 300}, {2500, 300}, {2000, 200}, {1500, 50}, {0, 0}}}
}
func token() string {
	var b [16]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b[:])
}
func (p *Project) next() int {
	for i, s := range p.Steps {
		if s.Result == "" {
			return i
		}
	}
	return len(p.Steps)
}
func (p *Project) closed() bool { return p.Status == finished || p.Status == published }
func (b *Book) find(id string) *Project {
	for _, p := range b.Projects {
		if p.ID == id {
			return p
		}
	}
	return nil
}
func (b *Book) running() *Project {
	for _, p := range b.Projects {
		if p.Status == active {
			return p
		}
	}
	return nil
}
func (b *Book) stop() bool {
	if p := b.running(); p != nil {
		p.Status = paused
		p.Updated = time.Now().UnixMilli()
		return true
	}
	return false
}
func validRates(r []Price) bool {
	if len(r) != len(phaseNames) {
		return false
	}
	for _, v := range r {
		if v.Hour < 0 || v.Minute < 0 || v.Hour > 1000000 || v.Minute > 1000000 {
			return false
		}
	}
	return true
}

var invalid = errors.New("Revisa los datos. El formato o el orden de las fases no es válido.")

func (b Book) validate() error {
	if b.Version != 1 || b.Projects == nil || !validRates(b.Rates) {
		return invalid
	}
	ids := map[string]bool{}
	running := false
	for _, p := range b.Projects {
		if p == nil || ids[p.ID] || len(p.ID) != 32 || p.Kind < 0 || p.Kind >= len(types) || !slices.Contains(statuses, p.Status) || strings.TrimSpace(p.Name) == "" || len(p.Name) > 500 || len(p.Note) > 40000 {
			return invalid
		}
		if _, e := hex.DecodeString(p.ID); e != nil {
			return invalid
		}
		ids[p.ID] = true
		if p.Status == active {
			if running {
				return invalid
			}
			running = true
		}
		if p.closed() {
			if p.Seconds <= 0 || p.Seconds > 3599999 || !validRates(p.Prices) {
				return invalid
			}
		} else if p.Seconds != 0 || len(p.Prices) != 0 {
			return invalid
		}
		if len(p.Steps) < 3 || p.Steps[0].Key != 0 || p.Steps[len(p.Steps)-1].Key != 9 {
			return invalid
		}
		last := -1
		pending := false
		montage := false
		for _, s := range p.Steps {
			if s.Key <= last || s.Key >= len(phaseNames) || s.Ms < 0 || s.Ms > 35999999999 {
				return invalid
			}
			last = s.Key
			if last == 2 {
				montage = true
			}
			if s.Result == "" {
				pending = true
				continue
			}
			if pending || (s.Result != "done" && s.Result != "skip") || (s.Result == "skip" && last == 9) {
				return invalid
			}
		}
		if !montage || p.closed() == pending {
			return invalid
		}
	}
	return nil
}

type Action struct {
	Op, ID, Name, Note string
	Rev                int
	Kind, Index        int
	Steps              []int
	Rates              []Price
	Amount             int64
	Data               *Book
}

func (b Book) clone() Book {
	v, _ := json.Marshal(b)
	var dup Book
	json.Unmarshal(v, &dup)
	return dup
}
func (p *Project) setSteps(keys []int) error {
	var steps []Phase
	for _, key := range keys {
		s := Phase{Key: key}
		for _, prev := range p.Steps {
			if prev.Key == key {
				s = prev
				break
			}
		}
		steps = append(steps, s)
	}
	for _, s := range p.Steps {
		if !slices.Contains(keys, s.Key) && (s.Result != "" || s.Ms != 0) {
			return errors.New("Conserva las fases ya trabajadas. Puedes omitirlas en la lista.")
		}
	}
	p.Steps = steps
	return nil
}

// apply runs on a private copy. A failed operation never changes the saved book.
func (b *Book) apply(a Action) error {
	switch a.Op {
	case "restore":
		if a.Data == nil || a.Data.validate() != nil {
			return invalid
		}
		*b = *a.Data
		b.stop()
		return nil
	case "rates":
		if !validRates(a.Rates) {
			return invalid
		}
		b.Rates = a.Rates
		return nil
	case "create":
		p := &Project{ID: token(), Name: strings.TrimSpace(a.Name), Kind: a.Kind, Status: planned, Updated: time.Now().UnixMilli()}
		if err := p.setSteps(a.Steps); err != nil {
			return err
		}
		b.Projects = append([]*Project{p}, b.Projects...)
		return b.validate()
	}
	p := b.find(a.ID)
	if p == nil {
		return invalid
	}
	p.Updated = time.Now().UnixMilli()
	n := p.next()
	if p.closed() && a.Op != "publish" && a.Op != "reopen" && a.Op != "note" && a.Op != "rename" && a.Op != "delete" {
		return errors.New("Reabre el proyecto para editarlo.")
	}
	if p.Status == dropped && !slices.Contains([]string{"recover", "rename", "note", "delete"}, a.Op) {
		return invalid
	}
	switch a.Op {
	case "rename":
		p.Name = strings.TrimSpace(a.Name)
	case "note":
		p.Note = a.Note
	case "steps":
		if err := p.setSteps(a.Steps); err != nil {
			return err
		}
	case "start":
		if p.Status == active {
			return invalid
		}
		b.stop()
		p.Status = active
	case "pause":
		if p.Status != active {
			return invalid
		}
		p.Status = paused
	case "drop":
		p.Status = dropped
	case "recover":
		if p.Status != dropped {
			return invalid
		}
		p.Status = paused
	case "delete":
		b.Projects = slices.DeleteFunc(b.Projects, func(q *Project) bool { return q == p })
	case "done", "skip":
		if a.Index != n || n >= len(p.Steps)-1 {
			return invalid
		}
		p.Steps[n].Result = a.Op
		if p.Status == planned {
			p.Status = paused
		}
	case "back":
		if n == 0 {
			return invalid
		}
		p.Steps[n-1].Result = ""
	case "time":
		if a.Index < 0 || a.Index > n || a.Index >= len(p.Steps) || p.Status == active {
			return invalid
		}
		p.Steps[a.Index].Ms = a.Amount
	case "finish":
		if n != len(p.Steps)-1 {
			return invalid
		}
		if a.Amount < 1 || a.Amount > 3599999 {
			return errors.New("Introduce una duración final de al menos un segundo.")
		}
		p.Steps[n].Result = "done"
		p.Status = finished
		p.Seconds = a.Amount
		p.Prices = slices.Clone(b.Rates)
	case "publish":
		if !p.closed() {
			return invalid
		}
		if p.Status == finished {
			p.Status = published
		} else {
			p.Status = finished
		}
	case "reopen":
		if !p.closed() {
			return invalid
		}
		p.Status = paused
		p.Seconds = 0
		p.Prices = nil
		p.Steps[n-1].Result = ""
	default:
		return fmt.Errorf("Operación desconocida.")
	}
	return b.validate()
}

type Quote struct {
	Hour, Minute int64
	Lines        []Price
}

func quote(p *Project) *Quote {
	if !p.closed() {
		return nil
	}
	q := &Quote{}
	for _, s := range p.Steps {
		r := Price{}
		if s.Result == "done" {
			rate := p.Prices[s.Key]
			r.Hour = (rate.Hour*s.Ms + 1800000) / 3600000
			r.Minute = (rate.Minute*p.Seconds + 30) / 60
		}
		q.Lines = append(q.Lines, r)
		q.Hour += r.Hour
		q.Minute += r.Minute
	}
	return q
}

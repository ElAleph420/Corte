package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed ui/*
var assets embed.FS

type Studio struct {
	sync.Mutex
	book                           Book
	path, resolve, warning, reason string
	rev                            int
	last, flush                    time.Time
	residue                        time.Duration
}

func atomicWrite(path string, b []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".corte-*.tmp")
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, e = f.Write(b); e == nil {
		e = f.Sync()
	}
	c := f.Close()
	if e != nil {
		return e
	}
	if c != nil {
		return c
	}
	return os.Rename(tmp, path)
}
func readBook(path string) (Book, error) {
	var b Book
	v, e := os.ReadFile(path)
	if e != nil {
		return b, e
	}
	if json.Unmarshal(v, &b) != nil || b.validate() != nil {
		return b, invalid
	}
	return b, nil
}
func load(dir string) (*Studio, error) {
	now := time.Now()
	s := &Studio{path: filepath.Join(dir, "proyectos.json"), last: now, flush: now, rev: 1}
	b, err := readBook(s.path)
	if err != nil {
		prev, e := readBook(s.path + ".bak")
		if e == nil {
			if !os.IsNotExist(err) {
				if er := os.Rename(s.path, s.path+fmt.Sprint(".dañado-", now.Unix())); er != nil {
					return nil, er
				}
			}
			b = prev
			s.reason = "Se ha recuperado la copia anterior del archivo de proyectos."
		} else if os.IsNotExist(err) && os.IsNotExist(e) {
			b = initial()
		} else {
			return nil, fmt.Errorf("No se pueden leer los datos. Se conservan en %s. Revisa las copias antes de continuar. %v", dir, err)
		}
	}
	if b.stop() {
		s.reason = "Sesión interrumpida. El proyecto quedó en pausa en el último guardado."
	}
	s.book = b
	return s, s.save(b, false)
}
func (s *Studio) save(b Book, backup bool) error {
	if backup {
		raw, e := os.ReadFile(s.path)
		if e != nil {
			return e
		}
		if e = atomicWrite(s.path+".bak", raw); e != nil {
			return e
		}
	}
	v, e := json.Marshal(b)
	if e != nil {
		return e
	}
	return atomicWrite(s.path, v)
}
func (s *Studio) checkpoint() {
	if err := s.save(s.book, true); err != nil {
		if s.book.stop() {
			s.rev++
		}
		s.warning = "No se ha podido guardar. Comprueba el espacio disponible. " + err.Error()
	} else {
		s.flush = s.last
		s.warning = ""
	}
}
func (s *Studio) pause(reason string) {
	if s.book.stop() {
		s.rev++
		s.reason = reason
		s.checkpoint()
	}
}
func (s *Studio) tick(now time.Time) {
	span := now.Sub(s.last) + s.residue
	elapsed := span.Milliseconds()
	s.residue = 0
	wall := now.UnixMilli() - s.last.UnixMilli()
	s.last = now
	if p := s.book.running(); p != nil {
		if elapsed > 10000 || wall > 10000 || elapsed < 0 {
			s.pause("El equipo se suspendió o el reloj cambió. Proyecto en pausa.")
			return
		}
		s.residue = span % time.Millisecond
		p.Steps[p.next()].Ms += elapsed
		if now.Sub(s.flush) >= 10*time.Second {
			s.checkpoint()
		}
	} else if s.warning != "" {
		s.checkpoint()
	}
}
func (s *Studio) observe(pid string) bool {
	if s.resolve == pid {
		return false
	}
	if s.resolve != "" {
		s.pause("DaVinci Resolve se cerró. El proyecto activo se ha puesto en pausa.")
	}
	s.resolve = pid
	return pid != ""
}
func (s *Studio) change(a Action) error {
	if a.Rev != s.rev {
		return errors.New("El proyecto cambió en otra ventana o quedó en pausa. Comprueba el estado y vuelve a intentarlo.")
	}
	copy := s.book.clone()
	if e := copy.apply(a); e != nil {
		return e
	}
	if a.Op == "restore" || a.Op == "delete" {
		old, _ := json.Marshal(s.book)
		if e := atomicWrite(s.path+fmt.Sprint(".copia-", time.Now().UnixMilli(), ".json"), old); e != nil {
			return e
		}
	}
	if e := s.save(copy, true); e != nil {
		return fmt.Errorf("No se ha podido guardar el cambio. %v", e)
	}
	s.rev++
	s.book = copy
	s.warning = ""
	s.reason = ""
	s.flush = s.last
	return nil
}
func (s *Studio) handler(host, key string) http.Handler {
	dir, _ := fs.Sub(assets, "ui")
	web := http.FileServer(http.FS(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'; object-src 'none'")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")
		if r.Host != host || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+host) {
			http.Error(w, "Origen no válido", 403)
			return
		}
		if r.URL.Path != "/api" {
			if r.Method != "GET" || strings.Contains(r.URL.Path, "..") {
				http.NotFound(w, r)
				return
			}
			switch filepath.Ext(r.URL.Path) {
			case ".js":
				h.Set("Content-Type", "text/javascript; charset=utf-8")
			case ".css":
				h.Set("Content-Type", "text/css; charset=utf-8")
			case ".svg":
				h.Set("Content-Type", "image/svg+xml")
			case ".ttf":
				h.Set("Content-Type", "font/ttf")
			}
			web.ServeHTTP(w, r)
			return
		}
		if r.Header.Get("X-Corte") != key || r.Method != "POST" {
			http.Error(w, "Abre Corte desde el acceso directo.", 403)
			return
		}
		var a Action
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<20)).Decode(&a) != nil {
			http.Error(w, "Datos no válidos o copia de más de 32 MB.", 400)
			return
		}
		s.Lock()
		defer s.Unlock()
		s.tick(time.Now())
		var e error
		switch a.Op {
		case "state":
		case "folder":
			e = openFolder(filepath.Dir(s.path))
		case "startup":
			e = startup(a.Amount == 1)
		case "export":
			h.Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(s.book)
			return
		default:
			e = s.change(a)
		}
		if e != nil {
			http.Error(w, e.Error(), 409)
			return
		}
		quotes := make(map[string]*Quote)
		for _, p := range s.book.Projects {
			if p.closed() {
				quotes[p.ID] = quote(p)
			}
		}
		h.Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"Book": s.book, "Quotes": quotes, "Phases": phaseNames, "Types": types, "Templates": templates, "Statuses": statuses, "Rev": s.rev, "Resolve": s.resolve != "", "Warning": s.warning, "Message": s.reason, "Startup": autoOn()})
	})
}
func serve(dir string, watch bool) error {
	release, e := instance(dir, watch)
	if e != nil || release == nil {
		return e
	}
	defer release()
	s, e := load(dir)
	if e != nil {
		return e
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}
	host, key := l.Addr().String(), token()
	url := "http://" + host + "/#" + key
	server := http.Server{Handler: s.handler(host, key), ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 25 * time.Second, WriteTimeout: 25 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	go server.Serve(l)
	defer server.Close()
	show := func(focus bool) {
		if err := openApp(url, focus); err != nil {
			notify(err.Error())
		}
	}
	pid, _ := resolvePID()
	s.resolve = pid
	if !watch || pid != "" {
		go show(!watch)
	}
	stop := make(chan struct{})
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				id, err := resolvePID()
				s.Lock()
				s.tick(time.Now())
				launch := false
				if err == nil {
					launch = s.observe(id)
				}
				s.Unlock()
				// Resolve solo abre la ventana si falta. Traerla al frente queda para quien la pide.
				asked := os.Remove(filepath.Join(dir, "abrir")) == nil
				if asked || launch {
					go show(asked)
				}
			}
		}
	}()
	waitForExit(func() { show(true) }, func() { s.Lock(); defer s.Unlock(); s.tick(time.Now()); s.pause("Corte se ha cerrado.") })
	close(stop)
	s.Lock()
	s.tick(time.Now())
	s.pause("Corte se ha cerrado.")
	s.Unlock()
	return nil
}
func main() {
	dir, watch, err := setup()
	if err == nil && dir != "" {
		err = serve(dir, watch)
	}
	if err != nil {
		notify(err.Error())
	}
}

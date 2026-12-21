package main

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

//go:embed index.html
var page []byte

//go:embed logo.png
var logo []byte

func token() string {
	var b [32]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b[:])
}

type app struct {
	mu           sync.Mutex
	host, secret string
	last         time.Time
	plan         *Plan
	stop         chan struct{}
}

func (s *app) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if r.Host != s.host {
		http.Error(w, "Forbidden", 403)
		return
	}
	if r.Method == "GET" {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
		case "/logo.png":
			w.Header().Set("Content-Type", "image/png")
			w.Write(logo)
		default:
			http.NotFound(w, r)
		}
		return
	}
	if r.Method != "POST" || r.Header.Get("Origin") != "http://"+s.host || r.Header.Get("X-Session") != s.secret {
		http.Error(w, "Forbidden", 403)
		return
	}
	var req struct {
		A, B, ID string
		Keep     map[string]bool
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<20)).Decode(&req) != nil {
		http.Error(w, "Bad request", 400)
		return
	}
	if !s.mu.TryLock() {
		http.Error(w, "Busy", 409)
		return
	}
	defer s.mu.Unlock()
	defer func() { s.last = time.Now() }()
	w.Header().Set("Content-Type", "application/json")
	var result any
	var err error
	switch r.URL.Path {
	case "/pick":
		result, err = pick()
	case "/preview":
		s.plan, err = scan(req.A, req.B)
		result = s.plan
	case "/apply":
		if s.plan == nil || req.ID != s.plan.ID {
			err = fmt.Errorf("请重新预览")
			break
		}
		p := s.plan
		s.plan = nil
		n, e := p.apply(req.Keep)
		result = n
		if e != nil {
			err = fmt.Errorf("已完成 %d 项。%w", n, e)
		}
	case "/quit":
		select {
		case s.stop <- struct{}{}:
		default:
		}
	case "/alive":
	default:
		http.NotFound(w, r)
		return
	}
	if err != nil {
		result = map[string]string{"error": err.Error()}
	}
	json.NewEncoder(w).Encode(result)
}
func main() {
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		panic(e)
	}
	a := &app{host: ln.Addr().String(), secret: token(), last: time.Now(), stop: make(chan struct{}, 1)}
	server := http.Server{Handler: a, ReadTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second}
	go server.Serve(ln)
	if e = launch("http://" + a.host + "/#" + a.secret); e != nil {
		panic(e)
	}
	for {
		select {
		case <-a.stop:
			server.Shutdown(context.Background())
			return
		case <-time.After(time.Minute):
			a.mu.Lock()
			if time.Since(a.last) > 15*time.Minute {
				return
			}
			a.mu.Unlock()
		}
	}
}

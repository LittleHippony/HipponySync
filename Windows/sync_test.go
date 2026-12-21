package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func put(t *testing.T, d, n, s string, stamp int64) string {
	t.Helper()
	path := filepath.Join(d, n)
	if e := os.WriteFile(path, []byte(s), 0600); e != nil {
		t.Fatal(e)
	}
	when := time.Unix(stamp+1700000000, 0)
	if e := os.Chtimes(path, when, when); e != nil {
		t.Fatal(e)
	}
	return path
}
func assertFile(t *testing.T, d, n, want string) {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(d, n))
	if e != nil || string(b) != want {
		t.Fatalf("%s got %q %v", n, b, e)
	}
}
func preview(t *testing.T, a, b string) *Plan {
	t.Helper()
	p, e := scan(a, b)
	if e != nil {
		t.Fatal(e)
	}
	return p
}
func TestContribute(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	put(t, a, "报告", "new", 10)
	put(t, b, "报告", "old", 0)
	put(t, b, "old_报告", "reserved", 0)
	put(t, a, "old_2_报告", "source", 0)
	put(t, a, "equal", "X", 0)
	put(t, b, "equal", "Y", 0)
	put(t, a, "older", "old", 0)
	put(t, b, "older", "new", 10)
	put(t, b, "unique", "keep", 0)
	if e := os.Mkdir(filepath.Join(a, "empty"), 0700); e != nil {
		t.Fatal(e)
	}
	p := preview(t, a, b)
	assertFile(t, b, "报告", "old")
	if !absent(filepath.Join(b, "empty")) {
		t.Fatal("preview wrote")
	}
	n, e := p.apply(map[string]bool{"报告": true})
	if e != nil || n != 3 {
		t.Fatal(n, e)
	}
	assertFile(t, b, "报告", "new")
	assertFile(t, b, "old_报告", "reserved")
	assertFile(t, b, "old_2_报告", "source")
	assertFile(t, b, "old_3_报告", "old")
	assertFile(t, b, "unique", "keep")
	assertFile(t, b, "equal", "Y")
	assertFile(t, b, "older", "new")
	if n, e = preview(t, a, b).apply(nil); n != 0 || e != nil {
		t.Fatal(n, e)
	}
}
func TestOverwrite(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	put(t, a, "x", "new", 10)
	put(t, b, "x", "old", 0)
	if _, e := preview(t, a, b).apply(nil); e != nil {
		t.Fatal(e)
	}
	assertFile(t, a, "x", "new")
	assertFile(t, b, "x", "new")
	list, e := os.ReadDir(b)
	if e != nil || len(list) != 1 {
		t.Fatal(list, e)
	}
}
func TestChanged(t *testing.T) {
	for _, mode := range []string{"source", "dest", "archive", "add"} {
		t.Run(mode, func(t *testing.T) {
			a, b := t.TempDir(), t.TempDir()
			put(t, a, "x", "new", 10)
			if mode != "add" {
				put(t, b, "x", "old", 0)
			}
			p := preview(t, a, b)
			want := "old"
			switch mode {
			case "source":
				put(t, a, "x", "bad", 10)
			case "dest", "add":
				want = "mod"
				put(t, b, "x", want, 0)
			case "archive":
				put(t, b, "old_x", "safe", 0)
			}
			if _, e := p.apply(map[string]bool{"x": true}); e == nil {
				t.Fatal("accepted stale preview")
			}
			assertFile(t, b, "x", want)
			if mode == "source" {
				if _, e := scan(a, b); e == nil {
					t.Fatal("pending journal ignored")
				}
			}
		})
	}
}
func TestOverlap(t *testing.T) {
	a := t.TempDir()
	b := filepath.Join(a, "b")
	if e := os.Mkdir(b, 0700); e != nil {
		t.Fatal(e)
	}
	for _, pair := range [][2]string{{a, a}, {a, b}, {b, a}} {
		if _, e := scan(pair[0], pair[1]); e == nil {
			t.Fatal("overlap")
		}
	}
}
func TestLink(t *testing.T) {
	a, b, c := t.TempDir(), t.TempDir(), t.TempDir()
	put(t, c, "x", "secret", 0)
	if e := os.Symlink(c, filepath.Join(a, "link")); e != nil {
		t.Skip(e)
	}
	if n, e := preview(t, a, b).apply(nil); n != 0 || e != nil {
		t.Fatal(n, e)
	}
}
func TestExclusive(t *testing.T) {
	a := t.TempDir()
	x := put(t, a, "x", "one", 0)
	y := put(t, a, "y", "two", 0)
	if moveExclusive(x, y) == nil {
		t.Fatal("replaced existing file")
	}
	assertFile(t, a, "y", "two")
}
func TestSession(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	put(t, a, "file", "contents", 0)
	s := &app{host: "localhost", secret: token(), plan: preview(t, a, b)}
	data, _ := json.Marshal(map[string]string{"ID": s.plan.ID})
	for i := 0; i < 3; i++ {
		r := httptest.NewRequest("POST", "http://localhost/apply", strings.NewReader(string(data)))
		r.Header.Set("Origin", "http://localhost")
		if i > 0 {
			r.Header.Set("X-Session", s.secret)
		}
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if i == 0 && w.Code != 403 || i == 1 && strings.TrimSpace(w.Body.String()) != "1" || i == 2 && !strings.Contains(w.Body.String(), "error") {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}

func TestInterruptedInstall(t *testing.T) {
	for _, keep := range []bool{false, true} {
		a, b := t.TempDir(), t.TempDir()
		src := put(t, a, "x", "new", 10)
		dst := put(t, b, "x", "old", 0)
		p := preview(t, a, b)
		err := p.install(p.Rows[0], src, dst, keep, func(from, to string) error {
			if to == dst {
				put(t, b, "x", "external", 20)
			}
			return moveExclusive(from, to)
		})
		if err == nil {
			t.Fatal("unexpected replacement")
		}
		assertFile(t, b, "x", "external")
		matches, e := filepath.Glob(filepath.Join(b, prefix+"*"))
		if e != nil || len(matches) != 1 {
			t.Fatal(matches, e)
		}
		dir := matches[0]
		assertFile(t, dir, "backup", "old")
		assertFile(t, dir, "new", "new")
		if keep {
			assertFile(t, b, "old_x", "old")
		} else {
			assertFile(t, dir, "original", "old")
		}
		if _, e := scan(a, b); e == nil {
			t.Fatal("journal ignored")
		}
	}
}

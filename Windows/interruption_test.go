package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestPendingRecoveryAfterPreview(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	put(t, a, "x", "new", 10)
	put(t, b, "x", "old", 0)
	p := preview(t, a, b)
	if e := os.Mkdir(filepath.Join(b, prefix+"prior"), 0700); e != nil {
		t.Fatal(e)
	}
	n, e := p.apply(nil)
	if e == nil || n != 0 {
		t.Errorf("accepted stale plan with unresolved journal: count=%d err=%v", n, e)
	}
	assertFile(t, b, "x", "old")
}

func TestFlushFailure(t *testing.T) {
	for _, mode := range []string{"add", "replace", "keep"} {
		for phase := 1; phase <= 4; phase++ {
			t.Run(fmt.Sprintf("%s-%d", mode, phase), func(t *testing.T) {
				a, b := t.TempDir(), t.TempDir()
				put(t, a, "x", "new", 10)
				if mode != "add" {
					put(t, b, "x", "old", 0)
				}
				put(t, b, "only", "unique", 1)
				p := preview(t, a, b)
				calls := 0
				failure := errors.New("flush failed")
				p.flush = func(root string) error {
					calls++
					if root != b {
						t.Fatalf("wrong volume %s", root)
					}
					if calls == phase {
						return failure
					}
					return nil
				}
				n, e := p.apply(map[string]bool{"x": mode == "keep"})
				if !errors.Is(e, failure) || n != 0 || calls != phase {
					t.Fatalf("count %d err %v calls %d", n, e, calls)
				}
				assertFile(t, a, "x", "new")
				assertFile(t, b, "only", "unique")
				dir := filepath.Join(b, prefix+"active")
				if phase <= 2 {
					if mode != "add" {
						assertFile(t, b, "x", "old")
					} else if !absent(filepath.Join(b, "x")) {
						t.Fatal("early publish")
					}
				} else {
					assertFile(t, b, "x", "new")
					if mode == "keep" {
						assertFile(t, b, "old_x", "old")
					}
				}
				if phase == 2 || phase == 3 {
					if mode != "add" {
						assertFile(t, dir, "backup", "old")
					}
					if phase == 2 {
						assertFile(t, dir, "new", "new")
					}
					if _, e = scan(a, b); e == nil {
						t.Fatal("restart ignored pending transaction")
					}
				} else if !absent(dir) {
					t.Fatal("unexpected journal")
				}
			})
		}
	}
}

// The child exits without running defers, like process termination. All files
// are synthetic and owned by the parent test under its private temporary root.
func TestAbruptExit(t *testing.T) {
	if os.Getenv("HIPPONY_TEST_CHILD") == "cut" {
		root := os.Getenv("HIPPONY_TEST_ROOT")
		a, b := filepath.Join(root, "a"), filepath.Join(root, "b")
		p := preview(t, a, b)
		p.flush = func(string) error { return nil }
		step := 0
		err := p.install(p.Rows[0], filepath.Join(a, "x"), filepath.Join(b, "x"), os.Getenv("HIPPONY_KEEP") == "true", func(from, to string) error {
			if e := moveExclusive(from, to); e != nil {
				return e
			}
			step++
			if fmt.Sprint(step) == os.Getenv("HIPPONY_STEP") {
				os.Exit(73)
			}
			return nil
		})
		t.Fatal("cut point not reached", err)
	}
	for _, keep := range []bool{true, false} {
		steps := 2
		if keep {
			steps = 3
		}
		for step := 1; step <= steps; step++ {
			t.Run(fmt.Sprintf("keep-%t-step-%d", keep, step), func(t *testing.T) {
				root := t.TempDir()
				a, b := filepath.Join(root, "a"), filepath.Join(root, "b")
				for _, path := range []string{a, b} {
					if e := os.Mkdir(path, 0700); e != nil {
						t.Fatal(e)
					}
				}
				put(t, a, "x", "new", 10)
				put(t, b, "x", "old", 0)
				c := exec.Command(os.Args[0], "-test.run=^TestAbruptExit$")
				c.Env = append(os.Environ(), "HIPPONY_TEST_CHILD=cut", "HIPPONY_TEST_ROOT="+root, fmt.Sprintf("HIPPONY_KEEP=%t", keep), fmt.Sprintf("HIPPONY_STEP=%d", step))
				out, e := c.CombinedOutput()
				var exit *exec.ExitError
				if !errors.As(e, &exit) || exit.ExitCode() != 73 {
					t.Fatalf("child %s %v", out, e)
				}
				dir := filepath.Join(b, prefix+"active")
				assertFile(t, a, "x", "new")
				assertFile(t, dir, "backup", "old")
				data, e := os.ReadFile(filepath.Join(dir, "plan.json"))
				var rec map[string]any
				if e != nil || json.Unmarshal(data, &rec) != nil || rec["path"] != "x" || rec["keep"] != keep {
					t.Fatal("bad journal", e)
				}
				if step == steps {
					assertFile(t, b, "x", "new")
				} else {
					assertFile(t, dir, "new", "new")
				}
				if keep && step >= 2 {
					assertFile(t, b, "old_x", "old")
				} else {
					assertFile(t, dir, "original", "old")
				}
				if _, e := scan(a, b); e == nil {
					t.Fatal("restart ignored interrupted update")
				}
			})
		}
	}
}

func TestBadPrepareReadback(t *testing.T) {
	for _, name := range []string{"plan.json", "new", "backup"} {
		t.Run(name, func(t *testing.T) {
			a, b := t.TempDir(), t.TempDir()
			put(t, a, "x", "new", 10)
			put(t, b, "x", "old", 0)
			p := preview(t, a, b)
			calls := 0
			p.flush = func(root string) error {
				calls++
				if calls == 2 {
					return os.WriteFile(filepath.Join(root, prefix+"active", name), []byte("bad"), 0600)
				}
				return nil
			}
			n, e := p.apply(nil)
			if n != 0 || e == nil || calls != 2 {
				t.Fatal(n, e, calls)
			}
			assertFile(t, b, "x", "old")
		})
	}
}

//go:build !windows

package main

import (
	"fmt"
	"os"
)

func local(string) bool          { return true }
func special(f os.FileInfo) bool { return !(f.Mode().IsRegular() || f.IsDir()) }
func moveExclusive(from, to string) error {
	if e := os.Link(from, to); e != nil {
		return e
	}
	return os.Remove(from)
}
func launch(url string) error { fmt.Println(url); return nil }
func pick() (string, error)   { return "", fmt.Errorf("Windows only") }

// This host is used only for the filesystem test harness.
func flushVolume(string) error { return nil }

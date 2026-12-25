// Adaptador de desarrollo para las pruebas de integración locales.
package main

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
)

func setup() (string, bool, error) {
	dir := os.Getenv("CORTE_TESTDIR")
	return dir, len(os.Args) > 1, os.MkdirAll(dir, 0700)
}
func instance(dir string, watch bool) (func(), error) { return func() {}, nil }
func resolvePID() (string, error) {
	files, _ := filepath.Glob("/proc/[0-9]*/comm")
	for _, file := range files {
		b, _ := os.ReadFile(file)
		if strings.TrimSpace(string(b)) == "Resolve.exe" {
			return file, nil
		}
	}
	return "", nil
}
func openApp(u string, focus bool) error { fmt.Println(u); return nil }
func openFolder(u string) error          { return nil }
func notify(s string)                    { fmt.Fprintln(os.Stderr, s) }
func waitForExit(show, close func()) {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c
	close()
}

var auto = true

func startup(b bool) error { auto = b; return nil }
func autoOn() bool         { return auto }

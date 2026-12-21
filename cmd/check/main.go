// Command check runs what a commit of the mockup waits on, one step after
// another, and names each verdict (docs/roadmap.md, «Перед коммитом»):
//
//	go run ./cmd/check                  # the suite and the ladder
//	go run ./cmd/check -quick           # the suite alone, no browser
//	go run ./cmd/check -strays s-io-4   # + strays of the frames a CSS edit reaches
//	go run ./cmd/check -js              # + the behaviour tests, after a JS edit
//
// Browser steps go one at a time (one Edge). A run with TC_*_REPORT set is
// refused: reports are green by design and cannot stand for a check. The Go
// caches default to dev/_gocache and dev/_gotmp of the module, as the
// roadmap keeps them.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	quick := flag.Bool("quick", false, "the suite alone, no browser steps")
	strays := flag.String("strays", "", "frames a CSS edit can reach: strays measures them (comma-separated)")
	js := flag.Bool("js", false, "behaviour tests too, after a JS edit")
	flag.Parse()

	for _, e := range os.Environ() {
		if k, _, ok := strings.Cut(e, "="); ok && strings.HasPrefix(k, "TC_") && strings.HasSuffix(k, "_REPORT") {
			fmt.Fprintf(os.Stderr, "check: %s is set — a report run is green by design; run without it\n", k)
			os.Exit(2)
		}
	}
	root, err := moduleRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, "check:", err)
		os.Exit(2)
	}
	if os.Getenv("GOCACHE") == "" {
		os.Setenv("GOCACHE", filepath.Join(root, "dev", "_gocache"))
	}
	if os.Getenv("GOTMPDIR") == "" {
		os.Setenv("GOTMPDIR", filepath.Join(root, "dev", "_gotmp"))
	}

	pkgs, err := browserlessPkgs(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "check:", err)
		os.Exit(2)
	}
	steps := []step{{
		name: "suite (no browser)",
		dir:  root,
		bin:  "go",
		args: append([]string{"test"}, pkgs...),
	}}
	if !*quick {
		steps = append(steps, step{
			name: "ladder", dir: root, bin: "go",
			args: []string{"test", "./internal/browser", "-run", "^TestMockupLadder$", "-timeout", "40m", "-v"},
		})
		// геометрия — свой шаг: в поведении её имя («Mockup») съедал -skip, и
		// двойной отступ строк в теле листа жил вне проверок (21.12.2026)
		steps = append(steps, step{
			name: "geometry", dir: root, bin: "go",
			args: []string{"test", "./internal/browser", "-run", "^TestMockupGeometry", "-timeout", "40m"},
		})
		if *strays != "" {
			steps = append(steps, step{
				name: "strays of " + *strays, dir: root,
				env:  append(os.Environ(), "TC_STRAYS_ONLY="+*strays),
				bin:  "go",
				args: []string{"test", "./internal/browser", "-run", "^TestMockupStrays$", "-timeout", "40m"},
			})
		}
		if *js {
			steps = append(steps, step{
				name: "behaviour", dir: root, bin: "go",
				args: []string{"test", "./internal/browser", "-skip", "Mockup|FramesLadder|Catalog", "-timeout", "45m"},
			})
		}
	}
	for _, s := range steps {
		fmt.Printf("\n== check: %s\n", s.name)
		if err := s.run(); err != nil {
			fmt.Printf("\ncheck: %s is red — no commit\n", s.name)
			os.Exit(1)
		}
	}
	fmt.Println("\ncheck: all green")
}

type step struct {
	name string
	dir  string
	env  []string
	bin  string
	args []string
}

func (s step) run() error {
	c := exec.Command(s.bin, s.args...)
	c.Dir = s.dir
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	if s.env != nil {
		c.Env = s.env
	}
	return c.Run()
}

func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod above %s", dir)
		}
		dir = parent
	}
}

// browserlessPkgs is the suite without internal/browser: the browser steps
// run on their own, one at a time.
func browserlessPkgs(root string) ([]string, error) {
	// from the module root: `go list ./...` names the packages under the
	// working directory, and a run from a subdirectory would test one
	// package and print all green (the review of 20.12.2026)
	cmd := exec.Command("go", "list", "./...")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w", err)
	}
	var pkgs []string
	for _, p := range strings.Fields(string(out)) {
		if strings.Contains(p, "internal/browser") {
			continue
		}
		pkgs = append(pkgs, p)
	}
	return pkgs, nil
}

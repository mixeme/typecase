// Command drawercopy rewrites the drawer fallback copy of the mockup: the
// media block between the drawer-fallback markers that repeats the drawer's
// style() block for browsers without style queries (Carrel's task 299; the
// gate drawer-fallback holds the two equal). The drawer's block is the only
// one to edit — then run go generate ./css, which runs this command first.
//
//	go run ./cmd/drawercopy -root .
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"gitea.mixdep.ru/mix/typecase/internal/gate"
)

func main() {
	root := flag.String("root", ".", "the module root")
	flag.Parse()
	path := filepath.Join(*root, "docs", "visual", "carrel-ui-mockups.html")
	src, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "drawercopy:", err)
		os.Exit(1)
	}
	out, changed, err := gate.RewriteDrawerFallback(string(src))
	if err != nil {
		fmt.Fprintln(os.Stderr, "drawercopy:", err)
		os.Exit(1)
	}
	if !changed {
		fmt.Println("drawercopy: the copy is up to date")
		return
	}
	if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "drawercopy:", err)
		os.Exit(1)
	}
	fmt.Println("drawercopy: the copy is rewritten from the drawer's block")
}

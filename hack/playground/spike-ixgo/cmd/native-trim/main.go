// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Command native runs example_test.go files through ixgo on the host, to
// separate interpreter gaps from WebAssembly gaps.
//
//	go run ./cmd/native ../../../docs/examples/decoding/keyorder/example_test.go ...
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/go-openapi/go-yaml/hack/playground/spike-ixgo/stdtrim" // 21 standard-library packages

	"github.com/go-openapi/go-yaml/hack/playground/spike-ixgo/runner"
)

func main() {
	top, _ := os.Getwd()
	if dir := os.Getenv("SPIKE_ANSWER"); dir != "" {
		runner.SourceImports["github.com/go-openapi/go-yaml/docs/examples/tutorial/internal/answer"] = dir
	}
	var pass, fail int
	for _, name := range os.Args[1:] {
		src, err := os.ReadFile(name)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		abs, _ := filepath.Abs(name)
		_ = os.Chdir(filepath.Dir(abs)) // examples read testdata/ relative to their package
		r := runner.Run(name, src)
		_ = os.Chdir(top)

		rel, _ := filepath.Rel(filepath.Join(top, "../../../docs/examples"), abs)
		if r.EvalErr != "" {
			fmt.Printf("EVAL FAIL %s (%v)\n    %s\n", rel, r.EvalTime, firstLine(r.EvalErr))
			fail++
			continue
		}
		fmt.Printf("file %s eval %v\n", rel, r.EvalTime)
		for _, e := range r.Examples {
			switch {
			case e.Passed:
				pass++
				fmt.Printf("  ok   %s (%v)\n", e.Name, e.Elapsed)
			default:
				fail++
				fmt.Printf("  FAIL %s (%v)\n", e.Name, e.Elapsed)
				if e.Err != "" {
					fmt.Printf("       err: %s\n", firstLine(e.Err))
				} else {
					fmt.Printf("       got:  %q\n       want: %q\n", clip(e.Got), clip(e.Want))
				}
			}
		}
	}
	fmt.Printf("\npass %d, fail %d\n", pass, fail)
}

func firstLine(s string) string { l, _, _ := strings.Cut(s, "\n"); return l }

func clip(s string) string {
	if len(s) > 200 {
		return s[:200] + "..."
	}
	return s
}

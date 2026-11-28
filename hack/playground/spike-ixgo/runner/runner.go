// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package runner interprets an example_test.go file with ixgo and checks
// each Example function against its "// Output:" comment.
package runner

import (
	"fmt"
	"go/doc"
	"go/parser"
	"go/token"
	"strings"
	"time"

	"github.com/goplus/ixgo"
	"golang.org/x/tools/go/ssa"

	// go-yaml's packages, exported by qexp -src.
	_ "github.com/go-openapi/go-yaml/hack/playground/spike-ixgo/exports/github.com/go-openapi/go-yaml"
	_ "github.com/go-openapi/go-yaml/hack/playground/spike-ixgo/exports/github.com/go-openapi/go-yaml/ast"
	_ "github.com/go-openapi/go-yaml/hack/playground/spike-ixgo/exports/github.com/go-openapi/go-yaml/codec"
	_ "github.com/go-openapi/go-yaml/hack/playground/spike-ixgo/exports/github.com/go-openapi/go-yaml/errors"
	_ "github.com/go-openapi/go-yaml/hack/playground/spike-ixgo/exports/github.com/go-openapi/go-yaml/expressions"
	_ "github.com/go-openapi/go-yaml/hack/playground/spike-ixgo/exports/github.com/go-openapi/go-yaml/parser"
	_ "github.com/go-openapi/go-yaml/hack/playground/spike-ixgo/exports/github.com/go-openapi/go-yaml/token"
	_ "github.com/go-openapi/go-yaml/hack/playground/spike-ixgo/exports/github.com/go-openapi/go-yaml/transform"
	_ "github.com/go-openapi/go-yaml/hack/playground/spike-ixgo/exports/github.com/go-openapi/go-yaml/transform/colorize"
)

// Result records one Example run.
type Result struct {
	Name    string
	Passed  bool
	Got     string
	Want    string
	Err     string
	Elapsed time.Duration
}

// FileResult records the run of one example file.
type FileResult struct {
	File     string
	EvalErr  string
	EvalTime time.Duration
	Examples []Result
}

// SourceImports maps an import path to a directory of Go source that ixgo
// interprets, for packages that have no compiled export. The native host
// finds such packages with go list; WebAssembly cannot run it.
var SourceImports = map[string]string{}

// Run type-checks and builds src, the text of an example_test.go file, then
// runs each example in a fresh interpreter.
func Run(name string, src []byte) FileResult {
	res := FileResult{File: name}

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
	if err != nil {
		res.EvalErr = err.Error()
		return res
	}
	examples := doc.Examples(f)
	code := string(src)

	ctx := ixgo.NewContext(0)
	for path, dir := range SourceImports {
		if err := ctx.AddImport(path, dir); err != nil {
			res.EvalErr = err.Error()
			return res
		}
	}
	start := time.Now()
	pkg, err := load(ctx, code)
	res.EvalTime = time.Since(start)
	if err != nil {
		res.EvalErr = err.Error()
		return res
	}

	for _, ex := range examples {
		res.Examples = append(res.Examples, runOne(ctx, pkg, ex))
	}
	return res
}

func load(ctx *ixgo.Context, code string) (pkg *ssa.Package, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("ixgo panic: %v", p)
		}
	}()
	return ctx.LoadFile("example_test.go", code)
}

func runOne(ctx *ixgo.Context, pkg *ssa.Package, ex *doc.Example) (r Result) {
	r.Name = "Example" + ex.Name
	r.Want = strings.TrimSpace(ex.Output)

	_, finish := capture()
	defer func() {
		if p := recover(); p != nil {
			r.Err = fmt.Sprintf("panic: %v", p)
		}
		r.Got = strings.TrimSpace(finish())
		if r.Err == "" {
			r.Passed = compare(r.Got, r.Want, ex.Unordered)
		}
	}()

	start := time.Now()
	interp, err := ctx.NewInterp(pkg)
	if err == nil {
		err = interp.RunInit()
	}
	if err == nil {
		_, err = interp.RunFunc(r.Name)
	}
	r.Elapsed = time.Since(start)
	if err != nil {
		r.Err = err.Error()
	}
	return r
}

func compare(got, want string, unordered bool) bool {
	norm := func(s string) []string {
		lines := strings.Split(s, "\n")
		for k := range lines {
			lines[k] = strings.TrimRight(lines[k], " \t")
		}
		return lines
	}
	g, w := norm(got), norm(want)
	if !unordered {
		return strings.Join(g, "\n") == strings.Join(w, "\n")
	}
	count := map[string]int{}
	for _, l := range g {
		count[l]++
	}
	for _, l := range w {
		count[l]--
	}
	for _, c := range count {
		if c != 0 {
			return false
		}
	}
	return true
}

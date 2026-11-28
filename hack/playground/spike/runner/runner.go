// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package runner interprets an example_test.go file with yaegi and checks
// each Example function against its "// Output:" comment.
package runner

import (
	"fmt"
	"go/doc"
	"go/parser"
	"go/token"
	"io"
	"regexp"
	"strings"
	"time"

	stdlib "github.com/go-openapi/go-yaml/hack/playground/spike/trimstd"
	"github.com/traefik/yaegi/interp"

	"github.com/go-openapi/go-yaml/hack/playground/spike/symbols"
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

var packageClause = regexp.MustCompile(`(?m)^package \w+`)

// Run evaluates src, the text of an example_test.go file, and runs its
// examples, each in a fresh interpreter so that output never mixes.
func Run(name string, src []byte) FileResult {
	res := FileResult{File: name}

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
	if err != nil {
		res.EvalErr = err.Error()
		return res
	}
	examples := doc.Examples(f)
	code := string(packageClause.ReplaceAll(src, []byte("package main")))

	// One eval alone, to time it and catch compile errors once.
	start := time.Now()
	_, err = load(io.Discard, code)
	res.EvalTime = time.Since(start)
	if err != nil {
		res.EvalErr = err.Error()
		return res
	}

	for _, ex := range examples {
		res.Examples = append(res.Examples, runOne(code, ex))
	}
	return res
}

func load(stdout io.Writer, code string) (*interp.Interpreter, error) {
	i := interp.New(interp.Options{Stdout: stdout, Stderr: stdout})
	if err := i.Use(stdlib.Symbols); err != nil {
		return nil, err
	}
	if err := i.Use(symbols.Symbols); err != nil {
		return nil, err
	}
	return i, safeEval(i, code)
}

func runOne(code string, ex *doc.Example) (r Result) {
	r.Name = "Example" + ex.Name
	r.Want = strings.TrimSpace(ex.Output)

	stdout, finish := capture()
	defer func() {
		if p := recover(); p != nil {
			r.Err = fmt.Sprintf("panic: %v", p)
		}
		r.Got = strings.TrimSpace(finish())
		if r.Err == "" {
			r.Passed = compare(r.Got, r.Want, ex.Unordered)
		}
	}()

	i, err := load(stdout, code)
	if err != nil {
		r.Err = err.Error()
		return r
	}
	start := time.Now()
	_, err = i.Eval("main." + r.Name + "()")
	r.Elapsed = time.Since(start)
	if err != nil {
		r.Err = err.Error()
	}
	return r
}

// safeEval turns a compile-time panic inside yaegi into an error.
func safeEval(i *interp.Interpreter, code string) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("yaegi panic: %v", p)
		}
	}()
	_, err = i.Eval(code)
	return err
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

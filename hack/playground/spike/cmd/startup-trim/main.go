// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Command startup-trim times interpreter set-up and one small go-yaml snippet.
package main

import (
	"fmt"
	"os"
	"time"

	stdlib "github.com/go-openapi/go-yaml/hack/playground/spike/trimstd"
	"github.com/traefik/yaegi/interp"

	"github.com/go-openapi/go-yaml/hack/playground/spike/symbols"
)

const snippet = `package main

import (
	"fmt"

	"github.com/go-openapi/go-yaml/codec"
)

func Run() {
	var v map[string]any
	err := codec.Unmarshal([]byte("a: [1, 2]\nb: {c: true}\n"), &v)
	fmt.Println(v, err)
}
`

func main() {
	t0 := time.Now()
	i := interp.New(interp.Options{Stdout: os.Stdout})
	_ = i.Use(stdlib.Symbols)
	_ = i.Use(symbols.Symbols)
	t1 := time.Now()
	if _, err := i.Eval(snippet); err != nil {
		fmt.Println(err)
		return
	}
	t2 := time.Now()
	_, _ = i.Eval("main.Run()")
	t3 := time.Now()
	fmt.Fprintf(os.Stderr, "new+use %v, eval %v, run %v\n", t1.Sub(t0), t2.Sub(t1), t3.Sub(t2))
}

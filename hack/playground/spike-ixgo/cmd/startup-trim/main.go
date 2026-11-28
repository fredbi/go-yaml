// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Command startup-trim times ixgo set-up and one small go-yaml snippet.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/goplus/ixgo"

	_ "github.com/go-openapi/go-yaml/hack/playground/spike-ixgo/runner" // go-yaml exports
	_ "github.com/go-openapi/go-yaml/hack/playground/spike-ixgo/stdtrim"
)

const snippet = `package main

import (
	"fmt"
	"strings"

	"github.com/go-openapi/go-yaml/codec"
)

type Upper string

func (u *Upper) UnmarshalText(b []byte) error { *u = Upper(strings.ToUpper(string(b))); return nil }

func main() {
	var v struct{ Name Upper; Ports []int }
	err := codec.Unmarshal([]byte("name: api\nports: [80, 443]\n"), &v)
	fmt.Println(v, err)
}
`

func main() {
	t0 := time.Now()
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("main.go", snippet)
	if err != nil {
		fmt.Println(err)
		return
	}
	t1 := time.Now()
	interp, err := ctx.NewInterp(pkg)
	if err != nil {
		fmt.Println(err)
		return
	}
	_, err = interp.RunMain()
	t2 := time.Now()
	fmt.Fprintf(os.Stderr, "load+typecheck+ssa %v, run %v, err %v\n", t1.Sub(t0), t2.Sub(t1), err)
}

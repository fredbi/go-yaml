// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build js

// Command nointerp measures the no-interpreter playground: go-yaml compiled
// to js/wasm, exporting a few functions to the page.
package main

import (
	"bytes"
	"encoding/json"
	"syscall/js"

	yaml "github.com/go-openapi/go-yaml"
	"github.com/go-openapi/go-yaml/ast"
	"github.com/go-openapi/go-yaml/codec"
	"github.com/go-openapi/go-yaml/parser"
	"github.com/go-openapi/go-yaml/transform/colorize"
)

func result(out []byte, err error) any {
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	return map[string]any{"out": string(out)}
}

func main() {
	js.Global().Set("goyaml", js.ValueOf(map[string]any{
		"toJSON": js.FuncOf(func(_ js.Value, a []js.Value) any {
			return result(yaml.ToJSON([]byte(a[0].String())))
		}),
		"decode": js.FuncOf(func(_ js.Value, a []js.Value) any {
			var v any
			if err := codec.Unmarshal([]byte(a[0].String()), &v); err != nil {
				return result(nil, err)
			}
			b, err := json.MarshalIndent(v, "", "  ")
			return result(b, err)
		}),
		"ast": js.FuncOf(func(_ js.Value, a []js.Value) any {
			f, err := parser.ParseBytes([]byte(a[0].String()))
			if err != nil {
				return result(nil, err)
			}
			return result([]byte(f.String()), nil)
		}),
		"colorize": js.FuncOf(func(_ js.Value, a []js.Value) any {
			src := []byte(a[0].String())
			file, err := parser.ParseBytes(src, parser.WithComments())
			if err != nil {
				return result(nil, err)
			}
			var buf bytes.Buffer
			r := ast.NewRenderer(ast.WithSource(src), ast.WithTransform(colorize.New(colorize.Default())))
			err = r.VerbatimFile(&buf, file)
			return result(buf.Bytes(), err)
		}),
	}))
	select {}
}

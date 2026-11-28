// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package probes_test

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/go-openapi/go-yaml/codec"
	"github.com/go-openapi/go-yaml/transform"
)

// Size implements codec's byte-level unmarshaler.
type Size struct{ N int }

func (s *Size) UnmarshalYAML(b []byte) error {
	s.N = len(strings.TrimSpace(string(b)))
	return nil
}

// Upper implements encoding.TextUnmarshaler.
type Upper struct{ S string }

func (u *Upper) UnmarshalText(b []byte) error {
	u.S = strings.ToUpper(string(b))
	return nil
}

// Named implements codec's MarshalYAML.
type Named struct{ V int }

func (n Named) MarshalYAML() ([]byte, error) { return []byte("custom"), nil }

type Doc struct {
	Size  Size
	Upper Upper
}

// Example_unmarshalYAML checks that codec calls an interpreted UnmarshalYAML.
func Example_unmarshalYAML() {
	var d Doc
	err := codec.Unmarshal([]byte("size: abcd\nupper: hi\n"), &d)
	fmt.Println(d.Size.N, err)
	// Output: 4 <nil>
}

// Example_unmarshalText checks that codec calls an interpreted UnmarshalText.
func Example_unmarshalText() {
	var d Doc
	err := codec.Unmarshal([]byte("upper: hi\n"), &d)
	fmt.Println(d.Upper.S, err)
	// Output: HI <nil>
}

// Example_marshalYAML checks that codec calls an interpreted MarshalYAML.
func Example_marshalYAML() {
	b, err := codec.Marshal(map[string]Named{"a": {1}})
	fmt.Print(string(b), err)
	// Output: a: custom
	// <nil>
}

// Example_typeName checks the struct name reflection sees.
func Example_typeName() {
	fmt.Printf("%T\n", Doc{})
	// Output: probes_test.Doc
}

type copier struct{ n int }

func (c *copier) Piece(w io.Writer, p transform.Piece) error {
	c.n++
	return transform.Copy(w, p)
}

func newCopier() *copier { return &copier{} }

// Example_interfaceDirect passes an interpreted pointer straight to a compiled interface parameter.
func Example_interfaceDirect() {
	c := &copier{}
	err := transform.Walk(os.Stdout, []byte("a: 1\n"), c)
	fmt.Println(err)
	// Output: a: 1
	// <nil>
}

// Example_interfaceViaFunc passes the result of a constructor, as xorder does.
func Example_interfaceViaFunc() {
	err := transform.Walk(os.Stdout, []byte("a: 1\n"), newCopier())
	fmt.Println(err)
	// Output: a: 1
	// <nil>
}

// Example_interfaceVar assigns to an interface variable first.
func Example_interfaceVar() {
	var t transform.Transformer = newCopier()
	err := transform.Walk(os.Stdout, []byte("a: 1\n"), t)
	fmt.Println(err)
	// Output: a: 1
	// <nil>
}

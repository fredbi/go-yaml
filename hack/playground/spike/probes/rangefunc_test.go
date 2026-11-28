// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package probes_test

import (
	"fmt"

	"github.com/go-openapi/go-yaml/codec"
)

// Example_rangeFunc ranges over an iter.Seq returned by compiled code.
func Example_rangeFunc() {
	m, _ := codec.NewMapSlice(codec.MapItem{Key: "a", Value: 1})
	for k := range m.Keys() {
		fmt.Println(k)
	}
	// Output: a
}

// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package probes_test

import (
	"fmt"

	"github.com/go-openapi/go-yaml/codec"
)

// Example_indexLoop reads a MapSlice without iterators, as a rewritten example would.
func Example_indexLoop() {
	var m codec.MapSlice
	err := codec.Unmarshal([]byte("b: 1\na: 2\n"), &m, codec.UseOrderedMap())
	for i := 0; i < m.Len(); i++ {
		it := m.At(i)
		fmt.Println(it.Key, it.Value)
	}
	fmt.Println(err)
	// Output:
	// b 1
	// a 2
	// <nil>
}

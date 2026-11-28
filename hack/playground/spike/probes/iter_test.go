// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package probes_test

import (
	"fmt"

	"github.com/go-openapi/go-yaml/codec"
)

// Example_iterManual calls an iter.Seq2 by hand, without range-over-func.
func Example_iterManual() {
	m, _ := codec.NewMapSlice(codec.MapItem{Key: "a", Value: 1}, codec.MapItem{Key: "b", Value: 2})
	m.All()(func(k, v any) bool {
		fmt.Println(k, v)
		return true
	})
	// Output:
	// a 1
	// b 2
}

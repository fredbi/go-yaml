// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package probes_test

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/go-openapi/go-yaml/codec"
)

type JUpper struct{ S string }

func (u *JUpper) UnmarshalText(b []byte) error { u.S = strings.ToUpper(string(b)); return nil }

type JDoc struct{ U JUpper }

// Example_jsonNested is the control: yaegi's own MapTypes entry for json.Unmarshal, nested field.
func Example_jsonNested() {
	var d JDoc
	err := json.Unmarshal([]byte(`{"U":"hi"}`), &d)
	fmt.Println(d.U.S, err)
	// Output: HI <nil>
}

// Example_jsonTop is the control for a top-level value.
func Example_jsonTop() {
	var u JUpper
	err := json.Unmarshal([]byte(`"hi"`), &u)
	fmt.Println(u.S, err)
	// Output: HI <nil>
}

// Example_codecTop decodes straight into the type with the method.
func Example_codecTop() {
	var u JUpper
	err := codec.Unmarshal([]byte(`hi`), &u)
	fmt.Println(u.S, err)
	// Output: HI <nil>
}

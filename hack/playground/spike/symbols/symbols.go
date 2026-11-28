// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package symbols holds the yaegi symbol tables for go-yaml.
package symbols

import "reflect"

// Symbols maps an import path to its exported symbols.
var Symbols = map[string]map[string]reflect.Value{}

// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build js || wasip1

package runner

import (
	"bytes"
	"io"
)

// capture returns a buffer as the interpreter's stdout. os.Pipe is not
// available on WebAssembly, so direct os.Stdout writes go to the host console.
func capture() (io.Writer, func() string) {
	var buf bytes.Buffer
	return &buf, buf.String
}

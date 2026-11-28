// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build js || wasip1

package runner

import (
	"bytes"
	"io"
	"os"
)

// capture points os.Stdout at a temporary file, since os.Pipe does not exist
// on WebAssembly, and reads it back when the example ends.
func capture() (io.Writer, func() string) {
	f, err := os.CreateTemp(os.Getenv("SPIKE_TMP"), "stdout-*")
	if err != nil {
		var buf bytes.Buffer
		return &buf, buf.String
	}
	saved := os.Stdout
	os.Stdout = f
	return f, func() string {
		os.Stdout = saved
		_ = f.Close()
		b, _ := os.ReadFile(f.Name())
		_ = os.Remove(f.Name())
		return string(b)
	}
}

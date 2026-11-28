// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build !js && !wasip1

package runner

import (
	"bytes"
	"io"
	"os"
)

// capture points os.Stdout at a pipe and returns the pipe as the
// interpreter's stdout, so fmt.Print and direct os.Stdout writes land in one
// stream. yaegi binds os.Stdout by address, so interpreted code sees the swap.
func capture() (io.Writer, func() string) {
	pr, pw, err := os.Pipe()
	if err != nil {
		var buf bytes.Buffer
		return &buf, buf.String
	}
	saved := os.Stdout
	os.Stdout = pw
	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(&buf, pr)
		close(done)
	}()
	return pw, func() string {
		os.Stdout = saved
		_ = pw.Close()
		<-done
		_ = pr.Close()
		return buf.String()
	}
}

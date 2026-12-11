// SPDX-License-Identifier: MIT OR Apache-2.0
// Copyright (c) 2026 danpennic-sys

// Package pqcbridge owns the external-process boundary for the opt-in
// ML-DSA-65 verifier binary: process execution, timeout, and output caps
// live here so the verifier tree stays free of time/network/process
// imports (enforced by the CI boundary gate). It makes no verdict
// decisions; callers interpret stdout and the exit status.
package pqcbridge

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os/exec"
	"time"
)

// Run executes bin with args under a 5-second timeout, capturing at most
// 64 KiB of stdout and discarding stderr. exitNonZero reports a process
// that ran and exited with a non-zero status; err is non-nil for any
// failure to run to a clean exit, including timeout.
func Run(bin string, args ...string) (stdout []byte, exitNonZero bool, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	var buf bytes.Buffer
	cmd.Stdout = &limitedWriter{w: &buf, n: 64 << 10}
	cmd.Stderr = io.Discard
	err = cmd.Run()
	var exitErr *exec.ExitError
	exitNonZero = errors.As(err, &exitErr)
	return buf.Bytes(), exitNonZero, err
}

// limitedWriter caps captured subprocess output so a hostile or broken
// verifier binary cannot exhaust memory.
type limitedWriter struct {
	w io.Writer
	n int64
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	if l.n <= 0 {
		return len(p), nil
	}
	if int64(len(p)) > l.n {
		_, _ = l.w.Write(p[:l.n])
		l.n = 0
		return len(p), nil
	}
	l.n -= int64(len(p))
	return l.w.Write(p)
}

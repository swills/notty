package main

import (
	"strings"
	"testing"
)

func TestVisWriter(t *testing.T) {
	t.Parallel()

	const (
		input = "a\t\n\x00\x1f\x7f\x80\xa0\xfe\xff"
		want  = "a\t\n^@^_^?M-^@M- M-~M-^?"
	)

	var output strings.Builder

	written, err := (visWriter{w: &output}).Write([]byte(input))
	if err != nil {
		t.Fatal(err)
	}

	if written != len(input) {
		t.Errorf("Write reported %d bytes, want %d input bytes", written, len(input))
	}

	if got := output.String(); got != want {
		t.Errorf("visible output = %q, want %q", got, want)
	}
}
